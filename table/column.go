package table

import (
	"context"
	"strings"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Column is one table column. Columns are created through the table's
// methods, such as t.Text("title"), so their callbacks are typed by T.
type Column[T any] interface {
	// Name is the column's state key, such as "title".
	Name() string
	// Node renders the column's header for a table whose column IDs start
	// with parent.
	Node(parent string) wire.Node
	// Cell formats rec for the column. raw is rec encoded as JSON.
	Cell(ctx context.Context, rec T, raw map[string]any) wire.Cell
	common() *columnCommon[T]
}

// SearchOption changes how a column takes part in search.
type SearchOption func(s *searchMode)

type searchMode struct{ global, individual bool }

// Individually gives the column a search box of its own, under its header.
func Individually() SearchOption { return func(s *searchMode) { s.individual = true } }

// NotGlobal leaves the column out of the table's search box.
func NotGlobal() SearchOption { return func(s *searchMode) { s.global = false } }

// Alignments of a column's cells.
const (
	AlignStart  = wire.AlignStart
	AlignCenter = wire.AlignCenter
	AlignEnd    = wire.AlignEnd
)

// columnCommon holds what every column shares.
type columnCommon[T any] struct {
	name            string
	label           lang.Text
	sortable        bool
	search          searchMode
	toggleable      bool
	hiddenByDefault bool
	align           wire.Align
	width           string
	visibleFrom     string
	wrap            bool
	newTab          bool
	tooltip         func(rec T) string
	url             func(rec T) string
	// computed columns read their state from a callback, so they need not
	// be a field of T.
	computed bool
	// count is the relationship a Count column counts.
	count string
}

// ColumnBase holds the settings every column shares. S is the concrete
// column type, which each method returns so chains keep their type.
type ColumnBase[T, S any] struct {
	self S
	c    columnCommon[T]
}

func newColumnBase[T, S any](self S, name string) ColumnBase[T, S] {
	return ColumnBase[T, S]{self: self, c: columnCommon[T]{name: name}}
}

// Name returns the column's state key.
func (b *ColumnBase[T, S]) Name() string { return b.c.name }

func (b *ColumnBase[T, S]) common() *columnCommon[T] { return &b.c }

// Label sets the column's header. The default is the name in words.
func (b *ColumnBase[T, S]) Label(label lang.Text) S {
	b.c.label = label

	return b.self
}

// Sortable lets the user sort the table by the column.
func (b *ColumnBase[T, S]) Sortable() S {
	b.c.sortable = true

	return b.self
}

// Searchable includes the column in the table's search box. With
// table.Individually() it also gets a search box of its own; add
// table.NotGlobal() to leave it out of the table's.
func (b *ColumnBase[T, S]) Searchable(opts ...SearchOption) S {
	b.c.search = searchMode{global: true}
	for _, opt := range opts {
		opt(&b.c.search)
	}

	return b.self
}

// Toggleable lets the user hide and show the column. A column hidden by
// default starts hidden.
func (b *ColumnBase[T, S]) Toggleable(hiddenByDefault bool) S {
	b.c.toggleable = true
	b.c.hiddenByDefault = hiddenByDefault

	return b.self
}

// Alignment aligns the column's header and cells: table.AlignStart,
// table.AlignCenter or table.AlignEnd.
func (b *ColumnBase[T, S]) Alignment(a wire.Align) S {
	b.c.align = a

	return b.self
}

// Width sets the column's CSS width, such as "10rem".
func (b *ColumnBase[T, S]) Width(css string) S {
	b.c.width = css

	return b.self
}

// VisibleFrom hides the column on screens narrower than the breakpoint,
// such as "md".
func (b *ColumnBase[T, S]) VisibleFrom(breakpoint string) S {
	b.c.visibleFrom = breakpoint

	return b.self
}

// Wrap lets the cells' text wrap onto several lines.
func (b *ColumnBase[T, S]) Wrap() S {
	b.c.wrap = true

	return b.self
}

// Tooltip sets the text shown when the pointer rests on a cell.
func (b *ColumnBase[T, S]) Tooltip(fn func(rec T) string) S {
	b.c.tooltip = fn

	return b.self
}

// URL makes each cell a link to the URL fn returns, when it isn't empty.
func (b *ColumnBase[T, S]) URL(fn func(rec T) string) S {
	b.c.url = fn

	return b.self
}

// OpenURLInNewTab opens the cells' links in a new tab.
func (b *ColumnBase[T, S]) OpenURLInNewTab() S {
	b.c.newTab = true

	return b.self
}

func (c *columnCommon[T]) props() wire.ColumnProps {
	label := c.label
	if label == "" {
		label = lang.Text(schema.Headline(c.name))
	}
	var search wire.SearchMode
	switch {
	case c.search.global && c.search.individual:
		search = wire.SearchBoth
	case c.search.global:
		search = wire.SearchGlobal
	case c.search.individual:
		search = wire.SearchIndividual
	}

	return wire.ColumnProps{
		Name:            c.name,
		Label:           string(label),
		Sortable:        c.sortable,
		Searchable:      search,
		Toggleable:      c.toggleable,
		HiddenByDefault: c.hiddenByDefault,
		Align:           c.align,
		Width:           c.width,
		VisibleFrom:     c.visibleFrom,
		Wrap:            c.wrap,
		NewTab:          c.newTab,
	}
}

func (c *columnCommon[T]) id(parent string) string { return schema.ChildID(parent, c.name) }

// finish adds the settings every column shares to a cell.
func (c *columnCommon[T]) finish(rec T, cell wire.Cell) wire.Cell {
	if c.url != nil {
		cell.URL = c.url(rec)
	}
	if c.tooltip != nil {
		cell.Tooltip = c.tooltip(rec)
	}

	return cell
}

// value returns the column's raw state for a record. A path through a
// relationship that holds many records, such as "tags.name", gives the
// list of their values.
func (c *columnCommon[T]) value(raw map[string]any) any {
	return pluck(raw, strings.Split(c.name, "."))
}

func pluck(v any, parts []string) any {
	if len(parts) == 0 {
		return v
	}
	switch x := v.(type) {
	case map[string]any:
		return pluck(x[parts[0]], parts[1:])
	case []any:
		out := make([]any, 0, len(x))
		for _, item := range x {
			if value := pluck(item, parts); value != nil {
				out = append(out, value)
			}
		}
		return out
	}

	return nil
}
