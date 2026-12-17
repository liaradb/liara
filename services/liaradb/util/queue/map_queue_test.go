package queue

import (
	"slices"
	"testing"
)

func TestQueue_Count(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, string]{}

	if c := mq.Count(); c != 0 {
		t.Errorf("should be empty")
	}

	mq.Push(1, "a")

	if c := mq.Count(); c != 1 {
		t.Errorf("should be 1")
	}

	mq.Push(2, "b")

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

func TestQueue_IsFirst(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, string]{}

	if mq.IsFirst(1) {
		t.Error("should not be first")
	}

	mq.Push(1, "a")

	if !mq.IsFirst(1) {
		t.Error("should be first")
	}

	mq.Push(2, "b")

	if !mq.IsFirst(1) {
		t.Error("should be first")
	}
	if mq.IsFirst(2) {
		t.Error("should not be first")
	}
}

func TestQueue_PopDefault(t *testing.T) {
	t.Parallel()

	t.Run("should handle default", func(t *testing.T) {
		t.Parallel()

		mq := MapQueue[int, string]{}

		if v, ok := mq.Pop(); ok {
			t.Error("should not return a value")
		} else if v != "" {
			t.Errorf("should not return a value")
		}
	})

	t.Run("should return value", func(t *testing.T) {
		t.Parallel()

		mq := MapQueue[int, string]{}

		mq.Push(1, "a")
		mq.Push(2, "b")

		if v, ok := mq.Pop(); !ok {
			t.Error("should return a value")
		} else if v != "a" {
			t.Errorf("returned incorrect value: %v, expected: %v", v, "a")
		}

		if v, ok := mq.Pop(); !ok {
			t.Error("should return a value")
		} else if v != "b" {
			t.Errorf("returned incorrect value: %v, expected: %v", v, "b")
		}

		if _, ok := mq.Remove(1); ok {
			t.Error("should have been removed")
		}

		if _, ok := mq.Remove(2); ok {
			t.Error("should have been removed")
		}
	})
}

func TestQueue_Remove__Default(t *testing.T) {
	t.Parallel()

	t.Run("should handle default", func(t *testing.T) {
		t.Parallel()

		mq := MapQueue[int, string]{}

		if v, ok := mq.Remove(1); ok {
			t.Error("should not return a value")
		} else if v != "" {
			t.Errorf("should not return a value")
		}
	})

	t.Run("should remove value", func(t *testing.T) {
		t.Parallel()

		mq := MapQueue[int, string]{}

		mq.Push(1, "a")
		mq.Push(2, "b")
		mq.Push(3, "c")

		if v, ok := mq.Remove(2); !ok {
			t.Error("should return a value")
		} else if v != "b" {
			t.Errorf("returned incorrect value: %v, expected: %v", v, "b")
		}

		if v, ok := mq.Remove(3); !ok {
			t.Error("should return a value")
		} else if v != "c" {
			t.Errorf("returned incorrect value: %v, expected: %v", v, "c")
		}

		if v, ok := mq.Remove(1); !ok {
			t.Error("should return a value")
		} else if v != "a" {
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
	})
}

func TestQueue_Get(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, string]{}

	mq.Push(1, "a")

	if v, ok := mq.Get(2); ok {
		t.Error("should not return a value")
	} else if v != "" {
		t.Errorf("returned incorrect value: %v, expected: %v", v, "")
	}

	if v, ok := mq.Get(1); !ok {
		t.Error("should return a value")
	} else if v != "a" {
		t.Errorf("returned incorrect value: %v, expected: %v", v, "a")
	}
}

func TestQueue_Iterate(t *testing.T) {
	t.Parallel()

	mq := MapQueue[int, string]{}

	values := []string{"a", "b", "c"}
	for k, v := range values {
		mq.Push(k, v)
	}

	result := []string{}
	for v := range mq.Iterate() {
		result = append(result, v)
	}

	if !slices.Equal(result, values) {
		t.Errorf("incorrect result: %v, expected: %v", result, values)
	}
}
