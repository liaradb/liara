package should

import "testing"

func Test(t *testing.T) {
	t.Parallel()

	t.Run("should recover panics", Sync(func(t *testing.T) {
		Panic(t, "should panic", func() {
			panic("panic")
		})
	}))

	t.Run("should return error if no panic", Sync(func(t *testing.T) {
		mt := mockT{}

		Panic(&mt, "should panic", func() {})

		if l := len(mt.errs); l != 1 {
			t.Errorf("incorrect errors: %v, expected: %v", l, 1)
		}
	}))
}

type mockT struct {
	errs [][]any
}

func (m *mockT) Error(args ...any) {
	m.errs = append(m.errs, args)
}

func (m *mockT) Helper() {
}
