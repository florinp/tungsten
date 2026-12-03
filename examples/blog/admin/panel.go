// Package admin is the blog's admin panel.
package admin

import (
	"context"

	"go.laravel.com/auth"

	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"

	"app/models"
)

// Panel is the admin panel at /admin. Only admins may use it; guests sign
// in through the app's own login page.
func Panel() *panel.Panel[models.User] {
	return panel.New[models.User]("admin").
		Brand("Blog").
		UseAppLogin("login").
		Access(func(_ context.Context, u *models.User) error {
			if !u.IsAdmin {
				return auth.Deny("Only admins may use the admin panel.")
			}
			return nil
		}).
		Resources(
			resource.New[models.Post](PostResource{}),
			resource.New[models.Category](CategoryResource{}),
			resource.New[models.KitchenSink](KitchenSinkResource{}),
		)
}
