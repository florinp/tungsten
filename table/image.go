package table

import (
	"context"

	"github.com/florinp/tungsten/wire"
)

// Image returns a column showing the image whose URL is the field name, or
// the URL ImageUsing returns.
func (t *Table[T]) Image(name string) *ImageColumn[T] {
	c := &ImageColumn[T]{size: 40}
	c.ColumnBase = newColumnBase[T](c, name)

	return c
}

// ImageColumn shows an image per cell.
type ImageColumn[T any] struct {
	ColumnBase[T, *ImageColumn[T]]
	circular bool
	size     int
	image    func(rec T) string
	alt      func(rec T) string
}

// ImageUsing sets each cell's image URL. A column whose name is not a field
// of T needs it.
func (c *ImageColumn[T]) ImageUsing(fn func(rec T) string) *ImageColumn[T] {
	c.image = fn
	c.c.computed = true

	return c
}

// Alt sets each image's text alternative.
func (c *ImageColumn[T]) Alt(fn func(rec T) string) *ImageColumn[T] {
	c.alt = fn

	return c
}

// Circular crops the images to circles, as avatars.
func (c *ImageColumn[T]) Circular() *ImageColumn[T] {
	c.circular = true

	return c
}

// Size sets the images' height in pixels; the default is 40.
func (c *ImageColumn[T]) Size(px int) *ImageColumn[T] {
	c.size = px

	return c
}

// Node renders the column's header.
func (c *ImageColumn[T]) Node(parent string) wire.Node {
	return wire.Node{ID: c.c.id(parent), Type: "column.image", Props: wire.ImageColumnProps{ColumnProps: c.c.props(), Circular: c.circular, Size: c.size}}
}

// Cell formats rec for the column. Its text is the image's alternative.
func (c *ImageColumn[T]) Cell(ctx context.Context, rec T, raw map[string]any) wire.Cell {
	var cell wire.Cell
	if c.image != nil {
		cell.Image = c.image(rec)
	} else {
		cell.Image = text(ctx, c.c.value(raw))
	}
	if c.alt != nil {
		cell.Text = c.alt(rec)
	}

	return c.c.finish(rec, cell)
}
