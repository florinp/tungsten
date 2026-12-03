// Package panel holds panels: a set of resources under one URL path, behind
// one access gate, with one navigation (subsystems/panels.md).
package panel

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/internal/sign"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Version is the framework's version, sent to the browser in shared props.
const Version = "0.1.0"

// Panel is an admin panel for users of type U.
type Panel[U any] struct {
	id         string
	path       string
	brand      string
	access     func(ctx context.Context, u *U) error
	resources  []resource.Any
	loginRoute string
	bulkLimit  int
	signer     sign.Signer
}

// New returns a panel with ID id, served at "/" + id.
func New[U any](id string) *Panel[U] {
	return &Panel[U]{id: id, path: "/" + id, brand: "Admin", loginRoute: "login", bulkLimit: 10000}
}

// Path sets the panel's URL path, such as "/admin".
func (p *Panel[U]) Path(path string) *Panel[U] {
	p.path = "/" + strings.Trim(path, "/")

	return p
}

// Brand sets the name shown at the top of the sidebar.
func (p *Panel[U]) Brand(name string) *Panel[U] {
	p.brand = name

	return p
}

// Access sets the gate every panel request passes, after the user is signed
// in. Return an error, such as auth.Deny(""), to refuse with 403.
func (p *Panel[U]) Access(fn func(ctx context.Context, u *U) error) *Panel[U] {
	p.access = fn

	return p
}

// Resources sets the panel's resources.
func (p *Panel[U]) Resources(rs ...resource.Any) *Panel[U] {
	p.resources = rs

	return p
}

// UseAppLogin sends guests to the application's own login route, named
// routeName, instead of a panel login page.
func (p *Panel[U]) UseAppLogin(routeName string) *Panel[U] {
	p.loginRoute = routeName

	return p
}

// BulkLimit sets the most records a bulk action may run on, unless the
// action is chunked. The default is 10,000.
func (p *Panel[U]) BulkLimit(n int) *Panel[U] {
	p.bulkLimit = n

	return p
}

// ID returns the panel's ID.
func (p *Panel[U]) ID() string { return p.id }

// URLPath returns the panel's URL path.
func (p *Panel[U]) URLPath() string { return p.path }

// Check reports mistakes in the panel and its resources.
func (p *Panel[U]) Check() error {
	var errs []error
	if p.id == "" || strings.ContainsAny(p.id, "./{} ") {
		errs = append(errs, fmt.Errorf("panel: %q is not a valid panel ID", p.id))
	}
	if _, err := model.KeyField(reflect.TypeFor[U]()); err != nil {
		errs = append(errs, fmt.Errorf("panel %s: the user type %s has no primary key: %w", p.id, reflect.TypeFor[U](), err))
	}
	slugs := map[string]bool{}
	for _, r := range p.resources {
		if slugs[r.Slug()] {
			errs = append(errs, fmt.Errorf("panel %s: two resources use the slug %q", p.id, r.Slug()))
		}
		slugs[r.Slug()] = true
		if err := r.Check(); err != nil {
			errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
		}
	}

	return errors.Join(errs...)
}

// Routes registers the panel's routes. The tungsten package calls it from
// its Web callback.
func (p *Panel[U]) Routes(route *routing.Router, cfg *config.Config) {
	p.signer = sign.New(cfg.App.Key)

	group := route.Prefix(p.path).Name(p.id+".").Middleware(authenticate[U]{p}, gate[U]{p}, share[U]{p})
	group.Get("/", p.dashboard).Name("dashboard")
	for _, r := range p.resources {
		r.Register(host[U]{p}, group)
	}
	group.Post("/-/actions/run", p.runAction).Name("internal.actions.run")
	group.Post("/-/actions/mount", p.mountAction).Name("internal.actions.mount")
	// Live fields post as the user types: allow a busy form, refuse a flood.
	live := group.Middleware(middleware.Throttle{Limit: rate.PerMinute(600), Bucket: "tungsten.live"})
	live.Post("/-/eval", p.eval).Name("internal.eval")
	live.Post("/-/validate-step", p.validateStep).Name("internal.validate-step")
}

func (p *Panel[U]) dashboard(r *web.Request) *web.Response {
	route := p.id + ".dashboard"

	return inertia.Render(resource.Component, inertia.Props{"page": wire.Page{
		Kind:        "dashboard",
		Title:       "Dashboard",
		Breadcrumbs: []wire.Crumb{{Label: "Dashboard"}},
		Actions:     []wire.Node{},
		Body:        []wire.Node{},
		Route:       route,
		Signature:   p.sign(r, route, "", ""),
	}})
}

// runAction handles POST /{panel}/-/actions/run: it checks that the page
// signature matches the page the browser says the action is on, then hands
// the run to that page's resource, which authorizes it again (ADR-007).
func (p *Panel[U]) runAction(r *web.Request) *web.Response {
	run, err := r.Bind[wire.ActionRun]()
	if err != nil {
		return web.Fail(err)
	}

	res, ok := p.verified(r, run.PageRef)
	if !ok {
		return web.Fail(errForbidden)
	}

	return res.RunAction(r, run)
}

// mountAction handles POST /{panel}/-/actions/mount, sent before an
// action's modal form shows. Like a run, it is bound to the signed page it
// comes from, and the resource authorizes the action again.
func (p *Panel[U]) mountAction(r *web.Request) *web.Response {
	m, err := r.Bind[wire.MountRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, ok := p.verified(r, m.PageRef)
	if !ok {
		return web.Fail(errForbidden)
	}

	return res.MountAction(r, m)
}

// eval handles POST /{panel}/-/eval, a live field's change (ADR-002). Like
// an action, it is bound to the signed page it comes from.
func (p *Panel[U]) eval(r *web.Request) *web.Response {
	ev, err := r.Bind[wire.EvalRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, ok := p.verified(r, ev.PageRef)
	if !ok {
		return web.Fail(errForbidden)
	}

	return res.Eval(r, ev)
}

// validateStep handles POST /{panel}/-/validate-step, sent before the
// browser leaves a wizard step.
func (p *Panel[U]) validateStep(r *web.Request) *web.Response {
	st, err := r.Bind[wire.StepRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, ok := p.verified(r, st.PageRef)
	if !ok {
		return web.Fail(errForbidden)
	}

	return res.ValidateStep(r, st)
}

// verified checks ref's signature for the signed-in user and returns the
// resource whose page it names.
func (p *Panel[U]) verified(r *web.Request, ref wire.PageRef) (resource.Any, bool) {
	op := schema.Operation("")
	switch {
	case strings.HasSuffix(ref.Route, ".create"):
		op = schema.Create
	case strings.HasSuffix(ref.Route, ".edit"):
		op = schema.Edit
	}
	if !p.signer.Verify(p.page(r, ref.Route, ref.PageKey, op), ref.Signature) {
		return nil, false
	}
	for _, res := range p.resources {
		if strings.HasPrefix(ref.Route, p.id+"."+res.Slug()+".") {
			return res, true
		}
	}

	return nil, false
}

var errForbidden = &web.Error{Status: http.StatusForbidden, Message: "This action is unauthorized."}

func (p *Panel[U]) sign(ctx context.Context, route, recordKey string, op schema.Operation) string {
	return p.signer.Sign(p.page(ctx, route, recordKey, op))
}

func (p *Panel[U]) page(ctx context.Context, route, recordKey string, op schema.Operation) sign.Page {
	return sign.Page{Panel: p.id, Route: route, RecordKey: recordKey, Operation: string(op), User: userKey[U](ctx)}
}

// userKey returns the signed-in user's primary key as text, or "" for a
// guest.
func userKey[U any](ctx context.Context) string {
	u := auth.User[U](ctx)
	if u == nil {
		return ""
	}
	key, err := model.KeyField(reflect.TypeFor[U]())
	if err != nil {
		return ""
	}

	return fmt.Sprint(reflect.ValueOf(u).Elem().FieldByIndex(key.Index).Interface())
}

// host is the panel as its resources see it.
type host[U any] struct{ p *Panel[U] }

func (h host[U]) ID() string   { return h.p.id }
func (h host[U]) Path() string { return h.p.path }
func (h host[U]) Sign(ctx context.Context, route, recordKey string, op schema.Operation) string {
	return h.p.sign(ctx, route, recordKey, op)
}
func (h host[U]) BulkLimit() int { return h.p.bulkLimit }
func (h host[U]) UserKey(ctx context.Context) string {
	return userKey[U](ctx)
}

// authenticate sends guests to the login route. Requests that expect JSON
// get 401.
type authenticate[U any] struct{ p *Panel[U] }

func (m authenticate[U]) Handle(r *web.Request, next web.Next) *web.Response {
	if auth.User[U](r) != nil {
		return next(r)
	}
	if r.ExpectsJSON() {
		return web.Fail(auth.ErrUnauthenticated)
	}
	// Save the URL, as auth.ErrUnauthenticated does for a route named
	// "login", so auth.RedirectIntended returns the user here after any
	// login route.
	if r.Method == http.MethodGet && r.HasSession() {
		r.Session().Put(intendedKey, r.FullURL())
	}

	return web.RedirectRoute(m.p.loginRoute)
}

// intendedKey is the session key auth.RedirectIntended reads.
const intendedKey = "url.intended"

// gate refuses users the panel's Access function denies, with 403 on every
// panel URL.
type gate[U any] struct{ p *Panel[U] }

func (m gate[U]) Handle(r *web.Request, next web.Next) *web.Response {
	if m.p.access == nil {
		return next(r)
	}
	if err := m.p.access(r, auth.User[U](r)); err != nil {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: "You can't access this panel.", Err: err})
	}

	return next(r)
}

// share adds the shell's props: the panel, its navigation and the user.
type share[U any] struct{ p *Panel[U] }

func (m share[U]) Handle(r *web.Request, next web.Next) *web.Response {
	inertia.Share(r, "tungsten", wire.Shared{
		Protocol:   wire.Protocol,
		Version:    Version,
		Panel:      wire.Panel{ID: m.p.id, Path: m.p.path, Brand: m.p.brand},
		Navigation: m.p.navigation(r),
		User:       shellUser(auth.User[U](r)),
	})

	return next(r)
}

func (p *Panel[U]) navigation(r *web.Request) []wire.NavGroup {
	type entry struct {
		nav  resource.Nav
		item wire.NavItem
	}
	var entries []entry
	for _, res := range p.resources {
		c := res.Config()
		if c.Navigation.Hidden || !res.CanViewAny(r) {
			continue
		}
		entries = append(entries, entry{nav: c.Navigation, item: wire.NavItem{
			Label:  cmp.Or(c.Navigation.Label, c.PluralLabel),
			URL:    p.path + "/" + c.Slug,
			Icon:   string(c.Navigation.Icon),
			Active: r.RouteIs(p.id + "." + c.Slug + ".*"),
		}})
	}
	slices.SortStableFunc(entries, func(a, b entry) int { return cmp.Compare(a.nav.Sort, b.nav.Sort) })

	groups := []wire.NavGroup{{Items: []wire.NavItem{{
		Label:  "Dashboard",
		URL:    p.path,
		Icon:   "layout-dashboard",
		Active: r.RouteIs(p.id + ".dashboard"),
	}}}}
	index := map[string]int{"": 0}
	for _, e := range entries {
		i, ok := index[e.nav.Group]
		if !ok {
			i = len(groups)
			index[e.nav.Group] = i
			groups = append(groups, wire.NavGroup{Label: e.nav.Group})
		}
		groups[i].Items = append(groups[i].Items, e.item)
	}

	return groups
}

// shellUser reads the name and email the shell shows from the user's JSON.
func shellUser(u any) *wire.User {
	if reflect.ValueOf(u).IsNil() {
		return nil
	}
	encoded, err := json.Marshal(u)
	if err != nil {
		return nil
	}
	var fields struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	_ = json.Unmarshal(encoded, &fields)

	return &wire.User{Name: fields.Name, Email: fields.Email}
}

// Any is a panel of any user type, as the tungsten package holds it.
type Any interface {
	ID() string
	Check() error
	Routes(route *routing.Router, cfg *config.Config)
}
