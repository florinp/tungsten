// Package schema is the component model shared by forms, infolists and
// layouts: an ordered list of components, the form state they read and
// write, and the context their callbacks receive.
package schema

import (
	"context"
	"strings"

	"go.laravel.com/validation"

	"github.com/florinp/tungsten/wire"
)

// Operation is what a form is doing with its record.
type Operation string

const (
	Create Operation = "create"
	Edit   Operation = "edit"
	View   Operation = "view"
)

// Context is what server callbacks in a schema receive. It embeds the
// request's context, so model, auth and service helpers accept it directly.
type Context struct {
	context.Context
	Operation Operation
	// State is the form state. On a submission it holds what the browser sent.
	State State
	// Record is the record being edited, or nil on create.
	Record any
}

// RecordOf returns the record of c as *T, or false on create or when the
// record has another type.
func RecordOf[T any](c Context) (*T, bool) {
	rec, ok := c.Record.(*T)

	return rec, ok && rec != nil
}

// Component is anything that can sit in a schema.
type Component interface {
	// Node renders the component for c, with parent as the ID of the
	// component that contains it.
	Node(c Context, parent string) wire.Node
}

// Container is a component that holds other components, such as a section.
type Container interface {
	Component
	Components() []Component
}

// Field is a component that owns a value in the form state.
type Field interface {
	Component
	// FieldInfo describes the field for filling, validating and saving.
	FieldInfo(c Context) FieldInfo
}

// FieldInfo describes a field's value.
type FieldInfo struct {
	// Name is the field's state path.
	Name string
	// Label is the field's label, used in validation messages.
	Label string
	// Rules are the field's validation rules.
	Rules []validation.Rule
	// Default is the field's value on a create form.
	Default any
}

// Schema is an ordered list of components.
type Schema struct {
	id         string
	components []Component
}

// New returns an empty schema whose components get IDs prefixed with id,
// such as "form".
func New(id string) *Schema {
	return &Schema{id: id}
}

// Components sets the schema's components.
func (s *Schema) Components(cs ...Component) *Schema {
	s.components = cs

	return s
}

// ID returns the schema's ID.
func (s *Schema) ID() string { return s.id }

// Nodes renders the schema's components for c.
func (s *Schema) Nodes(c Context) []wire.Node {
	nodes := make([]wire.Node, 0, len(s.components))
	for _, component := range s.components {
		nodes = append(nodes, component.Node(c, s.id))
	}

	return nodes
}

// Fields returns every field in the schema, depth first, in order.
func (s *Schema) Fields() []Field {
	var fields []Field
	var walk func(cs []Component)
	walk = func(cs []Component) {
		for _, c := range cs {
			if f, ok := c.(Field); ok {
				fields = append(fields, f)
			}
			if container, ok := c.(Container); ok {
				walk(container.Components())
			}
		}
	}
	walk(s.components)

	return fields
}

// ChildID returns the ID of a component named name inside parent.
func ChildID(parent, name string) string {
	if parent == "" {
		return name
	}

	return parent + "." + name
}

// Headline turns a state key such as "published_at" into a label such as
// "Published at".
func Headline(name string) string {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	words := strings.FieldsFunc(name, func(r rune) bool { return r == '_' || r == '-' })
	if len(words) == 0 {
		return ""
	}
	label := strings.ToLower(strings.Join(words, " "))

	return strings.ToUpper(label[:1]) + label[1:]
}
