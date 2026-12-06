package storage

import (
	"context"
	"iter"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/pool"
	"github.com/liaradb/liaradb/util/async"
)

type BufferPool struct {
	p           pool.Pool
	bufferReqs  async.Handler[pool.BufferQuery, *Buffer]
	dirtyBfReqs async.Handler[link.FileBlockID, dirtyResult]
	dirtyIDReqs async.Handler[struct{}, []link.FileBlockID]
	highWReqs   async.Handler[link.FileName, link.BlockID]
	returns     chan *Buffer
}

func newBufferPool(fs filecache.FileSystem, max int, bs int16, dir string) BufferPool {
	bp := BufferPool{
		bufferReqs:  make(chan *async.Request[pool.BufferQuery, *Buffer]),
		dirtyBfReqs: make(async.Handler[link.FileBlockID, dirtyResult]),
		dirtyIDReqs: make(async.Handler[struct{}, []link.FileBlockID]),
		highWReqs:   make(async.Handler[link.FileName, link.BlockID]),
		returns:     make(chan *Buffer, max),
	}
	bp.p = pool.New(fs, max, bs, dir, &bp)
	return bp
}

// -----------------------
// External thread methods
// -----------------------

// External thread
func (bp *BufferPool) RequestDirtyIDs(ctx context.Context) ([]link.FileBlockID, error) {
	return bp.dirtyIDReqs.Send(ctx, struct{}{})
}

// External thread
// Gets a dirty unpinned Buffer, already latched for reading
func (bp *BufferPool) RequestDirtyBuffer(ctx context.Context, fbid link.FileBlockID) (*Buffer, bool, error) {
	r, err := bp.dirtyBfReqs.SendOrCancel(ctx, fbid, func(r dirtyResult, err error) {
		if err == nil && r.ok {
			r.buffer.Release()
		}
	})

	return r.buffer, r.ok, err
}

// External thread
func (bp *BufferPool) RequestHighwater(ctx context.Context, fn link.FileName) (link.BlockID, error) {
	return bp.highWReqs.Send(ctx, fn)
}

// External thread
func (bp *BufferPool) RequestBuffer(ctx context.Context, q pool.BufferQuery) (*Buffer, error) {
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

func (bp *BufferPool) Run(ctx context.Context) error {
	if err := bp.p.MkDir(); err != nil {
		return err
	}

	go bp.run(ctx)

	return nil
}

// -----------------------
// Internal thread methods
// -----------------------

// Testing only
func (bp *BufferPool) CountPinned() int { return bp.p.CountPinned() }
func (bp *BufferPool) Count() int       { return bp.p.Count() }

func (bp *BufferPool) run(ctx context.Context) {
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

func (bp *BufferPool) requestBuffer(r *async.Request[pool.BufferQuery, *Buffer]) {
	r.Reply(bp.p.GetBuffer(r.Context(), r.Value()))
}

func (bp *BufferPool) requestDirtyAndLatch(r *async.Request[link.FileBlockID, dirtyResult]) {
	b, ok := bp.p.RequestDirtyAndLatch(r.Value())
	r.Reply(dirtyResult{b, ok}, nil)
}

func (bp *BufferPool) getDirtyIDs(r *async.Request[struct{}, []link.FileBlockID]) {
	r.Reply(bp.p.GetDirtyIDs(), nil)
}

func (bp *BufferPool) getHighWater(r *async.Request[link.FileName, link.BlockID]) {
	r.Reply(bp.p.HighWater(r.Value()))
}

// Doesn't change FileBlockID
func (bp *BufferPool) returnBuffer(b *Buffer) {
	bp.p.ReturnBuffer(b)
}

func (bp *BufferPool) Drain() iter.Seq[*pool.Buffer] {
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

func (bp *BufferPool) GetBuffer(ctx context.Context) (*pool.Buffer, error) {
	select {
	case b := <-bp.returns:
		return b, nil
	case <-ctx.Done():
		return nil, context.Canceled
	}
}

func (bp *BufferPool) Return(b *pool.Buffer) {
	bp.returns <- b
}
