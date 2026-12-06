package pool

import (
	"container/list"
	"context"
	"iter"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/util/testing/filetesting"
)

func TestBuffer_Latch(t *testing.T) {
	t.Parallel()
	t.Skip()
	synctest.Test(t, testBuffer_Latch)
}

func testBuffer_Latch(t *testing.T) {
	// b := Buffer{}
	value := 0

	go func() {
		// b.Latch()
		// defer b.Unlatch()
		value0 := value
		time.Sleep(1 * time.Second)
		value = value0 + 1
	}()

	go func() {
		// time.Sleep(1 * time.Second)
		value1 := value
		time.Sleep(1 * time.Second)
		value = value1 + 1
		// b.Latch()
		// defer b.Unlatch()
	}()

	time.Sleep(10 * time.Second)
	if value != 2 {
		t.Errorf("incorrect value: %v, expected: %v", value, 2)
	}
}

func TestBuffer_Clone(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testBuffer_Clone)
}

func testBuffer_Clone(t *testing.T) {
	s := createStorage(t, 2, 16)
	ctx := t.Context()

	b0, err := s.GetBuffer(ctx, NewQueryByID(link.FileBlockID{}))
	if err != nil {
		t.Fatal(err)
	}

	b1, err := s.GetBuffer(ctx, NewQueryByID(link.FileBlockID{}))
	if err != nil {
		t.Fatal(err)
	}

	if r := b0.Reads(); r != 2 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 2)
	}

	if r := b1.Reads(); r != 2 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 2)
	}

	b0.Fill([]byte{1, 2, 3})

	b1.Clone(b0)

	if !slices.Equal(b0.Raw(), b1.Raw()) {
		t.Error("Should copy")
	}

	b0.Release()
	b1.Release()

	synctest.Wait()
}

func TestNode_Clear(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testNode_Clear)
}

func testNode_Clear(t *testing.T) {
	s := createStorage(t, 2, 8)
	b := createBuffer(t, s)

	base := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	empty := make([]byte, 8)

	data := slices.Clone(base)
	b.Fill(base)

	if !b.Dirty() {
		t.Error("should be dirty")
	}

	if s := b.Status(); s != BufferStatusDirty {
		t.Errorf("incorrect status: %v, expected: %v", s, BufferStatusDirty)
	}

	if !slices.Equal(data, base) {
		t.Error("should not change data")
	}

	b.Clear()

	if s := b.Status(); s != BufferStatusUninitialized {
		t.Errorf("incorrect status: %v, expected: %v", s, BufferStatusUninitialized)
	}

	if !slices.Equal(data, base) {
		t.Error("should not change data")
	}

	if raw := b.Raw(); !slices.Equal(raw, empty) {
		t.Errorf("incorrect data: %v, expected: %v", raw, empty)
	}

	b.Release()

	synctest.Wait()
}

func createBuffer(t *testing.T, s *Pool) *Buffer {
	b, err := s.GetBuffer(t.Context(), NewQueryByID(link.FileBlockID{}))
	if err != nil {
		t.Fatal(err)
	}

	return b
}

func createStorage(t *testing.T, max int, bs int16) *Pool {
	t.Helper()

	fsys := filetesting.New(nil)
	p, _ := createStorageWithFileSystem(t, max, bs, fsys)
	return p
}

func createStorageDelay(t *testing.T, max int, bs int16, delay time.Duration) *Pool {
	t.Helper()

	fsys := filetesting.NewCacheDelay(nil, delay)
	p, _ := createStorageWithFileSystem(t, max, bs, fsys)
	return p
}

func createStorageAndFileSystem(t *testing.T, max int, bs int16, delay time.Duration) (*Pool, *filecache.Cache, string) {
	t.Helper()

	fsys := filetesting.NewCacheDelay(nil, delay)
	p, dir := createStorageWithFileSystem(t, max, bs, fsys)
	return p, fsys, dir
}

func createStorageWithFileSystem(t *testing.T, max int, bs int16, fsys filecache.FileSystem) (*Pool, string) {
	t.Helper()

	dir := t.TempDir()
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

type testReturnProcessor struct {
	l list.List
}

func (t *testReturnProcessor) Drain() iter.Seq[*Buffer] {
	return func(yield func(*Buffer) bool) {
		for e := t.l.Front(); e != nil; e = e.Next() {
			if !yield(e.Value.(*Buffer)) {
				break
			}
		}
		t.l.Init()
	}
}

func (t *testReturnProcessor) GetBuffer(context.Context) (*Buffer, error) {
	b := t.l.Remove(t.l.Front()).(*Buffer)
	return b, nil
}

func (t *testReturnProcessor) Return(b *Buffer) {
	t.l.PushBack(b)
}

var _ ReturnProcessor = (*testReturnProcessor)(nil)
