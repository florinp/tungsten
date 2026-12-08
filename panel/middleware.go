package panel

import (
	"context"
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/internal/upload"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/tenancy"
	"github.com/florinp/tungsten/wire"
)

// Authenticate sends guests to the panel's login page, after saving the URL
// they asked for so the login returns them to it. Requests that expect JSON
// get 401. A guest whose password was right but who still owes a second
// factor goes to the code challenge instead.
//
// The panel applies it to its own pages. Apps can put it on their own routes
// to send guests to a panel's login instead of the route named "login". It
// does not run the panel's Access gate.
type Authenticate[U auth.Authenticatable] struct{ Panel *Panel[U] }

func (m Authenticate[U]) Handle(r *web.Request, next web.Next) *web.Response {
	if auth.User[U](r) != nil {
		return next(r)
	}
	if r.ExpectsJSON() {
		return web.Fail(auth.ErrUnauthenticated)
	}
	if r.Method == http.MethodGet && r.HasSession() {
		r.Session().Put(intendedKey, r.FullURL())
	}
	// A sign-in whose password was right still owes its code.
	if _, ok := m.Panel.pending(r); ok {
		return web.Redirect(m.Panel.path + "/mfa/challenge")
	}

	return web.RedirectRoute(m.Panel.loginRoute())
}

// intendedKey is the session key auth.RedirectIntended reads.
const intendedKey = "url.intended"

// guest sends signed-in users from the login pages to the dashboard.
type guest[U auth.Authenticatable] struct{ p *Panel[U] }

func (m guest[U]) Handle(r *web.Request, next web.Next) *web.Response {
	if auth.User[U](r) != nil {
		return web.Redirect(m.p.path)
	}

	return next(r)
}

// gate refuses users the panel's Access function denies, with 403 on every
// panel URL, or by signing them out when LogoutOnDenied is set.
type gate[U auth.Authenticatable] struct{ p *Panel[U] }

func (m gate[U]) Handle(r *web.Request, next web.Next) *web.Response {
	if err := m.p.allowed(r, auth.User[U](r)); err != nil {
		if m.p.logoutOnDenied && !r.ExpectsJSON() {
			if err := auth.Logout(r); err != nil {
				return web.Fail(err)
			}
			notify.Flash(r, notify.Danger(lang.Key("auth.denied")))
			return web.RedirectRoute(m.p.loginRoute())
		}
		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "auth.denied"), Err: err})
	}

	return next(r)
}

func (p *Panel[U]) allowed(ctx context.Context, u *U) error {
	if p.access == nil || u == nil {
		return nil
	}

	return p.access(ctx, u)
}

// locale picks the request's locale and puts it in the context, for
// lang.T and the labels the panel sends.
type locale[U auth.Authenticatable] struct{ p *Panel[U] }

func (m locale[U]) Handle(r *web.Request, next web.Next) *web.Response {
	ctx := context.WithValue(lang.WithLocale(r, m.p.catalogue, m.p.localeOf(r)), currentKey{}, current{id: m.p.id, base: m.p.base, plugin: m.p.plugin})
	ctx = notify.WithPanel(ctx, m.p.id)

	return next(r.WithContext(ctx))
}

// share adds the shell's props: the panel, its navigation, the user, the
// locale, the theme and the framework's strings. It also puts the dark-mode
// policy, the text direction and the font stylesheet in the page's head,
// for the no-flash head script.
// stage gives the request the signed-in user's upload stage, which file
// upload fields stage and verify files with (ADR-015).
type stage[U auth.Authenticatable] struct{ p *Panel[U] }

func (m stage[U]) Handle(r *web.Request, next web.Next) *web.Response {
	s := upload.New(m.p.appKey, m.p.id, m.p.uploadDisk, userKey[U](r))

	return next(r.WithContext(upload.With(r, s)))
}

type share[U auth.Authenticatable] struct{ p *Panel[U] }

func (m share[U]) Handle(r *web.Request, next web.Next) *web.Response {
	m.p.shareShell(r)

	return next(r)
}

func (p *Panel[U]) shareShell(r *web.Request) {
	code := lang.Locale(r)
	th := p.theme.Wire()
	base := p.base(r)
	links := wire.AuthLinks{Logout: p.path + "/logout"}
	// Outside a tenant, a panel with tenancy has no pages to link to.
	_, inTenant := tenancy.From(r)
	outside := p.tenancy != nil && !inTenant
	if p.profile && !outside {
		links.Profile = base + "/profile"
	}
	if p.mfa != nil {
		links.MFA = p.path + "/mfa/setup"
	}
	shared := wire.Shared{
		Protocol:   wire.Protocol,
		Version:    Version,
		Panel:      wire.Panel{ID: p.id, Path: base, Brand: p.brand, Logo: p.logo, DarkLogo: p.darkLogo, Favicon: p.favicon},
		Navigation: []wire.NavGroup{},
		UserMenu:   []wire.MenuItem{},
		Auth:       links,
		Locale:     p.localeProp(code),
		Theme:      th,
	}
	// A user the Access gate refuses, who still owes a second factor, or
	// whose address isn't verified sees no navigation.
	u := auth.User[U](r)
	signedIn := u != nil && p.allowed(r, u) == nil && (!p.verification || emailVerified(u))
	if signedIn && p.mfa != nil {
		need, err := p.secondFactor(r, u)
		signedIn = err == nil && need == ""
	}
	if hooks := p.renderHooks(r, p.hookPage(r), !signedIn); len(hooks) > 0 {
		shared.Hooks = hooks
	}
	if signedIn && !outside {
		shared.Navigation = p.navigation(r)
		shared.UserMenu = p.menu(r)
		shared.User = p.shellUser(u)
		p.shareNotifications(r, &shared)
		p.shareSearch(r, &shared)
		if p.tenancy != nil {
			p.shareTenant(r, u, &shared)
		}
		if p.hasBadges() {
			inertia.Share(r, "tungsten.badges", inertia.Defer(func(context.Context) (map[string]wire.Badge, error) {
				return p.badges(r), nil
			}, "badges"))
		}
	}
	inertia.Share(r, "tungsten", lang.Localize(r, sharedProps(shared)))
	// The strings change only with the locale and the framework's version,
	// so they go once per session.
	inertia.Share(r, "tungsten.messages", inertia.Once(p.messages[code]).As("tungsten.messages:"+code+":"+p.messagesHash))

	h := head.Head{Meta: map[string]string{"tungsten-dark-mode": string(th.DarkMode), "tungsten-dir": shared.Locale.Dir, "tungsten-locale": code}}
	if p.theme.Font.URL != "" {
		h.Links = []head.Link{{Rel: "stylesheet", Href: p.theme.Font.URL}}
	}
	if p.favicon != "" {
		h.Icons = []head.Icon{{Href: p.favicon}}
	}
	head.Merge(r, h)
}

// sharedProps is Shared without its messages, badges and unread count,
// which travel as their own props.
func sharedProps(s wire.Shared) map[string]any {
	encoded, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	var out map[string]any
	if err := json.Unmarshal(encoded, &out); err != nil {
		panic(err)
	}
	delete(out, "messages")
	delete(out, "badges")
	delete(out, "unread")

	return out
}

func (p *Panel[U]) localeProp(code string) wire.Locale {
	l := wire.Locale{Code: code, Dir: p.catalogue.Dir(code), Available: []wire.LocaleOption{}}
	if len(p.locales) > 1 {
		l.SwitchURL = p.path + "/-/locale"
		for _, c := range p.locales {
			l.Available = append(l.Available, wire.LocaleOption{Code: c, Label: p.catalogue.Name(c)})
		}
	}

	return l
}

// shellUser returns the signed-in user as the shell shows them: through
// UserDisplay, or from the user's "name" and "email" JSON fields.
func (p *Panel[U]) shellUser(u *U) *wire.User {
	if u == nil {
		return nil
	}
	if p.userDisplay != nil {
		info := p.userDisplay(u)
		return &wire.User{Name: info.Name, Email: info.Email, AvatarURL: info.AvatarURL}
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

// errorPages renders the panel's error responses as panel pages, inside the
// shell, instead of the app's error page. Laravel's Registrar.Errors runs
// outside the Inertia middleware, so the panel does it here. Validation
// errors, JSON requests and, in debug mode, server errors pass through.
type errorPages[U auth.Authenticatable] struct{ p *Panel[U] }

func (m errorPages[U]) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil || r.ExpectsJSON() {
		return res
	}
	err := res.Cause()
	if err == nil {
		return res
	}
	if _, ok := errors.AsType[*web.InputError](err); ok {
		return res
	}
	if _, ok := errors.AsType[interface {
		error
		web.Responder
	}](err); ok {
		return res
	}
	status := web.StatusOf(err)
	if status >= 500 && config.From(r).App.Debug {
		return res
	}
	if status == http.StatusUnauthorized {
		return res
	}

	return m.p.errorPage(r, status, err)
}

// RenderExpired answers an Inertia visit to the panel whose CSRF token
// no longer matches the session's, such as a form left open while the
// session expired: it sends the user back to the page, which loads a fresh
// token, with a notification that the page expired. It returns nil for
// any other error or request. Laravel for Go checks the token before the
// panel's middleware runs, so the package calls it from app.Errors rather
// than errorPages; a JSON request gets the framework's 403 and its
// X-CSRF-Error header.
func (p *Panel[U]) RenderExpired(r *web.Request, err error) *web.Response {
	if !errors.Is(err, middleware.ErrCSRFTokenMismatch) || r.Header.Get("X-Inertia") == "" || !r.RouteIs(p.id+".*") || !r.HasSession() {
		return nil
	}
	r = r.WithContext(lang.WithLocale(r, p.catalogue, p.localeOf(r)))
	notify.Flash(r, notify.Danger(lang.Key("errors.expired")))

	// 303, so the browser follows it with a GET whatever the visit's
	// method: Inertia's middleware, which would turn a 302 into a 303,
	// hasn't run.
	return web.Back().WithStatus(http.StatusSeeOther)
}

func (p *Panel[U]) errorPage(r *web.Request, status int, err error) *web.Response {
	key := "errors." + strconv.Itoa(status)
	if _, ok := p.catalogue.Message(lang.Locale(r), key+".title"); !ok {
		key = "errors.500"
		if status < 500 {
			key = "errors.404"
		}
	}
	message := lang.T(r, key+".message")
	if e, ok := errors.AsType[*web.Error](err); ok && e.Message != "" && status < 500 {
		message = e.Message
	}
	p.shareShell(r)
	page := wire.Page{
		Kind:        "error",
		Title:       lang.T(r, key+".title"),
		Breadcrumbs: []wire.Crumb{},
		Actions:     []wire.Node{},
		Body: []wire.Node{{ID: "error", Type: "error", Props: wire.ErrorProps{
			Status: status, Title: lang.T(r, key+".title"), Message: message, HomeURL: p.base(r),
		}}},
	}

	return resource.Render(r, page, nil).WithStatus(status)
}

// hashOf returns a short hash of v's JSON, for Once keys.
func hashOf(v any) string {
	encoded, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(encoded)

	return strconv.FormatUint(uint64(sum[0])<<24|uint64(sum[1])<<16|uint64(sum[2])<<8|uint64(sum[3]), 36)
}
