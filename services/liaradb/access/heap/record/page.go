package record

import "github.com/liaradb/liaradb/storage/page"

const (
	headerSize = 0
)

type Page struct {
	*page.Page
}

func NewPage(data []byte) Page {
	return Page{page.NewFromSlice(data, headerSize, fragmentHeaderSize)}
}
