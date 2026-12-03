// Package auth holds the blog's sign-in pages. They are plain HTML views, so
// the app writes no React of its own.
package auth

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Show renders the sign-in form.
func Show(r *web.Request) *web.Response {
	return web.View("login", nil)
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (c *credentials) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Email, rule.Required, rule.Email),
		rule.Field(&c.Password, rule.Required),
	)
}

// Store signs the user in and returns them to the page they asked for.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[credentials]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, input.Email, input.Password, input.Remember); err != nil {
		return web.Invalid("email", "These credentials do not match our records.")
	}

	return auth.RedirectIntended("/admin")
}

// Destroy signs the user out.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}
