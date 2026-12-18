package storagetesting

import (
	"testing"
	"testing/synctest"

	"github.com/liaradb/liaradb/storage/buffer"
	"github.com/liaradb/liaradb/storage/filecache"
	"github.com/liaradb/liaradb/util/testing/filetesting"
)

type Storage struct {
	Storage *buffer.Storage
	FSys    filecache.FileSystem
}

func SyncTest(t *testing.T, max int, bs int16, f func(*testing.T, Storage)) {
	t.Helper()
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				synctest.Wait()
				t.Fatal(r)
			}
		}()
		fsys := filetesting.New(nil)
		s := CreateStorageWithFileSystem(t, max, bs, fsys, ".")

		f(t, Storage{
			Storage: s,
			FSys:    fsys,
		})

		synctest.Wait()
	})
}

func Sync(max int, bs int16, f func(*testing.T, Storage)) func(*testing.T) {
	return func(t *testing.T) { SyncTest(t, max, bs, f) }
}

func CreateStorage(t *testing.T, max int, bs int16) *buffer.Storage {
	t.Helper()

	fsys := filetesting.New(nil)
	return CreateStorageWithFileSystem(t, max, bs, fsys, ".")
}

func CreateStorageWithFileSystem(t *testing.T, max int, bs int16, fsys filecache.FileSystem, dir string) *buffer.Storage {
	t.Helper()

	s := buffer.New(fsys, max, bs, dir)
	if err := s.Run(t.Context()); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		synctest.Wait()

		if p := s.CountPinned(); p != 0 {
			t.Errorf("incorrect pin count: %v, expected: %v", p, 0)
		}
	})

	return s
}
