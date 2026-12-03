package resource

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

// WithWidgets shows widgets above and below the list, edit and view pages
// of a resource (subsystems/widgets.md). On the edit and view pages, the
// widgets' context holds the page's record: read it with widget.RecordOf.
type WithWidgets interface {
	HeaderWidgets(page PageKind) []widget.Widget
	FooterWidgets(page PageKind) []widget.Widget
}

// widgetPages are the pages that show a resource's widgets.
var widgetPages = []PageKind{ListPage, EditPage, ViewPage}

// widgets returns the header and footer widgets of a page of kind.
func (r *Resource[T]) widgets(kind PageKind) (header, footer []widget.Widget) {
	w, ok := r.def.(WithWidgets)
	if !ok || r.relation != nil {
		return nil, nil
	}

	return w.HeaderWidgets(kind), w.FooterWidgets(kind)
}

// checkWidgets reports mistakes in the widgets of each page: IDs used
// twice on a page, or by a relation manager's table.
func (r *Resource[T]) checkWidgets() error {
	var errs []error
	relations := map[string]bool{"main": true}
	if w, ok := r.def.(WithRelations); ok {
		for _, rel := range w.Relations() {
			relations[rel.Name()] = true
		}
	}
	for _, kind := range widgetPages {
		header, footer := r.widgets(kind)
		all := append(header[:len(header):len(header)], footer...)
		if err := widget.Check(all...); err != nil {
			errs = append(errs, fmt.Errorf("the %s page's widgets: %w", kind, err))
		}
		for _, w := range all {
			if relations[w.WidgetID()] {
				errs = append(errs, fmt.Errorf("the %s page's widget %q has the name of a table on the page", kind, w.WidgetID()))
			}
		}
	}

	return errors.Join(errs...)
}

// exposed is a list's query, passed to its header widgets when the table
// calls ExposeToWidgets.
type exposed[T any] struct {
	q     data.Query
	build func(ctx context.Context) *model.Builder[T]
}

func (e exposed[T]) query() data.Query { return e.q }

// QueryFor returns the records the list shows, as a builder within the
// resource's scope with the table's search, filters and tab applied, for a
// header widget on a list page whose table calls ExposeToWidgets. It
// returns false elsewhere, and for a resource with its own source, whose
// query TableQuery returns.
func QueryFor[T any](c widget.Context) (*model.Builder[T], bool) {
	e, ok := c.Table.(exposed[T])
	if !ok || e.build == nil {
		return nil, false
	}

	return e.build(c), true
}

// TableQuery returns the list's validated query, for a header widget on a
// list page whose table calls ExposeToWidgets.
func TableQuery(c widget.Context) (data.Query, bool) {
	e, ok := c.Table.(interface{ query() data.Query })
	if !ok {
		return data.Query{}, false
	}

	return e.query(), true
}

// renderWidgets renders the header and footer widgets of page p onto
// page, and adds their data props to props. It returns the names of the
// header widgets' props. table is the list's query, for a list page whose
// table is exposed to its widgets.
func (r *Resource[T]) renderWidgets(req *web.Request, p pageCtx[T], page *wire.Page, props inertia.Props, table ...exposed[T]) ([]string, error) {
	header, footer := r.widgets(p.kind)
	c := widget.Context{Context: req, Panel: r.host.ID(), Record: recordAny(p.rec)}
	if len(table) > 0 {
		c.Table = table[0]
	}
	var headerProps []string
	for _, slot := range []struct {
		id      string
		widgets []widget.Widget
		nodes   *[]wire.Node
	}{{"widgets.header", header, &page.Header}, {"widgets.footer", footer, &page.Footer}} {
		if len(slot.widgets) == 0 {
			continue
		}
		node, more, ok, err := widget.Render(c, req.URL.Query(), widget.Grid{Columns: 2, Widgets: slot.widgets})
		if err != nil {
			return nil, err
		}
		if ok {
			node.ID = slot.id
			*slot.nodes = []wire.Node{node}
		}
		for k, v := range more {
			props[k] = v
			if slot.id == "widgets.header" {
				headerProps = append(headerProps, k)
			}
		}
	}
	slices.Sort(headerProps)

	return headerProps, nil
}
