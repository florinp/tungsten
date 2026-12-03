package table

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Text returns a column showing the field name as text.
func (t *Table[T]) Text(name string) *TextColumn[T] {
	return &TextColumn[T]{name: name}
}

// TextColumn shows a value as text.
type TextColumn[T any] struct {
	name     string
	label    string
	sortable bool
	format   func(rec T) string
}

// Label sets the column's header. The default is the name in words.
func (c *TextColumn[T]) Label(label string) *TextColumn[T] {
	c.label = label

	return c
}

// Sortable lets the user sort the table by the column.
func (c *TextColumn[T]) Sortable() *TextColumn[T] {
	c.sortable = true

	return c
}

// FormatUsing sets the text shown for each record.
func (c *TextColumn[T]) FormatUsing(fn func(rec T) string) *TextColumn[T] {
	c.format = fn

	return c
}

// Name returns the column's state key.
func (c *TextColumn[T]) Name() string { return c.name }

// IsSortable reports whether the user may sort by the column.
func (c *TextColumn[T]) IsSortable() bool { return c.sortable }

// Node renders the column's header.
func (c *TextColumn[T]) Node(parent string) wire.Node {
	label := c.label
	if label == "" {
		label = schema.Headline(c.name)
	}

	return wire.Node{
		ID:    schema.ChildID(parent, c.name),
		Type:  "column.text",
		Props: wire.TextColumnProps{Name: c.name, Label: label, Sortable: c.sortable},
	}
}

// Cell formats rec for the column.
func (c *TextColumn[T]) Cell(rec T, raw map[string]any) wire.Cell {
	if c.format != nil {
		return wire.Cell{Text: c.format(rec)}
	}
	value, _ := schema.State(raw).Path(c.name)

	return wire.Cell{Text: text(value)}
}

func text(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "Yes"
		}
		return "No"
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = text(item)
		}
		return strings.Join(parts, ", ")
	}

	return fmt.Sprint(value)
}
