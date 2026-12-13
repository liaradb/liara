package locktable

import (
	"context"
	"testing"
	"time"

	"github.com/liaradb/liaradb/util/testing/should"
)

func TestLockTable(t *testing.T) {
	t.Parallel()

	t.Run("should XLock", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())

		ctx := t.Context()
		if !lt.xLock(ctx, 0) {
			t.Fatal("should get lock")
		}
	}))

	t.Run("should not XLock twice", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		lt.xLock(ctx, 0)

		ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()
		if lt.xLock(ctx, 0) {
			t.Fatal("should not get lock")
		}
	}))

	t.Run("should XLock after release XLock", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		lt.xLock(ctx, 0)
		go func() {
			time.Sleep(1 * time.Second)

			lt.release(0)
		}()

		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if !lt.xLock(ctx, 0) {
			t.Fatal("should get lock")
		}
	}))

	t.Run("should XLock after failed XLock", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		lt.xLock(ctx, 0)

		ctx1, cancel1 := context.WithTimeout(ctx, 1*time.Second)
		defer cancel1()
		if lt.xLock(ctx1, 0) {
			t.Fatal("should not get lock")
		}

		lt.release(0)
		if !lt.xLock(ctx, 0) {
			t.Fatal("should get lock")
		}
	}))

	t.Run("should SLock", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		if !lt.sLock(ctx, 0) {
			t.Fatal("should get lock")
		}
	}))

	t.Run("should SLock twice", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		if !lt.sLock(ctx, 0) {
			t.Fatal("should get lock")
		}

		if !lt.sLock(ctx, 0) {
			t.Fatal("should get lock")
		}
	}))

	t.Run("should not XLock while multiple SLock", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		if !lt.sLock(ctx, 0) {
			t.Fatal("should get lock")
		}

		if !lt.sLock(ctx, 0) {
			t.Fatal("should get lock")
		}

		lt.release(0)

		if !lt.sLock(ctx, 0) {
			t.Fatal("should get lock")
		}

		ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()

		if lt.xLock(ctx, 0) {
			t.Fatal("should not get XLock")
		}
	}))

	t.Run("should not SLock after XLock", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		lt.xLock(ctx, 0)

		ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()
		if lt.sLock(ctx, 0) {
			t.Fatal("should not get lock")
		}
	}))

	t.Run("should SLock after release XLock", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		lt.xLock(ctx, 0)
		go func() {
			time.Sleep(1 * time.Second)

			lt.release(0)
		}()

		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if !lt.sLock(ctx, 0) {
			t.Fatal("should get lock")
		}
	}))

	t.Run("should SLock after failed XLock", should.Sync(func(t *testing.T) {
		lt := New[int](1)
		lt.Run(t.Context())
		ctx := t.Context()

		lt.xLock(ctx, 0)

		ctx1, cancel1 := context.WithTimeout(ctx, 1*time.Second)
		defer cancel1()
		if lt.xLock(ctx1, 0) {
			t.Fatal("should not get lock")
		}

		lt.release(0)
		if !lt.sLock(ctx, 0) {
			t.Fatal("should get lock")
		}
	}))
}
