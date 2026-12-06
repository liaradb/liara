package pool

import "github.com/liaradb/liaradb/storage/link"

type queryCurrent struct {
	fileName link.FileName
}

func NewQueryCurrent(fn link.FileName) BufferQuery {
	return queryCurrent{
		fileName: fn,
	}
}

func (q queryCurrent) getBufferID(s *Manager) (link.FileBlockID, bool, error) {
	bid, err := s.HighWater(q.fileName)
	if err != nil {
		return link.FileBlockID{}, false, err
	}

	return q.fileName.FileBlockID(bid), false, nil
}
