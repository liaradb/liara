package pool

import "github.com/liaradb/liaradb/storage/buffer/link"

type queryCurrent struct {
	fileName link.FileName
}

func NewQueryCurrent(fn link.FileName) BufferQuery {
	return queryCurrent{
		fileName: fn,
	}
}

func (q queryCurrent) getBufferID(p *Pool) (link.FileBlockID, bool, error) {
	bid, err := p.HighWater(q.fileName)
	if err != nil {
		return link.FileBlockID{}, false, err
	}

	return q.fileName.FileBlockID(bid), false, nil
}
