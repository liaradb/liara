package queue

import (
	"slices"
	"testing"
)

func TestQueue_Count(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, *testValue]{}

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

	mq := MapQueue[int, *testValue]{}

	if v, ok := mq.Pop(); ok {
		t.Error("should not return a value")
	} else if v != nil {
		t.Errorf("should not return a value")
	}
}

func TestQueue_PopValue(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, *testValue]{}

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

	mq := MapQueue[int, *testValue]{}

	if v, ok := mq.Remove(1); ok {
		t.Error("should not return a value")
	} else if v != nil {
		t.Errorf("should not return a value")
	}
}

func TestQueue_RemoveValue(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, *testValue]{}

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

func TestMapQueue_RemoveDirty(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, *testValue]{}

	a := newTestValue("a")
	b := newTestValueDirty("b")

	mq.Push(1, a)
	mq.Push(2, b)

	if _, ok := mq.RemoveDirty(0); ok {
		t.Error("should not return value")
	}

	if _, ok := mq.RemoveDirty(1); ok {
		t.Error("should not return value")
	}

	if v, ok := mq.RemoveDirty(2); !ok {
		t.Error("should return value")
	} else if v != b {
		t.Errorf("incorrect value: %v, expected: %v", v, b)
	}
}

func TestMapQueue_DirtyKeys(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, *testValue]{}

	if ks, want := mq.DirtyKeys(), []int{}; !slices.Equal(ks, want) {
		t.Errorf("incorrect dirty keys: %v, expected: %v", ks, want)
	}

	mq.Push(1, newTestValue("a"))
	mq.Push(2, newTestValue("b"))

	if ks, want := mq.DirtyKeys(), []int{}; !slices.Equal(ks, want) {
		t.Errorf("incorrect dirty keys: %v, expected: %v", ks, want)
	}

	mq.Push(3, newTestValueDirty("c"))
	mq.Push(4, newTestValueDirty("d"))
	mq.Push(5, newTestValueDirty("e"))

	if ks, want := mq.DirtyKeys(), []int{3, 4, 5}; !slices.Equal(ks, want) {
		t.Errorf("incorrect dirty keys: %v, expected: %v", ks, want)
	}

	mq.Push(5, newTestValue("f"))
	mq.Push(6, newTestValue("g"))

	if ks, want := mq.DirtyKeys(), []int{3, 4, 5}; !slices.Equal(ks, want) {
		t.Errorf("incorrect dirty keys: %v, expected: %v", ks, want)
	}
}

type testValue struct {
	value string
	dirty bool
}

func newTestValue(v string) *testValue {
	return &testValue{
		value: v,
	}
}

func newTestValueDirty(v string) *testValue {
	return &testValue{
		value: v,
		dirty: true,
	}
}

func (tv *testValue) Clean()      { tv.dirty = false }
func (tv *testValue) Dirty() bool { return tv.dirty }
