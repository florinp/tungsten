package panel

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"regexp"

	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

// CustomPage is a panel page that is not a resource page (ADR-011). It is
// served at /{panel}/pages/{slug}, under the route name
// "<panel>.pages.<slug>", and shows one of:
//
//   - Content: a schema shown read-only, such as entries and sections,
//     filled from State;
//   - Form: a form filled from State and saved by Save;
//   - Component: a React component the app registers in tungsten.tsx with
//     the kind "page", given Props and Data;
//   - Widgets: a dashboard of widgets;
//   - Handle: a handler that renders its own Inertia page with
//     tungsten.Render, inside the panel's shell.
type CustomPage struct {
	slug        string
	title       lang.Text
	subheading  lang.Text
	nav         resource.Nav
	hidden      bool
	can         func(ctx context.Context) error
	content     func(c schema.Context, s *schema.Schema) *schema.Schema
	form        func(s *schema.Schema) *schema.Schema
	state       func(ctx context.Context) (schema.State, error)
	save        func(ctx context.Context, state schema.State) error
	submitLabel lang.Text
	component   string
	config      any
	data        func(ctx context.Context) (any, error)
	widgets     []widget.Widget
	columns     int
	handle      web.Handler
}

// Page returns a custom page served at /{panel}/pages/{slug}. Slugs are
// lower-case letters, digits and dashes.
func Page(slug string) *CustomPage {
	return &CustomPage{slug: slug}
}

// Slug returns the page's URL segment.
func (c *CustomPage) Slug() string { return c.slug }

// Title sets the page's heading, browser title and default navigation
// label.
func (c *CustomPage) Title(t lang.Text) *CustomPage {
	c.title = t

	return c
}

// Subheading sets a line of text under the title.
func (c *CustomPage) Subheading(t lang.Text) *CustomPage {
	c.subheading = t

	return c
}

// Navigation places the page in the panel's navigation. Without it, the
// page has an ungrouped item labelled with its title; Nav.Hidden leaves it
// out.
func (c *CustomPage) Navigation(n resource.Nav) *CustomPage {
	c.nav = n

	return c
}

// Can decides who may open the page: return an error, such as
// auth.Deny(""), to refuse with 403. The page's navigation item is shown
// only to users it allows.
func (c *CustomPage) Can(fn func(ctx context.Context) error) *CustomPage {
	c.can = fn

	return c
}

// Content makes the page a read-only schema: entries, layouts and custom
// components, rendered on the server from the State function's state.
func (c *CustomPage) Content(fn func(c schema.Context, s *schema.Schema) *schema.Schema) *CustomPage {
	c.content = fn

	return c
}

// Form makes the page a form: it is filled from State, and a valid
// submission is passed to Save. Fields are validated as on a resource
// form. Live fields, server-side option search, file uploads and actions
// need a resource page, so a custom page's form refuses them at startup.
func (c *CustomPage) Form(fn func(s *schema.Schema) *schema.Schema) *CustomPage {
	c.form = fn

	return c
}

// State returns the state a Content or Form page shows. A form without it
// starts from its fields' defaults.
func (c *CustomPage) State(fn func(ctx context.Context) (schema.State, error)) *CustomPage {
	c.state = fn

	return c
}

// Save receives a Form page's validated state, with only the values of
// its visible, enabled fields. Return a *web.InputError to show errors on
// fields.
func (c *CustomPage) Save(fn func(ctx context.Context, state schema.State) error) *CustomPage {
	c.save = fn

	return c
}

// SubmitLabel sets the label of a Form page's submit button; the default
// is "Save".
func (c *CustomPage) SubmitLabel(t lang.Text) *CustomPage {
	c.submitLabel = t

	return c
}

// Component makes the page a React component, registered as key in
// resources/js/tungsten.tsx with the kind "page". It receives its node,
// whose props hold Props as config and the Data function's result as data.
func (c *CustomPage) Component(key string) *CustomPage {
	c.component = key

	return c
}

// Props passes config to a Component page, as props.config.
func (c *CustomPage) Props(config any) *CustomPage {
	c.config = config

	return c
}

// Data sets the function whose result a Component page receives as
// props.data.
func (c *CustomPage) Data(fn func(ctx context.Context) (any, error)) *CustomPage {
	c.data = fn

	return c
}

// Widgets makes the page a dashboard of widgets, like the panel's own
// dashboard (subsystems/widgets.md).
func (c *CustomPage) Widgets(ws ...widget.Widget) *CustomPage {
	c.widgets = ws

	return c
}

// Columns sets a Widgets page's grid columns on medium screens and wider;
// the default is 2.
func (c *CustomPage) Columns(n int) *CustomPage {
	c.columns = n

	return c
}

// Handle makes the page a handler, the escape hatch to a React page of the
// app's own: it renders with tungsten.Render(r, "reports/Overview",
// props), and the React page wraps itself in AdminLayout (ADR-011).
func (c *CustomPage) Handle(h web.Handler) *CustomPage {
	c.handle = h

	return c
}

// kind returns the page kind the page renders as.
func (c *CustomPage) kind() string {
	if c.widgets != nil {
		return "dashboard"
	}

	return "custom"
}

var pageSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// check reports mistakes in the page.
func (c *CustomPage) check() []error {
	var errs []error
	if !pageSlug.MatchString(c.slug) {
		errs = append(errs, fmt.Errorf("page %q: a page slug is lower-case letters, digits and dashes", c.slug))
	}
	bodies := 0
	for _, set := range []bool{c.content != nil, c.form != nil, c.component != "", c.widgets != nil, c.handle != nil} {
		if set {
			bodies++
		}
	}
	if bodies != 1 {
		errs = append(errs, fmt.Errorf("page %s: give it one of Content, Form, Component, Widgets or Handle", c.slug))
	}
	if c.form != nil {
		if c.save == nil {
			errs = append(errs, fmt.Errorf("page %s: a Form page needs Save", c.slug))
		}
		form := c.form(schema.New("form"))
		if err := form.Check(); err != nil {
			errs = append(errs, fmt.Errorf("page %s: %w", c.slug, err))
		}
		if err := checkPageForm(form); err != nil {
			errs = append(errs, fmt.Errorf("page %s: %w", c.slug, err))
		}
	}
	if c.content != nil {
		if err := c.content(schema.Context{Context: context.Background(), Operation: schema.View, State: schema.State{}, Static: true}, schema.New("content")).Check(); err != nil {
			errs = append(errs, fmt.Errorf("page %s: %w", c.slug, err))
		}
	}
	if err := widget.Check(c.widgets...); err != nil {
		errs = append(errs, fmt.Errorf("page %s: %w", c.slug, err))
	}

	return errs
}

// checkPageForm refuses what a custom page's form cannot serve: those
// parts call endpoints that need a resource page.
func checkPageForm(form *schema.Schema) error {
	nodes, err := form.Nodes(schema.Context{Context: context.Background(), Operation: schema.Edit, State: schema.State{}})
	if err != nil {
		return err
	}
	var errs []error
	var walk func(nodes []wire.Node)
	walk = func(nodes []wire.Node) {
		for _, n := range nodes {
			switch {
			case n.Live != nil:
				errs = append(errs, fmt.Errorf("field %s is live, which needs a resource page", n.ID))
			case n.Type == "field.file-upload":
				errs = append(errs, fmt.Errorf("field %s uploads files, which needs a resource page", n.ID))
			case n.Type == "action" || n.Type == "layout.actions":
				errs = append(errs, fmt.Errorf("%s is an action, which needs a resource page", n.ID))
			}
			if props, ok := n.Props.(wire.SelectProps); ok && props.Remote {
				errs = append(errs, fmt.Errorf("field %s searches its options on the server, which needs a resource page", n.ID))
			}
			walk(n.Children)
			for _, slot := range n.Slots {
				walk(slot)
			}
		}
	}
	walk(nodes)

	return errors.Join(errs...)
}

// allowed reports whether the user may open the page.
func (c *CustomPage) allowed(ctx context.Context) error {
	if c.can == nil {
		return nil
	}

	return c.can(ctx)
}

// pageRoutes adds the pages' routes to group, a router scoped to the panel.
func (p *Panel[U]) pageRoutes(group *routing.Router) {
	for _, c := range p.pages {
		rs := group.Prefix("/pages/" + c.slug).Name("pages." + c.slug)
		rs.Get("/", func(r *web.Request) *web.Response { return p.showPage(r, c) })
		if c.form != nil {
			rs.Post("/", func(r *web.Request) *web.Response { return p.savePage(r, c) }).Name(".save")
		}
	}
}

// pageURL returns the page's URL.
func (p *Panel[U]) pageURL(ctx context.Context, c *CustomPage) string {
	return p.base(ctx) + "/pages/" + c.slug
}

// wirePage returns the page's structure, without a body.
func (p *Panel[U]) wirePage(r *web.Request, c *CustomPage) wire.Page {
	title := cmp.Or(c.title, lang.Text(schema.Headline(c.slug)))
	route := p.id + ".pages." + c.slug

	return wire.Page{
		Kind:        c.kind(),
		Title:       string(title),
		Subheading:  string(c.subheading),
		Breadcrumbs: []wire.Crumb{{Label: string(title)}},
		Actions:     []wire.Node{},
		Body:        []wire.Node{},
		Route:       route,
		Signature:   p.sign(r, route, "", ""),
	}
}

// showPage handles GET /{panel}/pages/{slug}.
func (p *Panel[U]) showPage(r *web.Request, c *CustomPage) *web.Response {
	if err := c.allowed(r); err != nil {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "auth.denied"), Err: err})
	}
	page := p.wirePage(r, c)
	props := inertia.Props{}
	switch {
	case c.handle != nil:
		return c.handle(r.WithContext(context.WithValue(r, customPageKey{}, page)))
	case c.content != nil:
		state, err := c.pageState(r)
		if err != nil {
			return web.Fail(err)
		}
		sc := schema.Context{Context: r, Operation: schema.View, State: state, Static: true}
		nodes, err := c.content(sc, schema.New("content")).Nodes(sc)
		if err != nil {
			return web.Fail(err)
		}
		page.Body = nodes
	case c.form != nil:
		form := c.form(schema.New("form"))
		state, err := c.pageState(r)
		if err != nil {
			return web.Fail(err)
		}
		sc := schema.Context{Context: r, Operation: schema.Edit, State: state}
		for _, f := range form.Fields() {
			info := f.FieldInfo(sc)
			if _, ok := state[info.Name]; !ok {
				state[info.Name] = info.Default
			}
		}
		children, err := form.Nodes(sc)
		if err != nil {
			return web.Fail(err)
		}
		page.Operation = string(schema.Edit)
		page.Body = []wire.Node{{ID: form.ID(), Type: "form", Props: wire.FormProps{
			Action:      p.pageURL(r, c),
			Method:      "post",
			SubmitLabel: string(cmp.Or(c.submitLabel, lang.Key("forms.save"))),
			Patches:     []wire.Node{},
		}, Children: children}}
		props["data.record"] = state
	case c.component != "":
		var data any
		if c.data != nil {
			var err error
			if data, err = c.data(r); err != nil {
				return web.Fail(err)
			}
		}
		page.Body = []wire.Node{{ID: "page", Type: "custom", Component: c.component, Props: wire.CustomPageProps{Kind: "page", Config: c.config, Data: data}}}
	case c.widgets != nil:
		grid := widget.Grid{Columns: cmp.Or(c.columns, 2), Widgets: c.widgets}
		node, wprops, ok, err := widget.Render(widget.Context{Context: r, Panel: p.id}, r.URL.Query(), grid)
		if err != nil {
			return web.Fail(err)
		}
		if ok {
			page.Body = []wire.Node{node}
		}
		maps.Copy(props, wprops)
	}

	return resource.Render(r, page, props)
}

// pageState returns the state from the page's State function, or an empty
// one.
func (c *CustomPage) pageState(ctx context.Context) (schema.State, error) {
	if c.state == nil {
		return schema.State{}, nil
	}
	state, err := c.state(ctx)
	if state == nil {
		state = schema.State{}
	}

	return state, err
}

// savePage handles POST /{panel}/pages/{slug} for a Form page: it
// validates the state like a resource form, keeps only the values of the
// fields the user could change, and passes them to Save.
func (p *Panel[U]) savePage(r *web.Request, c *CustomPage) *web.Response {
	if err := c.allowed(r); err != nil {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "auth.denied"), Err: err})
	}
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	sc := schema.Context{Context: r, Operation: schema.Edit, State: state}
	form := c.form(schema.New("form"))
	entries := form.Entries(sc)
	fields := make([]validate.Field, 0, len(entries))
	for _, e := range entries {
		if !e.Active() {
			continue
		}
		fields = append(fields, validate.Field{Path: e.Path, Label: e.Info.Label, Required: e.Required, Rules: e.Info.Rules, Messages: e.Info.Messages, Scope: e.Scope})
	}
	errs, err := validate.Validate(sc, fields, state)
	if err != nil {
		return web.Fail(err)
	}
	if len(errs) > 0 {
		return web.Fail(&web.InputError{Fields: errs})
	}
	saved := schema.Dehydrate(entries, state)
	for _, f := range form.Fields() {
		if info := f.FieldInfo(sc); info.Virtual {
			delete(saved, info.Name)
		}
	}
	if err := c.save(r, saved); err != nil {
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("notifications.saved")))

	return web.Redirect(p.pageURL(r, c))
}

// customPageKey is the context key of the page a Handle page renders.
type customPageKey struct{}

// RenderPage renders component, a React page of the app's own such as
// "reports/Overview" in resources/js/pages, as the custom page whose Handle
// is serving r: props get the page's title and breadcrumbs, and the
// panel's shell props are already shared. The tungsten package exposes it
// as tungsten.Render.
func RenderPage(r *web.Request, component string, props inertia.Props) *web.Response {
	page, ok := r.Value(customPageKey{}).(wire.Page)
	if !ok {
		return web.Fail(errors.New("tungsten.Render: call it from the Handle function of a panel's custom page"))
	}
	all := inertia.Props{"page": lang.Localize(r, page)}
	maps.Copy(all, props)

	return inertia.Render(component, all)
}
