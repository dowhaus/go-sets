package sets

import "iter"

// Pair represents an ordered pair of comparable values, such as an element of
// a Cartesian product returned by [Product].
type Pair[A, B comparable] struct {
	First  A
	Second B
}

// Map transforms each element of s with fn and returns a new set of the results.
func (s *Set[T]) Map[U comparable](fn func(T) U) *Set[U] {
	if s.IsEmpty() || fn == nil {
		return New[U]()
	}
	out := &Set[U]{
		items: make(map[U]struct{}, len(s.items)),
	}
	for elem := range s.items {
		out.items[fn(elem)] = struct{}{}
	}
	return out
}

// FilterMap transforms each element of s with fn, keeping only results where
// fn returns true.
func (s *Set[T]) FilterMap[U comparable](fn func(T) (U, bool)) *Set[U] {
	if s.IsEmpty() || fn == nil {
		return New[U]()
	}
	out := New[U]()
	for elem := range s.items {
		if mapped, ok := fn(elem); ok {
			out.items[mapped] = struct{}{}
		}
	}
	return out
}

// FlatMap maps each element of s to a sequence of values and collects all
// yielded values into a new set.
func (s *Set[T]) FlatMap[U comparable](fn func(T) iter.Seq[U]) *Set[U] {
	if s.IsEmpty() || fn == nil {
		return New[U]()
	}
	out := New[U]()
	for elem := range s.items {
		seq := fn(elem)
		if seq == nil {
			continue
		}
		for mapped := range seq {
			out.items[mapped] = struct{}{}
		}
	}
	return out
}

// Reduce folds all elements of s into a single value starting from initial.
// Because sets are unordered, fn should be associative and commutative if
// deterministic results are required.
func (s *Set[T]) Reduce[R any](initial R, fn func(acc R, elem T) R) R {
	acc := initial
	if s.IsEmpty() || fn == nil {
		return acc
	}
	for elem := range s.items {
		acc = fn(acc, elem)
	}
	return acc
}

// GroupBy partitions the elements of s into sets keyed by keyFn(elem).
func (s *Set[T]) GroupBy[K comparable](keyFn func(T) K) map[K]*Set[T] {
	groups := make(map[K]*Set[T])
	if s.IsEmpty() || keyFn == nil {
		return groups
	}
	for elem := range s.items {
		key := keyFn(elem)
		group, ok := groups[key]
		if !ok {
			group = New[T]()
			groups[key] = group
		}
		group.items[elem] = struct{}{}
	}
	return groups
}

// Associate builds a map keyed by each element of s with values computed by valFn.
func (s *Set[T]) Associate[V any](valFn func(T) V) map[T]V {
	if s.IsEmpty() || valFn == nil {
		return make(map[T]V)
	}
	out := make(map[T]V, len(s.items))
	for elem := range s.items {
		out[elem] = valFn(elem)
	}
	return out
}

// Product returns the Cartesian product of a and b as a set of [Pair] values.
//
// Product is a package-level function rather than a method on [Set] because
// returning *Set[Pair[T, U]] from a method on *Set[T] creates a type
// instantiation cycle in Go.
func Product[A, B comparable](a *Set[A], b *Set[B]) *Set[Pair[A, B]] {
	if a.IsEmpty() || b.IsEmpty() {
		return New[Pair[A, B]]()
	}
	out := &Set[Pair[A, B]]{
		items: make(map[Pair[A, B]]struct{}, len(a.items)*len(b.items)),
	}
	for x := range a.items {
		for y := range b.items {
			out.items[Pair[A, B]{First: x, Second: y}] = struct{}{}
		}
	}
	return out
}
