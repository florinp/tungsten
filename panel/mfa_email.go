package panel

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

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
	state, err := r.Bind[schema.State]()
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
	ok, err := mfa.UseEmailCode(r, key, mfa.Hash(p.mfaKey(), state.String("code")))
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
