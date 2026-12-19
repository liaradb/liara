package node

import (
	"context"

	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/storage/recovery/logpage"
	"github.com/liaradb/liaradb/structure/log"
)

type headerAction struct {
	frid link.FileRecordID
	data []byte
	prev []byte
}

var _ action = (*headerAction)(nil)

func newHeaderAction(
	frid link.FileRecordID,
	data []byte,
	prev []byte,
) *headerAction {
	return &headerAction{
		frid: frid,
		data: data,
		prev: prev,
	}
}

func (a *headerAction) Log(ctx context.Context, l log.Log) (logpage.LogSequenceNumber, error) {
	return l.UpdateHeader(ctx, a.frid, a.data, a.prev)
}
