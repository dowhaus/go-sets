package sets_test

import (
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/dowhaus/go-sets"
)

func ExampleSet_Union() {
	a := sets.Of(1, 2, 3)
	b := sets.Of(3, 4, 5)

	fmt.Println("union:", a.Union(b))
	fmt.Println("intersection:", a.Intersection(b))
	fmt.Println("difference:", a.Difference(b))
	fmt.Println("symdiff:", a.SymmetricDifference(b))
	// Output:
	// union: Set{1, 2, 3, 4, 5}
	// intersection: Set{3}
	// difference: Set{1, 2}
	// symdiff: Set{1, 2, 4, 5}
}

func ExampleSet_Map() {
	nums := sets.Of(1, 2, 3)
	labels := nums.Map(func(n int) string {
		return fmt.Sprintf("item-%d", n)
	})
	fmt.Println(labels)
	// Output:
	// Set{item-1, item-2, item-3}
}

func ExampleSet_FilterMap() {
	raw := sets.Of("10", "bad", "20", "30")
	parsed := raw.FilterMap(func(s string) (int, bool) {
		n, err := strconv.Atoi(s)
		return n, err == nil
	})
	fmt.Println(sets.Sorted(parsed))
	// Output:
	// [10 20 30]
}

func ExampleSet_FlatMap() {
	lines := sets.Of("go sets", "sets library")
	words := lines.FlatMap(func(s string) iter.Seq[string] {
		return slices.Values(strings.Fields(s))
	})
	fmt.Println(words)
	// Output:
	// Set{go, library, sets}
}

func ExampleSet_Reduce() {
	total := sets.Of(1, 2, 3, 4).Reduce(0, func(acc, n int) int {
		return acc + n
	})
	fmt.Println(total)
	// Output:
	// 10
}

func ExampleProduct() {
	prod := sets.Product(sets.Of(1, 2), sets.Of("a", "b"))
	fmt.Println(prod)
	// Output:
	// Set{{1 a}, {1 b}, {2 a}, {2 b}}
}

func BenchmarkAdd(b *testing.B) {
	s := sets.New[int](sets.WithCapacity[int](b.N))
	b.ResetTimer()
	for i := range b.N {
		s.Add(i)
	}
}

func BenchmarkUnion(b *testing.B) {
	a := sets.New[int](sets.WithCapacity[int](1000))
	c := sets.New[int](sets.WithCapacity[int](1000))
	for i := range 1000 {
		a.Add(i)
		c.Add(i + 500)
	}
	b.ResetTimer()
	for range b.N {
		_ = a.Union(c)
	}
}

func BenchmarkIntersection(b *testing.B) {
	a := sets.New[int](sets.WithCapacity[int](1000))
	c := sets.New[int](sets.WithCapacity[int](1000))
	for i := range 1000 {
		a.Add(i)
		c.Add(i + 500)
	}
	b.ResetTimer()
	for range b.N {
		_ = a.Intersection(c)
	}
}

func BenchmarkMap(b *testing.B) {
	s := sets.New[int](sets.WithCapacity[int](1000))
	for i := range 1000 {
		s.Add(i)
	}
	b.ResetTimer()
	for range b.N {
		_ = s.Map(func(n int) int { return n * 2 })
	}
}
