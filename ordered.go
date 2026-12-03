package sets

import (
	"cmp"
	"slices"
)

// Sorted returns a new slice of s's elements in ascending order.
func Sorted[T cmp.Ordered](s *Set[T]) []T {
	out := s.Slice()
	slices.Sort(out)
	return out
}

// Min returns the smallest element in s.
// The boolean result is false if s is empty.
func Min[T cmp.Ordered](s *Set[T]) (T, bool) {
	var minVal T
	if s.IsEmpty() {
		return minVal, false
	}
	first := true
	for elem := range s.items {
		if first || cmp.Less(elem, minVal) {
			minVal = elem
			first = false
		}
	}
	return minVal, true
}

// Max returns the largest element in s.
// The boolean result is false if s is empty.
func Max[T cmp.Ordered](s *Set[T]) (T, bool) {
	var maxVal T
	if s.IsEmpty() {
		return maxVal, false
	}
	first := true
	for elem := range s.items {
		if first || cmp.Less(maxVal, elem) {
			maxVal = elem
			first = false
		}
	}
	return maxVal, true
}
