package node

import (
	"context"

	"github.com/liaradb/liaradb/collection/log"
	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/storage/recovery/logpage"
)

type insertAction struct {
	frid link.FileRecordID
	data []byte
}

var _ action = (*insertAction)(nil)

func newInsertAction(
	frid link.FileRecordID,
	data []byte,
) *insertAction {
	return &insertAction{
		frid: frid,
		data: data,
	}
}

func (a *insertAction) Log(ctx context.Context, l log.Log) (logpage.LogSequenceNumber, error) {
	return l.Insert(ctx, a.frid, a.data)
}
