package page

type Clear struct {
	prev []byte
}

func NewClear(prev []byte) Clear {
	return Clear{
		prev: prev,
	}
}

func (c *Clear) Redo(p *Page) {
	p.RecoverClear()
}

func (c *Clear) Undo(p *Page) {
	p.RevertClear(c.prev)
}
