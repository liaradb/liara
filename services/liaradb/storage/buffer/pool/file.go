package pool

import (
	"errors"
	"path"

	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/storage/filecache"
)

type File struct {
	filecache.File
	hw link.BlockID
}

func openFile(
	fsys filecache.FileSystem,
	dir string,
	fn link.FileName,
	bs int16,
) (*File, error) {
	fsf, err := fsys.OpenFile(path.Join(dir, fn.String()))
	if err != nil {
		return nil, err
	}

	f := File{
		File: fsf,
	}

	if err := f.init(bs); err != nil {
		return nil, errors.Join(err, f.Close())
	}

	return &f, nil
}

func (f *File) init(bs int16) error {
	stat, err := f.Stat()
	if err != nil {
		return err
	}

	size := stat.Size()
	f.hw = link.BlockID(size / int64(bs))

	return nil
}

func (f *File) HighWater() link.BlockID { return f.hw }

func (f *File) NextBlockID() link.BlockID {
	f.hw++
	return f.hw
}
