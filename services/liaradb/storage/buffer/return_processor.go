package buffer

import (
	"context"
	"iter"

	"github.com/liaradb/liaradb/storage/buffer/pool"
)

type returnProcessor struct {
	s *Storage
}

func newReturnProcessor(s *Storage) returnProcessor {
	return returnProcessor{s: s}
}

func (bp returnProcessor) Drain() iter.Seq[*pool.Buffer] {
	return bp.s.drain()
}

func (bp returnProcessor) GetBuffer(ctx context.Context) (*pool.Buffer, error) {
	return bp.s.getBufferFromReturns(ctx)
}

func (bp returnProcessor) Return(b *pool.Buffer) {
	bp.s.sendBufferToReturns(b)
}
