package data

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Group orders a query's records by one column before its sort, so the
// records that share a value come together, as a grouped table shows them.
// Column is the record's own column, unless Relation names a belongs_to
// relationship whose column it is.
type Group struct {
	Column   string
	Relation string
	Desc     bool
}

// AggregateFunc is an SQL aggregate function.
type AggregateFunc string

const (
	Sum   AggregateFunc = "sum"
	Avg   AggregateFunc = "avg"
	Min   AggregateFunc = "min"
	Max   AggregateFunc = "max"
	Count AggregateFunc = "count"
)

// Aggregate is one summary of a column: its sum, average, lowest or
// highest value, or the number of records where it has one. Column is a
// column of the record's table, as in Sort.
type Aggregate struct {
	Func   AggregateFunc
	Column string
}

// Summarizer is implemented by a custom Source whose tables show
// summaries (subsystems/tables.md). A table with summaries over a source
// without it fails the startup check.
type Summarizer interface {
	// Summarize computes aggs over the records q matches, ignoring its
	// paging and sort, or, when keys is not nil, over those of them with
	// these keys. It returns one value per aggregate: a number, a time,
	// or nil when no record has a value.
	Summarize(ctx context.Context, q Query, keys []string, aggs []Aggregate) ([]any, error)
}

// Reorderer is implemented by a custom Source whose table is reorderable.
// A reorderable table over a source without it fails the startup check.
type Reorderer interface {
	// Reorder puts the records with keys, all matching q, in that order
	// by column, as Models.Reorder does, in one transaction.
	Reorder(ctx context.Context, q Query, column string, keys []string) error
}

// Summarize computes aggs over the records query matches, one SQL query
// each. Its paging and order are ignored.
func (m *Models[T]) Summarize(ctx context.Context, query *model.Builder[T], aggs []Aggregate) ([]any, error) {
	out := make([]any, len(aggs))
	for i, a := range aggs {
		var value any
		var err error
		switch a.Func {
		case Sum:
			var v *float64
			v, err = query.Sum[*float64](ctx, a.Column)
			value = number(v)
		case Avg:
			var v *float64
			v, err = query.Avg[*float64](ctx, a.Column)
			value = number(v)
		case Min:
			value, err = query.Min[any](ctx, a.Column)
		case Max:
			value, err = query.Max[any](ctx, a.Column)
		case Count:
			var n int
			n, err = query.WhereNotNull(a.Column).Count(ctx)
			value = float64(n)
		default:
			err = fmt.Errorf("data: unknown aggregate %q", a.Func)
		}
		if err != nil {
			return nil, err
		}
		out[i] = scalar(value)
	}

	return out, nil
}

func number(v *float64) any {
	if v == nil {
		return nil
	}

	return *v
}

// scalar turns a value a driver scanned into a number, a string or nil.
func scalar(v any) any {
	switch x := v.(type) {
	case int64:
		return float64(x)
	case int:
		return float64(x)
	case []byte:
		return string(x)
	}

	return v
}

// Reorder puts the records of query with keys in that order by column, an
// integer column, in one transaction. The records keep the positions they
// had between them, shuffled into the new order, so reordering one page,
// or the records of one tab, leaves every other record where it was. When
// those positions are not distinct, the records are numbered from the
// lowest. A key that query doesn't match fails with db.NotFoundError, and
// nothing changes.
func (m *Models[T]) Reorder(ctx context.Context, query *model.Builder[T], column string, keys []string) error {
	field, ok := m.fields.ColumnField(column)
	if !ok {
		return fmt.Errorf("data: %s has no column %q", m.fields.Type(), column)
	}
	values := m.parseKeys(keys)
	if len(values) != len(keys) {
		return &db.NotFoundError{}
	}
	keyColumn := m.fields.key.Column

	return db.Transaction(ctx, func(ctx context.Context) error {
		recs, err := query.WhereIn(keyColumn, values).LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if len(recs) != len(keys) {
			return &db.NotFoundError{}
		}
		positions := make([]int64, 0, len(recs))
		valid := true
		for _, rec := range recs {
			v := reflect.ValueOf(rec).FieldByIndex(field.Index)
			if v.Kind() == reflect.Pointer {
				if v.IsNil() {
					valid = false
					continue
				}
				v = v.Elem()
			}
			if !v.CanInt() {
				return fmt.Errorf("data: the order column %q of %s is not an integer", column, m.fields.Type())
			}
			positions = append(positions, v.Int())
		}
		slices.Sort(positions)
		if !valid || len(slices.Compact(slices.Clone(positions))) != len(keys) {
			start := int64(1)
			if len(positions) > 0 {
				start = positions[0]
			}
			positions = positions[:0]
			for i := range keys {
				positions = append(positions, start+int64(i))
			}
		}
		for i, value := range values {
			if _, err := query.WhereEq(keyColumn, value).Update(ctx, db.Values{column: positions[i]}); err != nil {
				return err
			}
		}
		return nil
	})
}

// summarize computes aggs over rows in memory, for SliceSource.
func summarize(rows []map[string]any, aggs []Aggregate) []any {
	out := make([]any, len(aggs))
	for i, a := range aggs {
		var values []any
		for _, raw := range rows {
			if v, ok := raw[a.Column]; ok && v != nil {
				values = append(values, v)
			}
		}
		switch a.Func {
		case Count:
			out[i] = float64(len(values))
		case Sum, Avg:
			var total float64
			n := 0
			for _, v := range values {
				if f, ok := v.(float64); ok {
					total += f
					n++
				}
			}
			switch {
			case a.Func == Sum:
				out[i] = total
			case n > 0:
				out[i] = total / float64(n)
			}
		case Min, Max:
			if len(values) == 0 {
				continue
			}
			best := values[0]
			for _, v := range values[1:] {
				c := compareValues(v, best)
				if a.Func == Min && c < 0 || a.Func == Max && c > 0 {
					best = v
				}
			}
			out[i] = best
		}
	}

	return out
}

// Summarize computes aggs over the records q matches, or the ones of them
// with keys, in memory.
func (s *SliceSource[T]) Summarize(_ context.Context, q Query, keys []string, aggs []Aggregate) ([]any, error) {
	for _, a := range aggs {
		if !slices.Contains(s.summaries, a.Column) {
			return nil, fmt.Errorf("data: the slice source can't summarize %q", a.Column)
		}
	}
	s.mu.Lock()
	items := slices.Clone(s.items)
	s.mu.Unlock()

	var rows []map[string]any
	for _, rec := range items {
		raw, err := encodeRecord(rec)
		if err != nil {
			return nil, err
		}
		if !s.matches(rec, raw, q) || keys != nil && !slices.Contains(keys, s.key(rec)) {
			continue
		}
		rows = append(rows, raw)
	}

	return summarize(rows, aggs), nil
}

// Summarizable lets tables summarize the state keys names.
func (s *SliceSource[T]) Summarizable(names ...string) *SliceSource[T] {
	s.summaries = append(s.summaries, names...)

	return s
}

// Groupable lets tables group by the state keys names.
func (s *SliceSource[T]) Groupable(names ...string) *SliceSource[T] {
	s.groups = append(s.groups, names...)

	return s
}

// groupFirst orders by q's group before its sorts.
func groupFirst(q Query) []Sort {
	if q.Group == nil {
		return q.Sort
	}

	return append([]Sort{{Column: q.Group.Column, Relation: q.Group.Relation, Desc: q.Group.Desc}}, q.Sort...)
}
