// Package table holds server-driven tables: the browser shows rows the
// server has already sorted, paginated and formatted (ADR-006).
package table

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/wire"
)

// Table is a table over records of type T. Columns and actions are created
// through its methods, such as t.Text("title") and t.DeleteAction(), so
// their callbacks are typed by T.
type Table[T any] struct {
	action.Factory[T]
	id             string
	columns        []Column[T]
	defaultSort    string
	perPageOptions []int
	defaultPerPage int
	recordActions  []*action.RecordAction[T]
	emptyHeading   string
}

// New returns an empty table whose data travels as data.tables.<id>. The
// framework calls it before passing the table to a definition.
func New[T any](id string) *Table[T] {
	return &Table[T]{
		id:             id,
		perPageOptions: []int{10, 25, 50},
		defaultPerPage: 10,
		emptyHeading:   "No records found",
	}
}

// Column is one table column.
type Column[T any] interface {
	// Name is the column's state key, such as "title".
	Name() string
	// Node renders the column's header for the table whose ID is parent.
	Node(parent string) wire.Node
	// Cell formats rec for the column. raw is rec encoded as JSON.
	Cell(rec T, raw map[string]any) wire.Cell
	// IsSortable reports whether the user may sort by the column.
	IsSortable() bool
}

// Columns sets the table's columns.
func (t *Table[T]) Columns(cs ...Column[T]) *Table[T] {
	t.columns = cs

	return t
}

// DefaultSort sets the sort used when the URL names none, such as
// "-created_at" for newest first. The column need not be sortable.
func (t *Table[T]) DefaultSort(sort string) *Table[T] {
	t.defaultSort = sort

	return t
}

// PerPageOptions sets the page sizes the user may pick. The first is the
// default.
func (t *Table[T]) PerPageOptions(sizes ...int) *Table[T] {
	if len(sizes) > 0 {
		t.perPageOptions = sizes
		t.defaultPerPage = sizes[0]
	}

	return t
}

// RecordActions sets the actions shown on each row.
func (t *Table[T]) RecordActions(as ...*action.RecordAction[T]) *Table[T] {
	t.recordActions = as

	return t
}

// EmptyHeading sets the text shown when there are no rows.
func (t *Table[T]) EmptyHeading(text string) *Table[T] {
	t.emptyHeading = text

	return t
}

// ID returns the table's ID.
func (t *Table[T]) ID() string { return t.id }

// NodeID returns the ID of the table's node, such as "table.main".
func (t *Table[T]) NodeID() string { return "table." + t.id }

// Check reports columns that the record type does not have.
func (t *Table[T]) Check(fields *data.FieldMap) error {
	var errs []error
	seen := map[string]bool{}
	for _, c := range t.columns {
		name := c.Name()
		if seen[name] {
			errs = append(errs, fmt.Errorf("table %q has two columns named %q", t.id, name))
		}
		seen[name] = true
		if _, ok := fields.Field(name); !ok && !strings.Contains(name, ".") {
			errs = append(errs, fmt.Errorf("table %q: %s has no field with JSON name %q", t.id, fields.Type(), name))
		}
	}
	if sort := strings.TrimPrefix(t.defaultSort, "-"); sort != "" {
		if _, ok := fields.Field(sort); !ok {
			errs = append(errs, fmt.Errorf("table %q: default sort %q is not a field of %s", t.id, sort, fields.Type()))
		}
	}

	return errors.Join(errs...)
}

// ErrBadQuery is returned for a table query that names a column the table
// does not allow, which answers 400 Bad Request.
type ErrBadQuery struct{ Message string }

func (e *ErrBadQuery) Error() string   { return e.Message }
func (e *ErrBadQuery) StatusCode() int { return http.StatusBadRequest }

// Query reads the table's state from a URL query: sort, page and per_page.
// A sort column must be a sortable column of the table, so no other name
// ever reaches the database.
func (t *Table[T]) Query(values url.Values, fields *data.FieldMap) (data.Query, wire.TableState, error) {
	state := wire.TableState{Sort: values.Get("sort"), Page: 1, PerPage: t.defaultPerPage}

	if page, err := strconv.Atoi(values.Get("page")); err == nil && page > 0 {
		state.Page = page
	}
	if perPage, err := strconv.Atoi(values.Get("per_page")); err == nil && slices.Contains(t.perPageOptions, perPage) {
		state.PerPage = perPage
	}

	q := data.Query{Page: state.Page, PerPage: state.PerPage}
	sort, fromURL := state.Sort, true
	if sort == "" {
		sort, fromURL = t.defaultSort, false
	}
	if sort == "" {
		return q, state, nil
	}

	name, desc := strings.TrimPrefix(sort, "-"), strings.HasPrefix(sort, "-")
	if fromURL && !t.sortable(name) {
		return q, state, &ErrBadQuery{Message: fmt.Sprintf("The table can't be sorted by %q.", name)}
	}
	field, ok := fields.Field(name)
	if !ok {
		return q, state, &ErrBadQuery{Message: fmt.Sprintf("The table can't be sorted by %q.", name)}
	}
	q.Sort = []data.Sort{{Column: field.Column, Desc: desc}}

	return q, state, nil
}

// Node renders the table's structure: its columns and its row actions.
func (t *Table[T]) Node() wire.Node {
	id := t.NodeID()
	columns := make([]wire.Node, len(t.columns))
	for i, c := range t.columns {
		columns[i] = c.Node(id + ".column")
	}
	actions := make([]wire.Node, len(t.recordActions))
	for i, a := range t.recordActions {
		actions[i] = a.Node(id + ".record")
	}

	return wire.Node{
		ID:   id,
		Type: "table",
		Props: wire.TableProps{
			TableID:        t.id,
			PerPageOptions: t.perPageOptions,
			EmptyHeading:   t.emptyHeading,
		},
		Children: columns,
		Slots:    map[string][]wire.Node{"recordActions": actions},
	}
}

// Rows formats a page of records as the table's data prop.
func (t *Table[T]) Rows(ctx context.Context, env action.Env[T], key func(T) string, page data.Page[T], state wire.TableState) (wire.TableData, error) {
	rows := make([]wire.Row, 0, len(page.Items))
	for _, rec := range page.Items {
		raw, err := encode(rec)
		if err != nil {
			return wire.TableData{}, err
		}
		row := wire.Row{Key: key(rec), Cells: map[string]wire.Cell{}, Actions: map[string]wire.RowAction{}}
		for _, c := range t.columns {
			row.Cells[c.Name()] = c.Cell(rec, raw)
		}
		for _, a := range t.recordActions {
			if state, ok := a.Row(ctx, env, rec); ok {
				row.Actions[a.Name()] = state
			}
		}
		rows = append(rows, row)
	}

	meta := wire.TableMeta{Page: page.Page, PerPage: page.PerPage, Total: page.Total}
	if page.PerPage > 0 {
		meta.LastPage = max(1, (page.Total+page.PerPage-1)/page.PerPage)
	}
	if len(rows) > 0 {
		meta.From = (page.Page-1)*page.PerPage + 1
		meta.To = meta.From + len(rows) - 1
	}

	return wire.TableData{Rows: rows, Meta: meta, State: state}, nil
}

// RecordAction returns the record action whose node ID is id, such as
// "table.main.record.delete".
func (t *Table[T]) RecordAction(id string) (*action.RecordAction[T], bool) {
	name, ok := strings.CutPrefix(id, t.NodeID()+".record.")
	if !ok {
		return nil, false
	}
	for _, a := range t.recordActions {
		if a.Name() == name {
			return a, true
		}
	}

	return nil, false
}

func (t *Table[T]) sortable(name string) bool {
	return slices.ContainsFunc(t.columns, func(c Column[T]) bool { return c.Name() == name && c.IsSortable() })
}

func encode(rec any) (map[string]any, error) {
	encoded, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	err = json.Unmarshal(encoded, &raw)

	return raw, err
}
