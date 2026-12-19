package globalversion

import (
	"sync"

	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/storage/transaction/record"
)

type Generator struct {
	mux      sync.Mutex
	versions map[value.TenantID]*tableVersion
}

func (g *Generator) Init(tid value.TenantID, v value.GlobalVersion) {
	tv := g.getTableVersion(tid)
	tv.setValue(v)
}

func (g *Generator) getTableVersion(tid value.TenantID) *tableVersion {
	g.mux.Lock()
	defer g.mux.Unlock()

	if g.versions == nil {
		g.versions = make(map[value.TenantID]*tableVersion)
	}

	tv, ok := g.versions[tid]
	if !ok {
		tv = &tableVersion{}
		g.versions[tid] = tv
	}
	return tv
}

func (g *Generator) Next(tid value.TenantID, txid record.TransactionID) value.GlobalVersion {
	tv := g.getTableVersion(tid)
	return tv.increment(txid)
}

func (g *Generator) Complete(tid value.TenantID, txid record.TransactionID) {
	tv := g.getTableVersion(tid)
	tv.complete(txid)
}

func (g *Generator) LowWater(tid value.TenantID) value.GlobalVersion {
	tv := g.getTableVersion(tid)
	return tv.lowWater()
}
