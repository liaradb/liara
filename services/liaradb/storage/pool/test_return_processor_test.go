package pool

import (
	"container/list"
	"context"
	"iter"
)

type testReturnProcessor struct {
	l list.List
}

func (t *testReturnProcessor) Drain() iter.Seq[*Buffer] {
	return func(yield func(*Buffer) bool) {
		for e := t.l.Front(); e != nil; e = e.Next() {
			if !yield(e.Value.(*Buffer)) {
				break
			}
		}
		t.l.Init()
	}
}

func (t *testReturnProcessor) GetBuffer(context.Context) (*Buffer, error) {
	b := t.l.Remove(t.l.Front()).(*Buffer)
	return b, nil
}

func (t *testReturnProcessor) Return(b *Buffer) {
	t.l.PushBack(b)
}

var _ ReturnProcessor = (*testReturnProcessor)(nil)
