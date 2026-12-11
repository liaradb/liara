package gojoin

import (
	"context"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liaradb/liaradb/util/testing/should"
)

func TestGroup(t *testing.T) {
	t.Parallel()

	t.Run("should wait none", should.Sync(func(t *testing.T) {
		g := New(t.Context())
		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}
	}))

	t.Run("should wait one", should.Sync(func(t *testing.T) {
		g := New(t.Context())

		c := 0
		g.Go(func(ctx context.Context) error {
			time.Sleep(1 * time.Second)
			c++
			return nil
		})

		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}

		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}
	}))

	t.Run("should wait multiple", should.Sync(func(t *testing.T) {
		g := New(t.Context())

		c := 0
		g.Go(func(ctx context.Context) error {
			time.Sleep(1 * time.Second)
			c += 1
			return nil
		})
		g.Go(func(ctx context.Context) error {
			time.Sleep(1 * time.Second)
			c += 10
			return nil
		})
		g.Go(func(ctx context.Context) error {
			time.Sleep(1 * time.Second)
			c += 100
			return nil
		})

		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}

		if c != 111 {
			t.Errorf("incorrect count: %v, expected: %v", c, 111)
		}
	}))

	t.Run("should wait again", should.Sync(func(t *testing.T) {
		g := New(t.Context())

		c := 0
		g.Go(func(ctx context.Context) error {
			time.Sleep(1 * time.Second)
			c += 1
			return nil
		})

		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}

		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}

		g.Go(func(ctx context.Context) error {
			time.Sleep(1 * time.Second)
			c += 10
			return nil
		})

		if err := g.Wait(); err != nil {
			t.Fatal(err)
		}

		if c != 11 {
			t.Errorf("incorrect count: %v, expected: %v", c, 11)
		}
	}))

	t.Run("should cancel on error", should.Sync(func(t *testing.T) {
		g := New(t.Context())

		c := 0
		g.Go(func(ctx context.Context) error {
			time.Sleep(1 * time.Second)
			c += 1
			return fmt.Errorf("error")
		})
		g.Go(func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return nil
			case <-wait(2 * time.Second):
				c += 10
				return nil
			}
		})
		g.Go(func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return nil
			case <-wait(2 * time.Second):
				c += 111
				return nil
			}
		})

		if err := g.Wait(); err == nil {
			t.Error("should return error")
		}

		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}

		synctest.Sleep(3 * time.Second)
	}))

	t.Run("should cancel on cancel", should.Sync(func(t *testing.T) {
		g := New(t.Context())

		c := 0
		g.Go(func(ctx context.Context) error {
			time.Sleep(1 * time.Second)
			c += 1
			g.Cancel()
			return nil
		})
		g.Go(func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return nil
			case <-wait(2 * time.Second):
				c += 10
				return nil
			}
		})
		g.Go(func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return nil
			case <-wait(2 * time.Second):
				c += 111
				return nil
			}
		})

		if err := g.Wait(); err != nil {
			t.Error(err)
		}

		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}

		synctest.Sleep(3 * time.Second)
	}))
}

func wait(d time.Duration) <-chan struct{} {
	c := make(chan struct{}, 1)
	go func() {
		time.Sleep(d)
		c <- struct{}{}
	}()
	return c
}
