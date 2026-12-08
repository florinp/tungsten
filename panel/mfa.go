package panel

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/internal/keys"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/mfa"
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
func (p *Panel[U]) mfaKey() []byte { return keys.Derive(p.appKey, "tungsten.mfa.v1") }

// keyOf returns u's ID as text, as the session and the verification link
// hold it, or "" for nil.
func keyOf[U auth.Authenticatable](u *U) string {
	if u == nil {
		return ""
	}

	return (*u).AuthIdentifier()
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
type secondFactorGate[U auth.Authenticatable] struct {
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

	setup := base.Middleware(Authenticate[U]{p}, gate[U]{p}, secondFactorGate[U]{p: p, setup: true}, share[U]{p})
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
