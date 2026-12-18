package pool

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/util/testing/filetesting"
)

func TestBuffer_Latch(t *testing.T) {
	t.Parallel()
	t.Skip()
	synctest.Test(t, func(t *testing.T) {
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
	})
}

func TestBuffer_Load(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p, fs, _ := createPoolAndFileSystem(t, 1, 4, 0)
		ft := fs.FSYS().(*filetesting.FileSystem)
		ctx := t.Context()

		fn := link.NewFileName("test")
		b0, err := p.GetBuffer(ctx, NewQueryByID(fn.FileBlockID(0)))
		if err != nil {
			t.Fatal(err)
		}

		ft.SetFail(true)

		if err := b0.Load(); err == nil {
			t.Fatal("should return error")
		}

		ft.SetFail(false)

		if err := b0.Load(); err != nil {
			t.Fatal(err)
		}

		want := []byte{1, 2, 3, 4}
		b0.Fill(want)

		b0.Release()

		b1, err := p.GetBuffer(ctx, NewQueryNext(fn))
		if err != nil {
			t.Fatal(err)
		}

		ft.SetFail(true)

		if err := b1.Load(); err == nil {
			t.Fatal("should return error")
		}

		ft.SetFail(false)

		if err := b1.Load(); err != nil {
			t.Fatal(err)
		}

		if slices.Equal(b1.Raw(), want) {
			t.Error("Should have new data")
		}

		b1.Release()

		b2, err := p.GetBuffer(ctx, NewQueryByID(fn.FileBlockID(0)))
		if err != nil {
			t.Fatal(err)
		}

		if err := b2.Load(); err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(b2.Raw(), want) {
			t.Error("Should original data")
		}

		b2.Release()
	})
}

func TestBuffer_Clone(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := createPool(t, 2, 16)
		ctx := t.Context()

		b0, err := p.GetBuffer(ctx, NewQueryByID(link.FileBlockID{}))
		if err != nil {
			t.Fatal(err)
		}

		b1, err := p.GetBuffer(ctx, NewQueryByID(link.FileBlockID{}))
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
	})
}

func TestBuffer_Clear(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := createPool(t, 2, 8)
		b := createBuffer(t, p)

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
	})
}

func TestBuffer_Flush(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		p := createPool(t, 2, 8)
		b := createBuffer(t, p)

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

		if err := b.Flush(); err != nil {
			t.Fatal(err)
		}

		if b.Dirty() {
			t.Error("should not be dirty")
		}

		if s := b.Status(); s != BufferStatusLoaded {
			t.Errorf("incorrect status: %v, expected: %v", s, BufferStatusLoaded)
		}

		if !slices.Equal(data, base) {
			t.Error("should not change data")
		}

		if raw := b.Raw(); !slices.Equal(raw, data) {
			t.Errorf("incorrect data: %v, expected: %v", raw, empty)
		}

		b.Release()

		synctest.Wait()
	})
}
