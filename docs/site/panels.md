# Panels

A panel is one admin area: its URL path, users, login page, navigation, theme, resources, pages and dashboard. An app may have several. The blog has `/admin` for admins and `/app` for writers.

```go
func Panel() *panel.Panel[models.User] {
	return panel.New[models.User]("admin").
		Brand("Blog Admin").
		RegisterGlobalResetRoute().
		Profile().
		Access(func(_ context.Context, u *models.User) error {
			if !u.IsAdmin {
				return auth.Deny("Only admins may use the admin panel.")
			}
			return nil
		}).
		Theme(theme.Theme{Primary: palette.Indigo, Gray: palette.Zinc, DarkMode: theme.DarkModeSystem}).
		Locales("en", "de").
		Translations(applang.Files).
		Resources(
			resource.New[models.Post](PostResource{}),
			resource.New[models.Category](CategoryResource{}),
		).
		Pages(Pages()...).
		Dashboard(Widgets()...)
}
```

Register panels with `tungsten.New(admin.Panel(), writer.Panel())` in `bootstrap/app.go` ([Installation](./installation.md#register-a-panel)).

## Identity

| Method | Effect |
|---|---|
| `panel.New[U](id)` | A panel with ID `id`, served at `/` + `id`. `U` is the signed-in user's model type. |
| `Path("/backoffice")` | Serves the panel at another path. |
| `Brand("Blog Admin")` | The name at the top of the sidebar and on the login page. The default is "Admin". |
| `BrandLogo(light, dark...)` | An image instead of the brand name, with an optional dark-mode image. |
| `Favicon(url)` | The icon of the panel's pages. |

Panel IDs must be unique. Route names are prefixed with the ID, such as `admin.posts.edit`.

## Contents

| Method | Effect |
|---|---|
| `Resources(rs...)` | The panel's [resources](./resources.md). |
| `Pages(ps...)` | [Custom pages](./custom-pages.md), at `/{panel}/pages/{slug}`. |
| `Dashboard(ws...)` | The [widgets](./widgets.md) on the dashboard at `/{panel}`. |
| `DashboardColumns(n)` | The dashboard grid's columns from medium screens up. The default is 2. |
| `Plugins(ps...)` | [Plugins](./plugins.md), registered after the panel's own settings. |
| `RenderHook(name, components...)` | Components in a shell slot on every page ([render hooks](./plugins.md#render-hooks)). |

## Users, login and access

| Method | Effect |
|---|---|
| `Access(fn)` | The gate every panel request passes after sign-in. Return an error to refuse with 403. |
| `LogoutOnDenied()` | Signs a refused user out and shows the denial on the login page, instead of a 403. |
| `UseAppLogin("login")` | Sends guests to the app's own login route instead of the panel's login page. |
| `LoginIdentifier("username")` | The login form's identifier field. The default is `email`. |
| `LoginThrottle(n)` | Failed logins a minute per identifier and IP. The default is 5. |
| `PasswordReset()` | Adds "Forgot your password?" to the login page. |
| `RegisterGlobalResetRoute()` | Registers the app's `password.reset` route and turns on `PasswordReset`. |
| `Profile()` | A profile page for name, email and password. |
| `Registration()` | A sign-up page at `/{panel}/register`, linked from the login page. |
| `EmailVerification()` | Keeps users with an unverified address out until they open the link mailed to them. |
| `MFA(opts...)` | Two-factor authentication: an authenticator app, email codes and recovery codes. |
| `UserDisplay(fn)` | How the shell shows the user: `panel.UserInfo{Name, Email, AvatarURL}`. |
| `Before(fn)` | Runs before every resource's `Can`. |
| `StrictAuthorization()` | Makes a resource without `Can` a startup error. |

See [Authentication](./auth.md).

## Appearance and language

| Method | Effect |
|---|---|
| `Theme(theme.Theme{...})` | Colours, radius, font and dark mode ([Theming](./theming.md)). |
| `Locales("en", "de")` | The locales users may pick, the default first. Without it, the panel follows `APP_LOCALE` ([Translations](./i18n.md)). |
| `Translations(fsys)` | Your `<locale>.json` catalogues. |

## Requests

| Method | Effect |
|---|---|
| `Middleware(mw...)` | Middleware on the panel's pages, after authentication and the access gate. |
| `BulkLimit(n)` | The most records a bulk action may run on unless it is chunked. The default is 10,000. |
| `UploadDisk(name)` | The disk file uploads stage files on. The default is the app's default disk. |
| `DatabaseNotifications()` | The bell in the header, which exports, imports and queued actions report through ([Notifications](./notifications.md)). |

## Navigation

Resources and custom pages appear in the sidebar by their `Navigation` setting. Declare groups to set their order and icons, and add links of your own:

```go
panel.New[models.User]("admin").
	NavigationGroups(
		panel.Group("Content").Icon(icon.Inbox),
		panel.Group("Examples").Icon(icon.Settings).Collapsible(),
	).
	NavigationItems(
		panel.Item(lang.Key("writer.nav.admin"), "/app").Icon(icon.Pencil).Sort(100),
	).
	UserMenu(
		panel.MenuLink(lang.Key("writer.menu.site"), "/").Icon(icon.Globe).NewTab(),
	)
```

- `panel.Group(label)` takes `Icon`, `Collapsible` and `Collapsed`. Groups named by resources but not declared follow the declared ones.
- `panel.Item(label, url)` takes `Icon`, `Group`, `Sort`, `NewTab`, `ActiveOn("admin.reports.*")`, `VisibleWhen(fn)` and `Badge(fn)`.
- `panel.MenuLink(label, url)` and `panel.MenuSeparator()` go in the user menu, between the profile link and the logout button.
- `NavigationUsing(fn)` receives the built groups for each request and returns the ones to show.

Resources add a badge with a `NavigationBadge` method ([Resources](./resources.md#navigation-badges)).

## Global search

```go
panel.New[models.User]("admin").GlobalSearch()

func (PostResource) Configure(c *resource.Config) {
	c.RecordTitle = "title"
	c.GlobalSearch = []string{"title", "slug", "author.name"}
}
```

`GlobalSearch()` puts a search button in the topbar, which also opens with Cmd+K or Ctrl+K (`GlobalSearchKeys("mod+k", "/")` changes the shortcuts). It searches every resource whose `Config.GlobalSearch` lists attributes: fields, or fields of a belongs_to relationship. Each word of the search must match one of them. Results come grouped by resource, at most `GlobalSearchLimit` per resource (default 5), titled by `RecordTitle`, and link to the record's view page, else its edit page, else the list. A `GlobalSearchDetails(c, rec) []resource.Detail` method adds lines under each result.

The search answers only with resources the user may list (`ViewAny`), within each resource's query scope and the current tenant. A panel with `GlobalSearch` and no searchable resource fails at startup. The dialog is the opt-in `global-search` item (`laravel tungsten:install --with global-search`); its library, cmdk, loads the first time the search opens.

## Tenancy

`Tenancy(tenancy.New(...))` makes the panel serve many tenants, each under its own URL prefix or subdomain, with a tenant switcher in the sidebar. See [Tenancy](./tenancy.md).

## Several panels

Each panel has its own login page, theme, locales and resources. The same model type may back resources in two panels with different definitions. The blog's writers' panel lists published posts read-only:

```go
panel.New[models.User]("app").
	Brand("Blog Writers").
	UseAppLogin("login").
	Theme(theme.Theme{
		Primary:  palette.Emerald,
		Gray:     palette.Stone,
		Radius:   theme.Rem(0.75),
		DarkMode: theme.DarkModeLight,
	}).
	StrictAuthorization().
	Resources(resource.New[models.Post](PostResource{}))
```

Laravel for Go has one user type per app, so both panels sign in `models.User`. Tell admins from other users with a column, such as the blog's `is_admin`, and check it in `Access`.
