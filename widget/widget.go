// Package widget holds widgets: stat cards, charts, tables and custom React
// blocks shown on the panel's dashboard and above or below resource pages.
// A widget's data loads after the page, as a deferred prop of its own, so a
// slow query never holds up the first paint (subsystems/widgets.md).
package widget

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"time"

	"go.laravel.com/inertia"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// Context is what widget callbacks receive. It embeds the request's
// context, so model, auth and service helpers accept it directly.
type Context struct {
	context.Context
	// Panel is the ID of the panel the widget is on.
	Panel string
	// Record is the record of the edit or view page the widget is on, as a
	// pointer to the resource's record type, or nil. Read it with RecordOf.
	Record any
	// Filter is a chart's chosen filter value (ChartWidget.Filter).
	Filter string
	// Table is the list's query on a list page whose table calls
	// ExposeToWidgets, for the header widgets. Read it with
	// resource.QueryFor or resource.TableQuery.
	Table any
}

// RecordOf returns the record of the page the widget is on as *T, or false
// when the page has no record of that type.
func RecordOf[T any](c Context) (*T, bool) {
	rec, ok := c.Record.(*T)

	return rec, ok && rec != nil
}

// Widget is a block on a dashboard or a resource page. Make one with Stats,
// Chart, Table or Custom.
type Widget interface {
	// WidgetID returns the widget's ID, which names its data prop.
	WidgetID() string
	common() *settings
	// render returns the widget's node and its data props.
	render(c Context, query url.Values, s *settings) (wire.Node, inertia.Props, error)
	check() error
}

// Full makes ColumnSpan span every column.
const Full = -1

// settings are what every widget shares.
type settings struct {
	id          string
	heading     lang.Text
	description lang.Text
	span        int
	sort        int
	poll        time.Duration
	eager       bool
	canView     func(c Context) bool
}

// Base holds the settings every widget shares. S is the concrete widget
// type, which each method returns so chains keep their type.
type Base[S any] struct {
	self S
	s    settings
}

func newBase[S any](self S, id string, span int) Base[S] {
	return Base[S]{self: self, s: settings{id: id, span: span}}
}

// WidgetID returns the widget's ID.
func (b *Base[S]) WidgetID() string { return b.s.id }

func (b *Base[S]) common() *settings { return &b.s }

// Heading sets the title shown above the widget.
func (b *Base[S]) Heading(text lang.Text) S {
	b.s.heading = text

	return b.self
}

// Description sets a line of text under the heading.
func (b *Base[S]) Description(text lang.Text) S {
	b.s.description = text

	return b.self
}

// ColumnSpan sets how many columns of the grid the widget spans, or Full
// for all of them.
func (b *Base[S]) ColumnSpan(n int) S {
	b.s.span = n

	return b.self
}

// Sort orders widgets, lowest first; widgets with the same sort keep the
// order they were given in.
func (b *Base[S]) Sort(n int) S {
	b.s.sort = n

	return b.self
}

// Poll reloads the widget's data every d while the page is open, without
// reloading the page. Widgets don't poll unless asked to.
func (b *Base[S]) Poll(d time.Duration) S {
	b.s.poll = d

	return b.self
}

// Lazy loads the widget's data after the page, which is the default. With
// false, the data comes with the page.
func (b *Base[S]) Lazy(lazy bool) S {
	b.s.eager = !lazy

	return b.self
}

// CanView shows the widget only to users fn returns true for. A hidden
// widget's data is never computed.
func (b *Base[S]) CanView(fn func(c Context) bool) S {
	b.s.canView = fn

	return b.self
}

// props returns the props every widget shares.
func (s *settings) props() wire.WidgetProps {
	return wire.WidgetProps{
		WidgetID:    s.id,
		Heading:     string(s.heading),
		Description: string(s.description),
		PollMS:      int(s.poll.Milliseconds()),
		Lazy:        !s.eager,
	}
}

// node returns the widget's node, placed in the grid.
func (s *settings) node(typ string, props any) wire.Node {
	n := wire.Node{ID: "widget." + s.id, Type: typ, Props: props}
	switch {
	case s.span == Full:
		n.Span = &wire.Span{Full: true}
	case s.span > 1:
		n.Span = &wire.Span{Cols: wire.Grid{MD: s.span}}
	}

	return n
}

// data returns the data prop of the widget: deferred in the group
// "widget:<id>", or loaded with the page. A deferred widget that fails is
// reported and left out, so the page shows its error state and the other
// widgets still load.
func (s *settings) data(fn func(ctx context.Context) (any, error)) any {
	if s.eager {
		return fn
	}

	return inertia.Defer(fn, "widget:"+s.id).Rescue()
}

// Grid is a grid of widgets: the dashboard, or the header or footer of a
// resource page.
type Grid struct {
	// Columns is the number of columns from the md breakpoint up; narrower
	// screens show one.
	Columns int
	Widgets []Widget
}

// Render renders the widgets of g the user may see as a "widgets" node,
// and returns their data props. query is the page's URL query, which
// table widgets read their state from. ok is false when no widget shows.
func Render(c Context, query url.Values, g Grid) (node wire.Node, props inertia.Props, ok bool, err error) {
	props = inertia.Props{}
	ws := slices.Clone(g.Widgets)
	slices.SortStableFunc(ws, func(a, b Widget) int { return cmp.Compare(a.common().sort, b.common().sort) })
	children := []wire.Node{}
	for _, w := range ws {
		s := w.common()
		if s.canView != nil && !s.canView(c) {
			continue
		}
		n, p, err := w.render(c, query, s)
		if err != nil {
			return wire.Node{}, nil, false, fmt.Errorf("widget %s: %w", s.id, err)
		}
		children = append(children, n)
		for k, v := range p {
			props[k] = v
		}
	}
	if len(children) == 0 {
		return wire.Node{}, props, false, nil
	}
	columns := max(g.Columns, 1)

	return wire.Node{
		ID:       "widgets",
		Type:     "widgets",
		Props:    wire.WidgetsProps{Columns: wire.Grid{Default: 1, MD: columns}},
		Children: children,
	}, props, true, nil
}

var validID = regexp.MustCompile(`^[a-z0-9_]+$`)

// Check reports mistakes in widgets shown on one page: IDs that are
// missing, invalid or used twice, and widgets without data.
func Check(ws ...Widget) error {
	var errs []error
	seen := map[string]bool{}
	for _, w := range ws {
		id := w.WidgetID()
		switch {
		case !validID.MatchString(id) || id == "main":
			errs = append(errs, fmt.Errorf("widget ID %q must be lowercase letters, digits and underscores, and not \"main\"", id))
		case seen[id]:
			errs = append(errs, fmt.Errorf("two widgets have the ID %q", id))
		}
		seen[id] = true
		if err := w.check(); err != nil {
			errs = append(errs, fmt.Errorf("widget %s: %w", id, err))
		}
	}

	return errors.Join(errs...)
}

// with returns c with the context of a prop function, which runs after the
// handler returns.
func (c Context) with(ctx context.Context) Context {
	c.Context = ctx

	return c
}
