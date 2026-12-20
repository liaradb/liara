package idempotency

import (
	"context"
	"errors"
	"iter"

	"github.com/liaradb/liaradb/application/domain/entity"
	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/application/infrastructure/indexed"
	"github.com/liaradb/liaradb/application/infrastructure/tablename"
	"github.com/liaradb/liaradb/structure/btree"
	"github.com/liaradb/liaradb/structure/btree/key"
	"github.com/liaradb/liaradb/structure/heap/record"
)

type Idempotency struct {
	ic *indexed.IndexedCollection
}

func New(ic *indexed.IndexedCollection) *Idempotency {
	return &Idempotency{ic: ic}
}

func (i *Idempotency) Get(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
	rqid value.RequestID,
) (*entity.RequestLog, error) {
	k := key.NewKey(rqid.Bytes())
	r, err := i.ic.GetByKey(ctx, tx, tn, k)
	if err != nil {
		return nil, err
	}

	return i.readRequestLog(r)
}

func (i *Idempotency) List(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
) iter.Seq2[*entity.RequestLog, error] {
	return func(yield func(*entity.RequestLog, error) bool) {
		for r, err := range i.ic.List(ctx, tx, tn) {
			if err != nil {
				yield(nil, err)
				return
			}

			if e, err := i.readRequestLog(r); !yield(e, err) || err != nil {
				return
			}
		}
	}
}

func (*Idempotency) readRequestLog(r *record.Record) (*entity.RequestLog, error) {
	defer r.Release()

	rl := entity.RequestLog{}
	return &rl, rl.Read(r)
}

func (i *Idempotency) Insert(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
	rqid value.RequestID,
	e *entity.RequestLog,
) error {
	k := key.NewKey(rqid.Bytes())
	_, err := i.ic.Insert(ctx, tx, tn, k, e)
	return err
}

func (i *Idempotency) Test(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
	rqid value.RequestID,
) (bool, error) {
	k := key.NewKey(rqid.Bytes())
	if err := tx.SLock(ctx, tn.String(), k.String()); err != nil {
		return false, err
	}

	c := btree.NewCursor(tx)
	_, err := c.Search(ctx, tn.Index(0), k)
	if errors.Is(err, btree.ErrNotFound) {
		return true, nil
	}

	return false, err
}
