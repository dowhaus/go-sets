package sets

import "iter"

// Map transforms each element of s with fn and returns a new set of the results.
func (s Set[T]) Map[U comparable](fn func(T) U) Set[U] {
	if len(s.items) == 0 || fn == nil {
		return New[U]()
	}
	out := Make[U](len(s.items))
	for elem := range s.items {
		out.items[fn(elem)] = struct{}{}
	}
	return out
}

// FilterMap transforms each element of s with fn, keeping only results where
// fn returns true.
func (s Set[T]) FilterMap[U comparable](fn func(T) (U, bool)) Set[U] {
	if len(s.items) == 0 || fn == nil {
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
func (s Set[T]) FlatMap[U comparable](fn func(T) iter.Seq[U]) Set[U] {
	if len(s.items) == 0 || fn == nil {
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

// GroupBy partitions the elements of s into sets keyed by keyFn(elem).
func (s Set[T]) GroupBy[K comparable](keyFn func(T) K) map[K]Set[T] {
	groups := make(map[K]Set[T])
	if len(s.items) == 0 || keyFn == nil {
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
