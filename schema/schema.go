// Package schema is the component model shared by forms, infolists and
// layouts: an ordered tree of components, the form state they read and
// write, and the context their callbacks receive (subsystems/schemas.md).
package schema

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/validation"

	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// Operation is what a form is doing with its record.
type Operation string

const (
	Create Operation = "create"
	Edit   Operation = "edit"
	View   Operation = "view"
)

// Grid is a number of grid columns per breakpoint, such as
// schema.Grid{Default: 1, MD: 2}.
type Grid = wire.Grid

// Context is what server callbacks in a schema receive. It embeds the
// request's context, so model, auth and service helpers accept it directly.
type Context struct {
	context.Context
	Operation Operation
	// State is the form state. On a submission it holds what the browser sent.
	State State
	// Record is the record being edited, or nil on create.
	Record any
	// Scope is the concrete path of the repeater item the component sits
	// in, such as "items.2", or "" outside repeaters. Read the item's own
	// values with c.State.String(c.Scope + ".name").
	Scope string
	// Static schemas, such as infolists, render once from a record, with no
	// form state in the browser: their conditions are settled on the
	// server, and a hidden component is left out.
	Static bool
}

// RecordOf returns the record of c as *T, or false on create or when the
// record has another type.
func RecordOf[T any](c Context) (*T, bool) {
	rec, ok := c.Record.(*T)

	return rec, ok && rec != nil
}

// env is what conditions are evaluated against in c.
func (c Context) env() cond.Env {
	return cond.Env{Scope: c.Scope, Operation: string(c.Operation)}
}

// Component is anything that can sit in a schema. Embed ComponentBase to
// implement Common.
type Component interface {
	// Common returns the settings every component shares.
	Common() *Common
	// ID returns the component's node ID at at.
	ID(at Location) string
	// Node renders what is particular to the component. Render adds the
	// shared settings, such as conditions and spans. An error, such as a
	// failed options query, fails the request.
	Node(c Context, at Location) (wire.Node, error)
}

// Container is a component that holds other components in the same state
// scope, such as a section.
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

// Repeating is a field whose value is a list of items, each rendered from
// the same item components, such as a repeater. Item components' paths are
// relative to their item; a simple repeater has one item field named "".
type Repeating interface {
	Field
	ItemComponents() []Component
}

// Block is one kind of item a Blocks field holds.
type Block struct {
	// Name is the block's type, stored in each item's "type".
	Name string
	// Components edit the item's "data".
	Components []Component
}

// Blocks is a field whose value is a list of items that each pick their
// components by type, such as a builder. An item is {"type": <block name>,
// "data": {...}}; a block's components' paths, and their conditions' paths,
// are relative to the item's "data".
type Blocks interface {
	Field
	ItemBlocks() []Block
}

// BlockOf returns the block of an item, by its "type", or false for an item
// of no known block.
func BlockOf(blocks []Block, item any) (Block, bool) {
	m, _ := item.(map[string]any)
	name, _ := m["type"].(string)
	for _, b := range blocks {
		if b.Name == name {
			return b, true
		}
	}

	return Block{}, false
}

// Itemized is a component that renders a template of components once per
// item of a list in the state, without owning the list as a field does,
// such as a repeatable infolist entry. Its template components' paths are
// relative to their item.
type Itemized interface {
	Component
	// ItemsPath is the state path of the list, relative to the
	// component's own item.
	ItemsPath() string
	// ItemTemplate returns the components rendered for each item.
	ItemTemplate() []Component
}

// FieldInfo describes a field's value.
type FieldInfo struct {
	// Name is the field's state path, relative to its repeater item.
	Name string
	// Label is the field's label, used in validation messages.
	Label lang.Text
	// Required makes the field required always; RequiredWhen makes it
	// required when the condition holds.
	Required     bool
	RequiredWhen *cond.Condition
	// Rules are the field's validation rules, besides Required.
	Rules []validation.Rule
	// Messages replace the default messages of rules, by rule name.
	Messages map[string]lang.Text
	// Default is the field's value on a create form.
	Default any
	// Virtual fields are validated but never saved, such as a password
	// confirmation.
	Virtual bool
	// Unique asks the resource to check that no other record has the
	// value in the field's column.
	Unique bool
	// AfterStateUpdated runs on /-/eval when the field changes (ADR-002).
	AfterStateUpdated func(c Context, set Setter) error
}

// Setter writes form state from an AfterStateUpdated hook. Paths are
// relative to the changed field's repeater item, unless they start with "/".
type Setter interface {
	Value(path string, v any)
	Clear(path string)
}

// Location is where a component is rendered in the tree.
type Location struct {
	// Schema is the schema's ID, such as "form". Field IDs are the schema's
	// ID followed by the field's path.
	Schema string
	// Parent is the ID of the enclosing layout, or the schema's ID.
	Parent string
	// Prefix is the state path of the enclosing repeater's item template,
	// such as "items.*", or "".
	Prefix string
	// Index is the component's position among its siblings.
	Index int
	// IDPrefix, when set, replaces Prefix in field IDs. Fields of
	// different builder blocks share template paths, such as
	// "content.*.data.title", but not IDs.
	IDPrefix string
}

// Path returns the template state path of a field named name.
func (l Location) Path(name string) string { return join(l.Prefix, name) }

// idPath is Path for field IDs.
func (l Location) idPath(name string) string {
	if l.IDPrefix == "" {
		return l.Path(name)
	}

	return join(l.IDPrefix, name)
}

// FieldID returns the node ID of a field named name.
func (l Location) FieldID(name string) string { return l.Schema + "." + l.idPath(name) }

// LayoutID returns the node ID of a layout of kind, such as "section",
// named after label, or after its position when label has no letters or
// digits.
func (l Location) LayoutID(kind, label string) string {
	name := slug(label)
	if name == "" {
		name = strconv.Itoa(l.Index)
	}

	return l.Parent + "." + kind + "." + name
}

// Inside returns the location of a container's children, given its ID.
func (l Location) Inside(id string) Location {
	return Location{Schema: l.Schema, Parent: id, Prefix: l.Prefix, IDPrefix: l.IDPrefix}
}

// Item returns the location of a repeater's item template, given the
// repeater's ID and its path relative to l, such as "items".
func (l Location) Item(id, name string) Location {
	out := Location{Schema: l.Schema, Parent: id, Prefix: l.Path(name) + ".*"}
	if l.IDPrefix != "" {
		out.IDPrefix = l.idPath(name) + ".*"
	}

	return out
}

// Block returns the location of the components of the block named block
// in a builder, given the builder's ID and its path relative to l, such as
// "content". Their paths are inside each item's data, such as
// "content.*.data.title", and their IDs carry the block's name.
func (l Location) Block(id, name, block string) Location {
	return Location{
		Schema:   l.Schema,
		Parent:   BlockID(id, block),
		Prefix:   l.Path(name) + ".*.data",
		IDPrefix: l.idPath(name) + ".*." + block,
	}
}

// BlockID returns the node ID of the block named block in the builder with
// the ID id.
func BlockID(id, block string) string { return id + ".block." + block }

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

func (s *Schema) root() Location { return Location{Schema: s.id, Parent: s.id} }

// Nodes renders the schema's components for c. A field another component
// depends on is made live, so changing it asks the server to re-render its
// dependents.
func (s *Schema) Nodes(c Context) ([]wire.Node, error) {
	nodes, err := RenderAll(c, s.root(), s.components)
	if err != nil {
		return nil, err
	}
	markLive(nodes, s.dependencies())

	return nodes, nil
}

// Fields returns the schema's fields outside repeater items, depth first,
// in order, whatever their conditions.
func (s *Schema) Fields() []Field {
	var fields []Field
	walkTemplate(s.root(), s.components, func(component Component, at Location) {
		if f, ok := component.(Field); ok && at.Prefix == "" {
			fields = append(fields, f)
		}
	})

	return fields
}

// HiddenOnServer returns the names of the fields outside repeater items
// that a VisibleUsing callback hides for c, on the field or on a
// container around it. Their values must not be sent to the browser.
func (s *Schema) HiddenOnServer(c Context) []string {
	var names []string
	var visit func(components []Component, hidden bool)
	visit = func(components []Component, hidden bool) {
		for _, component := range components {
			h := hidden || !component.Common().shownBy(c)
			if f, ok := component.(Field); ok && h {
				names = append(names, f.FieldInfo(c).Name)
			}
			switch x := component.(type) {
			case Repeating, Blocks, Itemized:
				// Their items' fields are part of their value.
			case Container:
				visit(x.Components(), h)
			}
		}
	}
	visit(s.components, false)

	return names
}

// IDs returns the node ID of every component, including those in repeater
// item templates, in order.
func (s *Schema) IDs() []string {
	var ids []string
	walkTemplate(s.root(), s.components, func(component Component, at Location) {
		ids = append(ids, component.ID(at))
	})

	return ids
}

// dependencies returns the template paths components depend on.
func (s *Schema) dependencies() map[string]bool {
	deps := map[string]bool{}
	walkTemplate(s.root(), s.components, func(component Component, at Location) {
		for _, path := range component.Common().dependsOn {
			deps[cond.Resolve(path, at.Prefix)] = true
		}
	})

	return deps
}

// markLive makes field nodes whose paths are in deps live on change, unless
// they already have a trigger.
func markLive(nodes []wire.Node, deps map[string]bool) {
	for i := range nodes {
		if nodes[i].Path != "" && nodes[i].Live == nil && deps[nodes[i].Path] {
			nodes[i].Live = &wire.Live{On: wire.LiveOnChange}
		}
		markLive(nodes[i].Children, deps)
	}
}

// Render renders component at at, with the settings every component
// shares. It reports false for a component the server hides, unless other
// fields can change that: then it renders a placeholder that an eval
// response may replace.
func Render(c Context, at Location, component Component) (wire.Node, bool, error) {
	common := component.Common()
	if !common.shownBy(c) {
		if len(common.dependsOn) == 0 {
			return wire.Node{}, false, nil
		}
		return wire.Node{ID: component.ID(at), Type: "placeholder", Hidden: true}, true, nil
	}

	if c.Static && !common.visibleTo(c) {
		return wire.Node{}, false, nil
	}

	node, err := component.Node(c, at)
	if err != nil {
		return wire.Node{}, false, err
	}
	if !c.Static {
		node.Visible = common.visibleCondition()
		node.Disabled = common.disabledCondition(c)
	}
	if common.spanSet {
		span := common.span
		node.Span = &span
	}

	return node, true, nil
}

// RenderAll renders components as siblings at at.
func RenderAll(c Context, at Location, components []Component) ([]wire.Node, error) {
	nodes := make([]wire.Node, 0, len(components))
	for i, component := range components {
		at.Index = i
		node, ok, err := Render(c, at, component)
		if err != nil {
			return nil, err
		}
		if ok {
			nodes = append(nodes, node)
		}
	}

	return nodes, nil
}

// walkTemplate visits every component once, including repeater item
// templates, with the location it renders at.
func walkTemplate(at Location, components []Component, visit func(Component, Location)) {
	for i, component := range components {
		at.Index = i
		visit(component, at)
		switch x := component.(type) {
		case Repeating:
			name := x.FieldInfo(Context{Context: context.Background()}).Name
			walkTemplate(at.Item(x.ID(at), name), x.ItemComponents(), visit)
		case Blocks:
			name := x.FieldInfo(Context{Context: context.Background()}).Name
			for _, b := range x.ItemBlocks() {
				walkTemplate(at.Block(x.ID(at), name, b.Name), b.Components, visit)
			}
		case Itemized:
			walkTemplate(at.Item(x.ID(at), x.ItemsPath()), x.ItemTemplate(), visit)
		case Container:
			walkTemplate(at.Inside(x.ID(at)), x.Components(), visit)
		}
	}
}

// ChildID returns the ID of a component named name inside parent.
func ChildID(parent, name string) string {
	if parent == "" {
		return name
	}

	return parent + "." + name
}

func join(prefix, name string) string {
	switch {
	case prefix == "":
		return name
	case name == "":
		return prefix
	}

	return prefix + "." + name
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

func slug(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !('a' <= r && r <= 'z' || '0' <= r && r <= '9')
	}), "-")
}

// Check reports mistakes in the schema: two components with the same ID,
// such as two sections with the same heading in one parent, Unique or a
// file upload on a field inside a repeater item or builder block, and a
// builder with two blocks of one name or none at all.
func (s *Schema) Check() error {
	var errs []error
	seen := map[string]bool{}
	walkTemplate(s.root(), s.components, func(component Component, at Location) {
		id := component.ID(at)
		if seen[id] {
			errs = append(errs, fmt.Errorf("schema %s: two components have the ID %q; give one a different label or name", s.id, id))
		}
		seen[id] = true
		if b, ok := component.(Blocks); ok {
			names := map[string]bool{}
			blocks := b.ItemBlocks()
			if len(blocks) == 0 {
				errs = append(errs, fmt.Errorf("schema %s: %s: a builder needs at least one block", s.id, id))
			}
			for _, block := range blocks {
				if block.Name == "" || names[block.Name] {
					errs = append(errs, fmt.Errorf("schema %s: %s: two blocks are named %q; block names must be unique and not empty", s.id, id, block.Name))
				}
				names[block.Name] = true
			}
		}
		if f, ok := component.(Field); ok && at.Prefix != "" && f.FieldInfo(Context{Context: context.Background()}).Unique {
			errs = append(errs, fmt.Errorf("schema %s: %s: Unique is not supported inside repeater items", s.id, id))
		}
		if _, ok := component.(Uploader); ok && at.Prefix != "" {
			// Its files would stay staged, and its saved paths aren't
			// checked against the record's.
			errs = append(errs, fmt.Errorf("schema %s: %s: a file upload is not supported inside repeater items or builder blocks", s.id, id))
		}
	})

	return errors.Join(errs...)
}
