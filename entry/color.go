package entry

import (
	"github.com/florinp/tungsten/internal/format"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// ColorEntry shows a colour swatch with the colour's value.
type ColorEntry struct {
	EntryBase[*ColorEntry]
}

// Color returns an entry showing the CSS colour at name, such as
// "#3b82f6", as a swatch.
func Color(name string) *ColorEntry {
	e := &ColorEntry{}
	e.EntryBase = newEntryBase(e, name)

	return e
}

// Node renders the entry.
func (e *ColorEntry) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	raw, err := e.state(c)
	if err != nil {
		return wire.Node{}, err
	}
	text := format.Text(c, raw)

	return e.node(at, "entry.color", wire.ColorEntryProps{EntryProps: e.props(), Value: wire.EntryValue{Text: text, Copy: text, URL: e.link(c)}}), nil
}
