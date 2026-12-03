package table

import (
	"context"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// Icon returns a column showing an icon for each value of the field name,
// chosen with Icons or IconUsing.
func (t *Table[T]) Icon(name string) *IconColumn[T] {
	c := &IconColumn[T]{kind: "column.icon", size: "md"}
	c.ColumnBase = newColumnBase[T](c, name)

	return c
}

// Boolean returns a column showing a green check for a true value and a red
// cross for a false one.
func (t *Table[T]) Boolean(name string) *IconColumn[T] {
	c := t.Icon(name)
	c.kind = "column.boolean"
	c.boolean = true

	return c
}

// IconColumn shows an icon per cell.
type IconColumn[T any] struct {
	ColumnBase[T, *IconColumn[T]]
	kind    string
	boolean bool
	size    string
	icons   map[string]icon.Icon
	colors  map[string]theme.Color
	iconFn  func(rec T) icon.Icon
	colorFn func(rec T) theme.Color
}

// Icons maps the field's values, as text, to icons.
func (c *IconColumn[T]) Icons(icons map[string]icon.Icon) *IconColumn[T] {
	c.icons = icons

	return c
}

// Colors maps the field's values, as text, to colours.
func (c *IconColumn[T]) Colors(colors map[string]theme.Color) *IconColumn[T] {
	c.colors = colors

	return c
}

// IconUsing sets each cell's icon. A column whose name is not a field of T
// needs it.
func (c *IconColumn[T]) IconUsing(fn func(rec T) icon.Icon) *IconColumn[T] {
	c.iconFn = fn
	c.c.computed = true

	return c
}

// Color sets each cell's colour.
func (c *IconColumn[T]) Color(fn func(rec T) theme.Color) *IconColumn[T] {
	c.colorFn = fn

	return c
}

// Size sets the icons' size: "sm", "md" (the default) or "lg".
func (c *IconColumn[T]) Size(size string) *IconColumn[T] {
	c.size = size

	return c
}

// Node renders the column's header.
func (c *IconColumn[T]) Node(parent string) wire.Node {
	return wire.Node{ID: c.c.id(parent), Type: c.kind, Props: wire.IconColumnProps{ColumnProps: c.c.props(), Size: c.size}}
}

// Cell formats rec for the column. Its text names the value for screen
// readers.
func (c *IconColumn[T]) Cell(ctx context.Context, rec T, raw map[string]any) wire.Cell {
	value := c.c.value(raw)
	cell := wire.Cell{Text: text(ctx, value)}
	// Icons and Colors are keyed by the value's English text, whatever the
	// locale, so a map with "Yes" works in every language.
	key := text(context.Background(), value)
	if c.boolean {
		if truthy(value) {
			cell = wire.Cell{Text: lang.T(ctx, "tables.yes"), Icon: string(icon.CircleCheck), Color: string(theme.Success)}
			key = lang.T(context.Background(), "tables.yes")
		} else {
			cell = wire.Cell{Text: lang.T(ctx, "tables.no"), Icon: string(icon.CircleX), Color: string(theme.Danger)}
			key = lang.T(context.Background(), "tables.no")
		}
	}
	if i, ok := c.icons[key]; ok {
		cell.Icon = string(i)
	}
	if color, ok := c.colors[key]; ok {
		cell.Color = string(color)
	}
	if c.iconFn != nil {
		cell.Icon = string(c.iconFn(rec))
	}
	if c.colorFn != nil {
		cell.Color = string(c.colorFn(rec))
	}

	return c.c.finish(rec, cell)
}

func truthy(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case string:
		return v != "" && v != "0" && v != "false"
	}

	return false
}
