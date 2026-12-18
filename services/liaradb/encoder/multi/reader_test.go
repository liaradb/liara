package multi

import (
	"fmt"
	"io"
	"testing"

	"github.com/liaradb/liaradb/encoder/fixedbuffer"
)

func TestReaderWriter(t *testing.T) {
	t.Parallel()

	a, b, c := fixedbuffer.New(8), fixedbuffer.New(8), fixedbuffer.New(8)

	w := NewWriter(a, b, c)
	r := NewReader(a, b, c)

	want := make([]byte, 0, 24)
	for i := range cap(want) {
		want = append(want, byte(i))
	}

	if _, err := w.Write(want); err != nil {
		t.Fatal(err)
	}

	if _, err := a.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	if _, err := b.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	if _, err := c.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	result := make([]byte, 24)
	if _, err := r.Read(result); err != nil {
		t.Fatal(err)
	}
}

func TestReaderWriter_Append(t *testing.T) {
	t.Parallel()

	a, b, c := fixedbuffer.New(8), fixedbuffer.New(8), fixedbuffer.New(8)

	w := NewWriter[io.Writer]()
	w.Append(a)
	w.Append(b)
	w.Append(c)

	r := NewReader[io.Reader]()
	r.Append(a)
	r.Append(b)
	r.Append(c)

	want := make([]byte, 0, 24)
	for i := range cap(want) {
		want = append(want, byte(i))
	}

	if _, err := w.Write(want); err != nil {
		t.Fatal(err)
	}

	if _, err := a.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	if _, err := b.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	if _, err := c.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	result := make([]byte, 24)
	if _, err := r.Read(result); err != nil {
		t.Fatal(err)
	}
}

func TestReader__Error(t *testing.T) {
	t.Parallel()

	a, b, c := fixedbuffer.New(8), &errorWriter{}, fixedbuffer.New(8)
	r := NewReader[io.Reader](a, b, c)

	result := make([]byte, 24)
	if _, err := r.Read(result); err == nil {
		t.Error("should return error")
	}
}

func TestWriter__Error(t *testing.T) {
	t.Parallel()

	a, b, c := fixedbuffer.New(8), &errorWriter{}, fixedbuffer.New(8)
	w := NewWriter[io.Writer](a, b, c)

	want := make([]byte, 0, 24)
	for i := range cap(want) {
		want = append(want, byte(i))
	}

	if _, err := w.Write(want); err == nil {
		t.Error("should return error")
	}
}

type errorWriter struct{}

func (rd *errorWriter) Read(p []byte) (n int, err error) {
	return 0, fmt.Errorf("error")
}

func (wr *errorWriter) Write(p []byte) (n int, err error) {
	return 0, fmt.Errorf("error")
}
