package storage

import (
	"context"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/pool"
)

// TODO: Verify pool is filled up to max
type Storage struct {
	bufferPool BufferPool
}

type Buffer = pool.Buffer

func New(fs filecache.FileSystem, max int, bs int16, dir string) *Storage {
	return &Storage{
		bufferPool: newBufferPool(fs, max, bs, dir),
	}
}

func (s *Storage) Run(ctx context.Context) error {
	return s.bufferPool.Run(ctx)
}

// Testing only
// This is unsafe while the bufferPool is running
func (s *Storage) CountPinned() int { return s.bufferPool.CountPinned() }

func (s *Storage) FlushUnpinned(ctx context.Context) error {
	fbids, err := s.bufferPool.RequestDirtyIDs(ctx)
	if err != nil {
		return err
	}

	for _, fbid := range fbids {
		if ok, err := s.flushUnpinnedBuffer(ctx, fbid); err != nil {
			return err
		} else if !ok {
			continue
		}
	}

	return nil
}

func (s *Storage) flushUnpinnedBuffer(ctx context.Context, fbid link.FileBlockID) (bool, error) {
	b, ok, err := s.bufferPool.RequestDirtyBuffer(ctx, fbid)
	if !ok || err != nil {
		return ok, err
	}

	defer b.Release()
	defer b.RUnlatch()

	return true, b.Flush()
}

func (s *Storage) Highwater(ctx context.Context, fn link.FileName) (link.BlockID, error) {
	return s.bufferPool.RequestHighwater(ctx, fn)
}

func (s *Storage) Request(ctx context.Context, fbid link.FileBlockID) (*Buffer, error) {
	return s.bufferPool.RequestBuffer(ctx, pool.NewQueryByID(fbid))
}

func (s *Storage) RequestCurrent(ctx context.Context, fn link.FileName) (*Buffer, error) {
	return s.bufferPool.RequestBuffer(ctx, pool.NewQueryCurrent(fn))
}

func (s *Storage) RequestNext(ctx context.Context, fn link.FileName) (*Buffer, error) {
	return s.bufferPool.RequestBuffer(ctx, pool.NewQueryNext(fn))
}
