package panel

import (
	"errors"
	"reflect"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Registration adds a page where visitors create an account, at
// /{panel}/register, and signs them in. U needs string Name, Email and
// Password fields. It suits a panel whose Access gate lets every user in;
// with EmailVerification, new users verify their address before they use
// the panel.
func (p *Panel[U]) Registration() *Panel[U] {
	p.registration = true

	return p
}

// registerForm asks for what the profile page edits, checked the same way.
func registerForm() *schema.Schema {
	return schema.New("form").Components(
		nameField().Autofocus(),
		emailField(),
		newPasswordField().Required().Label(lang.Key("auth.fields.password")),
		confirmationField().Required(),
	)
}

// loginURL is where the register page links to for users with an account.
func (p *Panel[U]) loginURL(r *web.Request) string {
	if p.appLogin == "" {
		return p.path + "/login"
	}
	if to, err := urls.Route(r, p.appLogin); err == nil {
		return to
	}

	return p.path
}

func (p *Panel[U]) registerPage(r *web.Request) *web.Response {
	return p.authPage(r, "auth.register", lang.Key("auth.register.title", lang.Args{"brand": p.brand}), "",
		registerForm(), p.path+"/register", "post", lang.Key("auth.register.submit"),
		map[string]any{"name": "", "email": "", "password": "", "password_confirmation": ""},
		wire.LinkProps{Label: lang.T(r, "auth.register.login"), URL: p.loginURL(r)})
}

// register handles POST /{panel}/register. Attempts count per IP address,
// valid or not, so the form can't be used to test many addresses for an
// account.
func (p *Panel[U]) register(r *web.Request) *web.Response {
	state, err := r.Bind[schema.State]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, "tungsten.register:"+p.id+":"+r.IPNetwork(), rate.PerMinute(p.throttle)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", lang.T(r, "auth.register.throttled")))
		}
		return web.Fail(err)
	}
	if res := check(r, registerForm(), state); res != nil {
		return res
	}
	fields, err := data.NewFieldMap[U]()
	if err != nil {
		return web.Fail(err)
	}
	email := state.String("email")
	emailColumn, _ := fields.Field("email")
	taken, err := model.Query[U]().Where(emailColumn.Column, "=", email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("email", lang.T(r, "auth.profile.email-taken"))
	}
	u, err := p.newUser(r, state.String("name"), email, state.String("password"), false)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, u, false); err != nil {
		return web.Fail(err)
	}
	if p.verification {
		if err := p.sendVerificationLink(r, u); err != nil {
			r.Report(err)
		}
	}
	notify.Flash(r, notify.Success(lang.Key("auth.register.done")))

	return web.Redirect(p.path)
}

// checkRegistration reports what Registration needs from U.
func (p *Panel[U]) checkRegistration() error {
	if err := checkNewUser[U](); err != nil {
		return err
	}
	fields, err := data.NewFieldMap[U]()
	if err != nil {
		return err
	}
	if _, ok := fields.Field("email"); !ok {
		return errors.New("the user type " + reflect.TypeFor[U]().String() + " has no field with the JSON name email")
	}

	return nil
}
