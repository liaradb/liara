package pool

import (
	"path"
	"testing"
	"time"

	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/storage/filecache"
	"github.com/liaradb/liaradb/util/testing/filetesting"
)

func createBuffer(t *testing.T, s *Pool) *Buffer {
	b, err := s.GetBuffer(t.Context(), NewQueryByID(link.FileBlockID{}))
	if err != nil {
		t.Fatal(err)
	}

	return b
}

func createPool(t *testing.T, max int, bs int16) *Pool {
	t.Helper()

	fsys := filetesting.New(nil)
	p, _ := createPoolWithFileSystem(t, max, bs, fsys)
	return p
}

func createPoolAndFileSystem(t *testing.T, max int, bs int16, delay time.Duration) (*Pool, *filecache.Cache, string) {
	t.Helper()

	fsys := filetesting.NewCacheDelay(nil, delay)
	p, dir := createPoolWithFileSystem(t, max, bs, fsys)
	return p, fsys, dir
}

func createPoolWithFileSystem(t *testing.T, max int, bs int16, fsys filecache.FileSystem) (*Pool, string) {
	t.Helper()

	dir := path.Join(t.TempDir(), "dir")
	p := New(fsys, max, bs, dir, &testReturnProcessor{})

	t.Cleanup(func() {
		// Force all returns
		p.GetDirtyIDs()

		// Testing with private values
		if p := p.CountPinned(); p != 0 {
			t.Errorf("incorrect pin count: %v, expected: %v", p, 0)
		}
	})

	return &p, dir
}
