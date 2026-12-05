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

func (q queryNext) getBufferID(s *bufferPool) (link.FileBlockID, bool, error) {
	bid, err := s.nextBlockID(q.fileName)
	if err != nil {
		return link.FileBlockID{}, true, err
	}

	return q.fileName.FileBlockID(bid), true, nil
}
