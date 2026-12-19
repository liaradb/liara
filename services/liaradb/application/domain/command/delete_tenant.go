package command

import "github.com/liaradb/liaradb/application/domain/value"

type DeleteTenant struct {
	TenantID value.TenantID
}
