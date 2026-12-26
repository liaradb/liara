package action

import (
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/page"
)

type Update struct {
	i    link.SlotID
	data []byte
}

func NewUpdate(i link.SlotID, data []byte, prev []byte) Update {
	return Update{}
}

func (u *Update) Redo(p *page.Page) {
	p.RecoverUpdate(u.i, u.data)
}

func (u *Update) Undo(p *page.Page) {
	panic("unimplemented")
}
