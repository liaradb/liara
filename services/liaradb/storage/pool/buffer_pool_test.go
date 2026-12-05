package pool

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/util/testing/filetesting"
)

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
