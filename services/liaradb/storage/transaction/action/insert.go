package action

import (
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/page"
)

type Insert struct {
	i    link.SlotID
	data []byte
}

func NewInsert(i link.SlotID, data []byte) Insert {
	return Insert{
		i:    i,
		data: data,
	}
}

func (i *Insert) Redo(p *page.Page) {
	p.RecoverInsert(i.i, i.data)
}

func (i *Insert) Undo(p *page.Page) {
	panic("unimplemented")
}
