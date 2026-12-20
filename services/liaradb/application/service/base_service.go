package service

import (
	"context"

	"github.com/liaradb/liaradb/application/domain/entity"
	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/application/infrastructure/idempotency"
	"github.com/liaradb/liaradb/application/infrastructure/indexed"
	"github.com/liaradb/liaradb/application/infrastructure/tablename"
	"github.com/liaradb/liaradb/application/infrastructure/tenant"
	"github.com/liaradb/liaradb/storage/transaction"
)

type baseService struct {
	txManager   *transaction.Manager
	tenant      *tenant.Tenant
	idempotency *idempotency.Idempotency
}

func newBaseService(
	txManager *transaction.Manager,
	tenant *tenant.Tenant,
	idempotency *idempotency.Idempotency,
) baseService {
	return baseService{
		txManager:   txManager,
		tenant:      tenant,
		idempotency: idempotency,
	}
}

func (s *baseService) insertRequestID(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
	rqid value.RequestID,
	now value.Time,
) error {
	return s.idempotency.Insert(ctx, tx, tn, rqid, entity.NewRequestLog(rqid, now))
}

func (s *baseService) testRequestID(
	ctx context.Context,
	tx indexed.Transaction,
	tn tablename.TableName,
	rqid value.RequestID,
) (bool, error) {
	return s.idempotency.Test(ctx, tx, tn, rqid)
}

func (s *baseService) initTransaction(ctx context.Context, tid value.TenantID) (*transaction.Transaction, error) {
	tx, err := s.txManager.Next(ctx)
	if err != nil {
		return nil, err
	}

	ok := false
	defer func() {
		if !ok {
			tx.Release()
		}
	}()

	if tid == value.DefaultTenantID {
		ok = true
		return tx, nil
	}

	if _, err := s.tenant.Get(ctx, tx, tid); err != nil {
		return nil, err
	}

	ok = true
	return tx, nil
}
