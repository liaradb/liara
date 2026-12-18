package fixedbuffer

import "io"

// Implements Reader and Writer methods, backed by a fixed size slice.
type FixedBuffer struct {
	data   []byte
	cursor int64
}

func New(size int) *FixedBuffer {
	return &FixedBuffer{
		data: make([]byte, size),
	}
}

func NewFromSlice(data []byte) *FixedBuffer {
	return &FixedBuffer{
		data: data,
	}
}

type w interface {
	io.Reader
	io.ReaderAt
	io.Seeker
	io.Writer
	io.WriterAt
}

var _ w = (*FixedBuffer)(nil)

func (b *FixedBuffer) Clear() {
	clear(b.data)
	b.cursor = 0
}

func (b *FixedBuffer) ClearAfter(n int) {
	clear(b.data[n:])
}

func (b *FixedBuffer) Reset(data []byte) {
	b.data = data
	b.cursor = 0
}

func (b *FixedBuffer) Bytes() []byte { return b.data }
func (b *FixedBuffer) Length() int   { return len(b.data) }
func (b *FixedBuffer) Cursor() int64 { return b.cursor }

func (b *FixedBuffer) Read(p []byte) (n int, err error) {
	if b.cursor > int64(len(b.data)) {
		return 0, io.EOF
	}

	if n = copy(p, b.data[b.cursor:]); n < len(p) {
		err = io.EOF
	}
	b.cursor += int64(n)
	return
}

func (b *FixedBuffer) ReadAt(p []byte, off int64) (n int, err error) {
	if off < 0 {
		return 0, ErrUnderflow
	}

	b.cursor = off
	return b.Read(p)
}

func (b *FixedBuffer) Seek(offset int64, whence int) (int64, error) {
	c := b.cursor
	switch whence {
	case io.SeekStart:
		c = offset
	case io.SeekCurrent:
		c += offset
	case io.SeekEnd:
		c = int64(len(b.data)) + offset
	default:
		c = offset
	}

	if c < 0 {
		return b.cursor, ErrUnderflow
	}

	b.cursor = c
	return b.cursor, nil
}

func (b *FixedBuffer) SeekStart() {
	b.cursor = 0
}

func (b *FixedBuffer) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}

	if b.cursor >= int64(len(b.data)) {
		return 0, io.ErrShortWrite
	}

	if n = copy(b.data[b.cursor:], p); n < len(p) {
		err = io.ErrShortWrite
	}
	b.cursor += int64(n)
	return
}

func (b *FixedBuffer) WriteAt(p []byte, off int64) (n int, err error) {
	if off < 0 {
		return 0, ErrUnderflow
	}

	b.cursor = off
	return b.Write(p)
}
