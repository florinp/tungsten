package layout

import (
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// GroupLayout holds components without drawing anything, so they can share
// conditions, such as one VisibleWhen for several fields.
type GroupLayout struct {
	schema.ComponentBase[*GroupLayout]
	columns    schema.Grid
	components []schema.Component
}

// Group returns a group of components, in one column.
func Group(components ...schema.Component) *GroupLayout {
	l := &GroupLayout{columns: columns(1), components: components}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Columns sets the number of grid columns on wide screens.
func (l *GroupLayout) Columns(n int) *GroupLayout {
	l.columns = columns(n)

	return l
}

// Components returns the group's components.
func (l *GroupLayout) Components() []schema.Component { return l.components }

// ID returns the group's node ID.
func (l *GroupLayout) ID(at schema.Location) string { return at.LayoutID("group", "") }

// Node renders the group and its components.
func (l *GroupLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	nodes, err := children(c, at, id, l.components)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{ID: id, Type: "layout.group", Props: wire.GroupProps{Columns: l.columns}, Children: nodes}, nil
}
