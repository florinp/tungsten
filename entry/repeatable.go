package entry

import (
	"strconv"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// RepeatableEntry shows a list in the record, such as a post's comments,
// with its entries rendered once per item. The entries' names are relative
// to the item.
type RepeatableEntry struct {
	EntryBase[*RepeatableEntry]
	template  []schema.Component
	columns   schema.Grid
	contained bool
}

// Repeatable returns an entry showing the list at name, such as
// "comments", item by item.
func Repeatable(name string) *RepeatableEntry {
	e := &RepeatableEntry{columns: schema.Grid{Default: 1}, contained: true}
	e.EntryBase = newEntryBase(e, name)

	return e
}

// Schema sets the components rendered for each item: entries and layouts.
func (e *RepeatableEntry) Schema(cs ...schema.Component) *RepeatableEntry {
	e.template = cs

	return e
}

// Grid lays the items out in n columns from the md breakpoint.
func (e *RepeatableEntry) Grid(n int) *RepeatableEntry {
	e.columns = schema.Grid{Default: 1, MD: n}

	return e
}

// Contained puts each item in a card; it is on by default.
func (e *RepeatableEntry) Contained(on bool) *RepeatableEntry {
	e.contained = on

	return e
}

// ItemsPath returns the list's path, for schema walks.
func (e *RepeatableEntry) ItemsPath() string { return e.name }

// ItemTemplate returns the components rendered for each item.
func (e *RepeatableEntry) ItemTemplate() []schema.Component { return e.template }

// Node renders the entry, with each item's components.
func (e *RepeatableEntry) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	raw, err := e.state(c)
	if err != nil {
		return wire.Node{}, err
	}
	list, _ := raw.([]any)
	id := e.ID(at)
	props := wire.RepeatableEntryProps{EntryProps: e.props(), Items: [][]wire.Node{}, Columns: e.columns, Contained: e.contained}
	path := join(c.Scope, e.name)
	for i := range list {
		ic := c
		ic.Scope = path + "." + strconv.Itoa(i)
		nodes, err := schema.RenderAll(ic, at.Item(id, at.Path(e.name)), e.template)
		if err != nil {
			return wire.Node{}, err
		}
		props.Items = append(props.Items, nodes)
	}

	return e.node(at, "entry.repeatable", props), nil
}
