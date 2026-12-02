package flushbufferpool

import (
	"sync"

	"github.com/liaradb/liaradb/storage"
	"github.com/liaradb/liaradb/storage/link"
)

type FlushBufferPool struct {
	pool sync.Pool
}

func New(s *storage.Storage, size int) *FlushBufferPool {
	return &FlushBufferPool{
		pool: sync.Pool{New: func() any {
			return newFlushBuffer(s, size)
		}},
	}
}

func (pl *FlushBufferPool) Get(id link.FileBlockID, data []byte) *FlushBuffer {
	fb := pl.pool.Get().(*FlushBuffer)
	fb.copy(id, data)
	return fb
}

func (pl *FlushBufferPool) Put(p *FlushBuffer) {
	pl.pool.Put(p)
}
