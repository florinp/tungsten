package table

import (
	"context"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/internal/format"
	"github.com/florinp/tungsten/richtext"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// Text returns a column showing the field name as text.
func (t *Table[T]) Text(name string) *TextColumn[T] {
	c := &TextColumn[T]{kind: "column.text"}
	c.ColumnBase = newColumnBase[T](c, name)

	return c
}

// Count returns a column showing the number of records in the
// relationship named relation, such as "comments". The record type needs a
// field that model:"count" fills, such as
// CommentsCount *int `json:"comments_count,omitzero" model:"count"`; the
// column is named after that field's JSON name. It is sortable by the
// count with Sortable.
func (t *Table[T]) Count(relation string) *TextColumn[T] {
	c := t.Text(relation + "_count")
	c.c.count = relation
	if fields, err := data.NewFieldMap[T](); err == nil {
		if r, ok := fields.Relation(relation); ok && r.Count != "" {
			c.c.name = r.Count
		}
	}

	return c.Alignment(AlignEnd)
}

// Badge returns a column showing the field name as a badge, coloured by
// Color.
func (t *Table[T]) Badge(name string) *TextColumn[T] {
	return t.Text(name).badge()
}

// DateTime returns a column showing a time field, such as "Dec 3, 2026
// 14:30". Date, Time, DateTimeFormat and Since change the format.
func (t *Table[T]) DateTime(name string) *TextColumn[T] {
	return t.Text(name).DateTimeFormat("Jan 2, 2006 15:04")
}

// TextColumn shows a value as text, or as a badge.
type TextColumn[T any] struct {
	ColumnBase[T, *TextColumn[T]]
	kind        string
	format      func(rec T) string
	description func(rec T) string
	color       func(rec T) theme.Color
	icon        func(rec T) icon.Icon
	limit       int
	layout      string
	since       bool
	// markup is "markdown" or "html" when the value is shown as sanitized
	// HTML.
	markup string
}

func (c *TextColumn[T]) badge() *TextColumn[T] {
	c.kind = "column.badge"

	return c
}

// FormatUsing sets the text shown for each record. A column whose name is
// not a field of T needs it.
func (c *TextColumn[T]) FormatUsing(fn func(rec T) string) *TextColumn[T] {
	c.format = fn
	c.c.computed = true

	return c
}

// Description sets a line of smaller text shown under each cell's text.
func (c *TextColumn[T]) Description(fn func(rec T) string) *TextColumn[T] {
	c.description = fn

	return c
}

// Color sets each cell's colour, such as theme.Success.
func (c *TextColumn[T]) Color(fn func(rec T) theme.Color) *TextColumn[T] {
	c.color = fn

	return c
}

// IconUsing sets an icon shown before each cell's text.
func (c *TextColumn[T]) IconUsing(fn func(rec T) icon.Icon) *TextColumn[T] {
	c.icon = fn

	return c
}

// Limit cuts text longer than chars characters, ending it with "…". The
// full text shows as the cell's tooltip.
func (c *TextColumn[T]) Limit(chars int) *TextColumn[T] {
	c.limit = chars

	return c
}

// Markdown renders the value as Markdown, to HTML sanitized on the server
// (richtext.Markdown). With Limit, the text is cut and shown without
// formatting.
func (c *TextColumn[T]) Markdown() *TextColumn[T] {
	c.markup = "markdown"

	return c
}

// HTML shows the value as HTML, such as a rich editor's, sanitized on the
// server with the rich editor's allowlist (richtext.Sanitize). With Limit,
// the text is cut and shown without formatting.
func (c *TextColumn[T]) HTML() *TextColumn[T] {
	c.markup = "html"

	return c
}

// DateTimeFormat formats a time value with a Go layout, such as
// "2006-01-02". Times are shown in UTC.
func (c *TextColumn[T]) DateTimeFormat(layout string) *TextColumn[T] {
	c.layout = layout

	return c
}

// dayLayout shows a date, in cells and filter indicators.
const dayLayout = "Jan 2, 2006"

// Date formats a time value as a date, such as "Dec 3, 2026".
func (c *TextColumn[T]) Date() *TextColumn[T] { return c.DateTimeFormat(dayLayout) }

// Time formats a time value as a time of day, such as "14:30".
func (c *TextColumn[T]) Time() *TextColumn[T] { return c.DateTimeFormat("15:04") }

// Since shows a time value relative to now, such as "3 days ago", with the
// time itself as the tooltip.
func (c *TextColumn[T]) Since() *TextColumn[T] {
	if c.layout == "" {
		c.layout = "Jan 2, 2006 15:04"
	}
	c.since = true

	return c
}

// Node renders the column's header.
func (c *TextColumn[T]) Node(parent string) wire.Node {
	return wire.Node{ID: c.c.id(parent), Type: c.kind, Props: wire.TextColumnProps{ColumnProps: c.c.props()}}
}

// Cell formats rec for the column.
func (c *TextColumn[T]) Cell(ctx context.Context, rec T, raw map[string]any) wire.Cell {
	var cell wire.Cell
	switch value := c.c.value(raw); {
	case c.format != nil:
		cell.Text = c.format(rec)
	case c.layout != "":
		cell = c.timeCell(ctx, value)
	default:
		cell.Text = text(ctx, value)
		if list, ok := value.([]any); ok && c.kind == "column.badge" {
			for _, item := range list {
				cell.Items = append(cell.Items, text(ctx, item))
			}
		}
	}
	switch c.markup {
	case "markdown":
		cell.HTML = richtext.Markdown(cell.Text)
	case "html":
		cell.HTML = richtext.Sanitize(cell.Text)
	}
	if cell.HTML != "" {
		cell.Text = richtext.Text(cell.HTML)
	}
	if c.limit > 0 && utf8.RuneCountInString(cell.Text) > c.limit {
		cell.Tooltip = cell.Text
		cell.Text = strings.TrimSpace(string([]rune(cell.Text)[:c.limit])) + "…"
		cell.HTML = ""
	}
	if c.description != nil {
		cell.Description = c.description(rec)
	}
	if c.color != nil {
		cell.Color = string(c.color(rec))
	}
	if c.icon != nil {
		cell.Icon = string(c.icon(rec))
	}

	return c.c.finish(rec, cell)
}

func (c *TextColumn[T]) timeCell(ctx context.Context, value any) wire.Cell {
	at, ok := parseTime(value)
	if !ok {
		return wire.Cell{Text: text(ctx, value)}
	}
	formatted := at.UTC().Format(c.layout)
	if c.since {
		return wire.Cell{Text: since(ctx, at, date.Now(ctx)), Tooltip: formatted}
	}

	return wire.Cell{Text: formatted}
}

// The table formats values as infolist entries do.
var (
	text      = format.Text
	since     = format.Since
	parseTime = format.ParseTime
	pluck     = format.Pluck
)
