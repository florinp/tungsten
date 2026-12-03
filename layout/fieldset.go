package layout

import (
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// FieldsetLayout is a bordered group of fields with a legend.
type FieldsetLayout struct {
	schema.ComponentBase[*FieldsetLayout]
	legend     lang.Text
	columns    schema.Grid
	components []schema.Component
}

// Fieldset returns a fieldset with legend, in one column.
func Fieldset(legend lang.Text) *FieldsetLayout {
	l := &FieldsetLayout{legend: legend, columns: columns(1)}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Columns sets the number of grid columns on wide screens.
func (l *FieldsetLayout) Columns(n int) *FieldsetLayout {
	l.columns = columns(n)

	return l
}

// Schema sets the fieldset's components.
func (l *FieldsetLayout) Schema(components ...schema.Component) *FieldsetLayout {
	l.components = components

	return l
}

// Components returns the fieldset's components.
func (l *FieldsetLayout) Components() []schema.Component { return l.components }

// ID returns the fieldset's node ID.
func (l *FieldsetLayout) ID(at schema.Location) string {
	return at.LayoutID("fieldset", string(l.legend))
}

// Node renders the fieldset and its components.
func (l *FieldsetLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	nodes, err := children(c, at, id, l.components)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{
		ID:       id,
		Type:     "layout.fieldset",
		Props:    wire.FieldsetProps{Legend: string(l.legend), Columns: l.columns},
		Children: nodes,
	}, nil
}
