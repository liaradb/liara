package queue

import (
	"slices"
	"testing"
)

func TestQueue_Count(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, testValue]{}

	if c := mq.Count(); c != 0 {
		t.Errorf("should be empty")
	}

	mq.Push(1, newTestValue("a"))

	if c := mq.Count(); c != 1 {
		t.Errorf("should be 1")
	}

	mq.Push(2, newTestValue("b"))

	if c := mq.Count(); c != 2 {
		t.Errorf("should be 2")
	}

	mq.Pop()

	if c := mq.Count(); c != 1 {
		t.Errorf("should be 1")
	}

	mq.Pop()

	if c := mq.Count(); c != 0 {
		t.Errorf("should be empty")
	}

	if _, ok := mq.Remove(1); ok {
		t.Error("should have been removed")
	}

	if _, ok := mq.Remove(2); ok {
		t.Error("should have been removed")
	}
}

func TestQueue_PopDefault(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, testValue]{}

	if v, ok := mq.Pop(); ok {
		t.Error("should not return a value")
	} else if v.value != "" {
		t.Errorf("should not return a value")
	}
}

func TestQueue_PopValue(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, testValue]{}

	mq.Push(1, newTestValue("a"))
	mq.Push(2, newTestValue("b"))
	mq.Push(3, newTestValueDirty("c"))

	if v, ok := mq.Pop(); !ok {
		t.Error("should return a value")
	} else if v.value != "a" {
		t.Errorf("returned incorrect value: %v, expected: %v", v, "a")
	}

	if v, ok := mq.Pop(); !ok {
		t.Error("should return a value")
	} else if v.value != "b" {
		t.Errorf("returned incorrect value: %v, expected: %v", v, "b")
	}

	if v, ok := mq.Pop(); !ok {
		t.Error("should return a value")
	} else if v.value != "c" {
		t.Errorf("returned incorrect value: %v, expected: %v", v, "b")
	}

	if _, ok := mq.Remove(1); ok {
		t.Error("should have been removed")
	}

	if _, ok := mq.Remove(2); ok {
		t.Error("should have been removed")
	}

	if _, ok := mq.Remove(3); ok {
		t.Error("should have been removed")
	}
}

func TestQueue_RemoveDefault(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, testValue]{}

	if v, ok := mq.Remove(1); ok {
		t.Error("should not return a value")
	} else if v.value != "" {
		t.Errorf("should not return a value")
	}
}

func TestQueue_RemoveValue(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, testValue]{}

	mq.Push(1, newTestValue("a"))
	mq.Push(2, newTestValue("b"))
	mq.Push(3, newTestValueDirty("c"))

	if v, ok := mq.Remove(2); !ok {
		t.Error("should return a value")
	} else if v.value != "b" {
		t.Errorf("returned incorrect value: %v, expected: %v", v, "b")
	}

	if v, ok := mq.Remove(3); !ok {
		t.Error("should return a value")
	} else if v.value != "c" {
		t.Errorf("returned incorrect value: %v, expected: %v", v, "c")
	}

	if v, ok := mq.Remove(1); !ok {
		t.Error("should return a value")
	} else if v.value != "a" {
		t.Errorf("returned incorrect value: %v, expected: %v", v, "a")
	}

	if _, ok := mq.Remove(1); ok {
		t.Error("should have been removed")
	}

	if _, ok := mq.Remove(2); ok {
		t.Error("should have been removed")
	}

	if _, ok := mq.Remove(3); ok {
		t.Error("should have been removed")
	}
}

func TestQueue_IterateDirty(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, testValue]{}

	values := []testValue{
		newTestValueDirty("a"),
		newTestValueDirty("b"),
		newTestValueDirty("c")}
	for k, v := range values {
		mq.Push(k, v)
	}

	result := []testValue{}
	for v := range mq.IterateDirty() {
		result = append(result, v)
	}

	if !slices.Equal(result, values) {
		t.Errorf("incorrect result: %v, expected: %v", result, values)
	}
}

func TestQueue_MoveToClean(t *testing.T) {
	t.Parallel()

	t.Run("should move", func(t *testing.T) {
		t.Parallel()

		mq := MapQueue[int, *testValue]{}

		a := newTestValueDirty("a")
		b := newTestValueDirty("b")
		c := newTestValueDirty("c")

		mq.Push(1, &a)
		mq.Push(2, &b)
		mq.Push(3, &c)

		want := []*testValue{&a, &b, &c}
		result := make([]*testValue, 0, len(want))
		for i := range mq.IterateDirty() {
			result = append(result, i)
		}

		if !slices.Equal(result, want) {
			t.Errorf("incorrect result: %v, expected: %v", result, want)
		}

		if !mq.MoveToClean(1, &a) ||
			!mq.MoveToClean(2, &b) ||
			!mq.MoveToClean(3, &c) {
			t.Error("should be able to move")
		}

		result = make([]*testValue, 0, len(want))
		for i := range mq.IterateDirty() {
			result = append(result, i)
		}

		if l := len(result); l != 0 {
			t.Errorf("incorrect result: %v, expected: %v", l, 0)
		}

		if a1, ok := mq.Pop(); !ok {
			t.Fatal("should pop")
		} else if a1.value != a.value {
			t.Errorf("incorrect item: %v, expected: %v", a1, a)
		}

		if b1, ok := mq.Pop(); !ok {
			t.Fatal("should pop")
		} else if b1.value != b.value {
			t.Errorf("incorrect item: %v, expected: %v", b1, b)
		}

		if c1, ok := mq.Pop(); !ok {
			t.Fatal("should pop")
		} else if c1.value != c.value {
			t.Errorf("incorrect item: %v, expected: %v", c1, c)
		}
	})

	t.Run("should not move nonexistant item", func(t *testing.T) {
		t.Parallel()

		mq := MapQueue[int, *testValue]{}

		a := newTestValueDirty("a")

		if mq.MoveToClean(1, &a) {
			t.Fatal("should not move nonexistant items")
		}
	})

	t.Run("should not move clean item", func(t *testing.T) {
		t.Parallel()

		mq := MapQueue[int, *testValue]{}

		a := newTestValue("a")

		mq.Push(1, &a)

		if mq.MoveToClean(1, &a) {
			t.Fatal("should not move clean items")
		}
	})
}

type testValue struct {
	value string
	dirty bool
}

func newTestValue(v string) testValue {
	return testValue{
		value: v,
	}
}

func newTestValueDirty(v string) testValue {
	return testValue{
		value: v,
		dirty: true,
	}
}

func (tv testValue) Dirty() bool { return tv.dirty }
