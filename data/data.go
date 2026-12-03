// Package data is where a resource's records come from (ADR-006).
package data

import (
	"context"
)

// Source lists, finds and writes records of type T. Models[T] is the
// default; anything else that implements Source works too.
type Source[T any] interface {
	List(ctx context.Context, q Query) (Page[T], error)
	// Find returns the record with key, or an error that satisfies
	// db.IsNotFound when there is none.
	Find(ctx context.Context, key string) (T, error)
	Create(ctx context.Context, rec *T) error
	// Update writes the changed columns of rec.
	Update(ctx context.Context, rec *T, changed Values) error
	Delete(ctx context.Context, rec *T) error
	// Key returns rec's key as text, as it appears in URLs.
	Key(rec T) string
}

// Values maps database columns to the values to write.
type Values map[string]any

// Query is a table request after validation: every column in it has been
// checked against the table's declared columns.
type Query struct {
	Page    int
	PerPage int
	Sort    []Sort
}

// Sort orders by one column.
type Sort struct {
	Column string
	Desc   bool
}

// Page is one page of records.
type Page[T any] struct {
	Items   []T
	Total   int
	Page    int
	PerPage int
}
