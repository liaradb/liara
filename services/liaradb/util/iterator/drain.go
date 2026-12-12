package iterator

import "iter"

func Drain[T any](c <-chan T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for {
			select {
			case t := <-c:
				if !yield(t) {
					return
				}
			default:
				return
			}
		}
	}
}
