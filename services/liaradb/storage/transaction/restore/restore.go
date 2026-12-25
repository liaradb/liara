package restore

import (
	"github.com/liaradb/liaradb/storage/page"
	"github.com/liaradb/liaradb/storage/transaction/record"
)

func Revert(p *page.Page, r *record.Record) {
	switch r.Action() {
	case record.ActionAppend:
		p.RevertAppend()
	case record.ActionClear:
		p.RevertClear(r.Reverse())
	case record.ActionInsert:
	case record.ActionRemove:
	case record.ActionUpdate:
	case record.ActionUpdateHeader:
	default:
		panic("unknown action type")
	}
}

func Restore(p *page.Page, r *record.Record) {
	switch r.Action() {
	case record.ActionAppend:
		p.RecoverAppend(r.Data())
	case record.ActionClear:
		p.RecoverClear()
	case record.ActionInsert:
		p.RecoverInsert(r.FileRecordID().SlotID(), r.Data())
	case record.ActionRemove:
		// TODO: Run remove method
	case record.ActionUpdate:
		p.RecoverUpdate(r.FileRecordID().SlotID(), r.Data())
	case record.ActionUpdateHeader:
		p.RecoverHeader(r.Data())
	default:
		panic("unknown action type")
	}
}
