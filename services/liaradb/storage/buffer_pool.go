package storage

import (
	"context"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/queue"
	"github.com/liaradb/liaradb/util/async"
)

// TODO: Verify pool is filled up to max
type bufferPool struct {
	bufferSize  int16
	fs          filecache.FileSystem
	dir         string
	pinned      map[link.FileBlockID]*Buffer
	unpinned    queue.MapQueue[link.FileBlockID, *Buffer]
	bufferReqs  async.Handler[bufferQuery, *Buffer]
	dirtyBfReqs async.Handler[link.FileBlockID, dirtyResult]
	dirtyIDReqs async.Handler[struct{}, []link.FileBlockID]
	highWReqs   async.Handler[link.FileName, link.BlockID]
	returns     chan *Buffer
	max         int
	files       map[link.FileName]*File
}

func newBufferPool(fs filecache.FileSystem, max int, bs int16, dir string) bufferPool {
	return bufferPool{
		bufferSize:  bs,
		fs:          fs,
		dir:         dir,
		bufferReqs:  make(chan *bufferRequest),
		dirtyBfReqs: make(async.Handler[link.FileBlockID, dirtyResult]),
		dirtyIDReqs: make(async.Handler[struct{}, []link.FileBlockID]),
		highWReqs:   make(async.Handler[link.FileName, link.BlockID]),
		returns:     make(chan *Buffer, max),
		pinned:      make(map[link.FileBlockID]*Buffer, max),
		max:         max,
		files:       make(map[link.FileName]*File),
	}
}

// -----------------------
// External thread methods
// -----------------------

// External thread
func (bp *bufferPool) requestDirtyIDs(ctx context.Context) ([]link.FileBlockID, error) {
	return bp.dirtyIDReqs.Send(ctx, struct{}{})
}

// External thread
// Gets a dirty unpinned Buffer, already latched for reading
func (bp *bufferPool) requestDirtyBuffer(ctx context.Context, fbid link.FileBlockID) (*Buffer, bool, error) {
	r, err := bp.dirtyBfReqs.SendOrCancel(ctx, fbid, func(r dirtyResult, err error) {
		if err == nil && r.ok {
			r.buffer.Release()
		}
	})

	return r.buffer, r.ok, err
}

// External thread
func (bp *bufferPool) requestHighwater(ctx context.Context, fn link.FileName) (link.BlockID, error) {
	return bp.highWReqs.Send(ctx, fn)
}

// External thread
func (bp *bufferPool) request(ctx context.Context, q bufferQuery) (*Buffer, error) {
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

// External thread
// This is non-blocking as channel is the size of the total buffer count
func (bp *bufferPool) release(b *Buffer) {
	bp.returns <- b
}

// -----------------------
// Internal thread methods
// -----------------------

func (bp *bufferPool) Dir() string { return bp.dir }

// Testing only
func (bp *bufferPool) CountPinned() int {
	return len(bp.pinned)
}

// Testing only
func (bp *bufferPool) Count() int {
	return len(bp.pinned) + bp.unpinned.Count()
}

func (bp *bufferPool) Run(ctx context.Context) error {
	if err := bp.fs.MkDirAll(bp.dir); err != nil {
		return err
	}

	go bp.run(ctx)

	return nil
}

func (bp *bufferPool) run(ctx context.Context) {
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

func (bp *bufferPool) requestBuffer(r *bufferRequest) {
	fbid, next, err := r.Value().getBufferID(bp)
	if err != nil {
		r.Reply(nil, err)
	} else {
		r.Reply(bp.getBuffer(r.Context(), fbid, next))
	}
}

func (bp *bufferPool) getBuffer(ctx context.Context, fbid link.FileBlockID, next bool) (*Buffer, error) {
	if b, ok := bp.getLoaded(fbid); ok {
		return b, nil
	}

	return bp.getUnloaded(ctx, fbid, next)
}

func (bp *bufferPool) getLoaded(fbid link.FileBlockID) (*Buffer, bool) {
	if b, ok := bp.getPinned(fbid); ok {
		b.pin()
		return b, true
	}

	return bp.getUnpinned(fbid)
}

func (bp *bufferPool) getUnpinned(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := bp.unpinned.Remove(fbid)
	if ok {
		b.pin()
		bp.pinned[b.FileBlockID()] = b
	}
	return b, ok
}

func (bp *bufferPool) getUnloaded(ctx context.Context, fbid link.FileBlockID, next bool) (*Buffer, error) {
	b, err := bp.popAllocateOrWait(ctx)
	if err != nil {
		return nil, err
	}

	b.load(fbid, next)
	b.pin()
	bp.pinned[b.FileBlockID()] = b

	return b, nil
}

func (bp *bufferPool) getPinned(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := bp.pinned[fbid]
	return b, ok
}

func (bp *bufferPool) popAllocateOrWait(ctx context.Context) (*Buffer, error) {
	if b, ok := bp.popUnpinned(); ok {
		return b, nil
	}

	if b, ok := bp.allocate(); ok {
		return b, nil
	}

	return bp.waitForRelease(ctx)
}

func (bp *bufferPool) popUnpinned() (*Buffer, bool) {
	return bp.unpinned.Pop()
}

func (bp *bufferPool) allocate() (*Buffer, bool) {
	if bp.Count() >= bp.max {
		return nil, false
	}

	return newBuffer(bp, bp.bufferSize), true
}

func (bp *bufferPool) waitForRelease(ctx context.Context) (*Buffer, error) {
	for {
		b, err := bp.getReturn(ctx)
		if err != nil {
			return nil, err
		}

		if bp.unpinAfterRelease(b) {
			return b, nil
		}
	}
}

func (bp *bufferPool) getReturn(ctx context.Context) (*Buffer, error) {
	select {
	case b := <-bp.returns:
		return b, nil
	case <-ctx.Done():
		return nil, context.Canceled
	}
}

func (bp *bufferPool) unpinAfterRelease(b *Buffer) bool {
	if b.unpin() {
		delete(bp.pinned, b.FileBlockID())
		return true
	}
	return false
}

func (bp *bufferPool) requestDirtyAndLatch(r *async.Request[link.FileBlockID, dirtyResult]) {
	b, ok := bp.unpinned.RemoveDirty(r.Value())
	if ok {
		b.pin()
		bp.pinned[b.FileBlockID()] = b
		// Latch in this goroutine to prevent external writing
		b.RLatch()
	}
	r.Reply(dirtyResult{b, ok}, nil)
}

func (bp *bufferPool) getDirtyIDs(r *async.Request[struct{}, []link.FileBlockID]) {
	bp.drainReturns()
	r.Reply(bp.unpinned.DirtyKeys(), nil)
}

func (bp *bufferPool) getHighWater(r *async.Request[link.FileName, link.BlockID]) {
	r.Reply(bp.highWater(r.Value()))
}

func (bp *bufferPool) drainReturns() {
	for {
		select {
		case b := <-bp.returns:
			bp.returnBuffer(b)
		default:
			return
		}
	}
}

// Doesn't change FileBlockID
func (bp *bufferPool) returnBuffer(b *Buffer) {
	if b.unpin() {
		bp.moveToUnpinned(b)
	}
}

func (bp *bufferPool) moveToUnpinned(b *Buffer) {
	delete(bp.pinned, b.FileBlockID())
	bp.unpinned.Push(b.FileBlockID(), b)
}

func (bp *bufferPool) openFile(fn link.FileName) (*File, error) {
	f, ok := bp.files[fn]
	if ok {
		return f, nil
	}

	f, err := openFile(bp.fs, bp.dir, fn, bp.bufferSize)
	if err != nil {
		return nil, err
	}

	bp.files[fn] = f
	return f, nil
}

func (bp *bufferPool) highWater(fn link.FileName) (link.BlockID, error) {
	f, err := bp.openFile(fn)
	if err != nil {
		return 0, err
	}

	return f.HighWater(), nil
}

func (bp *bufferPool) nextBlockID(fn link.FileName) (link.BlockID, error) {
	f, err := bp.openFile(fn)
	if err != nil {
		return 0, err
	}

	return f.NextBlockID(), nil
}
