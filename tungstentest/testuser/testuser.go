// Package testuser is a small app for testing a plugin, or anything else
// that plugs into a panel, without an app of your own: a users table, a
// User model, a factory and laravel.Options that serve panels.
//
//	func TestThePluginAddsItsResource(t *testing.T) {
//		p := testuser.Panel("admin").Plugins(announcements.New())
//		client := laraveltest.New(t, testuser.Options([]panel.Any{p}),
//			laraveltest.Env(testuser.Env), laraveltest.RefreshDatabase)
//		admin := client.Create(testuser.Users, testuser.Admin)
//		tungstentest.Panel(t, client, "admin").ActingAs(&admin).List("announcements")
//	}
package testuser

import (
	"context"
	"embed"
	"io/fs"
	"slices"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/factory"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"github.com/florinp/tungsten"
	"github.com/florinp/tungsten/panel"
)

// User signs in to the test panel. Panel's access gate lets admins in.
type User struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	IsAdmin       bool      `json:"is_admin"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// AuthIdentifier, AuthPassword and AuthRememberToken implement
// auth.Authenticatable.
func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// Users makes users who are not admins.
var Users = factory.New(func(fake *factory.Faker) User {
	return User{Name: fake.Name(), Email: fake.Unique().Email(), Password: fake.Password()}
})

// Admin is a factory state that makes the user an admin.
func Admin(u *User) { u.IsAdmin = true }

// Migrations create the users and sessions tables. Options runs them
// before the migrations it is given.
var Migrations = []db.Migration{
	{Name: "0000_01_01_000000_create_test_users_table", Run: func(ctx context.Context) error {
		err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
			table.ID()
			table.String("name")
			table.String("email").Unique()
			table.String("password")
			table.RememberToken()
			table.Boolean("is_admin").Default(false)
			table.Timestamps()
		})
		if err != nil {
			return err
		}

		return session.CreateTable(ctx)
	}},
}

// Env is the environment the test app needs: an in-memory SQLite
// database, memory sessions and cache, and fast hashing. Pass it with
// laraveltest.Env.
var Env = map[string]string{
	"APP_ENV":        "testing",
	"APP_KEY":        "base64:dHVuZ3N0ZW4tdGVzdC1rZXktMzItYnl0ZXMtbG9uZyE=",
	"DATABASE_URL":   "sqlite::memory:",
	"SESSION_DRIVER": "memory",
	"CACHE_STORE":    "memory",
	"BCRYPT_ROUNDS":  "4",
}

// Panel returns a panel for admins, signing in at the app's /login route.
// Add a plugin or resources to it.
func Panel(id string) *panel.Panel[User] {
	return panel.New[User](id).UseAppLogin("login").
		Access(func(_ context.Context, u *User) error {
			if !u.IsAdmin {
				return auth.Deny("")
			}
			return nil
		})
}

// Options returns an app that serves panels, with the users table and
// migrations (such as a plugin's) on an in-memory SQLite database.
func Options(panels []panel.Any, migrations ...db.Migration) laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/login", func(*web.Request) *web.Response { return web.Text("login") }).Name("login")
			},
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{})
			m.Web.Append(inertia.Middleware{})
		},
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: slices.Concat(Migrations, migrations),
		Views:      views,
		Packages:   []laravel.Package{tungsten.New(panels...)},
	}
}

//go:embed views
var files embed.FS

var views, _ = fs.Sub(files, "views")
