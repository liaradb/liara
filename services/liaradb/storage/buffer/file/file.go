package file

import "github.com/liaradb/liaradb/storage/filecache"

type File struct {
	*filecache.CacheFile
	hs HeaderSizer
}

type HeaderSizer interface {
	HeaderSize() (int16, int16)
}

func New(cf *filecache.CacheFile, hs HeaderSizer) *File {
	return &File{
		CacheFile: cf,
		hs:        hs,
	}
}

func (f *File) HeaderSize() (int16, int16) {
	return f.hs.HeaderSize()
}
