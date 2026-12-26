package action

import "github.com/liaradb/liaradb/storage/page"

type UpdateHeader struct {
	data []byte
	prev []byte
}

func NewUpdateHeader(data []byte, prev []byte) UpdateHeader {
	return UpdateHeader{
		data: data,
		prev: prev,
	}
}

func (u *UpdateHeader) Redo(p *page.Page) {
	p.RecoverHeader(u.data)

}

func (u *UpdateHeader) Undo(p *page.Page) {
	panic("unimplemented")
}
