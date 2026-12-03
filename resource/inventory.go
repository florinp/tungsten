package resource

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

// Nodes renders the resource's form, infolist, table columns and widgets
// without a request or a record, for tungsten:doctor, which lists the node
// types and custom component keys a panel uses. No data is loaded beyond
// what rendering a node needs, such as a select's preloaded options. The
// nodes are grouped by the kind a custom component among them would be:
// "field", "entry", "column" or "widget".
func (r *Resource[T]) Nodes(ctx context.Context) (map[string][]wire.Node, error) {
	nodes := map[string][]wire.Node{}
	var errs []error
	render := func(what string, fn func() ([]wire.Node, error)) {
		defer func() {
			if v := recover(); v != nil {
				errs = append(errs, fmt.Errorf("resource %s: rendering its %s panicked: %v", r.config.Slug, what, v))
			}
		}()
		ns, err := fn()
		if err != nil {
			errs = append(errs, fmt.Errorf("resource %s: rendering its %s: %w", r.config.Slug, what, err))
		}
		kind := map[string]string{"form": "field", "infolist": "entry", "table": "column", "widgets": "widget"}[what]
		nodes[kind] = append(nodes[kind], ns...)
	}

	// A blank record's state, so formatters see the values a real record
	// would have, such as "" rather than nil for a string.
	var blank T
	state := schema.State{}
	if encoded, err := json.Marshal(blank); err == nil {
		_ = json.Unmarshal(encoded, &state)
	}
	render("form", func() ([]wire.Node, error) {
		ns, errs := r.form().Inspect(schema.Context{Context: ctx, Operation: schema.Create, State: state})
		return ns, errors.Join(errs...)
	})
	if infolist := r.infolist(); infolist != nil {
		render("infolist", func() ([]wire.Node, error) {
			ns, errs := infolist.Inspect(schema.Context{Context: ctx, Operation: schema.View, State: state, Record: &blank, Static: true})
			return ns, errors.Join(errs...)
		})
	}
	render("table", func() ([]wire.Node, error) { return r.table().ColumnNodes(), nil })
	panelID := ""
	if r.host != nil {
		panelID = r.host.ID()
	}
	for _, kind := range widgetPages {
		header, footer := r.widgets(kind)
		ws := append(header, footer...)
		if len(ws) == 0 {
			continue
		}
		render("widgets", func() ([]wire.Node, error) {
			node, _, ok, err := widget.Render(widget.Context{Context: ctx, Panel: panelID}, nil, widget.Grid{Widgets: ws})
			if !ok || err != nil {
				return nil, err
			}
			return []wire.Node{node}, nil
		})
	}

	return nodes, errors.Join(errs...)
}
