package globalversion

import (
	"sync"

	"github.com/liaradb/liaradb/storage/transaction/record"
	"github.com/liaradb/liaradb/util/queue"
)

type tableVersion struct {
	mux     sync.RWMutex
	version GlobalVersion
	lw      GlobalVersion
	queue   queue.MapQueue[record.TransactionID, GlobalVersion]
}

func (tv *tableVersion) lowWater() GlobalVersion {
	tv.mux.RLock()
	defer tv.mux.RUnlock()

	return tv.lw
}

func (tv *tableVersion) setValue(v GlobalVersion) {
	tv.mux.Lock()
	defer tv.mux.Unlock()

	tv.version = v
	tv.lw = v
}

func (tv *tableVersion) increment(txid record.TransactionID) GlobalVersion {
	tv.mux.Lock()
	defer tv.mux.Unlock()

	tv.version = tv.version.Increment()

	if _, ok := tv.queue.Get(txid); !ok {
		tv.queue.Push(txid, tv.version)
	}

	return tv.version
}

func (lwv *tableVersion) complete(txid record.TransactionID) {
	lwv.mux.Lock()
	defer lwv.mux.Unlock()

	first := lwv.queue.IsFirst(txid)
	v, ok := lwv.queue.Remove(txid)
	if lwv.queue.Count() == 0 {
		lwv.lw = lwv.version
	} else if first && ok {
		lwv.lw = v
	}
}
