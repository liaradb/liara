package storage

import (
	"sync"

	"github.com/liaradb/liaradb/filecache"
	"github.com/liaradb/liaradb/storage/link"
)

type highWater struct {
	blockIDs map[link.FileName]link.BlockID
	hwMux    sync.RWMutex
}

func newHighWater() highWater {
	return highWater{
		blockIDs: make(map[link.FileName]link.BlockID),
	}
}

func (hw *highWater) init(fn link.FileName, f filecache.File, bs int16) error {
	hw.hwMux.Lock()
	defer hw.hwMux.Unlock()

	if _, ok := hw.blockIDs[fn]; ok {
		return nil
	}

	stat, err := f.Stat()
	if err != nil {
		return err
	}

	size := stat.Size()
	hw.blockIDs[fn] = link.BlockID(size / int64(bs))

	return nil
}

func (hw *highWater) highFileBlockID(fn link.FileName) link.FileBlockID {
	hw.hwMux.RLock()
	defer hw.hwMux.RUnlock()

	return fn.FileBlockID(hw.blockIDs[fn])
}

func (s *highWater) incrementHighFileBlockID(fn link.FileName) link.FileBlockID {
	s.hwMux.Lock()
	defer s.hwMux.Unlock()

	hw := s.blockIDs[fn]
	hw++
	s.blockIDs[fn] = hw
	return fn.FileBlockID(hw)
}
