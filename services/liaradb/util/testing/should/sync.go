package should

import (
	"testing"
	"testing/synctest"
)

func Sync(test func(*testing.T)) func(*testing.T) {
	return func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, test)
	}
}
