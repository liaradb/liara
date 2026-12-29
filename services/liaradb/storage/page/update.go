package page

import "github.com/liaradb/liaradb/storage/link"

type Update struct {
	i    link.SlotID
	data []byte
}

func NewUpdate(i link.SlotID, data []byte, prev []byte) Update {
	return Update{}
}

func (u *Update) Redo(p *Page) {
	p.RecoverUpdate(u.i, u.data)
}

func (u *Update) Undo(p *Page) {
	panic("unimplemented")
}
