package replay

import (
	"sync"
	"testing"
	"time"

	"github.com/liaradb/liaradb/storage/buffer"
	"github.com/liaradb/liaradb/storage/buffer/link"
	"github.com/liaradb/liaradb/storage/page"
	"github.com/liaradb/liaradb/storage/recovery/logpage"
	"github.com/liaradb/liaradb/storage/transaction/log"
	"github.com/liaradb/liaradb/storage/transaction/record"
	"github.com/liaradb/liaradb/util/testing/storagetesting"
)

func TestReplay(t *testing.T) {
	t.Run("should replay", func(t *testing.T) {
		storagetesting.SyncTest(t, 2, 256, func(t *testing.T, s storagetesting.Storage) {
			l := log.New(256, 2, 256, 100, s.FSys, "dir")
			r := NewReplay(s.Storage, l)

			if err := l.Run(t.Context(), func(err error) {}); err != nil {
				t.Fatal(err)
			}

			defer l.Close()

			wg := sync.WaitGroup{}
			wg.Go(func() {
				time.Sleep(1 * time.Second)
				if err := l.Flush(t.Context()); err != nil {
					t.Error(err)
				}
			})

			if err := l.StartWriter(); err != nil {
				t.Fatal(err)
			}

			txid := record.NewTransactionID(2)

			if lsn, err := l.Start(t.Context(), txid); err != nil {
				t.Error(err)
			} else if lsn != logpage.NewLogSequenceNumber(1) {
				t.Errorf("incorrect value: %v, expected: %v", lsn, 1)
			}

			if lsn, err := l.Insert(t.Context(),
				txid,
				link.FileRecordID{},
				[]byte{1, 2, 3, 4, 5},
			); err != nil {
				t.Fatal(err)
			} else if lsn != logpage.NewLogSequenceNumber(2) {
				t.Errorf("incorrect value: %v, expected: %v", lsn, logpage.NewLogSequenceNumber(2))
			}

			lsn, err := l.Commit(t.Context(), txid)
			if err != nil {
				t.Fatal(err)
			} else if lsn != logpage.NewLogSequenceNumber(3) {
				t.Errorf("incorrect value: %v, expected: %v", lsn, logpage.NewLogSequenceNumber(3))
			}

			wg.Wait()

			if recovered, lsn, err := r.Recover(t.Context(), func(r *record.Record, b *buffer.Buffer) *page.Page {
				return page.NewFromSlice(b.Raw(), 4, 4)
			}); err != nil {
				t.Fatal(err)
			} else if !recovered {
				t.Error("should have recovered")
			} else if lsn != logpage.NewLogSequenceNumber(0) {
				t.Errorf("incorrect log sequence number: %v, expected: %v", lsn, logpage.NewLogSequenceNumber(0))
			}
		})
	})

	t.Run("should replay to checkpoint", func(t *testing.T) {
		storagetesting.SyncTest(t, 2, 256, func(t *testing.T, s storagetesting.Storage) {
			l := log.New(256, 2, 256, 100, s.FSys, "dir")
			r := NewReplay(s.Storage, l)

			if err := l.Run(t.Context(), func(err error) {}); err != nil {
				t.Fatal(err)
			}

			defer l.Close()

			wg := sync.WaitGroup{}
			wg.Go(func() {
				time.Sleep(1 * time.Second)
				if err := l.Flush(t.Context()); err != nil {
					t.Error(err)
				}
			})

			if err := l.StartWriter(); err != nil {
				t.Fatal(err)
			}

			txid := record.NewTransactionID(2)

			if lsn, err := l.Start(t.Context(), txid); err != nil {
				t.Error(err)
			} else if lsn != logpage.NewLogSequenceNumber(1) {
				t.Errorf("incorrect value: %v, expected: %v", lsn, 1)
			}

			if lsn, err := l.Insert(t.Context(),
				txid,
				link.FileRecordID{},
				[]byte{1, 2, 3, 4, 5},
			); err != nil {
				t.Fatal(err)
			} else if lsn != logpage.NewLogSequenceNumber(2) {
				t.Errorf("incorrect value: %v, expected: %v", lsn, logpage.NewLogSequenceNumber(2))
			}

			lsn, err := l.Commit(t.Context(), txid)
			if err != nil {
				t.Fatal(err)
			} else if lsn != logpage.NewLogSequenceNumber(3) {
				t.Errorf("incorrect value: %v, expected: %v", lsn, logpage.NewLogSequenceNumber(3))
			}

			lsn, err = l.Checkpoint(t.Context())
			if err != nil {
				t.Fatal(err)
			} else if lsn != logpage.NewLogSequenceNumber(4) {
				t.Errorf("incorrect value: %v, expected: %v", lsn, logpage.NewLogSequenceNumber(4))
			}

			wg.Wait()

			if recovered, lsn, err := r.Recover(t.Context(), func(r *record.Record, b *buffer.Buffer) *page.Page {
				return page.NewFromSlice(b.Raw(), 4, 4)
			}); err != nil {
				t.Fatal(err)
			} else if recovered {
				t.Error("should not have recovered")
			} else if lsn != logpage.NewLogSequenceNumber(4) {
				t.Errorf("incorrect log sequence number: %v, expected: %v", lsn, logpage.NewLogSequenceNumber(4))
			}
		})
	})
}
