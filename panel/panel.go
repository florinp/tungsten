// Package panel holds panels: a set of resources under one URL path, behind
// one access gate, with its own login, navigation, theme and locales
// (subsystems/panels.md).
package panel

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/internal/runs"
	"github.com/florinp/tungsten/internal/sign"
	"github.com/florinp/tungsten/internal/upload"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/tenancy"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

// Version is the framework's version, sent to the browser in shared props.
const Version = "0.5.1"

// Panel is an admin panel for users of type U.
type Panel[U auth.Authenticatable] struct {
	id       string
	path     string
	brand    string
	logo     string
	darkLogo string
	favicon  string

	access         func(ctx context.Context, u *U) error
	before         func(ctx context.Context, u *U, a resource.Ability) (allow, decided bool)
	strict         bool
	logoutOnDenied bool
	userDisplay    func(u *U) UserInfo

	// appLogin is the app's login route, when the panel has no login page.
	appLogin   string
	identifier string
	throttle   int
	reset      *resetConfig
	profile    bool

	mfa          *mfa.Config
	registration bool
	verification bool

	theme theme.Theme
	// locales are those set with Locales. When empty, the panel follows
	// the app's locale.
	locales      []string
	translations []fs.FS
	catalogue    *lang.Catalogue
	messages     map[string]map[string]string
	messagesHash string
	debug        bool

	// own holds what the app configured. The fields below are those
	// parts joined with the plugins', set by Check (applyPlugins).
	own     parts
	plugins []Plugin

	resources  []resource.Any
	pages      []*CustomPage
	widgets    []widget.Widget
	dashCols   int
	groups     []*NavGroup
	items      []*NavItem
	userMenu   []*MenuItem
	hooks      []hookEntry
	navUsing   func(ctx context.Context, groups []wire.NavGroup) []wire.NavGroup
	middleware []web.Middleware
	bulkLimit  int
	signer     sign.Signer
	appKey     string
	uploadDisk string

	notifications notifications
	search        globalSearch
	tenancy       tenancy.Any[U]
}

// New returns a panel with ID id, served at "/" + id. It has its own login
// page; see UseAppLogin to use the app's instead.
func New[U auth.Authenticatable](id string) *Panel[U] {
	return &Panel[U]{id: id, path: "/" + id, brand: "Admin", identifier: "email", throttle: 5, bulkLimit: 10000}
}

// Path sets the panel's URL path, such as "/admin".
func (p *Panel[U]) Path(path string) *Panel[U] {
	p.path = "/" + strings.Trim(path, "/")

	return p
}

// Brand sets the name shown at the top of the sidebar and on the login page.
func (p *Panel[U]) Brand(name string) *Panel[U] {
	p.brand = name

	return p
}

// BrandLogo shows an image instead of the brand name: light on light
// colours, dark, if given, in dark mode.
func (p *Panel[U]) BrandLogo(light string, dark ...string) *Panel[U] {
	p.logo = light
	if len(dark) > 0 {
		p.darkLogo = dark[0]
	}

	return p
}

// Favicon sets the icon of the panel's pages.
func (p *Panel[U]) Favicon(url string) *Panel[U] {
	p.favicon = url

	return p
}

// Access sets the gate every panel request passes, after the user is signed
// in. Return an error, such as auth.Deny(""), to refuse with 403.
func (p *Panel[U]) Access(fn func(ctx context.Context, u *U) error) *Panel[U] {
	p.access = fn

	return p
}

// LogoutOnDenied signs out a user the Access gate refuses and sends them to
// the login page with the denial, instead of answering 403.
func (p *Panel[U]) LogoutOnDenied() *Panel[U] {
	p.logoutOnDenied = true

	return p
}

// Before runs before every resource's Can method (ADR-010). When decided is
// true, allow is the answer and Can is not asked, such as for a
// super-admin:
//
//	Before(func(_ context.Context, u *models.User, _ resource.Ability) (bool, bool) {
//		return true, u.IsSuperAdmin
//	})
func (p *Panel[U]) Before(fn func(ctx context.Context, u *U, a resource.Ability) (allow, decided bool)) *Panel[U] {
	p.before = fn

	return p
}

// StrictAuthorization makes a resource without a Can method a startup
// error, instead of one that allows everything (ADR-010).
func (p *Panel[U]) StrictAuthorization() *Panel[U] {
	p.strict = true

	return p
}

// UserDisplay sets how the shell shows the signed-in user. By default the
// name and email come from the user's "name" and "email" JSON fields.
func (p *Panel[U]) UserDisplay(fn func(u *U) UserInfo) *Panel[U] {
	p.userDisplay = fn

	return p
}

// UserInfo is the signed-in user as the shell shows them.
type UserInfo struct {
	Name, Email, AvatarURL string
}

// UseAppLogin sends guests to the application's own login route, named
// routeName, instead of the panel's login page.
func (p *Panel[U]) UseAppLogin(routeName string) *Panel[U] {
	p.appLogin = routeName

	return p
}

// LoginIdentifier names the login form's identifier field, "email" by
// default, such as "username". auth.Attempt looks the value up in the
// column the app's auth.Session[U]{Username: ...} names, so set both.
func (p *Panel[U]) LoginIdentifier(field string) *Panel[U] {
	p.identifier = field

	return p
}

// LoginThrottle sets how many failed logins a minute one identifier may
// have from one IP address. The default is 5.
func (p *Panel[U]) LoginThrottle(perMinute int) *Panel[U] {
	p.throttle = perMinute

	return p
}

// Profile adds a profile page where users change their name, email and
// password. U needs "name" and "email" fields.
func (p *Panel[U]) Profile() *Panel[U] {
	p.profile = true

	return p
}

// Theme sets the panel's colours, radius, font and dark mode (ADR-009).
func (p *Panel[U]) Theme(t theme.Theme) *Panel[U] {
	p.theme = t

	return p
}

// Locales sets the locales users may pick, the default first, such as
// Locales("en", "de"). The panel then also sets Laravel's locale to the one
// it picks, for lang.Get and the mail and jobs its code sends.
//
// Without Locales, the panel follows Laravel's locale: APP_LOCALE, or the one
// the app's middleware chose. It is in English when it has no catalogue for it.
func (p *Panel[U]) Locales(def string, more ...string) *Panel[U] {
	p.locales = append([]string{def}, more...)

	return p
}

// Translations adds the app's catalogues: files named <locale>.json, such
// as de.json, at the root of fsys or in its lang directory. Their keys win
// over the framework's (ADR-012).
func (p *Panel[U]) Translations(fsys fs.FS) *Panel[U] {
	p.own.translations = append(p.own.translations, fsys)

	return p
}

// Resources sets the panel's resources.
func (p *Panel[U]) Resources(rs ...resource.Any) *Panel[U] {
	p.own.resources = rs

	return p
}

// Pages adds custom pages (ADR-011), served at /{panel}/pages/{slug}.
func (p *Panel[U]) Pages(ps ...*CustomPage) *Panel[U] {
	p.own.pages = append(p.own.pages, ps...)

	return p
}

// Dashboard sets the widgets on the dashboard page (subsystems/widgets.md).
// More dashboards are custom pages with Widgets.
func (p *Panel[U]) Dashboard(ws ...widget.Widget) *Panel[U] {
	p.own.widgets = ws

	return p
}

// DashboardColumns sets the dashboard grid's columns on medium screens and
// wider; the default is 2.
func (p *Panel[U]) DashboardColumns(n int) *Panel[U] {
	p.dashCols = n

	return p
}

// Middleware adds middleware that runs on the panel's pages after
// authentication and the access gate.
func (p *Panel[U]) Middleware(mw ...web.Middleware) *Panel[U] {
	p.own.middleware = append(p.own.middleware, mw...)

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

// Check registers the panel's plugins, then reports mistakes in the panel
// and its resources, and loads its catalogues.
func (p *Panel[U]) Check() error {
	var errs []error
	if err := p.applyPlugins(); err != nil {
		errs = append(errs, err)
	}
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
		if p.strict && !r.Authorizes() {
			errs = append(errs, fmt.Errorf("panel %s: resource %s has no Can method, which StrictAuthorization requires", p.id, r.Slug()))
		}
		if err := r.UsedBy(p.id, p.tenancy != nil); err != nil {
			errs = append(errs, err)
		}
		if p.tenancy != nil {
			if err := r.ScopeToTenant(p.tenancy.ForeignKey()); err != nil {
				errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
			}
		}
	}
	if p.tenancy != nil {
		if err := p.tenancy.Check(); err != nil {
			errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
		}
	}
	if err := p.checkSearch(); err != nil {
		errs = append(errs, err)
	}
	if err := p.theme.Check(); err != nil {
		errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
	}
	if p.reset != nil {
		if _, ok := any(new(U)).(mail.Recipient); !ok {
			errs = append(errs, fmt.Errorf("panel %s: PasswordReset mails users, so *%s needs a MailAddress() mail.Address method (mail.Recipient)", p.id, reflect.TypeFor[U]()))
		}
		if p.appLogin != "" {
			errs = append(errs, fmt.Errorf("panel %s: PasswordReset needs the panel's own login page, but UseAppLogin(%q) replaces it", p.id, p.appLogin))
		}
	}
	if p.mfa != nil {
		if err := p.mfa.Check(reflect.TypeFor[U]()); err != nil {
			errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
		}
		if _, ok := any(new(U)).(mail.Recipient); p.mfa.Email != nil && !ok {
			errs = append(errs, fmt.Errorf("panel %s: mfa.Email mails users their codes, so *%s needs a MailAddress() mail.Address method (mail.Recipient)", p.id, reflect.TypeFor[U]()))
		}
	}
	if p.registration {
		if err := p.checkRegistration(); err != nil {
			errs = append(errs, fmt.Errorf("panel %s: Registration creates users: %w", p.id, err))
		}
	}
	if p.verification {
		if err := checkVerification[U](); err != nil {
			errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
		}
	}
	if p.profile {
		fields, err := data.NewFieldMap[U]()
		if err != nil {
			errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
		} else {
			for _, name := range []string{"name", "email"} {
				if _, ok := fields.Field(name); !ok {
					errs = append(errs, fmt.Errorf("panel %s: the profile page edits %q, which %s has no field for", p.id, name, reflect.TypeFor[U]()))
				}
			}
		}
	}
	if err := widget.Check(p.widgets...); err != nil {
		errs = append(errs, fmt.Errorf("panel %s: dashboard: %w", p.id, err))
	}
	for _, g := range p.groups {
		if g.label == "" {
			errs = append(errs, fmt.Errorf("panel %s: a navigation group has no label", p.id))
		}
	}
	pages := map[string]bool{}
	for _, c := range p.pages {
		if pages[c.slug] {
			errs = append(errs, fmt.Errorf("panel %s: two pages use the slug %q", p.id, c.slug))
		}
		pages[c.slug] = true
		for _, err := range c.check() {
			errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
		}
	}
	errs = append(errs, p.checkHooks()...)
	errs = append(errs, p.checkNotifications()...)

	catalogue, err := lang.NewCatalogue(p.translations...)
	if err != nil {
		errs = append(errs, fmt.Errorf("panel %s: %w", p.id, err))
	} else {
		p.catalogue = catalogue
		p.messages = map[string]map[string]string{}
		for _, locale := range p.locales {
			if !catalogue.Has(locale) {
				errs = append(errs, fmt.Errorf("panel %s: the locale %q has no catalogue: add lang/%s.json through Translations", p.id, locale, locale))
			}
			p.messages[locale] = catalogue.Client(locale)
		}
		if len(p.locales) == 0 {
			for _, locale := range catalogue.Locales() {
				p.messages[locale] = catalogue.Client(locale)
			}
		}
	}
	p.messagesHash = hashOf(p.messages)

	return errors.Join(errs...)
}

// Unauthorized lists the panel's resources without a Can method, which
// allow everything to anyone the Access gate lets in. It counts the
// plugins' resources once Check has run.
func (p *Panel[U]) Unauthorized() []string {
	var slugs []string
	for _, r := range p.resources {
		if !r.Authorizes() {
			slugs = append(slugs, r.Slug())
		}
	}

	return slugs
}

// loginRoute is the name of the route guests are sent to.
func (p *Panel[U]) loginRoute() string {
	if p.appLogin != "" {
		return p.appLogin
	}

	return p.id + ".login"
}

// Routes registers the panel's routes. The tungsten package calls it from
// its Web callback.
func (p *Panel[U]) Routes(route *routing.Router, cfg *config.Config) {
	p.signer = sign.New(cfg.App.Key)
	p.appKey = cfg.App.Key
	p.debug = cfg.App.Debug

	base := route.Prefix(p.path).Name(p.id+".").Middleware(locale[U]{p}, errorPages[U]{p})
	base.Post("/-/locale", p.switchLocale).Name("internal.locale")
	base.Post("/logout", p.logout).Name("logout")
	guest := base.Middleware(guest[U]{p}, share[U]{p})
	if p.appLogin == "" {
		guest.Get("/login", p.loginPage).Name("login")
		guest.Post("/login", p.login).Name("login.store")
		if p.reset != nil {
			guest.Get("/password/forgot", p.passwordRequestPage).Name("password.request")
			guest.Post("/password/forgot", p.sendResetLink).Name("password.email")
			guest.Get("/password/reset/{token}", p.passwordResetPage).Name("password.reset")
			guest.Post("/password/reset", p.resetPassword).Name("password.update")
		}
	}
	if p.registration {
		guest.Get("/register", p.registerPage).Name("register")
		guest.Post("/register", p.register).Name("register.store")
	}
	if p.mfa != nil {
		p.mfaRoutes(base)
	}
	// Signed-in users pass the access gate, then give their second factor,
	// then verify their address, before the panel resolves a tenant.
	gates := []web.Middleware{Authenticate[U]{p}, gate[U]{p}}
	if p.mfa != nil {
		gates = append(gates, secondFactorGate[U]{p: p})
	}
	if p.verification {
		p.verificationRoutes(base.Middleware(append(slices.Clone(gates), share[U]{p})...))
		gates = append(gates, requireVerified[U]{p})
	}

	stack := append(slices.Clone(gates), share[U]{p}, stage[U]{p})
	group := base
	if p.tenancy != nil {
		// Outside a tenant: the panel's path picks the user's tenant,
		// and the register page creates one.
		home := base.Middleware(append(slices.Clone(gates), share[U]{p})...)
		home.Get("/", p.home).Name("home")
		if p.tenancy.RegisterForm() != nil {
			home.Get("/new", p.registerTenantPage).Name("tenant.register")
			home.Post("/new", p.registerTenant).Name("tenant.register.store")
		}
		if domain := p.tenancy.Domain(); domain != "" {
			group = route.Domain(domain).Prefix(p.path).Name(p.id+".").Middleware(locale[U]{p}, errorPages[U]{p})
		} else {
			group = base.Prefix("/{" + p.tenancy.Param() + "}")
		}
		stack = append(slices.Clone(gates), resolveTenant[U]{p}, share[U]{p}, stage[U]{p})
	}
	group = group.Middleware(append(stack, p.middleware...)...)
	group.Get("/", p.dashboard).Name("dashboard")
	if p.tenancy != nil && p.tenancy.ProfileForm() != nil {
		group.Get("/tenant-profile", p.tenantProfilePage).Name("tenant.profile")
		group.Put("/tenant-profile", p.updateTenantProfile).Name("tenant.profile.update")
	}
	if p.profile {
		group.Get("/profile", p.profilePage).Name("profile")
		group.Put("/profile", p.updateProfile).Name("profile.update")
	}
	for _, r := range p.resources {
		r.Register(host[U]{p}, group)
	}
	p.pageRoutes(group)
	p.notificationRoutes(group)
	p.searchRoutes(group)
	group.Post("/-/actions/run", p.runAction).Name("internal.actions.run")
	group.Post("/-/actions/mount", p.mountAction).Name("internal.actions.mount")
	// Live fields post as the user types: allow a busy form, refuse a flood.
	live := group.Middleware(middleware.Throttle{Limit: rate.PerMinute(600), Bucket: "tungsten.live"})
	live.Post("/-/eval", p.eval).Name("internal.eval")
	live.Post("/-/validate-step", p.validateStep).Name("internal.validate-step")
	live.Post("/-/options", p.options).Name("internal.options")
	live.Post("/-/uploads", p.uploadFile).Name("internal.uploads.store")
	live.Delete("/-/uploads/{token}", p.discardUpload).Name("internal.uploads.destroy")
	// Unknown URLs under the panel answer 404 inside the shell.
	group.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}

// GlobalRoutes registers routes outside the panel's path: the
// "password.reset" route that RegisterGlobalResetRoute asks for.
func (p *Panel[U]) GlobalRoutes(route *routing.Router) {
	if p.reset != nil && p.reset.global {
		route.Get("/password/reset/{token}", func(r *web.Request) *web.Response {
			return web.RedirectRoute(p.id+".password.reset", "token", r.PathValue("token"), "email", r.URL.Query().Get("email"))
		}).Name("password.reset")
	}
}

// SendsResetLinks reports whether the panel mails password reset links,
// which Laravel for Go builds from the app's "password.reset" route.
func (p *Panel[U]) SendsResetLinks() bool { return p.reset != nil }

// dashboard renders the dashboard: the widgets' grid, with each widget's
// data in a deferred prop of its own.
func (p *Panel[U]) dashboard(r *web.Request) *web.Response {
	route := p.id + ".dashboard"
	body := []wire.Node{}
	grid := widget.Grid{Columns: cmp.Or(p.dashCols, 2), Widgets: p.widgets}
	node, props, ok, err := widget.Render(widget.Context{Context: r, Panel: p.id}, r.URL.Query(), grid)
	if err != nil {
		return web.Fail(err)
	}
	if ok {
		body = append(body, node)
	}

	return resource.Render(r, wire.Page{
		Kind:        "dashboard",
		Title:       string(lang.Key("panel.dashboard")),
		Breadcrumbs: []wire.Crumb{{Label: string(lang.Key("panel.dashboard"))}},
		Actions:     []wire.Node{},
		Body:        body,
		Route:       route,
		Signature:   p.sign(r, route, "", ""),
	}, props)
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

// options handles POST /{panel}/-/options: the options of a select that
// searches on the server. Like a live change, it is bound to the signed
// page it comes from, and the resource authorizes the page again.
func (p *Panel[U]) options(r *web.Request) *web.Response {
	o, err := r.Bind[wire.OptionsRequest]()
	if err != nil {
		return web.Fail(err)
	}
	res, ok := p.verified(r, o.PageRef)
	if !ok {
		return web.Fail(errForbidden)
	}

	return res.Options(r, o)
}

// uploadForm is the multipart body of an upload: the request as JSON, and
// the file.
type uploadForm struct {
	Request string      `json:"request"`
	File    *web.Upload `json:"file"`
}

// uploadFile handles POST /{panel}/-/uploads: it stages a file for a file
// upload field (ADR-015). It is bound to the signed page the field is on,
// and the resource authorizes the page again and checks the field is
// shown to the user.
func (p *Panel[U]) uploadFile(r *web.Request) *web.Response {
	body, err := r.Bind[uploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	var u wire.UploadRequest
	if err := json.Unmarshal([]byte(body.Request), &u); err != nil || body.File == nil {
		return web.Abort(http.StatusBadRequest)
	}
	res, ok := p.verified(r, u.PageRef)
	if !ok {
		return web.Fail(errForbidden)
	}

	return res.Upload(r, u, body.File)
}

// discardUpload handles DELETE /{panel}/-/uploads/{token}: it deletes a
// staged file the user removed from the form. The token must be one this
// user was given.
func (p *Panel[U]) discardUpload(r *web.Request) *web.Response {
	s, ok := upload.From(r)
	if !ok {
		return web.Fail(errForbidden)
	}
	if err := s.Discard(r, r.PathValue("token")); err != nil {
		return web.Fail(errForbidden)
	}

	return web.NoContent()
}

// UploadDisk sets the disk file upload fields stage files on before the
// form is saved, under "tungsten-tmp/". The default is the app's default
// disk. Staged files are deleted after a day by the package's scheduled
// task.
func (p *Panel[U]) UploadDisk(name string) *Panel[U] {
	p.uploadDisk = name

	return p
}

// StagingDisk returns the name of the disk files are staged on; "" is the
// app's default disk.
func (p *Panel[U]) StagingDisk() string { return p.uploadDisk }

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
	case strings.HasSuffix(ref.Route, ".view"):
		op = schema.View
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

// userKey returns the signed-in user's ID as text, or "" for a guest.
func userKey[U auth.Authenticatable](ctx context.Context) string {
	return keyOf(auth.User[U](ctx))
}

// host is the panel as its resources see it.
type host[U auth.Authenticatable] struct{ p *Panel[U] }

func (h host[U]) ID() string                      { return h.p.id }
func (h host[U]) Path(ctx context.Context) string { return h.p.base(ctx) }
func (h host[U]) Sign(ctx context.Context, route, recordKey string, op schema.Operation) string {
	return h.p.sign(ctx, route, recordKey, op)
}
func (h host[U]) BulkLimit() int { return h.p.bulkLimit }
func (h host[U]) UserKey(ctx context.Context) string {
	return userKey[U](ctx)
}

// RelatedQuery returns the query of the panel's resource for records of
// type t, within its scope.
func (h host[U]) RelatedQuery(ctx context.Context, t reflect.Type) (*db.Query, bool) {
	for _, r := range h.p.resources {
		if r.RecordType() == t {
			if q := r.SelectQuery(ctx); q != nil {
				return q, true
			}
		}
	}

	return nil, false
}

// Before asks the panel's Before hook about the signed-in user.
func (h host[U]) Before(ctx context.Context, a resource.Ability) (allow, decided bool) {
	if h.p.before == nil {
		return false, false
	}
	u := auth.User[U](ctx)
	if u == nil {
		return false, false
	}

	return h.p.before(ctx, u, a)
}

// Any is a panel of any user type, as the tungsten package holds it.
type Any interface {
	ID() string
	Check() error
	Routes(route *routing.Router, cfg *config.Config)
	GlobalRoutes(route *routing.Router)
	SendsResetLinks() bool
	RegistersGlobalResetRoute() bool
	Unauthorized() []string
	StagingDisk() string
	PluginList() []Plugin
	CreateUser(ctx context.Context, name, email, password string) (denied, err error)
	Inventory(ctx context.Context) Inventory
	// HasDatabaseNotifications reports whether the panel shows the bell.
	HasDatabaseNotifications() bool
	// OwnsNotifications reports whether the signed-in user is the user
	// with key user, for the private channel of their notifications.
	OwnsNotifications(r *web.Request, user string) bool
	// RunPart, RunDone and RunCleanup run the jobs of a queued action
	// started in the panel.
	RunPart(ctx context.Context, run runs.Run, n int, after string) (next string, more bool, err error)
	RunDone(ctx context.Context, run runs.Run, failed error) error
	RunCleanup(ctx context.Context, run runs.Run) error
	// HasMFA reports whether the panel has multi-factor authentication,
	// whose table the package then migrates.
	HasMFA() bool
	// TenantScopes describes, in a panel with tenancy, how each resource
	// is scoped to the tenant, by slug; it is nil without tenancy.
	TenantScopes() map[string]string
	// RenderExpired answers an Inertia visit to the panel that failed CSRF
	// protection, or returns nil; the package calls it from app.Errors.
	RenderExpired(r *web.Request, err error) *web.Response
}
