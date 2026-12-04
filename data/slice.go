package data

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/db"
)

// Capabilities is implemented by a custom Source that supports only some
// sorts, searches, filters and tabs. A table over the source that declares
// more fails the startup check (S7). A Source without it is trusted to
// support whatever its tables declare.
type Capabilities interface {
	Capabilities() Supports
}

// Supports lists what a source can do with a Query, by name: the state
// keys it sorts by, searches in, groups by and summarizes, the filter
// names and the tab IDs it understands. Summaries also need the source to
// implement Summarizer.
type Supports struct {
	Sorts     []string
	Searches  []string
	Filters   []string
	Scopes    []string
	Groups    []string
	Summaries []string
}

// Missing returns, for each kind, the names need has that s lacks, as
// "sort title", "filter status" and so on.
func (s Supports) Missing(need Supports) []string {
	var out []string
	add := func(kind string, needed, have []string) {
		for _, name := range needed {
			if !slices.Contains(have, name) {
				out = append(out, kind+" "+name)
			}
		}
	}
	add("sort", need.Sorts, s.Sorts)
	add("search", need.Searches, s.Searches)
	add("filter", need.Filters, s.Filters)
	add("tab", need.Scopes, s.Scopes)
	add("group", need.Groups, s.Groups)
	add("summary of", need.Summaries, s.Summaries)

	return out
}

// SliceSource is a Source over records held in memory, for tests, small
// static lists and prototypes. It is safe for concurrent use. Records are
// compared by their JSON encoding, so sorts and searches use state keys,
// as tables do.
type SliceSource[T any] struct {
	mu        sync.Mutex
	items     []T
	key       func(T) string
	newKey    func(rec *T, items []T)
	sorts     []string
	searches  []string
	groups    []string
	summaries []string
	filters   map[string]func(rec T, state any) bool
	scopes    map[string]func(rec T) bool
}

// Slice returns a source over items, whose keys key returns.
func Slice[T any](items []T, key func(T) string) *SliceSource[T] {
	return &SliceSource[T]{items: slices.Clone(items), key: key, filters: map[string]func(T, any) bool{}, scopes: map[string]func(T) bool{}}
}

// Sortable lets tables sort by the state keys names.
func (s *SliceSource[T]) Sortable(names ...string) *SliceSource[T] {
	s.sorts = append(s.sorts, names...)

	return s
}

// Searchable lets tables search the state keys names. A search matches a
// record when every word of it is in one of them, ignoring case.
func (s *SliceSource[T]) Searchable(names ...string) *SliceSource[T] {
	s.searches = append(s.searches, names...)

	return s
}

// Filter handles the table filter name: match reports whether a record
// passes the filter's decoded state.
func (s *SliceSource[T]) Filter(name string, match func(rec T, state any) bool) *SliceSource[T] {
	s.filters[name] = match

	return s
}

// Scope handles the table tab id: match reports whether a record is in it.
func (s *SliceSource[T]) Scope(id string, match func(rec T) bool) *SliceSource[T] {
	s.scopes[id] = match

	return s
}

// NewKey sets how a created record gets its key, given the records so
// far, such as the highest ID plus one. Without it, Create keeps the key
// the record has.
func (s *SliceSource[T]) NewKey(fn func(rec *T, items []T)) *SliceSource[T] {
	s.newKey = fn

	return s
}

// Capabilities lists what the source was given.
func (s *SliceSource[T]) Capabilities() Supports {
	return Supports{
		Sorts:     slices.Clone(s.sorts),
		Searches:  slices.Clone(s.searches),
		Filters:   slices.Sorted(maps.Keys(s.filters)),
		Scopes:    slices.Sorted(maps.Keys(s.scopes)),
		Groups:    slices.Clone(s.groups),
		Summaries: slices.Clone(s.summaries),
	}
}

// All returns a copy of the records.
func (s *SliceSource[T]) All() []T {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.items)
}

// List returns one page of the records q matches.
func (s *SliceSource[T]) List(_ context.Context, q Query) (Page[T], error) {
	s.mu.Lock()
	items := slices.Clone(s.items)
	s.mu.Unlock()

	type row struct {
		rec T
		raw map[string]any
	}
	rows := make([]row, 0, len(items))
	for _, rec := range items {
		raw, err := encodeRecord(rec)
		if err != nil {
			return Page[T]{}, err
		}
		if !s.matches(rec, raw, q) {
			continue
		}
		rows = append(rows, row{rec, raw})
	}
	for i, sort := range slices.Backward(groupFirst(q)) {
		if !slices.Contains(s.sorts, sort.Column) && !(i == 0 && q.Group != nil && slices.Contains(s.groups, sort.Column)) {
			return Page[T]{}, fmt.Errorf("data: the slice source can't sort by %q", sort.Column)
		}
		slices.SortStableFunc(rows, func(a, b row) int {
			c := compareValues(a.raw[sort.Column], b.raw[sort.Column])
			if sort.Desc {
				return -c
			}
			return c
		})
	}

	per := cmp.Or(q.PerPage, 10)
	number := max(q.Page, 1)
	start := min((number-1)*per, len(rows))
	end := min(start+per, len(rows))
	page := Page[T]{Total: len(rows), Page: number, PerPage: per, HasMore: end < len(rows)}
	if q.Simple {
		page.Total = -1
	}
	for _, r := range rows[start:end] {
		page.Items = append(page.Items, r.rec)
	}

	return page, nil
}

func (s *SliceSource[T]) matches(rec T, raw map[string]any, q Query) bool {
	for _, id := range q.Scopes {
		if match, ok := s.scopes[id]; ok && !match(rec) {
			return false
		}
	}
	for name, state := range q.Filters {
		if match, ok := s.filters[name]; ok && !match(rec, state) {
			return false
		}
	}
	for column, term := range q.Columns {
		if !contains(raw[column], term) {
			return false
		}
	}
	for word := range strings.FieldsSeq(q.Search) {
		found := false
		for _, column := range s.searches {
			if contains(raw[column], word) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// Find returns the record with key.
func (s *SliceSource[T]) Find(_ context.Context, key string) (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, rec := range s.items {
		if s.key(rec) == key {
			return rec, nil
		}
	}
	var zero T

	return zero, &db.NotFoundError{}
}

// Create adds rec, giving it a key first when NewKey is set.
func (s *SliceSource[T]) Create(_ context.Context, rec *T) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.newKey != nil {
		s.newKey(rec, s.items)
	}
	for _, other := range s.items {
		if s.key(other) == s.key(*rec) {
			return fmt.Errorf("data: a record with the key %q exists", s.key(*rec))
		}
	}
	s.items = append(s.items, *rec)

	return nil
}

// Update replaces the record with rec's key by rec.
func (s *SliceSource[T]) Update(_ context.Context, rec *T, _ Values) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, other := range s.items {
		if s.key(other) == s.key(*rec) {
			s.items[i] = *rec
			return nil
		}
	}

	return &db.NotFoundError{}
}

// Delete removes the record with rec's key.
func (s *SliceSource[T]) Delete(_ context.Context, rec *T) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	n := len(s.items)
	s.items = slices.DeleteFunc(s.items, func(other T) bool { return s.key(other) == s.key(*rec) })
	if len(s.items) == n {
		return &db.NotFoundError{}
	}

	return nil
}

// Key returns rec's key.
func (s *SliceSource[T]) Key(rec T) string { return s.key(rec) }

func encodeRecord(rec any) (map[string]any, error) {
	encoded, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	err = json.Unmarshal(encoded, &raw)

	return raw, err
}

func contains(value any, term string) bool {
	return strings.Contains(strings.ToLower(fmt.Sprint(value)), strings.ToLower(term))
}

// compareValues orders JSON values: numbers by value, everything else by
// its text, with nulls first.
func compareValues(a, b any) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	if x, ok := a.(float64); ok {
		if y, ok := b.(float64); ok {
			return cmp.Compare(x, y)
		}
	}

	return strings.Compare(fmt.Sprint(a), fmt.Sprint(b))
}
