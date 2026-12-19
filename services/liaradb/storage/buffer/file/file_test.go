package file

import (
	"testing"

	"github.com/liaradb/liaradb/storage/filecache"
)

func TestFile(t *testing.T) {
	t.Parallel()

	f := New(&filecache.CacheFile{}, testHeaderSize{})

	phs, fhs := f.HeaderSize()

	if phs != 2 {
		t.Errorf("incorrect page header size: %v, expected: %v", phs, 2)
	}
	if fhs != 4 {
		t.Errorf("incorrect fragment header size: %v, expected: %v", fhs, 4)
	}
}

type testHeaderSize struct{}

func (testHeaderSize) HeaderSize() (int16, int16) {
	return 2, 4
}
