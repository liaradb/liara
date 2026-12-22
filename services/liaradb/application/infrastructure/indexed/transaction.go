package indexed

import (
	"context"

	"github.com/liaradb/liaradb/access/log"
)

type Transaction interface {
	log.Log

	XLock(context.Context, string, string) error
	SLock(context.Context, string, string) error
}
