package storage

import (
	"context"
	"iter"

	"github.com/liaradb/liaradb/storage/pool"
)

type returnProcessor struct {
	s *Storage
}

func newReturnProcessor(s *Storage) returnProcessor {
	return returnProcessor{s: s}
}

func (bp returnProcessor) Drain() iter.Seq[*pool.Buffer] {
	return func(yield func(*pool.Buffer) bool) {
		for {
			select {
			case b := <-bp.s.returns:
				if !yield(b) {
					return
				}
			default:
				return
			}
		}
	}
}

func (bp returnProcessor) GetBuffer(ctx context.Context) (*pool.Buffer, error) {
	select {
	case b := <-bp.s.returns:
		return b, nil
	case <-ctx.Done():
		return nil, context.Canceled
	}
}

// This is non-blocking as channel is the size of the total buffer count
func (bp returnProcessor) Return(b *pool.Buffer) {
	bp.s.returns <- b
}
