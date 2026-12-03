package sets

import (
	"bytes"
	"encoding/json"
)

// MarshalJSON encodes s as a JSON array. An empty set encodes as [].
func (s *Set[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.Slice())
}

// UnmarshalJSON decodes a JSON array into s, replacing any existing elements.
// A JSON null clears s.
func (s *Set[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		s.Clear()
		return nil
	}
	var elems []T
	if err := json.Unmarshal(data, &elems); err != nil {
		return err
	}
	s.items = make(map[T]struct{}, len(elems))
	for _, elem := range elems {
		s.items[elem] = struct{}{}
	}
	return nil
}
