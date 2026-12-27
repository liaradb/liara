package action

import (
	"slices"

	"github.com/liaradb/liaradb/storage/page"
)

type Queue struct {
	actions []Action
}

type Action interface {
	Redo(*page.Page)
	Undo(*page.Page)
}

func (q *Queue) Add(a Action) {
	q.actions = append(q.actions, a)
}

func (q *Queue) Redo(p *page.Page) {
	for _, a := range q.actions {
		a.Redo(p)
	}
}

func (q *Queue) Undo(p *page.Page) {
	for _, a := range slices.Backward(q.actions) {
		a.Undo(p)
	}
}
