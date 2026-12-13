package pool

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/util/testing/filetesting"
	"github.com/liaradb/liaradb/util/testing/should"
)

func TestPool(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testPool)
}

func testPool(t *testing.T) {
	p := createPool(t, 2, 16)
	ctx := t.Context()

	fn := link.NewFileName("testfile")

	fbid0 := fn.FileBlockID(1)
	b, err := p.GetBuffer(ctx, NewQueryByID(fbid0))
	if err != nil {
		t.Error(err)
	}

	if i := b.FileBlockID(); i != fbid0 {
		t.Errorf("incorrect block id: %v, expected: %v", i, fbid0)
	}

	if p := b.FileBlockID().BlockID(); p != 1 {
		t.Errorf("incorrect result: expected %v, recieved %v", 1, p)
	}

	if p := b.Pins(); p != 1 {
		t.Errorf("incorrect pins: %v, expected: %v", p, 1)
	}

	if r := b.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	data := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	b.Fill(data)

	if bytes := b.Raw(); !slices.Equal(bytes, data) {
		t.Errorf("incorrect raw value: %v, expected: %v", bytes, data)
	}

	fbid1 := fn.FileBlockID(2)
	b0, err := p.GetBuffer(ctx, NewQueryByID(fbid1))
	if err != nil {
		t.Error(err)
	}

	if i := b0.FileBlockID(); i != fbid1 {
		t.Errorf("incorrect block id: %v, expected: %v", i, fbid1)
	}

	if p := b0.FileBlockID().BlockID(); p != 2 {
		t.Errorf("incorrect result: expected %v, recieved %v", 2, p)
	}

	if p := b0.Pins(); p != 1 {
		t.Errorf("incorrect pins: %v, expected: %v", p, 1)
	}

	if r := b.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	b.Release()
	b0.Release()

	_ = p.GetDirtyIDs()

	if p := b.Pins(); p != 0 {
		t.Errorf("incorrect pins: %v, expected: %v", p, 0)
	}

	if r := b.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	if p := b0.Pins(); p != 0 {
		t.Errorf("incorrect pins: %v, expected: %v", p, 0)
	}

	if r := b0.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}
}

func TestPool_Pinned(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testPool_Pinned)
}

func testPool_Pinned(t *testing.T) {
	p := createPool(t, 2, 32)
	ctx := t.Context()

	fn := link.NewFileName("testfile")
	fbid := fn.FileBlockID(0)

	b, err := p.GetBuffer(ctx, NewQueryByID(fbid))
	if err != nil {
		t.Fatal(err)
	}

	if b.Dirty() {
		t.Error("should not be dirty")
	}

	b.Fill([]byte{1})

	if !b.Dirty() {
		t.Error("should be dirty")
	}

	b0, err := p.GetBuffer(ctx, NewQueryByID(fbid))
	if err != nil {
		t.Fatal(err)
	}

	if !b0.Dirty() {
		t.Error("should be dirty")
	}

	b.Release()
	b0.Release()
}

func TestPool_Reads(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testPool_Reads)
}

func testPool_Reads(t *testing.T) {
	p := createPool(t, 1, 32)
	ctx := t.Context()

	fn := link.NewFileName("testfile")
	fbid0 := fn.FileBlockID(0)
	fbid1 := fn.FileBlockID(1)

	// Request Buffer 0
	b0, err := p.GetBuffer(ctx, NewQueryByID(fbid0))
	if err != nil {
		t.Fatal(err)
	}

	if r := b0.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	b0.Release()

	// Request Buffer 0 again
	b0, err = p.GetBuffer(ctx, NewQueryByID(fbid0))
	if err != nil {
		t.Fatal(err)
	}

	if r := b0.Reads(); r != 2 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 2)
	}

	b0.Release()

	// Request Buffer 1
	b1, err := p.GetBuffer(ctx, NewQueryByID(fbid1))
	if err != nil {
		t.Fatal(err)
	}

	if r := b1.Reads(); r != 1 {
		t.Errorf("incorrect reads: %v, expected: %v", r, 1)
	}

	b1.Release()

	synctest.Wait()
}

func TestPool_Request__AlreadyLoaded(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testPool_Request__AlreadyLoaded)
}

func testPool_Request__AlreadyLoaded(t *testing.T) {
	p := createPool(t, 1, 16)
	ctx := t.Context()

	fn := link.NewFileName("testfile")
	b0, err := p.GetBuffer(ctx, NewQueryByID(fn.FileBlockID(0)))
	if err != nil {
		t.Fatal(err)
	}

	b0.Release()

	b1, err := p.GetBuffer(ctx, NewQueryByID(fn.FileBlockID(0)))
	if err != nil {
		t.Fatal(err)
	}

	b1.Release()
}

func TestPool_RequestCurrent_RequestNext(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testPool_RequestCurrent_RequestNext)
}

func testPool_RequestCurrent_RequestNext(t *testing.T) {
	p := createPool(t, 1, 16)
	ctx := t.Context()

	fn := link.NewFileName("testfile")

	b0, err := p.GetBuffer(ctx, NewQueryCurrent(fn))
	if err != nil {
		t.Fatal(err)
	}

	if p := b0.FileBlockID().BlockID().Value(); p != 0 {
		t.Errorf("incorrect position: %v, expected: %v", p, 0)
	}

	b0.Release()

	b1, err := p.GetBuffer(ctx, NewQueryNext(fn))
	if err != nil {
		t.Fatal(err)
	}

	if p := b1.FileBlockID().BlockID().Value(); p != 1 {
		t.Errorf("incorrect position: %v, expected: %v", p, 1)
	}

	// Should be clear
	for _, d := range b1.Raw() {
		if d != 0 {
			t.Errorf("incorrect value: %v, expected: %v", d, 0)
		}
	}

	if s := b1.Status(); s != BufferStatusUninitialized {
		t.Errorf("incorrect status: %v, expected: %v", s, BufferStatusUninitialized)
	}

	b1.Release()

	b2, err := p.GetBuffer(ctx, NewQueryNext(fn))
	if err != nil {
		t.Fatal(err)
	}

	if p := b2.FileBlockID().BlockID().Value(); p != 2 {
		t.Errorf("incorrect position: %v, expected: %v", p, 2)
	}

	// Should be clear
	for _, d := range b2.Raw() {
		if d != 0 {
			t.Errorf("incorrect value: %v, expected: %v", d, 0)
		}
	}

	if s := b2.Status(); s != BufferStatusUninitialized {
		t.Errorf("incorrect status: %v, expected: %v", s, BufferStatusUninitialized)
	}

	b2.Release()

	b3, err := p.GetBuffer(ctx, NewQueryCurrent(fn))
	if err != nil {
		t.Fatal(err)
	}

	if p := b3.FileBlockID().BlockID().Value(); p != 2 {
		t.Errorf("incorrect position: %v, expected: %v", p, 2)
	}

	b3.Release()
}

func TestPool_Highwater(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testPool_Highwater)
}

func testPool_Highwater(t *testing.T) {
	p := createPool(t, 1, 16)
	ctx := t.Context()

	fn := link.NewFileName("testfile")

	if h, err := p.HighWater(fn); err != nil {
		t.Fatal(err)
	} else if h != 0 {
		t.Errorf("incorrect highwater: %v, expected: %v", h, link.BlockID(0))
	}

	if b, err := p.GetBuffer(ctx, NewQueryNext(fn)); err != nil {
		t.Fatal(err)
	} else {
		b.Release()
	}

	if h, err := p.HighWater(fn); err != nil {
		t.Fatal(err)
	} else if h != 1 {
		t.Errorf("incorrect highwater: %v, expected: %v", h, link.BlockID(1))
	}
}

func TestPool_Release__NonBlocking(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testPool_Release__NonBlocking)
}

func testPool_Release__NonBlocking(t *testing.T) {
	p, fsys, _ := createPoolAndFileSystem(t, 2, 16, 1*time.Second)
	ctx := t.Context()

	fn := link.NewFileName("testfile")

	wg := sync.WaitGroup{}

	step0 := make(chan struct{})
	step1 := make(chan struct{})

	// If blocking, forces waits
	// Request Block 0 -> success
	// Request Block 1 -> success
	// Lock FileSystem
	// Request Highwater -> waiting, blocks releases
	// Release Block 0 -> waiting
	// Release Block 1 -> waiting
	// Unlock FileSystem
	// Complete Highwater
	// Complete Release Block 0
	// Complete Release Block 1

	wg.Go(func() {
		b0, err := p.GetBuffer(ctx, NewQueryByID(fn.FileBlockID(0)))
		if err != nil {
			t.Fatal(err)
		}

		b1, err := p.GetBuffer(ctx, NewQueryByID(fn.FileBlockID(1)))
		if err != nil {
			t.Fatal(err)
		}

		close(step0)
		<-step1

		time.Sleep(2 * time.Second)

		b0.Release()
		b1.Release()
		fsys.FSYS().(*filetesting.FileSystem).UnLock()
	})

	wg.Go(func() {
		<-step0

		fsys.FSYS().(*filetesting.FileSystem).Lock()
		close(step1)

		_, err := p.HighWater(fn)
		if err != nil {
			t.Fatal(err)
		}
	})

	wg.Wait()
	synctest.Wait()
}

func TestPool_Count(t *testing.T) {
	t.Parallel()

	t.Run("should increment until max", should.Sync(func(t *testing.T) {
		p := createPool(t, 3, 16)
		fn := link.NewFileName("test")

		if c, want := p.CountPinned(), 0; c != want {
			t.Errorf("incorrect count: %v, expected: %v", c, want)
		}
		if c, want := p.Count(), 0; c != want {
			t.Errorf("incorrect count: %v, expected: %v", c, want)
		}

		b0, err := p.GetBuffer(t.Context(), NewQueryCurrent(fn))
		if err != nil {
			t.Fatal(err)
		}

		b0.Release()
		_ = p.GetDirtyIDs()

		if c, want := p.CountPinned(), 0; c != want {
			t.Errorf("incorrect count: %v, expected: %v", c, want)
		}
		if c, want := p.Count(), 1; c != want {
			t.Errorf("incorrect count: %v, expected: %v", c, want)
		}

		b1, err := p.GetBuffer(t.Context(), NewQueryNext(fn))
		if err != nil {
			t.Fatal(err)
		}

		b1.Release()
		_ = p.GetDirtyIDs()

		if c, want := p.CountPinned(), 0; c != want {
			t.Errorf("incorrect count: %v, expected: %v", c, want)
		}
		if c, want := p.Count(), 2; c != want {
			t.Errorf("incorrect count: %v, expected: %v", c, want)
		}

		b2, err := p.GetBuffer(t.Context(), NewQueryNext(fn))
		if err != nil {
			t.Fatal(err)
		}

		b2.Release()
		_ = p.GetDirtyIDs()

		if c, want := p.CountPinned(), 0; c != want {
			t.Errorf("incorrect count: %v, expected: %v", c, want)
		}
		if c, want := p.Count(), 3; c != want {
			t.Errorf("incorrect count: %v, expected: %v", c, want)
		}
	}))
}
