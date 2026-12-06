package pool

import (
	"context"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/util/async"
)

// TODO: Verify pool is filled up to max
type BufferPool struct {
	m           Manager
	bufferReqs  async.Handler[BufferQuery, *Buffer]
	dirtyBfReqs async.Handler[link.FileBlockID, dirtyResult]
	dirtyIDReqs async.Handler[struct{}, []link.FileBlockID]
	highWReqs   async.Handler[link.FileName, link.BlockID]
}

func New(fs filecache.FileSystem, max int, bs int16, dir string) BufferPool {
	return BufferPool{
		m:           newManager(fs, max, bs, dir),
		bufferReqs:  make(chan *async.Request[BufferQuery, *Buffer]),
		dirtyBfReqs: make(async.Handler[link.FileBlockID, dirtyResult]),
		dirtyIDReqs: make(async.Handler[struct{}, []link.FileBlockID]),
		highWReqs:   make(async.Handler[link.FileName, link.BlockID]),
	}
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
func (bp *BufferPool) RequestBuffer(ctx context.Context, q BufferQuery) (*Buffer, error) {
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

	if err := b.loadOnce(); err != nil {
		return nil, err
	}

	ok = true
	return b, nil
}

func (bp *BufferPool) Run(ctx context.Context) error {
	if err := bp.m.MkDir(); err != nil {
		return err
	}

	go bp.run(ctx)

	return nil
}

// -----------------------
// Internal thread methods
// -----------------------

// Testing only
func (bp *BufferPool) CountPinned() int { return bp.m.CountPinned() }
func (bp *BufferPool) Count() int       { return bp.m.Count() }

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
		case b := <-bp.m.Returns():
			bp.returnBuffer(b)
		case <-ctx.Done():
			return
		}
	}
}

func (bp *BufferPool) requestBuffer(r *async.Request[BufferQuery, *Buffer]) {
	r.Reply(bp.m.getBuffer(r.Context(), r.Value()))
}

func (bp *BufferPool) requestDirtyAndLatch(r *async.Request[link.FileBlockID, dirtyResult]) {
	b, ok := bp.m.requestDirtyAndLatch(r.Value())
	r.Reply(dirtyResult{b, ok}, nil)
}

func (bp *BufferPool) getDirtyIDs(r *async.Request[struct{}, []link.FileBlockID]) {
	r.Reply(bp.m.getDirtyIDs(), nil)
}

func (bp *BufferPool) getHighWater(r *async.Request[link.FileName, link.BlockID]) {
	r.Reply(bp.m.HighWater(r.Value()))
}

// Doesn't change FileBlockID
func (bp *BufferPool) returnBuffer(b *Buffer) {
	bp.m.returnBuffer(b)
}
