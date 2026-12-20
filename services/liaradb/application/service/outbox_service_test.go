package service

import (
	"context"
	"reflect"
	"slices"
	"testing"
	"uuid"

	"github.com/liaradb/liaradb/application/domain/command"
	"github.com/liaradb/liaradb/application/domain/entity"
	"github.com/liaradb/liaradb/application/domain/globalversion"
	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/application/infrastructure/idempotency"
	"github.com/liaradb/liaradb/application/infrastructure/indexed"
	"github.com/liaradb/liaradb/application/infrastructure/outbox"
	"github.com/liaradb/liaradb/application/infrastructure/tenant"
	"github.com/liaradb/liaradb/structure/heap"
	"github.com/liaradb/liaradb/util/testing/should"
)

func TestOutboxService_Create(t *testing.T) {
	t.Parallel()

	t.Run("should create", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)
		idc := idempotency.New(ic)
		oc := outbox.New(ic)

		ts := NewTenantService(m, tc)
		os := NewOutboxService(m, tc, idc, oc)

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		pid := value.NewPartitionID(2)
		oid, err := os.CreateOutbox(t.Context(), tid, pid)
		if err != nil {
			t.Fatal(err)
		}

		o, err := os.GetOutbox(t.Context(), tid, oid)
		if err != nil {
			t.Fatal(err)
		}

		if i := o.ID(); i != oid {
			t.Errorf("incorrect id: %v, expected: %v", i, oid)
		}
		if i := o.PartitionID(); i != pid {
			t.Errorf("incorrect partition id: %v, expected: %v", i, pid)
		}
		if v, want := o.GlobalVersion(), globalversion.New(0); v != want {
			t.Errorf("incorrect global version: %v, expected: %v", v, want)
		}
		if v, want := o.SubVersion(), value.NewSubVersion(0); v != want {
			t.Errorf("incorrect sub version: %v, expected: %v", v, want)
		}
	}))

	t.Run("should return error if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)
		idc := idempotency.New(ic)
		oc := outbox.New(ic)

		ts := NewTenantService(m, tc)
		os := NewOutboxService(m, tc, idc, oc)

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		pid := value.NewPartitionID(2)
		if _, err := os.CreateOutbox(ctx, tid, pid); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should return error on get if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)
		idc := idempotency.New(ic)
		oc := outbox.New(ic)

		ts := NewTenantService(m, tc)
		os := NewOutboxService(m, tc, idc, oc)

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		pid := value.NewPartitionID(2)
		oid, err := os.CreateOutbox(t.Context(), tid, pid)
		if err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if _, err := os.GetOutbox(ctx, tid, oid); err == nil {
			t.Fatal("should return error")
		}
	}))
}

func TestOutboxService_Update(t *testing.T) {
	t.Parallel()

	t.Run("should update", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)
		idc := idempotency.New(ic)
		oc := outbox.New(ic)

		ts := NewTenantService(m, tc)
		os := NewOutboxService(m, tc, idc, oc)

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		pid := value.NewPartitionID(2)
		oid, err := os.CreateOutbox(t.Context(), tid, pid)
		if err != nil {
			t.Fatal(err)
		}

		gv := globalversion.New(10)
		sv := value.NewSubVersion(200)
		if err := os.UpdateOutboxPosition(t.Context(), tid, oid, gv, sv); err != nil {
			t.Fatal(err)
		}

		o, err := os.GetOutbox(t.Context(), tid, oid)
		if err != nil {
			t.Fatal(err)
		}

		if i := o.ID(); i != oid {
			t.Errorf("incorrect id: %v, expected: %v", i, oid)
		}
		if i := o.PartitionID(); i != pid {
			t.Errorf("incorrect partition id: %v, expected: %v", i, pid)
		}
		if v := o.GlobalVersion(); v != gv {
			t.Errorf("incorrect global version: %v, expected: %v", v, gv)
		}
		if v := o.SubVersion(); v != sv {
			t.Errorf("incorrect sub version: %v, expected: %v", v, sv)
		}
	}))

	t.Run("should return error if outbox does not exist", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)
		idc := idempotency.New(ic)
		oc := outbox.New(ic)

		ts := NewTenantService(m, tc)
		os := NewOutboxService(m, tc, idc, oc)

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		gv := globalversion.New(10)
		sv := value.NewSubVersion(200)
		if err := os.UpdateOutboxPosition(t.Context(), tid, value.NewOutboxID(), gv, sv); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should return error if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)
		idc := idempotency.New(ic)
		oc := outbox.New(ic)

		ts := NewTenantService(m, tc)
		os := NewOutboxService(m, tc, idc, oc)

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		pid := value.NewPartitionID(2)
		oid, err := os.CreateOutbox(t.Context(), tid, pid)
		if err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		gv := globalversion.New(10)
		sv := value.NewSubVersion(200)
		if err := os.UpdateOutboxPosition(ctx, tid, oid, gv, sv); err == nil {
			t.Fatal("should return error")
		}
	}))
}

func TestOutboxService_ListOutboxes(t *testing.T) {
	t.Parallel()

	t.Run("should list", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)
		idc := idempotency.New(ic)
		oc := outbox.New(ic)

		ts := NewTenantService(m, tc)
		os := NewOutboxService(m, tc, idc, oc)

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		pid0 := value.NewPartitionID(2)
		oid0, err := os.CreateOutbox(t.Context(), tid, pid0)
		if err != nil {
			t.Fatal(err)
		}

		pid1 := value.NewPartitionID(3)
		oid1, err := os.CreateOutbox(t.Context(), tid, pid1)
		if err != nil {
			t.Fatal(err)
		}

		pid2 := value.NewPartitionID(4)
		oid2, err := os.CreateOutbox(t.Context(), tid, pid2)
		if err != nil {
			t.Fatal(err)
		}

		want := []*entity.Outbox{
			entity.NewOutbox(oid0, pid0),
			entity.NewOutbox(oid1, pid1),
			entity.NewOutbox(oid2, pid2),
		}

		slices.SortFunc(want, func(a, b *entity.Outbox) int {
			return a.ID().Compare(uuid.UUID(b.ID().Bytes()))
		})

		result := make([]*entity.Outbox, 0, len(want))
		for o, err := range os.ListOutboxes(t.Context(), tid) {
			if err != nil {
				t.Fatal(err)
			}

			result = append(result, o)
		}

		if !reflect.DeepEqual(result, want) {
			t.Errorf("incorrect result: %v, expected: %v", result, want)
		}

		for range os.ListOutboxes(t.Context(), tid) {
			break
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		c := 0
		for _, err := range os.ListOutboxes(ctx, tid) {
			if err == nil {
				t.Fatal("should return error")
			}

			c++
		}
		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}
	}))
}
