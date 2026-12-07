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
	s.p = pool.New(fs, max, bs, dir, newReturnProcessor(&s))
	return &s
}

// -----------------------
// External thread methods
// -----------------------

func (s *Storage) Run(ctx context.Context) error {
	if err := s.p.MkDir(); err != nil {
		return err
	}

	go s.run(ctx)

	return nil
}

func (s *Storage) Highwater(ctx context.Context, fn link.FileName) (link.BlockID, error) {
	return s.highWReqs.Send(ctx, fn)
}

func (s *Storage) Request(ctx context.Context, fbid link.FileBlockID) (*Buffer, error) {
	return s.requestBuffer(ctx, pool.NewQueryByID(fbid))
}

func (s *Storage) RequestCurrent(ctx context.Context, fn link.FileName) (*Buffer, error) {
	return s.requestBuffer(ctx, pool.NewQueryCurrent(fn))
}

func (s *Storage) RequestNext(ctx context.Context, fn link.FileName) (*Buffer, error) {
	return s.requestBuffer(ctx, pool.NewQueryNext(fn))
}

func (s *Storage) requestBuffer(ctx context.Context, q pool.BufferQuery) (*Buffer, error) {
	b, err := s.bufferReqs.SendOrCancel(ctx, q, func(b *Buffer, err error) {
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

func (s *Storage) FlushUnpinned(ctx context.Context) error {
	fbids, err := s.requestDirtyIDs(ctx)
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

func (s *Storage) requestDirtyIDs(ctx context.Context) ([]link.FileBlockID, error) {
	return s.dirtyIDReqs.Send(ctx, struct{}{})
}

func (s *Storage) flushUnpinnedBuffer(ctx context.Context, fbid link.FileBlockID) (bool, error) {
	b, ok, err := s.requestDirtyAndLatch(ctx, fbid)
	if !ok || err != nil {
		return ok, err
	}

	defer b.Release()
	defer b.RUnlatch()

	return true, b.Flush()
}

func (s *Storage) requestDirtyAndLatch(ctx context.Context, fbid link.FileBlockID) (*Buffer, bool, error) {
	r, err := s.dirtyBfReqs.SendOrCancel(ctx, fbid, func(r dirtyResult, err error) {
		if err == nil && r.ok {
			r.buffer.Release()
		}
	})

	return r.buffer, r.ok, err
}

// -----------------------
// Internal thread methods
// -----------------------

// Testing only
func (s *Storage) CountPinned() int { return s.p.CountPinned() }
func (s *Storage) Count() int       { return s.p.Count() }

func (s *Storage) run(ctx context.Context) {
	for {
		select {
		case r := <-s.bufferReqs:
			s.getBuffer(r)
		case r := <-s.dirtyBfReqs:
			s.getDirtyAndLatch(r)
		case r := <-s.dirtyIDReqs:
			s.getDirtyIDs(r)
		case r := <-s.highWReqs:
			s.getHighWater(r)
		case b := <-s.returns:
			s.returnBuffer(b)
		case <-ctx.Done():
			return
		}
	}
}

func (s *Storage) getBuffer(r *async.Request[pool.BufferQuery, *Buffer]) {
	r.Reply(s.p.GetBuffer(r.Context(), r.Value()))
}

func (s *Storage) getDirtyAndLatch(r *async.Request[link.FileBlockID, dirtyResult]) {
	b, ok := s.p.GetDirtyAndLatch(r.Value())
	r.Reply(dirtyResult{b, ok}, nil)
}

func (s *Storage) getDirtyIDs(r *async.Request[struct{}, []link.FileBlockID]) {
	r.Reply(s.p.GetDirtyIDs(), nil)
}

func (s *Storage) getHighWater(r *async.Request[link.FileName, link.BlockID]) {
	r.Reply(s.p.HighWater(r.Value()))
}

// Doesn't change FileBlockID
func (s *Storage) returnBuffer(b *Buffer) {
	s.p.ReturnBuffer(b)
}

func (s Storage) drain() iter.Seq[*pool.Buffer] {
	return func(yield func(*pool.Buffer) bool) {
		for {
			select {
			case b := <-s.returns:
				if !yield(b) {
					return
				}
			default:
				return
			}
		}
	}
}

func (s Storage) getBufferFromReturns(ctx context.Context) (*pool.Buffer, error) {
	select {
	case b := <-s.returns:
		return b, nil
	case <-ctx.Done():
		return nil, context.Canceled
	}
}

// This is non-blocking as channel is the size of the total buffer count
func (s Storage) sendBufferToReturns(b *pool.Buffer) {
	s.returns <- b
}
