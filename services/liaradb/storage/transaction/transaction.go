package transaction

import (
	"context"
	"slices"

	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/recovery/logpage"
	"github.com/liaradb/liaradb/storage/transaction/bufferlist"
	"github.com/liaradb/liaradb/storage/transaction/locktable"
	"github.com/liaradb/liaradb/storage/transaction/log"
	"github.com/liaradb/liaradb/storage/transaction/record"
)

type Transaction struct {
	id             record.TransactionID
	log            *log.Log
	bufferList     *bufferlist.BufferList
	concurrencyMgr *locktable.ConcurrencyMgr[ItemID]
	manager        *Manager
	undoRecords    []*undoRecord
}

type undoRecord struct {
	lsn logpage.LogSequenceNumber
	*record.Record
}

// TODO: Don't recreate Records here
func newUndoRecord(
	txid record.TransactionID,
	lsn logpage.LogSequenceNumber,
	frid link.FileRecordID,
	action record.Action,
	data []byte,
	prev []byte,
) *undoRecord {
	return &undoRecord{
		lsn:    lsn,
		Record: record.New(txid, frid, action, data, prev),
	}
}

func newTransaction(
	id record.TransactionID,
	log *log.Log,
	bufferList *bufferlist.BufferList,
	concurrencyMgr *locktable.ConcurrencyMgr[ItemID],
	manager *Manager,
) *Transaction {
	return &Transaction{
		id:             id,
		log:            log,
		bufferList:     bufferList,
		concurrencyMgr: concurrencyMgr,
		manager:        manager,
	}
}

func (t *Transaction) ID() record.TransactionID { return t.id }

func (t *Transaction) XLock(
	ctx context.Context,
	store string,
	id string,
) error {
	return t.concurrencyMgr.XLock(ctx, newItemID(store, id))
}

func (t *Transaction) SLock(
	ctx context.Context,
	store string,
	id string,
) error {
	return t.concurrencyMgr.SLock(ctx, newItemID(store, id))
}

func (t *Transaction) Run(
	ctx context.Context,
	f func() error,
) error {
	_, err := t.run(ctx, func() (any, error) {
		return struct{}{}, f()
	})
	if err != nil {
		return errTransactionFailed(t.id, err)
	}

	return nil
}

func (t *Transaction) RunResult[R any](
	ctx context.Context,
	f func() (R, error),
) (R, error) {
	r, err := t.run(ctx, func() (R, error) {
		return f()
	})
	if err != nil {
		return r, errTransactionFailed(t.id, err)
	}

	return r, nil
}

func (t *Transaction) run[R any](
	ctx context.Context,
	f func() (R, error),
) (R, error) {
	_, err := t.log.Start(ctx, t.id)
	if err != nil {
		var r R
		return r, err
	}

	defer t.Release()

	r, err := f()
	if err != nil {
		if err := t.rollback(ctx); err != nil {
			return r, err
		}

		return r, err
	}

	return r, t.commit(ctx)
}

func (t *Transaction) Release() {
	t.concurrencyMgr.Release()
	t.bufferList.Release()
	t.manager.End(t.id)
}

func (t *Transaction) commit(ctx context.Context) error {
	_, err := t.log.Commit(ctx, t.id)
	return err
}

func (t *Transaction) rollback(ctx context.Context) error {
	if _, err := t.log.Rollback(ctx, t.id); err != nil {
		return err
	}

	for _, ur := range slices.Backward(t.undoRecords) {
		if err := t.revert(ur); err != nil {
			return err
		}
	}

	return nil
}

func (t *Transaction) revert(ur *undoRecord) error {
	b, ok := t.bufferList.Get(ur.FileRecordID().FileBlockID())
	if !ok {
		return errTransactionFailed(t.id, ErrUnableToRevert)
	}

	p := t.manager.getPage(ur.FileRecordID(), b.Raw())
	switch ur.Action() {
	case record.ActionAppend:
		p.RevertAppend()
	case record.ActionClear:
	case record.ActionInsert:
	case record.ActionRemove:
	case record.ActionUpdate:
	case record.ActionUpdateHeader:
	}

	return nil
}

func (t *Transaction) Append(
	ctx context.Context,
	frid link.FileRecordID,
	data []byte,
) (logpage.LogSequenceNumber, error) {
	lsn, err := t.log.Append(ctx, t.id, frid, data)
	if err == nil {
		t.undoRecords = append(t.undoRecords,
			newUndoRecord(t.id, lsn, frid, record.ActionAppend, data, nil))
	}

	return lsn, err
}

func (t *Transaction) Insert(
	ctx context.Context,
	frid link.FileRecordID,
	data []byte,
) (logpage.LogSequenceNumber, error) {
	lsn, err := t.log.Insert(ctx, t.id, frid, data)
	if err == nil {
		t.undoRecords = append(t.undoRecords,
			newUndoRecord(t.id, lsn, frid, record.ActionInsert, data, nil))
	}

	return lsn, err
}

func (t *Transaction) Update(
	ctx context.Context,
	frid link.FileRecordID,
	data []byte,
	prev []byte,
) (logpage.LogSequenceNumber, error) {
	lsn, err := t.log.Update(ctx, t.id, frid, data, prev)
	if err == nil {
		t.undoRecords = append(t.undoRecords,
			newUndoRecord(t.id, lsn, frid, record.ActionUpdate, data, prev))
	}

	return lsn, err
}

func (t *Transaction) Clear(
	ctx context.Context,
	frid link.FileRecordID,
	prev []byte,
) (logpage.LogSequenceNumber, error) {
	lsn, err := t.log.Clear(ctx, t.id, frid, prev)
	if err == nil {
		t.undoRecords = append(t.undoRecords,
			newUndoRecord(t.id, lsn, frid, record.ActionClear, nil, prev))
	}

	return lsn, err
}

func (t *Transaction) UpdateHeader(
	ctx context.Context,
	frid link.FileRecordID,
	data []byte,
	prev []byte,
) (logpage.LogSequenceNumber, error) {
	lsn, err := t.log.UpdateHeader(ctx, t.id, frid, data, prev)
	if err == nil {
		t.undoRecords = append(t.undoRecords,
			newUndoRecord(t.id, lsn, frid, record.ActionUpdateHeader, data, prev))
	}

	return lsn, err
}

func (t *Transaction) Pin(ctx context.Context, fbid link.FileBlockID) (*bufferlist.Buffer, error) {
	return t.bufferList.Pin(ctx, fbid)
}

func (t *Transaction) PinCurrent(ctx context.Context, fn link.FileName) (*bufferlist.Buffer, error) {
	return t.bufferList.PinCurrent(ctx, fn)
}

func (t *Transaction) PinNext(ctx context.Context, fn link.FileName) (*bufferlist.Buffer, error) {
	return t.bufferList.PinNext(ctx, fn)
}
