package buffer

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liaradb/liaradb/storage/filecache"
	"github.com/liaradb/liaradb/util/testing/filetesting"
)

func createStorage(t *testing.T, max int, bs int16) *Storage {
	t.Helper()

	fsys := filetesting.New(nil)
	s, _ := createStorageWithFileSystem(t, max, bs, fsys)
	return s
}

func createStorageDelay(t *testing.T, max int, bs int16, delay time.Duration) *Storage {
	t.Helper()

	fsys := filetesting.NewCacheDelay(nil, delay)
	s, _ := createStorageWithFileSystem(t, max, bs, fsys)
	return s
}

func createStorageAndFileSystem(t *testing.T, max int, bs int16, delay time.Duration) (*Storage, *filecache.Cache, string) {
	t.Helper()

	fsys := filetesting.NewCacheDelay(nil, delay)
	s, dir := createStorageWithFileSystem(t, max, bs, fsys)
	return s, fsys, dir
}

func createStorageWithFileSystem(t *testing.T, max int, bs int16, fsys filecache.FileSystem) (*Storage, string) {
	t.Helper()

	dir := t.TempDir()
	s := New(fsys, max, bs, dir)

	if err := s.Run(t.Context()); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		if fs, ok := fsys.(*filecache.Cache); ok {
			if fs, ok := fs.FSYS().(*filetesting.FileSystem); ok {
				fs.SetFail(false)
			}
		} else if fs, ok := fsys.(*filetesting.FileSystem); ok {
			fs.SetFail(false)
		}

		s.Run(ctx)
		s.FlushUnpinned(ctx)

		synctest.Wait()

		// Testing with private values
		if p := s.CountPinned(); p != 0 {
			t.Errorf("incorrect pin count: %v, expected: %v", p, 0)
		}
	})

	return s, dir
}
