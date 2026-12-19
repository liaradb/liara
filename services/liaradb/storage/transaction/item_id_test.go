package transaction

import (
	"fmt"
	"testing"

	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/application/infrastructure/tenantfolder"
)

func TestItemID(t *testing.T) {
	t.Parallel()

	id := "id"
	tid := value.NewTenantID()
	i := newItemID(tenantfolder.NewTenantFolder(tid).GlobalTable("table"), id)

	want := fmt.Sprintf("%v/table|%v", tid.String(), id)

	if s := i.String(); s != want {
		t.Errorf("incorrect string: %v, expected: %v", i, want)
	}
}
