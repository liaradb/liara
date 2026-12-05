package storage

import "github.com/liaradb/liaradb/storage/link"

type queryByID struct {
	fbid link.FileBlockID
}

func newQueryByID(fbid link.FileBlockID) bufferQuery {
	return queryByID{
		fbid: fbid,
	}
}

func (q queryByID) getBufferID(*bufferPool) (link.FileBlockID, bool, error) {
	return q.fbid, false, nil
}
