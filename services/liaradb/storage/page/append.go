package page

type Append struct {
	data []byte
}

func NewAppend(data []byte) Append {
	return Append{
		data: data,
	}
}

func (a *Append) Redo(p *Page) {
	p.RecoverAppend(a.data)
}

func (a *Append) Undo(p *Page) {
	p.RevertAppend()
}
