package layout

import (
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// CustomLayout is a layout drawn by a React component the app or a plugin
// registers in resources/js/tungsten.tsx. It may hold components, which
// arrive rendered as the node's children; the React component draws them
// with RenderNodes. With no children it is a custom block, such as a
// banner placed in a render hook.
type CustomLayout struct {
	schema.ComponentBase[*CustomLayout]
	key        string
	name       string
	config     any
	configFn   func(c schema.Context) (any, error)
	components []schema.Component
}

// Custom returns a layout drawn by the component registered as key, such
// as "app.two-pane".
func Custom(key string) *CustomLayout {
	l := &CustomLayout{key: key}
	l.ComponentBase = schema.NewComponentBase(l)

	return l
}

// Name names the layout, for its node ID, when a schema has two custom
// layouts with the same key.
func (l *CustomLayout) Name(name string) *CustomLayout {
	l.name = name

	return l
}

// Props passes config to the component, as props.config. Typed props come
// from any struct with json tags.
func (l *CustomLayout) Props(config any) *CustomLayout {
	l.config = config

	return l
}

// PropsUsing computes props.config each time the layout renders, such as
// the records a banner in a render hook shows. An error fails the render.
func (l *CustomLayout) PropsUsing(fn func(c schema.Context) (any, error)) *CustomLayout {
	l.configFn = fn

	return l
}

// Schema sets the components the layout holds.
func (l *CustomLayout) Schema(components ...schema.Component) *CustomLayout {
	l.components = components

	return l
}

// Components returns the layout's components.
func (l *CustomLayout) Components() []schema.Component { return l.components }

// Key returns the component key, such as "app.two-pane".
func (l *CustomLayout) Key() string { return l.key }

// ID returns the layout's node ID.
func (l *CustomLayout) ID(at schema.Location) string {
	name := l.name
	if name == "" {
		name = l.key
	}

	return at.LayoutID("custom", name)
}

// Node renders the layout and its components.
func (l *CustomLayout) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := l.ID(at)
	nodes, err := children(c, at, id, l.components)
	if err != nil {
		return wire.Node{}, err
	}

	config := l.config
	if l.configFn != nil {
		if config, err = l.configFn(c); err != nil {
			return wire.Node{}, err
		}
	}

	return wire.Node{ID: id, Type: "custom", Component: l.key, Props: wire.CustomLayoutProps{Kind: "layout", Config: config}, Children: nodes}, nil
}
