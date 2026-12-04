package panel

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/url"
	"path"
	"reflect"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// resetConfig is how the panel resets passwords.
type resetConfig struct {
	// global registers the app-wide "password.reset" route.
	global bool
}

// PasswordReset adds "Forgot your password?" to the login page: users ask
// for a link by email and choose a new password (ADR-010). *U must
// implement mail.Recipient.
//
// Laravel for Go builds every reset link from the app's route named
// "password.reset". Register one, or call RegisterGlobalResetRoute; the
// app fails at startup if neither is there.
func (p *Panel[U]) PasswordReset() *Panel[U] {
	if p.reset == nil {
		p.reset = &resetConfig{}
	}

	return p
}

// RegisterGlobalResetRoute registers the app's "password.reset" route at
// /password/reset/{token}, sending users on to this panel's reset page. Use
// it when the app has no reset page of its own. It turns PasswordReset on.
func (p *Panel[U]) RegisterGlobalResetRoute() *Panel[U] {
	p.PasswordReset()
	p.reset.global = true

	return p
}

// RegistersGlobalResetRoute reports whether the panel registers the app's
// "password.reset" route.
func (p *Panel[U]) RegistersGlobalResetRoute() bool { return p.reset != nil && p.reset.global }

// authPage renders an auth page of kind: a form, then links under it.
func (p *Panel[U]) authPage(r *web.Request, kind string, title, subheading lang.Text, s *schema.Schema, action, method string, submit lang.Text, state map[string]any, links ...wire.LinkProps) *web.Response {
	node, err := p.formNode(r, s, action, method, submit, state)
	if err != nil {
		return web.Fail(err)
	}
	if kind == "auth.profile" || kind == "tenant.profile" {
		// Profiles are edited like records, so leaving one with changes
		// asks first.
		props := node.Props.(wire.FormProps)
		props.Unguarded = false
		node.Props = props
	}
	body := []wire.Node{node}
	for i, l := range links {
		body = append(body, wire.Node{ID: fmt.Sprintf("link.%d", i), Type: "link", Props: l})
	}

	return p.simplePage(r, kind, title, subheading, body, state)
}

// formNode renders the form s, which submits to action. Auth forms are
// short, so they don't ask before the user leaves them.
func (p *Panel[U]) formNode(r *web.Request, s *schema.Schema, action, method string, submit lang.Text, state map[string]any) (wire.Node, error) {
	sc := schema.Context{Context: r, Operation: schema.Create, State: state}
	children, err := s.Nodes(sc)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{ID: s.ID(), Type: "form", Props: wire.FormProps{Action: action, Method: method, SubmitLabel: string(submit), Unguarded: true}, Children: children}, nil
}

// simplePage renders a page of kind with body; state is the state of the
// form in it, if any.
func (p *Panel[U]) simplePage(r *web.Request, kind string, title, subheading lang.Text, body []wire.Node, state map[string]any) *web.Response {
	page := wire.Page{
		Kind:        kind,
		Title:       string(title),
		Subheading:  string(subheading),
		Breadcrumbs: []wire.Crumb{},
		Actions:     []wire.Node{},
		Body:        body,
	}
	if kind == "auth.profile" || kind == "tenant.profile" {
		page.Breadcrumbs = []wire.Crumb{{Label: string(title)}}
	}
	var props inertia.Props
	if state != nil {
		props = inertia.Props{"data.record": state}
	}

	return resource.Render(r, page, props)
}

// check validates state against the form s, with the request's locale.
func check(r *web.Request, s *schema.Schema, state map[string]any) *web.Response {
	sc := schema.Context{Context: r, Operation: schema.Create, State: state}
	var fields []validate.Field
	for _, e := range s.Entries(sc) {
		if !e.Active() {
			continue
		}
		fields = append(fields, validate.Field{Path: e.Path, Label: e.Info.Label, Required: e.Required, Rules: e.Info.Rules, Messages: e.Info.Messages, Scope: e.Scope})
	}
	errs, err := validate.Validate(r, fields, state)
	if err != nil {
		return web.Fail(err)
	}
	if len(errs) > 0 {
		return web.InvalidErrors(errs)
	}

	return nil
}

func text(state map[string]any, name string) string {
	s, _ := state[name].(string)

	return s
}

func (p *Panel[U]) loginForm() *schema.Schema {
	id := form.TextInput(p.identifier).Required().Autofocus().Autocomplete("username")
	if p.identifier == "email" {
		id = id.Email().Label(lang.Key("auth.fields.email"))
	} else {
		id = id.Label(lang.Key("auth.fields.username"))
	}

	return schema.New("form").Components(
		id,
		form.TextInput("password").Password().Revealable().Required().Autocomplete("current-password").Label(lang.Key("auth.fields.password")),
		form.Checkbox("remember").Label(lang.Key("auth.fields.remember")),
	)
}

func (p *Panel[U]) loginPage(r *web.Request) *web.Response {
	var links []wire.LinkProps
	if p.reset != nil {
		links = append(links, wire.LinkProps{Label: string(lang.Key("auth.login.forgot")), URL: p.path + "/password/forgot"})
	}
	if p.registration {
		links = append(links, wire.LinkProps{Label: string(lang.Key("auth.login.register")), URL: p.path + "/register"})
	}

	return p.authPage(r, "auth.login", lang.Key("auth.login.heading", lang.Args{"brand": p.brand}), "",
		p.loginForm(), p.path+"/login", "post", lang.Key("auth.login.submit"),
		map[string]any{p.identifier: "", "password": "", "remember": false}, links...)
}

// login handles POST /{panel}/login. Attempts are counted per identifier
// and IP address before the password is checked, atomically, so parallel
// requests can't all slip under the limit; a successful sign-in clears the
// count. Past the limit the form says how long to wait.
func (p *Panel[U]) login(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	if res := check(r, p.loginForm(), state); res != nil {
		return res
	}
	login := text(state, p.identifier)
	remember, _ := state["remember"].(bool)

	key := "tungsten.login:" + p.id + ":" + strings.ToLower(login) + "|" + r.IP()
	limit := rate.PerMinute(p.throttle)
	if _, err := rate.Attempt(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On(p.identifier, lang.T(r, "auth.login.throttled")))
		}
		return web.Fail(err)
	}
	// The user is signed in only once the password, and the code when
	// they have MFA, are right (ADR-010 Part 3).
	u, err := auth.Validate[U](r, login, text(state, "password"))
	if err != nil {
		return web.Fail(err)
	}
	if u == nil {
		return web.Invalid(p.identifier, lang.T(r, "auth.login.failed"))
	}
	if err := rate.Clear(r, key); err != nil {
		r.Report(err)
	}
	if err := p.allowed(r, u); err != nil {
		return web.Invalid(p.identifier, lang.T(r, "auth.denied"))
	}
	if p.mfa != nil {
		st, err := mfa.Load(r, keyOf(u))
		if err != nil {
			return web.Fail(err)
		}
		if st.Enabled() {
			return p.startChallenge(r, u, st, remember)
		}
	}
	if err := auth.Login(r, u, remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended(p.path)
}

// logout handles POST /{panel}/logout.
func (p *Panel[U]) logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute(p.loginRoute())
}

func emailForm() *schema.Schema {
	return schema.New("form").Components(
		form.TextInput("email").Email().Required().Autofocus().Autocomplete("email").Label(lang.Key("auth.fields.email")),
	)
}

func (p *Panel[U]) backToLogin() wire.LinkProps {
	return wire.LinkProps{Label: string(lang.Key("auth.back-to-login")), URL: p.path + "/login"}
}

func (p *Panel[U]) passwordRequestPage(r *web.Request) *web.Response {
	return p.authPage(r, "auth.password-request", lang.Key("auth.password-request.title"), lang.Key("auth.password-request.description"),
		emailForm(), p.path+"/password/forgot", "post", lang.Key("auth.password-request.submit"),
		map[string]any{"email": ""}, p.backToLogin())
}

// sendResetLink handles POST /{panel}/password/forgot. It answers the same
// whether or not the address has an account, so the form can't be used to
// find out who has one.
func (p *Panel[U]) sendResetLink(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	if res := check(r, emailForm(), state); res != nil {
		return res
	}
	email := text(state, "email")
	if _, err := rate.Attempt(r, "tungsten.password:"+p.id+":"+r.IP(), rate.PerMinute(p.throttle)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", lang.T(r, "auth.password-request.throttled")))
		}
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, email, func(ctx context.Context, u *U, link string) error {
		token, err := tokenOf(link)
		if err != nil {
			return err
		}
		to, err := urls.Route(ctx, p.id+".password.reset", "token", token, "email", email)
		if err != nil {
			return err
		}
		return mail.To(any(u).(mail.Recipient)).Send(ctx, resetMail(ctx, to))
	})
	if err != nil {
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("auth.password-request.sent")))

	return web.RedirectRoute(p.id + ".password.request")
}

// tokenOf returns the token in a link to the "password.reset" route, whose
// path ends in it.
func tokenOf(link string) (string, error) {
	u, err := url.Parse(link)
	if err != nil {
		return "", err
	}
	token, err := url.PathUnescape(path.Base(u.Path))
	if err != nil || token == "" || token == "/" || token == "." {
		return "", fmt.Errorf("panel: the password.reset route %q does not end in {token}", link)
	}

	return token, nil
}

// ResetPasswordMail is the password reset email a panel sends.
type ResetPasswordMail struct {
	// URL is the link to the panel's reset page.
	URL string
	// Subject and the other texts are in the locale of the request that
	// asked for the link.
	Subject, Intro, Action, Expires, Ignore string
}

// Build returns the email.
func (m ResetPasswordMail) Build() mail.Message {
	link := html.EscapeString(m.URL)
	body := "<p>" + html.EscapeString(m.Intro) + "</p>" +
		`<p><a href="` + link + `">` + html.EscapeString(m.Action) + "</a></p>" +
		"<p>" + html.EscapeString(m.Expires) + "</p>" +
		"<p>" + html.EscapeString(m.Ignore) + "</p>"
	text := m.Intro + "\n\n" + m.Action + ": " + m.URL + "\n\n" + m.Expires + "\n\n" + m.Ignore + "\n"

	return mail.Message{Subject: m.Subject, HTML: body, Text: text}
}

func resetMail(ctx context.Context, to string) ResetPasswordMail {
	return ResetPasswordMail{
		URL:     to,
		Subject: lang.T(ctx, "auth.password-reset.mail.subject"),
		Intro:   lang.T(ctx, "auth.password-reset.mail.intro"),
		Action:  lang.T(ctx, "auth.password-reset.mail.action"),
		Expires: lang.T(ctx, "auth.password-reset.mail.expires", lang.Args{"minutes": 60}),
		Ignore:  lang.T(ctx, "auth.password-reset.mail.ignore"),
	}
}

func resetForm() *schema.Schema {
	return schema.New("form").Components(
		form.Hidden("token"),
		form.TextInput("email").Email().Required().Autocomplete("email").Label(lang.Key("auth.fields.email")),
		form.TextInput("password").Password().Revealable().Required().MinLength(8).Confirmed().Autofocus().Autocomplete("new-password").Label(lang.Key("auth.fields.new_password")),
		form.TextInput("password_confirmation").Password().Required().Dehydrated(false).Autocomplete("new-password").Label(lang.Key("auth.fields.password_confirmation")),
	)
}

func (p *Panel[U]) passwordResetPage(r *web.Request) *web.Response {
	state := map[string]any{"token": r.PathValue("token"), "email": r.URL.Query().Get("email"), "password": "", "password_confirmation": ""}

	return p.authPage(r, "auth.password-reset", lang.Key("auth.password-reset.title"), "",
		resetForm(), p.path+"/password/reset", "post", lang.Key("auth.password-reset.submit"), state, p.backToLogin())
}

// resetPassword handles POST /{panel}/password/reset. It does not sign the
// user in: they sign in with the new password, which also passes the
// panel's Access gate.
func (p *Panel[U]) resetPassword(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	if res := check(r, resetForm(), state); res != nil {
		return res
	}
	if _, err := auth.ResetPassword[U](r, text(state, "email"), text(state, "token"), text(state, "password")); err != nil {
		if _, ok := errors.AsType[*web.InputError](err); ok {
			return web.Invalid("email", lang.T(r, "auth.password-reset.invalid"))
		}
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("auth.password-reset.done")))

	return web.RedirectRoute(p.id + ".login")
}

// nameField, emailField and the password fields are shared by the
// profile and registration forms, so both validate alike.
func nameField() *form.TextInputField {
	return form.TextInput("name").Required().MaxLength(255).Autocomplete("name").Label(lang.Key("auth.fields.name"))
}

func emailField() *form.TextInputField {
	return form.TextInput("email").Email().Required().MaxLength(255).Autocomplete("email").Label(lang.Key("auth.fields.email"))
}

func newPasswordField() *form.TextInputField {
	return form.TextInput("password").Password().Revealable().MinLength(8).Confirmed().Autocomplete("new-password")
}

func confirmationField() *form.TextInputField {
	return form.TextInput("password_confirmation").Password().Dehydrated(false).Autocomplete("new-password").Label(lang.Key("auth.fields.password_confirmation"))
}

func (p *Panel[U]) profileForm() *schema.Schema {
	return schema.New("form").Components(
		layout.Section(lang.Key("auth.profile.details")).Schema(nameField(), emailField()),
		layout.Section(lang.Key("auth.profile.password")).Description(lang.Key("auth.profile.password-description")).Schema(
			form.TextInput("current_password").Password().RequiredWhen(cond.Field("password").Filled()).Dehydrated(false).Autocomplete("current-password").Label(lang.Key("auth.fields.current_password")),
			newPasswordField().Label(lang.Key("auth.fields.new_password")),
			confirmationField(),
		),
	)
}

func (p *Panel[U]) profileState(u *U) map[string]any {
	info := p.shellUser(u)

	return map[string]any{"name": info.Name, "email": info.Email, "current_password": "", "password": "", "password_confirmation": ""}
}

func (p *Panel[U]) profilePage(r *web.Request) *web.Response {
	var links []wire.LinkProps
	if p.mfa != nil {
		links = append(links, wire.LinkProps{Label: lang.T(r, "auth.mfa.setup.title"), URL: p.path + "/mfa/setup"})
	}

	return p.authPage(r, "auth.profile", lang.Key("auth.profile.title"), "",
		p.profileForm(), p.base(r)+"/profile", "put", lang.Key("auth.profile.submit"), p.profileState(auth.User[U](r)), links...)
}

// updateProfile handles PUT /{panel}/profile: the name, and the email and
// password, which change only with the current password, so somebody at
// an unlocked screen can't take the account over.
func (p *Panel[U]) updateProfile(r *web.Request) *web.Response {
	u := auth.User[U](r)
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	if res := check(r, p.profileForm(), state); res != nil {
		return res
	}
	fields, err := data.NewFieldMap[U]()
	if err != nil {
		return web.Fail(err)
	}
	nameColumn, _ := fields.Field("name")
	emailColumn, _ := fields.Field("email")
	key := fields.Key()
	email := text(state, "email")
	id := reflect.ValueOf(u).Elem().FieldByIndex(key.Index).Interface()
	taken, err := model.Query[U]().Where(emailColumn.Column, "=", email).Where(key.Column, "!=", id).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("email", lang.T(r, "auth.profile.email-taken"))
	}
	password := text(state, "password")
	emailChanged := email != fmt.Sprint(reflect.ValueOf(u).Elem().FieldByIndex(emailColumn.Index).Interface())
	if (password != "" || emailChanged) && !auth.CheckPassword(r, text(state, "current_password")) {
		return web.Invalid("current_password", lang.T(r, "auth.profile.current-password-wrong"))
	}

	values := db.Values{nameColumn.Column: text(state, "name"), emailColumn.Column: email}
	// A new address is unverified until the user opens the link sent to it.
	changed := p.verification && emailChanged
	if changed {
		column, unverified, _ := verifiedColumn[U]()
		values[column] = unverified
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		return model.Update(ctx, u, values)
	})
	if err != nil {
		return web.Fail(err)
	}
	if changed {
		if err := p.sendVerificationLink(r, u); err != nil {
			r.Report(err)
		}
	}
	if password != "" {
		if err := auth.UpdatePassword(r, password); err != nil {
			return web.Fail(err)
		}
	}
	notify.Flash(r, notify.Success(lang.Key("auth.profile.saved")))

	return web.Redirect(p.base(r) + "/profile")
}
