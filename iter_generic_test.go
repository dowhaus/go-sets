package sets_test

import (
	"cmp"
	"encoding/json"
	"iter"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/dowhaus/sets"
)

func TestIteratorsAndPredicates(t *testing.T) {
	s := sets.Of(1, 2, 3, 4, 5)
	var nilSet *sets.Set[int]

	// All (full iteration)
	collected := make([]int, 0, s.Len())
	for v := range s.All() {
		collected = append(collected, v)
	}
	slices.Sort(collected)
	if !slices.Equal(collected, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("All() = %v", collected)
	}

	// All (early break)
	count := 0
	for range s.All() {
		count++
		if count == 2 {
			break
		}
	}
	if count != 2 {
		t.Fatalf("early break count = %d, want 2", count)
	}

	// All on nil
	for range nilSet.All() {
		t.Fatalf("nilSet.All() should yield nothing")
	}

	// AddSeq & RemoveSeq
	var z sets.Set[int]
	if added := z.AddSeq(nil); added != 0 {
		t.Fatalf("AddSeq(nil) = %d, want 0", added)
	}
	if added := z.AddSeq(slices.Values([]int{1, 2, 2, 3})); added != 3 {
		t.Fatalf("AddSeq = %d, want 3", added)
	}
	if removed := z.RemoveSeq(nil); removed != 0 {
		t.Fatalf("RemoveSeq(nil) = %d, want 0", removed)
	}
	if removed := z.RemoveSeq(slices.Values([]int{2, 99})); removed != 1 {
		t.Fatalf("RemoveSeq = %d, want 1", removed)
	}
	if removed := nilSet.RemoveSeq(slices.Values([]int{1})); removed != 0 {
		t.Fatalf("nilSet.RemoveSeq = %d, want 0", removed)
	}
	if !z.Equal(sets.Of(1, 3)) {
		t.Fatalf("z = %v, want Set{1, 3}", &z)
	}

	// Each
	sum := 0
	s.Each(func(v int) { sum += v })
	if sum != 15 {
		t.Fatalf("Each sum = %d, want 15", sum)
	}
	s.Each(nil)
	nilSet.Each(func(int) { t.Fatalf("should not run on nil") })

	// Filter
	evens := s.Filter(func(v int) bool { return v%2 == 0 })
	if !evens.Equal(sets.Of(2, 4)) {
		t.Fatalf("Filter evens = %v", evens)
	}
	if !s.Filter(nil).IsEmpty() || !nilSet.Filter(func(int) bool { return true }).IsEmpty() {
		t.Fatalf("Filter with nil pred or nil receiver should be empty")
	}

	// RemoveFunc
	mut := s.Clone()
	if removed := mut.RemoveFunc(nil); removed != 0 {
		t.Fatalf("RemoveFunc(nil) = %d", removed)
	}
	if removed := mut.RemoveFunc(func(v int) bool { return v > 3 }); removed != 2 {
		t.Fatalf("RemoveFunc(>3) = %d, want 2", removed)
	}
	if !mut.Equal(sets.Of(1, 2, 3)) {
		t.Fatalf("after RemoveFunc = %v", mut)
	}
	if nilSet.RemoveFunc(func(int) bool { return true }) != 0 {
		t.Fatalf("nilSet.RemoveFunc should return 0")
	}

	// Partition
	matched, unmatched := s.Partition(func(v int) bool { return v%2 == 0 })
	if !matched.Equal(sets.Of(2, 4)) || !unmatched.Equal(sets.Of(1, 3, 5)) {
		t.Fatalf("Partition = (%v, %v)", matched, unmatched)
	}
	mNil, uNil := nilSet.Partition(func(int) bool { return true })
	if !mNil.IsEmpty() || !uNil.IsEmpty() {
		t.Fatalf("nilSet.Partition should return two empty sets")
	}

	// Any, Every, Find
	if !s.Any(func(v int) bool { return v == 3 }) || s.Any(func(v int) bool { return v == 99 }) || s.Any(nil) {
		t.Fatalf("Any mismatch")
	}
	if !s.Every(func(v int) bool { return v > 0 }) || s.Every(func(v int) bool { return v < 5 }) || s.Every(nil) {
		t.Fatalf("Every mismatch")
	}
	if !nilSet.Every(func(int) bool { return false }) {
		t.Fatalf("Every on empty/nil set should be vacuously true")
	}
	if v, ok := s.Find(func(v int) bool { return v == 4 }); !ok || v != 4 {
		t.Fatalf("Find(==4) = (%d, %v)", v, ok)
	}
	if _, ok := s.Find(func(v int) bool { return v > 10 }); ok {
		t.Fatalf("Find(>10) should be false")
	}
	if _, ok := s.Find(nil); ok {
		t.Fatalf("Find(nil) should be false")
	}

	// SortedFunc
	desc := s.SortedFunc(func(a, b int) int { return cmp.Compare(b, a) })
	if !slices.Equal(desc, []int{5, 4, 3, 2, 1}) {
		t.Fatalf("SortedFunc desc = %v", desc)
	}
}

func TestGenericMethods(t *testing.T) {
	nums := sets.Of(1, 2, 3, 4)
	var nilSet *sets.Set[int]

	// Map (Go 1.27 generic method with type inference!)
	strs := nums.Map(func(n int) string { return strconv.Itoa(n * 10) })
	if !strs.Equal(sets.Of("10", "20", "30", "40")) {
		t.Fatalf("Map = %v", strs)
	}
	if !nilSet.Map(strconv.Itoa).IsEmpty() || !nums.Map[string](nil).IsEmpty() {
		t.Fatalf("Map nil edge cases failed")
	}

	// FilterMap
	parsed := sets.Of("1", "two", "3", "four").FilterMap(func(s string) (int, bool) {
		v, err := strconv.Atoi(s)
		return v, err == nil
	})
	if !parsed.Equal(sets.Of(1, 3)) {
		t.Fatalf("FilterMap = %v", parsed)
	}
	if !nilSet.FilterMap(func(n int) (string, bool) { return "", true }).IsEmpty() {
		t.Fatalf("nilSet.FilterMap should be empty")
	}

	// FlatMap
	words := sets.Of("go sets", "generic methods", "")
	tokens := words.FlatMap(func(line string) iter.Seq[string] {
		if line == "" {
			return nil
		}
		return slices.Values(strings.Fields(line))
	})
	if !tokens.Equal(sets.Of("go", "sets", "generic", "methods")) {
		t.Fatalf("FlatMap = %v", tokens)
	}
	if !nilSet.FlatMap(func(int) iter.Seq[string] { return nil }).IsEmpty() {
		t.Fatalf("nilSet.FlatMap should be empty")
	}

	// Reduce
	sum := nums.Reduce(0, func(acc, elem int) int { return acc + elem })
	if sum != 10 {
		t.Fatalf("Reduce sum = %d, want 10", sum)
	}
	if got := nilSet.Reduce(42, func(acc, elem int) int { return acc + elem }); got != 42 {
		t.Fatalf("nilSet.Reduce = %d, want 42", got)
	}

	// Chaining regular + generic methods!
	totalEvenLen := sets.Of("a", "bb", "ccc", "dddd").
		Filter(func(s string) bool { return len(s)%2 == 0 }).
		Map(func(s string) int { return len(s) }).
		Reduce(0, func(acc, n int) int { return acc + n })
	if totalEvenLen != 6 {
		t.Fatalf("chained totalEvenLen = %d, want 6", totalEvenLen)
	}

	// GroupBy
	groups := sets.Of("ant", "ape", "bear", "bat", "cat").GroupBy(func(s string) byte { return s[0] })
	if len(groups) != 3 ||
		!groups['a'].Equal(sets.Of("ant", "ape")) ||
		!groups['b'].Equal(sets.Of("bear", "bat")) ||
		!groups['c'].Equal(sets.Of("cat")) {
		t.Fatalf("GroupBy = %v", groups)
	}
	if g := nilSet.GroupBy(func(n int) int { return n }); len(g) != 0 {
		t.Fatalf("nilSet.GroupBy should be empty")
	}

	// Associate
	lengths := sets.Of("go", "sets").Associate(func(s string) int { return len(s) })
	if len(lengths) != 2 || lengths["go"] != 2 || lengths["sets"] != 4 {
		t.Fatalf("Associate = %v", lengths)
	}
	if a := nilSet.Associate(func(n int) int { return n }); len(a) != 0 {
		t.Fatalf("nilSet.Associate should be empty")
	}

	// Product
	prod := sets.Product(sets.Of(1, 2), sets.Of("a", "b"))
	wantProd := sets.Of(
		sets.Pair[int, string]{First: 1, Second: "a"},
		sets.Pair[int, string]{First: 1, Second: "b"},
		sets.Pair[int, string]{First: 2, Second: "a"},
		sets.Pair[int, string]{First: 2, Second: "b"},
	)
	if !prod.Equal(wantProd) {
		t.Fatalf("Product = %v, want %v", prod, wantProd)
	}
	if !sets.Product(nums, sets.New[string]()).IsEmpty() || !sets.Product(nilSet, sets.Of("a")).IsEmpty() {
		t.Fatalf("Product with empty/nil set should be empty")
	}
}

func TestOrderedHelpers(t *testing.T) {
	s := sets.Of(40, 10, 30, 20)
	var nilSet *sets.Set[int]

	if got := sets.Sorted(s); !slices.Equal(got, []int{10, 20, 30, 40}) {
		t.Fatalf("Sorted = %v", got)
	}
	if got := sets.Sorted(nilSet); len(got) != 0 {
		t.Fatalf("Sorted(nil) = %v", got)
	}

	if v, ok := sets.Min(s); !ok || v != 10 {
		t.Fatalf("Min = (%d, %v), want (10, true)", v, ok)
	}
	if v, ok := sets.Max(s); !ok || v != 40 {
		t.Fatalf("Max = (%d, %v), want (40, true)", v, ok)
	}
	if _, ok := sets.Min(nilSet); ok {
		t.Fatalf("Min(nil) should be false")
	}
	if _, ok := sets.Max(nilSet); ok {
		t.Fatalf("Max(nil) should be false")
	}
}

func TestJSON(t *testing.T) {
	t.Run("round trip", func(t *testing.T) {
		orig := sets.Of("go", "sets", "generic")
		data, err := json.Marshal(orig)
		if err != nil {
			t.Fatalf("Marshal failed: %v", err)
		}

		decoded := sets.Of("stale-element")
		if err := json.Unmarshal(data, decoded); err != nil {
			t.Fatalf("Unmarshal failed: %v", err)
		}
		if !decoded.Equal(orig) {
			t.Fatalf("decoded = %v, want %v", decoded, orig)
		}
	})

	t.Run("empty set marshals as empty JSON array", func(t *testing.T) {
		data, err := json.Marshal(sets.New[int]())
		if err != nil {
			t.Fatalf("Marshal empty failed: %v", err)
		}
		if string(data) != "[]" {
			t.Fatalf("empty Marshal = %s, want []", data)
		}
	})

	t.Run("deduplicates array on unmarshal", func(t *testing.T) {
		var s sets.Set[int]
		if err := json.Unmarshal([]byte(`[1, 2, 2, 3, 1]`), &s); err != nil {
			t.Fatalf("Unmarshal failed: %v", err)
		}
		if !s.Equal(sets.Of(1, 2, 3)) {
			t.Fatalf("decoded = %v", &s)
		}
	})

	t.Run("null clears set", func(t *testing.T) {
		s := sets.Of(1, 2)
		if err := json.Unmarshal([]byte(` null `), s); err != nil {
			t.Fatalf("Unmarshal null failed: %v", err)
		}
		if !s.IsEmpty() {
			t.Fatalf("expected empty set after null, got %v", s)
		}
	})

	t.Run("invalid JSON returns error", func(t *testing.T) {
		s := sets.Of(1, 2)
		if err := json.Unmarshal([]byte(`{"not":"an-array"}`), s); err == nil {
			t.Fatalf("expected error for object JSON")
		}
		// Existing contents remain untouched on error.
		if !s.Equal(sets.Of(1, 2)) {
			t.Fatalf("set mutated on failed Unmarshal: %v", s)
		}
	})

	t.Run("struct field round trip", func(t *testing.T) {
		type payload struct {
			Tags *sets.Set[string] `json:"tags"`
		}
		in := payload{Tags: sets.Of("v1", "beta")}
		raw, err := json.Marshal(in)
		if err != nil {
			t.Fatalf("Marshal struct failed: %v", err)
		}
		var out payload
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("Unmarshal struct failed: %v", err)
		}
		if !out.Tags.Equal(in.Tags) {
			t.Fatalf("struct tags = %v, want %v", out.Tags, in.Tags)
		}
	})

	t.Run("nil set marshals as null", func(t *testing.T) {
		var nilSet *sets.Set[int]
		data, err := json.Marshal(nilSet)
		if err != nil {
			t.Fatalf("Marshal nil failed: %v", err)
		}
		if string(data) != "null" {
			t.Fatalf("nil Marshal = %s, want null", data)
		}
	})

	t.Run("value Set struct field round trip", func(t *testing.T) {
		type payload struct {
			Tags sets.Set[string] `json:"tags"`
		}
		// Zero-value struct marshaled by value encodes empty set as [].
		emptyRaw, err := json.Marshal(payload{})
		if err != nil {
			t.Fatalf("Marshal empty value struct failed: %v", err)
		}
		if string(emptyRaw) != `{"tags":[]}` {
			t.Fatalf("empty value struct Marshal = %s, want {\"tags\":[]}", emptyRaw)
		}

		// Populated struct marshaled by value preserves elements.
		var in payload
		in.Tags.Add("v1", "beta")
		raw, err := json.Marshal(in)
		if err != nil {
			t.Fatalf("Marshal value struct failed: %v", err)
		}
		var out payload
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("Unmarshal value struct failed: %v", err)
		}
		if !out.Tags.Equal(&in.Tags) {
			t.Fatalf("value struct tags = %v, want %v", &out.Tags, &in.Tags)
		}
	})
}
