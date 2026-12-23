package bufferlist

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/util/testing/storagetesting"
)

func TestBufferList(t *testing.T) {
	t.Parallel()

	t.Run("should pin", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		if i := b.FileBlockID().BlockID(); i != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, i)
		}
		if p := b.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}
	}))

	t.Run("should pin twice", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b0, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		if i := b0.FileBlockID().BlockID(); i != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, i)
		}
		if p := b0.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b0.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}

		b1, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		if i := b1.FileBlockID().BlockID(); i != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, i)
		}
		if p := b1.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b1.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}
	}))

	t.Run("should handle errors during pin", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		_, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should pin and release", storagetesting.Sync(2, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)

		fn := link.NewFileName("testfile")

		b0, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}
		if i := b0.FileBlockID().BlockID(); i != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, i)
		}
		if p := b0.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b0.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}

		b1, err := bl.Pin(ctx, fn.FileBlockID(2))
		if err != nil {
			t.Fatal(err)
		}
		if i := b1.FileBlockID().BlockID(); i != 2 {
			t.Fatalf("incorrect result: expected %v, recieved %v", 2, i)
		}
		if p := b1.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b1.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}

		bl.Release()

		synctest.Wait()
		if p := b0.Pins(); p != 0 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 0)
		}
		if r := b0.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}
		if p := b1.Pins(); p != 0 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 0)
		}
		if r := b1.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}
	}))

	t.Run("should get", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b0, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		b1, ok := bl.Get(fn.FileBlockID(1))
		if !ok {
			t.Fatal("should return value")
		} else if b1 != b0 {
			t.Errorf("incorrect result: %v, expected: %v", b1, b0)
		}

		if _, ok := bl.Get(fn.FileBlockID(2)); ok {
			t.Fatal("should not return value")
		}
	}))
}

func TestBufferList_PinNext(t *testing.T) {
	t.Parallel()

	t.Run("should pin next", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b, err := bl.PinNext(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}

		if i := b.FileBlockID().BlockID(); i != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, 1)
		}
		if p := b.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}
	}))

	t.Run("should pin next again", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b0, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		if i := b0.FileBlockID().BlockID(); i != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, i)
		}
		if p := b0.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b0.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}

		b1, err := bl.PinNext(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}

		synctest.Wait()

		if i := b1.FileBlockID().BlockID(); i != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, i)
		}
		if p := b1.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b1.Reads(); r != 2 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 2)
		}
	}))

	t.Run("should pin next and current", storagetesting.Sync(200, 1024, func(t *testing.T, s storagetesting.Storage) {
		tx := NewBufferList(s.Storage)
		defer tx.Release()

		fn := link.NewFileName("test")
		fbid0 := link.NewFileBlockID(fn, link.BlockID(0))
		b0, err := tx.Pin(t.Context(), fbid0)
		if err != nil {
			t.Fatal(err)
		}

		if v := b0.FileBlockID(); v != fbid0 {
			t.Errorf("incorrect block: %v, expected: %v", v, fbid0)
		}

		c0, err := tx.PinCurrent(t.Context(), fn)
		if err != nil {
			t.Fatal(err)
		}

		if v := c0.FileBlockID(); v != fbid0 {
			t.Errorf("incorrect block: %v, expected: %v", v, fbid0)
		}

		n0, err := tx.PinNext(t.Context(), fn)
		if err != nil {
			t.Fatal(err)
		}

		fbid1 := link.NewFileBlockID("test", link.BlockID(1))
		if v := n0.FileBlockID(); v != fbid1 {
			t.Errorf("incorrect block: %v, expected: %v", v, fbid1)
		}

		b1, err := tx.Pin(t.Context(), fbid1)
		if err != nil {
			t.Fatal(err)
		}

		if v := b1.FileBlockID(); v != fbid1 {
			t.Errorf("incorrect block: %v, expected: %v", v, fbid1)
		}

		c1, err := tx.PinCurrent(t.Context(), fn)
		if err != nil {
			t.Fatal(err)
		}

		if v := c1.FileBlockID(); v != fbid1 {
			t.Errorf("incorrect block: %v, expected: %v", v, fbid1)
		}
	}))

	t.Run("should handle errors during pin next", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		_, err := bl.PinNext(ctx, fn)
		if err == nil {
			t.Fatal("should return error")
		}
	}))
}

func TestBufferList_PinCurrent(t *testing.T) {
	t.Parallel()

	t.Run("should pin current", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b, err := bl.PinCurrent(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}

		if i := b.FileBlockID().BlockID(); i != 0 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, 0)
		}
		if p := b.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}
	}))

	t.Run("should pin current again", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b0, err := bl.Pin(ctx, fn.FileBlockID(0))
		if err != nil {
			t.Fatal(err)
		}

		if i := b0.FileBlockID().BlockID(); i != 0 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, 0)
		}
		if p := b0.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b0.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}

		b1, err := bl.PinCurrent(ctx, fn)
		if err != nil {
			t.Fatal(err)
		}

		synctest.Wait()

		if i := b1.FileBlockID().BlockID(); i != 0 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, 0)
		}
		if p := b1.Pins(); p != 1 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 1)
		}
		if r := b1.Reads(); r != 2 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 2)
		}
	}))

	t.Run("should handle errors during pin current", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		_, err := bl.PinCurrent(ctx, fn)
		if err == nil {
			t.Fatal("should return error")
		}
	}))
}
