package controller

import (
	"context"
	"iter"

	"github.com/liaradb/liaradb/application/domain/command"
	"github.com/liaradb/liaradb/application/domain/entity"
	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/encoder/baseerror"
)

type testTenantService struct {
	tenants map[value.TenantID]*entity.Tenant
}

var _ TenantService = (*testTenantService)(nil)

func (ts *testTenantService) Create(ctx context.Context, cmd command.CreateTenant) (value.TenantID, error) {
	id := value.NewTenantID()
	if ts.tenants == nil {
		ts.tenants = make(map[value.TenantID]*entity.Tenant)
	}
	ts.tenants[id] = entity.NewTenant(id, cmd.TenantName)
	return id, nil
}

func (ts *testTenantService) Delete(ctx context.Context, cmd command.DeleteTenant) error {
	_, ok := ts.tenants[cmd.TenantID]
	if !ok {
		return baseerror.ErrNotFound
	}

	delete(ts.tenants, cmd.TenantID)
	return nil
}

func (ts *testTenantService) Get(ctx context.Context, tenantID value.TenantID) (*entity.Tenant, error) {
	t, ok := ts.tenants[tenantID]
	if !ok {
		return nil, baseerror.ErrNotFound
	}

	return t, nil
}

func (ts *testTenantService) List(ctx context.Context, limit int, offset int) iter.Seq2[*entity.Tenant, error] {
	return func(yield func(*entity.Tenant, error) bool) {
		for _, t := range ts.tenants {
			if !yield(t, nil) {
				return
			}
		}
	}
}

func (ts *testTenantService) Rename(ctx context.Context, cmd command.RenameTenant) error {
	t, ok := ts.tenants[cmd.TenantID]
	if !ok {
		return baseerror.ErrNotFound
	}

	t.Rename(cmd.TenantName)
	return nil
}
