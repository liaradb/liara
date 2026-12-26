package action

import (
	"github.com/liaradb/liaradb/storage/page"
)

type Append struct {
	data []byte
}

func NewAppend(data []byte) Append {
	return Append{
		data: data,
	}
}

func (a *Append) Redo(p *page.Page) {
	p.RecoverAppend(a.data)
}

func (a *Append) Undo(p *page.Page) {
	p.RevertAppend()
}
