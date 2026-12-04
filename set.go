package sets

import (
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

// Set is a mutable, unordered collection of unique comparable elements.
//
// Construct sets with [New], [Make], [Of], or [Collect]. A zero-value Set is
// ready for both reads and writes without explicit initialization. Like Go's
// built-in map, Set is a reference handle to its underlying storage: copying a
// populated Set shares storage, while copying an uninitialized zero-value Set
// before its first write yields independent empty sets. Use [Set.Clone] for an
// independent copy.
//
// Set is not safe for concurrent use without external synchronization.
type Set[T comparable] struct {
	items map[T]struct{}
}

// New constructs a new empty [Set].
func New[T comparable]() Set[T] {
	return Set[T]{
		items: make(map[T]struct{}),
	}
}

// Make constructs a new empty [Set] pre-allocated for at least capacity elements.
// Non-positive values are treated as 0.
func Make[T comparable](capacity int) Set[T] {
	if capacity < 0 {
		capacity = 0
	}
	return Set[T]{
		items: make(map[T]struct{}, capacity),
	}
}

// Of constructs a new [Set] containing elems.
func Of[T comparable](elems ...T) Set[T] {
	s := Make[T](len(elems))
	for _, elem := range elems {
		s.items[elem] = struct{}{}
	}
	return s
}

// Collect constructs a new [Set] containing all elements yielded by seq.
// If seq is nil, an empty set is returned.
func Collect[T comparable](seq iter.Seq[T]) Set[T] {
	s := New[T]()
	if seq == nil {
		return s
	}
	for elem := range seq {
		s.items[elem] = struct{}{}
	}
	return s
}

func (s *Set[T]) ensureInit() {
	if s.items == nil {
		s.items = make(map[T]struct{})
	}
}

// Add inserts elems into s and returns the number of newly added elements.
func (s *Set[T]) Add(elems ...T) int {
	if len(elems) == 0 {
		return 0
	}
	s.ensureInit()
	added := 0
	for _, elem := range elems {
		if _, exists := s.items[elem]; !exists {
			s.items[elem] = struct{}{}
			added++
		}
	}
	return added
}

// Remove deletes elems from s and returns the number of elements actually removed.
func (s *Set[T]) Remove(elems ...T) int {
	if s == nil || len(s.items) == 0 || len(elems) == 0 {
		return 0
	}
	removed := 0
	for _, elem := range elems {
		if _, exists := s.items[elem]; exists {
			delete(s.items, elem)
			removed++
		}
	}
	return removed
}

// Contains reports whether elem is a member of s.
func (s Set[T]) Contains(elem T) bool {
	_, ok := s.items[elem]
	return ok
}

// ContainsAll reports whether every element in elems is a member of s.
// It returns true when elems is empty.
func (s Set[T]) ContainsAll(elems ...T) bool {
	if len(elems) == 0 {
		return true
	}
	if len(s.items) == 0 {
		return false
	}
	for _, elem := range elems {
		if _, ok := s.items[elem]; !ok {
			return false
		}
	}
	return true
}

// ContainsAny reports whether at least one element in elems is a member of s.
// It returns false when elems is empty.
func (s Set[T]) ContainsAny(elems ...T) bool {
	if len(s.items) == 0 || len(elems) == 0 {
		return false
	}
	for _, elem := range elems {
		if _, ok := s.items[elem]; ok {
			return true
		}
	}
	return false
}

// Len returns the number of elements in s.
func (s Set[T]) Len() int {
	return len(s.items)
}

// IsEmpty reports whether s contains no elements.
func (s Set[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// Clear removes all elements from s while retaining allocated capacity.
func (s *Set[T]) Clear() {
	if s == nil {
		return
	}
	clear(s.items)
}

// Pop removes and returns an arbitrary element from s.
// The boolean result is false if s is empty.
func (s *Set[T]) Pop() (T, bool) {
	var zero T
	if s == nil {
		return zero, false
	}
	for elem := range s.items {
		delete(s.items, elem)
		return elem, true
	}
	return zero, false
}

// Clone returns a shallow copy of s.
func (s Set[T]) Clone() Set[T] {
	if len(s.items) == 0 {
		return New[T]()
	}
	return Set[T]{
		items: maps.Clone(s.items),
	}
}

// Slice returns a new non-nil slice containing all elements of s in arbitrary order.
func (s Set[T]) Slice() []T {
	if len(s.items) == 0 {
		return []T{}
	}
	out := make([]T, 0, len(s.items))
	for elem := range s.items {
		out = append(out, elem)
	}
	return out
}

// Equal reports whether s and other contain the exact same elements.
func (s Set[T]) Equal(other Set[T]) bool {
	if len(s.items) != len(other.items) {
		return false
	}
	for elem := range s.items {
		if _, ok := other.items[elem]; !ok {
			return false
		}
	}
	return true
}

// String returns a deterministic human-readable representation of s,
// with formatted elements sorted lexicographically.
func (s Set[T]) String() string {
	if len(s.items) == 0 {
		return "Set{}"
	}
	parts := make([]string, 0, len(s.items))
	for elem := range s.items {
		parts = append(parts, fmt.Sprint(elem))
	}
	slices.Sort(parts)
	return "Set{" + strings.Join(parts, ", ") + "}"
}
