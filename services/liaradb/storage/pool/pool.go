package pool

import (
	"context"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/queue"
)

// TODO: Verify pool is filled up to max
type Pool struct {
	bufferSize int16
	fs         filecache.FileSystem
	dir        string
	pinned     map[link.FileBlockID]*Buffer
	unpinned   queue.MapQueue[link.FileBlockID, *Buffer]
	returns    chan *Buffer
	max        int
	files      map[link.FileName]*File
}

func newPool(fs filecache.FileSystem, max int, bs int16, dir string) Pool {
	return Pool{
		bufferSize: bs,
		fs:         fs,
		dir:        dir,
		returns:    make(chan *Buffer, max),
		pinned:     make(map[link.FileBlockID]*Buffer, max),
		max:        max,
		files:      make(map[link.FileName]*File),
	}
}

// -----------------------
// External thread methods
// -----------------------

// External thread
// This is non-blocking as channel is the size of the total buffer count
func (p *Pool) release(b *Buffer) {
	p.returns <- b
}

// -----------------------
// Internal thread methods
// -----------------------

func (p *Pool) Dir() string             { return p.dir }
func (p *Pool) Returns() <-chan *Buffer { return p.returns }

// Testing only
func (p *Pool) CountPinned() int {
	return len(p.pinned)
}

// Testing only
func (p *Pool) Count() int {
	return len(p.pinned) + p.unpinned.Count()
}

func (p *Pool) MkDir() error {
	return p.fs.MkDirAll(p.dir)
}

func (p *Pool) getBuffer(ctx context.Context, q BufferQuery) (*Buffer, error) {
	fbid, next, err := q.getBufferID(p)
	if err != nil {
		return nil, err
	}

	if b, ok := p.getLoaded(fbid); ok {
		return b, nil
	}

	return p.getUnloaded(ctx, fbid, next)
}

func (p *Pool) getLoaded(fbid link.FileBlockID) (*Buffer, bool) {
	if b, ok := p.getPinned(fbid); ok {
		b.pin()
		return b, true
	}

	return p.getUnpinned(fbid)
}

func (p *Pool) getUnpinned(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := p.unpinned.Remove(fbid)
	if ok {
		b.pin()
		p.pinned[b.FileBlockID()] = b
	}
	return b, ok
}

func (p *Pool) getUnloaded(ctx context.Context, fbid link.FileBlockID, next bool) (*Buffer, error) {
	b, err := p.popAllocateOrWait(ctx)
	if err != nil {
		return nil, err
	}

	b.load(fbid, next)
	b.pin()
	p.pinned[b.FileBlockID()] = b

	return b, nil
}

func (p *Pool) getPinned(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := p.pinned[fbid]
	return b, ok
}

func (p *Pool) popAllocateOrWait(ctx context.Context) (*Buffer, error) {
	if b, ok := p.popUnpinned(); ok {
		return b, nil
	}

	if b, ok := p.allocate(); ok {
		return b, nil
	}

	return p.waitForRelease(ctx)
}

func (p *Pool) popUnpinned() (*Buffer, bool) {
	return p.unpinned.Pop()
}

func (p *Pool) allocate() (*Buffer, bool) {
	if p.Count() >= p.max {
		return nil, false
	}

	return newBuffer(p, p.bufferSize), true
}

func (p *Pool) waitForRelease(ctx context.Context) (*Buffer, error) {
	for {
		b, err := p.getReturn(ctx)
		if err != nil {
			return nil, err
		}

		if p.unpinAfterRelease(b) {
			return b, nil
		}
	}
}

func (p *Pool) getReturn(ctx context.Context) (*Buffer, error) {
	select {
	case b := <-p.returns:
		return b, nil
	case <-ctx.Done():
		return nil, context.Canceled
	}
}

func (p *Pool) unpinAfterRelease(b *Buffer) bool {
	if b.unpin() {
		delete(p.pinned, b.FileBlockID())
		return true
	}
	return false
}

func (p *Pool) requestDirtyAndLatch(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := p.unpinned.RemoveDirty(fbid)
	if ok {
		b.pin()
		p.pinned[b.FileBlockID()] = b
		// Latch in this goroutine to prevent external writing
		b.RLatch()
	}
	return b, ok
}

func (p *Pool) getDirtyIDs() []link.FileBlockID {
	p.drainReturns()
	return p.unpinned.DirtyKeys()
}

func (p *Pool) drainReturns() {
	for {
		select {
		case b := <-p.returns:
			p.returnBuffer(b)
		default:
			return
		}
	}
}

// Doesn't change FileBlockID
func (p *Pool) returnBuffer(b *Buffer) {
	if b.unpin() {
		p.moveToUnpinned(b)
	}
}

func (p *Pool) moveToUnpinned(b *Buffer) {
	delete(p.pinned, b.FileBlockID())
	p.unpinned.Push(b.FileBlockID(), b)
}

func (p *Pool) openFile(fn link.FileName) (*File, error) {
	f, ok := p.files[fn]
	if ok {
		return f, nil
	}

	f, err := openFile(p.fs, p.dir, fn, p.bufferSize)
	if err != nil {
		return nil, err
	}

	p.files[fn] = f
	return f, nil
}

func (p *Pool) HighWater(fn link.FileName) (link.BlockID, error) {
	f, err := p.openFile(fn)
	if err != nil {
		return 0, err
	}

	return f.HighWater(), nil
}

func (p *Pool) NextBlockID(fn link.FileName) (link.BlockID, error) {
	f, err := p.openFile(fn)
	if err != nil {
		return 0, err
	}

	return f.NextBlockID(), nil
}
