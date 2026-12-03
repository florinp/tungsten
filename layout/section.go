// Package layout holds the components that arrange other components.
package layout

import (
	"strings"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// SectionLayout is a titled card that lays its components out in a grid.
type SectionLayout struct {
	heading     string
	description string
	columns     int
	components  []schema.Component
}

// Section returns a section headed heading. Its components use one column
// unless Columns says otherwise.
func Section(heading string) *SectionLayout {
	return &SectionLayout{heading: heading, columns: 1}
}

// Description sets the text under the heading.
func (s *SectionLayout) Description(text string) *SectionLayout {
	s.description = text

	return s
}

// Columns sets the number of grid columns on wide screens.
func (s *SectionLayout) Columns(n int) *SectionLayout {
	s.columns = n

	return s
}

// Schema sets the section's components.
func (s *SectionLayout) Schema(components ...schema.Component) *SectionLayout {
	s.components = components

	return s
}

// Components returns the section's components.
func (s *SectionLayout) Components() []schema.Component { return s.components }

// Node renders the section and its components. The components keep the
// section's parent in their IDs, so a field is "form.title" wherever it sits.
func (s *SectionLayout) Node(c schema.Context, parent string) wire.Node {
	id := schema.ChildID(parent, "section."+slug(s.heading))
	children := make([]wire.Node, 0, len(s.components))
	for _, component := range s.components {
		children = append(children, component.Node(c, parent))
	}

	return wire.Node{
		ID:   id,
		Type: "layout.section",
		Props: wire.SectionProps{
			Heading:     s.heading,
			Description: s.description,
			Columns:     s.columns,
		},
		Children: children,
	}
}

func slug(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !('a' <= r && r <= 'z' || '0' <= r && r <= '9')
	}), "-")
}
