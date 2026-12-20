package keyvalue

import (
	"context"
	"iter"

	"github.com/liaradb/liaradb/application/infrastructure/indexed"
	"github.com/liaradb/liaradb/application/infrastructure/tablename"
	"github.com/liaradb/liaradb/encoder/serializer"
	"github.com/liaradb/liaradb/structure/btree/key"
)

type KeyValue struct {
	ic *indexed.IndexedCollection
}

func New(ic *indexed.IndexedCollection) *KeyValue {
	return &KeyValue{ic: ic}
}

func (kv *KeyValue) Get(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
	k key.Key,
) ([]byte, error) {
	r, err := kv.ic.GetByKey(ctx, tx, tn, k)
	if err != nil {
		return nil, err
	}

	return r.BytesAndRelease()
}

func (kv *KeyValue) List(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		for r, err := range kv.ic.List(ctx, tx, tn) {
			if err != nil {
				yield(nil, err)
				return
			}

			if d, err := r.BytesAndRelease(); !yield(d, err) || err != nil {
				return
			}
		}
	}
}

func (kv *KeyValue) Set(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
	k key.Key,
	w serializer.SizedSerializer,
) error {
	_, err := kv.ic.Insert(ctx, tx, tn, k, w)
	return err
}
