package node

import (
	"context"
	"iter"
	"slices"

	"github.com/liaradb/liaradb/access/log"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/page"
	"github.com/liaradb/liaradb/storage/recovery/logpage"
	"github.com/liaradb/liaradb/storage/transaction/bufferlist"
)

type Node struct {
	header
	page    *page.Page
	buffer  *bufferlist.Buffer
	l       log.Log
	actions []action
}

type action interface {
	Log(context.Context, log.Log) (logpage.LogSequenceNumber, error)
}

func New(b *bufferlist.Buffer, l log.Log) Node {
	page := page.NewFromSlice(b.Raw(), HeaderSize, 0)
	header, _ := newHeader(page.Header())

	return Node{
		header: header,
		page:   page,
		buffer: b,
		l:      l,
	}
}

func (n *Node) Clear() {
	// n.buffer.Clear()
	n.addAction(newClearAction(
		n.buffer.FileBlockID().FileRecordID(0),
		slices.Clone(n.page.Data())))
	_ = n.page.Clear()
}

func (n *Node) Release() { n.buffer.Release() }

// TODO: Test this
func (n *Node) Latch()    { n.buffer.Latch() }
func (n *Node) Unlatch()  { n.buffer.Unlatch() }
func (n *Node) RLatch()   { n.buffer.RLatch() }
func (n *Node) RUnlatch() { n.buffer.RUnlatch() }

func (n *Node) SetDirty() {
	n.buffer.SetDirty()
}

func (n *Node) SetLevel(l byte) {
	n.header.setLevel(l)
}

func (n *Node) LogSequenceNumber() logpage.LogSequenceNumber {
	return logpage.NewLogSequenceNumber(n.page.TrackingID())
}

func (n *Node) setLogSequenceNumber(lsn logpage.LogSequenceNumber) {
	n.page.SetTrackingID(lsn.Value())
}

func (n *Node) addAction(a action) {
	n.actions = append(n.actions, a)
}

func (n *Node) LogActions(ctx context.Context, l log.Log) error {
	for _, a := range n.actions {
		lsn, err := a.Log(ctx, l)
		if err != nil {
			return err
		}

		n.setLogSequenceNumber(lsn)
	}

	return nil
}

func (n *Node) Append(size int16) ([]byte, bool) {
	_, b, ok := n.page.NextMustFit(size)
	return b, ok
}

func (n *Node) CommitAppend(size int16) {
	_, b, _ := n.page.NextMustFit(size)
	sid, _ := n.page.CommitAppend(size)
	frid := n.buffer.FileBlockID().FileRecordID(sid)

	n.addAction(newAppendAction(frid, slices.Clone(b)))
	n.addHeaderAction(frid)
}

func (n *Node) CommitInsert(size int16, index link.SlotID) {
	_, b, _ := n.page.NextMustFit(size)
	sid, _ := n.page.CommitInsert(size, index)
	frid := n.buffer.FileBlockID().FileRecordID(sid)

	n.addAction(newInsertAction(frid, slices.Clone(b)))
	n.addHeaderAction(frid)
}

func (n *Node) addHeaderAction(frid link.FileRecordID) {
	if n.header.dirty {
		n.addAction(newHeaderAction(frid,
			slices.Clone(n.header.data),
			slices.Clone(n.header.base)))
		n.header.commit()
	}
}

func (n *Node) Count() link.SlotID {
	return n.page.Count()
}

func (n *Node) Space() int16 {
	return int16(n.page.Space())
}

func (n *Node) Child(index link.SlotID) []byte {
	_, b := n.page.Slot(index)
	return b
}

func (n *Node) Children() iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for _, b := range n.page.Slots() {
			if !yield(b) {
				return
			}
		}
	}
}

func (n *Node) ChildrenRange(start, end link.SlotID) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for _, b := range n.page.SlotsRange(start, end) {
			if !yield(b) {
				return
			}
		}
	}
}
