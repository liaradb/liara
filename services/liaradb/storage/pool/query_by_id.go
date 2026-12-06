package pool

import (
	"github.com/liaradb/liaradb/storage/link"
)

type queryByID struct {
	fbid link.FileBlockID
}

func NewQueryByID(fbid link.FileBlockID) BufferQuery {
	return queryByID{
		fbid: fbid,
	}
}

func (q queryByID) getBufferID(*Manager) (link.FileBlockID, bool, error) {
	return q.fbid, false, nil
}
