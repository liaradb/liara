package pool

import (
	"github.com/liaradb/liaradb/storage/link"
)

type BufferQuery interface {
	getBufferID(*Pool) (link.FileBlockID, bool, error)
}
