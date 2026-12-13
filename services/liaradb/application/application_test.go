package application

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liaradb/liaradb/util/testing/filetesting"
)

func TestApplication(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conf, err := LoadConfig("..")
		if err != nil {
			t.Fatal(err)
		}

		a := New(conf, filetesting.New(nil))

		ctx, cancel := context.WithTimeout(t.Context(), 1*time.Second)
		cancel()

		if err := a.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	})
}
