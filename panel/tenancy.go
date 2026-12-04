package panel

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/tenancy"
	"github.com/florinp/tungsten/wire"
)

// Tenancy makes the panel serve many tenants (ADR-010): its pages move
// under /{panel}/{tenant}, or to a subdomain per tenant, every resource is
// scoped to the request's tenant, and the shell gets a tenant switcher.
// Make t with tenancy.New. Every resource must be scoped, by the
// tenancy's foreign key or its own Tenancy setting; the app fails to
// start otherwise.
func (p *Panel[U]) Tenancy(t tenancy.Any[U]) *Panel[U] {
	p.tenancy = t

	return p
}

// TenantScopes describes how each resource is scoped to the tenant, by
// slug, once Check has run; it is nil in a panel without tenancy.
func (p *Panel[U]) TenantScopes() map[string]string {
	if p.tenancy == nil {
		return nil
	}
	out := map[string]string{}
	for _, r := range p.resources {
		out[r.Slug()] = r.TenantScope()
	}

	return out
}

// tenantSessionKey is the session key of the tenant a user used last.
func (p *Panel[U]) tenantSessionKey() string { return "tungsten.tenant." + p.id }

// base returns the URL path of the panel's pages for ctx: the panel's
// path, followed in route mode by the tenant's key.
func (p *Panel[U]) base(ctx context.Context) string {
	if p.tenancy == nil || p.tenancy.Domain() != "" || ctx == nil {
		return p.path
	}
	if key, ok := tenancy.Key(ctx); ok {
		return p.path + "/" + url.PathEscape(key)
	}

	return p.path
}

// tenantURL returns the URL of tenant key's dashboard: a path in route
// mode, and in domain mode an absolute URL with APP_URL's scheme and port.
func (p *Panel[U]) tenantURL(ctx context.Context, key string) string {
	domain := p.tenancy.Domain()
	if domain == "" {
		return p.path + "/" + url.PathEscape(key)
	}
	host := strings.Replace(domain, "{"+p.tenancy.Param()+"}", key, 1)
	scheme := "http"
	if app, err := url.Parse(config.From(ctx).App.URL); err == nil && app.Scheme != "" {
		scheme = app.Scheme
		if port := app.Port(); port != "" {
			host += ":" + port
		}
	}

	return scheme + "://" + host + p.path
}

// toTenant redirects to tenant key's dashboard.
func (p *Panel[U]) toTenant(r *web.Request, key string) *web.Response {
	target := p.tenantURL(r, key)
	if strings.HasPrefix(target, "/") {
		return web.Redirect(target)
	}

	return inertia.Location(target)
}

// resolveTenant runs requests inside the tenant their URL names, after
// checking the user may use it. A tenant that doesn't exist and one the
// user may not use both answer 404 (S17).
type resolveTenant[U any] struct{ p *Panel[U] }

func (m resolveTenant[U]) Handle(r *web.Request, next web.Next) *web.Response {
	t, err := m.p.tenancy.Resolve(r, auth.User[U](r), r.PathValue(m.p.tenancy.Param()))
	if errors.Is(err, tenancy.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if r.HasSession() {
		if last, _ := r.Session().Value[string](m.p.tenantSessionKey()); last != t.Key {
			r.Session().Put(m.p.tenantSessionKey(), t.Key)
		}
	}

	return next(r.WithContext(tenancy.WithTenant(r, t, m.p.tenancy.ForeignKey())))
}

// home answers the panel's path in a panel with tenancy: it sends the user
// to their tenant, or to the register page when they have none.
func (p *Panel[U]) home(r *web.Request) *web.Response {
	u := auth.User[U](r)
	var remembered string
	if r.HasSession() {
		remembered, _ = r.Session().Value[string](p.tenantSessionKey())
	}
	t, ok, err := p.tenancy.Default(r, u, remembered)
	if err != nil {
		return web.Fail(err)
	}
	if ok {
		return p.toTenant(r, t.Key)
	}
	if p.tenancy.RegisterForm() != nil {
		return web.Redirect(p.path + "/new")
	}

	return web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "tenancy.none")})
}

// registerTenantPage shows the form that creates a tenant.
func (p *Panel[U]) registerTenantPage(r *web.Request) *web.Response {
	form := p.tenancy.RegisterForm()
	sc := schema.Context{Context: r, Operation: schema.Create, State: schema.State{}}
	state := schema.State{}
	for _, f := range form.Fields() {
		info := f.FieldInfo(sc)
		state[info.Name] = info.Default
	}

	return p.authPage(r, "tenant.register", lang.Key("tenancy.register.title"), lang.Key("tenancy.register.subheading"),
		form, p.path+"/new", "post", lang.Key("tenancy.register.submit"), state)
}

// registerTenant creates a tenant from the form and goes to it.
func (p *Panel[U]) registerTenant(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	form := p.tenancy.RegisterForm()
	saved, res := validated(r, form, state)
	if res != nil {
		return res
	}
	t, err := p.tenancy.Register(r, auth.User[U](r), saved)
	if err != nil {
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("tenancy.register.created")))

	return p.toTenant(r, t.Key)
}

// tenantProfilePage shows the form that edits the current tenant.
func (p *Panel[U]) tenantProfilePage(r *web.Request) *web.Response {
	t, res := p.profileTenant(r)
	if res != nil {
		return res
	}
	state, err := p.tenancy.ProfileState(r, t)
	if err != nil {
		return web.Fail(err)
	}

	return p.authPage(r, "tenant.profile", lang.Key("tenancy.profile.title"), "",
		p.tenancy.ProfileForm(), p.base(r)+"/tenant-profile", "put", lang.Key("forms.save"), state)
}

// updateTenantProfile saves the current tenant's profile. The route key
// may change, so the redirect is built from the saved tenant.
func (p *Panel[U]) updateTenantProfile(r *web.Request) *web.Response {
	t, res := p.profileTenant(r)
	if res != nil {
		return res
	}
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	saved, res := validated(r, p.tenancy.ProfileForm(), state)
	if res != nil {
		return res
	}
	t, err = p.tenancy.SaveProfile(r, t, saved)
	if err != nil {
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("tenancy.profile.saved")))
	if r.HasSession() {
		r.Session().Put(p.tenantSessionKey(), t.Key)
	}
	target := p.tenantURL(r, t.Key) + "/tenant-profile"
	if p.tenancy.Domain() != "" {
		return inertia.Location(target)
	}

	return web.Redirect(target)
}

// profileTenant returns the request's tenant if the user may edit its
// profile.
func (p *Panel[U]) profileTenant(r *web.Request) (tenancy.Tenant, *web.Response) {
	t, _ := tenancy.From(r)
	if err := p.tenancy.CanEditProfile(r, auth.User[U](r), t); err != nil {
		return t, web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "auth.denied"), Err: err})
	}

	return t, nil
}

// validated validates state against form and returns the values of its
// visible, enabled fields, or the response with the errors.
func validated(r *web.Request, form *schema.Schema, state map[string]any) (schema.State, *web.Response) {
	if res := check(r, form, state); res != nil {
		return nil, res
	}
	sc := schema.Context{Context: r, Operation: schema.Create, State: state}
	saved := schema.Dehydrate(form.Entries(sc), state)
	for _, f := range form.Fields() {
		if info := f.FieldInfo(sc); info.Virtual {
			delete(saved, info.Name)
		}
	}

	return saved, nil
}

// shareTenant adds the current tenant, the switcher and the tenant menu to
// the shell's props.
func (p *Panel[U]) shareTenant(r *web.Request, u *U, shared *wire.Shared) {
	t, ok := tenancy.From(r)
	if !ok {
		return
	}
	option := func(t tenancy.Tenant) wire.TenantOption {
		return wire.TenantOption{Key: t.Key, Label: t.Label, URL: p.tenantURL(r, t.Key), AvatarURL: t.AvatarURL}
	}
	ts := &wire.TenantShared{Current: option(t), Switcher: []wire.TenantOption{}, Menu: []wire.MenuItem{}}
	list, err := p.tenancy.Tenants(r, u)
	if err != nil || len(list) == 0 {
		list = []tenancy.Tenant{t}
	}
	for _, other := range list {
		ts.Switcher = append(ts.Switcher, option(other))
	}
	ts.Searchable = len(list) > 10
	if p.tenancy.ProfileForm() != nil && p.tenancy.CanEditProfile(r, u, t) == nil {
		ts.Menu = append(ts.Menu, wire.MenuItem{Kind: wire.MenuLink, Label: string(lang.Key("tenancy.menu.profile")), URL: p.base(r) + "/tenant-profile", Icon: string(icon.Settings)})
	}
	if p.tenancy.RegisterForm() != nil {
		register := p.path + "/new"
		if p.tenancy.Domain() != "" {
			register = p.centralURL(r) + "/new"
		}
		ts.Menu = append(ts.Menu, wire.MenuItem{Kind: wire.MenuLink, Label: string(lang.Key("tenancy.menu.register")), URL: register, Icon: string(icon.Plus)})
	}
	shared.Tenant = ts
}

// centralURL returns the panel's URL on APP_URL's host, where domain mode
// serves the pages outside a tenant.
func (p *Panel[U]) centralURL(ctx context.Context) string {
	return strings.TrimRight(config.From(ctx).App.URL, "/") + p.path
}

// URL returns the URL of path in the panel and tenant serving ctx, such as
// URL(ctx, "/projects/3/edit") for "/app/acme/projects/3/edit". Outside a
// panel it returns path.
func URL(ctx context.Context, path string) string {
	c, ok := ctx.Value(currentKey{}).(current)
	if !ok || c.base == nil {
		return path
	}
	if path = strings.TrimLeft(path, "/"); path == "" {
		return c.base(ctx)
	}

	return c.base(ctx) + "/" + path
}
