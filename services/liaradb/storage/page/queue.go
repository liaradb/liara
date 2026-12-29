package page

import "slices"

type Queue struct {
	actions []Action
}

type Action interface {
	Redo(*Page)
	Undo(*Page)
}

func (q *Queue) Add(a Action) {
	q.actions = append(q.actions, a)
}

func (q *Queue) Redo(p *Page) {
	for _, a := range q.actions {
		a.Redo(p)
	}
}

func (q *Queue) Undo(p *Page) {
	for _, a := range slices.Backward(q.actions) {
		a.Undo(p)
	}
}
