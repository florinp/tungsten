package table

import (
	"context"
	"fmt"
	"reflect"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/wire"
)

// Reorderable lets users with the Reorder ability put the records in
// order by dragging rows, with the table-reorder registry item. column is
// the integer field that orders the records, such as "sort_order".
// Reordering shows the rows by that column, without search, filters or
// grouping; a tab still applies, and each page is reordered on its own.
func (t *Table[T]) Reorderable(column string) *Table[T] {
	t.reorder = column

	return t
}

// ReorderColumn returns the field Reorderable named, or "".
func (t *Table[T]) ReorderColumn() string { return t.reorder }

// checkReorder reports an order column that isn't an integer field of T.
func (t *Table[T]) checkReorder(fields *data.FieldMap) error {
	if t.reorder == "" {
		return nil
	}
	field, ok := fields.Field(t.reorder)
	if !ok {
		return fmt.Errorf("table %q: the order column %q is not a field of %s", t.id, t.reorder, fields.Type())
	}
	kind := field.Type.Kind()
	if kind == reflect.Pointer {
		kind = field.Type.Elem().Kind()
	}
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return nil
	}

	return fmt.Errorf("table %q: the order column %q must be an integer field", t.id, t.reorder)
}

// parseReorder reads the "reorder" parameter. While reordering, the rows
// are in the order column's order, and the URL may not search, filter,
// sort or group them.
func (t *Table[T]) parseReorder(ctx context.Context, raw string, fields *data.FieldMap, state *wire.TableState, q *data.Query) error {
	if raw == "" {
		return nil
	}
	if t.reorder == "" || raw != "1" {
		return bad(ctx, "not-reorderable")
	}
	if state.Search != "" || len(state.SearchColumns) > 0 || len(q.Filters) > 0 || state.Sort != "" || state.Group != "" && state.Group != noGroup {
		return bad(ctx, "reorder-view")
	}
	field, _ := fields.Field(t.reorder)
	state.Reordering = true
	q.Sort = []data.Sort{{Column: field.Column}}
	q.Group = nil

	return nil
}
