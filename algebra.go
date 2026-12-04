package sets

// IsSubset reports whether every element of s is also in other.
// An empty set is a subset of every set.
func (s Set[T]) IsSubset(other Set[T]) bool {
	if len(s.items) == 0 {
		return true
	}
	if len(s.items) > len(other.items) {
		return false
	}
	for elem := range s.items {
		if _, ok := other.items[elem]; !ok {
			return false
		}
	}
	return true
}

// IsSuperset reports whether s contains every element of other.
func (s Set[T]) IsSuperset(other Set[T]) bool {
	return other.IsSubset(s)
}

// Intersects reports whether s and other share at least one element.
func (s Set[T]) Intersects(other Set[T]) bool {
	if len(s.items) == 0 || len(other.items) == 0 {
		return false
	}
	small, large := s, other
	if len(small.items) > len(large.items) {
		small, large = large, small
	}
	for elem := range small.items {
		if _, ok := large.items[elem]; ok {
			return true
		}
	}
	return false
}

// IsDisjoint reports whether s and other share no elements.
func (s Set[T]) IsDisjoint(other Set[T]) bool {
	return !s.Intersects(other)
}

// Union returns a new set containing all elements in s or any of others.
func (s Set[T]) Union(others ...Set[T]) Set[T] {
	capHint := len(s.items)
	for _, other := range others {
		capHint += len(other.items)
	}
	out := Make[T](capHint)
	for elem := range s.items {
		out.items[elem] = struct{}{}
	}
	for _, other := range others {
		for elem := range other.items {
			out.items[elem] = struct{}{}
		}
	}
	return out
}

// Intersection returns a new set containing elements present in s and every set in others.
func (s Set[T]) Intersection(others ...Set[T]) Set[T] {
	if len(s.items) == 0 {
		return New[T]()
	}
	if len(others) == 0 {
		return s.Clone()
	}

	// Pick the smallest set to drive iteration for optimal runtime.
	smallest := s
	for _, other := range others {
		if len(other.items) == 0 {
			return New[T]()
		}
		if len(other.items) < len(smallest.items) {
			smallest = other
		}
	}

	out := Make[T](len(smallest.items))
	for elem := range smallest.items {
		if !s.Contains(elem) {
			continue
		}
		inAll := true
		for _, other := range others {
			if !other.Contains(elem) {
				inAll = false
				break
			}
		}
		if inAll {
			out.items[elem] = struct{}{}
		}
	}
	return out
}

// Difference returns a new set containing elements in s that are not in any of others.
func (s Set[T]) Difference(others ...Set[T]) Set[T] {
	if len(s.items) == 0 {
		return New[T]()
	}
	if len(others) == 0 {
		return s.Clone()
	}

	out := Make[T](len(s.items))
	for elem := range s.items {
		excluded := false
		for _, other := range others {
			if other.Contains(elem) {
				excluded = true
				break
			}
		}
		if !excluded {
			out.items[elem] = struct{}{}
		}
	}
	return out
}

// SymmetricDifference returns a new set containing elements present in either
// s or other, but not both.
func (s Set[T]) SymmetricDifference(other Set[T]) Set[T] {
	if len(s.items) == 0 {
		return other.Clone()
	}
	if len(other.items) == 0 {
		return s.Clone()
	}

	out := Make[T](len(s.items) + len(other.items))
	for elem := range s.items {
		if !other.Contains(elem) {
			out.items[elem] = struct{}{}
		}
	}
	for elem := range other.items {
		if !s.Contains(elem) {
			out.items[elem] = struct{}{}
		}
	}
	return out
}

// UnionInPlace adds all elements from others into s.
func (s *Set[T]) UnionInPlace(others ...Set[T]) {
	for _, other := range others {
		if len(other.items) == 0 {
			continue
		}
		s.ensureInit()
		for elem := range other.items {
			s.items[elem] = struct{}{}
		}
	}
}

// IntersectionInPlace retains only elements in s that are also present in every set in others.
func (s *Set[T]) IntersectionInPlace(others ...Set[T]) {
	if s == nil || len(s.items) == 0 || len(others) == 0 {
		return
	}
	for _, other := range others {
		if len(other.items) == 0 {
			clear(s.items)
			return
		}
	}
	for elem := range s.items {
		for _, other := range others {
			if !other.Contains(elem) {
				delete(s.items, elem)
				break
			}
		}
	}
}

// DifferenceInPlace removes all elements present in any of others from s.
func (s *Set[T]) DifferenceInPlace(others ...Set[T]) {
	if s == nil || len(s.items) == 0 {
		return
	}
	for _, other := range others {
		if len(other.items) == 0 {
			continue
		}
		if len(other.items) <= len(s.items) {
			for elem := range other.items {
				delete(s.items, elem)
			}
		} else {
			for elem := range s.items {
				if other.Contains(elem) {
					delete(s.items, elem)
				}
			}
		}
		if len(s.items) == 0 {
			return
		}
	}
}

// SymmetricDifferenceInPlace updates s to contain elements present in either
// s or other, but not both.
func (s *Set[T]) SymmetricDifferenceInPlace(other Set[T]) {
	if len(other.items) == 0 {
		return
	}
	s.ensureInit()
	for elem := range other.items {
		if _, exists := s.items[elem]; exists {
			delete(s.items, elem)
		} else {
			s.items[elem] = struct{}{}
		}
	}
}
