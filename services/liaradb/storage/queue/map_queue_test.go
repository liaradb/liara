package queue

import (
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
