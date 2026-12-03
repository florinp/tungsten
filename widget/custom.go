package widget

import (
	"context"
	"net/url"

	"go.laravel.com/inertia"

	"github.com/florinp/tungsten/wire"
)

// CustomWidget is a widget drawn by a React component the app registers in
// resources/js/tungsten.tsx (ADR-003).
type CustomWidget struct {
	Base[*CustomWidget]
	key    string
	config any
	data   func(c Context) (any, error)
}

// Custom returns a widget with ID id drawn by the component registered as
// key, such as "app.welcome".
func Custom(id, key string) *CustomWidget {
	w := &CustomWidget{key: key}
	w.Base = newBase(w, id, 1)

	return w
}

// Props passes config to the component, as props.config.
func (w *CustomWidget) Props(config any) *CustomWidget {
	w.config = config

	return w
}

// Data sets the function whose result the component receives as its data,
// each time the widget loads. A widget without Data has no data prop.
func (w *CustomWidget) Data(fn func(c Context) (any, error)) *CustomWidget {
	w.data = fn

	return w
}

func (w *CustomWidget) check() error { return nil }

func (w *CustomWidget) render(c Context, _ url.Values, s *settings) (wire.Node, inertia.Props, error) {
	props := s.props()
	if w.data == nil {
		props.Lazy = false
		props.PollMS = 0
	}
	node := s.node("custom", wire.CustomWidgetProps{WidgetProps: props, Config: w.config})
	node.Component = w.key
	if w.data == nil {
		return node, nil, nil
	}
	data := s.data(func(ctx context.Context) (any, error) {
		return w.data(c.with(ctx))
	})

	return node, inertia.Props{"data.widgets." + s.id: data}, nil
}
