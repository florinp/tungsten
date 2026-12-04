# Subsystem: Panels

A **panel** is one admin area mounted under a path, such as `/admin` or `/app`. It has its own resources, custom pages, dashboard widgets, navigation, theme, access gate and middleware. `tungsten.New(panels...)` turns the panels into one Laravel for Go package. A panel owns the HTTP surface: routes, middleware, shared props, error rendering and startup checks. Everything else (resources, tables, forms, actions) plugs into it.

**Status**

| Feature | Status | Reason |
|---|---|---|
| Several panels per app, path, brand, logo, favicon | v1 | Core of the product |
| Access gate `Access(func)` | v1 | ADR-010 |
| Panel middleware, render hooks, plugins | v1 | Extensibility (`plugins-and-extensibility.md`) |
| Theme, locales | v1 | ADR-009, ADR-012 |
| Domain-based panels (`Domain("admin.example.com")`) | later | Designed here. Trivial once tenancy (ADR-010) exercises domain routing |
| Per-panel auth guard | dropped | Laravel for Go has one `auth.Session[U]` with fixed session keys (ADR-010) |
| Per-panel compiled CSS (`viteTheme`) | dropped | ADR-009 option C |
| Livewire "persistent middleware" | dropped | Every request goes through the router; there are no Livewire update requests (research/filament.md, "Livewire-coupled mechanisms") |

## Responsibilities

- Hold the panel configuration: ID, path, brand, access gate, theme, locales, middleware, resources, pages, widgets, plugins, navigation extras and render hooks.
- Register every panel route (ADR-011) inside the app's web stack through `Registrar.Web`.
- Install the panel middleware chain:
  1. set the current panel
  2. locale
  3. authenticate
  4. access gate
  5. tenant (later)
  6. developer middleware
  7. share `tungsten.*` props
- Build the shared `admin` prop: protocol, version, panel, brand, navigation, user, theme, locale, render hooks and messages (ADR-001).
- Run startup checks for every resource, page and plugin (ADR-005 "Startup checks"), and fail startup with all errors listed.
- Render panel errors (403, 404, 419, 500) as `tungsten/Page` with kind `error` inside the shell.
- Sign page references (`wire.Page.Signature`) and verify them on internal endpoints.

**Not responsible for:**

- Building a resource's pages (`resources-and-pages.md`).
- Composing the navigation tree (`navigation.md`).
- Login pages (`auth-and-mfa.md`).
- The theme maths (`theming-and-i18n.md`).

## Go API sketch

```go
package panel

// Panel is one admin area for the app's user type U (ADR-010).
type Panel[U any] struct { /* unexported fields */ }

func New[U any](id string) *Panel[U]

func (p *Panel[U]) Path(path string) *Panel[U]                    // default "/" + id
func (p *Panel[U]) Brand(name string) *Panel[U]
func (p *Panel[U]) BrandLogo(light, dark string) *Panel[U]        // URLs (public/ or /vendor/...)
func (p *Panel[U]) Favicon(url string) *Panel[U]
func (p *Panel[U]) Access(fn func(ctx context.Context, u *U) error) *Panel[U]
func (p *Panel[U]) Before(fn func(ctx context.Context, u *U, a resource.Ability) (allow, decided bool)) *Panel[U]
func (p *Panel[U]) StrictAuthorization() *Panel[U]
func (p *Panel[U]) Middleware(mw ...web.Middleware) *Panel[U]     // runs after authentication and the access gate
func (p *Panel[U]) Theme(t theme.Theme) *Panel[U]
func (p *Panel[U]) Locales(def string, more ...string) *Panel[U]
func (p *Panel[U]) Translations(fsys fs.FS) *Panel[U]
func (p *Panel[U]) Resources(rs ...resource.Any) *Panel[U]
func (p *Panel[U]) Pages(ps ...*CustomPage) *Panel[U]
func (p *Panel[U]) Dashboard(ws ...widget.Widget) *Panel[U]       // widgets on the dashboard page (widgets.md)
func (p *Panel[U]) Plugins(ps ...plugin.Plugin) *Panel[U]
func (p *Panel[U]) RenderHook(name hook.Name, n schema.Component) *Panel[U]
func (p *Panel[U]) NavigationGroups(gs ...*NavGroup) *Panel[U]    // navigation.md
func (p *Panel[U]) NavigationItems(is ...*NavItem) *Panel[U]
func (p *Panel[U]) UserMenu(is ...*MenuItem) *Panel[U]
func (p *Panel[U]) MaxContentWidth(w Width) *Panel[U]             // Width: Full, SevenXL (default), ...
func (p *Panel[U]) SidebarCollapsible(icons bool) *Panel[U]
func (p *Panel[U]) Breadcrumbs(on bool) *Panel[U]                 // default true
func (p *Panel[U]) ClientValidation(on bool) *Panel[U]            // ADR-004
func (p *Panel[U]) UnsavedChangesAlert(on bool) *Panel[U]         // default true
func (p *Panel[U]) Login(page *CustomPage) *Panel[U]              // replace the login page (auth-and-mfa.md)
func (p *Panel[U]) UseAppLogin(routeName string) *Panel[U]
func (p *Panel[U]) PasswordReset() *Panel[U]                      // see auth-and-mfa.md for the mail.Recipient constraint
func (p *Panel[U]) Profile(on bool) *Panel[U]
// Later: Domain(pattern), Tenancy(...), MFA(...), DatabaseNotifications(...), GlobalSearch(...)

// Any erases U so tungsten.New can accept panels of different user types.
type Any interface {
	ID() string
	register(app *laravel.Registrar) error // unexported: only panel.Panel[U] implements Any
}

// Registrar is the non-generic view of a panel that plugins receive.
type Registrar interface {
	ID() string
	Resources(rs ...resource.Any)
	Pages(ps ...*CustomPage)
	Dashboard(ws ...widget.Widget)
	RenderHook(name hook.Name, n schema.Component)
	NavigationItems(is ...*NavItem)
	Middleware(mw ...web.Middleware)
}

// CustomPage is a panel page that is not a resource page (ADR-011, kind "custom").
type CustomPage struct { /* ... */ }

func Page(slug string) *CustomPage
func (c *CustomPage) Title(s string) *CustomPage
func (c *CustomPage) Navigation(n resource.Nav) *CustomPage
func (c *CustomPage) Can(fn func(ctx context.Context) error) *CustomPage
func (c *CustomPage) Content(fn func(c schema.Context, s *schema.Schema) *schema.Schema) *CustomPage  // Go-only page
func (c *CustomPage) HeaderActions(as ...action.Any) *CustomPage
func (c *CustomPage) Handle(h web.Handler) *CustomPage           // React escape hatch: handler calls tungsten.Render
```

```go
package tungsten

type Package struct { /* panels */ }

func New(panels ...panel.Any) *Package
func (p *Package) Register(app *laravel.Registrar) error   // laravel.Package

// Render renders a developer-written Inertia page inside the panel shell (ADR-011).
func Render(r *web.Request, component string, props inertia.Props) *web.Response
```

**Usage:**

```go
tungsten.New(
	panel.New[models.User]("admin").
		Path("/admin").
		Brand("Acme").
		Access(func(c context.Context, u *models.User) error {
			if !u.IsAdmin { return auth.Deny("") }
			return nil
		}).
		Resources(resource.New[models.Post](appadmin.PostResource{})).
		Pages(panel.Page("settings").Title("Settings").Content(appadmin.Settings)).
		Dashboard(appadmin.Widgets()...),   // []widget.Widget; see widgets.md
	panel.New[models.User]("app").Path("/app").Access(appadmin.CustomerAccess),
)
```

Two panels may share `U`, and they may also use different user types, but the app has only one `auth.Session[U]` (ADR-010). A panel whose `U` differs from the session's user type fails the startup check "panel user type `X` does not match the session guard".

## Wire / TypeScript

Shared prop `admin` (ADR-001). It is generated from `wire.Shell`:

```ts
export interface Shell {
    protocol: number;              // 1
    version: string;               // Go module version, from ReadBuildInfo
    panel: { id: string; path: string; brand: string; logo?: { light: string; dark?: string }; favicon?: string };
    navigation: NavGroup[];        // navigation.md
    userMenu: MenuItem[];
    user: { name: string; email?: string; avatarUrl?: string } | null;
    theme: ThemeVars;              // theming-and-i18n.md, wrapped in Once
    locale: { code: string; dir: 'ltr' | 'rtl'; available: { code: string; label: string }[] };
    hooks: Partial<Record<HookName, WireNode[]>>;   // render hooks
    layout: { maxContentWidth: string; sidebarCollapsible: 'icon' | 'offcanvas' | 'none'; breadcrumbs: boolean };
    features: { clientValidation: boolean; unsavedChangesAlert: boolean };
}
```

**React contract.** The registry file `components/tungsten/page.tsx` exports `AdminPage`:

1. It reads `usePage<AdminPageProps>()`.
2. It renders `<AdminShell>`: `SidebarProvider` + `AppSidebar` + header + main.
3. It dispatches on `page.kind` to the page-kind components: `ListPage`, `CreatePage`, `EditPage`, `ViewPage`, `DashboardPage`, `CustomPage`, `AuthPage`, `ErrorPage`.

Core hooks used:

- `useShell()`, a typed `usePage().props.admin`
- `useProtocolGuard()`, the version check from ADR-003
- `usePanelUrl(path)`
- `<PanelTheme>` (ADR-009)
- `<HookOutlet name="...">`, which renders `tungsten.hooks[name]` through the node renderer

## shadcn components

- `sidebar`, plus the components it pulls in: `button`, `input`, `separator`, `sheet`, `skeleton`, `tooltip`
- `breadcrumb`
- `dropdown-menu` (user menu)
- `avatar`
- `sonner` (toaster; `notifications.md`)
- `scroll-area`
- `alert` (error pages)
- `empty` (404)

No extra library. Gap: none.

## Server behaviour

**Startup, in `tungsten.Package.Register`** (https://laravel.com/go/docs/packages#the-register-method):

1. For each panel, build every resource definition once with a probe context. Validate field and column names against `data.FieldMap`, relations against `model:"..."` tags, duplicate IDs, slugs (`-` is reserved), custom component keys and the user type. Collect all errors. Return them joined, so that startup stops and names the package (https://laravel.com/go/docs/packages#checks-at-startup). Assign results instead of appending, because `Register` may run more than once (same page).
2. Register routes with `app.Web(func(route *routing.Router, cfg *config.Config) {...})`. The panel group is `route.Prefix(path).Name(id + ".").Middleware(stack...)` (https://laravel.com/go/docs/packages#routes; https://laravel.com/go/docs/routing#route-groups). Add `WithHead(head.Head{Robots: "noindex, nofollow"})` (research/laravel-go.md Part B §2). Add a panel-local `Fallback` so 404s render in the shell; a fallback only handles paths under its group's prefix (https://laravel.com/go/docs/routing#fallback-routes).
3. Register commands (`admin:*`, `make:tungsten-*`) once per app with `app.Commands` (https://laravel.com/go/docs/packages#commands).
4. Register error rendering with `app.Errors(web.Errors{Render: ...})`. It answers only when `r.RouteIs(id + ".*")`; the app's own `Render` runs first (https://laravel.com/go/docs/errors#errors-from-packages).
5. Call each plugin's `Register(p panel.Registrar)` (`plugins-and-extensibility.md`).

**Per request: middleware order inside the panel group.** These run after the app's web stack, which includes `auth.Session[U]` and `inertia.Middleware` (research/laravel-go.md Part B §2, "Mounting a whole `/admin` sub-tree"):

1. `panel.Current{ID}` stores the panel in the context (`panel.FromContext(ctx)`), using the context-value pattern (https://laravel.com/go/docs/context#adding-values-of-your-own).
2. `lang.Locale{}` resolves the locale (ADR-012).
3. `panel.Authenticate[U]{Panel: id}` redirects guests to `<id>.login` and stores the intended URL (ADR-010). Auth pages skip this.
4. The access gate calls `Access(ctx, user)`. A denial gives 403, rendered inside the shell with the denial message.
5. Tenant middleware (later).
6. Developer `Middleware(...)`.
7. `panel.Share{}` calls `inertia.Share(r, "tungsten", shell)`. The navigation and user are computed lazily per request. Badges are a deferred group (https://laravel.com/go/docs/inertia#shared-data).

**Page signature:**

- `Signature = base64(HMAC-SHA256(APP_KEY-derived key, panel|routeName|recordKey|operation|userID))`.
- The internal endpoints `/-/eval`, `/-/options`, `/-/actions/*` and `/-/uploads` verify it before rebuilding the page (ADR-002, ADR-007).
- It contains no expiry, because re-authorization happens on every call anyway.
- Key derivation uses the app's encryption key through `crypt` (https://laravel.com/go/docs/encryption). The exact key-derivation API is UNVERIFIED.

**Rate limiting:** internal JSON endpoints get `middleware.ThrottlePerMinute(120)` per user (https://laravel.com/go/docs/rate-limiting#throttling-routes).

## Dependencies

- **Subsystems:** `navigation.md` (tree), `resources-and-pages.md` (routes per resource), `auth-and-mfa.md` (login routes, `Authenticate`), `theming-and-i18n.md`, `plugins-and-extensibility.md`, `widgets.md` (dashboard).
- **Laravel for Go:**
  - `laravel.Package` and `Registrar.Web/Commands/Errors/Migrations/Schedule` (https://laravel.com/go/docs/packages)
  - `routing.Router` `Prefix/Name/Middleware/WithHead/Fallback` (https://laravel.com/go/docs/routing#route-groups)
  - `inertia.Share`, `inertia.Render`, `inertia.Defer` and `inertia.Once` (https://laravel.com/go/docs/inertia#shared-data)
  - `auth.User[U]`, `auth.Check` (https://laravel.com/go/docs/authentication#retrieving-the-logged-in-user)
  - `r.RouteIs` (https://laravel.com/go/docs/routing#accessing-the-current-route)
  - `urls.Route` for URL building (https://laravel.com/go/docs/urls#urls-for-routes)
  - `runtime/debug.ReadBuildInfo` (stdlib)

## Testing

- `tungstentest.Panel(client, id)` builds a panel handle. `.ActingAs(&user)` wraps `(c *Client) ActingAs[U]` (src: laraveltest/auth.go:22).
- `tungstentest.Panel(...).Get("/")` checks `AssertInertia("tungsten/Page")` and `AssertShell(func(s wire.Shell))`.
- Access-gate tests use `AssertForbidden` (https://laravel.com/go/docs/testing#status-assertions).
- Startup-check tests call `laravel.New(options)` and assert on the returned error (https://laravel.com/go/docs/packages#testing-packages).

## Open questions

1. **Should `tungsten.New` accept configuration from env (`ADMIN_PATH`)?** Recommended: no. Go config only, so registration stays explicit.
2. **Should the `/-/` prefix for internal endpoints be configurable?** Recommended: no. It is reserved, and startup rejects a resource slug `-`.
3. **Should panels share one registered set of `admin:*` commands, or get one per panel?** Recommended: one set, with a `--panel=<id>` flag that defaults to the first panel.
4. **Should the signature include the user ID?** Recommended: yes. A page reference copied to another user's session then fails fast with 419 "page expired" instead of a confusing 403.

## As built (M5)

- An app may run several panels; `tungsten.New(admin.Panel(), writer.Panel())` checks that their IDs differ. Each has its own login (or `UseAppLogin`), Access gate, theme, locales and navigation.
- Panel routes: `<panel>.login`, `.login.store`, `.logout`, `.password.request`, `.password.email`, `.password.reset`, `.password.update`, `.profile`, `.profile.update`, `.dashboard` and `.internal.locale`, besides the resource routes (ADR-011).
- Error pages: a panel middleware renders error responses under the panel path as a `tungsten/Page` of kind `error` inside the shell, with the status kept. It skips validation errors, JSON requests, 401s, errors that render themselves, and 5xx in debug mode. `Registrar.Errors` was not used because the kernel runs it outside the Inertia middleware. Unknown URLs under the panel reach a panel fallback, so a guest is sent to the login page and a signed-in user sees the 404 page.

## As built (M8, first half)

- **Plugins.** `Plugins(ps...)` and `PluginList()`. `Resources`, `Pages`, `Dashboard`, navigation, user menu, `Middleware` and `Translations` now record the app's own settings; `Check()` first rebuilds the effective lists from those and the plugins' (`plugins-and-extensibility.md`). Call `Check()` before `Unauthorized()`, so plugin resources are counted.
- **Render hooks.** `RenderHook(name, components...)` and `ScopedRenderHook(name, scope, components...)`, the same as the plugin registrar's.
- **Custom pages.** `Pages(panel.Page(slug)...)`. A page has a `Title`, `Subheading`, `Navigation(resource.Nav)` and `Can(func(ctx) error)`, which gives a 403 when it refuses. It has exactly one body:
  - `Content(fn)`: a read-only schema (entries, layouts) over `State(fn)`;
  - `Form(fn)` with `State` and `Save(func(ctx, state) error)`: a form posted to the page, validated with the M2 pipeline, then a "Saved" notification and a redirect back. Live fields, uploads, actions and remote selects are refused at startup, because their endpoints belong to resource pages;
  - `Component(key)` with `Props` and `Data(fn)`: a React component registered with the kind `page`, which gets `props.config` and `props.data`;
  - `Widgets(ws...)` with `Columns(n)`: an extra dashboard (page kind `dashboard`);
  - `Handle(web.Handler)`: the developer's own handler, which may call `tungsten.Render(r, "admin/Reports", props)` to render a React page inside the shell with `AdminLayout`.
- The routes are `GET /{panel}/pages/{slug}` (`<panel>.pages.<slug>`) and, for forms, `POST` (`<panel>.pages.<slug>.save`). Slugs are lower kebab case and unique per panel. A page shows in the navigation as `page.<slug>` unless `Nav.Hidden` or `Can` hides it. Header actions on custom pages are not built yet.
- **Error pages** still render through panel middleware. `Registrar.Errors` is not used, and plugins have no error hook of their own (`plugins-and-extensibility.md`).

## As built (M10)

- `Tenancy(t)` makes the panel tenant-aware (`tenancy.md`, "As built (M10)"). `Check()` scopes every resource, plugin resources included, and fails for one it can't scope or one shared with a panel without tenancy.
- In route mode the panel's pages are under `/{panel}/{tenant}`; login, logout, locale and password reset stay at `/{panel}`. `GET /{panel}` redirects to the user's tenant, and `/{panel}/new` registers one. In domain mode the pages are under `Domain(cfg.Domain).Prefix("/{panel}")`.
- URLs come from `base(ctx)`. App code links with `panel.URL(ctx, "/projects")`.
- The shell gets `tungsten.tenant` (`current`, `switcher`, `menu`, `searchable`). Outside a tenant (the register page) the navigation is empty.

## As built (M11)

- `MFA(opts...)`, `Registration()` and `EmailVerification()` (auth-and-mfa.md, "As built (M11)"). `Check()` reports what each needs from `U`.
- The gate chain is authenticate, `Access`, second factor, email verification, tenant resolution, share, stage. The MFA routes sit behind share only; the setup pages behind the second-factor gate in setup mode; the verification routes behind the first three gates.
- The shell's `signedIn` (navigation, user menu) also needs a passed second factor and, with verification on, a verified address. `auth.mfa` in the shared props links to the MFA page.
- `panel.Any` has `HasMFA()`, so `tungsten.Register` migrates `tungsten_mfa` when a panel needs it.
