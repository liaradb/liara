package query

import "github.com/liaradb/liaradb/application/domain/value"

type TestIdempotency struct {
	TenantID  value.TenantID
	RequestID value.RequestID
}
