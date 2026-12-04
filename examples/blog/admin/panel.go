// Package admin is the blog's admin panel.
package admin

import (
	"context"

	"go.laravel.com/auth"

	"github.com/florinp/tungsten/hook"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/theme/palette"

	applang "app/lang"
	"github.com/florinp/tungsten/examples/plugins/announcements"

	"app/models"
)

// Panel is the admin panel at /admin. It has its own login page with
// password reset, and only admins may use it.
//
// The blog has one user type, so the is_admin column tells admins from
// writers: the Access gate reads it here, and the writers' panel at /app
// lets every user in (R9).
func Panel() *panel.Panel[models.User] {
	return panel.New[models.User]("admin").
		Brand("Blog Admin").
		// The blog has no reset page of its own, so the panel registers
		// the app's password.reset route.
		RegisterGlobalResetRoute().
		Profile().
		Access(func(_ context.Context, u *models.User) error {
			if !u.IsAdmin {
				return auth.Deny("Only admins may use the admin panel.")
			}
			return nil
		}).
		Theme(theme.Theme{
			Primary:  palette.Indigo,
			Gray:     palette.Zinc,
			DarkMode: theme.DarkModeSystem,
		}).
		Locales("en", "de").
		Translations(applang.Files).
		NavigationGroups(
			panel.Group("Content").Icon(icon.Inbox),
			panel.Group("Examples").Icon(icon.Settings).Collapsible(),
		).
		NavigationItems(
			panel.Item(lang.Key("writer.nav.admin"), "/app").Icon(icon.Pencil).Sort(100),
		).
		UserMenu(
			panel.MenuLink(lang.Key("writer.menu.site"), "/").Icon(icon.Globe).NewTab(),
		).
		Resources(
			resource.New[models.Post](PostResource{}),
			resource.New[models.Category](CategoryResource{}),
			resource.New[models.Tag](TagResource{}),
			resource.New[models.User](AuthorResource{}),
			resource.New[models.KitchenSink](KitchenSinkResource{}),
			resource.New[models.Link](LinkResource{}),
		).
		Pages(Pages()...).
		// An example plugin: its own module, migration and registry items
		// (examples/plugins/announcements).
		Plugins(announcements.New().NavigationGroup("Content").NavigationSort(3)).
		RenderHook(hook.SidebarFooter, layout.Custom("app.version").Props(map[string]string{"version": panel.Version})).
		Dashboard(Widgets()...).
		// The bell: exports, imports and the posts' "Send me a
		// notification" report here. Broadcasting is off by default, so
		// the bell polls (R10).
		DatabaseNotifications().
		// Cmd+K or Ctrl+K searches posts, tags and authors (the
		// global-search registry item).
		GlobalSearch().
		// Admins may add an authenticator app or email codes to their
		// sign-in. The seeded mfa@example.com must set one up first.
		MFA(mfa.App(mfa.Issuer("Blog Admin")), mfa.Email(), mfa.RequiredFor(MustUseMFA))
}

// MustUseMFA picks the admins who must set up two-factor authentication:
// in this demo, the seeded mfa@example.com. A real app might pick every
// admin.
func MustUseMFA(_ context.Context, u *models.User) bool {
	return u.Email == "mfa@example.com"
}
