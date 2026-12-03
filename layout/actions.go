package layout

import (
	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Alignment places a row of actions.
type Alignment string

const (
	Start   Alignment = "start"
	Center  Alignment = "center"
	End     Alignment = "end"
	Between Alignment = "between"
)

// ActionsLayout is a row of actions inside a schema, such as buttons under
// a form's fields. Its actions see the page's record as c.Record. Built-in
// actions, which need a resource, are not available here.
type ActionsLayout struct {
	schema.ComponentBase[*ActionsLayout]
	alignment Alignment
	actions   []*action.Action
}

// Actions returns a row of actions. Their IDs are the row's ID, a dot and
// their names, such as "form.actions.2.notify".
func Actions(as ...*action.Action) *ActionsLayout {
	l := &ActionsLayout{alignment: Start, actions: as}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Alignment places the actions in their row.
func (l *ActionsLayout) Alignment(a Alignment) *ActionsLayout {
	l.alignment = a

	return l
}

// HeldActions returns the row's actions, for the framework to find one by
// ID.
func (l *ActionsLayout) HeldActions() []*action.Action { return l.actions }

// ID returns the row's node ID, numbered by its position.
func (l *ActionsLayout) ID(at schema.Location) string { return at.LayoutID("actions", "") }

// Node renders the actions the user may see.
func (l *ActionsLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	ac := action.NewContext(c, c.State)
	ac.Record = c.Record
	nodes := []wire.Node{}
	for _, a := range l.actions {
		if node, ok := a.Node(ac, schema.ChildID(id, a.Name()), nil); ok {
			nodes = append(nodes, node)
		}
	}

	return wire.Node{
		ID:       id,
		Type:     "layout.actions",
		Props:    wire.ActionsProps{Alignment: string(l.alignment)},
		Children: nodes,
	}, nil
}
