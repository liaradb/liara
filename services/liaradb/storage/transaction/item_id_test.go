package transaction

import (
	"fmt"
	"testing"
)

func TestItemID(t *testing.T) {
	t.Parallel()

	id := "id"
	i := newItemID("table", id)

	want := fmt.Sprintf("%v|%v", "table", id)

	if s := i.String(); s != want {
		t.Errorf("incorrect string: %v, expected: %v", i, want)
	}
}
