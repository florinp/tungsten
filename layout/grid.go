package layout

import (
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// GridLayout lays its components out in columns, with no chrome.
type GridLayout struct {
	schema.ComponentBase[*GridLayout]
	columns    schema.Grid
	components []schema.Component
}

// Grid returns a grid of n columns on wide screens and one on small ones.
func Grid(n int) *GridLayout {
	return GridAt(columns(n))
}

// GridAt returns a grid with a number of columns per breakpoint.
func GridAt(g schema.Grid) *GridLayout {
	l := &GridLayout{columns: g}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Schema sets the grid's components.
func (l *GridLayout) Schema(components ...schema.Component) *GridLayout {
	l.components = components

	return l
}

// Components returns the grid's components.
func (l *GridLayout) Components() []schema.Component { return l.components }

// ID returns the grid's node ID.
func (l *GridLayout) ID(at schema.Location) string { return at.LayoutID("grid", "") }

// Node renders the grid and its components.
func (l *GridLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	nodes, err := children(c, at, id, l.components)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{ID: id, Type: "layout.grid", Props: wire.GridProps{Columns: l.columns}, Children: nodes}, nil
}
