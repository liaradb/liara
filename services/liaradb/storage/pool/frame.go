package pool

type Frame struct {
	buffer Buffer
	p      *Pool
	pins   int
	reads  uint
}

func newFrame(p *Pool, bs int16) *Frame {
	return &Frame{
		buffer: newBuffer(p, bs),
		p:      p,
	}
}

func (f *Frame) Pins() int   { return f.pins }
func (f *Frame) Reads() uint { return f.reads }

func (f *Frame) pin() {
	f.pins++
	f.reads++
}

func (f *Frame) unpin() bool {
	f.pins--
	if f.pins < 0 {
		// This should never happen
		panic("negative pins")
	}
	return f.pins == 0
}

func (f *Frame) Release() {
	f.p.release(&f.buffer)
}
