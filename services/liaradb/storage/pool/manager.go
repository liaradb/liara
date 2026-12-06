package pool

import (
	"context"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/queue"
)

// TODO: Verify pool is filled up to max
type Manager struct {
	bufferSize int16
	fs         filecache.FileSystem
	dir        string
	pinned     map[link.FileBlockID]*Buffer
	unpinned   queue.MapQueue[link.FileBlockID, *Buffer]
	returns    chan *Buffer
	max        int
	files      map[link.FileName]*File
}

func newManager(fs filecache.FileSystem, max int, bs int16, dir string) Manager {
	return Manager{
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
func (m *Manager) release(b *Buffer) {
	m.returns <- b
}

// -----------------------
// Internal thread methods
// -----------------------

func (m *Manager) Dir() string             { return m.dir }
func (m *Manager) Returns() <-chan *Buffer { return m.returns }

// Testing only
func (m *Manager) CountPinned() int {
	return len(m.pinned)
}

// Testing only
func (m *Manager) Count() int {
	return len(m.pinned) + m.unpinned.Count()
}

func (m *Manager) MkDir() error {
	return m.fs.MkDirAll(m.dir)
}

func (m *Manager) getBuffer(ctx context.Context, q BufferQuery) (*Buffer, error) {
	fbid, next, err := q.getBufferID(m)
	if err != nil {
		return nil, err
	}

	if b, ok := m.getLoaded(fbid); ok {
		return b, nil
	}

	return m.getUnloaded(ctx, fbid, next)
}

func (m *Manager) getLoaded(fbid link.FileBlockID) (*Buffer, bool) {
	if b, ok := m.getPinned(fbid); ok {
		b.pin()
		return b, true
	}

	return m.getUnpinned(fbid)
}

func (m *Manager) getUnpinned(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := m.unpinned.Remove(fbid)
	if ok {
		b.pin()
		m.pinned[b.FileBlockID()] = b
	}
	return b, ok
}

func (m *Manager) getUnloaded(ctx context.Context, fbid link.FileBlockID, next bool) (*Buffer, error) {
	b, err := m.popAllocateOrWait(ctx)
	if err != nil {
		return nil, err
	}

	b.load(fbid, next)
	b.pin()
	m.pinned[b.FileBlockID()] = b

	return b, nil
}

func (m *Manager) getPinned(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := m.pinned[fbid]
	return b, ok
}

func (m *Manager) popAllocateOrWait(ctx context.Context) (*Buffer, error) {
	if b, ok := m.popUnpinned(); ok {
		return b, nil
	}

	if b, ok := m.allocate(); ok {
		return b, nil
	}

	return m.waitForRelease(ctx)
}

func (m *Manager) popUnpinned() (*Buffer, bool) {
	return m.unpinned.Pop()
}

func (m *Manager) allocate() (*Buffer, bool) {
	if m.Count() >= m.max {
		return nil, false
	}

	return newBuffer(m, m.bufferSize), true
}

func (m *Manager) waitForRelease(ctx context.Context) (*Buffer, error) {
	for {
		b, err := m.getReturn(ctx)
		if err != nil {
			return nil, err
		}

		if m.unpinAfterRelease(b) {
			return b, nil
		}
	}
}

func (m *Manager) getReturn(ctx context.Context) (*Buffer, error) {
	select {
	case b := <-m.returns:
		return b, nil
	case <-ctx.Done():
		return nil, context.Canceled
	}
}

func (m *Manager) unpinAfterRelease(b *Buffer) bool {
	if b.unpin() {
		delete(m.pinned, b.FileBlockID())
		return true
	}
	return false
}

func (m *Manager) requestDirtyAndLatch(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := m.unpinned.RemoveDirty(fbid)
	if ok {
		b.pin()
		m.pinned[b.FileBlockID()] = b
		// Latch in this goroutine to prevent external writing
		b.RLatch()
	}
	return b, ok
}

func (m *Manager) getDirtyIDs() []link.FileBlockID {
	m.drainReturns()
	return m.unpinned.DirtyKeys()
}

func (m *Manager) drainReturns() {
	for {
		select {
		case b := <-m.returns:
			m.returnBuffer(b)
		default:
			return
		}
	}
}

// Doesn't change FileBlockID
func (m *Manager) returnBuffer(b *Buffer) {
	if b.unpin() {
		m.moveToUnpinned(b)
	}
}

func (m *Manager) moveToUnpinned(b *Buffer) {
	delete(m.pinned, b.FileBlockID())
	m.unpinned.Push(b.FileBlockID(), b)
}

func (m *Manager) openFile(fn link.FileName) (*File, error) {
	f, ok := m.files[fn]
	if ok {
		return f, nil
	}

	f, err := openFile(m.fs, m.dir, fn, m.bufferSize)
	if err != nil {
		return nil, err
	}

	m.files[fn] = f
	return f, nil
}

func (m *Manager) HighWater(fn link.FileName) (link.BlockID, error) {
	f, err := m.openFile(fn)
	if err != nil {
		return 0, err
	}

	return f.HighWater(), nil
}

func (m *Manager) NextBlockID(fn link.FileName) (link.BlockID, error) {
	f, err := m.openFile(fn)
	if err != nil {
		return 0, err
	}

	return f.NextBlockID(), nil
}
