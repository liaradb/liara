package pool

import (
	"context"
	"errors"
	"os"
	"path"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/util/testing/filetesting"
)

func TestStorage(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage)
}

func testStorage(t *testing.T) {
	s := createStorage(t, 2, 16)
	ctx := t.Context()

	fn := link.NewFileName("testfile")

	fbid0 := fn.FileBlockID(1)
	b, err := s.RequestBuffer(ctx, newQueryByID(fbid0))
	if err != nil {
		t.Error(err)
	}

	if i := b.FileBlockID(); i != fbid0 {
		t.Errorf("incorrect block id: %v, expected: %v", i, fbid0)
	}

	if p := b.FileBlockID().BlockID(); p != 1 {
		t.Errorf("incorrect result: expected %v, recieved %v", 1, p)
	}

	if p := b.Pins(); p != 1 {
		t.Errorf("incorrect pins: %v, expected: %v", p, 1)
	}

	if r := b.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	data := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	b.Fill(data)

	if bytes := b.Raw(); !slices.Equal(bytes, data) {
		t.Errorf("incorrect raw value: %v, expected: %v", bytes, data)
	}

	fbid1 := fn.FileBlockID(2)
	b0, err := s.RequestBuffer(ctx, newQueryByID(fbid1))
	if err != nil {
		t.Error(err)
	}

	if i := b0.FileBlockID(); i != fbid1 {
		t.Errorf("incorrect block id: %v, expected: %v", i, fbid1)
	}

	if p := b0.FileBlockID().BlockID(); p != 2 {
		t.Errorf("incorrect result: expected %v, recieved %v", 2, p)
	}

	if p := b0.Pins(); p != 1 {
		t.Errorf("incorrect pins: %v, expected: %v", p, 1)
	}

	if r := b.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	b.Release()
	b0.Release()

	synctest.Wait()

	if p := b.Pins(); p != 0 {
		t.Errorf("incorrect pins: %v, expected: %v", p, 0)
	}

	if r := b.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	if p := b0.Pins(); p != 0 {
		t.Errorf("incorrect pins: %v, expected: %v", p, 0)
	}

	if r := b0.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}
}

func TestStorage_Run(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Run)
}

func testStorage_Run(t *testing.T) {
	fsys := filetesting.New(nil)
	dir := path.Join(t.TempDir(), "dir")
	s := New(fsys, 2, 1024, dir)

	if _, err := fsys.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("dir should not exist")
	}

	ctx, cancel := context.WithCancel(t.Context())
	if err := s.Run(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := fsys.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("dir should not exist")
	}

	ctx2, cancel2 := context.WithTimeout(t.Context(), 1*time.Second)
	defer cancel2()

	fn := link.NewFileName("testfile")
	b, err := s.RequestBuffer(ctx2, newQueryByID(fn.FileBlockID(1)))
	if err != nil {
		t.Error(err)
	}

	if p := b.FileBlockID().BlockID(); p != 1 {
		t.Errorf("incorrect result: expected %v, recieved %v", 1, p)
	}

	b.Release()

	synctest.Wait()

	cancel()

	if r, err := s.RequestBuffer(ctx2, newQueryByID(link.FileBlockID{})); r != nil || err == nil {
		t.Errorf("incorrect result: expected %v, recieved %v", 0, r.FileBlockID().BlockID())
	}
}

func TestStorage_Pinned(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Pinned)
}

func testStorage_Pinned(t *testing.T) {
	s := createStorage(t, 2, 32)
	ctx := t.Context()

	fn := link.NewFileName("testfile")
	fbid := fn.FileBlockID(0)

	b, err := s.RequestBuffer(ctx, newQueryByID(fbid))
	if err != nil {
		t.Fatal(err)
	}

	if b.Dirty() {
		t.Error("should not be dirty")
	}

	b.Fill([]byte{1})

	if !b.Dirty() {
		t.Error("should be dirty")
	}

	b0, err := s.RequestBuffer(ctx, newQueryByID(fbid))
	if err != nil {
		t.Fatal(err)
	}

	if !b0.Dirty() {
		t.Error("should be dirty")
	}

	b.Release()
	b0.Release()

	synctest.Wait()
}

func TestStorage_Flush(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Flush)
}

func testStorage_Flush(t *testing.T) {
	s := createStorage(t, 2, 32)
	ctx := t.Context()

	fn := link.NewFileName("testfile")
	fbid0 := fn.FileBlockID(0)
	fbid1 := fn.FileBlockID(1)
	fbid2 := fn.FileBlockID(2)

	// Request Buffer 0
	b0, err := s.RequestBuffer(ctx, newQueryByID(fbid0))
	if err != nil {
		t.Fatal(err)
	}

	if b0.Dirty() {
		t.Error("should not be dirty")
	}

	// Request Buffer 1
	b1, err := s.RequestBuffer(ctx, newQueryByID(fbid1))
	if err != nil {
		t.Fatal(err)
	}

	if b1.Dirty() {
		t.Error("should not be dirty")
	}

	ctx2, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	// Request Buffer 2 - none available
	_, err = s.RequestBuffer(ctx2, newQueryByID(fbid2))
	if err != context.Canceled {
		t.Error("should be cancelled")
	}

	data := []byte{1, 2}
	b1.Fill(data)

	if !b1.Dirty() {
		t.Fatal("should be dirty")
	}

	// Release Buffer 1
	b1.Release()

	ctx2, cancel = context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	// Request Buffer 2 again - available
	b2, err := s.RequestBuffer(ctx2, newQueryByID(fbid2))
	if err != nil {
		t.Fatal(err)
	}

	if b2.Dirty() {
		t.Fatal("should have flushed")
	}

	synctest.Wait()

	// Testing with private values
	if c := s.Count(); c != 2 {
		t.Errorf("incorrect number of Buffers.  Expected: %v, Recieved: %v", 2, c)
	}

	// Testing with private values
	if c := s.CountPinned(); c != 2 {
		t.Errorf("incorrect number of Buffers.  Expected: %v, Recieved: %v", 2, c)
	}

	b0.Release()
	b2.Release()

	// Request Buffer 1 again
	b1, err = s.RequestBuffer(ctx, newQueryByID(fbid1))
	if err != nil {
		t.Fatal(err)
	}

	result := make([]byte, 2)
	copy(result, b1.Raw())
	if !slices.Equal(result, data) {
		t.Errorf("incorrect result: %v, expected: %v", result, data)
	}

	b1.Release()

	synctest.Wait()
}

func TestStorage_Wait(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Wait)
}

func testStorage_Wait(t *testing.T) {
	s := createStorage(t, 1, 16)
	ctx := t.Context()

	fn := link.NewFileName("testfile")

	wg := sync.WaitGroup{}

	wg.Go(func() {
		b, err := s.RequestBuffer(ctx, newQueryByID(fn.FileBlockID(0)))
		if err != nil {
			t.Error(err)
			return
		}

		b.Release()
	})

	wg.Go(func() {
		b, err := s.RequestBuffer(ctx, newQueryByID(fn.FileBlockID(1)))
		if err != nil {
			t.Error(err)
			return
		}

		b.Release()
	})

	wg.Go(func() {
		b, err := s.RequestBuffer(ctx, newQueryByID(fn.FileBlockID(2)))
		if err != nil {
			t.Error(err)
			return
		}

		b.Release()
	})

	wg.Wait()
	synctest.Wait()

	// Testing with private values
	if c := s.Count(); c != 1 {
		t.Errorf("incorrect count: %v, expected: %v", c, 1)
	}

	// Testing with private values
	if c := s.CountPinned(); c != 0 {
		t.Errorf("incorrect count: %v, expected: %v", c, 0)
	}
}

func TestStorage_Wait__NoLeak(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Wait__NoLeak)
}

func testStorage_Wait__NoLeak(t *testing.T) {
	s := createStorageDelay(t, 1, 16, 1*time.Second)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	fn := link.NewFileName("testfile")

	wg := sync.WaitGroup{}

	wg.Go(func() {
		b, err := s.RequestBuffer(ctx, newQueryByID(fn.FileBlockID(0)))
		if err != nil {

			// Wait until file load is complete
			time.Sleep(5 * time.Second)

			if !errors.Is(err, context.Canceled) {
				t.Error(err)
			}

			return
		}

		b.Release()
	})

	wg.Wait()

	synctest.Wait()
}

func TestStorage_Reads(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Reads)
}

func testStorage_Reads(t *testing.T) {
	s := createStorage(t, 1, 32)
	ctx := t.Context()

	fn := link.NewFileName("testfile")
	fbid0 := fn.FileBlockID(0)
	fbid1 := fn.FileBlockID(1)

	// Request Buffer 0
	b0, err := s.RequestBuffer(ctx, newQueryByID(fbid0))
	if err != nil {
		t.Fatal(err)
	}

	if r := b0.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	b0.Release()

	// Request Buffer 0 again
	b0, err = s.RequestBuffer(ctx, newQueryByID(fbid0))
	if err != nil {
		t.Fatal(err)
	}

	if r := b0.Reads(); r != 2 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 2)
	}

	b0.Release()

	// Request Buffer 1
	b1, err := s.RequestBuffer(ctx, newQueryByID(fbid1))
	if err != nil {
		t.Fatal(err)
	}

	if r := b1.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	b1.Release()

	synctest.Wait()
}

func TestStorage_Load__Error(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Load__Error)
}

func testStorage_Load__Error(t *testing.T) {
	s, fsys, _ := createStorageAndFileSystem(t, 1, 32, 0)
	ctx := t.Context()

	fn := link.NewFileName("testfile")
	fbid0 := fn.FileBlockID(0)

	mfs := fsys.FSYS().(*filetesting.FileSystem)

	mfs.SetFail(true)

	// Request Buffer 0
	b0, err := s.RequestBuffer(ctx, newQueryByID(fbid0))
	if err == nil {
		t.Fatal("should return error")
	}

	if r := b0.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	b0.Release()

	mfs.SetFail(false)

	// Request Buffer 0 again
	b1, err := s.RequestBuffer(ctx, newQueryByID(fbid0))
	if err != nil {
		t.Fatal(err)
	}

	if r := b1.Reads(); r != 2 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 2)
	}

	b1.Release()

	synctest.Wait()
}

func TestStorage_Request__AlreadyLoaded(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Request__AlreadyLoaded)
}

func testStorage_Request__AlreadyLoaded(t *testing.T) {
	s := createStorage(t, 1, 16)
	ctx := t.Context()

	fn := link.NewFileName("testfile")
	b0, err := s.RequestBuffer(ctx, newQueryByID(fn.FileBlockID(0)))
	if err != nil {
		t.Fatal(err)
	}

	b0.Release()

	synctest.Wait()

	b1, err := s.RequestBuffer(ctx, newQueryByID(fn.FileBlockID(0)))
	if err != nil {
		t.Fatal(err)
	}

	b1.Release()

	synctest.Wait()
}

func TestStorage_RequestHighwater(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Highwater)
}

func testStorage_Highwater(t *testing.T) {
	s := createStorage(t, 1, 16)
	ctx := t.Context()

	fn := link.NewFileName("testfile")

	if h, err := s.RequestHighwater(ctx, fn); err != nil {
		t.Fatal(err)
	} else if h != 0 {
		t.Errorf("incorrect highwater: %v, expected: %v", h, link.BlockID(0))
	}

	if b, err := s.RequestBuffer(ctx, newQueryNext(fn)); err != nil {
		t.Fatal(err)
	} else {
		b.Release()
	}

	if h, err := s.RequestHighwater(ctx, fn); err != nil {
		t.Fatal(err)
	} else if h != 1 {
		t.Errorf("incorrect highwater: %v, expected: %v", h, link.BlockID(1))
	}

	synctest.Wait()
}

func TestStorage_Release__NonBlocking(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testStorage_Release__NonBlocking)
}

func testStorage_Release__NonBlocking(t *testing.T) {
	s, fsys, _ := createStorageAndFileSystem(t, 2, 16, 1*time.Second)
	ctx := t.Context()

	fn := link.NewFileName("testfile")

	wg := sync.WaitGroup{}

	step0 := make(chan struct{})
	step1 := make(chan struct{})

	// If blocking, forces waits
	// Request Block 0 -> success
	// Request Block 1 -> success
	// Lock FileSystem
	// Request Highwater -> waiting, blocks releases
	// Release Block 0 -> waiting
	// Release Block 1 -> waiting
	// Unlock FileSystem
	// Complete Highwater
	// Complete Release Block 0
	// Complete Release Block 1

	wg.Go(func() {
		b0, err := s.RequestBuffer(ctx, newQueryByID(fn.FileBlockID(0)))
		if err != nil {
			t.Fatal(err)
		}

		b1, err := s.RequestBuffer(ctx, newQueryByID(fn.FileBlockID(1)))
		if err != nil {
			t.Fatal(err)
		}

		close(step0)
		<-step1

		time.Sleep(2 * time.Second)

		b0.Release()
		b1.Release()
		fsys.FSYS().(*filetesting.FileSystem).UnLock()
	})

	wg.Go(func() {
		<-step0

		fsys.FSYS().(*filetesting.FileSystem).Lock()
		close(step1)

		_, err := s.RequestHighwater(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}
	})

	wg.Wait()
	synctest.Wait()
}

func createStorage(t *testing.T, max int, bs int16) *BufferPool {
	t.Helper()

	fsys := filetesting.New(nil)
	bp, _ := createStorageWithFileSystem(t, max, bs, fsys)
	return bp
}

func createStorageDelay(t *testing.T, max int, bs int16, delay time.Duration) *BufferPool {
	t.Helper()

	fsys := filetesting.NewCacheDelay(nil, delay)
	bp, _ := createStorageWithFileSystem(t, max, bs, fsys)
	return bp
}

func createStorageAndFileSystem(t *testing.T, max int, bs int16, delay time.Duration) (*BufferPool, *filecache.Cache, string) {
	t.Helper()

	fsys := filetesting.NewCacheDelay(nil, delay)
	bp, dir := createStorageWithFileSystem(t, max, bs, fsys)
	return bp, fsys, dir
}

func createStorageWithFileSystem(t *testing.T, max int, bs int16, fsys filecache.FileSystem) (*BufferPool, string) {
	t.Helper()

	dir := t.TempDir()
	bp := New(fsys, max, bs, dir)

	if err := bp.Run(t.Context()); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		bp.Run(ctx)
		// s.FlushUnpinned(ctx)

		synctest.Wait()

		// Testing with private values
		if p := bp.CountPinned(); p != 0 {
			t.Errorf("incorrect pin count: %v, expected: %v", p, 0)
		}
	})

	return &bp, dir
}

type queryByID struct {
	fbid link.FileBlockID
}

func newQueryByID(fbid link.FileBlockID) bufferQuery {
	return queryByID{
		fbid: fbid,
	}
}

func (q queryByID) getBufferID(*Manager) (link.FileBlockID, bool, error) {
	return q.fbid, false, nil
}

type queryNext struct {
	fileName link.FileName
}

func newQueryNext(fn link.FileName) bufferQuery {
	return queryNext{
		fileName: fn,
	}
}

func (q queryNext) getBufferID(m *Manager) (link.FileBlockID, bool, error) {
	bid, err := m.NextBlockID(q.fileName)
	if err != nil {
		return link.FileBlockID{}, true, err
	}

	return q.fileName.FileBlockID(bid), true, nil
}

type testBufferQuery struct {
}

func (t testBufferQuery) getBufferID(*Manager) (link.FileBlockID, bool, error) {
	return link.FileBlockID{}, false, nil
}
