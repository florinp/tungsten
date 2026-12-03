// Package entry holds infolist entries: read-only components that show a
// record's values, formatted on the server, on view pages, in view modals,
// and as computed values in forms (subsystems/infolists.md).
package entry

import (
	"fmt"

	"github.com/florinp/tungsten/internal/format"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Entry is an infolist entry.
type Entry interface {
	schema.Component
	// EntryInfo describes the entry to the framework.
	EntryInfo() Info
}

// Info describes an entry.
type Info struct {
	// Name is the entry's state path, such as "author.name", relative to
	// its repeatable entry's item.
	Name string
	// Computed entries take their value from a callback, so their name
	// need not be a field of the record.
	Computed bool
}

// EntryBase holds the settings every entry shares. S is the concrete entry
// type, which each method returns so chains keep their type.
type EntryBase[S any] struct {
	schema.ComponentBase[S]
	self        S
	name        string
	label       lang.Text
	hiddenLabel bool
	inlineLabel bool
	placeholder lang.Text
	helperText  lang.Text
	tooltip     lang.Text
	url         func(c schema.Context) string
	newTab      bool
	copyable    bool
	stateFrom   func(c schema.Context) (any, error)
	computed    bool
}

func newEntryBase[S any](self S, name string) EntryBase[S] {
	return EntryBase[S]{ComponentBase: schema.NewComponentBase(self), self: self, name: name}
}

// Label sets the entry's label. The default is the name's last part in
// words, such as "Published at" for "published_at".
func (b *EntryBase[S]) Label(label lang.Text) S {
	b.label = label

	return b.self
}

// HiddenLabel shows the value without its label.
func (b *EntryBase[S]) HiddenLabel() S {
	b.hiddenLabel = true

	return b.self
}

// InlineLabel puts the label beside the value instead of above it.
func (b *EntryBase[S]) InlineLabel() S {
	b.inlineLabel = true

	return b.self
}

// Placeholder sets the text shown when the value is blank; the default is
// a dash.
func (b *EntryBase[S]) Placeholder(text lang.Text) S {
	b.placeholder = text

	return b.self
}

// HelperText sets a line of smaller text under the value.
func (b *EntryBase[S]) HelperText(text lang.Text) S {
	b.helperText = text

	return b.self
}

// Tooltip sets the text shown when the pointer rests on the value.
func (b *EntryBase[S]) Tooltip(text lang.Text) S {
	b.tooltip = text

	return b.self
}

// URL makes the value a link to the URL fn returns, when it isn't empty.
// Read the record with schema.RecordOf.
func (b *EntryBase[S]) URL(fn func(c schema.Context) string) S {
	b.url = fn

	return b.self
}

// OpenURLInNewTab opens the value's link in a new tab.
func (b *EntryBase[S]) OpenURLInNewTab() S {
	b.newTab = true

	return b.self
}

// Copyable adds a button that copies the value.
func (b *EntryBase[S]) Copyable() S {
	b.copyable = true

	return b.self
}

// StateFrom computes the entry's value instead of reading it from the
// record. In a form, pair it with DependsOn to recompute it as the fields
// it reads change (ADR-002).
func (b *EntryBase[S]) StateFrom(fn func(c schema.Context) (any, error)) S {
	b.stateFrom = fn
	b.computed = true

	return b.self
}

// EntryInfo describes the entry to the framework.
func (b *EntryBase[S]) EntryInfo() Info { return Info{Name: b.name, Computed: b.computed} }

// ID returns the entry's node ID.
func (b *EntryBase[S]) ID(at schema.Location) string { return at.FieldID(b.name) }

// state returns the entry's raw value: StateFrom's, or the record's at the
// entry's path in c's scope.
func (b *EntryBase[S]) state(c schema.Context) (any, error) {
	if b.stateFrom != nil {
		v, err := b.stateFrom(c)
		if err != nil {
			return nil, fmt.Errorf("entry %s: %w", b.name, err)
		}
		return normalize(v), nil
	}

	return format.Pluck(map[string]any(c.State), join(c.Scope, b.name)), nil
}

// props returns the props every entry shares.
func (b *EntryBase[S]) props() wire.EntryProps {
	label := b.label
	if label == "" {
		label = lang.Text(schema.Headline(b.name))
	}
	placeholder := b.placeholder
	if placeholder == "" {
		placeholder = "—"
	}

	return wire.EntryProps{
		Name:        b.name,
		Label:       string(label),
		HiddenLabel: b.hiddenLabel,
		InlineLabel: b.inlineLabel,
		HelperText:  string(b.helperText),
		Tooltip:     string(b.tooltip),
		Copyable:    b.copyable,
		Placeholder: string(placeholder),
		NewTab:      b.newTab,
	}
}

// link returns the URL fn gives for c, or "".
func (b *EntryBase[S]) link(c schema.Context) string {
	if b.url == nil {
		return ""
	}

	return b.url(c)
}

func (b *EntryBase[S]) node(at schema.Location, typ string, props any) wire.Node {
	return wire.Node{ID: b.ID(at), Type: typ, Props: props}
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
