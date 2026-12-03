package entry

import (
	"maps"
	"slices"

	"github.com/florinp/tungsten/internal/format"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// KeyValueEntry shows an object of keys and values as a two-column table.
type KeyValueEntry struct {
	EntryBase[*KeyValueEntry]
	keyLabel   lang.Text
	valueLabel lang.Text
}

// KeyValue returns an entry showing the object at name, such as a
// db.JSON[map[string]string] field, as rows sorted by key.
func KeyValue(name string) *KeyValueEntry {
	e := &KeyValueEntry{}
	e.EntryBase = newEntryBase(e, name)

	return e
}

// KeyLabel sets the keys' column header; the default is "Key".
func (e *KeyValueEntry) KeyLabel(text lang.Text) *KeyValueEntry {
	e.keyLabel = text

	return e
}

// ValueLabel sets the values' column header; the default is "Value".
func (e *KeyValueEntry) ValueLabel(text lang.Text) *KeyValueEntry {
	e.valueLabel = text

	return e
}

// Node renders the entry.
func (e *KeyValueEntry) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	raw, err := e.state(c)
	if err != nil {
		return wire.Node{}, err
	}
	keyLabel, valueLabel := e.keyLabel, e.valueLabel
	if keyLabel == "" {
		keyLabel = lang.Key("forms.key-value.key")
	}
	if valueLabel == "" {
		valueLabel = lang.Key("forms.key-value.value")
	}
	props := wire.KeyValueEntryProps{EntryProps: e.props(), KeyLabel: string(keyLabel), ValueLabel: string(valueLabel), Rows: []wire.KeyValueRow{}}
	if object, ok := raw.(map[string]any); ok {
		for _, key := range slices.Sorted(maps.Keys(object)) {
			props.Rows = append(props.Rows, wire.KeyValueRow{Key: key, Value: format.Text(c, object[key])})
		}
	}

	return e.node(at, "entry.key-value", props), nil
}
