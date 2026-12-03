package entry

import (
	"context"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/internal/format"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// IconEntry shows an icon for the value.
type IconEntry struct {
	EntryBase[*IconEntry]
	boolean bool
	size    string
	icons   map[string]icon.Icon
	colors  map[string]theme.Color
	iconFn  func(c schema.Context, value any) icon.Icon
	colorFn func(c schema.Context, value any) theme.Color
}

// Icon returns an entry showing an icon for the value at name, chosen
// with Icons or IconUsing.
func Icon(name string) *IconEntry {
	e := &IconEntry{size: "md"}
	e.EntryBase = newEntryBase(e, name)

	return e
}

// Boolean returns an entry showing a green check for a true value and a
// red cross for a false one.
func Boolean(name string) *IconEntry {
	e := Icon(name)
	e.boolean = true

	return e
}

// Icons maps the values, as text, to icons.
func (e *IconEntry) Icons(icons map[string]icon.Icon) *IconEntry {
	e.icons = icons

	return e
}

// Colors maps the values, as text, to colours.
func (e *IconEntry) Colors(colors map[string]theme.Color) *IconEntry {
	e.colors = colors

	return e
}

// IconUsing sets the icon per value.
func (e *IconEntry) IconUsing(fn func(c schema.Context, value any) icon.Icon) *IconEntry {
	e.iconFn = fn

	return e
}

// ColorUsing sets the colour per value.
func (e *IconEntry) ColorUsing(fn func(c schema.Context, value any) theme.Color) *IconEntry {
	e.colorFn = fn

	return e
}

// Size sets the icon's size: "sm", "md" (the default) or "lg".
func (e *IconEntry) Size(size string) *IconEntry {
	e.size = size

	return e
}

// Node renders the entry. The value's text names it for screen readers.
func (e *IconEntry) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	raw, err := e.state(c)
	if err != nil {
		return wire.Node{}, err
	}
	value := wire.EntryValue{Text: format.Text(c, raw)}
	// Icons and Colors are keyed by the value's English text, whatever the
	// locale, as the icon column's are.
	key := format.Text(context.Background(), raw)
	if e.boolean {
		if format.Truthy(raw) {
			value = wire.EntryValue{Text: lang.T(c, "tables.yes"), Icon: string(icon.CircleCheck), Color: string(theme.Success)}
			key = lang.T(context.Background(), "tables.yes")
		} else {
			value = wire.EntryValue{Text: lang.T(c, "tables.no"), Icon: string(icon.CircleX), Color: string(theme.Danger)}
			key = lang.T(context.Background(), "tables.no")
		}
	}
	if i, ok := e.icons[key]; ok {
		value.Icon = string(i)
	}
	if color, ok := e.colors[key]; ok {
		value.Color = string(color)
	}
	if e.iconFn != nil {
		value.Icon = string(e.iconFn(c, raw))
	}
	if e.colorFn != nil {
		value.Color = string(e.colorFn(c, raw))
	}
	value.URL = e.link(c)

	return e.node(at, "entry.icon", wire.IconEntryProps{EntryProps: e.props(), Value: value, Size: e.size}), nil
}
