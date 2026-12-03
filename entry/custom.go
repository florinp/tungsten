package entry

import (
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// CustomEntry is an entry drawn by a React component the app registers in
// resources/js/tungsten.tsx. The component receives the entry's props,
// with the raw value as state.
type CustomEntry struct {
	EntryBase[*CustomEntry]
	key    string
	config any
}

// Custom returns an entry drawn by the component registered as key, such
// as "app.rating", showing the value at name.
func Custom(key, name string) *CustomEntry {
	e := &CustomEntry{key: key}
	e.EntryBase = newEntryBase(e, name)

	return e
}

// Props passes config to the component, as props.config.
func (e *CustomEntry) Props(config any) *CustomEntry {
	e.config = config

	return e
}

// Node renders the entry.
func (e *CustomEntry) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	raw, err := e.state(c)
	if err != nil {
		return wire.Node{}, err
	}
	node := e.node(at, "custom", wire.CustomEntryProps{EntryProps: e.props(), State: raw, Config: e.config})
	node.Component = e.key

	return node, nil
}
