package tenantfolder

import (
	"fmt"
	"testing"

	"github.com/liaradb/liaradb/application/domain/value"
)

func TestPartitionedTable(t *testing.T) {
	t.Parallel()

	tid := value.NewTenantID()
	tf := NewTenantFolder(tid)
	pid := value.NewPartitionID(2)

	name := "default"
	tbl := tf.PartitionedTable(name, pid)

	col := tbl.Collection()

	colWant := fmt.Sprintf("%v/%v--%08x.col", tid, name, 2)
	if s := col.String(); s != colWant {
		t.Errorf("incorrect string: %v, expected: %v", s, colWant)
	}

	idx := tbl.Index(1)

	idxWant := fmt.Sprintf("%v/%v--%08x--%08x.bt", tid, name, 1, 2)
	if s := idx.String(); s != idxWant {
		t.Errorf("incorrect string: %v, expected: %v", s, idxWant)
	}

	sWant := fmt.Sprintf("%v/%v--%08x", tid, name, 2)
	if s := tbl.String(); s != sWant {
		t.Errorf("incorrect string: %v, expected: %v", s, sWant)
	}
}
