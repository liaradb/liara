package storage

import "github.com/liaradb/liaradb/storage/link"

type queryCurrent struct {
	fileName link.FileName
}

func newQueryCurrent(fn link.FileName) bufferQuery {
	return queryCurrent{
		fileName: fn,
	}
}

func (q queryCurrent) getBufferID(s *bufferPool) (link.FileBlockID, bool, error) {
	bid, err := s.highWater(q.fileName)
	if err != nil {
		return link.FileBlockID{}, false, err
	}

	return q.fileName.FileBlockID(bid), false, nil
}
