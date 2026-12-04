package storage

import (
	"context"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/queue"
	"github.com/liaradb/liaradb/util/async"
)

// TODO: Verify pool is filled up to max
type Storage struct {
	bufferSize  int16
	fs          filecache.FileSystem
	dir         string
	pinned      map[link.FileBlockID]*Buffer
	unpinned    queue.MapQueue[link.FileBlockID, *Buffer]
	bufferReqs  async.Handler[bufferQuery, *Buffer]
	dirtyReqs   async.Handler[link.FileBlockID, dirtyResult]
	flushIDReqs async.Handler[struct{}, []link.FileBlockID]
	highWReqs   async.Handler[link.FileName, link.BlockID]
	flushReqs   async.CommandHandler[struct{}]
	returns     chan *Buffer
	max         int
	files       map[link.FileName]*File
}

func New(fs filecache.FileSystem, max int, bs int16, dir string) *Storage {
	return &Storage{
		bufferSize:  bs,
		fs:          fs,
		dir:         dir,
		bufferReqs:  make(chan *bufferRequest),
		dirtyReqs:   make(async.Handler[link.FileBlockID, dirtyResult]),
		flushIDReqs: make(async.Handler[struct{}, []link.FileBlockID]),
		highWReqs:   make(async.Handler[link.FileName, link.BlockID]),
		flushReqs:   make(async.CommandHandler[struct{}]),
		returns:     make(chan *Buffer, max),
		pinned:      make(map[link.FileBlockID]*Buffer, max),
		max:         max,
		files:       make(map[link.FileName]*File),
	}
}

func (s *Storage) Dir() string { return s.dir }

func (s *Storage) CountPinned() int {
	return len(s.pinned)
}

func (s *Storage) Count() int {
	return len(s.pinned) + s.unpinned.Count()
}

func (s *Storage) Run(ctx context.Context) error {
	if err := s.fs.MkDirAll(s.dir); err != nil {
		return err
	}

	go s.run(ctx)

	return nil
}

func (s *Storage) run(ctx context.Context) {
	for {
		select {
		case r := <-s.bufferReqs:
			s.requestBuffer(r)
		case r := <-s.dirtyReqs:
			s.requestDirty(r)
		case r := <-s.flushIDReqs:
			s.getDirtyIDs(r)
		case r := <-s.highWReqs:
			s.getHighWater(r)
		case r := <-s.flushReqs:
			s.flush(r)
		case b := <-s.returns:
			s.returnBuffer(b)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Storage) requestBuffer(r *bufferRequest) {
	fbid, next, err := r.Value().getBufferID(s)
	if err != nil {
		r.Reply(nil, err)
	} else {
		r.Reply(s.getBuffer(r.Context(), fbid, next))
	}
}

func (s *Storage) getBuffer(ctx context.Context, fbid link.FileBlockID, next bool) (*Buffer, error) {
	if b, ok := s.getLoaded(fbid); ok {
		return b, nil
	}

	return s.getUnloaded(ctx, fbid, next)
}

func (s *Storage) getLoaded(fbid link.FileBlockID) (*Buffer, bool) {
	if b, ok := s.getPinned(fbid); ok {
		b.pin()
		return b, true
	}

	return s.getUnpinned(fbid)
}

func (s *Storage) getUnpinned(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := s.unpinned.Remove(fbid)
	if ok {
		b.pin()
		s.pinned[b.FileBlockID()] = b
	}
	return b, ok
}

func (s *Storage) getUnloaded(ctx context.Context, fbid link.FileBlockID, next bool) (*Buffer, error) {
	b, err := s.popAllocateOrWait(ctx)
	if err != nil {
		return nil, err
	}

	b.load(fbid, next)
	b.pin()
	s.pinned[b.FileBlockID()] = b

	return b, nil
}

func (s *Storage) getPinned(fbid link.FileBlockID) (*Buffer, bool) {
	b, ok := s.pinned[fbid]
	return b, ok
}

func (s *Storage) popAllocateOrWait(ctx context.Context) (*Buffer, error) {
	if b, ok := s.popUnpinned(); ok {
		return b, nil
	}

	if b, ok := s.allocate(); ok {
		return b, nil
	}

	return s.waitForRelease(ctx)
}

func (s *Storage) popUnpinned() (*Buffer, bool) {
	return s.unpinned.Pop()
}

func (s *Storage) allocate() (*Buffer, bool) {
	if s.Count() >= s.max {
		return nil, false
	}

	return newBuffer(s, s.bufferSize), true
}

func (s *Storage) waitForRelease(ctx context.Context) (*Buffer, error) {
	for {
		b, err := s.getReturn(ctx)
		if err != nil {
			return nil, err
		}

		if s.unpinAfterRelease(b) {
			return b, nil
		}
	}
}

func (s *Storage) getReturn(ctx context.Context) (*Buffer, error) {
	select {
	case b := <-s.returns:
		return b, nil
	case <-ctx.Done():
		return nil, context.Canceled
	}
}

func (s *Storage) unpinAfterRelease(b *Buffer) bool {
	if b.unpin() {
		delete(s.pinned, b.FileBlockID())
		return true
	}
	return false
}

func (s *Storage) requestDirty(r *async.Request[link.FileBlockID, dirtyResult]) {
	b, ok := s.unpinned.RemoveDirty(r.Value())
	if ok {
		// Latch in this goroutine to prevent external writing
		b.RLatch()
	}
	r.Reply(dirtyResult{b, ok}, nil)
}

func (s *Storage) getDirtyIDs(r *async.Request[struct{}, []link.FileBlockID]) {
	r.Reply(s.unpinned.DirtyKeys(), nil)
}

func (s *Storage) getHighWater(r *async.Request[link.FileName, link.BlockID]) {
	r.Reply(s.highWater(r.Value()))
}

// This is currently only called by a ticker.
// It is synchronous.
func (s *Storage) FlushUnpinned(ctx context.Context) error {
	return s.flushReqs.Send(ctx, struct{}{})
}

func (s *Storage) flush(r *async.Command[struct{}]) {
	s.drainReturns()

	// TODO: Flush without making copies of Buffers
	fbs := s.unpinned.MoveToFlushing(func(b *Buffer) *FlushBuffer {
		fb := newFlushBuffer(s, int(s.bufferSize))
		fb.copy(b.FileBlockID(), b.Raw())
		return fb
	})

	go func() {
		r.Reply(s.flushUnpinned(fbs))
	}()
}

func (s *Storage) drainReturns() {
	for {
		select {
		case b := <-s.returns:
			s.returnBuffer(b)
		default:
			return
		}
	}
}

// Doesn't change FileBlockID
func (s *Storage) returnBuffer(b *Buffer) {
	if b.unpin() {
		s.moveToUnpinned(b)
	}
}

func (s *Storage) moveToUnpinned(b *Buffer) {
	delete(s.pinned, b.FileBlockID())
	s.unpinned.Push(b.FileBlockID(), b)
}

func (s *Storage) flushUnpinned(fbs []*FlushBuffer) error {
	for _, fb := range fbs {
		// TODO: Fsync after instead of per Buffer
		if err := fb.Flush(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Storage) GetDirtyIDs(ctx context.Context) ([]link.FileBlockID, error) {
	return s.flushIDReqs.Send(ctx, struct{}{})
}

func (s *Storage) Highwater(ctx context.Context, fn link.FileName) (link.BlockID, error) {
	if s.highWReqs == nil {
		return 0, ErrNotInitialized
	}

	return s.highWReqs.Send(ctx, fn)
}

// External thread
func (s *Storage) Request(ctx context.Context, fbid link.FileBlockID) (*Buffer, error) {
	b, err := s.request(ctx, newQueryByID(fbid))
	if err != nil {
		return nil, err
	}

	return b, b.loadOnce()
}

// External thread
func (s *Storage) RequestCurrent(ctx context.Context, fn link.FileName) (*Buffer, error) {
	b, err := s.request(ctx, newQueryCurrent(fn))
	if err != nil {
		return nil, err
	}

	return b, b.loadOnce()
}

// External thread
func (s *Storage) RequestNext(ctx context.Context, fn link.FileName) (*Buffer, error) {
	b, err := s.request(ctx, newQueryNext(fn))
	if err != nil {
		return nil, err
	}

	return b, b.loadOnce()
}

func (s *Storage) request(ctx context.Context, q bufferQuery) (*Buffer, error) {
	if s.bufferReqs == nil {
		return nil, ErrNotInitialized
	}

	return s.bufferReqs.SendOrCancel(ctx, q, func(b *Buffer, err error) {
		if err == nil {
			// This will leak if we have a buffer, but the request is cancelled
			b.Release()
		}
	})
}

// Gets a dirty unpinned Buffer, already latched for reading
func (s *Storage) RequestDirty(ctx context.Context, fbid link.FileBlockID) (*Buffer, bool, error) {
	if s.dirtyReqs == nil {
		return nil, false, ErrNotInitialized
	}

	r, err := s.dirtyReqs.SendOrCancel(ctx, fbid, func(r dirtyResult, err error) {
		if err == nil && r.ok {
			r.buffer.Release()
		}
	})

	return r.buffer, r.ok, err
}

// External thread
// This is non-blocking as channel is the size of the total buffer count
func (s *Storage) release(b *Buffer) {
	s.returns <- b
}

// TODO: This should be private
func (s *Storage) OpenFile(fn link.FileName) (*File, error) {
	f, ok := s.files[fn]
	if ok {
		return f, nil
	}

	f, err := openFile(s.fs, s.dir, fn, s.bufferSize)
	if err != nil {
		return nil, err
	}

	s.files[fn] = f
	return f, nil
}

func (s *Storage) highWater(fn link.FileName) (link.BlockID, error) {
	f, err := s.OpenFile(fn)
	if err != nil {
		return 0, err
	}

	return f.HighWater(), nil
}

func (s *Storage) nextBlockID(fn link.FileName) (link.BlockID, error) {
	f, err := s.OpenFile(fn)
	if err != nil {
		return 0, err
	}

	return f.NextBlockID(), nil
}
