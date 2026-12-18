package pool

import "github.com/liaradb/liaradb/storage/buffer/link"

type BufferQuery interface {
	getBufferID(*Pool) (link.FileBlockID, bool, error)
}
