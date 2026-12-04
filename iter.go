package sets

import "iter"

// All returns an iterator over all elements in s in arbitrary order.
func (s Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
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

// Filter returns a new set containing all elements of s for which pred returns true.
func (s Set[T]) Filter(pred func(T) bool) Set[T] {
	if len(s.items) == 0 || pred == nil {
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

// DeleteFunc deletes all elements of s for which pred returns true and returns
// the number of removed elements.
func (s *Set[T]) DeleteFunc(pred func(T) bool) int {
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
func (s Set[T]) Partition(pred func(T) bool) (matched, unmatched Set[T]) {
	matched = New[T]()
	unmatched = New[T]()
	if len(s.items) == 0 {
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

// ContainsFunc reports whether pred returns true for at least one element in s.
func (s Set[T]) ContainsFunc(pred func(T) bool) bool {
	if len(s.items) == 0 || pred == nil {
		return false
	}
	for elem := range s.items {
		if pred(elem) {
			return true
		}
	}
	return false
}
