package sets

// IsSubset reports whether every element of s is also in other.
// An empty set is a subset of every set.
func (s *Set[T]) IsSubset(other *Set[T]) bool {
	if s.IsEmpty() || s == other {
		return true
	}
	if s.Len() > other.Len() {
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
func (s *Set[T]) IsSuperset(other *Set[T]) bool {
	return other.IsSubset(s)
}

// IsProperSubset reports whether s is a subset of other and strictly smaller.
func (s *Set[T]) IsProperSubset(other *Set[T]) bool {
	return s.Len() < other.Len() && s.IsSubset(other)
}

// IsProperSuperset reports whether s is a superset of other and strictly larger.
func (s *Set[T]) IsProperSuperset(other *Set[T]) bool {
	return other.IsProperSubset(s)
}

// IsDisjoint reports whether s and other share no elements.
func (s *Set[T]) IsDisjoint(other *Set[T]) bool {
	if s.IsEmpty() || other.IsEmpty() {
		return true
	}
	if s == other {
		return false
	}
	small, large := s, other
	if small.Len() > large.Len() {
		small, large = large, small
	}
	for elem := range small.items {
		if _, ok := large.items[elem]; ok {
			return false
		}
	}
	return true
}

// Union returns a new set containing all elements in s or any of others.
func (s *Set[T]) Union(others ...*Set[T]) *Set[T] {
	capHint := s.Len()
	for _, other := range others {
		capHint += other.Len()
	}
	out := &Set[T]{
		items: make(map[T]struct{}, capHint),
	}
	if s != nil {
		for elem := range s.items {
			out.items[elem] = struct{}{}
		}
	}
	for _, other := range others {
		if other == nil {
			continue
		}
		for elem := range other.items {
			out.items[elem] = struct{}{}
		}
	}
	return out
}

// Intersection returns a new set containing elements present in s and every set in others.
func (s *Set[T]) Intersection(others ...*Set[T]) *Set[T] {
	if s.IsEmpty() {
		return New[T]()
	}
	if len(others) == 0 {
		return s.Clone()
	}

	// Pick the smallest set to drive iteration for optimal runtime.
	smallest := s
	for _, other := range others {
		if other.IsEmpty() {
			return New[T]()
		}
		if other.Len() < smallest.Len() {
			smallest = other
		}
	}

	out := &Set[T]{
		items: make(map[T]struct{}, smallest.Len()),
	}
	for elem := range smallest.items {
		if smallest != s && !s.Contains(elem) {
			continue
		}
		inAll := true
		for _, other := range others {
			if other == smallest {
				continue
			}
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
func (s *Set[T]) Difference(others ...*Set[T]) *Set[T] {
	if s.IsEmpty() {
		return New[T]()
	}
	if len(others) == 0 {
		return s.Clone()
	}
	for _, other := range others {
		if other == s {
			return New[T]()
		}
	}

	out := &Set[T]{
		items: make(map[T]struct{}, s.Len()),
	}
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
func (s *Set[T]) SymmetricDifference(other *Set[T]) *Set[T] {
	if s == other {
		return New[T]()
	}
	if s.IsEmpty() {
		return other.Clone()
	}
	if other.IsEmpty() {
		return s.Clone()
	}

	out := &Set[T]{
		items: make(map[T]struct{}, s.Len()+other.Len()),
	}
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
func (s *Set[T]) UnionInPlace(others ...*Set[T]) {
	for _, other := range others {
		if other == nil || other == s || len(other.items) == 0 {
			continue
		}
		s.ensureInit()
		for elem := range other.items {
			s.items[elem] = struct{}{}
		}
	}
}

// IntersectionInPlace retains only elements in s that are also present in every set in others.
func (s *Set[T]) IntersectionInPlace(others ...*Set[T]) {
	if s == nil || len(s.items) == 0 || len(others) == 0 {
		return
	}
	for _, other := range others {
		if other.IsEmpty() {
			clear(s.items)
			return
		}
	}
	for elem := range s.items {
		for _, other := range others {
			if other == s {
				continue
			}
			if !other.Contains(elem) {
				delete(s.items, elem)
				break
			}
		}
	}
}

// DifferenceInPlace removes all elements present in any of others from s.
func (s *Set[T]) DifferenceInPlace(others ...*Set[T]) {
	if s == nil || len(s.items) == 0 {
		return
	}
	for _, other := range others {
		if other.IsEmpty() {
			continue
		}
		if other == s {
			clear(s.items)
			return
		}
		if other.Len() <= len(s.items) {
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
func (s *Set[T]) SymmetricDifferenceInPlace(other *Set[T]) {
	if other.IsEmpty() {
		return
	}
	if other == s {
		clear(s.items)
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
