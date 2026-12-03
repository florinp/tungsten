package layout

import (
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// SectionLayout is a titled card that lays its components out in a grid.
type SectionLayout struct {
	schema.ComponentBase[*SectionLayout]
	heading     lang.Text
	description lang.Text
	icon        icon.Icon
	aside       bool
	collapsible bool
	collapsed   bool
	compact     bool
	columns     schema.Grid
	components  []schema.Component
}

// Section returns a section headed heading. An empty heading draws a plain
// card. Its components use one column unless Columns says otherwise.
func Section(heading lang.Text) *SectionLayout {
	s := &SectionLayout{heading: heading, columns: columns(1)}
	s.ComponentBase = schema.NewComponentBase(s)

	return s
}

// Description sets the text under the heading.
func (s *SectionLayout) Description(text lang.Text) *SectionLayout {
	s.description = text

	return s
}

// Icon shows an icon beside the heading.
func (s *SectionLayout) Icon(i icon.Icon) *SectionLayout {
	s.icon = i

	return s
}

// Aside puts the heading and description in a column beside the content.
func (s *SectionLayout) Aside() *SectionLayout {
	s.aside = true

	return s
}

// Collapsible lets the user fold the section away.
func (s *SectionLayout) Collapsible() *SectionLayout {
	s.collapsible = true

	return s
}

// Collapsed makes the section collapsible and starts it folded.
func (s *SectionLayout) Collapsed() *SectionLayout {
	s.collapsible = true
	s.collapsed = true

	return s
}

// Compact draws the section with less padding.
func (s *SectionLayout) Compact() *SectionLayout {
	s.compact = true

	return s
}

// Columns sets the number of grid columns on wide screens.
func (s *SectionLayout) Columns(n int) *SectionLayout {
	s.columns = columns(n)

	return s
}

// ColumnsAt sets the number of grid columns per breakpoint.
func (s *SectionLayout) ColumnsAt(g schema.Grid) *SectionLayout {
	s.columns = g

	return s
}

// Schema sets the section's components.
func (s *SectionLayout) Schema(components ...schema.Component) *SectionLayout {
	s.components = components

	return s
}

// Components returns the section's components.
func (s *SectionLayout) Components() []schema.Component { return s.components }

// ID returns the section's node ID.
func (s *SectionLayout) ID(at schema.Location) string {
	return at.LayoutID("section", string(s.heading))
}

// Node renders the section and its components.
func (s *SectionLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := s.ID(at)
	nodes, err := children(c, at, id, s.components)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{
		ID:   id,
		Type: "layout.section",
		Props: wire.SectionProps{
			Heading:     string(s.heading),
			Description: string(s.description),
			Icon:        string(s.icon),
			Aside:       s.aside,
			Collapsible: s.collapsible,
			Collapsed:   s.collapsed,
			Compact:     s.compact,
			Columns:     s.columns,
		},
		Children: nodes,
	}, nil
}
