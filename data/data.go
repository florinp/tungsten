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
	// Update writes the changed columns of rec. A resource with its own
	// source passes rec with the new values already set, so the source may
	// write the whole record instead.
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
	// Simple skips counting the records: the page only knows whether
	// another page follows.
	Simple bool
	Sort   []Sort
	// Search is the global search term, and Columns the per-column search
	// terms by state key.
	Search  string
	Columns map[string]string
	// Filters holds the active filters' decoded states by filter name.
	Filters map[string]any
	// Scopes holds the active tab's ID, if the table has tabs.
	Scopes []string
	// Group, when set, orders the records by the grouped column before
	// Sort, so each group's records come together.
	Group *Group
}

// Sort orders by one column. Column is the record's own column, unless
// Relation is set: then it is a column of the belongs_to related model
// Relation names, or, with Count, the order is by the number of related
// rows.
type Sort struct {
	Column   string
	Desc     bool
	Relation string
	Count    bool
}

// Page is one page of records.
type Page[T any] struct {
	Items []T
	// Total is the number of matching records, or -1 for a simple page.
	Total   int
	Page    int
	PerPage int
	HasMore bool
}
