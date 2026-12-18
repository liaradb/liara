package pool

import (
	"container/list"
	"context"
	"fmt"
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
	f := t.l.Front()
	if f == nil {
		return nil, fmt.Errorf("no buffer")
	}

	return t.l.Remove(f).(*Buffer), nil
}

func (t *testReturnProcessor) Return(b *Buffer) {
	t.l.PushBack(b)
}

var _ ReturnProcessor = (*testReturnProcessor)(nil)
