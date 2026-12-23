package log

import (
	"container/list"
	"context"
	"iter"

	"github.com/liaradb/liaradb/encoder/fixedbuffer"
	"github.com/liaradb/liaradb/storage/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/recovery/logpage"
	"github.com/liaradb/liaradb/storage/recovery/pageiterator"
	"github.com/liaradb/liaradb/storage/recovery/pagepool"
	"github.com/liaradb/liaradb/storage/recovery/recordqueue"
	"github.com/liaradb/liaradb/storage/recovery/segment"
	"github.com/liaradb/liaradb/storage/recovery/span"
	"github.com/liaradb/liaradb/storage/transaction/record"
	"github.com/liaradb/liaradb/util/iterator"
)

// Append process
//  1. Append log record
//  2. Fill page
//  3. If page is full, flush
//  4. Request flush to LSN
//  5. Wait for timeout
//  6. Flush to LSN, notify requester
//
// What happens if we flush previous page or segment?
// Do we flush current page when closing segment?
type Log struct {
	rq recordqueue.RecordQueue[*record.Record]
	it *pageiterator.PageIterator[*record.Record]
}

func New(
	pageSize int16,
	segmentSize segment.PageID,
	maxRecordSize int64,
	writeQueueSize int,
	fsys filecache.FileSystem,
	dir string,
) *Log {
	sl := segment.NewList(fsys, dir, pageSize, segmentSize)
	pl := pagepool.New(pageSize, span.FragmentHeaderSize)
	it := pageiterator.New(sl, pl, func() *record.Record { return &record.Record{} })
	return &Log{
		rq: *recordqueue.New[*record.Record](
			pageSize,
			maxRecordSize,
			writeQueueSize,
			sl,
			pl),
		it: it,
	}
}

func (l *Log) HighWater() logpage.LogSequenceNumber { return l.rq.HighWater() }
func (l *Log) LowWater() logpage.LogSequenceNumber  { return l.rq.LowWater() }

func (l *Log) Run(ctx context.Context, onClose func(error)) error {
	return l.rq.Run(ctx, onClose)
}

func (l *Log) Close() error {
	return l.rq.Close()
}

func (l *Log) StartWriter() error {
	lw, hw, err := l.getFlushStatus()
	if err != nil {
		return err
	}

	return l.rq.Init(lw, hw)
}

func (l *Log) getFlushStatus() (lowWater, highWater logpage.LogSequenceNumber, err error) {
	hw := false
	var rc *record.Record
	for rc, err = range l.it.Reverse() {
		if err != nil {
			return
		}

		if !hw {
			highWater = rc.LogSequenceNumber()
			hw = true
		}

		if rc.Action() == record.ActionCheckpoint {
			lowWater = rc.LogSequenceNumber()
			break
		}
	}

	return
}

func (l *Log) append(
	ctx context.Context,
	r *record.Record,
) (logpage.LogSequenceNumber, *record.Record, error) {
	lsn, err := l.rq.Append(ctx, r)
	return lsn, r, err
}

func (l *Log) Start(
	ctx context.Context,
	txid record.TransactionID,
) (logpage.LogSequenceNumber, error) {
	return l.rq.Append(ctx, record.New(
		txid,
		link.FileRecordID{},
		record.ActionStart,
		nil,
		nil))
}

func (l *Log) Commit(
	ctx context.Context,
	txid record.TransactionID,
) (logpage.LogSequenceNumber, error) {
	return l.rq.AppendAndWait(ctx, record.New(
		txid,
		link.FileRecordID{},
		record.ActionCommit,
		nil,
		nil))
}

func (l *Log) Rollback(
	ctx context.Context,
	txid record.TransactionID,
) (logpage.LogSequenceNumber, error) {
	return l.rq.AppendAndWait(ctx, record.New(
		txid,
		link.FileRecordID{},
		record.ActionRollback,
		nil,
		nil))
}

func (l *Log) Append(
	ctx context.Context,
	txid record.TransactionID,
	frid link.FileRecordID,
	data []byte,
) (logpage.LogSequenceNumber, *record.Record, error) {
	return l.append(ctx, record.New(
		txid,
		frid,
		record.ActionAppend,
		data,
		nil))
}

func (l *Log) Insert(
	ctx context.Context,
	txid record.TransactionID,
	frid link.FileRecordID,
	data []byte,
) (logpage.LogSequenceNumber, *record.Record, error) {
	return l.append(ctx, record.New(
		txid,
		frid,
		record.ActionInsert,
		data,
		nil))
}

func (l *Log) Clear(
	ctx context.Context,
	txid record.TransactionID,
	frid link.FileRecordID,
	data []byte,
) (logpage.LogSequenceNumber, *record.Record, error) {
	return l.append(ctx, record.New(
		txid,
		frid,
		record.ActionClear,
		data,
		nil))
}

func (l *Log) Update(
	ctx context.Context,
	txid record.TransactionID,
	frid link.FileRecordID,
	data []byte,
	prev []byte,
) (logpage.LogSequenceNumber, *record.Record, error) {
	return l.append(ctx, record.New(
		txid,
		frid,
		record.ActionUpdate,
		data,
		prev))
}

func (l *Log) UpdateHeader(
	ctx context.Context,
	txid record.TransactionID,
	frid link.FileRecordID,
	data []byte,
	prev []byte,
) (logpage.LogSequenceNumber, *record.Record, error) {
	return l.append(ctx, record.New(
		txid,
		frid,
		record.ActionUpdateHeader,
		data,
		prev))
}

// Manager thread
func (l *Log) Shutdown(
	ctx context.Context,
) (logpage.LogSequenceNumber, error) {
	return l.rq.Append(ctx, record.New(
		record.TransactionID{},
		link.FileRecordID{},
		record.ActionShutdown,
		nil,
		nil))
}

// Manager thread
func (l *Log) Recover(
	ctx context.Context,
) (logpage.LogSequenceNumber, error) {
	return l.rq.Append(ctx, record.New(
		record.TransactionID{},
		link.FileRecordID{},
		record.ActionRecover,
		nil,
		nil))
}

// Manager thread
func (l *Log) Checkpoint(
	ctx context.Context,
	txids ...record.TransactionID,
) (logpage.LogSequenceNumber, error) {
	data, err := l.txIDsToData(txids)
	if err != nil {
		return logpage.LogSequenceNumber{}, err
	}

	return l.rq.Append(ctx, record.New(
		record.TransactionID{},
		link.FileRecordID{},
		record.ActionCheckpoint,
		data,
		nil))
}

func (cv *Log) txIDsToData(
	txids []record.TransactionID,
) ([]byte, error) {
	b := fixedbuffer.New(len(txids) * record.TransactionIDSize)

	for _, txid := range txids {
		if err := txid.Write(b); err != nil {
			return nil, err
		}
	}

	return b.Bytes(), nil
}

// Testing only
func (l *Log) Flush(ctx context.Context) error {
	return l.rq.Flush(ctx)
}

// Iterate in reverse until Checkpoint. Then iterate forward entil end of log.
func (l *Log) IterateFromCheckpoint() (iter.Seq[*record.Record], logpage.LogSequenceNumber, error) {
	// Currently stores in a list, but memory usage is potentially high.
	rcs := list.New()
	var lsn logpage.LogSequenceNumber

	for rc, err := range l.it.Reverse() {
		if err != nil {
			return nil, lsn, err
		}

		if rc.IsCheckpoint() {
			lsn = rc.LogSequenceNumber()
			break
		}

		rcs.PushBack(rc)
	}

	return iterator.Reverse[*record.Record](rcs), lsn, nil
}
