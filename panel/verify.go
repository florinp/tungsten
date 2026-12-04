package panel

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/wire"
)

// EmailVerification keeps users who haven't verified their email address
// out of the panel: they see a page that sends them a link, and the
// link, signed and valid for an hour, verifies the address. U needs an
// EmailVerifiedAt *time.Time or an EmailVerified bool field, as
// auth.RequireVerifiedEmail reads, and *U must implement mail.Recipient.
func (p *Panel[U]) EmailVerification() *Panel[U] {
	p.verification = true

	return p
}

// verificationLifetime is how long a verification link works, as long as
// Laravel for Go's own links.
const verificationLifetime = time.Hour

// requireVerified sends users whose address isn't verified to the
// verification page; requests that expect JSON get 403. The check is
// auth.RequireVerifiedEmail's, which redirects to the app's own
// "verification.notice" route; the panel has its own page instead.
type requireVerified[U any] struct{ p *Panel[U] }

func (m requireVerified[U]) Handle(r *web.Request, next web.Next) *web.Response {
	passed := false
	res := auth.RequireVerifiedEmail{}.Handle(r, func(r *web.Request) *web.Response {
		passed = true
		return next(r)
	})
	if passed {
		return res
	}
	if r.ExpectsJSON() {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "auth.verification.required")})
	}
	if r.Method == http.MethodGet && r.HasSession() {
		r.Session().Put(intendedKey, r.FullURL())
	}

	return web.Redirect(m.p.path + "/email/verify")
}

// emailVerified reports whether u verified their address, reading the
// fields auth.RequireVerifiedEmail reads.
func emailVerified[U any](u *U) bool {
	v := reflect.ValueOf(u).Elem()
	if f := v.FieldByName("EmailVerified"); f.IsValid() && f.Kind() == reflect.Bool {
		return f.Bool()
	}
	f := v.FieldByName("EmailVerifiedAt")
	if !f.IsValid() {
		return false
	}
	switch t := f.Interface().(type) {
	case *time.Time:
		return t != nil && !t.IsZero()
	case time.Time:
		return !t.IsZero()
	}

	return !f.IsZero()
}

// verificationRoutes registers the verification page, the resend
// endpoint and the link's route.
func (p *Panel[U]) verificationRoutes(group *routing.Router) {
	group.Get("/email/verify", p.verificationNotice).Name("verification.notice")
	group.Post("/email/verification-notification", p.resendVerification).Name("verification.send")
	group.Get("/email/verify/{id}/{hash}", p.verifyEmail).Name("verification.verify")
}

// emailHash is the hash of an address in a verification link, as Laravel
// for Go's auth.VerifyEmail checks it: a link stops working when the
// address changes.
func emailHash(email string) string {
	sum := sha1.Sum([]byte(email))

	return hex.EncodeToString(sum[:])
}

// verificationLink returns a signed link to the panel's verification
// route for u. Laravel for Go's auth.VerificationLink builds links to the
// app's "verification.verify" route only, so the panel signs its own, with
// the parameters auth.VerifyEmail checks.
func (p *Panel[U]) verificationLink(ctx context.Context, u *U) (string, error) {
	email := reflect.ValueOf(u).Elem().FieldByName("Email").String()

	return urls.TemporarySignedRoute(ctx, p.id+".verification.verify", verificationLifetime, "id", keyOf(u), "hash", emailHash(email))
}

// sendVerificationLink mails u a link that verifies their address.
func (p *Panel[U]) sendVerificationLink(ctx context.Context, u *U) error {
	to, ok := any(u).(mail.Recipient)
	if !ok {
		return fmt.Errorf("panel %s: EmailVerification mails users, so *%s needs a MailAddress() mail.Address method", p.id, reflect.TypeFor[U]())
	}
	link, err := p.verificationLink(ctx, u)
	if err != nil {
		return err
	}

	return mail.To(to).Send(ctx, VerifyEmailMail{
		URL:     link,
		Subject: lang.T(ctx, "auth.verification.mail.subject"),
		Intro:   lang.T(ctx, "auth.verification.mail.intro", lang.Args{"brand": p.brand}),
		Action:  lang.T(ctx, "auth.verification.mail.action"),
		Expires: lang.T(ctx, "auth.verification.mail.expires", lang.Args{"minutes": int(verificationLifetime.Minutes())}),
		Ignore:  lang.T(ctx, "auth.verification.mail.ignore"),
	})
}

// VerifyEmailMail is the email with the link that verifies a user's
// address.
type VerifyEmailMail struct {
	// URL is the signed link to the panel's verification route.
	URL string
	// Subject and the other texts are in the locale of the request that
	// sent the link.
	Subject, Intro, Action, Expires, Ignore string
}

// Build returns the email.
func (m VerifyEmailMail) Build() mail.Message {
	return ResetPasswordMail(m).Build()
}

// verificationNotice asks the user to open the link sent to them.
func (p *Panel[U]) verificationNotice(r *web.Request) *web.Response {
	u := auth.User[U](r)
	if emailVerified(u) {
		return web.Redirect(p.path)
	}
	email := reflect.ValueOf(u).Elem().FieldByName("Email").String()
	body := []wire.Node{
		{ID: "link.0", Type: "link", Props: wire.LinkProps{Label: lang.T(r, "auth.verification.resend"), URL: p.path + "/email/verification-notification", Method: "post"}},
		{ID: "link.1", Type: "link", Props: wire.LinkProps{Label: lang.T(r, "auth.logout"), URL: p.path + "/logout", Method: "post"}},
	}

	return p.simplePage(r, "auth.email-verification", lang.Key("auth.verification.title"), lang.Key("auth.verification.description", lang.Args{"email": email}), body, nil)
}

// resendVerification handles POST /{panel}/email/verification-notification.
// A user may ask for six links a minute.
func (p *Panel[U]) resendVerification(r *web.Request) *web.Response {
	u := auth.User[U](r)
	if emailVerified(u) {
		return web.Redirect(p.path)
	}
	if _, err := rate.Attempt(r, "tungsten.verification:"+p.id+":"+keyOf(u), rate.PerMinute(6)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			notify.Flash(r, notify.Danger(lang.Key("auth.verification.wait", lang.Args{"seconds": max(int(tooMany.RetryAfter.Seconds()), 1)})))
			return web.Redirect(p.path + "/email/verify")
		}
		return web.Fail(err)
	}
	if err := p.sendVerificationLink(r, u); err != nil {
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("auth.verification.sent")))

	return web.Redirect(p.path + "/email/verify")
}

// verifyEmail handles the link: auth.VerifyEmail checks its signature,
// its expiry, and that it names the signed-in user and their current
// address, then marks the address verified.
func (p *Panel[U]) verifyEmail(r *web.Request) *web.Response {
	if emailVerified(auth.User[U](r)) {
		return web.Redirect(p.path)
	}
	if _, err := auth.VerifyEmail[U](r); err != nil {
		switch {
		case errors.Is(err, urls.ErrExpired):
			return web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "auth.verification.expired"), Err: err})
		case errors.Is(err, urls.ErrInvalidSignature), errors.Is(err, auth.ErrInvalidVerificationLink):
			return web.Fail(&web.Error{Status: http.StatusForbidden, Message: lang.T(r, "auth.verification.invalid"), Err: err})
		}
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("auth.verification.done")))

	return auth.RedirectIntended(p.path)
}

// checkVerification reports what EmailVerification needs from U.
func checkVerification[U any]() error {
	var errs []error
	if _, ok := any(new(U)).(mail.Recipient); !ok {
		errs = append(errs, fmt.Errorf("EmailVerification mails users, so *%s needs a MailAddress() mail.Address method (mail.Recipient)", reflect.TypeFor[U]()))
	}
	if _, _, ok := verifiedColumn[U](); !ok {
		errs = append(errs, fmt.Errorf("EmailVerification needs %s to have an EmailVerifiedAt *time.Time or an EmailVerified bool field", reflect.TypeFor[U]()))
	}
	if f, ok := reflect.TypeFor[U]().FieldByName("Email"); !ok || f.Type.Kind() != reflect.String {
		errs = append(errs, fmt.Errorf("EmailVerification needs %s to have a string Email field", reflect.TypeFor[U]()))
	}

	return errors.Join(errs...)
}
