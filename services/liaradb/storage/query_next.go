package storage

import "github.com/liaradb/liaradb/storage/link"

type queryNext struct {
	fileName link.FileName
}

func newQueryNext(fn link.FileName) bufferQuery {
	return queryNext{
		fileName: fn,
	}
}

func (q queryNext) getBufferID(s *Storage) (link.FileBlockID, bool) {
	return q.fileName.FileBlockID(s.highWater.incrementHighBlockID(q.fileName)), true
}
