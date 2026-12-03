package table

import (
	"context"

	"github.com/florinp/tungsten/wire"
)

// Color returns a column showing a swatch of the CSS colour in the field
// name, such as "#3b82f6".
func (t *Table[T]) Color(name string) *ColorColumn[T] {
	c := &ColorColumn[T]{}
	c.ColumnBase = newColumnBase[T](c, name)

	return c
}

// ColorColumn shows a colour swatch per cell.
type ColorColumn[T any] struct {
	ColumnBase[T, *ColorColumn[T]]
}

// Node renders the column's header.
func (c *ColorColumn[T]) Node(parent string) wire.Node {
	return wire.Node{ID: c.c.id(parent), Type: "column.color", Props: wire.ColorColumnProps{ColumnProps: c.c.props()}}
}

// Cell formats rec for the column: its text is the colour.
func (c *ColorColumn[T]) Cell(ctx context.Context, rec T, raw map[string]any) wire.Cell {
	return c.c.finish(rec, wire.Cell{Text: text(ctx, c.c.value(raw))})
}
