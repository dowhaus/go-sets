# sets

A generic, zero-dependency, mutable set library for **Go 1.27+** built around Go's new generic methods and standard `iter.Seq` iterators.

## Highlights

- **Mutable `*Set[T]`, pure set algebra**: `Add`, `Remove`, `Clear`, `Pop`, and `*InPlace` methods mutate in place; `Union`, `Intersection`, `Difference`, `SymmetricDifference`, `Clone`, and `Filter` always return new sets.
- **Go 1.27 generic methods**: Type-changing transforms (`Map`, `FilterMap`, `FlatMap`, `Reduce`, `GroupBy`, `Associate`) live directly on `*Set[T]` with full type inference and chaining.
- **Standard iterators (`iter.Seq`)**: Seamless `range` iteration with `All`, `FromSeq`, `AddSeq`, and `RemoveSeq`.
- **Ordered helpers**: Package-level `Sorted`, `Min`, and `Max` for `cmp.Ordered` types, plus `SortedFunc` on `*Set[T]`.
- **JSON & formatting**: Marshals/unmarshals as JSON arrays (`[]` when empty) and formats deterministically via `String()`.
- **Nil-safe reads & usable zero value**: Read methods treat `nil` `*Set[T]` as empty, and `var s sets.Set[int]` is ready to use without explicit initialization.

## Requirements & Installation

Requires **Go 1.27+**.

```bash
go get github.com/dowhaus/sets
```

## Quick Start

```go
package main

import (
	"fmt"
	"strconv"

	"github.com/dowhaus/sets"
)

func main() {
	a := sets.Of(1, 2, 3)
	b := sets.Of(3, 4, 5)

	fmt.Println("union:", a.Union(b))               // Set{1, 2, 3, 4, 5}
	fmt.Println("intersection:", a.Intersection(b)) // Set{3}
	fmt.Println("difference:", a.Difference(b))     // Set{1, 2}
	fmt.Println("symdiff:", a.SymmetricDifference(b)) // Set{1, 2, 4, 5}

	// Chain regular methods with Go 1.27 generic methods:
	total := sets.Of("10", "bad", "20", "30").
		FilterMap(func(s string) (int, bool) {
			n, err := strconv.Atoi(s)
			return n, err == nil
		}).
		Reduce(0, func(acc, n int) int { return acc + n })

	fmt.Println("total:", total) // 60
}
```

## API Overview

### Constructors

```go
s1 := sets.New[string](
	sets.WithCapacity[string](64),
	sets.WithElements("a", "b"),
	sets.WithSeq(other.All()),
)
s2 := sets.Of(1, 2, 3)
s3 := sets.FromSeq(slices.Values([]int{1, 2, 2, 3}))

var s4 sets.Set[int] // zero value is ready for Add
s4.Add(1, 2)
```

### Core Operations

| Method | Description |
| --- | --- |
| `Add(elems ...T) int` | Adds elements in place; returns count of newly added elements. |
| `Remove(elems ...T) int` | Removes elements in place; returns count of elements removed. |
| `Contains(elem T) bool` | Reports whether `elem` is in the set. |
| `ContainsAll(elems ...T) bool` | Reports whether all `elems` are in the set. |
| `ContainsAny(elems ...T) bool` | Reports whether at least one element of `elems` is in the set. |
| `Len() int` / `IsEmpty() bool` | Element count and emptiness check. |
| `Clear()` | Removes all elements while keeping allocated map capacity. |
| `Pop() (T, bool)` | Removes and returns an arbitrary element. |
| `Clone() *Set[T]` | Returns a shallow copy. |
| `Slice() []T` | Copies elements into a new slice. |
| `Equal(other *Set[T]) bool` | Reports whether two sets have identical elements. |
| `String() string` | Deterministic `Set{a, b, c}` representation. |

### Relations & Set Algebra

| Method | Description |
| --- | --- |
| `IsSubset(other)` / `IsSuperset(other)` | Non-strict containment checks. |
| `IsProperSubset(other)` / `IsProperSuperset(other)` | Strict containment checks. |
| `IsDisjoint(other)` | Reports whether two sets share no elements. |
| `Union(others ...*Set[T]) *Set[T]` | Elements in `s` or any of `others` (returns new set). |
| `Intersection(others ...*Set[T]) *Set[T]` | Elements in `s` and all `others` (returns new set). |
| `Difference(others ...*Set[T]) *Set[T]` | Elements in `s` not in any of `others` (returns new set). |
| `SymmetricDifference(other *Set[T]) *Set[T]` | Elements in either `s` or `other`, not both (returns new set). |
| `UnionInPlace` / `IntersectionInPlace` / `DifferenceInPlace` / `SymmetricDifferenceInPlace` | Mutating equivalents (safe even when self-aliased, e.g. `s.DifferenceInPlace(s)`). |

### Iterators & Predicates

```go
for v := range s.All() {
	fmt.Println(v)
}

evens := s.Filter(func(n int) bool { return n%2 == 0 })
matched, unmatched := s.Partition(func(n int) bool { return n > 10 })
s.RemoveFunc(func(n int) bool { return n < 0 })
```

Also includes `AddSeq`, `RemoveSeq`, `Each`, `Any`, `Every`, `Find`, and `SortedFunc`.

### Go 1.27 Generic Methods

```go
// Map: *Set[int] -> *Set[string]
labels := sets.Of(1, 2, 3).Map(func(n int) string {
	return fmt.Sprintf("item-%d", n)
})

// FlatMap: expand each element via iter.Seq
words := sets.Of("go sets", "sets library").FlatMap(func(line string) iter.Seq[string] {
	return slices.Values(strings.Fields(line))
})

// GroupBy: *Set[string] -> map[byte]*Set[string]
byFirst := sets.Of("ant", "ape", "bat").GroupBy(func(s string) byte { return s[0] })

// Associate: *Set[string] -> map[string]int
lengths := sets.Of("go", "sets").Associate(func(s string) int { return len(s) })

// Cartesian product (package-level to avoid Go's recursive type instantiation cycle)
pairs := sets.Product(sets.Of(1, 2), sets.Of("a", "b"))
```

### Ordered Helpers

For `cmp.Ordered` element types:

```go
sorted := sets.Sorted(s) // []T in ascending order
minVal, ok := sets.Min(s)
maxVal, ok := sets.Max(s)
```

### JSON Serialization

`Set[T]` implements `json.Marshaler` and `*Set[T]` implements `json.Unmarshaler`:

- Marshals as a JSON array in arbitrary order (`[]` for empty non-nil sets; `null` for a `nil *Set[T]`).
- Unmarshals JSON arrays with automatic deduplication, replacing existing contents.
- Unmarshaling JSON `null` clears the set.

## Concurrency

Like Go's built-in `map` and `slice`, `*Set[T]` is **not** safe for concurrent writes from multiple goroutines. If you share a set across goroutines, protect compound operations externally with a `sync.RWMutex`.

## Development

```bash
go test -race -cover ./...
go vet ./...
go test -bench=. -benchmem -run=^$ ./...
```

## License

Licensed under the [BSD 2-Clause License](LICENSE).
