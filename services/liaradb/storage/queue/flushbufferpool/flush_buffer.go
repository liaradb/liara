package flushbufferpool

import (
	"github.com/liaradb/liaradb/storage"
	"github.com/liaradb/liaradb/storage/link"
)

type FlushBuffer struct {
	id   link.FileBlockID
	data []byte
	s    *storage.Storage
}

func newFlushBuffer(s *storage.Storage, size int) *FlushBuffer {
	return &FlushBuffer{
		data: make([]byte, size),
		s:    s,
	}
}

func (fb *FlushBuffer) ID() link.FileBlockID { return fb.id }
func (fb *FlushBuffer) Data() []byte         { return fb.data }

func (fb *FlushBuffer) copy(id link.FileBlockID, data []byte) {
	fb.id = id
	copy(fb.data, data)
}

func (fb *FlushBuffer) Flush() error {
	w, err := fb.s.OpenFile(fb.id.FileName())
	if err != nil {
		return err
	}

	_, err = w.WriteAt(fb.data, fb.offsetOld())
	return err
}

func (fb *FlushBuffer) offsetOld() int64 {
	return fb.id.Offset(int64(len(fb.data))).Value()
}
