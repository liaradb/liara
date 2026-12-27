package pagequeue

import (
	"math"

	"github.com/liaradb/liaradb/storage/recovery/logpage"
	"github.com/liaradb/liaradb/storage/recovery/pagepool"
	"github.com/liaradb/liaradb/storage/recovery/span"
)

type Tip struct {
	pool    *pagepool.PagePool
	current *logpage.LogPage
	pages   []*logpage.LogPage
	sizes   []int16
}

func NewTip(pool *pagepool.PagePool, current *logpage.LogPage) Tip {
	return Tip{
		pool:    pool,
		current: current,
	}
}

// Request Lease from current Page
// If insufficient space is available, build list of Pages for remaining
func (t *Tip) Span(size int) *span.Span {
	s := span.Span{}

	t.pages = append(t.pages, t.current)

	available := 0
	remaining := size

	p := t.current

	l := t.appendToSpan(&s, p, t.capRemaining(remaining))

	available = l
	remaining -= l

	for available < size {
		p = t.next()

		l := t.appendToSpan(&s, p, t.capRemaining(remaining))

		available += l
		remaining -= l
	}

	s.InitIndexes()
	return &s
}

func (*Tip) capRemaining(remaining int) int16 {
	return int16(min(remaining, math.MaxInt16))
}

func (t *Tip) appendToSpan(s *span.Span, p *logpage.LogPage, remaining int16) int {
	header, data := p.Next(remaining)
	l := len(data)
	t.sizes = append(t.sizes, int16(l))
	if l == 0 {
		return l
	}

	_ = s.Append(header, data)
	return l
}

func (t *Tip) next() *logpage.LogPage {
	p := t.pool.Get()
	t.pages = append(t.pages, p)
	return p
}

func (t *Tip) Commit(h func()) []*logpage.LogPage {
	defer func() {
		if r := recover(); r != nil {
			t.abortPages()
			panic(r)
		}
	}()

	t.commitPages()
	if h != nil {
		t.pages[len(t.pages)-1].AddHandler(h)
	}
	return t.pages
}

// Commit pages before current to avoid a partial commit
func (t *Tip) commitPages() {
	for i, p := range t.pages[1:] {
		t.commitPage(p, i+1)
	}

	t.commitPage(t.current, 0)
}

func (t *Tip) commitPage(p *logpage.LogPage, i int) {
	size := t.sizes[i]
	if size != 0 {
		p.CommitAppend(size)
	}
}

// Put everything after the first page back
func (t *Tip) abortPages() {
	for _, p := range t.pages[1:] {
		t.pool.Put(p)
	}
}
