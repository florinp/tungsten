package panel

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/hook"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

// Plugin adds resources, pages, widgets, navigation, render hooks and more
// to a panel (subsystems/plugins-and-extensibility.md). A plugin is a Go
// value the app passes to Plugins, so it can carry its own configuration,
// and one panel may use the same plugin type twice with different IDs.
//
// The plugin package re-exports this interface as plugin.Plugin.
type Plugin interface {
	// ID is unique per panel, such as "acme-blog".
	ID() string
	// Register adds the plugin's parts to the panel. It runs each time the
	// app starts, before the panel is checked, so it must not keep state
	// between calls.
	Register(r Registrar) error
}

// Registrar is the panel as a plugin sees it, without its user type. Each
// method adds to what the app configured; the app's own settings come
// first.
type Registrar interface {
	// ID returns the panel's ID, and Path its URL path, such as "/admin".
	// In a panel with tenancy, build links to its pages with panel.URL,
	// which adds the request's tenant.
	ID() string
	Path() string
	// Resources adds resources.
	Resources(rs ...resource.Any) Registrar
	// Pages adds custom pages.
	Pages(ps ...*CustomPage) Registrar
	// Widgets adds widgets to the dashboard, after the app's own.
	Widgets(ws ...widget.Widget) Registrar
	// NavigationGroups declares navigation groups, after the app's own.
	NavigationGroups(groups ...*NavGroup) Registrar
	// NavigationItems adds navigation links.
	NavigationItems(items ...*NavItem) Registrar
	// UserMenuItems adds user menu entries, after the app's own.
	UserMenuItems(items ...*MenuItem) Registrar
	// RenderHook places components in a slot on every page.
	RenderHook(name hook.Name, components ...schema.Component) Registrar
	// ScopedRenderHook places components in a slot on the pages scope
	// matches.
	ScopedRenderHook(name hook.Name, scope hook.Scope, components ...schema.Component) Registrar
	// Middleware adds middleware to the panel's pages, after the app's.
	Middleware(mw ...web.Middleware) Registrar
	// Translations adds catalogues: <locale>.json files at the root of fsys
	// or in its lang directory (ADR-012). The app's own win.
	Translations(fsys fs.FS) Registrar
	// Plugin returns another plugin of the panel by its ID, to read its
	// configuration.
	Plugin(id string) (Plugin, bool)
}

// Plugins adds plugins to the panel. They register in list order, after the
// panel's own settings, each time the app starts.
func (p *Panel[U]) Plugins(ps ...Plugin) *Panel[U] {
	p.plugins = append(p.plugins, ps...)

	return p
}

// PluginList returns the panel's plugins, in order.
func (p *Panel[U]) PluginList() []Plugin { return p.plugins }

// RenderHook places components in the slot name on every page of the
// panel. Components are rendered for each request, so their conditions
// apply; use VisibleUsing on a layout to show them to some users only.
// Fields have no state outside a form, so a hook may not hold one.
func (p *Panel[U]) RenderHook(name hook.Name, components ...schema.Component) *Panel[U] {
	p.own.hooks = append(p.own.hooks, hookEntry{name: name, components: components})

	return p
}

// ScopedRenderHook is RenderHook on the pages scope matches only, such as
// hook.ScopeResource("posts").
func (p *Panel[U]) ScopedRenderHook(name hook.Name, scope hook.Scope, components ...schema.Component) *Panel[U] {
	p.own.hooks = append(p.own.hooks, hookEntry{name: name, scope: &scope, components: components})

	return p
}

// parts are what the app and the plugins add to a panel. The app's are in
// Panel.own; the panel joins them with each plugin's when it is checked.
type parts struct {
	resources    []resource.Any
	pages        []*CustomPage
	widgets      []widget.Widget
	groups       []*NavGroup
	items        []*NavItem
	userMenu     []*MenuItem
	hooks        []hookEntry
	middleware   []web.Middleware
	translations []fs.FS
}

// hookEntry is a set of components placed in a slot.
type hookEntry struct {
	name       hook.Name
	scope      *hook.Scope
	components []schema.Component
	// plugin is the ID of the plugin that added the entry, or "".
	plugin string
}

// applyPlugins sets the panel's parts to the app's own followed by each
// plugin's, from scratch, so registering twice adds nothing twice.
func (p *Panel[U]) applyPlugins() error {
	all := parts{
		resources:    slices.Clone(p.own.resources),
		pages:        slices.Clone(p.own.pages),
		widgets:      slices.Clone(p.own.widgets),
		groups:       slices.Clone(p.own.groups),
		items:        slices.Clone(p.own.items),
		userMenu:     slices.Clone(p.own.userMenu),
		hooks:        slices.Clone(p.own.hooks),
		middleware:   slices.Clone(p.own.middleware),
		translations: slices.Clone(p.own.translations),
	}
	var errs []error
	seen := map[string]bool{}
	for _, pl := range p.plugins {
		id := pl.ID()
		if id == "" {
			errs = append(errs, fmt.Errorf("panel %s: a plugin of type %T has no ID", p.id, pl))
			continue
		}
		if seen[id] {
			errs = append(errs, fmt.Errorf("panel %s: two plugins have the ID %q", p.id, id))
			continue
		}
		seen[id] = true
		r := &registrar[U]{p: p, parts: &all, plugin: id}
		if err := pl.Register(r); err != nil {
			errs = append(errs, fmt.Errorf("panel %s: plugin %s: %w", p.id, id, err))
		}
	}
	p.resources = all.resources
	p.pages = all.pages
	p.widgets = all.widgets
	p.groups = all.groups
	p.items = all.items
	p.userMenu = all.userMenu
	p.hooks = all.hooks
	p.middleware = all.middleware
	p.translations = all.translations

	return errors.Join(errs...)
}

// registrar is the Registrar a plugin registers through.
type registrar[U auth.Authenticatable] struct {
	p      *Panel[U]
	parts  *parts
	plugin string
}

func (r *registrar[U]) ID() string   { return r.p.id }
func (r *registrar[U]) Path() string { return r.p.path }

func (r *registrar[U]) Resources(rs ...resource.Any) Registrar {
	r.parts.resources = append(r.parts.resources, rs...)
	return r
}

func (r *registrar[U]) Pages(ps ...*CustomPage) Registrar {
	r.parts.pages = append(r.parts.pages, ps...)
	return r
}

func (r *registrar[U]) Widgets(ws ...widget.Widget) Registrar {
	r.parts.widgets = append(r.parts.widgets, ws...)
	return r
}

func (r *registrar[U]) NavigationGroups(groups ...*NavGroup) Registrar {
	r.parts.groups = append(r.parts.groups, groups...)
	return r
}

func (r *registrar[U]) NavigationItems(items ...*NavItem) Registrar {
	r.parts.items = append(r.parts.items, items...)
	return r
}

func (r *registrar[U]) UserMenuItems(items ...*MenuItem) Registrar {
	r.parts.userMenu = append(r.parts.userMenu, items...)
	return r
}

func (r *registrar[U]) RenderHook(name hook.Name, components ...schema.Component) Registrar {
	r.parts.hooks = append(r.parts.hooks, hookEntry{name: name, components: components, plugin: r.plugin})
	return r
}

func (r *registrar[U]) ScopedRenderHook(name hook.Name, scope hook.Scope, components ...schema.Component) Registrar {
	r.parts.hooks = append(r.parts.hooks, hookEntry{name: name, scope: &scope, components: components, plugin: r.plugin})
	return r
}

func (r *registrar[U]) Middleware(mw ...web.Middleware) Registrar {
	r.parts.middleware = append(r.parts.middleware, mw...)
	return r
}

func (r *registrar[U]) Translations(fsys fs.FS) Registrar {
	// The app's catalogues win, so a plugin's go before them.
	r.parts.translations = append([]fs.FS{lang.ForBrowser(fsys)}, r.parts.translations...)
	return r
}

func (r *registrar[U]) Plugin(id string) (Plugin, bool) {
	for _, pl := range r.p.plugins {
		if pl.ID() == id {
			return pl, true
		}
	}

	return nil, false
}

// hookSchema returns the schema a hook entry renders as. Its ID keeps
// entries' node IDs apart.
func (h hookEntry) hookSchema(n int) *schema.Schema {
	return schema.New("hook." + string(h.name) + "." + strconv.Itoa(n)).Components(h.components...)
}

// checkHooks reports hooks in unknown slots and hooks that hold fields.
func (p *Panel[U]) checkHooks() []error {
	var errs []error
	for n, h := range p.hooks {
		where := "a render hook"
		if h.plugin != "" {
			where = "plugin " + h.plugin + "'s render hook"
		}
		if !h.name.Known() {
			errs = append(errs, fmt.Errorf("panel %s: %s uses the unknown slot %q", p.id, where, h.name))
		}
		s := h.hookSchema(n)
		if err := s.Check(); err != nil {
			errs = append(errs, fmt.Errorf("panel %s: %s: %w", p.id, where, err))
		}
		if fields := s.Fields(); len(fields) > 0 {
			errs = append(errs, fmt.Errorf("panel %s: %s in %s holds a field; hooks show components, and have no form state", p.id, where, h.name))
		}
	}

	return errs
}

// renderHooks renders the hooks that show on page, by slot. A guest sees
// the login page's slots only. A hook that fails is left out and
// reported, so it cannot break the page.
func (p *Panel[U]) renderHooks(r *web.Request, page hook.Page, guest bool) map[string][]wire.Node {
	out := map[string][]wire.Node{}
	for n, h := range p.hooks {
		if guest && !h.name.Guest() || h.scope != nil && !h.scope.Matches(page) {
			continue
		}
		nodes, err := h.hookSchema(n).Nodes(schema.Context{Context: r, Operation: schema.View, State: schema.State{}, Static: true})
		if err != nil {
			r.Report(fmt.Errorf("tungsten: render hook %s: %w", h.name, err))
			continue
		}
		out[string(h.name)] = append(out[string(h.name)], nodes...)
	}

	return out
}

// hookPage describes the request's page for hook scopes, from its route
// name.
func (p *Panel[U]) hookPage(r *web.Request) hook.Page {
	route := r.Route().Name
	page := hook.Page{Panel: p.id, Route: route, RouteIs: func(pattern string) bool { return r.RouteIs(pattern) }}
	name, ok := strings.CutPrefix(route, p.id+".")
	if !ok {
		return page
	}
	switch name {
	case "dashboard":
		page.Kind = "dashboard"
		return page
	case "login", "login.store":
		page.Kind = "auth.login"
		return page
	case "password.request", "password.email":
		page.Kind = "auth.password-request"
		return page
	case "password.reset", "password.update":
		page.Kind = "auth.password-reset"
		return page
	case "profile", "profile.update":
		page.Kind = "auth.profile"
		return page
	}
	if slug, ok := strings.CutPrefix(name, "pages."); ok {
		slug, _, _ = strings.Cut(slug, ".")
		for _, cp := range p.pages {
			if cp.slug == slug {
				page.Kind = cp.kind()
			}
		}
		return page
	}
	for _, res := range p.resources {
		rest, ok := strings.CutPrefix(name, res.Slug()+".")
		if !ok {
			continue
		}
		page.Resource = res.Slug()
		switch rest {
		case "index":
			page.Kind = string(resource.ListPage)
		case "create", "store":
			page.Kind = string(resource.CreatePage)
		case "edit", "update":
			page.Kind = string(resource.EditPage)
		case "view":
			page.Kind = string(resource.ViewPage)
		}
		break
	}

	return page
}

// plugin returns the panel's plugin with id.
func (p *Panel[U]) plugin(id string) (Plugin, bool) {
	for _, pl := range p.plugins {
		if pl.ID() == id {
			return pl, true
		}
	}

	return nil, false
}

// currentKey is the context key of the request's panel.
type currentKey struct{}

// current is what the panel stores in each request's context.
type current struct {
	id     string
	base   func(ctx context.Context) string
	plugin func(id string) (Plugin, bool)
}

// PluginFrom returns the plugin with id of the panel serving ctx, such as
// from a resource's callbacks, to read the plugin's configuration.
func PluginFrom(ctx context.Context, id string) (Plugin, bool) {
	c, ok := ctx.Value(currentKey{}).(current)
	if !ok {
		return nil, false
	}

	return c.plugin(id)
}

// IDFrom returns the ID of the panel serving ctx, or "".
func IDFrom(ctx context.Context) string {
	c, _ := ctx.Value(currentKey{}).(current)

	return c.id
}
