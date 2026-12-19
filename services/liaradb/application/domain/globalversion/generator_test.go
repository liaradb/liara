package globalversion

import (
	"testing"

	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/storage/transaction/record"
)

func TestGenerator(t *testing.T) {
	t.Parallel()

	t.Run("should get next", func(t *testing.T) {
		g := Generator{}
		tid := value.NewTenantID()
		txid := record.NewTransactionID(3)

		if v, want := g.LowWater(tid), value.NewGlobalVersion(0); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		g.Init(tid, value.NewGlobalVersion(1))

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.Next(tid, txid), value.NewGlobalVersion(2); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		g.Complete(tid, txid)

		if v, want := g.LowWater(tid), value.NewGlobalVersion(2); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}
	})

	t.Run("should get next in same transaction", func(t *testing.T) {
		g := Generator{}
		tid := value.NewTenantID()
		txid0 := record.NewTransactionID(3)

		if v, want := g.LowWater(tid), value.NewGlobalVersion(0); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		g.Init(tid, value.NewGlobalVersion(1))

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.Next(tid, txid0), value.NewGlobalVersion(2); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.Next(tid, txid0), value.NewGlobalVersion(3); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		g.Complete(tid, txid0)

		if v, want := g.LowWater(tid), value.NewGlobalVersion(3); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}
	})

	t.Run("should complete first transaction", func(t *testing.T) {
		g := Generator{}
		tid := value.NewTenantID()
		txid0 := record.NewTransactionID(3)
		txid1 := record.NewTransactionID(4)

		if v, want := g.LowWater(tid), value.NewGlobalVersion(0); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		g.Init(tid, value.NewGlobalVersion(1))

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		// Transaction 0
		if v, want := g.Next(tid, txid0), value.NewGlobalVersion(2); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		// Transaction 1
		if v, want := g.Next(tid, txid1), value.NewGlobalVersion(3); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		// Transaction 0
		if v, want := g.Next(tid, txid0), value.NewGlobalVersion(4); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		if v, want := g.LowWater(tid), value.NewGlobalVersion(1); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}

		g.Complete(tid, txid0)

		if v, want := g.LowWater(tid), value.NewGlobalVersion(2); v != want {
			t.Errorf("incorrect version: %v, expected: %v", v, want)
		}
	})
}
