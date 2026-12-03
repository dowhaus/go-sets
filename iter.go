package sets

import (
	"iter"
	"slices"
)

// All returns an iterator over all elements in s in arbitrary order.
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		if s == nil {
			return
		}
		for elem := range s.items {
			if !yield(elem) {
				return
			}
		}
	}
}

// AddSeq inserts all elements yielded by seq into s and returns the count of
// newly added elements.
func (s *Set[T]) AddSeq(seq iter.Seq[T]) int {
	if seq == nil {
		return 0
	}
	s.ensureInit()
	added := 0
	for elem := range seq {
		if _, exists := s.items[elem]; !exists {
			s.items[elem] = struct{}{}
			added++
		}
	}
	return added
}

// RemoveSeq deletes all elements yielded by seq from s and returns the count
// of elements actually removed.
func (s *Set[T]) RemoveSeq(seq iter.Seq[T]) int {
	if s == nil || len(s.items) == 0 || seq == nil {
		return 0
	}
	removed := 0
	for elem := range seq {
		if _, exists := s.items[elem]; exists {
			delete(s.items, elem)
			removed++
		}
	}
	return removed
}

// Each invokes fn once for each element in s in arbitrary order.
func (s *Set[T]) Each(fn func(T)) {
	if s == nil || fn == nil {
		return
	}
	for elem := range s.items {
		fn(elem)
	}
}

// Filter returns a new set containing all elements of s for which pred returns true.
func (s *Set[T]) Filter(pred func(T) bool) *Set[T] {
	if s.IsEmpty() || pred == nil {
		return New[T]()
	}
	out := New[T]()
	for elem := range s.items {
		if pred(elem) {
			out.items[elem] = struct{}{}
		}
	}
	return out
}

// RemoveFunc deletes all elements of s for which pred returns true and returns
// the number of removed elements.
func (s *Set[T]) RemoveFunc(pred func(T) bool) int {
	if s == nil || len(s.items) == 0 || pred == nil {
		return 0
	}
	removed := 0
	for elem := range s.items {
		if pred(elem) {
			delete(s.items, elem)
			removed++
		}
	}
	return removed
}

// Partition splits s into two new sets: matched contains elements for which
// pred returns true, and unmatched contains all other elements.
func (s *Set[T]) Partition(pred func(T) bool) (matched, unmatched *Set[T]) {
	matched = New[T]()
	unmatched = New[T]()
	if s.IsEmpty() {
		return matched, unmatched
	}
	for elem := range s.items {
		if pred != nil && pred(elem) {
			matched.items[elem] = struct{}{}
		} else {
			unmatched.items[elem] = struct{}{}
		}
	}
	return matched, unmatched
}

// Any reports whether pred returns true for at least one element in s.
func (s *Set[T]) Any(pred func(T) bool) bool {
	if s.IsEmpty() || pred == nil {
		return false
	}
	for elem := range s.items {
		if pred(elem) {
			return true
		}
	}
	return false
}

// Every reports whether pred returns true for every element in s.
// It returns true for an empty set.
func (s *Set[T]) Every(pred func(T) bool) bool {
	if s.IsEmpty() {
		return true
	}
	if pred == nil {
		return false
	}
	for elem := range s.items {
		if !pred(elem) {
			return false
		}
	}
	return true
}

// Find returns an arbitrary element of s for which pred returns true.
// The boolean result is false if no element matches.
func (s *Set[T]) Find(pred func(T) bool) (T, bool) {
	var zero T
	if s.IsEmpty() || pred == nil {
		return zero, false
	}
	for elem := range s.items {
		if pred(elem) {
			return elem, true
		}
	}
	return zero, false
}

// SortedFunc returns a new slice of s's elements sorted according to cmp.
func (s *Set[T]) SortedFunc(cmp func(a, b T) int) []T {
	out := s.Slice()
	slices.SortFunc(out, cmp)
	return out
}
