package action

import "github.com/liaradb/liaradb/storage/page"

type Clear struct {
	prev []byte
}

func NewClear(prev []byte) Clear {
	return Clear{
		prev: prev,
	}
}

func (c *Clear) Redo(p *page.Page) {
	p.RecoverClear()
}

func (c *Clear) Undo(p *page.Page) {
	p.RevertClear(c.prev)
}
