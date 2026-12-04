package panel

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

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
	state, err := r.Bind[schema.State]()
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
	method := state.String("method")
	if !slices.Contains(p.methods(st), method) {
		return web.Invalid("code", lang.T(r, "auth.mfa.invalid"))
	}
	if res := check(r, p.challengeForm(method), state); res != nil {
		return res
	}
	if res := p.limitCodes(r, key, "code"); res != nil {
		return res
	}
	ok, err := p.verifyCode(r, key, st, method, state.String("code"))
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
