package service

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/liaradb/liaradb/access/heap"
	"github.com/liaradb/liaradb/application/collection/indexed"
	"github.com/liaradb/liaradb/application/collection/tenant"
	"github.com/liaradb/liaradb/application/domain/command"
	"github.com/liaradb/liaradb/application/domain/entity"
	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/storage/filecache"
	"github.com/liaradb/liaradb/util/testing/filetesting"
	"github.com/liaradb/liaradb/util/testing/should"
)

func TestTenantService_Create(t *testing.T) {
	t.Parallel()

	t.Run("should create", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := NewTenantService(m, tenant.New(ic))

		name := value.NewTenantName("name")
		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: name,
		})
		if err != nil {
			t.Fatal(err)
		}

		tn, err := ts.Get(t.Context(), tid)
		if err != nil {
			t.Fatal(err)
		}

		if i := tn.ID(); i != tid {
			t.Errorf("incorrect id: %v, expected: %v", i, i)
		}
		if n := tn.Name(); n != name {
			t.Errorf("incorrect name: %v, expected: %v", n, name)
		}
	}))

	t.Run("should return error if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := NewTenantService(m, tenant.New(ic))

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		name := value.NewTenantName("name")
		_, err := ts.Create(ctx, command.CreateTenant{
			TenantName: name,
		})
		if err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should return error on get if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := NewTenantService(m, tenant.New(ic))

		name := value.NewTenantName("name")
		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: name,
		})
		if err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if _, err := ts.Get(ctx, tid); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should return an error if file error", should.Sync(func(t *testing.T) {
		t.Skip()
		fs, dir := createFiles()
		m, _ := createManagerFromFileSystem(t, 1024, 1024, fs, dir)

		ic := indexed.New(heap.New())
		ts := NewTenantService(m, tenant.New(ic))

		fsys := fs.(*filecache.Cache).FSYS().(*filetesting.FileSystem)
		fsys.SetFail(true)
		defer func() {
			fsys.SetFail(false)
		}()

		name := value.NewTenantName("name")

		if _, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: name,
		}); err == nil {
			t.Fatal("should return error")
		}
	}))
}

func TestTenantService_Rename(t *testing.T) {
	t.Parallel()

	t.Run("should rename", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := NewTenantService(m, tenant.New(ic))

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		name := value.NewTenantName("name 1")
		if err := ts.Rename(t.Context(), command.RenameTenant{
			TenantID:   tid,
			TenantName: name,
		}); err != nil {
			t.Fatal(err)
		}

		tn, err := ts.Get(t.Context(), tid)
		if err != nil {
			t.Fatal(err)
		}

		if i := tn.ID(); i != tid {
			t.Errorf("incorrect id: %v, expected: %v", i, i)
		}
		if n := tn.Name(); n != name {
			t.Errorf("incorrect name: %v, expected: %v", n, name)
		}
	}))

	t.Run("should not rename if tenant does not exist", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := NewTenantService(m, tenant.New(ic))

		name := value.NewTenantName("name 1")
		if err := ts.Rename(t.Context(), command.RenameTenant{
			TenantID:   value.NewTenantID(),
			TenantName: name,
		}); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should return error if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := NewTenantService(m, tenant.New(ic))

		tid, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name"),
		})
		if err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		name := value.NewTenantName("name 1")
		if err := ts.Rename(ctx, command.RenameTenant{
			TenantID:   tid,
			TenantName: name,
		}); err == nil {
			t.Fatal("should return error")
		}
	}))
}

func TestTenantService_List(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := NewTenantService(m, tenant.New(ic))

		tid0, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name 0"),
		})
		if err != nil {
			t.Fatal(err)
		}

		tid1, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name 1"),
		})
		if err != nil {
			t.Fatal(err)
		}

		tid2, err := ts.Create(t.Context(), command.CreateTenant{
			TenantName: value.NewTenantName("name 2"),
		})
		if err != nil {
			t.Fatal(err)
		}

		want := []entity.Tenant{
			*entity.NewTenant(tid0, value.NewTenantName("name 0")),
			*entity.NewTenant(tid1, value.NewTenantName("name 1")),
			*entity.NewTenant(tid2, value.NewTenantName("name 2"))}
		slices.SortFunc(want, func(a, b entity.Tenant) int {
			return strings.Compare(a.ID().String(), b.ID().String())
		})

		result := make([]entity.Tenant, 0, len(want))
		for tn, err := range ts.List(t.Context(), 0, 0) {
			if err != nil {
				t.Fatal(err)
			}

			result = append(result, *tn)
		}
		slices.SortFunc(result, func(a, b entity.Tenant) int {
			return strings.Compare(a.ID().String(), b.ID().String())
		})

		if !slices.Equal(result, want) {
			t.Errorf("incorrect result: %v, expected: %v", result, want)
		}

		for range ts.List(t.Context(), 0, 0) {
			break
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		c := 0
		for _, err := range ts.List(ctx, 0, 0) {
			if err == nil {
				t.Fatal("should return error")
			}

			c++
		}
		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}

		synctest.Wait()
	})
}
