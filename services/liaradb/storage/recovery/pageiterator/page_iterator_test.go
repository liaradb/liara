package pageiterator

import (
	"testing"
	"testing/synctest"

	"github.com/liaradb/liaradb/storage/recovery/logpage"
	"github.com/liaradb/liaradb/storage/recovery/pagepool"
	"github.com/liaradb/liaradb/storage/recovery/pagequeue"
	"github.com/liaradb/liaradb/storage/recovery/segment"
	"github.com/liaradb/liaradb/storage/recovery/span"
	"github.com/liaradb/liaradb/util/gojoin"
	"github.com/liaradb/liaradb/util/testing/filetesting"
	"github.com/liaradb/liaradb/util/testing/should"
)

func TestPageIterator_Forward(t *testing.T) {
	t.Parallel()

	t.Run("should handle empty", should.Sync(func(t *testing.T) {
		fsys := filetesting.New(nil)
		dir := "dir"

		const (
			size           = 128
			writeQueueSize = 100
		)

		sl := segment.NewList(fsys, dir, size, 1)
		if _, err := sl.Init(); err != nil {
			t.Fatal(err)
		}

		pl := pagepool.New(size, span.FragmentHeaderSize)
		pi := New(sl, pl, func() *testRecord { return newTestRecord(100) })

		c := 0
		for _, err := range pi.Forward(logpage.NewLogSequenceNumber(0)) {
			if err != nil {
				t.Fatal(err)
			}
			c++
		}
		if c != 0 {
			t.Error("should have no records")
		}
	}))

	t.Run("should run", should.Sync(func(t *testing.T) {
		fsys := filetesting.New(nil)
		dir := "dir"

		const (
			size           = 128
			writeQueueSize = 100
		)

		sl := segment.NewList(fsys, dir, size, 1)
		if _, err := sl.Init(); err != nil {
			t.Error(err)
		}

		pl := pagepool.New(size, span.FragmentHeaderSize)
		pq := pagequeue.New[*testRecord](sl, pl, writeQueueSize)

		g := gojoin.New(t.Context())
		g.Go(pq.Run)

		numberOfRecords := 100

		for i := range numberOfRecords {
			rc := newTestRecord(100)
			rc.SetLogSequenceNumber(logpage.NewLogSequenceNumber(uint64(i)))
			if err := pq.Append(t.Context(), rc); err != nil {
				t.Fatal(err)
			}
		}

		if err := pq.Flush(t.Context()); err != nil {
			t.Fatal(err)
		}

		synctest.Wait()
		g.Cancel()
		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}

		if err := sl.Close(); err != nil {
			t.Fatal(err)
		}

		sl = segment.NewList(fsys, dir, size, 1)
		pi := New(sl, pl, func() *testRecord { return newTestRecord(100) })

		c := 0
		for rc, err := range pi.Forward(logpage.NewLogSequenceNumber(0)) {
			if err != nil {
				t.Fatal(err)
			}

			want := uint64(c)
			if lsn := rc.LogSequenceNumber().Value(); lsn != want {
				t.Errorf("incorrect lsn: %v, expected: %v", lsn, want)
			}

			c++
		}

		if c != numberOfRecords {
			t.Errorf("incorrect count: %v, expected: %v", c, numberOfRecords)
		}

		for range pi.Forward(logpage.NewLogSequenceNumber(0)) {
			break
		}
	}))

	t.Run("should handle record read error", should.Sync(func(t *testing.T) {
		fsys := filetesting.New(nil)
		dir := "dir"

		const (
			size           = 128
			writeQueueSize = 100
		)

		sl := segment.NewList(fsys, dir, size, 1)
		if _, err := sl.Init(); err != nil {
			t.Error(err)
		}

		pl := pagepool.New(size, span.FragmentHeaderSize)
		pq := pagequeue.New[*testRecord](sl, pl, writeQueueSize)

		g := gojoin.New(t.Context())
		g.Go(pq.Run)

		numberOfRecords := 100

		for i := range numberOfRecords {
			rc := newTestRecord(100)
			rc.SetLogSequenceNumber(logpage.NewLogSequenceNumber(uint64(i)))
			if err := pq.Append(t.Context(), rc); err != nil {
				t.Fatal(err)
			}
		}

		if err := pq.Flush(t.Context()); err != nil {
			t.Fatal(err)
		}

		synctest.Wait()
		g.Cancel()
		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}

		if err := sl.Close(); err != nil {
			t.Fatal(err)
		}

		sl = segment.NewList(fsys, dir, size, 1)
		pi := New(sl, pl, func() *testRecordReadError { return newTestRecordReadError(100) })

		for _, err := range pi.Forward(logpage.NewLogSequenceNumber(0)) {
			if err == nil {
				t.Fatal("should be error")
			}
		}
	}))
}

func TestPageIterator_Reverse(t *testing.T) {
	t.Parallel()

	t.Run("should handle empty", should.Sync(func(t *testing.T) {
		fsys := filetesting.New(nil)
		dir := "dir"

		const (
			size           = 128
			writeQueueSize = 100
		)

		sl := segment.NewList(fsys, dir, size, 1)
		if _, err := sl.Init(); err != nil {
			t.Fatal(err)
		}

		pl := pagepool.New(size, span.FragmentHeaderSize)
		pi := New(sl, pl, func() *testRecord { return newTestRecord(100) })

		c := 0
		for _, err := range pi.Reverse() {
			if err != nil {
				t.Fatal(err)
			}
			c++
		}
		if c != 0 {
			t.Error("should have no records")
		}
	}))

	t.Run("should run", should.Sync(func(t *testing.T) {
		fsys := filetesting.New(nil)
		dir := "dir"

		const (
			size           = 80
			writeQueueSize = 100
		)

		sl := segment.NewList(fsys, dir, size, 1)
		if _, err := sl.Init(); err != nil {
			t.Error(err)
		}

		pl := pagepool.New(size, span.FragmentHeaderSize)
		pq := pagequeue.New[*testRecord](sl, pl, writeQueueSize)

		g := gojoin.New(t.Context())
		g.Go(pq.Run)

		numberOfRecords := 100

		for i := range numberOfRecords {
			rc := newTestRecord(100)
			rc.SetLogSequenceNumber(logpage.NewLogSequenceNumber(uint64(i)))
			if err := pq.Append(t.Context(), rc); err != nil {
				t.Error(err)
			}
		}

		if err := pq.Flush(t.Context()); err != nil {
			t.Error(err)
		}

		synctest.Wait()
		g.Cancel()
		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}

		if err := sl.Close(); err != nil {
			t.Error(err)
		}

		sl = segment.NewList(fsys, dir, size, 1)
		pi := New(sl, pl, func() *testRecord { return newTestRecord(100) })

		c := 0
		reverseIndex := numberOfRecords - 1
		for rc, err := range pi.Reverse() {
			if err != nil {
				t.Fatal(err)
			}

			want := uint64(reverseIndex)
			if lsn := rc.LogSequenceNumber().Value(); lsn != want {
				t.Errorf("incorrect lsn: %v, expected: %v", lsn, want)
			}

			c++
			reverseIndex--
		}

		if c != numberOfRecords {
			t.Errorf("incorrect count: %v, expected: %v", c, numberOfRecords)
		}

		for range pi.Reverse() {
			break
		}
	}))

	t.Run("should handle record read error", should.Sync(func(t *testing.T) {
		fsys := filetesting.New(nil)
		dir := "dir"

		const (
			size           = 80
			writeQueueSize = 100
		)

		sl := segment.NewList(fsys, dir, size, 1)
		if _, err := sl.Init(); err != nil {
			t.Error(err)
		}

		pl := pagepool.New(size, span.FragmentHeaderSize)
		pq := pagequeue.New[*testRecord](sl, pl, writeQueueSize)

		g := gojoin.New(t.Context())
		g.Go(pq.Run)

		numberOfRecords := 100

		for i := range numberOfRecords {
			rc := newTestRecord(100)
			rc.SetLogSequenceNumber(logpage.NewLogSequenceNumber(uint64(i)))
			if err := pq.Append(t.Context(), rc); err != nil {
				t.Error(err)
			}
		}

		if err := pq.Flush(t.Context()); err != nil {
			t.Error(err)
		}

		synctest.Wait()
		g.Cancel()
		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}

		if err := sl.Close(); err != nil {
			t.Error(err)
		}

		sl = segment.NewList(fsys, dir, size, 1)
		pi := New(sl, pl, func() *testRecordReadError { return newTestRecordReadError(100) })

		for _, err := range pi.Reverse() {
			if err == nil {
				t.Fatal("should be error")
			}
		}
	}))
}
