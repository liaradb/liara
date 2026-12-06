package storage

import (
	"context"
	"iter"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/pool"
	"github.com/liaradb/liaradb/util/async"
)

type Storage struct {
	p           pool.Pool
	bufferReqs  async.Handler[pool.BufferQuery, *Buffer]
	dirtyBfReqs async.Handler[link.FileBlockID, dirtyResult]
	dirtyIDReqs async.Handler[struct{}, []link.FileBlockID]
	highWReqs   async.Handler[link.FileName, link.BlockID]
	returns     chan *Buffer
}

type Buffer = pool.Buffer

func New(fs filecache.FileSystem, max int, bs int16, dir string) *Storage {
	s := Storage{
		bufferReqs:  make(chan *async.Request[pool.BufferQuery, *Buffer]),
		dirtyBfReqs: make(async.Handler[link.FileBlockID, dirtyResult]),
		dirtyIDReqs: make(async.Handler[struct{}, []link.FileBlockID]),
		highWReqs:   make(async.Handler[link.FileName, link.BlockID]),
		returns:     make(chan *Buffer, max),
	}
	s.p = pool.New(fs, max, bs, dir, &s)
	return &s
}

func (s *Storage) Run(ctx context.Context) error {
	if err := s.p.MkDir(); err != nil {
		return err
	}

	go s.run(ctx)

	return nil
}

func (s *Storage) FlushUnpinned(ctx context.Context) error {
	fbids, err := s.RequestDirtyIDs(ctx)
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
	b, ok, err := s.RequestDirtyBuffer(ctx, fbid)
	if !ok || err != nil {
		return ok, err
	}

	defer b.Release()
	defer b.RUnlatch()

	return true, b.Flush()
}

func (s *Storage) Highwater(ctx context.Context, fn link.FileName) (link.BlockID, error) {
	return s.RequestHighwater(ctx, fn)
}

func (s *Storage) Request(ctx context.Context, fbid link.FileBlockID) (*Buffer, error) {
	return s.RequestBuffer(ctx, pool.NewQueryByID(fbid))
}

func (s *Storage) RequestCurrent(ctx context.Context, fn link.FileName) (*Buffer, error) {
	return s.RequestBuffer(ctx, pool.NewQueryCurrent(fn))
}

func (s *Storage) RequestNext(ctx context.Context, fn link.FileName) (*Buffer, error) {
	return s.RequestBuffer(ctx, pool.NewQueryNext(fn))
}

// Buffer Pool Methods

// External thread
func (bp *Storage) RequestDirtyIDs(ctx context.Context) ([]link.FileBlockID, error) {
	return bp.dirtyIDReqs.Send(ctx, struct{}{})
}

// External thread
// Gets a dirty unpinned Buffer, already latched for reading
func (bp *Storage) RequestDirtyBuffer(ctx context.Context, fbid link.FileBlockID) (*Buffer, bool, error) {
	r, err := bp.dirtyBfReqs.SendOrCancel(ctx, fbid, func(r dirtyResult, err error) {
		if err == nil && r.ok {
			r.buffer.Release()
		}
	})

	return r.buffer, r.ok, err
}

// External thread
func (bp *Storage) RequestHighwater(ctx context.Context, fn link.FileName) (link.BlockID, error) {
	return bp.highWReqs.Send(ctx, fn)
}

// External thread
func (bp *Storage) RequestBuffer(ctx context.Context, q pool.BufferQuery) (*Buffer, error) {
	b, err := bp.bufferReqs.SendOrCancel(ctx, q, func(b *Buffer, err error) {
		if err == nil {
			// This will leak if we have a buffer, but the request is cancelled
			b.Release()
		}
	})
	if err != nil {
		return nil, err
	}

	ok := false
	defer func() {
		if !ok {
			b.Release()
		}
	}()

	if err := b.Load(); err != nil {
		return nil, err
	}

	ok = true
	return b, nil
}

// -----------------------
// Internal thread methods
// -----------------------

// Testing only
func (bp *Storage) CountPinned() int { return bp.p.CountPinned() }
func (bp *Storage) Count() int       { return bp.p.Count() }

func (bp *Storage) run(ctx context.Context) {
	for {
		select {
		case r := <-bp.bufferReqs:
			bp.requestBuffer(r)
		case r := <-bp.dirtyBfReqs:
			bp.requestDirtyAndLatch(r)
		case r := <-bp.dirtyIDReqs:
			bp.getDirtyIDs(r)
		case r := <-bp.highWReqs:
			bp.getHighWater(r)
		case b := <-bp.returns:
			bp.returnBuffer(b)
		case <-ctx.Done():
			return
		}
	}
}

func (bp *Storage) requestBuffer(r *async.Request[pool.BufferQuery, *Buffer]) {
	r.Reply(bp.p.GetBuffer(r.Context(), r.Value()))
}

func (bp *Storage) requestDirtyAndLatch(r *async.Request[link.FileBlockID, dirtyResult]) {
	b, ok := bp.p.RequestDirtyAndLatch(r.Value())
	r.Reply(dirtyResult{b, ok}, nil)
}

func (bp *Storage) getDirtyIDs(r *async.Request[struct{}, []link.FileBlockID]) {
	r.Reply(bp.p.GetDirtyIDs(), nil)
}

func (bp *Storage) getHighWater(r *async.Request[link.FileName, link.BlockID]) {
	r.Reply(bp.p.HighWater(r.Value()))
}

// Doesn't change FileBlockID
func (bp *Storage) returnBuffer(b *Buffer) {
	bp.p.ReturnBuffer(b)
}

func (bp *Storage) Drain() iter.Seq[*pool.Buffer] {
	return func(yield func(*pool.Buffer) bool) {
		for {
			select {
			case b := <-bp.returns:
				if !yield(b) {
					return
				}
			default:
				return
			}
		}
	}
}

func (bp *Storage) GetBuffer(ctx context.Context) (*pool.Buffer, error) {
	select {
	case b := <-bp.returns:
		return b, nil
	case <-ctx.Done():
		return nil, context.Canceled
	}
}

func (bp *Storage) Return(b *pool.Buffer) {
	bp.returns <- b
}
