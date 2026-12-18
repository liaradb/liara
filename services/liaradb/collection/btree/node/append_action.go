package node

import (
	"context"

	"github.com/liaradb/liaradb/collection/log"
	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/storage/recovery/logpage"
)

type appendAction struct {
	frid link.FileRecordID
	data []byte
}

var _ action = (*appendAction)(nil)

func newAppendAction(
	frid link.FileRecordID,
	data []byte,
) *appendAction {
	return &appendAction{
		frid: frid,
		data: data,
	}
}

func (a *appendAction) Log(ctx context.Context, l log.Log) (logpage.LogSequenceNumber, error) {
	return l.Append(ctx, a.frid, a.data)
}
