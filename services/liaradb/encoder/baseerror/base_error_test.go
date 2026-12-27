package baseerror

import (
	"errors"
	"testing"
)

func TestNewError(t *testing.T) {
	t.Parallel()

	want := "test error"
	err := NewError(want)
	if value := err.Error(); value != want {
		t.Errorf("value mismatch. Recieved: %v, Expected: %v", value, want)
	}
}

func TestWrapError(t *testing.T) {
	t.Parallel()

	want := "test error"

	errWant := errors.New(want)
	wrapped := WrapError(errWant)

	if value := wrapped.Error(); value != want {
		t.Errorf("value mismatch. Recieved: %v, Expected: %v", value, want)
	}

	if err := wrapped.Unwrap(); !errors.Is(err, errWant) {
		t.Errorf("error mismatch. Recieved: %v, Expected: %v", err, errWant)
	}
}

func TestBaseError_Wrap(t *testing.T) {
	t.Parallel()

	err := NewError("test error")
	wrapped := err.Wrap("wrapped error")

	want := "test error: wrapped error"
	if value := wrapped.Error(); value != want {
		t.Errorf("value mismatch. Recieved: %v, Expected: %v", value, want)
	}
}

func TestBaseError_WrapError(t *testing.T) {
	t.Parallel()

	err := NewError("test error")
	errWant := errors.New("wrapped error")
	wrapped := err.WrapError(errWant)

	want := "test error\nwrapped error"
	if value := wrapped.Error(); value != want {
		t.Errorf("value mismatch. Recieved: %v, Expected: %v", value, want)
	}

	if !errors.Is(wrapped, err) {
		t.Error("should be base error")
	}
	if !errors.Is(wrapped, errWant) {
		t.Error("should be wrapped error")
	}
}
