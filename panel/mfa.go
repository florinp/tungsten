package panel

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// MFA turns on multi-factor authentication (ADR-010 Part 3): users may
// set up the methods opts name, sign-in asks for a code after the
// password, and mfa.Required makes users set one up first.
//
//	MFA(mfa.App(), mfa.Email(), mfa.Required())
//
// Email codes need *U to implement mail.Recipient.
func (p *Panel[U]) MFA(opts ...mfa.Option) *Panel[U] {
	p.mfa = mfa.New(opts...)

	return p
}

// HasMFA reports whether the panel has multi-factor authentication.
func (p *Panel[U]) HasMFA() bool { return p.mfa != nil }

// Session keys of the sign-in's second step.
const (
	// mfaPendingKey holds a sign-in whose password was right and whose
	// code is still to come. The user is not signed in until it is.
	mfaPendingKey = "tungsten.mfa.pending"
	// mfaPassedKey holds the key of the user who gave a code in this
	// session. The app has one guard, so a user signed in through
	// another panel or the app's own login has not.
	mfaPassedKey = "tungsten.mfa.passed"
	// mfaSetupKey holds the encrypted secret of an app being set up.
	mfaSetupKey = "tungsten.mfa.setup"
	// mfaEmailSentKey holds the key of the user who was sent a code to
	// turn email codes on.
	mfaEmailSentKey = "tungsten.mfa.email-sent"
)

// pendingTTL is how long the code may take after the password.
const pendingTTL = 5 * time.Minute

type pendingLogin struct {
	User     string `json:"user"`
	Panel    string `json:"panel"`
	Remember bool   `json:"remember"`
	Expires  int64  `json:"expires"`
}

// pending returns the session's sign-in awaiting a code, if it is this
// panel's and hasn't expired.
func (p *Panel[U]) pending(r *web.Request) (pendingLogin, bool) {
	if p.mfa == nil || !r.HasSession() {
		return pendingLogin{}, false
	}
	pl, ok := r.Session().Value[pendingLogin](mfaPendingKey)
	if !ok || pl.Panel != p.id || pl.User == "" || date.Now(r).Unix() > pl.Expires {
		return pendingLogin{}, false
	}

	return pl, true
}

// mfaKey is the key recovery codes and email codes are hashed with.
func (p *Panel[U]) mfaKey() []byte { return []byte("tungsten.mfa:" + p.appKey) }

// keyOf returns u's primary key as text.
func keyOf[U any](u *U) string {
	if u == nil {
		return ""
	}
	field, err := model.KeyField(reflect.TypeFor[U]())
	if err != nil {
		return ""
	}

	return fmt.Sprint(reflect.ValueOf(u).Elem().FieldByIndex(field.Index).Interface())
}

// secondFactor is what a signed-in user still owes the panel before
// using it: nothing, a code ("challenge") or a method ("setup").
func (p *Panel[U]) secondFactor(r *web.Request, u *U) (string, error) {
	if p.mfa == nil || u == nil {
		return "", nil
	}
	key := keyOf(u)
	if r.HasSession() {
		if passed, _ := r.Session().Value[string](mfaPassedKey); passed != "" && passed == key {
			return "", nil
		}
	}
	st, err := mfa.Load(r, key)
	switch {
	case err != nil:
		return "", err
	case st.Enabled():
		return "challenge", nil
	case p.mfa.Requires(r, u):
		return "setup", nil
	}

	return "", nil
}

// secondFactorGate sends signed-in users who owe a code to the challenge,
// and users who must set up a method to the setup page, from every panel
// URL. Requests that expect JSON get 403. On the setup pages, setup lets
// users without a method through.
type secondFactorGate[U any] struct {
	p     *Panel[U]
	setup bool
}

func (m secondFactorGate[U]) Handle(r *web.Request, next web.Next) *web.Response {
	need, err := m.p.secondFactor(r, auth.User[U](r))
	if err != nil {
		return web.Fail(err)
	}
	if need == "" || (m.setup && need == "setup") {
		return next(r)
	}
	if r.ExpectsJSON() {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "auth.mfa.required")})
	}
	if r.Method == http.MethodGet && r.HasSession() {
		r.Session().Put(intendedKey, r.FullURL())
	}

	return web.Redirect(m.p.path + "/mfa/" + need)
}

// mfaRoutes registers the challenge and the pages that set up and turn
// off methods.
func (p *Panel[U]) mfaRoutes(base *routing.Router) {
	// The challenge serves sign-ins awaiting a code, which aren't signed
	// in yet, and signed-in users who haven't given a code this session.
	challenge := base.Middleware(share[U]{p})
	challenge.Get("/mfa/challenge", p.challengePage).Name("mfa.challenge")
	challenge.Post("/mfa/challenge", p.challenge).Name("mfa.challenge.store")
	challenge.Post("/mfa/challenge/email", p.sendChallengeEmail).Name("mfa.challenge.email")

	setup := base.Middleware(authenticate[U]{p}, gate[U]{p}, secondFactorGate[U]{p: p, setup: true}, share[U]{p})
	setup.Get("/mfa/setup", p.mfaPage).Name("mfa.setup")
	setup.Get("/mfa/continue", p.mfaContinue).Name("mfa.continue")
	if p.mfa.App != nil {
		setup.Get("/mfa/app", p.appSetupPage).Name("mfa.app")
		setup.Post("/mfa/app", p.confirmApp).Name("mfa.app.store")
		if p.mfa.App.RecoveryCodes > 0 {
			setup.Get("/mfa/recovery-codes", p.regeneratePage).Name("mfa.recovery-codes")
			setup.Post("/mfa/recovery-codes", p.regenerate).Name("mfa.recovery-codes.store")
		}
	}
	if p.mfa.Email != nil {
		setup.Get("/mfa/email", p.emailSetupPage).Name("mfa.email")
		setup.Post("/mfa/email/send", p.sendSetupEmail).Name("mfa.email.send")
		setup.Post("/mfa/email", p.confirmEmail).Name("mfa.email.store")
	}
	setup.Get("/mfa/disable/{method}", p.disablePage).Name("mfa.disable")
	setup.Post("/mfa/disable/{method}", p.disable).Name("mfa.disable.store")
}

// startChallenge is the sign-in's second step for u, whose password was
// right: it keeps the sign-in in the session, sends an email code when
// that is the user's method, and shows the challenge.
func (p *Panel[U]) startChallenge(r *web.Request, u *U, st mfa.State, remember bool) *web.Response {
	key := keyOf(u)
	r.Session().Put(mfaPendingKey, pendingLogin{User: key, Panel: p.id, Remember: remember, Expires: date.Now(r).Add(pendingTTL).Unix()})
	if !st.App && st.Email {
		if err := p.sendEmailCode(r, u, key); err != nil && !isThrottled(err) {
			return web.Fail(err)
		}
	}

	return web.Redirect(p.path + "/mfa/challenge")
}

// challenger returns the user the challenge is for: the signed-in user,
// or the sign-in awaiting a code.
func (p *Panel[U]) challenger(r *web.Request) (*U, string, *pendingLogin, error) {
	if u := auth.User[U](r); u != nil {
		return u, keyOf(u), nil, nil
	}
	pl, ok := p.pending(r)
	if !ok {
		return nil, "", nil, nil
	}
	u, err := model.Find[U](r, pl.User)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, "", nil, nil
		}
		return nil, "", nil, err
	}

	return &u, pl.User, &pl, nil
}

// methods returns the methods the user may answer the challenge with, in
// order of preference.
func (p *Panel[U]) methods(st mfa.State) []string {
	var out []string
	if p.mfa.App != nil && st.App {
		out = append(out, "app")
	}
	if p.mfa.Email != nil && st.Email {
		out = append(out, "email")
	}
	if p.mfa.App != nil && st.App && len(st.Codes) > 0 {
		out = append(out, "recovery")
	}

	return out
}

func (p *Panel[U]) challengeForm(method string) *schema.Schema {
	var code schema.Component
	switch method {
	case "recovery":
		code = form.TextInput("code").Required().Autofocus().Autocomplete("off").Label(lang.Key("auth.mfa.fields.recovery-code"))
	case "email":
		code = form.OneTimeCode("code").Required().Autofocus().Label(lang.Key("auth.mfa.fields.email-code"))
	default:
		code = form.OneTimeCode("code").Required().Autofocus().Label(lang.Key("auth.mfa.fields.app-code"))
	}

	return schema.New("form").Components(form.Hidden("method"), code)
}

func (p *Panel[U]) challengePage(r *web.Request) *web.Response {
	u, key, pl, err := p.challenger(r)
	if err != nil {
		return web.Fail(err)
	}
	if u == nil {
		return web.RedirectRoute(p.loginRoute())
	}
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	methods := p.methods(st)
	if len(methods) == 0 || (pl == nil && r.HasSession() && sessionText(r, mfaPassedKey) == key) {
		if pl != nil {
			r.Session().Forget(mfaPendingKey)
			return web.RedirectRoute(p.loginRoute())
		}
		return web.Redirect(p.path)
	}
	method := r.URL.Query().Get("method")
	if !slices.Contains(methods, method) {
		method = methods[0]
	}

	challenge := p.path + "/mfa/challenge"
	var links []wire.LinkProps
	for _, m := range methods {
		if m == method {
			continue
		}
		if m == "email" {
			links = append(links, wire.LinkProps{Label: lang.T(r, "auth.mfa.challenge.use-email"), URL: challenge + "/email", Method: "post"})
			continue
		}
		links = append(links, wire.LinkProps{Label: lang.T(r, "auth.mfa.challenge.use-"+m), URL: challenge + "?method=" + m})
	}
	if method == "email" {
		links = append(links, wire.LinkProps{Label: lang.T(r, "auth.mfa.challenge.resend"), URL: challenge + "/email", Method: "post"})
	}
	links = append(links, wire.LinkProps{Label: lang.T(r, "auth.logout"), URL: p.path + "/logout", Method: "post"})

	return p.authPage(r, "auth.mfa-challenge", lang.Key("auth.mfa.challenge.title"), lang.Key("auth.mfa.challenge."+method),
		p.challengeForm(method), challenge, "post", lang.Key("auth.mfa.challenge.submit"),
		map[string]any{"method": method, "code": ""}, links...)
}

// challenge handles POST /{panel}/mfa/challenge. Failed codes count per
// user, from any address; past the limit the form says how long to wait.
// A right code signs in a pending sign-in, gives the session a new ID and
// remembers that the user gave a code.
func (p *Panel[U]) challenge(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	u, key, pl, err := p.challenger(r)
	if err != nil {
		return web.Fail(err)
	}
	if u == nil {
		return web.RedirectRoute(p.loginRoute())
	}
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	method := text(state, "method")
	if !slices.Contains(p.methods(st), method) {
		return web.Invalid("code", lang.T(r, "auth.mfa.invalid"))
	}
	if res := check(r, p.challengeForm(method), state); res != nil {
		return res
	}
	if res := p.limitCodes(r, key, "code"); res != nil {
		return res
	}
	ok, err := p.verifyCode(r, key, st, method, text(state, "code"))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return p.failed(r, "code", "auth.mfa.invalid")
	}
	p.cleared(r, key)

	if pl != nil {
		r.Session().Forget(mfaPendingKey)
		if err := auth.Login(r, u, pl.Remember); err != nil {
			return web.Fail(err)
		}
	} else {
		r.Session().Regenerate()
	}
	r.Session().Put(mfaPassedKey, key)

	return auth.RedirectIntended(p.path)
}

// verifyCode reports whether code answers method for the user with key,
// and uses it up: an app code's step, an email code, or a recovery code
// is accepted once.
func (p *Panel[U]) verifyCode(ctx context.Context, key string, st mfa.State, method, code string) (bool, error) {
	switch method {
	case "app":
		step, ok := mfa.Verify(st.Secret, code, date.Now(ctx), p.mfa.App.Window, st.LastStep)
		if !ok {
			return false, nil
		}
		return mfa.UseStep(ctx, key, step)
	case "email":
		return mfa.UseEmailCode(ctx, key, mfa.Hash(p.mfaKey(), code))
	case "recovery":
		i := mfa.Match(p.mfaKey(), st.Codes, code)
		if i < 0 {
			return false, nil
		}
		return mfa.UseRecoveryCode(ctx, key, st, i)
	}

	return false, nil
}

// limitCodes counts a code check, and refuses it when the user had too many
// in the last minute, with an error on field. The attempt is counted before
// the code is checked, atomically, so parallel requests can't all slip
// under the limit; a right code clears the count.
func (p *Panel[U]) limitCodes(r *web.Request, key, field string) *web.Response {
	if _, err := rate.Attempt(r, "tungsten.mfa:"+key, rate.PerMinute(p.throttle)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On(field, lang.T(r, "auth.mfa.throttled")))
		}
		return web.Fail(err)
	}

	return nil
}

// failed puts message on field for a wrong code or password, which
// limitCodes has counted.
func (p *Panel[U]) failed(r *web.Request, field, message string) *web.Response {
	return web.Invalid(field, lang.T(r, message))
}

func (p *Panel[U]) cleared(r *web.Request, key string) {
	if err := rate.Clear(r, "tungsten.mfa:"+key); err != nil {
		r.Report(err)
	}
}

func isThrottled(err error) bool {
	_, ok := errors.AsType[*rate.TooManyAttemptsError](err)

	return ok
}

// sendEmailCode mails u a new code, replacing any earlier one. A user is
// sent at most two codes a minute.
func (p *Panel[U]) sendEmailCode(r *web.Request, u *U, key string) error {
	if _, err := rate.Attempt(r, "tungsten.mfa.email:"+key, rate.PerMinute(2)); err != nil {
		return err
	}
	to, ok := any(u).(mail.Recipient)
	if !ok {
		return fmt.Errorf("panel %s: email codes need *%s to implement mail.Recipient", p.id, reflect.TypeFor[U]())
	}
	code := mfa.NewEmailCode()
	lifetime := p.mfa.Email.Lifetime
	if err := mfa.PutEmailCode(r, key, mfa.Hash(p.mfaKey(), code), lifetime); err != nil {
		return err
	}

	return mail.To(to).Send(r, mfa.CodeMail{
		Code:    code,
		Subject: lang.T(r, "auth.mfa.mail.subject", lang.Args{"brand": p.brand}),
		Intro:   lang.T(r, "auth.mfa.mail.intro"),
		Expires: lang.T(r, "auth.mfa.mail.expires", lang.Args{"minutes": int(lifetime.Minutes())}),
		Ignore:  lang.T(r, "auth.mfa.mail.ignore"),
	})
}

// flashSent tells the user a code was sent, or how long to wait.
func flashSent(r *web.Request, err error) *web.Response {
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		notify.Flash(r, notify.Danger(lang.Key("auth.mfa.email.wait", lang.Args{"seconds": max(int(math.Ceil(tooMany.RetryAfter.Seconds())), 1)})))
		return nil
	}
	if err != nil {
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("auth.mfa.email.sent")))

	return nil
}

// sendChallengeEmail handles POST /{panel}/mfa/challenge/email.
func (p *Panel[U]) sendChallengeEmail(r *web.Request) *web.Response {
	u, key, _, err := p.challenger(r)
	if err != nil {
		return web.Fail(err)
	}
	if u == nil {
		return web.RedirectRoute(p.loginRoute())
	}
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(p.methods(st), "email") {
		return web.Redirect(p.path + "/mfa/challenge")
	}
	if res := flashSent(r, p.sendEmailCode(r, u, key)); res != nil {
		return res
	}

	return web.Redirect(p.path + "/mfa/challenge?method=email")
}

// mfaPage lists the user's methods, with links to set each up or turn it
// off. A user who must set one up sees it after signing in.
func (p *Panel[U]) mfaPage(r *web.Request) *web.Response {
	u := auth.User[U](r)
	key := keyOf(u)
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	var methods []wire.MFAMethod
	if p.mfa.App != nil {
		m := wire.MFAMethod{ID: "app", Label: lang.T(r, "auth.mfa.app.label"), Description: lang.T(r, "auth.mfa.app.description"), Enabled: st.App}
		if st.App {
			m.Actions = []wire.LinkProps{{Label: lang.T(r, "auth.mfa.turn-off"), URL: p.path + "/mfa/disable/app"}}
		} else {
			m.Actions = []wire.LinkProps{{Label: lang.T(r, "auth.mfa.set-up"), URL: p.path + "/mfa/app"}}
		}
		methods = append(methods, m)
		if st.App && p.mfa.App.RecoveryCodes > 0 {
			methods = append(methods, wire.MFAMethod{
				ID: "recovery", Label: lang.T(r, "auth.mfa.recovery.label"), Description: lang.Choice(r, "auth.mfa.recovery.left", len(st.Codes)), Enabled: len(st.Codes) > 0,
				Actions: []wire.LinkProps{{Label: lang.T(r, "auth.mfa.recovery.regenerate"), URL: p.path + "/mfa/recovery-codes"}},
			})
		}
	}
	if p.mfa.Email != nil {
		m := wire.MFAMethod{ID: "email", Label: lang.T(r, "auth.mfa.email.label"), Description: lang.T(r, "auth.mfa.email.description"), Enabled: st.Email}
		if st.Email {
			m.Actions = []wire.LinkProps{{Label: lang.T(r, "auth.mfa.turn-off"), URL: p.path + "/mfa/disable/email"}}
		} else {
			m.Actions = []wire.LinkProps{{Label: lang.T(r, "auth.mfa.turn-on"), URL: p.path + "/mfa/email"}}
		}
		methods = append(methods, m)
	}

	title, subheading := lang.Key("auth.mfa.setup.title"), lang.Key("auth.mfa.setup.description")
	link := wire.LinkProps{Label: lang.T(r, "auth.mfa.back", lang.Args{"brand": p.brand}), URL: p.path}
	if !st.Enabled() && p.mfa.Requires(r, u) {
		title, subheading = lang.Key("auth.mfa.setup.required-title"), lang.Key("auth.mfa.setup.required", lang.Args{"brand": p.brand})
		link = wire.LinkProps{Label: lang.T(r, "auth.logout"), URL: p.path + "/logout", Method: "post"}
	}
	body := []wire.Node{
		{ID: "mfa.methods", Type: "mfa.methods", Props: wire.MFAMethodsProps{Methods: methods}},
		{ID: "link.0", Type: "link", Props: link},
	}

	return p.simplePage(r, "auth.mfa-setup", title, subheading, body, nil)
}

// mfaContinue sends the user on after setting up a method: to the page
// they asked for before, or back to the MFA page.
func (p *Panel[U]) mfaContinue(*web.Request) *web.Response {
	return auth.RedirectIntended(p.path + "/mfa/setup")
}

func codeForm() *schema.Schema {
	return schema.New("form").Components(
		form.OneTimeCode("code").Required().Autofocus().Label(lang.Key("auth.mfa.fields.code")),
	)
}

// setupSecret returns the secret of the app being set up, keeping a new
// one, encrypted, in the session until the user confirms it.
func (p *Panel[U]) setupSecret(r *web.Request, create bool) (string, error) {
	if stored := sessionText(r, mfaSetupKey); stored != "" {
		if secret, err := crypt.DecryptString(r, stored); err == nil {
			return secret, nil
		}
	}
	if !create {
		return "", nil
	}
	secret := mfa.NewSecret()
	encrypted, err := crypt.EncryptString(r, secret)
	if err != nil {
		return "", err
	}
	r.Session().Put(mfaSetupKey, encrypted)

	return secret, nil
}

// appSetupPage shows the QR code of a new secret and asks for a code from
// the app, to check it was added.
func (p *Panel[U]) appSetupPage(r *web.Request) *web.Response {
	u := auth.User[U](r)
	st, err := mfa.Load(r, keyOf(u))
	if err != nil {
		return web.Fail(err)
	}
	if st.App {
		return web.Redirect(p.path + "/mfa/setup")
	}
	secret, err := p.setupSecret(r, true)
	if err != nil {
		return web.Fail(err)
	}
	account := ""
	if info := p.shellUser(u); info != nil {
		account = info.Email
	}
	image, err := mfa.QRCode(mfa.URI(cmp.Or(p.mfa.App.Issuer, p.brand), account, secret))
	if err != nil {
		return web.Fail(err)
	}
	formNode, err := p.formNode(r, codeForm(), p.path+"/mfa/app", "post", lang.Key("auth.mfa.app.submit"), map[string]any{"code": ""})
	if err != nil {
		return web.Fail(err)
	}
	body := []wire.Node{
		{ID: "mfa.qr-code", Type: "mfa.qr-code", Props: wire.QRCodeProps{Image: image, Secret: mfa.Grouped(secret), Label: lang.T(r, "auth.mfa.app.qr-label")}},
		formNode,
		{ID: "link.0", Type: "link", Props: wire.LinkProps{Label: lang.T(r, "auth.mfa.cancel"), URL: p.path + "/mfa/setup"}},
	}

	return p.simplePage(r, "auth.mfa-app", lang.Key("auth.mfa.app.title"), lang.Key("auth.mfa.app.instructions"), body, map[string]any{"code": ""})
}

// confirmApp handles POST /{panel}/mfa/app: a right code from the app
// turns it on, and the new recovery codes show once.
func (p *Panel[U]) confirmApp(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	key := keyOf(auth.User[U](r))
	secret, err := p.setupSecret(r, false)
	if err != nil {
		return web.Fail(err)
	}
	if secret == "" {
		return web.Redirect(p.path + "/mfa/app")
	}
	if res := check(r, codeForm(), state); res != nil {
		return res
	}
	if res := p.limitCodes(r, key, "code"); res != nil {
		return res
	}
	step, ok := mfa.Verify(secret, text(state, "code"), date.Now(r), p.mfa.App.Window, 0)
	if !ok {
		return p.failed(r, "code", "auth.mfa.invalid")
	}
	p.cleared(r, key)
	codes := mfa.NewRecoveryCodes(p.mfa.App.RecoveryCodes)
	if err := mfa.EnableApp(r, key, secret, step, mfa.HashAll(p.mfaKey(), codes)); err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(mfaSetupKey)
	r.Session().Put(mfaPassedKey, key)
	if len(codes) == 0 {
		notify.Flash(r, notify.Success(lang.Key("auth.mfa.app.enabled")))
		return p.mfaContinue(r)
	}

	return p.recoveryCodesPage(r, lang.Key("auth.mfa.app.enabled"), codes)
}

// recoveryCodesPage shows new recovery codes. They are not stored, so
// this is the only time they show.
func (p *Panel[U]) recoveryCodesPage(r *web.Request, title lang.Text, codes []string) *web.Response {
	body := []wire.Node{
		{ID: "mfa.recovery-codes", Type: "mfa.recovery-codes", Props: wire.RecoveryCodesProps{Codes: codes, Filename: p.id + "-recovery-codes.txt"}},
		{ID: "link.0", Type: "link", Props: wire.LinkProps{Label: lang.T(r, "auth.mfa.continue"), URL: p.path + "/mfa/continue"}},
	}

	return p.simplePage(r, "auth.mfa-recovery-codes", title, lang.Key("auth.mfa.recovery.instructions"), body, nil)
}

func sessionText(r *web.Request, key string) string {
	if !r.HasSession() {
		return ""
	}
	s, _ := r.Session().Value[string](key)

	return s
}

// emailSetupPage offers to send a code to the user's address, then asks
// for it.
func (p *Panel[U]) emailSetupPage(r *web.Request) *web.Response {
	u := auth.User[U](r)
	key := keyOf(u)
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	if st.Email {
		return web.Redirect(p.path + "/mfa/setup")
	}
	email := ""
	if info := p.shellUser(u); info != nil {
		email = info.Email
	}
	cancel := wire.LinkProps{Label: lang.T(r, "auth.mfa.cancel"), URL: p.path + "/mfa/setup"}
	if sessionText(r, mfaEmailSentKey) != key {
		return p.authPage(r, "auth.mfa-email", lang.Key("auth.mfa.email.title"), lang.Key("auth.mfa.email.offer", lang.Args{"email": email}),
			schema.New("form"), p.path+"/mfa/email/send", "post", lang.Key("auth.mfa.email.send"), map[string]any{}, cancel)
	}

	return p.authPage(r, "auth.mfa-email", lang.Key("auth.mfa.email.title"), lang.Key("auth.mfa.email.check", lang.Args{"email": email}),
		codeForm(), p.path+"/mfa/email", "post", lang.Key("auth.mfa.turn-on"), map[string]any{"code": ""},
		wire.LinkProps{Label: lang.T(r, "auth.mfa.challenge.resend"), URL: p.path + "/mfa/email/send", Method: "post"}, cancel)
}

// sendSetupEmail handles POST /{panel}/mfa/email/send.
func (p *Panel[U]) sendSetupEmail(r *web.Request) *web.Response {
	u := auth.User[U](r)
	key := keyOf(u)
	err := p.sendEmailCode(r, u, key)
	if res := flashSent(r, err); res != nil {
		return res
	}
	if err == nil {
		r.Session().Put(mfaEmailSentKey, key)
	}

	return web.Redirect(p.path + "/mfa/email")
}

// confirmEmail handles POST /{panel}/mfa/email: the right code turns
// email codes on.
func (p *Panel[U]) confirmEmail(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	key := keyOf(auth.User[U](r))
	if res := check(r, codeForm(), state); res != nil {
		return res
	}
	if res := p.limitCodes(r, key, "code"); res != nil {
		return res
	}
	ok, err := mfa.UseEmailCode(r, key, mfa.Hash(p.mfaKey(), text(state, "code")))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return p.failed(r, "code", "auth.mfa.invalid")
	}
	p.cleared(r, key)
	if err := mfa.SetEmail(r, key, true); err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(mfaEmailSentKey)
	r.Session().Put(mfaPassedKey, key)
	notify.Flash(r, notify.Success(lang.Key("auth.mfa.email.enabled")))

	return p.mfaContinue(r)
}

// confirmForm asks for the current password, or a code from the app or a
// recovery code when the user has the app.
func confirmForm(app bool) *schema.Schema {
	s := schema.New("form")
	fields := []schema.Component{
		form.TextInput("password").Password().Revealable().Autofocus().Autocomplete("current-password").Label(lang.Key("auth.fields.current_password")),
	}
	if app {
		fields = append(fields, form.TextInput("code").Autocomplete("one-time-code").Label(lang.Key("auth.mfa.fields.confirm-code")).HelperText(lang.Key("auth.mfa.confirm.code-help")))
	}

	return s.Components(fields...)
}

// confirmed checks the password or code of a confirm form. It answers nil
// when either is right, and an error response otherwise.
func (p *Panel[U]) confirmed(r *web.Request, key string, st mfa.State, state map[string]any) *web.Response {
	password, code := text(state, "password"), text(state, "code")
	if password == "" && (code == "" || !st.App) {
		return web.Invalid("password", lang.T(r, "auth.mfa.confirm.missing"))
	}
	if res := p.limitCodes(r, key, "password"); res != nil {
		return res
	}
	var ok bool
	if password != "" {
		ok = auth.CheckPassword(r, password)
	} else {
		var err error
		if ok, err = p.verifyCode(r, key, st, "app", code); err == nil && !ok && len(st.Codes) > 0 {
			ok, err = p.verifyCode(r, key, st, "recovery", code)
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	if !ok {
		return p.failed(r, "password", "auth.mfa.confirm.failed")
	}
	p.cleared(r, key)

	return nil
}

func (p *Panel[U]) disableMethod(r *web.Request, st mfa.State) (string, bool) {
	method := r.PathValue("method")
	switch {
	case method == "app" && p.mfa.App != nil && st.App:
		return method, true
	case method == "email" && p.mfa.Email != nil && st.Email:
		return method, true
	}

	return "", false
}

// disablePage asks for the password or a code before a method is turned
// off.
func (p *Panel[U]) disablePage(r *web.Request) *web.Response {
	st, err := mfa.Load(r, keyOf(auth.User[U](r)))
	if err != nil {
		return web.Fail(err)
	}
	method, ok := p.disableMethod(r, st)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return p.authPage(r, "auth.mfa-confirm", lang.Key("auth.mfa.disable."+method), lang.Key("auth.mfa.confirm.description"),
		confirmForm(st.App), p.path+"/mfa/disable/"+method, "post", lang.Key("auth.mfa.turn-off"),
		map[string]any{"password": "", "code": ""}, wire.LinkProps{Label: lang.T(r, "auth.mfa.cancel"), URL: p.path + "/mfa/setup"})
}

// disable handles POST /{panel}/mfa/disable/{method}.
func (p *Panel[U]) disable(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	key := keyOf(auth.User[U](r))
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	method, ok := p.disableMethod(r, st)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	if res := p.confirmed(r, key, st, state); res != nil {
		return res
	}
	if method == "app" {
		err = mfa.DisableApp(r, key)
	} else {
		err = mfa.SetEmail(r, key, false)
	}
	if err != nil {
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("auth.mfa.disabled")))

	return web.Redirect(p.path + "/mfa/setup")
}

// regeneratePage asks for the password or a code before new recovery
// codes replace the old ones.
func (p *Panel[U]) regeneratePage(r *web.Request) *web.Response {
	st, err := mfa.Load(r, keyOf(auth.User[U](r)))
	if err != nil {
		return web.Fail(err)
	}
	if !st.App {
		return web.Redirect(p.path + "/mfa/setup")
	}

	return p.authPage(r, "auth.mfa-confirm", lang.Key("auth.mfa.recovery.regenerate"), lang.Key("auth.mfa.recovery.regenerate-description"),
		confirmForm(true), p.path+"/mfa/recovery-codes", "post", lang.Key("auth.mfa.recovery.regenerate"),
		map[string]any{"password": "", "code": ""}, wire.LinkProps{Label: lang.T(r, "auth.mfa.cancel"), URL: p.path + "/mfa/setup"})
}

// regenerate handles POST /{panel}/mfa/recovery-codes.
func (p *Panel[U]) regenerate(r *web.Request) *web.Response {
	state, err := r.Bind[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	key := keyOf(auth.User[U](r))
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	if !st.App {
		return web.Redirect(p.path + "/mfa/setup")
	}
	if res := p.confirmed(r, key, st, state); res != nil {
		return res
	}
	codes := mfa.NewRecoveryCodes(p.mfa.App.RecoveryCodes)
	if err := mfa.ReplaceRecoveryCodes(r, key, mfa.HashAll(p.mfaKey(), codes)); err != nil {
		return web.Fail(err)
	}

	return p.recoveryCodesPage(r, lang.Key("auth.mfa.recovery.new"), codes)
}
