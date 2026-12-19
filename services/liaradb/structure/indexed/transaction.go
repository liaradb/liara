package indexed

import (
	"context"

	"github.com/liaradb/liaradb/structure/log"
	"github.com/liaradb/liaradb/structure/tablename"
)

type Transaction interface {
	log.Log

	XLock(context.Context, tablename.TableName, string) error
	SLock(context.Context, tablename.TableName, string) error
}
