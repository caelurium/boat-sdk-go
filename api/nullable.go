// Package api contains wire models and parameters for the Boat v1 API.
// Optional request fields use pointers; new(false) sends an explicit false.
// Nullable fields also support sending JSON null separately from omission.
package api

import (
	"bytes"
	"encoding/json"
)

// Nullable represents an omitted, explicitly null, or populated request field.
// Its zero value is omitted by omitzero.
type Nullable[T any] struct {
	set   bool
	value *T
}

func Null[T any]() Nullable[T]                     { return Nullable[T]{set: true} }
func Value[T any](v T) Nullable[T]                 { return Nullable[T]{set: true, value: &v} }
func (n Nullable[T]) IsZero() bool                 { return !n.set }
func (n Nullable[T]) Get() *T                      { return n.value }
func (n Nullable[T]) MarshalJSON() ([]byte, error) { return json.Marshal(n.value) }
func (n *Nullable[T]) UnmarshalJSON(b []byte) error {
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		*n = Null[T]()
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*n = Value(v)
	return nil
}
