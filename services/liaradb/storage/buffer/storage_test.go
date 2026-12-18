package buffer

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

	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/storage/buffer/pool"
	"github.com/liaradb/liaradb/storage/filecache"
	"github.com/liaradb/liaradb/util/testing/filetesting"
	"github.com/liaradb/liaradb/util/testing/should"
)

func TestStorage(t *testing.T) {
	t.Parallel()
	t.Run("should request buffers", should.Sync(func(t *testing.T) {
		s := createStorage(t, 2, 16)
		ctx := t.Context()

		fn := link.NewFileName("testfile")

		fbid0 := fn.FileBlockID(1)
		b, err := s.Request(ctx, fbid0)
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
		b0, err := s.Request(ctx, fbid1)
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
	}))

	t.Run("should handle canceled contexts", should.Sync(func(t *testing.T) {
		s, _, _ := createStorageAndFileSystem(t, 1, 32, 0)
		ctx, cancel := context.WithTimeout(t.Context(), 1*time.Second)
		defer cancel()

		fn := link.NewFileName("testfile")
		fbid0 := fn.FileBlockID(0)
		fbid1 := fn.FileBlockID(1)

		// Request Buffer 0
		b0, err := s.Request(ctx, fbid0)
		if err != nil {
			t.Fatal(err)
		}

		wg := sync.WaitGroup{}
		wg.Go(func() {
			time.Sleep(2 * time.Second)
			b0.Release()
		})

		// Request Buffer 1
		_, err = s.Request(ctx, fbid1)
		if err == nil {
			t.Fatal("should return error")
		}

		wg.Wait()
	}))
}

func TestStorage_Run(t *testing.T) {
	t.Parallel()
	t.Run("should run", should.Sync(func(t *testing.T) {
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
		b, err := s.Request(ctx2, fn.FileBlockID(1))
		if err != nil {
			t.Error(err)
		}

		if p := b.FileBlockID().BlockID(); p != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, p)
		}

		b.Release()

		synctest.Wait()

		cancel()

		if r, err := s.Request(ctx2, link.FileBlockID{}); r != nil || err == nil {
			t.Errorf("incorrect result: expected %v, recieved %v", 0, r.FileBlockID().BlockID())
		}
	}))

	t.Run("should handle mkdir error", should.Sync(func(t *testing.T) {
		fs := filetesting.New(nil)
		dir := path.Join(t.TempDir(), "dir")
		s := New(fs, 2, 1024, dir)

		fsys := fs.FSYS().(*filetesting.FileSystem)
		fsys.SetFail(true)

		if err := s.Run(t.Context()); err == nil {
			t.Fatal("should return error")
		}
	}))
}

func TestStorage_Pinned(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := createStorage(t, 2, 32)
		ctx := t.Context()

		fn := link.NewFileName("testfile")
		fbid := fn.FileBlockID(0)

		b, err := s.Request(ctx, fbid)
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

		b0, err := s.Request(ctx, fbid)
		if err != nil {
			t.Fatal(err)
		}

		if !b0.Dirty() {
			t.Error("should be dirty")
		}

		b.Release()
		b0.Release()

		synctest.Wait()
	})
}

func TestStorage_Flush(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := createStorage(t, 2, 32)
		ctx := t.Context()

		fn := link.NewFileName("testfile")
		fbid0 := fn.FileBlockID(0)
		fbid1 := fn.FileBlockID(1)
		fbid2 := fn.FileBlockID(2)

		// Request Buffer 0
		b0, err := s.Request(ctx, fbid0)
		if err != nil {
			t.Fatal(err)
		}

		if b0.Dirty() {
			t.Error("should not be dirty")
		}

		// Request Buffer 1
		b1, err := s.Request(ctx, fbid1)
		if err != nil {
			t.Fatal(err)
		}

		if b1.Dirty() {
			t.Error("should not be dirty")
		}

		ctx2, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()

		// Request Buffer 2 - none available
		_, err = s.Request(ctx2, fbid2)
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
		b2, err := s.Request(ctx2, fbid2)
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
		b1, err = s.Request(ctx, fbid1)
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
	})
}

func TestStorage_Wait(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := createStorage(t, 1, 16)
		ctx := t.Context()

		fn := link.NewFileName("testfile")

		wg := sync.WaitGroup{}

		wg.Go(func() {
			b, err := s.Request(ctx, fn.FileBlockID(0))
			if err != nil {
				t.Error(err)
				return
			}

			b.Release()
		})

		wg.Go(func() {
			b, err := s.Request(ctx, fn.FileBlockID(1))
			if err != nil {
				t.Error(err)
				return
			}

			b.Release()
		})

		wg.Go(func() {
			b, err := s.Request(ctx, fn.FileBlockID(2))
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
	})
}

func TestStorage_Wait__NoLeak(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := createStorageDelay(t, 1, 16, 1*time.Second)
		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
		defer cancel()

		fn := link.NewFileName("testfile")

		wg := sync.WaitGroup{}

		wg.Go(func() {
			b, err := s.Request(ctx, fn.FileBlockID(0))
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
	})
}

func TestStorage_Reads(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := createStorage(t, 1, 32)
		ctx := t.Context()

		fn := link.NewFileName("testfile")
		fbid0 := fn.FileBlockID(0)
		fbid1 := fn.FileBlockID(1)

		// Request Buffer 0
		b0, err := s.Request(ctx, fbid0)
		if err != nil {
			t.Fatal(err)
		}

		if r := b0.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}

		b0.Release()

		// Request Buffer 0 again
		b0, err = s.Request(ctx, fbid0)
		if err != nil {
			t.Fatal(err)
		}

		if r := b0.Reads(); r != 2 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 2)
		}

		b0.Release()

		// Request Buffer 1
		b1, err := s.Request(ctx, fbid1)
		if err != nil {
			t.Fatal(err)
		}

		if r := b1.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}

		b1.Release()

		synctest.Wait()
	})
}

func TestStorage_Load(t *testing.T) {
	t.Parallel()

	t.Run("should handle file errors", should.Sync(func(t *testing.T) {
		s, fsys, _ := createStorageAndFileSystem(t, 1, 32, 0)
		ctx := t.Context()

		fn := link.NewFileName("testfile")
		fbid0 := fn.FileBlockID(0)

		mfs := fsys.FSYS().(*filetesting.FileSystem)

		mfs.SetFail(true)

		// Request Buffer 0
		_, err := s.Request(ctx, fbid0)
		if err == nil {
			t.Fatal("should return error")
		}

		mfs.SetFail(false)

		// Request Buffer 0 again
		b1, err := s.Request(ctx, fbid0)
		if err != nil {
			t.Fatal(err)
		}

		// This buffer has been read twice
		if r := b1.Reads(); r != 2 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 2)
		}

		b1.Release()

		synctest.Wait()
	}))
}

func TestStorage_FlushUnpinned(t *testing.T) {
	t.Parallel()

	t.Run("should flush", should.Sync(func(t *testing.T) {
		s, fsys, dir := createStorageAndFileSystem(t, 3, 16, 0)
		ctx := t.Context()

		fn := link.NewFileName("testfile")
		b0, err := s.Request(ctx, fn.FileBlockID(0))
		if err != nil {
			t.Fatal(err)
		}

		b0.Fill([]byte{1})
		if !b0.Dirty() {
			t.Error("should be dirty")
		}

		b1, err := s.Request(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		b1.Fill([]byte{1})
		if !b1.Dirty() {
			t.Error("should be dirty")
		}

		b1.Release()

		b2, err := s.Request(ctx, fn.FileBlockID(2))
		if err != nil {
			t.Fatal(err)
		}

		if b2.Dirty() {
			t.Error("should not be dirty")
		}

		b2.Release()

		synctest.Wait()

		if err := s.FlushUnpinned(ctx); err != nil {
			t.Fatal(err)
		}

		if !b0.Dirty() {
			t.Error("should be dirty")
		}

		if b1.Dirty() {
			t.Error("should not be dirty")
		}

		if b2.Dirty() {
			t.Error("should not be dirty")
		}

		b0.Release()

		synctest.Wait()

		f, err := fsys.OpenFile(path.Join(dir, fn.String()))
		if err != nil {
			t.Fatal(err)
		}

		mf, ok := f.(*filecache.CacheFile).File.(*filetesting.File)
		if !ok {
			t.Fatal("incorrect type")
		}

		if wc := mf.WriteCount(); wc != 1 {
			t.Errorf("incorrect write count: %v, expected: %v", wc, 1)
		}
	}))

	t.Run("should handle error getting dirty ids", should.Sync(func(t *testing.T) {
		s := createStorage(t, 3, 16)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := s.FlushUnpinned(ctx); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should handle error flushing", should.Sync(func(t *testing.T) {
		s, fs, _ := createStorageAndFileSystem(t, 3, 16, 0)
		fsys := fs.FSYS().(*filetesting.FileSystem)
		ctx := t.Context()

		fn := link.NewFileName("testfile")
		b0, err := s.Request(ctx, fn.FileBlockID(0))
		if err != nil {
			t.Fatal(err)
		}

		b0.Fill([]byte{1})
		if !b0.Dirty() {
			t.Error("should be dirty")
		}

		b0.Release()

		fsys.SetFail(true)

		if err := s.FlushUnpinned(ctx); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should handle re-pinned while flushing", should.Sync(func(t *testing.T) {
		s, _, _ := createStorageAndFileSystem(t, 2, 16, 2*time.Second)
		// fsys := fs.FSYS().(*filetesting.FileSystem)
		ctx := t.Context()

		fn := link.NewFileName("testfile")
		b0, err := s.Request(ctx, fn.FileBlockID(0))
		if err != nil {
			t.Fatal(err)
		}

		b0.Fill([]byte{1})
		if !b0.Dirty() {
			t.Error("should be dirty")
		}

		b1, err := s.Request(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		b1.Fill([]byte{1})
		if !b1.Dirty() {
			t.Error("should be dirty")
		}

		b0.Release()
		b1.Release()

		synctest.Wait()

		wg := sync.WaitGroup{}

		wg.Go(func() {
			time.Sleep(1 * time.Second)

			b1, err := s.Request(ctx, fn.FileBlockID(1))
			if err != nil {
				panic(err)
			}

			time.Sleep(2 * time.Second)

			b1.Release()
		})

		if err := s.FlushUnpinned(ctx); err != nil {
			t.Fatal(err)
		}

		if b0.Dirty() {
			t.Error("should not be dirty")
		}

		if !b1.Dirty() {
			t.Error("should be dirty")
		}

		wg.Wait()
	}))
}

func TestStorage_Request__AlreadyLoaded(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := createStorage(t, 1, 16)
		ctx := t.Context()

		fn := link.NewFileName("testfile")
		b0, err := s.Request(ctx, fn.FileBlockID(0))
		if err != nil {
			t.Fatal(err)
		}

		b0.Release()

		synctest.Wait()

		b1, err := s.Request(ctx, fn.FileBlockID(0))
		if err != nil {
			t.Fatal(err)
		}

		b1.Release()

		synctest.Wait()
	})
}

func TestStorage_RequestCurrent_RequestNext(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := createStorage(t, 1, 16)
		ctx := t.Context()

		fn := link.NewFileName("testfile")

		b0, err := s.RequestCurrent(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}

		if p := b0.FileBlockID().BlockID().Value(); p != 0 {
			t.Errorf("incorrect position: %v, expected: %v", p, 0)
		}

		b0.Release()

		b1, err := s.RequestNext(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}

		if p := b1.FileBlockID().BlockID().Value(); p != 1 {
			t.Errorf("incorrect position: %v, expected: %v", p, 1)
		}

		// Should be clear
		for _, d := range b1.Raw() {
			if d != 0 {
				t.Errorf("incorrect value: %v, expected: %v", d, 0)
			}
		}

		if s := b1.Status(); s != pool.BufferStatusLoaded {
			t.Errorf("incorrect status: %v, expected: %v", s, pool.BufferStatusLoaded)
		}

		b1.Release()

		b2, err := s.RequestNext(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}

		if p := b2.FileBlockID().BlockID().Value(); p != 2 {
			t.Errorf("incorrect position: %v, expected: %v", p, 2)
		}

		// Should be clear
		for _, d := range b2.Raw() {
			if d != 0 {
				t.Errorf("incorrect value: %v, expected: %v", d, 0)
			}
		}

		if s := b2.Status(); s != pool.BufferStatusLoaded {
			t.Errorf("incorrect status: %v, expected: %v", s, pool.BufferStatusLoaded)
		}

		b2.Release()

		b3, err := s.RequestCurrent(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}

		if p := b3.FileBlockID().BlockID().Value(); p != 2 {
			t.Errorf("incorrect position: %v, expected: %v", p, 2)
		}

		b3.Release()

		synctest.Wait()
	})
}

func TestStorage_Highwater(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := createStorage(t, 1, 16)
		ctx := t.Context()

		fn := link.NewFileName("testfile")

		if h, err := s.Highwater(ctx, fn); err != nil {
			t.Fatal(err)
		} else if h != 0 {
			t.Errorf("incorrect highwater: %v, expected: %v", h, link.BlockID(0))
		}

		if b, err := s.RequestNext(ctx, fn); err != nil {
			t.Fatal(err)
		} else {
			b.Release()
		}

		if h, err := s.Highwater(ctx, fn); err != nil {
			t.Fatal(err)
		} else if h != 1 {
			t.Errorf("incorrect highwater: %v, expected: %v", h, link.BlockID(1))
		}

		synctest.Wait()
	})
}

func TestStorage_Release__NonBlocking(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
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
			b0, err := s.Request(ctx, fn.FileBlockID(0))
			if err != nil {
				t.Fatal(err)
			}

			b1, err := s.Request(ctx, fn.FileBlockID(1))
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

			_, err := s.Highwater(ctx, fn)
			if err != nil {
				t.Fatal(err)
			}
		})

		wg.Wait()
		synctest.Wait()
	})
}
