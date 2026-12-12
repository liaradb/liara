package iterator

import (
	"slices"
	"testing"
)

func Test(t *testing.T) {
	t.Parallel()

	t.Run("should iterate until empty", func(t *testing.T) {
		c, want := createChannel()

		result := make([]int, 0, len(want))
		for r := range Drain(c) {
			result = append(result, r)
		}

		if !slices.Equal(result, want) {
			t.Errorf("incorrect result: %v, expected: %v", result, want)
		}
	})

	t.Run("should break", func(t *testing.T) {
		c, _ := createChannel()

		for range Drain(c) {
			break
		}
	})
}

func createChannel() (<-chan int, []int) {
	want := []int{1, 2, 3, 4, 5, 6, 7, 8}

	c := make(chan int, 8)
	for _, w := range want {
		c <- w
	}

	return c, want
}
