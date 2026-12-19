package replay

import (
	"context"
	"iter"

	"github.com/liaradb/liaradb/encoder/fixedbuffer"
	"github.com/liaradb/liaradb/encoder/page"
	"github.com/liaradb/liaradb/storage/buffer"
	"github.com/liaradb/liaradb/storage/recovery/logpage"
	"github.com/liaradb/liaradb/storage/transaction/log"
	"github.com/liaradb/liaradb/storage/transaction/record"
	"github.com/liaradb/liaradb/structure/btree/node"
	heaprecord "github.com/liaradb/liaradb/structure/heap/record"
	"github.com/liaradb/liaradb/structure/tablename"
	"github.com/liaradb/liaradb/util/set"
)

type Replay struct {
	s     *buffer.Storage
	log   *log.Log
	txIDs set.Set[record.TransactionID]
}

func NewReplay(
	s *buffer.Storage,
	log *log.Log,
) *Replay {
	return &Replay{
		s:   s,
		log: log,
	}
}

func (re *Replay) Recover(ctx context.Context) (bool, logpage.LogSequenceNumber, error) {
	it, lsn, err := re.log.IterateFromCheckpoint()
	if err != nil {
		return false, lsn, err
	}

	recovered := false
	for r := range it {
		if err := re.recoverRecord(ctx, r); err != nil {
			return false, lsn, err
		}
		recovered = true
	}

	return recovered, lsn, nil
}

func (re *Replay) recoverRecord(ctx context.Context, r *record.Record) error {
	switch r.Action() {
	case record.ActionShutdown:
		return nil
	case record.ActionRecover:
		return nil
	case record.ActionCheckpoint:
		return re.recoverCheckpoint(r)
	case record.ActionStart:
		return re.recoverStart(r)
	case record.ActionCommit:
		return re.recoverCommit()
	case record.ActionAppend:
		return re.recoverAppend(ctx, r)
	case record.ActionInsert:
		return re.recoverInsert(ctx, r)
	case record.ActionUpdateHeader:
		return re.recoverUpdateHeader(ctx, r)
	case record.ActionRemove:
		return re.recoverRemove(ctx, r)
	case record.ActionClear:
		return re.recordClear(ctx, r)
	case record.ActionRollback:
		return re.recoverRollback()
	case record.ActionUpdate:
		return re.recoverUpdate(ctx, r)
	default:
		return ErrActionUnknown
	}
}

func (re *Replay) recoverCheckpoint(r *record.Record) error {
	for txID := range re.txIDsFromData(r.Data()) {
		re.txIDs.Add(txID)
	}
	return nil
}

func (*Replay) txIDsFromData(
	data []byte,
) iter.Seq2[record.TransactionID, error] {
	return func(yield func(record.TransactionID, error) bool) {
		b := fixedbuffer.NewFromSlice(data)
		for range len(data) / record.TransactionIDSize {
			txID := record.TransactionID{}
			err := txID.Read(b)
			if !yield(txID, err) || err != nil {
				return
			}
		}
	}
}

func (re *Replay) recoverStart(r *record.Record) error {
	re.txIDs.Remove(r.TransactionID())
	return nil
}

func (re *Replay) recoverCommit() error {
	return nil
}

func (re *Replay) recoverAppend(ctx context.Context, r *record.Record) error {
	b, err := re.s.Request(ctx, r.FileRecordID().FileBlockID())
	if err != nil {
		return err
	}

	defer b.Release()

	p := re.getPage(r, b)
	if re.skipLSN(r, p) {
		return nil
	}

	p.RecoverAppend(r.Data())
	return nil
}

func (re *Replay) recoverInsert(ctx context.Context, r *record.Record) error {
	b, err := re.s.Request(ctx, r.FileRecordID().FileBlockID())
	if err != nil {
		return err
	}

	defer b.Release()

	p := re.getPage(r, b)
	if re.skipLSN(r, p) {
		return nil
	}

	p.RecoverInsert(r.FileRecordID().SlotID(), r.Data())
	return nil
}

func (re *Replay) recoverUpdateHeader(ctx context.Context, r *record.Record) error {
	b, err := re.s.Request(ctx, r.FileRecordID().FileBlockID())
	if err != nil {
		return err
	}

	defer b.Release()

	p := re.getPage(r, b)
	if re.skipLSN(r, p) {
		return nil
	}

	p.RecoverHeader(r.Data())
	return nil
}

func (re *Replay) recoverRemove(ctx context.Context, r *record.Record) error {
	b, err := re.s.Request(ctx, r.FileRecordID().FileBlockID())
	if err != nil {
		return err
	}

	defer b.Release()

	p := re.getPage(r, b)
	if re.skipLSN(r, p) {
		return nil
	}

	// TODO: Run remove method
	return nil
}

func (re *Replay) recoverUpdate(ctx context.Context, r *record.Record) error {
	b, err := re.s.Request(ctx, r.FileRecordID().FileBlockID())
	if err != nil {
		return err
	}

	defer b.Release()

	p := re.getPage(r, b)
	if re.skipLSN(r, p) {
		return nil
	}

	p.RecoverUpdate(r.FileRecordID().SlotID(), r.Data())
	return nil
}

func (re *Replay) recordClear(ctx context.Context, r *record.Record) error {
	b, err := re.s.Request(ctx, r.FileRecordID().FileBlockID())
	if err != nil {
		return err
	}

	defer b.Release()

	p := re.getPage(r, b)
	if re.skipLSN(r, p) {
		return nil
	}

	p.RecoverClear()
	return nil
}

func (re *Replay) recoverRollback() error {
	return nil
}

// TODO: Don't reference structure
func (re *Replay) getPage(r *record.Record, b *buffer.Buffer) *page.Page {
	if tablename.IsBTree(r.FileRecordID().FileBlockID().FileName().String()) {
		return heaprecord.NewPage(b.Raw()).Page
	}

	return page.NewFromSlice(b.Raw(), node.HeaderSize, 0)
}

func (re *Replay) skipLSN(r *record.Record, p *page.Page) bool {
	return p.TrackingID() >= r.LogSequenceNumber().Value()
}
