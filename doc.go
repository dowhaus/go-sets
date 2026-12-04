// Package sets provides a generic, mutable set collection built for Go 1.27+.
//
// A [Set] stores unique comparable elements backed by a Go map. Mutations such
// as [Set.Add], [Set.Remove], [Set.DeleteFunc], [Set.Clear], and the *InPlace
// methods modify the receiver directly, while set algebra methods ([Set.Union],
// [Set.Intersection], [Set.Difference], [Set.SymmetricDifference]) and
// functional transforms return new sets without modifying their inputs.
//
// Type-changing transformations ([Set.Map], [Set.FilterMap], [Set.FlatMap],
// [Set.GroupBy]) are Go 1.27 generic methods directly on [Set].
//
// Like Go's built-in map, a [Set] is not safe for concurrent modification from
// multiple goroutines without external synchronization.
package sets
