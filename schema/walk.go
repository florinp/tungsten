package schema

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/wire"
)

// Placed is a component at a concrete place in the form state.
type Placed struct {
	Component Component
	// At is the location the component renders at; inside repeater items
	// its prefix is the item template's, such as "items.*".
	At Location
	// Scope is the concrete path of the repeater item the component sits
	// in, such as "items.0", or "".
	Scope string
	// Within lists the IDs of the containers around the component,
	// outermost first.
	Within []string
	// Visible is false when the component, or a container around it, is
	// hidden by a condition or on the server.
	Visible bool
	// Disabled is true when the component, or a container around it, is
	// disabled.
	Disabled bool
}

// ID returns the component's node ID.
func (p Placed) ID() string { return p.Component.ID(p.At) }

// Context returns c in the component's scope.
func (p Placed) Context(c Context) Context {
	c.Scope = p.Scope

	return c
}

// Walk visits every component in tree order for the state in c, expanding
// each repeater once per item in the state.
func (s *Schema) Walk(c Context, visit func(Placed)) {
	walk(c, s.root(), "", nil, s.components, true, false, visit)
}

func walk(c Context, at Location, scope string, within []string, components []Component, visible, disabled bool, visit func(Placed)) {
	for i, component := range components {
		at.Index = i
		cs := c
		cs.Scope = scope
		common := component.Common()
		p := Placed{
			Component: component,
			At:        at,
			Scope:     scope,
			Within:    within,
			Visible:   visible && common.visibleTo(cs),
			Disabled:  disabled || common.disabledFor(cs),
		}
		visit(p)

		inner := append(slices.Clip(within), p.ID())
		switch x := component.(type) {
		case Repeating:
			name := x.FieldInfo(cs).Name
			path := join(scope, name)
			items, _ := c.State.Path(path)
			list, _ := items.([]any)
			for item := range list {
				itemScope := path + "." + strconv.Itoa(item)
				walk(c, at.Item(p.ID(), at.Path(name)), itemScope, inner, x.ItemComponents(), p.Visible, p.Disabled, visit)
			}
		case Container:
			walk(c, at.Inside(p.ID()), scope, inner, x.Components(), p.Visible, p.Disabled, visit)
		}
	}
}

// Entry is a field at a concrete state path.
type Entry struct {
	Placed
	Field Field
	Info  FieldInfo
	// Path is the field's concrete state path, such as "items.0.name".
	Path string
	// Required is true when the field is required, always or by its
	// condition.
	Required bool
}

// Active reports whether the field takes part in a submission: it is shown
// and enabled. Inactive fields are neither validated nor saved (ADR-008).
func (e Entry) Active() bool { return e.Visible && !e.Disabled }

// Entries returns every field of the schema at its concrete path for the
// state in c, in tree order. A repeater comes before its items' fields.
func (s *Schema) Entries(c Context) []Entry {
	var entries []Entry
	s.Walk(c, func(p Placed) {
		f, ok := p.Component.(Field)
		if !ok {
			return
		}
		cs := p.Context(c)
		info := f.FieldInfo(cs)
		required := info.Required
		if !required && info.RequiredWhen != nil {
			required = cond.Eval(*info.RequiredWhen, c.State, cs.env())
		}
		entries = append(entries, Entry{
			Placed:   p,
			Field:    f,
			Info:     info,
			Path:     join(p.Scope, info.Name),
			Required: required,
		})
	})

	return entries
}

// Dehydrate returns the state that is saved: the values of the active,
// non-virtual fields in entries, read from state. Repeater items keep only
// their fields' values, so keys the form does not declare are dropped.
func Dehydrate(entries []Entry, state State) State {
	out := State{}
	for _, e := range entries {
		if !e.Active() || e.Info.Virtual {
			continue
		}
		if r, ok := e.Field.(Repeating); ok {
			items, _ := state.Path(e.Path)
			list, _ := items.([]any)
			value := make([]any, len(list))
			if !simple(r) {
				key := ""
				if k, ok := r.(ItemKeeper); ok {
					key = k.ItemKey()
				}
				for i := range value {
					item := map[string]any{}
					if raw, ok := list[i].(map[string]any); ok && key != "" {
						if id, ok := raw[key]; ok {
							item[key] = id
						}
					}
					value[i] = item
				}
			}
			out.Set(e.Path, value)
			continue
		}
		if value, ok := state.Path(e.Path); ok {
			out.Set(e.Path, value)
		}
	}

	return out
}

// ItemKeeper is a repeater whose items keep one key that no item field
// declares through Dehydrate: a relationship repeater's record keys.
type ItemKeeper interface {
	ItemKey() string
}

// simple reports whether a repeater's items are single values: its one item
// field is named "".
func simple(r Repeating) bool {
	components := r.ItemComponents()
	if len(components) != 1 {
		return false
	}
	f, ok := components[0].(Field)

	return ok && f.FieldInfo(Context{}).Name == ""
}

// Inspect renders each component of the schema on its own, repeater item
// templates included, for tungsten:doctor's list of node types. A
// component whose Node fails or panics without real state, such as an
// entry formatter that expects a value, is left out and reported. A
// container that renders its children is left out silently when a child
// fails, since the children are inspected on their own.
func (s *Schema) Inspect(c Context) ([]wire.Node, []error) {
	var nodes []wire.Node
	var errs []error
	s.Template(func(component Component, at Location) {
		defer func() {
			if v := recover(); v != nil {
				_, container := component.(Container)
				_, repeating := component.(Repeating)
				if !container && !repeating {
					errs = append(errs, fmt.Errorf("%s panicked: %v", component.ID(at), v))
				}
			}
		}()
		node, err := component.Node(c, at)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", component.ID(at), err))
			return
		}
		nodes = append(nodes, node)
	})

	return nodes, errs
}
