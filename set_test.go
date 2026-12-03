package sets_test

import (
	"slices"
	"testing"

	"github.com/dowhaus/go-sets"
)

func TestConstructors(t *testing.T) {
	t.Run("New with options", func(t *testing.T) {
		s := sets.New[int](
			nil,
			sets.WithCapacity[int](-5),
			sets.WithCapacity[int](10),
			sets.WithCapacity[int](2),
			sets.WithElements(1, 2, 2, 3),
			sets.WithSeq[int](nil),
			sets.WithSeq(slices.Values([]int{3, 4, 5})),
		)
		if got, want := s.Len(), 5; got != want {
			t.Fatalf("Len() = %d, want %d", got, want)
		}
		if !s.ContainsAll(1, 2, 3, 4, 5) {
			t.Fatalf("expected set to contain 1..5, got %v", s)
		}
	})

	t.Run("Of", func(t *testing.T) {
		s := sets.Of("a", "b", "a")
		if s.Len() != 2 || !s.ContainsAll("a", "b") {
			t.Fatalf("unexpected set: %v", s)
		}
	})

	t.Run("FromSeq", func(t *testing.T) {
		empty := sets.FromSeq[int](nil)
		if !empty.IsEmpty() {
			t.Fatalf("expected empty set from nil seq, got %v", empty)
		}

		s := sets.FromSeq(slices.Values([]int{10, 20, 10, 30}))
		if !s.Equal(sets.Of(10, 20, 30)) {
			t.Fatalf("unexpected set from seq: %v", s)
		}
	})

	t.Run("zero value Set", func(t *testing.T) {
		var s sets.Set[string]
		if !s.IsEmpty() || s.Len() != 0 {
			t.Fatalf("zero Set should be empty")
		}
		if added := s.Add("x", "y", "x"); added != 2 {
			t.Fatalf("Add returned %d, want 2", added)
		}
		if !s.ContainsAll("x", "y") {
			t.Fatalf("zero Set missing added elements: %v", &s)
		}
	})
}

func TestCoreOperations(t *testing.T) {
	s := sets.New[int]()

	if added := s.Add(); added != 0 {
		t.Fatalf("Add() with no args = %d, want 0", added)
	}
	if added := s.Add(1, 2, 3, 2); added != 3 {
		t.Fatalf("Add(1,2,3,2) = %d, want 3", added)
	}
	if s.Contains(4) || !s.Contains(2) {
		t.Fatalf("Contains mismatch on %v", s)
	}
	if !s.ContainsAll() {
		t.Fatalf("ContainsAll() with no args should be true")
	}
	if !s.ContainsAll(1, 3) || s.ContainsAll(1, 4) {
		t.Fatalf("ContainsAll mismatch on %v", s)
	}
	if s.ContainsAny() || !s.ContainsAny(9, 2) || s.ContainsAny(8, 9) {
		t.Fatalf("ContainsAny mismatch on %v", s)
	}

	if removed := s.Remove(); removed != 0 {
		t.Fatalf("Remove() with no args = %d, want 0", removed)
	}
	if removed := s.Remove(2, 99, 2); removed != 1 {
		t.Fatalf("Remove(2,99,2) = %d, want 1", removed)
	}
	if s.Contains(2) || s.Len() != 2 {
		t.Fatalf("unexpected set after Remove: %v", s)
	}

	// Pop drains remaining elements.
	popped := sets.New[int]()
	for !s.IsEmpty() {
		v, ok := s.Pop()
		if !ok {
			t.Fatalf("Pop returned false on non-empty set")
		}
		popped.Add(v)
	}
	if !popped.Equal(sets.Of(1, 3)) {
		t.Fatalf("popped = %v, want Set{1, 3}", popped)
	}
	if _, ok := s.Pop(); ok {
		t.Fatalf("Pop on empty set should return false")
	}

	// Clear keeps set usable.
	s.Add(10, 20)
	s.Clear()
	if !s.IsEmpty() {
		t.Fatalf("expected empty after Clear, got %v", s)
	}
	s.Add(30)
	if !s.Equal(sets.Of(30)) {
		t.Fatalf("expected Set{30} after re-adding, got %v", s)
	}
}

func TestCloneSliceEqualString(t *testing.T) {
	orig := sets.Of("banana", "apple", "cherry")
	clone := orig.Clone()

	if !orig.Equal(clone) || !orig.Equal(orig) {
		t.Fatalf("Clone should equal original")
	}
	clone.Add("date")
	if orig.Contains("date") {
		t.Fatalf("mutating Clone mutated original")
	}
	if orig.Equal(clone) {
		t.Fatalf("sets of different length should not be equal")
	}
	if orig.Equal(sets.Of("banana", "apple", "fig")) {
		t.Fatalf("sets with different elements should not be equal")
	}

	sl := orig.Slice()
	slices.Sort(sl)
	if !slices.Equal(sl, []string{"apple", "banana", "cherry"}) {
		t.Fatalf("Slice() = %v", sl)
	}

	if got, want := orig.String(), "Set{apple, banana, cherry}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := sets.New[string]().String(), "Set{}"; got != want {
		t.Fatalf("empty String() = %q, want %q", got, want)
	}
}

func TestNilSetBehavior(t *testing.T) {
	var nilSet *sets.Set[int]

	if nilSet.Len() != 0 || !nilSet.IsEmpty() {
		t.Fatalf("nil set should be empty")
	}
	if nilSet.Contains(1) || nilSet.ContainsAll(1) || !nilSet.ContainsAll() || nilSet.ContainsAny(1) {
		t.Fatalf("unexpected Contains behavior on nil set")
	}
	if nilSet.Remove(1) != 0 {
		t.Fatalf("Remove on nil set should return 0")
	}
	nilSet.Clear()
	if _, ok := nilSet.Pop(); ok {
		t.Fatalf("Pop on nil set should return false")
	}
	if clone := nilSet.Clone(); clone == nil || !clone.IsEmpty() {
		t.Fatalf("Clone of nil set should return non-nil empty set")
	}
	if sl := nilSet.Slice(); sl == nil || len(sl) != 0 {
		t.Fatalf("Slice of nil set should return non-nil empty slice")
	}
	if !nilSet.Equal(sets.New[int]()) || !sets.New[int]().Equal(nilSet) {
		t.Fatalf("nil set should equal empty set")
	}
	if nilSet.String() != "Set{}" {
		t.Fatalf("nil String() = %q, want Set{}", nilSet.String())
	}
}
