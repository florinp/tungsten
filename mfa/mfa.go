// Package mfa is multi-factor authentication for panels (ADR-010 Part 3):
// codes from an authenticator app (TOTP, RFC 6238) with recovery codes,
// and codes sent by email. A panel turns it on with
//
//	panel.New[models.User]("admin").MFA(mfa.App(), mfa.Email(), mfa.Required())
//
// Each user's state lives in the package's tungsten_mfa table, keyed by the
// user's primary key as text, so the user model needs no change (Q7).
package mfa

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"
)

// Config is a panel's MFA: the methods users may set up, and who must.
type Config struct {
	App   *AppConfig
	Email *EmailConfig

	required func(ctx context.Context, user any) bool
	userType reflect.Type
}

// AppConfig is how authenticator app codes work.
type AppConfig struct {
	// Issuer names the account in the app; the default is the panel's
	// brand.
	Issuer string
	// RecoveryCodes is how many single-use recovery codes a user gets
	// when they set up the app; 0 gives none. The default is 8.
	RecoveryCodes int
	// Window is how many 30-second steps before and after the current
	// one a code may come from, for clock drift. The default is 1.
	Window int
}

// EmailConfig is how email codes work.
type EmailConfig struct {
	// Lifetime is how long a code works; the default is 10 minutes.
	Lifetime time.Duration
}

// Option configures a panel's MFA.
type Option func(c *Config)

// New returns the configuration opts describe.
func New(opts ...Option) *Config {
	c := &Config{}
	for _, opt := range opts {
		opt(c)
	}

	return c
}

// AppOption configures authenticator app codes.
type AppOption func(c *AppConfig)

// App lets users set up an authenticator app, such as 1Password or Google
// Authenticator, with recovery codes for when they lose it.
func App(opts ...AppOption) Option {
	return func(c *Config) {
		c.App = &AppConfig{RecoveryCodes: 8, Window: 1}
		for _, opt := range opts {
			opt(c.App)
		}
	}
}

// Issuer sets the name the authenticator app shows for the account.
func Issuer(name string) AppOption {
	return func(c *AppConfig) { c.Issuer = name }
}

// RecoveryCodes sets how many recovery codes users get; 0 gives none.
func RecoveryCodes(n int) AppOption {
	return func(c *AppConfig) { c.RecoveryCodes = n }
}

// Window sets how many time steps of clock drift a code may have.
func Window(steps int) AppOption {
	return func(c *AppConfig) { c.Window = steps }
}

// EmailOption configures email codes.
type EmailOption func(c *EmailConfig)

// Email lets users get a six-digit code by email when they sign in. *U
// must implement mail.Recipient.
func Email(opts ...EmailOption) Option {
	return func(c *Config) {
		c.Email = &EmailConfig{Lifetime: 10 * time.Minute}
		for _, opt := range opts {
			opt(c.Email)
		}
	}
}

// Lifetime sets how long an email code works.
func Lifetime(d time.Duration) EmailOption {
	return func(c *EmailConfig) { c.Lifetime = d }
}

// Required makes every user set up a method before they use the panel.
func Required() Option {
	return func(c *Config) {
		c.required = func(context.Context, any) bool { return true }
		c.userType = nil
	}
}

// RequiredFor makes the users fn picks set up a method before they use
// the panel, such as admins:
//
//	mfa.RequiredFor(func(_ context.Context, u *models.User) bool { return u.IsAdmin })
//
// U must be the panel's user type; the app fails to start otherwise.
func RequiredFor[U any](fn func(ctx context.Context, u *U) bool) Option {
	return func(c *Config) {
		c.userType = reflect.TypeFor[U]()
		c.required = func(ctx context.Context, user any) bool {
			u, ok := user.(*U)
			return ok && fn(ctx, u)
		}
	}
}

// Requires reports whether user, a *U, must set up a method.
func (c *Config) Requires(ctx context.Context, user any) bool {
	return c.required != nil && c.required(ctx, user)
}

// Check reports mistakes for a panel whose users are of type user.
func (c *Config) Check(user reflect.Type) error {
	var errs []error
	if c.App == nil && c.Email == nil {
		errs = append(errs, errors.New("MFA needs a method: pass mfa.App(), mfa.Email() or both"))
	}
	if c.userType != nil && c.userType != user {
		errs = append(errs, fmt.Errorf("mfa.RequiredFor takes a func of *%s, but the panel's users are %s", c.userType, user))
	}
	if c.App != nil && (c.App.Window < 0 || c.App.RecoveryCodes < 0) {
		errs = append(errs, errors.New("mfa.App: the window and the number of recovery codes can't be negative"))
	}
	if c.Email != nil && c.Email.Lifetime <= 0 {
		errs = append(errs, errors.New("mfa.Email: the code lifetime must be positive"))
	}

	return errors.Join(errs...)
}
