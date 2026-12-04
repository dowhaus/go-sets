package sets_test

import (
	"testing"

	"github.com/dowhaus/sets"
)

func TestRelations(t *testing.T) {
	empty := sets.New[int]()
	a := sets.Of(1, 2)
	b := sets.Of(1, 2, 3)
	c := sets.Of(4, 5)
	d := sets.Of(2, 3)
	var zero sets.Set[int]

	// Subset / Superset
	if !empty.IsSubset(a) || !zero.IsSubset(a) || !empty.IsSubset(empty) {
		t.Fatalf("empty/zero set should be subset of any set")
	}
	if !a.IsSubset(a) || !a.IsSubset(b) || b.IsSubset(a) || a.IsSubset(d) {
		t.Fatalf("unexpected IsSubset results")
	}
	if !b.IsSuperset(a) || a.IsSuperset(b) || !b.IsSuperset(zero) {
		t.Fatalf("unexpected IsSuperset results")
	}

	// Intersects / IsDisjoint
	if !a.IsDisjoint(c) || !c.IsDisjoint(a) || !a.IsDisjoint(empty) || !empty.IsDisjoint(a) || !a.IsDisjoint(zero) {
		t.Fatalf("expected disjoint sets")
	}
	if a.Intersects(c) || c.Intersects(a) || a.Intersects(empty) || empty.Intersects(a) || a.Intersects(zero) {
		t.Fatalf("expected Intersects to be false for disjoint/empty sets")
	}
	if a.IsDisjoint(b) || b.IsDisjoint(a) || a.IsDisjoint(a) {
		t.Fatalf("expected overlapping sets not to be disjoint")
	}
	if !a.Intersects(b) || !b.Intersects(a) || !a.Intersects(a) {
		t.Fatalf("expected Intersects to be true for overlapping sets")
	}
}

func TestPureAlgebra(t *testing.T) {
	a := sets.Of(1, 2, 3)
	b := sets.Of(2, 3, 4)
	c := sets.Of(3, 4, 5)
	empty := sets.New[int]()
	var zero sets.Set[int]

	// Union
	if got := a.Union(b, c, zero); !got.Equal(sets.Of(1, 2, 3, 4, 5)) {
		t.Fatalf("Union = %v", got)
	}
	if got := zero.Union(a); !got.Equal(a) {
		t.Fatalf("zero.Union(a) = %v", got)
	}

	// Intersection
	if got := a.Intersection(); !got.Equal(a) {
		t.Fatalf("a.Intersection() = %v", got)
	}
	if got := a.Intersection(b, c); !got.Equal(sets.Of(3)) {
		t.Fatalf("a.Intersection(b, c) = %v", got)
	}
	if got := sets.Of(1, 2, 3, 4, 5).Intersection(sets.Of(2, 4), sets.Of(2, 3, 4)); !got.Equal(sets.Of(2, 4)) {
		t.Fatalf("Intersection with smaller other = %v", got)
	}
	if got := sets.Of(1, 2, 3, 4, 5).Intersection(sets.Of(2, 9), sets.Of(2, 3, 4)); !got.Equal(sets.Of(2)) {
		t.Fatalf("Intersection filtering non-member of s = %v", got)
	}
	if got := a.Intersection(empty); !got.IsEmpty() {
		t.Fatalf("Intersection with empty = %v", got)
	}
	if got := empty.Intersection(a); !got.IsEmpty() {
		t.Fatalf("empty.Intersection(a) = %v", got)
	}
	if got := a.Intersection(zero); !got.IsEmpty() {
		t.Fatalf("Intersection with zero = %v", got)
	}

	// Difference
	if got := a.Difference(); !got.Equal(a) {
		t.Fatalf("a.Difference() = %v", got)
	}
	if got := a.Difference(b); !got.Equal(sets.Of(1)) {
		t.Fatalf("a.Difference(b) = %v", got)
	}
	if got := a.Difference(sets.Of(2), sets.Of(3)); !got.Equal(sets.Of(1)) {
		t.Fatalf("a.Difference(multi) = %v", got)
	}
	if got := a.Difference(a); !got.IsEmpty() {
		t.Fatalf("a.Difference(a) = %v", got)
	}
	if got := empty.Difference(a); !got.IsEmpty() {
		t.Fatalf("empty.Difference(a) = %v", got)
	}

	// SymmetricDifference
	if got := a.SymmetricDifference(b); !got.Equal(sets.Of(1, 4)) {
		t.Fatalf("a.SymmetricDifference(b) = %v", got)
	}
	if got := a.SymmetricDifference(a); !got.IsEmpty() {
		t.Fatalf("a.SymmetricDifference(a) = %v", got)
	}
	if got := empty.SymmetricDifference(b); !got.Equal(b) {
		t.Fatalf("empty.SymmetricDifference(b) = %v", got)
	}
	if got := a.SymmetricDifference(zero); !got.Equal(a) {
		t.Fatalf("a.SymmetricDifference(zero) = %v", got)
	}

	// Ensure original sets were never mutated.
	if !a.Equal(sets.Of(1, 2, 3)) || !b.Equal(sets.Of(2, 3, 4)) || !c.Equal(sets.Of(3, 4, 5)) {
		t.Fatalf("pure algebra mutated input sets")
	}
}

func TestInPlaceAlgebra(t *testing.T) {
	t.Run("UnionInPlace", func(t *testing.T) {
		var s sets.Set[int]
		s.UnionInPlace(sets.New[int](), sets.Of(1, 2), sets.Of(2, 3))
		s.UnionInPlace(s)
		if !s.Equal(sets.Of(1, 2, 3)) {
			t.Fatalf("UnionInPlace = %v", s)
		}
	})

	t.Run("IntersectionInPlace", func(t *testing.T) {
		s := sets.Of(1, 2, 3, 4)
		s.IntersectionInPlace()
		if !s.Equal(sets.Of(1, 2, 3, 4)) {
			t.Fatalf("IntersectionInPlace() changed set: %v", s)
		}
		s.IntersectionInPlace(s, sets.Of(2, 3, 5), sets.Of(3, 4, 5))
		if !s.Equal(sets.Of(3)) {
			t.Fatalf("IntersectionInPlace = %v, want Set{3}", s)
		}
		s.IntersectionInPlace(sets.New[int]())
		if !s.IsEmpty() {
			t.Fatalf("IntersectionInPlace with empty should clear set, got %v", s)
		}
		var nilPtr *sets.Set[int]
		nilPtr.IntersectionInPlace(sets.Of(1))
	})

	t.Run("DifferenceInPlace", func(t *testing.T) {
		s := sets.Of(1, 2, 3, 4, 5)
		// Smaller other
		s.DifferenceInPlace(sets.New[int](), sets.Of(2, 4))
		if !s.Equal(sets.Of(1, 3, 5)) {
			t.Fatalf("DifferenceInPlace(smaller) = %v", s)
		}
		// Larger other
		s.DifferenceInPlace(sets.Of(3, 10, 11, 12, 13))
		if !s.Equal(sets.Of(1, 5)) {
			t.Fatalf("DifferenceInPlace(larger) = %v", s)
		}
		// Self-aliasing
		s.DifferenceInPlace(s)
		if !s.IsEmpty() {
			t.Fatalf("DifferenceInPlace(self) should clear set, got %v", s)
		}
		// Early exit once drained mid-loop
		drained := sets.Of(1, 2)
		drained.DifferenceInPlace(sets.Of(1, 2), sets.Of(3, 4))
		if !drained.IsEmpty() {
			t.Fatalf("DifferenceInPlace(drained) should be empty, got %v", drained)
		}
		var nilPtr *sets.Set[int]
		nilPtr.DifferenceInPlace(sets.Of(1))
	})

	t.Run("SymmetricDifferenceInPlace", func(t *testing.T) {
		var s sets.Set[int]
		s.SymmetricDifferenceInPlace(sets.New[int]())
		if !s.IsEmpty() {
			t.Fatalf("expected empty after SymmetricDifferenceInPlace(empty)")
		}
		s.SymmetricDifferenceInPlace(sets.Of(1, 2))
		s.SymmetricDifferenceInPlace(sets.Of(2, 3))
		if !s.Equal(sets.Of(1, 3)) {
			t.Fatalf("SymmetricDifferenceInPlace = %v, want Set{1, 3}", s)
		}
		// Self-aliasing
		s.SymmetricDifferenceInPlace(s)
		if !s.IsEmpty() {
			t.Fatalf("SymmetricDifferenceInPlace(self) should clear set, got %v", s)
		}
	})
}
