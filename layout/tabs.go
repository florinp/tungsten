package layout

import (
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// TabsLayout shows one tab's components at a time. Fields in hidden tabs
// are still part of the form: they are validated and saved, and a tab whose
// fields have errors is marked.
type TabsLayout struct {
	schema.ComponentBase[*TabsLayout]
	tabs     []*TabLayout
	vertical bool
}

// Tabs returns a set of tabs.
func Tabs(tabs ...*TabLayout) *TabsLayout {
	l := &TabsLayout{tabs: tabs}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Vertical lists the tabs down the side.
func (l *TabsLayout) Vertical() *TabsLayout {
	l.vertical = true

	return l
}

// Components returns the tabs.
func (l *TabsLayout) Components() []schema.Component {
	out := make([]schema.Component, len(l.tabs))
	for i, t := range l.tabs {
		out[i] = t
	}

	return out
}

// ID returns the tabs' node ID.
func (l *TabsLayout) ID(at schema.Location) string { return at.LayoutID("tabs", "") }

// Node renders the tabs; each tab is a child node.
func (l *TabsLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	nodes, err := children(c, at, id, l.Components())
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{ID: id, Type: "layout.tabs", Props: wire.TabsProps{Vertical: l.vertical}, Children: nodes}, nil
}

// TabLayout is one tab of a TabsLayout.
type TabLayout struct {
	schema.ComponentBase[*TabLayout]
	label      lang.Text
	icon       icon.Icon
	badge      lang.Text
	columns    schema.Grid
	components []schema.Component
}

// Tab returns a tab labelled label.
func Tab(label lang.Text) *TabLayout {
	l := &TabLayout{label: label, columns: columns(1)}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Icon shows an icon before the label.
func (l *TabLayout) Icon(i icon.Icon) *TabLayout {
	l.icon = i

	return l
}

// Badge shows short text after the label, such as a count.
func (l *TabLayout) Badge(text lang.Text) *TabLayout {
	l.badge = text

	return l
}

// Columns sets the number of grid columns on wide screens.
func (l *TabLayout) Columns(n int) *TabLayout {
	l.columns = columns(n)

	return l
}

// Schema sets the tab's components.
func (l *TabLayout) Schema(components ...schema.Component) *TabLayout {
	l.components = components

	return l
}

// Components returns the tab's components.
func (l *TabLayout) Components() []schema.Component { return l.components }

// ID returns the tab's node ID.
func (l *TabLayout) ID(at schema.Location) string { return at.LayoutID("tab", string(l.label)) }

// Node renders the tab and its components.
func (l *TabLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	nodes, err := children(c, at, id, l.components)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{
		ID:       id,
		Type:     "layout.tab",
		Props:    wire.TabProps{Label: string(l.label), Icon: string(l.icon), Badge: string(l.badge), Columns: l.columns},
		Children: nodes,
	}, nil
}
