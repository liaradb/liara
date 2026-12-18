package pool

import "github.com/liaradb/liaradb/storage/buffer/link"

type queryNext struct {
	fileName link.FileName
}

func NewQueryNext(fn link.FileName) BufferQuery {
	return queryNext{
		fileName: fn,
	}
}

func (q queryNext) getBufferID(p *Pool) (link.FileBlockID, bool, error) {
	bid, err := p.nextBlockID(q.fileName)
	if err != nil {
		return link.FileBlockID{}, true, err
	}

	return q.fileName.FileBlockID(bid), true, nil
}
