package entity

import (
	"testing"

	"github.com/liaradb/liaradb/application/domain/value"
)

func TestTenant(t *testing.T) {
	t.Parallel()

	tid := value.NewTenantID()
	name := value.NewTenantName("name")
	tn := NewTenant(tid, name)

	const tenantSize = 16 + 8 + 256

	if s := tn.Size(); s != tenantSize {
		t.Errorf("incorrect size: %v, expected: %v", s, tenantSize)
	}

	if i := tn.ID(); i != tid {
		t.Errorf("incorrect id: %v, expected: %v", i, tid)
	}

	if v := tn.Version().Value(); v != 0 {
		t.Errorf("incorrect version: %v, expected: %v", v, 0)
	}

	if n := tn.Name(); n != name {
		t.Errorf("incorrect name: %v, expected: %v", n, name)
	}
}

func TestTenant_RestoreTenant(t *testing.T) {
	t.Parallel()

	tid := value.NewTenantID()
	name := value.NewTenantName("name")
	version := value.NewVersion(1)
	tn := RestoreTenant(tid, version, name)

	if i := tn.ID(); i != tid {
		t.Errorf("incorrect id: %v, expected: %v", i, tid)
	}

	if v := tn.Version(); v != version {
		t.Errorf("incorrect version: %v, expected: %v", v, version)
	}

	if n := tn.Name(); n != name {
		t.Errorf("incorrect name: %v, expected: %v", n, name)
	}
}

func TestTenant_Rename(t *testing.T) {
	t.Parallel()

	tid := value.NewTenantID()
	name := value.NewTenantName("name")
	tn := NewTenant(tid, name)

	name2 := value.NewTenantName("new name")
	tn.Rename(name2)

	if n := tn.Name(); n != name2 {
		t.Errorf("incorrect name: %v, expected: %v", n, name2)
	}

	if v := tn.Version().Value(); v != 1 {
		t.Errorf("incorrect version: %v, expected: %v", v, 1)
	}

}

func TestTenant_ReadWrite(t *testing.T) {
	t.Parallel()

	r, w := newReaderWriter()

	tid := value.NewTenantID()
	name := value.NewTenantName("name")
	tn := NewTenant(tid, name)

	if err := tn.Write(w); err != nil {
		t.Fatal(err)
	}

	tn1 := &Tenant{}
	if err := tn1.Read(r); err != nil {
		t.Fatal(err)
	}

	if *tn1 != *tn {
		t.Errorf("incorrect result: %v, expected: %v", *tn1, *tn)
	}
}
