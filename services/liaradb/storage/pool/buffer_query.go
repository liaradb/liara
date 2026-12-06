package pool

import (
	"github.com/liaradb/liaradb/storage/link"
)

type BufferQuery interface {
	getBufferID(*Manager) (link.FileBlockID, bool, error)
}
