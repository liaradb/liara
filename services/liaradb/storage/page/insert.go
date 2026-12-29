package page

import "github.com/liaradb/liaradb/storage/link"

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

func (i *Insert) Redo(p *Page) {
	p.RecoverInsert(i.i, i.data)
}

func (i *Insert) Undo(p *Page) {
	panic("unimplemented")
}
