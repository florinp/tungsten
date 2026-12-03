package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"

	"github.com/florinp/tungsten"

	"app/admin"
	"app/database/migrations"
	"app/models"
	"app/resources"
)

func Options() laravel.Options {
	return laravel.Options{
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{})
		},
		Views:      resources.Views,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Packages: []laravel.Package{
			tungsten.New(admin.AdminPanel()),
		},
	}
}
