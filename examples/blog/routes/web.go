package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"go.laravel.com/auth"

	loginpage "app/handlers/auth"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	guest := route.Middleware(auth.RedirectIfAuthenticated{})
	guest.Get("/login", loginpage.Show).Name("login")
	guest.Post("/login", loginpage.Store).Name("login.store")
	route.Post("/logout", loginpage.Destroy).Name("logout")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
