package pool

import "github.com/liaradb/liaradb/storage/link"

type queryNext struct {
	fileName link.FileName
}

func NewQueryNext(fn link.FileName) bufferQuery {
	return queryNext{
		fileName: fn,
	}
}

func (q queryNext) getBufferID(s *Manager) (link.FileBlockID, bool, error) {
	bid, err := s.NextBlockID(q.fileName)
	if err != nil {
		return link.FileBlockID{}, true, err
	}

	return q.fileName.FileBlockID(bid), true, nil
}
