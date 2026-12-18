package bufferlist

import (
	"slices"
	"testing"

	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/util/testing/storagetesting"
)

func TestBuffer(t *testing.T) {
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

	t.Run("should release if not dirty", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		b.Release()
		if err := s.Storage.FlushUnpinned(ctx); err != nil {
			t.Fatal(err)
		}

		if i := b.FileBlockID().BlockID(); i != 1 {
			t.Errorf("incorrect result: expected %v, recieved %v", 1, i)
		}
		if p := b.Pins(); p != 0 {
			t.Errorf("incorrect pins: %v, expected: %v", p, 0)
		}
		if r := b.Reads(); r != 1 {
			t.Errorf("incorrect reads: %v, expected: %v", r, 1)
		}
	}))

	t.Run("should not release if dirty", storagetesting.Sync(1, 1024, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		bl := NewBufferList(s.Storage)
		defer bl.Release()

		fn := link.NewFileName("testfile")

		b, err := bl.Pin(ctx, fn.FileBlockID(1))
		if err != nil {
			t.Fatal(err)
		}

		b.SetDirty()
		b.Release()
		if err := s.Storage.FlushUnpinned(ctx); err != nil {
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

	t.Run("should get raw data", storagetesting.Sync(1, 4, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		fbid := link.NewFileName("testfile").FileBlockID(1)

		// Prepare Buffer content
		sb, err := s.Storage.Request(ctx, fbid)
		if err != nil {
			t.Fatal(err)
		}

		want := []byte{1, 2, 3, 4}
		sb.Fill(want)
		if err := sb.Flush(); err != nil {
			t.Fatal(err)
		}

		sb.Release()

		bl := NewBufferList(s.Storage)
		defer bl.Release()

		b, err := bl.Pin(ctx, fbid)
		if err != nil {
			t.Fatal(err)
		}

		if r := b.Raw(); !slices.Equal(r, want) {
			t.Errorf("incorrect raw data: %v, expected: %v", r, want)
		}
	}))

	t.Run("should clone data", storagetesting.Sync(2, 4, func(t *testing.T, s storagetesting.Storage) {
		ctx := t.Context()
		fn := link.NewFileName("testfile")
		fbid0 := fn.FileBlockID(0)
		fbid1 := fn.FileBlockID(1)

		// Prepare Buffer content
		sb, err := s.Storage.Request(ctx, fbid0)
		if err != nil {
			t.Fatal(err)
		}

		want := []byte{1, 2, 3, 4}
		sb.Fill(want)
		if err := sb.Flush(); err != nil {
			t.Fatal(err)
		}

		sb.Release()

		bl := NewBufferList(s.Storage)
		defer bl.Release()

		b0, err := bl.Pin(ctx, fbid0)
		if err != nil {
			t.Fatal(err)
		}

		if r := b0.Raw(); !slices.Equal(r, want) {
			t.Errorf("incorrect raw data: %v, expected: %v", r, want)
		}

		b1, err := bl.Pin(ctx, fbid1)
		if err != nil {
			t.Fatal(err)
		}

		b1.Clone(b0)

		if b0.Dirty() {
			t.Error("should not be dirty")
		}
		if !b1.Dirty() {
			t.Error("should be dirty")
		}
		if r := b1.Raw(); !slices.Equal(r, want) {
			t.Errorf("incorrect raw data: %v, expected: %v", r, want)
		}
	}))
}
