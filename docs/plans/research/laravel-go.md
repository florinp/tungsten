# Laravel for Go: research notes

- **Checked:** 2026-12-03, against `go.laravel.com v0.1.1`, the version pinned in this repository's `go.sum`. That release's docs ship inside the module and are published at `https://laravel.com/go/docs/<slug>`; spot checks of the live validation and routing pages found no API difference.
- **Citations:** every fact cites the docs URL it came from. `(src: path)` means the fact was also confirmed in the module source (`$GOMODCACHE/go.laravel.com@v0.1.1/<path>`). `laravel/go:<path>` is the starter application (github.com/laravel/go, branch `0.x`).
- **Labels:** **UNVERIFIED** marks anything not confirmed. "Inference" and "Design note" lines are planning analysis, not framework facts.
- **Structure:** Part A covers packages, Inertia, Vite and the starter app. Part B covers the HTTP layer: routing, middleware, validation, errors, storage and i18n. Part C covers data, auth, notifications, console and testing.

# Part A: packages, Inertia, Vite, starter app

## Sources and method

- Version studied: `go.laravel.com v0.1.1`, the version pinned in this repository's `go.sum`. Its docs ship inside the module as `docs/<slug>.md`, and each one is published at `https://laravel.com/go/docs/<slug>`. The citations below use the published URL. `(src: path)` marks a fact also checked against the module source at `$GOMODCACHE/go.laravel.com@v0.1.1/`.
- Docs sidebar (https://laravel.com/go/docs/documentation): Getting Started, Architecture Concepts, The Basics, Frontend, Digging Deeper, Database, Models, Security (Authentication, Authorization, Email Verification, Encryption, Hashing, Resetting Passwords, Social Login), Communication, Utilities, Testing. There is **no localization or translation page** in the sidebar.
- The starter application is the `laravel/go` repository, branch `0.x` (https://github.com/laravel/go). Files are cited as `laravel/go:<path>`.

## Starter application (what a host app looks like on day one)

- `bootstrap/app.go` returns `laravel.Options{Routes, Middleware, Views, Drivers, Migrations, Schema, Seeders, Commands, Schedule, Listeners, Jobs, Services}`. It appends `auth.Session[models.User]{}` then `inertia.Middleware{Share: share, ErrorPage: "Error"}` to `m.Web`. (laravel/go:bootstrap/app.go)
- `main.go` is `laravel.Run(bootstrap.Options())`. (laravel/go:main.go)
- `routes/web.go` has signature `func Web(route *routing.Router, cfg *config.Config)` and ends with `route.Fallback(...)` returning `web.Abort(404)`. (laravel/go:routes/web.go)
- Services: `services.New(env *config.Env, app *laravel.App) Services`, registered with `laravel.BuildServices(services.New)`, read with `laravel.ServicesOf[*Services](ctx)`. (laravel/go:services/services.go)
- Models are plain structs with `json` tags; `models.CurrentUser(ctx)` wraps `auth.User[User](ctx)`. (laravel/go:models/user.go)
- Frontend: `package.json` pins `@inertiajs/react ^3.8.0`, `@inertiajs/vite ^3.8.0`, `react ^19.3`, `tailwindcss ^4.3.3` with `@tailwindcss/vite`, `typescript ^5.9`, `laravel-vite-plugin ^3.2`, and **Vite+** (`vite` aliased to `@voidzero-dev/vite-plus-core`, scripts `vp dev` / `vp build` / `vp check`). (laravel/go:package.json)
- `resources/js/app.tsx` is only `createInertiaApp({ serverHead: true, progress: {...} })` with **no `resolve` callback**: the `@inertiajs/vite` plugin resolves pages. (laravel/go:resources/js/app.tsx, laravel/go:vite.config.ts)
- `tsconfig.json` maps `@/*` to `./resources/js/*`. (laravel/go:tsconfig.json)
- `resources/css/app.css` is Tailwind 4 (`@import 'tailwindcss'`, `@theme {...}`). There is **no `components.json`** and no `resources/js/components/ui`: shadcn/ui is **not** preinstalled. (laravel/go file tree, branch 0.x)
- The root view `resources/views/app.html` loads `{{vite "resources/js/app.tsx" (print "resources/js/pages/" .Component ".tsx")}}`, so every Inertia component name must map to a file under `resources/js/pages`. (laravel/go:resources/views/app.html)
- Tests: `tests.New(t, ...)` wraps `laraveltest.New(t, bootstrap.Options(), ...)` with `laraveltest.Env(...)` and `laraveltest.RefreshDatabase`. (laravel/go:tests/tests.go)

## Package development

All from https://laravel.com/go/docs/packages unless noted.

- A package is any type with `Register(app *laravel.Registrar) error`. Laravel calls `Register` at startup before serving requests or running commands; returning an error stops startup and the error names the package type. (#the-register-method, #checks-at-startup)
- **Registrar methods** (#what-a-package-can-add): `Env()`, `Config()`, `Services`, `Web`, `API`, `Bare`, `Channels`, `Middleware`, `Views`, `ViewFuncs`, `Assets`, `Migrations`, `Seeders`, `Commands`, `Jobs`, `Workflows`, `Schedule`, `Listeners`, `Ticks`, `Features`, `Errors`, `LogHandler`, `CacheStore`, `SessionStore`, `FeatureStore`, `WorkflowStore`, `Mailer`, `QueueConnection`, `NotificationChannels`, `SlackActions`, `SearchEngine`.
- Installation is two explicit steps: `go get`, then list the value in `laravel.Options{Packages: []laravel.Package{...}}`. Packages register in list order. **Application options apply after every package**, so the app can change or remove what a package adds. (#installing-a-package, #listing-the-package)
- Local development of a package beside an app uses `go work init . ../pkg`. (#adding-the-module)
- **Configuration pattern**: read settings from `app.Env()` at the top of `Register` (`env.Bool`, `env.String`), then apply `configure ...func(*Config)` functions passed to `New`. Invalid env values stop startup with all invalid settings listed. (#configuration)
- **Services**: `app.Services(q)` registers a value; `laravel.ServicesOf[*T](ctx)` looks it up by type; two packages registering the same type stop startup; the documented convention is a `From(ctx)` function that panics when the package is not installed. (#services)
- **Routes**: `app.Web(func(route *routing.Router, cfg *config.Config){...})` adds routes to the web group (session, CSRF, and the app's `m.Web` middleware, including `inertia.Middleware`); `app.API` adds under `/api`; `app.Bare` adds routes with no prefix and no group middleware. Route names should start with the package name; apps link with `urls.Route(r, "name")`. (#routes)
- **Middleware**: `app.Middleware(func(m *laravel.Middleware){ m.Web.Append(X{}) })`; apps remove it with `m.Remove(pkg.X{})`. (#middleware)
- **Views**: embed with `//go:embed`, register `app.Views("ns", fsys)`, render `web.View("ns::name", data)`. Apps override at `resources/views/vendor/<ns>/<name>.html`. `laravel vendor:publish <ns> [view...]` copies views. (#views) In source, `vendor:publish` copies **only `.html` and `.txt` view files** and skips files that already exist; it cannot publish JS/TS. (src: vendor_publish.go)
- **Assets**: `app.Assets("ns", fsys)` serves embedded files at `/vendor/<ns>/<path>`; `vendorAsset "ns" "file"` in views and `view.VendorAsset(r, ns, file)` in Go append a content hash (`?id=...`). Apps override by placing files in `public/vendor/<ns>/`. (#assets)
- **Building assets with Vite**: build before release with `base: '/vendor/<ns>/'`, stable file names, commit `dist`, embed it. The documented example is "an admin dashboard's scripts". Applications then need no Node. (#building-assets-with-vite)
- **Migrations**: `app.Migrations(migrations.All...)`; package and app migrations run together **in name order**; names start with a timestamp. `laraveltest.RefreshDatabase` includes them. (#migrations)
- **Seeders**: `app.Seeders(laravel.Seeder{Name: "pkg:name", Run: fn})`; package seeders run before the app's; an app seeder with the same name replaces it. (#seeders)
- **Commands**: types with `Name()`, `Description()`, `Run(ctx, *console.Console) error`; registered with `app.Commands(&Cmd{...})`; an app command with the same name replaces the package's. (#commands)
- **Jobs and schedule**: `app.Jobs(JobType{})` must be called for every job type the package dispatches, or dispatch errors; `app.Schedule(func(ctx, *schedule.Schedule){...})`. (#commands)
- **Feature flags**: `feature.Define("pkg.flag", fn)`, `app.Features(flag)`, checked with `feature.Active(r, flag)`. (#feature-flags)
- **Errors**: give error types a `StatusCode() int` method; `app.Errors(web.Errors{Ignore, DontFlash, Render})`; the app's `Render` runs first. (#errors)
- **Idempotency**: `Register` may run more than once on the same value (for example when a test looks up migrations); assign rather than append. (#checks-at-startup)
- **Testing packages**: build a fresh app per test with `laraveltest.New(t, laravel.Options{Packages: ...}, with...)`; `laraveltest.Env`, `laraveltest.RefreshDatabase`, `laraveltest.OptionFunc` to adjust options; `laravel.New(...)` directly to test startup errors. (#testing-packages)

## Routing facts needed for mounting a panel (source)

- `routing.Router` has derived-router methods `Prefix(string)`, `Name(prefix string)`, `Domain(pattern)`, `Middleware(...web.Middleware)`, `Without(...web.Middleware)` (exclude middleware by concrete type, but not global middleware), `WithHead(head.Head)`, `JSON()`, and `Group(func(*Router))`; routes have `.Name()` and `.Middleware()`. The doc comment on `Name` uses `route.Prefix("/admin").Name("admin.")` as its example. (src: routing/router.go; https://laravel.com/go/docs/routing)
- `Domain` supports host parameters such as `{account}.example.com`, readable with `r.PathValue`. (src: routing/router.go)

## Inertia (server side)

All from https://laravel.com/go/docs/inertia unless noted.

- `inertia.Middleware` fields: `RootView` (default `"app"`), `Share func(*web.Request) (inertia.Props, error)`, `Version func(*web.Request) string` (default: Vite manifest hash), `ErrorPage string`, `EncryptHistory bool`, `RootID string`, `AllErrors bool`, `PreserveBigIntegers bool`. (#the-inertia-middleware; src: inertia/inertia.go)
- Inertia works **only on routes that run `inertia.Middleware`**; `inertia.Render` elsewhere returns a server error. (#the-inertia-middleware)
- The middleware stores its per-request state in the request context; `inertia.Share`, `inertia.Flash`, `inertia.ViewData` and friends read that state and panic or fail without it. (src: inertia/inertia.go `from`/`mustFrom`)
- On a GET Inertia visit whose `X-Inertia-Version` differs from `Version(r)`, the middleware returns `409` with `X-Inertia-Location` **without running the handler**. (src: inertia/inertia.go `Handle`). Consequence: a second Inertia client with a different asset version on routes that also run the app's middleware would loop on 409s; see ADR-003.
- Root view data `inertia.Root`: `.Body`, `.Head`, `.Component`, `.Props`, `.URL`, `.Version`, `.Data` (from `inertia.ViewData(r, key, value)`, full page loads only). (#the-root-view)
- Rendering: `inertia.Render(component, props...)`; typed pages with `inertia.RenderPage(p)` where `p` implements `inertia.Page` (`Component() string`) and is a struct with `json` tags whose fields may be `*inertia.Prop`. (#rendering-pages) `RenderPage` walks the struct with reflection. (src: inertia/page.go `collectStructProps`)
- `route.Inertia("/about", "About")` registers a handler-less page. (#rendering-pages)
- `inertia.Props` is `map[string]any`; dotted keys nest (`"auth.permissions"`). Omitted keys are absent rather than `null`. (#props)
- Prop wrappers: `inertia.Defer(fn, group...)` with `.Rescue()`, `inertia.Lazy(fn)`, `inertia.Optional(fn)`, `inertia.Always(v)`, `inertia.Merge(v)` with `.Prepend()`, `.MatchOn("id")`, `.AppendAt("data")`, `inertia.DeepMerge(v)`, `inertia.Once(v)` with `.For(d)`, `.Until(t)`, `.Fresh(cond)`, `inertia.Scroll(fn)` for `<InfiniteScroll>`. Prop functions have shape `func(ctx context.Context) (T, error)` and run after the handler returns. (#deferred-props, #lazy-deferred-and-other-props; src: inertia/props.go)
- **Partial reloads** are honoured for `router.reload({only, except})`; the test client exposes `ReloadOnly`, `ReloadExcept`, `LoadDeferredProps`, `LoadDeferredGroups`. (#testing-partial-reloads)
- Shared data: `Middleware.Share` runs before the handler; `inertia.Share(r, key, value)` from group middleware or a handler adds per-route-group shared props; a page prop replaces a shared prop of the same name; dotted keys merge into shared objects. (#shared-data)
- `errors` is always shared as an `Always` prop built from the session's error bags; with `AllErrors` each field holds `[]string`, otherwise the first message as a string. A request header naming an error bag nests the default bag under that name; with several bags and no header, errors are keyed by bag name. (src: inertia/inertia.go `validationErrors`)
- Validation flow: `r.Validate[T]()`; on failure `web.Fail(err)` redirects back and populates `errors` (`{"title": "The title field is required."}`). `web.Invalid(field, message)` adds an error after validation. (#validation-errors)
- Flash: `inertia.Flash(r, key, value)` delivers into the page's top-level `flash` field (not props), read with `usePage().flash`. (#flash-data)
- Redirects: `302` becomes `303` after PUT/PATCH/DELETE on Inertia visits; `inertia.Location(url)` forces a full reload or an external redirect. (#redirects)
- Polling with `usePoll` on the client. (#polling)
- **Live props**: `prop.Live(event)`, `.LiveOn(channel, event)`, `.Throttle(d)`, and events with `BroadcastProps()` push values; requires Inertia client `>= 3.11` and `createInertiaApp({ live: echo() })` with Reverb/Echo. (#live-props)
- Error pages: `ErrorPage: "Error"` renders `{error: {status, message}}`; a `403` carries the policy's denial message; a fallback route is needed so 404s run route middleware. Error types may implement `Respond(r) *web.Response`. (#error-pages)
- `419` on CSRF failure; a documented `Errors.Respond` recipe redirects Inertia visits back with a `303`. (#expired-pages)
- History encryption: `EncryptHistory`, `inertia.EncryptHistory(r, bool)`, `inertia.ClearHistory(r)` on logout. (#history-encryption)
- SSR: `INERTIA_SSR=true`, SSR server at `127.0.0.1:13714`, falls back to client rendering on failure. (#server-side-rendering)
- **Testing**: `AssertInertia(component)`, `AssertProp(path, want)`, `AssertPropMissing`, `AssertDeferred`, `AssertFlash`, `AssertInertiaMatches(func(*webtest.JSON))` with `Scope`, `First`, `Each`, `Has`, `Missing`, `Count`, `Where`, `Equals`, `Etc`; `Prop[T]`, `Flash[T]`. (#testing-pages) **`AssertInertia` also fails unless a file for the component exists under the app's `resources/js/pages` (any of `.tsx/.jsx/.ts/.js/.vue/.svelte`), when that directory exists.** (src: webtest/inertia.go)

## Vite

All from https://laravel.com/go/docs/vite unless noted.

- `laravel dev` runs Vite beside the app; `npm run build` writes `public/build` with a manifest. Outside debug mode the manifest is read once at startup. (#running-vite)
- Template helpers: `{{vite "entry"...}}`, `{{viteReactRefresh}}`, `{{viteAsset "path"}}`, `{{cspNonce}}`; Go: `vite.CSPNonce(r)`, `vite.WithCSPNonce(ctx, nonce)`. (#loading-your-scripts-and-styles, #content-security-policy)
- `vite.Tags` fails with "`<entry>` isn't in the manifest" when a requested entry is missing from the production manifest. (src: vite/vite.go `Tags`) Consequence: the root view's page entry (`resources/js/pages/<Component>.tsx`) must be in the host's build.
- Without a build (tests), `vite` writes an HTML comment and pages still render. (#vite-in-tests)

## Consequences for the admin framework (analysis, not docs)

1. An admin package that renders through the host's Inertia stack must have **a file under the host's `resources/js/pages`** for every Inertia component name it renders. This holds for three separate reasons: the root view template, `@inertiajs/vite` page resolution (see `research/inertia-client.md`), and `AssertInertia`. A small, fixed set of framework page components (for example `admin/Page`) keeps this to a handful of files.
2. The package can mount its panel on the web group with `app.Web` plus `route.Prefix(path).Name(id+".").Middleware(...)` and does not need its own `inertia.Middleware`. It adds panel-wide props with `inertia.Share` from its own group middleware.
3. A prebuilt-bundle frontend would need its own root view and its own Inertia asset version. Because the app's `inertia.Middleware` sits on every web route and returns 409 on version mismatch before the handler runs, such a bundle would have to run on `app.Bare` routes with a self-assembled middleware stack (session, CSRF, auth, its own `inertia.Middleware`). `Router.Without` cannot exclude the app's middleware from `m.Web` (UNVERIFIED: whether `Without` applies to group middleware added by `m.Web`; the doc comment says "whether attached on a router, route, or middleware group", which suggests it can, but only if the app's `inertia.Middleware` type can be named).
4. `vendor:publish` cannot copy TSX, so the Go side needs its own installer command for frontend files.
5. No translation system exists, so the framework ships its own (see ADR-012).


# Part B: HTTP layer

## 0. Source/doc fidelity check

- On-disk docs match the live site for `validation` and `routing`. Both have the same TOC. Spot-checked passages match: the admin group example, the resource table, the request-limits table (2 MiB / 16 MiB), "each route has 30 seconds", `route.Without(middleware.ValidateCSRFToken{})`, the custom-rule signature, and the `validation.Validate(ctx, &user)` examples. The live site shows the version as "0.x Main". https://laravel.com/go/docs/validation , https://laravel.com/go/docs/routing
- The only difference I saw is one word in the validation "Custom rules" bullet list. On disk: "such as a top-level `currency`". Live: "like a top-level `currency`". No API difference. https://laravel.com/go/docs/validation#custom-rules
- `docs/` has no localization, translation or i18n page. Its pages are: authentication, authorization, broadcasting, cache, configuration, console, context, cookies, csrf, database, deployment, development, documentation, encryption, errors, events, factories, feature-flags, filesystem, handlers, hashing, head, http-client, inertia, installation, lifecycle, logging, lottery, mail, middleware, migrations, model-relationships, models, notifications, packages, pagination, passwords, processes, queries, queues, rate-limiting, redis, requests, responses, routing, scheduling, schema, search, seeding, services, session, slack, sms, social-login, strings, structure, tasks, templates, testing, time, tracing, urls, validation, verification, views, vite, websockets, workflows.
- `texts.go` in the source root is not a translation system. It holds queued SMS ("text message") delivery: `queueSMS`, `deliverSMS` job (`JobName() "laravel.sms.deliver"`). (src: texts.go)

## 1. Directory structure, lifecycle, `laravel.Options`

### App directory structure
- Root: `go.mod` (module named `app`), `main.go`, `.env`, `package.json`, `vite.config.ts`, `database/{migrations,schema,seeders,factories}/`, `bootstrap/`, `routes/`, `handlers/`, `models/`, `resources/`, `public/`, `storage/`, `bootstrap/ssr/`, `tests/`. https://laravel.com/go/docs/structure#the-root-directory
- `resources/js/app.tsx` (Inertia entry), `resources/js/pages/` (page components; `inertia.Render("Welcome", …)` renders `Welcome.tsx`; `Error.tsx` is the error page), `resources/views/app.html` (Inertia root view), `resources/resources.go` (`Views` embed var). https://laravel.com/go/docs/structure#the-resources-directory
- `storage/app/public` backs the `public` disk, served at `/storage`. `storage/app/private` backs the `local` disk. https://laravel.com/go/docs/structure#the-storage-directory
- `bootstrap/app.go` `Options()` names the route files, views, DB drivers and services, and adds `auth.Session` and `inertia.Middleware` to web routes. `main.go` calls `laravel.Run(bootstrap.Options())`. `tests/tests.go` reuses the same `Options`. https://laravel.com/go/docs/structure#configuring-your-application
- An app has no `middleware` package of its own. Middleware lives in its feature's package, because a package named `middleware` would clash with `go.laravel.com/middleware`. https://laravel.com/go/docs/structure#routes-handlers-and-middleware
- `services/services.go` holds `Services`, `New(env *config.Env, app *laravel.App) Services` and `From(ctx) *Services`. https://laravel.com/go/docs/structure#services-and-settings
- "Laravel doesn't look through your directories, so it runs only the code that `bootstrap.Options` lists." Jobs, listeners, commands and feature flags must be registered. https://laravel.com/go/docs/structure#adding-your-own-packages
- Starter `bootstrap/app.go` (github.com/laravel/go@0.x). Verbatim essentials:
  ```go
  Routes: laravel.Routes{Web: routes.Web, API: routes.API, Channels: routes.Channels, Health: "/up"},
  Middleware: func(m *laravel.Middleware, cfg *config.Config) {
      m.Web.Append(auth.Session[models.User]{})
      m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
  },
  Services: laravel.BuildServices(services.New),
  // share() returns inertia.Props{"name": config.From(r).App.Name, "status": r.Session().Get("status")}
  ```
  Starter `routes/web.go` ends with `route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })`. (gh: laravel/go bootstrap/app.go, routes/web.go)
- Package directory structure: covered by packages.md, which is out of scope. A package is a `laravel.Package` with `Register(app *laravel.Registrar) error`. It ships views and assets as `fs.FS` (embed) under a namespace. (src: package.go)

### Lifecycle
- Boot order: (1) config from env and `.env`, then `Configure`; (2) **packages register**, seeing the final config; (3) the app's `Register`; then default middleware is built, *packages change the lists*, then the app's `Middleware` func runs last; **package routes run before the app's `routes/`**; (4) checks, where all errors are listed at once and startup is refused (e.g. two routes answering the same request). Finally `services.New` runs once. https://laravel.com/go/docs/lifecycle#creating-the-application
- No global state. The app lives in each request's, job's and command's `context.Context`. https://laravel.com/go/docs/lifecycle#creating-the-application
- Request path: kernel wraps `*http.Request` in `web.Request`, applies trusted-proxy handling, adds a request ID, strips the trailing slash, and puts the app in the context. Health route is answered before middleware. Then global middleware, then routing (405 / public file / fallback / 404). https://laravel.com/go/docs/lifecycle#the-kernel , #global-middleware-and-routing
- Route stage: timeout starts, then the route-file group middleware (`web` or `api`), then group and route middleware, then the handler. The body is read before the handler, so a malformed or too-large body fails first. https://laravel.com/go/docs/lifecycle#the-route
- `web.Fail(err)` or a panic is rendered into a response *before* outer middleware see it. Middleware always receive a finished response. The session is saved before streaming starts. `r.OnFinish` funcs run after the write. https://laravel.com/go/docs/lifecycle#sending-the-response

### `laravel.Options` fields (src: laravel.go:84-352)
- `Config *config.Config`, `Configure func(cfg *config.Config, env *config.Env)`, `Env *config.Env`, `Packages []Package`, `Routes Routes`, `Middleware func(m *Middleware, cfg *config.Config)`, `Users []UserProvider`, `Views fs.FS`, `ViewFuncs func(ctx context.Context) template.FuncMap`, `Errors web.Errors`, `Password rule.PasswordRule`, `Head head.Config`, `Logger *slog.Logger`, `LogHandler func(next slog.Handler, env *config.Env) (slog.Handler, error)`, `Drivers []db.Driver`, `QueryListener db.Listener`, `Cache cache.Store`, `CacheStores map[string]cache.Store`, `SessionStores map[string]session.Store`, `Migrations []db.Migration`, `Schema fs.FS`, `Seeders []Seeder`, `Commands []Command`, `DB *db.DB`, `Morphs []any`, `Searchable []any`, `SearchEngines map[string]search.Engine`, `SearchEmbedder search.Embedder`, `Listeners []Listener`, `Features []feature.Definition`, `FeatureStore feature.Store`, `Mailers map[string]mail.Transport`, `SlackActions []slack.Action`, `Jobs []any`, `Workflows []any`, `WorkflowStore workflow.Store`, `Register func(app *Registrar) error`, `Services func(env *config.Env, app *App) any`, `QueueConnections map[string]queue.Connection`, `NotificationChannels []notification.Channel`, `SocialProviders map[social.Provider]social.OAuth2`, `HTTP func(*httpclient.Client) *httpclient.Client`, `Lottery lottery.Results`, `Ticks []Tick`, `Schedule func(ctx context.Context, s *schedule.Schedule)`, `TracerProvider trace.TracerProvider`. (src: laravel.go)
- `laravel.Routes{Web, API func(route *routing.Router, cfg *config.Config); APIPrefix string; Bare func(...); Health string; Channels func(*routing.Channels)}`. API routes render errors as JSON and get a JSON 404 under the prefix. Bare routes have no prefix and no web/api stack. (src: laravel.go:354-382) https://laravel.com/go/docs/routing#the-default-route-files
- How options apply: "Each package registers … in order before your own options apply, so your application settings take precedence" (`Packages`). `Register` runs after all packages. `Middleware` receives defaults *after* packages changed them. (src: laravel.go doc comments; package.go:53-57 "the application's own options apply after all packages")
- `func Run(options Options)` builds via `New`, runs the command (default `serve` on 127.0.0.1:8000), prints errors and exits. `func New(options Options) (*App, error)`. `*App` implements `http.Handler`. `func (a *App) Context(ctx) context.Context`, `func (a *App) Routes() []web.Route`. (src: command.go:43, laravel.go:448,709,736) https://laravel.com/go/docs/lifecycle#running-a-command

## 2. Routing

### Router API (src: routing/router.go, resource.go, constraint.go, limits.go)
- Verbs: `Get/Post/Put/Patch/Delete/Options(uri string, handler web.Handler) *Route`, `Any`, `Match(methods []string, uri, handler)`, `Handle(pattern string, h http.Handler) *Route` (for standard handlers; body left unread), `Redirect`, `PermanentRedirect`, `View(uri, name string, data any)`, `Inertia(uri, component string)`, `Fallback(handler) *Route`, `Static(dir)`. https://laravel.com/go/docs/routing#available-router-methods
- Group builders return a **derived `*Router` sharing the same table**: `Prefix(prefix string) *Router`, `Name(prefix string) *Router`, `Domain(domain string) *Router`, `Middleware(mw ...web.Middleware) *Router`, `Without(mw ...web.Middleware) *Router`, `WithHead(h head.Head) *Router`, `JSON() *Router` (always JSON errors), `Where(name string, c Constraint) *Router`, `Limits(web.Limits) *Router`, `Timeout(time.Duration) *Router`, `Group(register func(route *Router))`. The original router is unchanged. Nested groups concatenate prefixes and middleware. https://laravel.com/go/docs/routing#route-groups
- Per-route chain on `*Route`: `Name(name)` (the router's name prefix is prepended), `Middleware(...)` (runs after the group's), `Without(...)`, `WithHead(h)`, `Where(name, c)`, `Limits(l)`, `Timeout(d)`. (src: router.go:371-400, constraint.go:98, limits.go:44-56)
- Name prefix: `route.Prefix("/admin").Name("admin.")` then `.Name("users.index")` gives `admin.users.index`. The prefix is added verbatim, so end it with `.`. https://laravel.com/go/docs/routing#route-name-prefixes
- Params: `{user}`, optional `{year?}` (trailing only), wildcard `{path...}` (last only), binding column `{post:slug}`. `r.PathValue(name) string`, `r.PathInt(name) (int64, error)` (an error passed to `web.Fail` gives 404). The most specific route wins. Ambiguous routes refuse startup. https://laravel.com/go/docs/routing#route-parameters
- Constraints: `routing.Number, Alpha, AlphaNumeric, UUID, ULID, In(values...), Matches(pattern)`. `type Constraint func(value string) bool`. A failed constraint is a 404 before middleware runs. https://laravel.com/go/docs/routing#restricting-parameter-values (src: constraint.go)
- Route-model binding is **explicit, not automatic**: `model.FromRoute[T any](r Request, param string) (T, error)` (404 error when missing). `model.FromRouteBy[T](r, param, column)`. The route key defaults to ID unless the model defines `RouteKeyName() string`, or the route names the column `{post:slug}`. Works in middleware too. https://laravel.com/go/docs/routing#models-in-route-parameters (src: model/route.go:31,41,120)
- Resource routes: `func (rt *Router) Resource(name string, resource routing.Resource)` with handler fields `Index, Create, Store, Show, Edit, Update, Destroy` and `Parameter string`. Nil fields register nothing. Names are `<name>.<action>`. The param is the singular with `-` turned into `_` (`blog-posts` gives `{blog_post}`). `Update` answers PUT or PATCH. https://laravel.com/go/docs/routing#resource-routes (src: routing/resource.go:20-44)
  | Field | Method | URI | Name |
  |---|---|---|---|
  | Index | GET | /photos | photos.index |
  | Create | GET | /photos/create | photos.create |
  | Store | POST | /photos | photos.store |
  | Show | GET | /photos/{photo} | photos.show |
  | Edit | GET | /photos/{photo}/edit | photos.edit |
  | Update | PUT/PATCH | /photos/{photo} | photos.update |
  | Destroy | DELETE | /photos/{photo} | photos.destroy |
- Nested: `route.Prefix("/photos/{photo}").Name("photos.").Resource("comments", …)`. Singleton: `route.Singleton("profile", routing.Singleton{Show, Edit, Update, …})` (no Index). For middleware on only some actions, register a subset of actions on a different router. https://laravel.com/go/docs/routing#nested-resources , #singleton-resources , #resource-middleware
- There is **no** resource route for bulk actions or other custom actions. Add plain routes beside the resource. (NOT FOUND in docs)
- Fallback: "A fallback handles only paths under its group's prefix". Longer prefixes take precedence, and public files are served before fallbacks. So a package can own `/admin/*` 404s with `route.Prefix("/admin").Fallback(h)`, and the app's catch-all fallback won't shadow it. https://laravel.com/go/docs/routing#fallback-routes (src: router.go:222-235 comment "Longer prefixes take precedence")
- Method spoofing: hidden `_method` field, which must come before file inputs in multipart. Inertia sends real PUT/PATCH/DELETE. https://laravel.com/go/docs/routing#form-method-spoofing
- Current route: `r.Route() web.Route{Name, URI, Domain, Methods, Handler, Middleware, Standard, Fields, JSON}`, `r.RouteIs("admin.*")`, `r.Is("admin/*")` (path). Empty in global middleware. https://laravel.com/go/docs/routing#accessing-the-current-route (src: web/request.go:106-132)
- Limits: defaults `Body` 2 MiB, `Uploads` 16 MiB, `Fields` 1000, `Files` 20, enforced with a 413. `.Limits(web.Limits{Uploads: 512 << 20})` on a route or router. `web.NoLimit`. Env `SERVER_MAX_INPUT_VARS`, `SERVER_MAX_FILE_UPLOADS`. https://laravel.com/go/docs/routing#request-limits
- Timeouts: 30 s per route, then 503. `.Timeout(d)` on a route or group. `0` means unlimited. https://laravel.com/go/docs/routing#timeouts
- `laravel route:list [--middleware|-v] [--json] [--path=admin] [--name=…]`. https://laravel.com/go/docs/routing#listing-your-routes

### Mounting a whole `/admin` sub-tree from a package
- `Registrar.Web(routes func(route *routing.Router, cfg *config.Config))` registers "browser routes alongside Routes.Web, running with the web middleware stack". `Registrar.API(...)` and `Registrar.Bare(...)` work the same way. (src: package.go:117-140)
- In `newRouter`, every web route function (packages first, then the app's) receives `router.Middleware(m.Web...)`, using the **final** `m.Web` after the app's `Middleware` func. Package web routes therefore also get the app's `auth.Session[models.User]{}` and `inertia.Middleware{…}`. (src: router.go:21-35, laravel.go:996-1030)
- Pattern (from documented APIs): `app.Web(func(route *routing.Router, cfg *config.Config) { admin := route.Prefix("/admin").Name("admin.").Middleware(adminStack...).WithHead(head.Head{Robots: "noindex, nofollow"}); admin.Get(...); admin.Fallback(...) })`. https://laravel.com/go/docs/routing#route-groups
- **Gotcha, verified in source.** `Router.Without(X{})` and `Route.Without` remove *every* middleware of X's concrete type from the route's final stack, including any added afterwards on the same route or group. `Route.stack()` clones the middleware and then calls `stack.Remove(route.without...)`, and matching is by type only (`sameType` uses `reflect` type, or function pointer for `MiddlewareFunc` or wrapped middleware). So `route.Prefix("/admin").Without(inertia.Middleware{}).Middleware(inertia.Middleware{RootView…})` would remove **both**. To swap in a differently configured Inertia middleware or session/auth guard for the admin sub-tree, wrap it in a distinct named type (e.g. `type adminInertia struct{ inertia.Middleware }`, which promotes `Handle`). That is INFERRED and needs a prototype. (src: routing/router.go:426-431, web/web.go:171-244)
- Order inside the admin sub-tree: global, then web group (EncryptCookies, StartSession, ValidateCSRFToken, then whatever the app appended, e.g. auth.Session and inertia.Middleware), then admin group middleware, then route middleware. https://laravel.com/go/docs/middleware#ordering
- Domain-scoped admin panels: `route.Domain("admin.example.com")` or `{tenant}.example.com`. A non-APP_URL host must be added to `TrustHosts`. https://laravel.com/go/docs/routing#domain-routing

### URL generation
- `urls.Route(ctx, name string, params ...any) (string, error)`: pairs of name and value; unknown names become query params; a model or `*model` fills its route key; `urls.Params` map form; `fmt.Stringer` types are used. Returns an **absolute** URL (request host, or `APP_URL` outside a request). https://laravel.com/go/docs/urls#urls-for-routes (src: urls/urls.go:139)
- `urls.Has(ctx, name) bool`, `urls.To(ctx, path) string`, `urls.SignedRoute`, `urls.TemporarySignedRoute(ctx, name, lifetime, params...)`, `urls.TemporarySignedRouteUntil`, `urls.TemporarySignedURL(ctx, path, lifetime, url.Values)`, `urls.Verify(ctx, *url.URL, ignore...)`. `middleware.ValidateSignature{Ignore: …}`, `r.HasValidSignature()`. Errors `urls.ErrExpired` and `urls.ErrInvalidSignature`. https://laravel.com/go/docs/urls#signed-urls (src: urls/urls.go)
- `web.RedirectRoute(name, params...)`. Template `{{route "posts.show" "post" .ID}}`. https://laravel.com/go/docs/routing#named-routes
- No Ziggy-style export of the route table to JS. `App.Routes() []web.Route` and `Router.Routes()`/`Lookup(name) (urls.NamedRoute, bool)` exist, but there's no documented way to reach them from a request or from a package's `Register`. An admin package must build URLs server-side and pass them as props, or capture routes itself at registration. (src: laravel.go:736, routing/table.go:61-72; NOT FOUND in docs)

## 3. Handlers, `*web.Request`, `*web.Response`

### Handler signature
- `type Handler func(r *Request) *Response`. A nil return becomes 204. `func (h Handler) Through(middleware ...Middleware) Handler`. https://laravel.com/go/docs/handlers#reading-the-request (src: web/web.go:39,61,75)
- The convention is one package per resource (`handlers/posts` with `posts.Index`). There's no controller struct or DI. Dependencies come from context via `services.From(r)`. https://laravel.com/go/docs/handlers#handlers-with-dependencies

### `*web.Request` (embeds `*http.Request`; is a `context.Context`) (src: web/request.go, body.go, validate.go, input.go)
- Identity, URL and negotiation: `ID()`, `IP()`, `Hostname()`, `IsSecure()`, `Root()`, `FullURL()`, `FullURLWithQuery(url.Values)`, `FullURLWithoutQuery(keys...)`, `Is(patterns...)`, `BearerToken()`, `IsJSON()`, `IsAJAX()`, `IsPrefetch()`, `ExpectsJSON()`, `WantsJSON()`, `Accepts(types...)`, `Prefers(types...) string`. https://laravel.com/go/docs/requests#request-path-host-and-method , #content-negotiation
- Route: `PathValue`, `PathInt`, `Route()`, `RouteIs(...)`, `RouteField(param)`. (src: request.go:203-272)
- Body input (all are generic methods):
  - `Bind[T any]() (T, error)` and `BindInto(dst any) error`: decode JSON, urlencoded or multipart into a struct by `json` tag. **Also accepts non-struct targets such as `map[string]any`**, which a test asserts: `r.Bind[map[string]any]()`. https://laravel.com/go/docs/requests#retrieving-input (src: web/body.go, web/validate_schema_test.go:788-796)
  - `Validate[T any]() (T, error)`, `ValidateInto(dst any) error`, `ValidateIn[T](bag string)`, `ValidateInInto(bag, dst)`. These need a **pointer to struct** and panic otherwise. (src: web/validate.go:84-125)
  - `Query[T any]() (T, error)` and `QueryInto(dst any) error`: query string only. Lenient on optional fields. A missing `rule.Required` gives 400 wrapping `*web.InputError`. https://laravel.com/go/docs/requests#query-string-input
  - `JSON[T any]() (T, error)` and `JSONInto(dst)`: decode raw JSON of any shape (top-level arrays). `PeekBody(n)`. `r.Body` keeps the raw bytes (empty for multipart). https://laravel.com/go/docs/requests#the-raw-body-and-json
  - `Transform(func(key string, value any) any)` for middleware. Struct tag `transform:"lowercase|uppercase"`. https://laravel.com/go/docs/requests#transforming-input
  - Nested form keys: `address[city]` maps to a nested struct; `items[0][sku]` maps to a slice. https://laravel.com/go/docs/requests#retrieving-input
  - The default global middleware trim strings (except passwords) and turn `""` into nil, for both body and query. https://laravel.com/go/docs/requests#retrieving-input
- Files: fields `*web.Upload` / `[]*web.Upload`. `Upload.Name`, `Upload.Size`, `ContentType()` and `Extension()` (sniffed from the bytes), `Open() (*os.File, error)`, `Path()`, `Store(ctx, disk *storage.Disk, dir string) (string, error)`, `StoreAs(ctx, disk, dir, name)`, `Attachment()`. Temp files are deleted after the response. https://laravel.com/go/docs/requests#files (src: web/upload.go:18-93)
- User, session and cookies: `User[U any]() *U` (nil for a guest), `Session() *session.Session` (panics without StartSession), `HasSession()`, `Cookie(name)`, `CookieValue(name)`. https://laravel.com/go/docs/requests#cookies , https://laravel.com/go/docs/session#interacting-with-the-session
- Context: `WithContext(ctx) *Request`, `OnFinish(func())`, `Background(func(ctx) error)`, `Report(err)`, `Page(size)` and `PageNamed(name, size)` (pagination). https://laravel.com/go/docs/context#running-work-after-the-response , #background-work (src: request.go, page.go)
- Old input: `r.Session().OldInput("email") (any, bool)`. Inertia doesn't need it. https://laravel.com/go/docs/requests#old-input

### `*web.Response` (src: web/response.go, error.go, validate.go, view.go)
- Constructors: `Text`, `HTML`, `JSON(v)`, `Created(v)` (201), `NoContent()`, `Redirect(location)`, `RedirectRoute(name, params...)`, `Back()`, `View(name, data)`, `File(path)`, `Download(path, name)`, `DiskFile`, `DiskDownload(disk, path, name)`, `Attachment(name, io.Reader)`, `Stream`, `StreamDownload(name, func(io.Writer) error)`. https://laravel.com/go/docs/responses
- Modifiers: `WithStatus(int)`, `WithHeader(k, v)`, `WithCookie(*http.Cookie)`, `WithoutCookie(name)`, `With(key, value)` (flash), `WithInput()`, `WithError(field, msg)`, `WithErrors(*InputError)`, `WithQuery(url.Values)`, `WithFragment(s)`, `Then(func(r, res) error)`, `Fragment(name)` (views). https://laravel.com/go/docs/responses#redirecting-with-flashed-session-data
- Abort and fail: `Fail(err) *Response`, `Abort(status)`, `Abortf(status, fmt, args...)`, `Errorf(status, fmt, args...) error`, `Invalid(field, message) *Response`, `InvalidErrors(validation.Errors) *Response`. https://laravel.com/go/docs/errors#http-errors
- With Inertia, a 302 after PUT, PATCH or DELETE automatically becomes a 303. https://laravel.com/go/docs/responses#redirect-status-codes
- Flash for Inertia: use `inertia.Flash(r, key, value)` (page `flash` field) instead of `With`. https://laravel.com/go/docs/responses#redirecting-with-flashed-session-data

## 4. Middleware

- Interface: `type Middleware interface { Handle(r *Request, next Next) *Response }`, `type Next func(r *Request) *Response`, `type MiddlewareFunc func(r *Request, next Next) *Response`. `next` always returns a finished response (errors are already rendered). https://laravel.com/go/docs/middleware#defining-middleware (src: web/web.go:39-58)
- Standard `func(http.Handler) http.Handler` is wrapped with `web.WrapMiddleware(fn)`, and its identity is the wrapped function. https://laravel.com/go/docs/middleware#standard-middleware
- Settings live in struct fields (`billing.Plan{Name: "team"}`). https://laravel.com/go/docs/middleware#middleware-with-settings
- `laravel.Middleware{Global, Web, API web.Stack; Proxies []string}` with `m.Replace(mw)` and `m.Remove(mw...)` across all three stacks. `web.Stack` methods: `Append`, `Prepend`, `Remove(mw...)` (by concrete type, fields ignored), `Replace(m) bool`, `Names()`. (src: laravel.go:966-994, web/web.go:155-200)
- Groups: there are only **three** stacks: Global, `web`, `api`. Bare routes get none. "Middleware groups" of your own are just `[]web.Middleware` returned by a function and spread into `.Middleware(...)`. There are no named, registered aliases. https://laravel.com/go/docs/middleware#middleware-groups
- Default stacks (src: laravel.go:1001-1015): Global is `SecurityHeaders, TrustHosts, HandleCORS, PreventRequestsDuringMaintenance, SpoofMethods, TrimStrings, ConvertEmptyStrings`. Web is `EncryptCookies, StartSession{Store}, ValidateCSRFToken`. API is empty. The doc table omits `PreventRequestsDuringMaintenance`. https://laravel.com/go/docs/middleware#laravels-default-middleware
- Order: global, then web/api group, then outer route-group middleware, then inner group, then route. Responses come back in reverse. Route middleware always run after `StartSession` and `auth.Session`. "If you append a middleware to the `web` group, append it after the line … that adds `auth.Session`." https://laravel.com/go/docs/middleware#ordering
- Per-route: `.Middleware(...)` on a route or router. Exclude with `.Without(T{})` by type. `Without` can't exclude global middleware. https://laravel.com/go/docs/middleware#excluding-middleware
- **How a package adds middleware:** `Registrar.Middleware(change func(m *laravel.Middleware))` "customizes the application's Middleware stacks before Options.Middleware runs, allowing the application to adjust or remove middleware a package adds." (src: package.go:142-150) The app's `Middleware` function "runs after every package adds its middleware, so you may use `m.Replace` and `m.Remove` on a package's middleware too." https://laravel.com/go/docs/middleware#customizing-the-defaults
  - Consequence (INFERRED from the order in `newMiddleware`, src: laravel.go:1017-1025): if a package does `m.Web.Append(X)`, X lands **before** the starter app's `auth.Session` and `inertia.Middleware`, because the app appends those later. A package middleware that needs the user should go on its own route group, not in `m.Web`.
  - Preferred for an admin panel: don't touch the global stacks. Attach the admin stack on the package's own `route.Prefix("/admin").Middleware(...)` group, which the app can't easily strip. Offer configuration through the package's struct fields (e.g. `admin.Panel{Middleware: …}`).
- **How an app removes a package's middleware:** `m.Remove(pkg.Type{})` or `m.Replace(...)` in `Options.Middleware`, which works only for middleware added to the stacks. For route-group middleware, the app can do nothing short of the package exposing an option. https://laravel.com/go/docs/middleware#customizing-the-defaults
- Useful built-ins: `middleware.ThrottlePerMinute(n)` etc., `middleware.CacheHeaders{…}`, `middleware.ValidateSignature{}`, `middleware.RequireFeature(def)`, `middleware.HandleCORS{…}`, `middleware.TrustHosts{Hosts}`, `middleware.ValidateCSRFToken{Except, AllowSameSite}`, `middleware.EncryptCookies{Except}`, `middleware.TrimStrings{Except}`. https://laravel.com/go/docs/middleware
- Passing per-request values: `context.WithValue` plus `next(r.WithContext(ctx))`, with a private key and a `FromContext` accessor. https://laravel.com/go/docs/context#adding-values-of-your-own

## 5. Services, container, context helpers

- There is no reflection DI container. The pattern is typed service structs stored on the app and fetched by type from context.
  - `func BuildServices[S any](build func(env *config.Env, app *App) S) func(env *config.Env, app *App) any` (stores `&s`). (src: laravel.go:744)
  - `func ServicesOf[T any](ctx context.Context) T`. It loops over registered services and returns the first that is a `T`. It **panics** if none exists or if ctx has no app scope. (src: laravel.go:763-770)
  - App: `Services: laravel.BuildServices(services.New)` and `func From(ctx) *Services { return laravel.ServicesOf[*Services](ctx) }`. https://laravel.com/go/docs/services#introduction
- Package services: `Registrar.Services(services any)` registers "a single value of a package-owned type". The package exposes `func From(ctx) *Pkg { return laravel.ServicesOf[*Pkg](ctx) }`. Nil, or two values of the same type, cause `New` to return an error. (src: package.go:283-303) https://laravel.com/go/docs/services#in-jobs-commands-and-domain-packages
  - The package's value is built during `Register`, *before* `*App` exists, so the package can't get `*App` that way. Only `Options.Services` receives `*App`. (src: package.go, laravel.go Options.Services) To reach an app-level object the admin needs, such as a user-resolver, the app passes it into the package struct in `Options.Packages`.
- Services are shared across goroutines, so they must be concurrency-safe and hold no per-request state. https://laravel.com/go/docs/services#shared-state-and-concurrency
- Context accessors that need the app scope (they panic with a helpful message on `context.Background()`): `config.From(ctx) *config.Config`, `urls.Route`, `services.From`, `storage.From(ctx)`/`storage.Use(name)`, `db.Table`, `model.*`, `feature.For`, `rate.*`, `log.With/Value`, `laravel.Report(ctx, err)`, `laravel.Background(ctx, fn)`. https://laravel.com/go/docs/context#where-each-context-comes-from
- Per-request memoization: `laravel.Once(func(ctx) (T, error))` and `laravel.OnceFor(func(ctx, K) (T, error))` (K comparable). https://laravel.com/go/docs/context#memoizing-with-once
- Config reading: `config.From(r).App.Name/Env/Debug/URL`, `cfg.App.StoragePath(...)`, `PublicPath(...)`. `config.Env` has `String, Int, Bool, List, Require, Value(name, fallback, parse)`. Invalid values refuse startup. https://laravel.com/go/docs/configuration#accessing-configuration-values , #reading-environment-variables
- `Registrar.Env()` and `Registrar.Config()` (final config) are available to packages. (src: package.go:108-115)

## 6. Validation, in depth (the most design-critical section)

### How rules are declared
- **Struct plus field-pointer rule builder.** The form struct has `json` tags and a `Rules` method returning `validation.Rules` built with `validation.For(f, rule.Field(&f.X, rules...), …)`. The field path is resolved from the pointer to the struct field's json tag. There are no struct-tag rules and no rule-string maps. https://laravel.com/go/docs/validation#defining-the-input
- Signatures: `func For[S any](target *S, fields ...FieldRules) Rules`. `type FieldRules interface { FieldSpec() (ptr any, rules []Rule, label, invalid string) }`. `func rule.Field[T any](ptr *T, rules ...validation.Rule) rule.FieldRules` with `.Label(s)` and `.Invalid(msg)`. `type Rule interface { Validate(ctx context.Context, field Field) error }`. `type Rules struct { set bool; fields map[string][]Rule; labels, invalid map[string]string }`, which is **all unexported**, so nothing outside the package can build path-keyed rules. (src: validation/for.go:13-79, validation/validation.go:58-70, validation/rule/rule.go:102-135)
- `For` panics if a pointer doesn't point at an exported field of the target (including fields reached through a pointer field or inside scalar structs like `time.Time`), or if a json name contains `.` or `*`. (src: for.go:230-284)
- Allowed `Rules` method signatures: `Rules() validation.Rules` or `Rules(r *web.Request) (validation.Rules, error)`. Optional `Authorize(r *web.Request) error` runs first: `auth.Allow(bool)` gives 403, `auth.Deny(msg)`, `auth.Authenticated(r)`, `auth.Authorize(r, policy)`. `Rules` runs **after binding**, so rules may branch on bound values. https://laravel.com/go/docs/validation#request-hooks
- Built-in Go-type checks: `int` rejects "abc" with "must be an integer", and so on. `date.Date`, `time.Time` (RFC 3339), `netip.Addr` and `numeric.Decimal` are parsed and checked. https://laravel.com/go/docs/validation#defining-the-input
- Optional and partial fields: pointers mean nil when blank. `validation.Sometimes[T]{Present bool; Value T}` (`Get() (T, bool)`) skips all rules when a field is absent, and can go straight into `db.Values` for partial updates. `Sometimes` only works as a direct struct field. https://laravel.com/go/docs/validation#fields-a-request-may-leave-out (src: validation/sometimes.go, web/bind.go:190)
- `rule.Bail` goes first in a field's rules. A failed presence rule stops that field's other rules anyway. https://laravel.com/go/docs/validation#bail

### Can rule sets be built dynamically at runtime from data? (critical)
- **Not as a first-class feature.** Rules are keyed by Go field pointers of a *statically typed* struct. `For[S]` and `validation.Validate[S]` are generic over a compile-time `S`, `Rules` has no exported constructor or setter, and `Validator.Validate` panics unless `Input.Target` is a pointer to a struct. The docs show runtime *variation* only: `Rules(r)` reading the request or DB, `rule.When(cond, …)`, unexported fields set before `r.ValidateInto(&form)`, and `validation.Validate(ctx, &v, rule.Field(...)...)` with one-off rules. Field *names* must still be known at compile time. https://laravel.com/go/docs/validation#adding-rules-from-the-request , #conditional-rules , #adding-rules-in-the-handler , #validating-data-without-a-request (src: validation/validation.go:231-264, for.go:47)
- **Workaround that works in practice (I ran it in a scratch probe against v0.1.1).** Use a static wrapper struct with one map field, and attach a dispatching custom rule through `rule.Each`, repeated to the needed depth:
  ```go
  type Dyn struct{ Data map[string]any `json:"data"` }
  rs := validation.For(&f, rule.Field(&f.Data,
      rule.Each(dispatch{}),                       // matches data.*
      rule.Each(rule.Each(rule.Each(dispatch{}))), // matches data.*.*.* (repeater item fields)
  ))
  // dispatch implements Implicit() bool { return true } and, in Validate, looks up
  // per-key built-in rules by f.Path (e.g. "data.items.1.name" → "items.*.name"), skipping
  // non-implicit rules when f.Empty(), and returns the first *validation.Failure.
  errs, _ := validation.Validator{Rules: rs}.Validate(ctx, validation.Input{Target: &f, Data: input})
  ```
  Output: `data.title [The data.title field must not be greater than 5 characters.]`, `data.email [... is required.]`, `data.items.0.name [... must not be greater than 3 characters.]`, `data.items.1.name [... is required.]`. Built-in rules (`rule.Required`, `rule.Max(n)`, `rule.Email`, …) called directly from `dispatch` return `*validation.Failure{Rule:"max", Replace:{"max":"5"}}`. The runner renders the default English message for whatever the dispatcher returns. A custom label can be forced by returning a copy of the failure with `Replace["attribute"] = "Title"`, which the probe confirmed, because `failure.Replace` is merged over `attribute`. (probe in scratchpad/probe; src: validation/messages.go:11-20)
  - Limitations: (a) errors are keyed under the wrapper (`data.title`), so the frontend strips or maps the prefix; (b) `rule.Each` only iterates keys that were **sent**, so `Required` on an *unsent* key must be checked separately (e.g. an implicit rule on the map itself, or the client always sends every key, which Inertia `useForm` does); (c) one dispatcher call returns one failure, so a field shows at most one message unless the dispatcher is split; (d) cross-field rules that take pointers (`Same(&f.X)`, `GT(&f.X)`, `After(&f.X)`, `Confirmed`) can't be used, so use `field.Other("path")` or `field.Input()` in custom logic instead; (e) uploads inside `map[string]any` are INFERRED to bind as `*web.Upload` values (the binder sets interface targets via `b.uploaded`), UNVERIFIED end to end; (f) the probe ran `validation.Validator` directly. Doing the same through `r.ValidateInto(&Dyn{})` uses the same `Validator` (src: web/validate.go:829-877) and is INFERRED to behave the same, UNVERIFIED.
- Alternatives: (1) generate typed form structs from resource definitions at build time (`go generate`); (2) run your own loop over field definitions, building `validation.Field{Path, Value, Present}` by hand and calling rules' `Validate`. `Field` has unexported internals, but `Label()`, `Items()`, `Empty()` and `Fail()` work without them. The default-message renderer is **unexported**, though, so you'd need your own message table. Then report with `validation.Errors.Add(path, msg)` and `web.InvalidErrors(errs)`. (src: validation/field.go:58-82, 425-540, 1067-1083; messages.go:52-60, 123)
- Whatever the validation route, the **error sink is stable and public**: build `validation.Errors` (`Add(path, msg)`) and return `web.InvalidErrors(errs)` or `web.Fail(&web.InputError{Fields: errs, Bag: "…"})`. Redirect, 422 and Inertia handling are then identical to `r.Validate`. https://laravel.com/go/docs/validation#adding-errors-after-validation

### Nested and array validation (repeaters)
- A nested struct with its own `Rules()` is validated automatically. Errors use dot paths (`shipping.city`). A pointer-to-struct is validated only when non-nil. https://laravel.com/go/docs/validation#nested-objects
- `[]Item`, where `Item` has `Rules()`, validates every item (`items.2.quantity`). Scalars use `rule.Each(…)`. Rules outside `Each` apply to the list itself (`Min`/`Max` count items). `Distinct`, `Contains`, `DoesntContain`, `List`, `AllowedKeys`, `RequiredKeys` (maps). `rule.Each` works on maps with string keys too. Forms send `items[0][quantity]=2` and `tags[]=go`. https://laravel.com/go/docs/validation#validating-lists
- In an item's rules, `GT(&i.Cost)` compares with the same item. `field.Other("cost")` is relative to the current struct instance, and `field.Input()` gives the whole input. https://laravel.com/go/docs/validation#custom-rules
- `Errors.Add("items.0.quantity", msg)` reports a path from handler code. https://laravel.com/go/docs/validation#adding-errors-after-validation

### File and image rules
- Fields `*web.Upload` / `[]*web.Upload`. `rule.File`, `rule.Image` (JPEG, PNG, GIF, BMP, WebP; **SVG fails**), `rule.Mimes("pdf", "video/*")` (by content), `rule.Extensions("csv")` (by name only), `Min`/`Max` in **KB**. For multi-file fields, `rule.Max(5)` counts files and `rule.Each(rule.Image, rule.Max(5120))` checks each one. There are no image-dimension rules (NOT FOUND). https://laravel.com/go/docs/validation#files

### Database rules (unique/exists, ignore-id)
- `model.Unique[T any](column ...string)` (column defaults to the field's json name) and `model.Exists[T](column...)` (defaults to `id`). Table-based `rule.Unique(table, column string) UniqueRule` and `rule.Exists(table, column) ExistsRule`. Modifiers: `.Ignore(modelOrID)` (the update case), `.IgnoreCase()`, `.Where(col, val)` (nil means IS NULL), `.WhereGroup(func(q) q)`, `.Message(s)`. Queries run on the request DB, inside the request transaction. A misspelled column panics. https://laravel.com/go/docs/validation#database-records , #ignoring-a-row , #filtering-rows (src: validation/rule/database.go:35-171, model/rule.go:43)
- For a generic admin `Resource[T]`, `model.Unique[T]().Ignore(record)` fits well inside a `Rules(r *web.Request)` method or an unexported field set before `ValidateInto`. https://laravel.com/go/docs/validation#adding-rules-in-the-handler

### Conditional rules
- `rule.When(cond bool, rules...)`, where `cond` is any Go expression over the bound struct. This replaces Laravel PHP's `required_if`, `required_with`, `prohibited_if` and so on. There are no string-named equivalents. Presence rules: `Required` (0 and false pass), `Filled`, `Present`, `Missing`, `Prohibited`, `Accepted`, `Declined`. https://laravel.com/go/docs/validation#conditional-rules , #presence-and-acceptance

### Other built-in rules (names)
- Text: `Min, Max, In(...), NotIn, Confirmed, Same(&f), Different(&f), Alpha, AlphaNum, AlphaDash, ASCII, Lowercase, Uppercase, StartsWith, EndsWith, DoesntStartWith, DoesntEndWith, Digits, DigitsBetween, MinDigits, MaxDigits, String`. Numbers: `Between, Size, GT/GTE/LT/LTE(&f), Decimal, DecimalBetween, MultipleOf, Numeric, Integer, Boolean`. Dates: `Date, DateTime, DateFormat, Timezone, After/AfterOrEqual/Before/BeforeOrEqual/DateEquals(&f or fixed), AfterToday, TodayOrAfter, BeforeToday, TodayOrBefore`. Formats: `Email, URL, URLSchemes, UUID, UUIDVersion, ULID, IP, IPv4, IPv6, MACAddress, HexColor, JSON, Base64, Regex, NotRegex`. `rule.Password` (with `.Min().Letters().MixedCase().Numbers().Symbols()`, default from `Options.Password`), `auth.CurrentPassword`, `hash.Password` (72-byte bcrypt cap). `In` accepts enum constants. https://laravel.com/go/docs/validation#rules

### Custom rules, messages, attribute names
- A custom rule is any type with `Validate(ctx context.Context, field validation.Field) error`. Return `field.Fail("…:attribute…")`, or `&validation.Failure{Rule, Message, Replace map[string]string}`. A non-Failure error aborts validation and reaches the error handler. `rule.Func(func(ctx, field) error)` for inline rules. Add `Implicit() bool { return true }` to run on empty values. https://laravel.com/go/docs/validation#custom-rules (src: validation/validation.go:58-103, rule/rule.go:305)
- `validation.Field` exported API: fields `Path`, `Value`, `Present`; methods `Kind()`, `Type()`, `Bound()`, `String()`, `Number()`, `NumberText()`, `Size()`, `File()`, `Empty()`, `Items()`, `Other(path)`, `Confirmation()`, `Input() map[string]any`, `Name()`, `Repeated()`, `Label()`, `Fail(msg)`. (src: validation/field.go)
- Messages: `rule.Required.Message("Please enter your :attribute.")`, `rule.Message(customRule, "…")`, `rule.Field(...).Label("email address")`, `rule.Each(...).Label("tag")`, `.Invalid("…")` for type-mismatch text. Placeholders are `:attribute :Attribute :ATTRIBUTE :min :max :size :value :digits :decimal :other :date :values :format :unexpected :index :position`. Messages are **English only**, from an internal table. https://laravel.com/go/docs/validation#custom-messages-and-labels (src: validation/messages.go:123)

### Exact error shape
- Go type: `type validation.Errors []FieldError` and `type FieldError struct { Field string; Messages []string }`, ordered by struct declaration. Methods: `Messages(path)`, `Add(path, msg)`, `All() iter.Seq2[string, []string]`. It marshals as an ordered JSON object `{path: [msgs]}`. (src: validation/validation.go:105-170)
- `type web.InputError struct { Fields validation.Errors; Bag string }`, with `StatusCode()` 422 and `Error()` "first message (and N more errors)". Detect it with `errors.AsType[*web.InputError](err)`. (src: web/error.go:175-208) https://laravel.com/go/docs/validation#validating-in-a-handler
- JSON (ExpectsJSON, or an API route) gets a 422:
  ```json
  {"message": "The title field is required. (and 1 more error)",
   "errors": {"title": ["The title field is required."], "author.name": ["The author.name field is required."]}}
  ```
  https://laravel.com/go/docs/validation#validation-responses
- Browser on a web route gets a redirect back, with errors and old input flashed (passwords and `DontFlash` excluded). An Inertia request gets the same redirect, and the next page's `errors` prop is `{field: firstMessage}`, or `{field: [msgs]}` with `inertia.Middleware{AllErrors: true}`. A web route with no session gets the 422 error page. https://laravel.com/go/docs/validation#validation-responses , https://laravel.com/go/docs/inertia#validation-errors
- Inertia prop construction: `shared["errors"] = Always(validationErrors(r, m.AllErrors))`. The default bag's fields are copied flat. If the request has header `X-Inertia-Error-Bag: <name>`, the default bag is nested under that name. Named bags appear as `errors.<bag>.<field>`. (src: inertia/inertia.go:157-160, 291-330; inertia/resolve.go:26)
- Error bags: `r.ValidateIn[T]("login")`, or a hidden `_form` input for a dynamic bag name (omitted from old input). Later handler errors such as `web.Invalid` and `auth.Attempt` go into the same bag. The JSON response doesn't name the bag. React: `<Form errorBag="login">`. https://laravel.com/go/docs/validation#pages-with-several-forms
- Session access: `r.Session().Errors("")` and `ErrorBags()`. Templates: `error "field" ["bag"]`, `errors`, `old`. https://laravel.com/go/docs/validation#errors-and-old-input
- Note: Laravel-PHP's dotted keys such as `items.0.name` are used here too, so the Inertia `errors` keys are dotted strings, not nested objects.

### Validating without a request
- `func Validate[S any](ctx context.Context, target *S, fields ...FieldRules) (Errors, error)`. It reads the struct's Go values directly (zero values count as missing for `Required`), uses `Rules()` if no fields are passed, and needs a ctx with the app for DB rules. https://laravel.com/go/docs/validation#validating-data-without-a-request (src: validation/validation.go:231)
- Lower level: `validation.Validator{Rules}.Validate(ctx, validation.Input{Target, Data map[string]any, Files map[jsontext.Pointer][]File, Invalid, NumberText, DefaultsFromTarget, RuleResolver})`. With `Data` set, presence comes from the map, which is what `web` uses. (src: validation/validation.go:187-264)
- Validating an **arbitrary map** without a struct is NOT SUPPORTED. The target must be a struct pointer, so use the wrapper-struct trick above.

### Precognition / live validation
- NOT FOUND. No Precognition support or headers in the docs or source (grep "precognit" finds nothing). Live validation would need a custom endpoint (e.g. POST `/admin/<resource>/validate`) that returns `web.InvalidErrors` as JSON 422 or a 204. https://laravel.com/go/docs/validation (absence)

### Testing hooks
- `AssertInvalid`, `AssertInvalidMessage`, `AssertValid`, `AssertInvalidIn(bag, …)`, `From(page).Post(...).AssertRedirectBackWithErrors(...)`, `AssertSessionHasInput`. https://laravel.com/go/docs/validation#testing

## 7. Session, flash, CSRF

- `StartSession` is in the `web` group only. Drivers: `database`, `redis`, `file`, `cookie` (the default when `SESSION_DRIVER` is unset), `memory`. `SESSION_LIFETIME` is 120. `SESSION_ENCRYPT`. Cookie settings: `SESSION_COOKIE`, `SESSION_DOMAIN`, `SESSION_SECURE_COOKIE`, `SESSION_SAME_SITE`=lax, `SESSION_EXPIRE_ON_CLOSE`. The cookie driver is capped at 4 KB (flashed errors and old input count against it). The text says "New applications use the database driver" while the config table default is cookie, so presumably `.env.example` sets `database`. https://laravel.com/go/docs/session#configuration , https://laravel.com/go/docs/configuration#the-built-in-settings
- API: `Value[T](key) (T, bool)`, `Get(key) any`, `Has`, `Exists`, `Pull[T]`, `All()`, `Put(key, v)` (dot keys OK, stored as JSON), `Flash(k, v)`, `Now(k, v)`, `Reflash()`, `Keep(keys...)`, `Forget(keys...)`, `Flush()` (keeps the CSRF token), `Regenerate()`, `Invalidate()`, `PreviousURL()`, `OldInput(k)`, `Errors(bag)`. https://laravel.com/go/docs/session#interacting-with-the-session
- Inertia flash: `inertia.Flash(r, "toast", "User created!")` delivers into the page's `flash` field and doesn't reappear on back navigation. https://laravel.com/go/docs/inertia#flash-data
- Custom stores: `session.Store` interface (`Read`, `Write(ctx, id, payload, session.Write)`, `Destroy`), registered with `Registrar.SessionStore(name, store)`. https://laravel.com/go/docs/session#session-stores-of-your-own
- CSRF: `ValidateCSRFToken` (web group) skips GET, HEAD and OPTIONS. Step 1 accepts a same-origin `Sec-Fetch-Site`. Step 2 requires the session token, and a mismatch gives **419**. The token travels in an `XSRF-TOKEN` cookie on every web response. Axios and the Inertia client echo it back as `X-XSRF-TOKEN` automatically. For `fetch`, use `X-CSRF-TOKEN` from `<meta name="csrf-token" content="{{csrfToken}}">`. Forms use `_token` via `{{csrfField}}`. Exclude with `middleware.ValidateCSRFToken{Except: []string{"stripe/*"}}`, `.Without(...)`, or `AllowSameSite: true` for subdomains. https://laravel.com/go/docs/csrf
- Inertia 419: redirect back with a message from `Errors.Respond`. See https://laravel.com/go/docs/inertia#expired-pages (out of scope here).

## 8. Errors

- Failing: `web.Fail(err)`. The status comes from the first error in the chain with `StatusCode() int` (4xx/5xx), otherwise 500. `&web.Error{Status, Message, Header, Err}`. `web.Errorf(status, …)` for code below the handler. `web.Responder` (`Respond(r) *Response`) lets an error build its own response. `fmt.Errorf("…: %w", err)` keeps the status. https://laravel.com/go/docs/errors#returning-errors (src: web/error.go:39-170, 250-253)
- Reporting: 5xx is logged and passed to `Report`. 4xx, and `web.Abort` with no `Err`, are not reported. `r.Report(err)` and `laravel.Report(ctx, err)` report and carry on. Panics are recovered and reported as a 500 `*web.PanicError`. https://laravel.com/go/docs/errors#failures-and-expected-outcomes
- Rendering: ExpectsJSON or API routes get `{"message": "…"}` (5xx shows "Server Error" unless debug mode is on or it came from Abort/Abortf; debug adds `error` type and `trace`). HTML gets `resources/views/errors/{404,4xx,5xx}.html` with `web.ErrorPage{Status, Title, Message}`. A 403 shows the error's message (policy denial). With Inertia, `inertia.Middleware{ErrorPage: "Error"}` renders errors as that component. https://laravel.com/go/docs/errors#error-pages
- Hooks: `web.Errors{Ignore func(error) bool; Report func(ctx, error); Render func(r, err) *Response; Respond func(r, res, err) *Response; DontFlash []string}`. `Render` returning nil falls back to the default. `web.StatusOf(err)`, `web.PublicMessage(r, err)`. `head.ErrorPage(r, status)` for custom pages. https://laravel.com/go/docs/errors#customizing-the-error-handler (src: web/error.go:256-281)
- Packages: `Registrar.Errors(web.Errors)`. Combination: the app's `Render` runs **first** and falls back to packages' (most recently registered package first); the app's `Respond` runs **last**; every `Report` runs; any `Ignore` suppresses; `DontFlash` lists are unioned. An admin package can give `/admin` its own error rendering in `Render`, e.g. with `r.RouteIs("admin.*")` or `r.Is("admin/*")` and its own Inertia error component, as long as the app's `Render` returns nil. (src: package.go:442-500) https://laravel.com/go/docs/errors#errors-from-packages
- 403 and 404 in practice: `web.Abort(http.StatusForbidden)`, `auth.Deny(msg)` (403 with message), and policies via `auth.Authorize(r, policy)` (authorization.md, out of scope). `model.FromRoute` and `*db.NotFoundError` give 404. Unmatched paths give 404 (the app fallback, or a package prefix fallback). https://laravel.com/go/docs/errors#http-errors
- `rate.TooManyAttemptsError` (429) can be rendered as an Inertia page in `Render`. https://laravel.com/go/docs/rate-limiting#responses

## 9. Filesystem and storage (file-upload fields)

- Disks: `local` (`storage/app/private`, the default via `FILESYSTEM_DISK`), `public` (`storage/app/public`, served at `/storage`), `s3` (when `AWS_BUCKET` is set). Laravel Cloud buckets are added automatically. Custom disks go in `cfg.Filesystems.Disks[name] = config.LocalDisk{Root, Mount, Public}`, `config.S3Disk{Bucket, Region, Endpoint, PathStyle, URL, Credentials}`, `config.CloudDisk{…}` or `config.ReadThroughDisk{Primary, Fallback, Promotion}`, all inside the app's `Configure`. https://laravel.com/go/docs/filesystem#configuration
- Adding a disk from a **package**: no documented `Registrar` hook (NOT FOUND). `Registrar.Config()` returns `*config.Config`, and storage is built from it after packages register (src: laravel.go:453,473,908-912), so mutating it is INFERRED to work but undocumented ("config is final"). Treat it as UNVERIFIED and let the app configure the disk name.
- Handles: `storage.Use(name) *storage.Disk` (panics if unknown), `storage.From(ctx) *storage.Disk` (default), `.Disk(name)`, `.Build(config.LocalDisk{…})`. Package-level functions work on the default disk. Paths are relative; `..` or a leading `/` gives `fs.ErrInvalid`. https://laravel.com/go/docs/filesystem#obtaining-disk-instances (src: storage/context.go:211, storage.go:84,201)
- Operations: `Get` (8 MiB cap, `ErrTooLarge`), `GetWithLimit`, `JSON[T]`, `ReadStream`, `Exists`/`Missing`, `Put`, `WriteStream`, `Copy`/`Move`, `CopyToDisk`/`MoveToDisk`, `Delete` (missing is OK), `Files`/`AllFiles`/`Directories`/`AllDirectories` (iterators), `MakeDirectory`, `DirectoryExists`, `DeleteDirectory`, `Size`, `LastModified`, `MimeType`, `Metadata`. https://laravel.com/go/docs/filesystem#retrieving-files , #storing-files
- Uploads from requests: `upload.Store(r, storage.Use("public"), "avatars") (path, error)` uses a random name with a sniffed extension. `StoreAs(...)`. Never use `Upload.Name` as a path. https://laravel.com/go/docs/filesystem#file-uploads
- Public URLs: `disk.URL(ctx, path) (string, error)` on `public`, on local disks with `Public: true`, on public Cloud buckets, and on S3 (uses `AWS_URL`). https://laravel.com/go/docs/filesystem#file-urls (src: storage/storage.go:473)
- Temporary (signed) URLs: `storage.TemporaryURL(ctx, path, lifetime)` and `disk.TemporaryURL(...)`. Local disks need a `Mount`, and the URL is signed with APP_KEY. S3 and Cloud give a presigned URL (Cloud private max 7 days). https://laravel.com/go/docs/filesystem#temporary-urls (src: storage/context.go:184, storage.go:511)
- Direct browser uploads: `storage.TemporaryUploadURL(ctx, path, lifetime) (storage.SignedRequest, error)` returns `.URL`, `.Method`, `.Header`. Documented for S3 and Cloud. Local-disk support is UNVERIFIED. https://laravel.com/go/docs/filesystem#temporary-urls (src: storage/context.go:191)
- Downloads: `web.DiskFile(disk, path)` and `web.DiskDownload(disk, path, name)` (404 if missing). https://laravel.com/go/docs/filesystem#downloading-files
- Temporary upload files: request temp files are deleted after the response, so `Store` must be called in the handler. There's **no** built-in "temporary upload" staging area (Livewire/Filament style async upload then attach on save), and no cleanup of orphaned temps. The admin must build it: upload endpoint, `Store` to a `tmp/` dir, then `Move` on save, plus a scheduled cleanup. https://laravel.com/go/docs/requests#keeping-uploaded-files (feature NOT FOUND)
- No image manipulation or thumbnails (NOT FOUND). Tests: `laraveltest.FakeDisk(names...)`. https://laravel.com/go/docs/filesystem#testing

## 10. Rate limiting and feature flags

- Route throttling: `middleware.ThrottlePerSecond/PerMinute/PerHour/PerDay(n)`, `ThrottlePer(n, span)` return `middleware.Throttle`, with `.WithBucket(name)`, `.WithKey(key)`, `.Globally()`, `.WithLimits(rate.PerDay(100))`. Token-bucket counting, per user ID or else per IP. Headers `X-RateLimit-Limit/Remaining`, a 429 with `Retry-After`. Counts live in the default cache store (`memory` only for dev). https://laravel.com/go/docs/rate-limiting#throttling-routes
- Login pattern: `rate.Check(r, key, limit)`, then `rate.Hit` on failure and `rate.Clear` on success. `tooMany.On("email", "Too many login attempts. Please try again in :seconds seconds.")` turns the 429 into a field validation error, which is the right UX for Inertia forms. `rate.Attempt(ctx, key, limits...) (rate.Quota, error)`. https://laravel.com/go/docs/rate-limiting#counting-only-some-attempts
- Feature flags: `feature.Define("name", func(ctx, *models.User) (bool|T, error))`, listed in `Options.Features` or `Registrar.Features(...)`. `feature.For(scope).Active(r, def)` / `.Value(...)` / `.All(r)`. Scopes implement `FeatureScope() string` via `feature.KeyOf("User", id)`. `middleware.RequireFeature(def).Otherwise(h).For(resolver)` gives 400 when inactive. `FEATURE_STORE` is database by default. Possible admin uses: gating panels or resources, and sharing flags via Inertia props. https://laravel.com/go/docs/feature-flags#checking-features , #middleware , #sharing-features-with-pages

## 11. Localization / i18n

- NOT SUPPORTED / NOT FOUND. There is no translation docs page, no `lang/` directory convention, no `__()`/`trans` helper, no locale middleware, and no translatable validation messages. Validation messages are English literals in `validation/messages.go` (`var messages = map[string]string{…}`, unexported). `texts.go` is SMS delivery, not translation. Locale appears only as an example session key (`settings.locale`) and as Open Graph `og:locale`/`hreflang` head tags. https://laravel.com/go/docs/session#retrieving-data , https://laravel.com/go/docs/head#icons-hints-and-other-tags (src: validation/messages.go:123, texts.go)
- What a package would have to do: ship its own translation catalog (e.g. an embedded JSON per locale) and resolve the locale in its own middleware (session, cookie or `Accept-Language`) into a context value. Validation: override messages per rule with `.Message(...)` or `rule.Message(r, text)`, or, with the dispatcher pattern, return `&validation.Failure{Message: translated, Replace: …}`. Labels: `.Label(translated)` or `Replace["attribute"]`. Built-in type-mismatch messages can be overridden per field with `.Invalid(msg)`. Framework-level strings ("Server Error", "This action is unauthorized.", 419 text) are not translatable except through `Errors.Render`/`Respond` or custom error pages. https://laravel.com/go/docs/validation#custom-messages-and-labels

## 12. Other things an admin package needs from this layer

- Head metadata: `route.Prefix("/admin").WithHead(head.Head{Robots: "noindex, nofollow", TitleTemplate: "%s · Admin"})`, `head.Merge(r, head.Head{Title: …})` per page. The Inertia root view renders `{{.Head}}` and Laravel sends a `head` prop (client option `serverHead`). https://laravel.com/go/docs/routing#head-metadata , https://laravel.com/go/docs/head#in-inertia-pages , #titles
- Views from packages: `Registrar.Views(namespace, fs.FS)`, rendered as `web.View("ns::name", data)`. Apps override them in `resources/views/vendor/<ns>/`. A separate admin Inertia **root view** would come from here; whether `inertia.Middleware` accepts a namespaced root view is for inertia.md. `Registrar.Assets(ns, fs)` plus `view.VendorAsset(ctx, ns, file)` give hashed URLs, overridable in `public/vendor/<ns>/`. https://laravel.com/go/docs/views#views-from-packages , https://laravel.com/go/docs/urls#package-assets (src: package.go:183-200)
- `view.Share(r, key, v)` plus the `shared` template func are for views only. Inertia shared props come from `inertia.Middleware{Share}` (app-owned), which is a reason the admin may need its own Inertia middleware instance (see the gotcha in §2). https://laravel.com/go/docs/views#sharing-data-with-all-views
- Pagination: `r.Page(size) pagination.Page`, `r.PageNamed(name, size)`. Details are in pagination.md, not reviewed. (src: web/page.go:19-26)
- Background and finish work: `r.Background(func(ctx) error)` (reported, waited for on shutdown, not retried), `r.OnFinish(func())`. https://laravel.com/go/docs/context#background-work
- Auth bits used here: `auth.Authenticate{}`, `auth.RequireVerifiedEmail{}`, `auth.Session[models.User]{}`, `r.User[models.User]()`, `auth.Allow`, `auth.Deny`, `auth.Authorize(r, policy)`, `auth.RedirectIntended(path)`, `auth.RedirectIntendedRoute(name)`, `auth.Attempt(r, email, pw, remember)`. The admin user type is generic (`r.User[U]()`), so the admin package needs to be generic over the user model or take a resolver func. https://laravel.com/go/docs/handlers#reading-the-request , https://laravel.com/go/docs/responses#redirecting-to-the-intended-page
- CORS: only matters if the admin SPA lives on another origin. Default `Paths: api/*`. https://laravel.com/go/docs/routing#cors
- Security headers: `X-Frame-Options: SAMEORIGIN` and `nosniff` are global. https://laravel.com/go/docs/middleware#security-headers
- Body limits: admin upload routes need `.Limits(web.Limits{Uploads: …})` because the default is 16 MiB and 20 files. https://laravel.com/go/docs/routing#request-limits

## Gaps and UNVERIFIED items

1. **Runtime-built rule sets: NOT first-class.** `validation.Rules` can only be built from field pointers of a compile-time struct (`For[S]`). The workaround (a `map[string]any` wrapper field plus a dispatching `Implicit` custom rule under nested `rule.Each`) is verified by a scratch probe on `validation.Validator`. Costs: errors keyed `data.<field>`; unsent keys need separate required handling; one message per field per dispatcher; no pointer-based cross-field rules. INFERRED but UNVERIFIED: identical behaviour through `r.ValidateInto(&wrapper)`, and uploads nested in `map[string]any`. Prototype both. The alternative is generating typed structs.
2. **No exported validation message renderer or catalog.** Default English messages are in the unexported `validation/messages.go`. Custom validation loops can't reuse them unless they return `*validation.Failure` through the framework runner.
3. **No localization/i18n system at all**, including validation messages and framework error strings.
4. **No Precognition or live-validation protocol.** It needs a custom endpoint.
5. **No temporary-upload staging** (async upload, then attach on submit) and no orphan cleanup. There's also no image dimension rule, no SVG in `rule.Image`, and no image processing.
6. **No route export to JS** (Ziggy-like). `App.Routes()` exists, but a package gets no `*App`, and nothing request-scoped lists routes.
7. **Middleware replacement in a sub-tree:** `Without(T{})` removes every T, including re-added ones (verified in source). Swapping the app's `inertia.Middleware`, or the `auth.Session[U]` guard, for admin-specific configuration requires wrapping in a distinct type. Running two `inertia.Middleware` instances in one stack, or one per sub-tree, is UNVERIFIED. Check inertia.md.
8. **Package middleware ordering:** a package's `m.Web.Append` runs before the app's `Middleware` func, so it lands before the starter app's `auth.Session` and `inertia.Middleware` (INFERRED from the order in `newMiddleware`). Attach admin middleware on the package's own route group instead.
9. **No named middleware aliases or registered groups.** The app can't remove a package's route-group middleware unless the package exposes options.
10. **Package-added storage disks:** no documented hook. Mutating `Registrar.Config().Filesystems.Disks` is undocumented and UNVERIFIED.
11. `storage.TemporaryUploadURL` on local disks is UNVERIFIED (documented for S3 and Cloud).
12. **Resource routes cover only the 7 CRUD actions.** Bulk, custom, restore and force-delete actions need plain routes. There's no automatic model binding (call `model.FromRoute[T]` explicitly).
13. Inertia `errors` prop flattening: the default bag is merged flat, and the bag nests under `X-Inertia-Error-Bag`. This is verified in source, but the `AllErrors` array form changes the TS type, so pick one globally (the setting is app-owned on the app's `inertia.Middleware`).
14. `ServicesOf[T]` panics when T isn't registered. The package's `From` helper should document that the package must be installed.
15. Session default discrepancy: config docs say `cookie` is the default and session.md says new apps use `database`. The 4 KB cookie limit matters for large admin forms that flash old input (not an issue for Inertia, which doesn't need old input, but errors are still flashed).


# Part C: data, auth, notifications, console, testing

## Quick answers (one line per question; details in the sections below)
1. **Models**: plain structs with an `ID` field, configured through `db:"..."` and `model:"..."` tags; no base type or interface. The generic entry point is `model.Query[T]() *model.Builder[T]`. Every clause accepts **runtime string column names** (`Where`, `WhereLike`, `OrderByDirection`, `WhereGroup`). Unknown columns **panic**, and a recovered panic becomes a 500. A qualified `other.col` skips validation, so an allowlist is mandatory. Column metadata is available through `db.Fields(reflect.Type)`. There are no soft deletes, no mass assignment and no global scopes. Hooks are `Creating`/`Updating`/`Deleting`, and events are `model.Created/Updated/Deleted[T]`.
2. **Relationships**: struct-field tags (`has_one`, `has_many`, `belongs_to`, `belongs_to_many`, through, and the morph kinds). Eager loading is by string name, `With("author", "comments.user")`. The string-only existence filters are `Has`, `WhereRelation`, `HasCount` and `OrderByCount`. `WhereHas[R]` needs the related type at compile time. `WithCount` needs a declared `model:"count"` field. Many-to-many writes are `Attach`, `Detach`, `Sync` and `Toggle`.
3. **Pagination**: length-aware, simple and cursor paginators. `Paginator[T]` encodes to Laravel's JSON shape (`current_page`, `data`, `links[]`, `total`, ...). `r.Page(size)` reads `?page=`. Call `WithQueryString()` to keep filters in page links.
4. **Query builder**: `db.Table(name)` is a fluent builder with no struct validation; there is also raw `db.Select[T]`/`db.Exec`. Drivers: postgres, mysql/mariadb, sqlite (pure Go).
5. **Search**: a Scout-like `search` package. It only works for models the app tagged and listed in `Options.Searchable`, and a package has no Registrar hook to add models.
6. **Auth**: one `auth.Session[U]` per app. Multiple guards or user types are NOT SUPPORTED, because the session keys are fixed. **MFA is NOT SUPPORTED.** No login pages ship. A package's `Users` provider cannot be registered (only `Options.Users`).
7. **Authorization**: `auth.Ability[U] = func(*U) error`. A policy is a plain function that captures the record, for example `UpdatePost(post) auth.Ability[User]`. Checks are `auth.Authorize`/`auth.Can`. There is no Gate registry, no before-hook (only an `orAdmin` wrapper pattern) and no `can` route middleware.
8. **Notifications**: mail, sms and slack only. **The database channel is NOT SUPPORTED**: there is no notifications table and no read/unread API. A custom channel via `notification.NewChannel` (also from packages) is possible.
9. **Broadcasting**: Reverb (Pusher protocol), private and presence channels authorized at `POST /broadcasting/auth`. Packages can register channels. `broadcast.Send` handles ad-hoc pushes, and Inertia live props are available.
10. **Console**: `laravel.Command` (`Name`/`Description`/`Run`), with `flag.FlagSet` flags and `Arguments()`. Prompts include `Ask`, `Confirm`, `Select[T]` and `MultiSelect[T]`. Packages add commands via `app.Commands`, including their own `make:*`. Built-in generators use inline `fmt.Sprintf` stubs plus AST edits of `var All`, and all of it is unexported. `vendor:publish` copies `.html`/`.txt` views only. `process.Run` can run `npx` (no TTY).
11. **Queues**: jobs are structs with `Handle(ctx)`, registered with `app.Jobs`. Batches support `Then`/`Catch`/`Finally` callbacks, and `FindBatch` reports `Progress()` (job-count based).
12. **Testing**: `laraveltest.New(t, opts, Env(...), RefreshDatabase)`, generic `ActingAs[U]`, Inertia assertions (`AssertInertia`, `AssertProp`, `Prop[T]`, `ReloadOnly`), DB assertions, factories and fakes for queue, notification, mail, event, broadcast and process.
13. **Migrations**: `db.Migration{Name, Run}`, registered by packages with `app.Migrations`. Package and app migrations run merged in lexical name order. Forward-only, with no rollback.
14. **Missing**: MFA, multi-guard, database notifications, soft deletes, mass assignment, relation metadata API, global scopes, global model events, tenancy helpers, package Inertia-page shipping, publish of non-view files, and most `make:*` generators. See the final section.

## Models (Q1)

### Declaration and conventions
- A model is a plain Go struct with an `ID` field plus one field per column. No base struct, no embedding of a framework type, no code generation, no interface to implement. https://laravel.com/go/docs/models#introduction , https://laravel.com/go/docs/models#declaring-models
- Models live in the app's `models` package, one file per model, next to the included `User` model. https://laravel.com/go/docs/models#introduction
- The starter app's real `User` model (github.com/laravel/go, branch 0.x, `models/user.go`):
  ```go
  type User struct {
      ID              int64      `json:"id"`
      Name            string     `json:"name"`
      Email           string     `json:"email"`
      EmailVerifiedAt *time.Time `json:"email_verified_at"`
      Password        string     `json:"-"`
      RememberToken   *string    `json:"-"`
      CreatedAt       time.Time  `json:"created_at"`
      UpdatedAt       time.Time  `json:"updated_at"`
  }
  func CurrentUser(ctx context.Context) *User { return auth.User[User](ctx) }
  ```
  (src: gh laravel/go@0.x models/user.go)
- Table name: struct name in snake case, pluralized (`BlogPost` -> `blog_posts`). Override with a `TableName() string` method. https://laravel.com/go/docs/models#table-and-column-names (src: model/model.go `schemaFor`: `db.TableName(t.Name())`, then the `TableName()` method if present)
- `db.TableName(name string) string` is exported: `str.Plural(str.Snake(name))`. A package can compute a model's table as "the `TableName()` method if present, else `db.TableName(type name)`". (src: db/schema_blueprint.go:1194)
- Column name: the field name in snake case (`UserID` -> `user_id`, `GitHubToken` -> `git_hub_token`). Override with a `db:"is_admin"` tag. `db:"-"` or a `model:"..."` tag marks a non-column field. https://laravel.com/go/docs/models#table-and-column-names
- Primary key: always the `ID` field. Integer types: assigned by the database. `uuid.UUID`: UUIDv7 generated when zero. `string` with `db:",uuid"` or `db:",ulid"`: generated. A plain `string` key must be set by hand. https://laravel.com/go/docs/models#primary-keys
- Nullable columns are pointers (`*string`, `*time.Time`). `db:",default"` omits a zero-valued field from INSERT so the DB default applies, then reads the value back. https://laravel.com/go/docs/models#database-defaults
- Supported field types: integers, floats, `numeric.Decimal`, `bool`, `string` and named string types (enums), `[]byte`, `time.Time`, `date.Date`, `uuid.UUID`, `netip.Addr`, `db.JSON[T]`, `db.Vector`, `crypt.Encrypted[T]`, plus any `driver.Valuer`+`sql.Scanner`. https://laravel.com/go/docs/models#defining-fields
- Enums are named string types with constants. The framework has no enum metadata registry, so an admin "select" field must get its options from somewhere else. https://laravel.com/go/docs/models#enum-columns
- JSON columns use `db.JSON[T]` (value in `.V`). Arrow notation `"preferences->theme"` works in `Where*` and in `model.Update` values. https://laravel.com/go/docs/models#json-columns
- `db:",embed"` spreads a struct over several prefixed columns (`Total Money` -> `total_amount`, `total_currency`). It serializes to JSON as a nested object. https://laravel.com/go/docs/models#values-over-several-columns
- Anonymous embedded structs (such as a shared `Timestamps` struct) contribute their columns as if they were declared directly. https://laravel.com/go/docs/database#mapping-rows-to-structs

### Timestamps
- If `CreatedAt`/`UpdatedAt` fields exist, `model.Create` fills both and every update refreshes `UpdatedAt`. Model query `Update`/`Increment`/`Decrement` also maintain `updated_at`. Raw `db.Table` writes do not. https://laravel.com/go/docs/models#timestamps

### Soft deletes
- NOT SUPPORTED in the ORM. The schema builder has `table.SoftDeletes()` (a nullable `deleted_at`) and `DropSoftDeletes`, but the model docs and the `model` package have no trashed scope, restore, or force-delete. An admin package that wants soft deletes must add its own scope (for example `WhereNull("deleted_at")`) and its own "delete" as `model.Update(..., db.Values{"deleted_at": now})`. https://laravel.com/go/docs/schema#column-types (src: grep of model/ finds no soft-delete code)

### Querying a model type generically
- Entry point: `func Query[T any]() *Builder[T]`. It panics if T isn't a struct with an `ID` field, or if T is a join-row wrapper type. https://laravel.com/go/docs/models#retrieving-models (src: model/query.go:46)
- `Builder[T]` is immutable: each clause returns a new builder, so a base query can be stored and reused. https://laravel.com/go/docs/models#filtering-models (src: model/query.go:28)
- Every model function takes a `context.Context` that carries the DB connection, and `*web.Request` implements `context.Context`. https://laravel.com/go/docs/models#introduction
- Package-level generic helpers (all confirmed in src: model/write.go, model/load.go):
  - `Find[T any](ctx, key any) (T, error)`, `FindMany[T any](ctx, keys any) ([]T, error)`
  - `Create[T any](ctx, m *T) error`, `CreateMany[T any](ctx, models []T) error`
  - `Update[T any](ctx, m *T, values db.Values) error`, `Save[T any](ctx, m *T) error`
  - `Delete[T any](ctx, m *T) error`, `Destroy[T any, K any](ctx, keys ...K) (int64, error)`
  - `Increment/Decrement[T any](ctx, m *T, column string, by int64) error`
  - `FirstOrCreate[T]/UpdateOrCreate[T](ctx, attributes, values db.Values) (m T, created bool, err error)`
  - `Upsert[T any](ctx, models []T, unique []string, update ...string) (int64, error)`, `InsertMany[T any](ctx, models []T) error`
  - `Refresh[T]`, `Fresh[T]`, `Replicate[T](m T) T`, `Is[T](a, b *T) bool`, `Keys[T](models []T) []any`
- Builder terminals: `Get`, `First`, `Find(ctx, key any)`, `FindMany`, `Sole`, `Count`, `Exists`, `CountDistinct`, `Sum[V]/Avg[V]/Min[V]/Max[V]`, `Value[V]`, `Pluck[V]`, `Chunk`, `ChunkByID`, `LazyByID`, `Cursor`, `Update(ctx, db.Values) (int64, error)`, `Increment`, `Decrement`, `Delete(ctx) (int64, error)`, `Paginate`, `SimplePaginate`, `CursorPaginate`, `FromRoute`, `ToSQL(ctx) (string, []any, error)`. (src: model/*.go, `func (b *Builder[T])` methods)
- The framework uses Go generic methods, such as `func (b *Builder[T]) WhereHas[R any](...)` and `Sum[V any]`. Any package built on it needs the same Go version. (src: model/query.go; db/read.go `func (q *Query) Get[T any]`) The module's go.mod declares `go 1.27` (src: go.mod).
- `Get` returns an empty slice, not nil, when nothing matches, so JSON gets `[]`. https://laravel.com/go/docs/models#introduction
- `model.Find` with no match returns `*db.NotFoundError`, which `web.Fail` turns into a 404. `db.IsNotFound(err)` checks for it. https://laravel.com/go/docs/models#retrieving-models
- `model.Find[T](ctx, key any)` and `Builder.Find` parse a string key into the ID field's type (the docs show `model.Find[models.Post](r, r.PathValue("post"))`). Keys that implement `encoding.TextUnmarshaler` work too. https://laravel.com/go/docs/models#retrieving-models , https://laravel.com/go/docs/models#primary-keys
- Routes: `model.FromRoute[T](r, param)`, `model.FromRouteBy[T](r, param, column)`, `Builder.FromRoute(r, param)` (scoped lookup). A `RouteKeyName() string` method changes the route key. https://laravel.com/go/docs/models#finding-a-model-from-a-route (src: model/route.go)
- `On(conn *db.DB)` runs the builder on a specific connection. (src: model/query.go:63)

### Dynamic, string-based query building (key for a generic Resource[T])
- YES. Every clause takes column names as plain `string`s chosen at runtime: `Where(column, operator string, value any)`, `WhereEq/Ne/Lt/Le/Gt/Ge(column, value)`, `WhereIn(column, values any)`, `WhereNull`, `WhereBetween`, `WhereLike(column, pattern string, caseSensitive bool)`, `OrWhereLike`, `WhereDate/WhereYear/...`, `OrderBy(column)`, `OrderByDesc(column)`, `OrderByDirection(column string, direction db.Direction)`, `Latest/Oldest(column)`, `GroupBy(columns...)`. https://laravel.com/go/docs/models#filtering-models (src: model/query.go)
- Operators for `Where` are an allowlist: `=, <>, !=, <, <=, >, >=, like, not like`. Any other operator makes the query fail when it runs, so an operator taken from a variable can't inject SQL. https://laravel.com/go/docs/queries#comparing-columns-and-values (src: db/query.go:380 `var operators`)
- Sort direction from the request: `db.ParseDirection(s string) (db.Direction, error)` accepts `asc`/`desc` in any case. Anything else returns `*db.DirectionError`, which becomes a 400. https://laravel.com/go/docs/queries#ordering-grouping-limit-and-offset (src: db/query.go:1161)
- Multi-column search, `where like` across several columns joined with OR: use `WhereGroup(func(q *model.Builder[T]) *model.Builder[T] { return q.WhereLike("name", "%"+s+"%", false).OrWhereLike("email", ...) })`. `WhereLike(..., false)` is case-insensitive on every DB. Plain `like` is case-sensitive on Postgres. https://laravel.com/go/docs/models#filtering-models , https://laravel.com/go/docs/queries#comparing-columns-and-values
- Conditional clauses: `When(cond bool, fn func(*Builder[T]) *Builder[T])`. Reusable constraints: `Scope(fn)`. https://laravel.com/go/docs/models#scopes
- Identifier safety: the query builder quotes every table and column name (`Dialect.Quote`: `"posts"."user_id"` on PG/SQLite, backticks on MySQL, with embedded quote characters doubled). Values are always bound parameters. https://laravel.com/go/docs/queries#select-statements (src: db/dialect.go:48-69)
- Column validation on model queries: every column name is checked against T's fields when the clause is built, and an unknown column PANICS: `model: Post has no column "vots": its columns are id, user_id, ...`. The docs say: "always validate user-supplied column names (such as sort parameters) against an allow-list before passing them to a query clause." https://laravel.com/go/docs/models#filtering-models (src: model/model.go:388 `schema.field`)
- CAVEAT (from src): `schema.column` skips validation for a qualified name whose table differs from the model's, such as `"users.name"` on a Post query. It is passed through only quoted. A string taken from the user must never reach a clause without an allowlist check. (src: model/model.go:404-418)
- `WhereRaw`, `OrWhereRaw`, `OrderByRaw`, `HavingRaw` and `SelectRaw` skip column validation and embed SQL verbatim. Never build them from user input. https://laravel.com/go/docs/models#filtering-models , https://laravel.com/go/docs/queries#raw-expressions
- Panics: an admin package should validate columns and relation names up front rather than rely on recover. Verified: a handler panic is recovered and rendered as a 500 (src: web/web.go:72-79).
- An allowlist can be built from field metadata. See "Column metadata" below.
- `Select(columns...)` on a model builder returns a `*db.Query`, meant for subqueries. Model queries always select every column. To read a subset of columns into a custom struct, use `db.Table`. https://laravel.com/go/docs/models#retrieving-models (src: model/query.go `Select(columns ...string) *db.Query`)
- Joins: `Join(table, first, op, second)`, `LeftJoin`, `JoinOn(table, func(*db.Query) *db.Query)`. Columns of other tables are prefixed with the table name. https://laravel.com/go/docs/models#filtering-models
- Full-text: `WhereFullText(db.FullText{Columns: []string{...}, Terms: q})` and `OrderByRelevance(...)`, on PG/MySQL/MariaDB. Needs `table.FullText(...)` in a migration. https://laravel.com/go/docs/queries#full-text-search

### Scopes
- Scopes are plain functions `func(q *model.Builder[T]) *model.Builder[T]`, applied with `.Scope(fn)`. Parameterized scopes return such a function. There are no global scopes. https://laravel.com/go/docs/models#scopes
- A scope method on the related model can be named in a relationship tag (`scope=Published`) to make a filtered relationship. https://laravel.com/go/docs/model-relationships#filtered-relationships

### Mass assignment / fill from a map
- NOT SUPPORTED as a "fill struct from map" API. There is no `Fill`, `CreateFromValues`, `$fillable` or `$guarded`. The docs tell you to validate into a dedicated form struct and copy the allowed fields onto the model by hand. "Never validate request input directly into a model struct." https://laravel.com/go/docs/models#taking-values-from-a-form
- Maps are accepted for updates: `model.Update(ctx, &m, db.Values{"title": v})`. `db.Values` is `map[string]any`. It writes only changed columns plus `updated_at`, reloads them, and skips the query, hook and event when nothing changed. https://laravel.com/go/docs/models#updating-models (src: model/write.go:313, db/query.go:158)
- `validation.Sometimes[T]` values inside `db.Values` are unwrapped, and absent fields are omitted. This works for PATCH-style partial updates in `model.Update`, `Builder.Update`, `UpdateJoinRow`, `AttachWith`, `SyncWith`. https://laravel.com/go/docs/models#updating-only-the-fields-a-request-sends
- `FirstOrCreate`/`UpdateOrCreate` also take `db.Values` maps. https://laravel.com/go/docs/models#finding-or-creating-models
- Implication: a generic create form must set struct fields by reflection, using `db.Fields` for column -> index (see below), then call `model.Create(ctx, &m)`.
- `model.Update` with an unknown column: `schema.field` is checked inside the Updating-hook path (src: model/write.go:421-423). UNVERIFIED: whether a model without hooks panics or only fails at the DB.

### Create / update / delete APIs
- `model.Create(ctx, &m)` fills the key, timestamps and DB defaults. `db.IsUniqueViolation(err)` detects duplicates. https://laravel.com/go/docs/models#creating-models
- `model.CreateMany(ctx, slice)` runs in one transaction with hooks and events. `model.InsertMany` is a bulk insert with no hooks, no events and no IDs. https://laravel.com/go/docs/models#creating-many-models
- `model.Save(ctx, &m)` writes every column except `id`/`created_at` and requires a non-zero ID. https://laravel.com/go/docs/models#saving-every-column
- Bulk: `Builder.Update(ctx, db.Values)` and `Builder.Delete(ctx)` run without hooks or events and can't use joins, OrderBy or Limit. https://laravel.com/go/docs/models#updating-many-rows
- `model.Delete(ctx, &m)` returns `*db.NotFoundError` if the row is already gone. `model.Destroy[T](ctx, ids...)` loads the rows and deletes each one with hooks and events, in one transaction. That suits "bulk delete" actions. https://laravel.com/go/docs/models#deleting-models
- `model.Upsert(ctx, models, unique, update...)` (no hooks). https://laravel.com/go/docs/models#upserts

### Transactions
- `db.Transaction(ctx, func(ctx context.Context) error) error`. Pass the callback's ctx to every model call. A nested call creates a savepoint. Also `db.TransactionValue`, `db.TransactionWithAttempts(ctx, n, fn)`, `db.AfterCommit(ctx, fn)`, and `db.Outside(ctx)`. https://laravel.com/go/docs/models#models-in-transactions , https://laravel.com/go/docs/database#transactions
- Manual control: `db.From(ctx).Begin(ctx)`, then `tx.Commit/Rollback`, with `tx.Context(ctx)` for builders. https://laravel.com/go/docs/database#managing-a-transaction-yourself

### Hooks and model events
- Hooks are optional pointer-receiver methods on the model, exported as interfaces: `CreatingHook{ Creating(ctx) error }`, `UpdatingHook{ Updating(ctx, values db.Values) error }`, `DeletingHook{ Deleting(ctx) error }`. They run in the write's transaction, and returning an error aborts the write. There are no "after" hooks; use events for that. https://laravel.com/go/docs/models#hooks (src: model/hooks.go:24-55)
- Events: `model.Created[M]{Model}`, `model.Updated[M]{Model, Changes []Change}` with `Changed(column) (Change, bool)`, and `model.Deleted[M]{Model}`. `Change{Column string; Old, New any}`. Listeners: `laravel.Listen(fn)` in `listeners.All`. Inside a transaction they wait for the commit. `event.Muted(ctx)` suppresses them. https://laravel.com/go/docs/models#events (src: model/events.go)
- Events are typed per model (`Created[models.User]`). There is no "any model" event, so an audit or activity log in an admin package must register a listener for each resource type, for example generically through `laravel.Listen(func(ctx, e model.Updated[T]) error)` inside a `Resource[T]` constructor. Packages register listeners with `app.Listeners(...)` in `Register`, which run before the app's (see Events below), so a package `Resource[T]` constructor can return listeners for the package to register. https://laravel.com/go/docs/events#listeners-from-packages
- Writes that skip hooks and events: `Upsert`, `InsertMany`, and query-level `Update`/`Delete`. https://laravel.com/go/docs/models#which-writes-run-hooks-and-events

### JSON serialization
- Standard `json` struct tags. `json:"-"` hides a field. A `crypt.Encrypted` field without `json:"-"` fails to marshal on purpose. `omitzero` leaves out unloaded relationships and aggregates. There are no `$hidden`/`$appends` equivalents; use a response struct or `paginator.Map(fn)`. https://laravel.com/go/docs/models#serializing-models

### Column metadata / reflection (for inferring columns)
- `db.Fields(t reflect.Type) []db.Field` is exported. `db.Field{ Column string; Index []int }` maps every exported field to its column name and its `reflect` index path. It skips `db:"-"` and `model:`-tagged fields, flattens anonymous embeds, and handles `db:",embed"` prefixes. The result is cached and must not be modified. This is the supported way to list a model's columns. (src: db/scan.go:13-44)
- `model.KeyField(t reflect.Type) (reflect.StructField, error)` returns the ID field and its index path. `model.FindAll(ctx, t reflect.Type, keys []any) (reflect.Value, error)` loads models by type through reflection. `model.WithoutRelations(v reflect.Value) reflect.Value` zeroes relation and aggregate fields. All three are documented as being for "reflection-based callers such as the queue serializer". (src: model/reflected.go)
- The model's internal schema (fields, relations, `db:",default"` flags, timestamps, embeds) is UNEXPORTED (`type schema struct`), and there is no public API that lists relations. A package must parse `model:"..."` struct tags itself to find relationships, their kinds and their names (relation name = field name in snake case). (src: model/model.go:116)
- Go types come from `reflect` on the struct field. Nullability: a pointer field means nullable. Enum options: not available.
- Database-side introspection: `schema.Columns(ctx, table) ([]db.ColumnInfo, error)` with `ColumnInfo{Name, Type (DB-specific string), Nullable, Default *string, AutoIncrement, Comment}`. Also `schema.Tables`, `Indexes`, `ForeignKeys`, `HasTable`, `HasColumn(s)`. The types are dialect-specific strings. https://laravel.com/go/docs/schema#inspecting-the-schema (src: schema/schema.go:128-156, db/schema_inspect.go:32)
- Validation rules backed by models: `model.Unique[T](column...)`, `model.Exists[T](column...)`, for example `rule.Each(model.Exists[models.Tag]())`. https://laravel.com/go/docs/model-relationships#attaching-and-syncing-join-rows (src: model/rule.go:43,183)

## Relationships (Q2)

- Declared as struct fields with a `model:"<kind>[,options]"` tag. Kinds: `has_one` (`*T`), `has_many` (`[]T`), `belongs_to` (`*T`), `belongs_to_many` (`[]T`), `has_one_through,through=a.b`, `has_many_through,through=a.b`, `morph_to` (interface type), `morph_one,name=x`, `morph_many,name=x`, `morph_to_many,name=x`, `morphed_by_many,name=x`. https://laravel.com/go/docs/model-relationships#declaring-relationships
- Relation name = field name in snake case (`Comments` -> `comments`). A misspelled name PANICS: `model: Post has no relationship "coments": its relationships are user, comments`. https://laravel.com/go/docs/model-relationships#declaring-relationships
- Key options: `foreign_key`, `local_key` (has_*), `owner_key` (belongs_to), `table`, `parent_column`, `related_column` (belongs_to_many), `of_many=latest|oldest|max:col|min:col` (has_one-of-many), `scope=Method` (filtered relationship). https://laravel.com/go/docs/model-relationships#belongs-to-many , https://laravel.com/go/docs/model-relationships#has-one-of-many
- Default belongs_to_many join table: both type names in snake case, alphabetical, joined with `_` (`post_tag`). https://laravel.com/go/docs/model-relationships#belongs-to-many
- Relationship fields are never lazy-loaded. A nil pointer or nil slice means "not loaded". Reading `post.User.Name` when it wasn't loaded panics with a nil dereference. https://laravel.com/go/docs/model-relationships#reading-loaded-relationships
- Polymorphic: a `morph_to` field is an interface with an unexported marker method. Every concrete model must be listed in `laravel.Options.Morphs` (`Morphs: []any{models.Post{}, models.Video{}}`). The morph name defaults to the snake-case type name, or a `MorphName() string` method. `model.MorphName[T]()` and `model.FindMorph[I](ctx, typeName, key)`. https://laravel.com/go/docs/model-relationships#declaring-polymorphic-relationships (src: model/morph.go:18,40; laravel.go:224)

### Eager loading by name
- `With(relations ...string)` takes string names, including dotted nested names: `With("user", "comments.user")`. It runs one query per relationship and works with `Get`, `First`, `Find`, `Sole`, `ChunkByID`, `LazyByID` and all paginators. https://laravel.com/go/docs/model-relationships#eager-loading , https://laravel.com/go/docs/model-relationships#nested-eager-loading
- Constrained eager load: `WithQuery[R any](relation string, func(*Builder[R]) *Builder[R])`. This needs the related type R at compile time. `Limit` applies per parent. https://laravel.com/go/docs/model-relationships#constraining-eager-loads (src: model/load.go)
- Loading into existing models: `model.Load(ctx, &m, names...)`, `LoadMany(ctx, slice, names...)`, `LoadMissing`, `LoadManyMissing`, `LoadQuery[T,R]`, `LoadManyQuery[T,R]`. https://laravel.com/go/docs/model-relationships#loading-into-models-you-already-have (src: model/load.go:97-141)
- `With("commentable.user")` across a morph_to panics. Use `WithQuery` once per parent type. https://laravel.com/go/docs/model-relationships#loading-polymorphic-relationships

### Relationship existence (whereHas)
- String-only (no type parameter, so usable generically): `Has(rel)`, `OrHas`, `DoesntHave`, `OrDoesntHave`, `WhereRelation(rel, column, op, value)`, `WhereRelationEq(rel, column, value)`, `WhereDoesntHaveRelation[Eq]` and the `Or*` variants, `HasCount(rel, op, n)`, `OrderByCount(rel)`, `OrderByCountDesc(rel)`. Dotted names go through nested relations: `WhereRelationEq("posts.tags", "name", "go")`. https://laravel.com/go/docs/model-relationships#filtering-by-related-models (src: model/*.go Builder methods)
- Callback forms that need R: `WhereHas[R any](rel, func(*Builder[R]) *Builder[R])`, `OrWhereHas`, `WhereDoesntHave`, `WhereHasCount[R]`. https://laravel.com/go/docs/model-relationships#filtering-by-related-models
- `WhereBelongsTo(rel, parent any)` / `OrWhereBelongsTo`. https://laravel.com/go/docs/model-relationships#filtering-polymorphic-relationships
- Querying one record's related rows: `model.Related[R, T any](m *T, relation string) *Builder[R]`. Not for morph_to. https://laravel.com/go/docs/model-relationships#querying-related-models (src: model/relation.go:973)

### Counting / aggregating relations
- `WithCount(rels...)` REQUIRES a declared struct field `XxxCount *int \`model:"count"\`` (for example `CommentsCount *int \`json:"comments_count,omitzero" model:"count"\``). `WithCountQuery[R]`. https://laravel.com/go/docs/model-relationships#counting-related-models
- `WithSum(rel, col)`, `WithAvg`, `WithMin`, `WithMax`, `WithExists(rels...)` each need a tagged field: `model:"sum=posts.votes"`, `avg=`, `min=`, `max=`, `exists=posts`. A missing field panics and names the tag to add. https://laravel.com/go/docs/model-relationships#sums-extremes-averages-and-existence
- Consequence for an admin package: "count of related" table columns can't be added purely from the admin side. The app's model must declare the aggregate field. A workaround is `OrderBySub(db.Table(...).SelectRaw("count(*)")...)` for sorting plus a separate `db.Table` query for display values.
- On a single model: `model.LoadCount`, `LoadSum`, `LoadAvg`, `LoadMin`, `LoadMax`, `LoadExists`. https://laravel.com/go/docs/model-relationships#loading-counts-and-aggregates (src: model/aggregate.go:118-150)

### Writing relationships
- `model.CreateRelated(ctx, &parent, rel, &child)` and `CreateManyRelated` set the foreign key or morph columns. For belongs_to_many they also insert the join row in a transaction. https://laravel.com/go/docs/model-relationships#creating-and-updating-related-models
- `model.Associate(&child, rel, parent)` sets a belongs_to/morph_to key in memory, then you `Create` or `Save`. `model.Associated(&m, rel) bool`. `model.Relate(&parent, rel, &child) error` sets the child's FK in memory. (src: model/associate.go:23,59,81)
- Many-to-many (all confirmed in src: model/attach.go):
  - `Attach[T, K any](ctx, m *T, relation string, keys ...K) error`. Fails on duplicates.
  - `AttachWith[T, K comparable](ctx, m, relation, links map[K]db.Values) error`
  - `Detach[T, K](ctx, m, relation, keys ...K) (int64, error)`
  - `Sync[T, K](ctx, m, relation, keys []K) (Changes[K], error)`, `SyncWith(ctx, m, relation, map[K]db.Values)`
  - `Toggle[T, K](ctx, m, relation, keys []K) (Changes[K], error)`
  - `UpdateJoinRow[T, K](ctx, m, relation, key K, values db.Values) error`
  - `Changes[K]{Attached, Detached, Updated []K}`
  https://laravel.com/go/docs/model-relationships#attaching-and-syncing-join-rows
- Join-row (pivot) data: an element type embeds the related model plus `Join X \`model:"join"\``. It serializes as `"join": {...}`. `model.Related[models.UserRole](&user, "roles").Paginate(...)` paginates pivot rows. https://laravel.com/go/docs/model-relationships#defining-join-row-models , https://laravel.com/go/docs/model-relationships#querying-join-rows-directly
- Through relationships are read-only. https://laravel.com/go/docs/model-relationships#has-many-through

### Serialization of relations
- A loaded relation encodes under its `json` name. A loaded empty has_many encodes as `[]`. Unloaded relations are omitted with `omitzero` (otherwise `null`). Counts encode as `comments_count`. morph_to encodes as the bare model, and the type comes from the `*_type` column. https://laravel.com/go/docs/model-relationships#serializing-relationships

## Pagination (Q3)

- Three paginators in package `pagination`: `Paginator[T]` (length-aware, runs a count query), `SimplePaginator[T]` (prev/next, no count), `CursorPaginator[T]` (keyset). https://laravel.com/go/docs/pagination#paginator-methods (src: pagination/pagination.go:249,547; pagination/cursor.go:150)
- Model builder: `Paginate(ctx, page pagination.Page) (*pagination.Paginator[T], error)`, plus `SimplePaginate` and `CursorPaginate`. They respect `With(...)`. https://laravel.com/go/docs/pagination#paginating-models (src: model/paginate.go)
- `db.Query`: `Paginate[T any](ctx, page)`, `SimplePaginate[T]`, `CursorPaginate[T]`, plus `PaginateFunc[T](ctx, page, get func(ctx, *db.Query) ([]T, error))` and similar. https://laravel.com/go/docs/pagination#paginating-query-results (src: db/paginate.go:25-91)
- Manual: `pagination.New[T](items []T, total int, page Page) *Paginator[T]`, `NewSimple`, `NewCursor(items, page, prev, next Cursor)`. `page.Offset()` gives the SQL offset. https://laravel.com/go/docs/pagination#manually-creating-a-paginator (src: pagination/pagination.go:266,557; cursor.go:162)
- `pagination.Page{Number int; Size int; Cursor Cursor; Name string; URL *url.URL}`. Number below 1 becomes 1, Size below 1 becomes 1. URL nil means links start at "/". https://laravel.com/go/docs/pagination#fetching-a-specific-page (src: pagination/pagination.go:39-56)
- `r.Page(size int) pagination.Page` reads `?page=` and `?cursor=`. Invalid input means page 1. Links are rooted at `r.FullURL()`. `r.PageNamed(name, size)` reads and writes a custom parameter. The per-page size is a handler argument, so a user-chosen `?per_page=` must be parsed and clamped by the package. https://laravel.com/go/docs/pagination#multiple-paginators-per-page (src: web/page.go:19-38)
- Query-string handling: by default page URLs keep ONLY the page parameter. `WithQueryString()` keeps all parameters, `Appends(url.Values)` keeps chosen ones and drops empty values, and `WithPath(path)` changes the base path. Each returns a new paginator. An admin table with filters and sorting must call `WithQueryString()` or `Appends`. https://laravel.com/go/docs/pagination#customizing-pagination-urls
- `Map[U](fn func(T) U)` transforms items and keeps the meta. It is a generic method on the paginator. https://laravel.com/go/docs/pagination#paginating-models (src: pagination/pagination.go:281)
- `OnEachSide(n)` controls the link window. The default window is 2 first, 3 each side, 2 last, with `"..."` gaps. https://laravel.com/go/docs/pagination#converting-results-to-json

### Paginator JSON shape (confirmed from MarshalJSON)
- `Paginator[T]` JSON (Laravel-compatible):
  ```json
  {"current_page":2,"data":[...],"first_page_url":"...?page=1","from":16,"last_page":3,
   "last_page_url":"...?page=3","links":[{"url":"...","label":"&laquo; Previous","page":1,"active":false}, ...],
   "next_page_url":"...","path":"https://example.com/users","per_page":15,"prev_page_url":"...","to":16,"total":45}
  ```
  `from`/`to` are `*int` (null when the page is empty). `next_page_url`/`prev_page_url` are `*string` (null at the ends). `data` is never null. A link entry is `{url: string|null, label, page: int|null, active}`. A gap entry is `{url: null, label: "...", active: false}` with no `page` key. https://laravel.com/go/docs/pagination#converting-results-to-json (src: pagination/pagination.go:454-506)
- `SimplePaginator` JSON: `current_page, current_page_url, data, first_page_url, from, next_page_url, path, per_page, prev_page_url, to`. No `total`, `last_page` or `links`. https://laravel.com/go/docs/pagination#converting-results-to-json (src: pagination/pagination.go:645-657)
- `CursorPaginator` JSON: `data, path, per_page, next_cursor, next_page_url, prev_cursor, prev_page_url`. https://laravel.com/go/docs/pagination#converting-results-to-json (src: pagination/cursor.go:267-275)
- Labels contain HTML entities (`&laquo; Previous`), so a React component must decode or replace them. https://laravel.com/go/docs/pagination#rendering-links-with-inertia
- Inertia infinite scroll: `inertia.Scroll(func(ctx) (any, error))`. Paginators expose `ScrollMetadata()` (`PageName, PreviousPage, CurrentPage, NextPage`). https://laravel.com/go/docs/pagination#infinite-scroll (src: pagination/pagination.go:537,681)
- Cursor pagination needs a deterministic order on non-NULL columns (for example `Latest("created_at").Latest("id")`). Without an order it pages by `id`. https://laravel.com/go/docs/pagination#cursor-pagination

## Query builder / db package (Q4)

- Drivers are separate packages listed in `laravel.Options.Drivers`: `db/postgres` (`postgres.Driver`), `db/mysql` (`mysql.Driver`, for MySQL and MariaDB), `db/sqlite` (`sqlite.Driver`, pure Go). The driver is chosen by the `DATABASE_URL` scheme: `postgres://`, `mysql://`, `mariadb://`, `sqlite:`. https://laravel.com/go/docs/database#drivers
- Dialects: `db.Postgres`, `db.MySQL`, `db.MariaDB`, `db.SQLite`. Read with `db.From(ctx).Dialect()`. https://laravel.com/go/docs/database#using-more-than-one-database
- Raw SQL: `db.Select[T](ctx, sql, args...) ([]T, error)`, `db.SelectOne[T]`, `db.Exec(ctx, sql, args...) (sql.Result, error)`, `db.Unprepared`, `db.SelectInto`/`SelectOneInto` (pointer destination, for reflection helpers), `db.SelectSets`. Placeholders are `?` everywhere (renumbered to `$n` on PG). `db.In(slice)` expands lists. `db.Rows(slice, cols...)` does multi-row inserts. https://laravel.com/go/docs/database#running-queries , https://laravel.com/go/docs/database#binding-values
- Fluent builder for any table (good for non-model data sources): `db.Table(name string) *db.Query`. It has the same `Where*` and `OrderBy*` clauses as the model builder but no column validation against a struct. Terminals are generic (`Get[T]`, `First[T]`, `Find[T](ctx, id)`, `Sole[T]`, `Value[V]`, `Pluck[V]`, `Count`, `Exists`, `Sum[V]`, ...). `GetInto(ctx, dst any)` and friends exist for reflection. https://laravel.com/go/docs/queries#retrieving-rows (src: db/context.go:241, db/read.go:395-405)
- `db.Table` also has `Select`, `SelectRaw`, `Distinct`, `GroupBy`/`Having`, `Join`s, `JoinSub`, `db.TableSub(sub, alias)`, `Union`, `LimitPer(column)`, `ForPage(page, perPage)`, `InOrderOf`, `InRandomOrder`, `Reorder`, `When`, `Scope`. https://laravel.com/go/docs/queries#select-statements , https://laravel.com/go/docs/queries#joins
- Writes on `db.Table`: `Insert(ctx, db.Values...)`, `InsertGetID`, `InsertOrIgnore`, `InsertUsing`, `InsertReturning`/`UpdateReturning`/`DeleteReturning` (PG/SQLite, and MariaDB for insert and delete), `Upsert`, `UpsertSet` with `db.Excluded(col)`, `Update`, `UpdateOrInsert`, `Increment`/`Decrement`, `Delete`. No timestamps are set automatically. https://laravel.com/go/docs/queries#inserts , https://laravel.com/go/docs/queries#updates
- `db.Raw(sql, args...)` for an expression in a value position. https://laravel.com/go/docs/queries#raw-expressions
- Errors: `*db.QueryError` (500, SQL logged without bindings), `*db.NotFoundError` (404), `*db.MultipleRowsError`, `db.IsUniqueViolation(err)`, and `db.FailureOf(err)` returning `UniqueViolation`, `ForeignKeyViolation`, `CheckViolation`, `Deadlock`, `LockTimeout`, `ConnectionFailure`, `MissingDatabase`, `LostConnection` or `InvalidValue`. Useful for friendly "can't delete, referenced by X" messages. https://laravel.com/go/docs/database#handling-errors
- Multiple connections: `db.Connection(ctx, "reporting")` returns a ctx bound to that connection (it panics on an unknown name). `db.Open(db.Config{URL, MaxConnections}, drivers...)` opens one at runtime, then `conn.Context(ctx)`. Per-tenant databases are possible this way. https://laravel.com/go/docs/database#using-more-than-one-database , https://laravel.com/go/docs/database#opening-databases-at-runtime
- Read replicas: `DB_READ_HOSTS`, `DB_STICKY`, `db.Writer(ctx)`, `db.ReadFromWriter(r)`, and the `middleware.PreventStaleDatabaseReads{}` middleware. https://laravel.com/go/docs/database#read-and-write-connections
- `db.From(ctx)` returns `*db.DB`, which has `ExecContext`/`QueryContext`/`Pool()` for direct `database/sql` use. https://laravel.com/go/docs/database#using-databasesql-directly
- Query listener: `Options.QueryListener func(ctx, db.ExecutedQuery)`. https://laravel.com/go/docs/database#listening-for-queries
- `ToSQL(ctx) (string, []any, error)` on both builders, for debugging. https://laravel.com/go/docs/queries#debugging (src: db/read.go:18)
- A non-model admin data source (a custom table, a view or a report) can sit on `db.Table(name)` with a struct row type or `map`-like scanning, then `Paginate[T]`. Column allowlisting is fully the package's job there, because `db.Table` validates nothing beyond quoting. UNVERIFIED: whether `Get[map[string]any]` is supported; docs show only structs and scalars.

## Search (Q5)

- `search` is Scout-like: `search` struct tags on model fields (`text`, `weight=N`, `filterable`, `sortable`, and on the database engine also `prefix` and `fulltext`). `search.Query[T any](terms string) *search.Builder[T]` with `WhereEq/Ne/Lt/Le/Gt/Ge`, `WhereIn/NotIn`, `OrderBy/Desc`, `Latest/Oldest`, `When`, `With`, `Limit`, and terminals `Get`, `First`, `Keys`, `Paginate`, `SimplePaginate`. It returns ordinary models and the standard paginators. https://laravel.com/go/docs/search#introduction , https://laravel.com/go/docs/search#searching (src: search/query.go:57)
- Engines (`SEARCH_ENGINE`): `database` (default: `%terms%` like on `text`, `terms%` on `prefix`, DB full-text on `fulltext`, weights ignored), `meilisearch`, `typesense`, `turbopuffer`, `discard`. Also semantic/vector and hybrid search with embedders. https://laravel.com/go/docs/search#search-engines , https://laravel.com/go/docs/search#database
- Every searchable model must be listed in `laravel.Options.Searchable: []any{models.Post{}}`, and its tags are validated at startup. `search.Query` on an unlisted model returns the error "search: X isn't searchable: list X{} in laravel.Options.Searchable". https://laravel.com/go/docs/search#configuration (src: search/search.go:307)
- Optional model methods: `SearchIndex() string`, `SearchIndexed(q *model.Builder[T]) *model.Builder[T]` (which rows are searchable, and can also add `With`), `SearchNeedsReindex(model.Updated[T]) bool`. Index sync happens after commit on `model.Create/Update/Save/Delete`, and can be queued with `SEARCH_QUEUE=true`. Commands: `search:index`, plus import and flush. https://laravel.com/go/docs/search#choosing-which-rows-are-searchable , https://laravel.com/go/docs/search#keeping-the-index-in-sync
- Filters and sorts work only on `filterable`/`sortable` fields or the primary key. https://laravel.com/go/docs/search#filtering-and-ordering
- Usefulness for an admin global search: workable only for models the APP tagged and registered. The admin package can't force it onto arbitrary models. A safer default for per-resource table search and global search is the plain model builder's `WhereGroup` + `WhereLike` across allowlisted columns, with `search.Query[T]` used when the resource opts in. Custom engines are possible through the `search.Engine` interface. https://laravel.com/go/docs/search#custom-engines (src: search/engine.go:20)


## Authentication

### User type and session guard
- The user is a plain model struct. Laravel reads the fields `ID`, `Password` (bcrypt hash) and `RememberToken` (string or *string) by name through reflection. There is no interface to implement. Email verification also reads `Email` and `EmailVerifiedAt`, or a bool `EmailVerified`. — https://laravel.com/go/docs/authentication#your-user-type (src: auth/auth.go package doc, auth/users.go `fieldsOf`)
- The starter `models.User` has `ID int64`, `Name`, `Email`, `EmailVerifiedAt *time.Time`, `Password string json:"-"`, `RememberToken *string json:"-"`, `CreatedAt` and `UpdatedAt`. Keep `json:"-"` on the secret fields, or they leak into Inertia props. — https://laravel.com/go/docs/authentication#your-user-type
- Users migration: `table.ID(); table.String("name"); table.String("email").Unique(); table.Timestamp("email_verified_at").Nullable(); table.String("password"); table.RememberToken(); table.Timestamps()`. — https://laravel.com/go/docs/authentication#your-user-type
- Session middleware: `type Session[U any] struct { Username string }`. Append it to the web group after StartSession: `m.Web.Append(auth.Session[models.User]{})`. `Username` defaults to `"email"`. — https://laravel.com/go/docs/authentication#the-session-middleware (src: auth/guard.go)
- The starter app does this in `bootstrap/app.go` `Options().Middleware`, followed by `inertia.Middleware{Share: share, ErrorPage: "Error"}`. The starter's `share` puts only `name` and `status` in props, not `auth.user`. (src: starter repo bootstrap/app.go)
- **One user type per app.** The docs say: "An application has one `auth.Session` middleware, for one user type. For roles such as administrators, store the role on your `User` model and check it in an ability." The starter skill repeats this: "represent roles (like admin) on `User` and check them in policies rather than adding extra guards." — https://laravel.com/go/docs/authentication#the-session-middleware (src: starter .agents/skills/auth-and-authorization/SKILL.md)
- Why a second user model breaks: the session guard always stores the user ID under the fixed key `session.UserIDKey = "_auth.web.id"`, the password fingerprint under `"_auth.web.fingerprint"`, and the remember cookie as `"remember_web"`. A second `Session[Admin]` on a route group would read the same ID as the app's user. Nothing namespaces it per guard. (src: session/session.go:56, auth/guard.go:28-35, 193, 409). Multi-guard is therefore NOT SUPPORTED. The source reading above is mine and was not tested at runtime (UNVERIFIED).
- Guard lookup is by type. `auth.User[U]` panics if the request's guard authenticates a different type: `"auth: this route's authentication logs in X, not Y"`. The innermost middleware or `WithUser` guard wins. (src: auth/auth.go `guardOf`, `find`)
- Design consequence: an admin package must be generic over the app's user type (for example `Panel[U]`), or the app must register it with its type, because the package cannot know `models.User`. (Inference.)

### Finding users (user provider)
- `type Users[U any] interface { Find(ctx, id string) (*U, error); FindForLogin(ctx, login string) (*U, error); UpdatePassword(ctx, user *U, hash string) error; UpdateRememberToken(ctx, user *U, token string) error }`. `Find` and `FindForLogin` return `nil, nil` when no user matches. — https://laravel.com/go/docs/authentication#finding-users-yourself (src: auth/users.go:25)
- The default is `auth.ModelUsers[U]{Username string}`. It also implements the optional `EmailVerifier[U]` (`MarkEmailAsVerified`). To customise, embed it and override methods, for example `model.Query[User]().WhereNull("suspended_at").Find(ctx, id)`, and wrap the result with `auth.Found(&user, err)`. — https://laravel.com/go/docs/authentication#finding-users-yourself (src: auth/users.go:65-117)
- Register it with `Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})}` in `laravel.Options`. Two providers for the same type is an error. — https://laravel.com/go/docs/authentication#finding-users-yourself (src: users.go)
- A package's `Registrar` has **no** method for registering a user provider. Only the app's `Options.Users` can (src: package.go Registrar method list). `Find` runs on every request, so a user it leaves out is logged out on their next request. — https://laravel.com/go/docs/authentication#finding-users-yourself

### Login, logout, remember me
- `func Attempt(r *web.Request, login, password string, remember bool) error`. On failure it returns a `*web.InputError` with "These credentials do not match our records." on the Username field: browsers are redirected back, JSON clients get a 422. On success it regenerates the session ID and rehashes the password if `BCRYPT_ROUNDS` changed. — https://laravel.com/go/docs/authentication#attempting-a-login (src: auth/guard.go:521)
- `func Validate[U any](r *web.Request, login, password string) (*U, error)` checks credentials without logging in, which allows custom or multi-step flows. `func Login[U any](r *web.Request, user *U, remember bool) error` logs in without a password check. The `Validate` doc comment says to pair it "with [Login] when you need custom handling for failed attempts or multi-step sign-in flows." — https://laravel.com/go/docs/authentication#handling-a-failed-login-yourself (src: auth/guard.go:531-546)
- Remember me: an encrypted `remember_web` cookie that lasts 400 days. — https://laravel.com/go/docs/authentication#remembering-users
- `auth.Logout(r) error` clears the session, regenerates its ID and CSRF token, and rotates the remember token, which logs out every device. Pair it with `inertia.ClearHistory(r)` and `EncryptHistory: true`. — https://laravel.com/go/docs/authentication#logging-out
- `auth.UpdatePassword(r, password) error` keeps the current device logged in and logs out the others, using a signed password-hash fingerprint in the session and the cookie. `auth.CurrentPassword` is a validation rule. `auth.CheckPassword(r, pw) bool` also exists. — https://laravel.com/go/docs/authentication#logging-out-other-devices (src: auth/guard.go:560-574, auth/rule.go)
- Login throttling is manual. Use `rate.Check`, `rate.Hit` and `rate.Clear` with key `"login:"+email+"|"+ip`, and `tooMany.On("email", msg)`. — https://laravel.com/go/docs/authentication#throttling-login-attempts
- After login: `auth.RedirectIntendedRoute("dashboard")` or `auth.RedirectIntended("/dashboard")`. — https://laravel.com/go/docs/authentication#attempting-a-login (src: auth/middleware.go:127-136)

### Retrieving the user, protecting routes
- In a handler: `r.User[models.User]()` returns nil for a guest. Elsewhere: `auth.User[U](ctx) *U`, `auth.Check(ctx) bool`, `auth.ID(ctx) string` and `auth.Authenticated(ctx) error`. The starter defines `models.CurrentUser(ctx)`. — https://laravel.com/go/docs/authentication#retrieving-the-logged-in-user (src: auth/auth.go, web/request.go:546)
- Jobs, commands and scheduled tasks have no user, and `auth.User` panics there. Use `auth.WithUser[U](ctx, &user) context.Context`. — https://laravel.com/go/docs/authentication#retrieving-the-logged-in-user (src: auth/auth.go `WithUser`)
- Middleware: `auth.Authenticate{}` redirects guests to the route named `login`, or returns 401 for JSON or when no login route exists. `auth.RedirectIfAuthenticated{}` sends logged-in users to `dashboard`, then `home`, then `/`. `auth.RequireVerifiedEmail{}` also exists. — https://laravel.com/go/docs/authentication#protecting-routes (src: auth/middleware.go)
- Laravel finds pages by fixed route names: `login`, `dashboard` or `home`, `password.reset` (needs `{token}`), `verification.notice`, and `verification.verify` (needs `{id}` and `{hash}`). These names are global, so an admin package with its own login page would collide with the app's `login` route. (Inference; UNVERIFIED whether names can be prefixed.) — https://laravel.com/go/docs/authentication#naming-pages
- Stateless/API: `func Via[U any](user func(r *web.Request) (*U, error)) web.Middleware`. A guard that returns nil causes `ErrUnauthenticated`. `Attempt`, `Login`, `Logout` and `UpdatePassword` error without a session. — https://laravel.com/go/docs/authentication#stateless-authentication (src: auth/middleware.go:90)
- To share the user with Inertia, return `"auth.user": models.CurrentUser(r)` from the `share` func. — https://laravel.com/go/docs/authentication#retrieving-the-logged-in-user, https://laravel.com/go/docs/authorization#sharing-abilities-with-inertia

### Auth pages / views
- **No login, registration or reset pages ship with the framework.** "Your application provides the pages and forms." The starter app has only `/` (welcome) and a fallback route. No auth handlers or React pages exist. — https://laravel.com/go/docs/authentication#introduction (src: starter routes/web.go)
- `internal/views/auth` holds **email templates only**: `reset-password.html`, `verify-email.html` and `link-subcopy.html`. They are embedded per namespace and can be overridden in `resources/views/vendor/<namespace>/`, for example with `laravel vendor:publish auth reset-password`. — https://laravel.com/go/docs/passwords#customizing-the-reset-email (src: internal/views/views.go)
- How a package can ship its own login pages: register routes with `app.Web(func(route *routing.Router, cfg *config.Config){...})` in `Register`, render Inertia pages, and call `auth.Attempt` / `auth.Login` against the app's single Session guard. `Registrar.Middleware(func(m *laravel.Middleware))` lets a package change the middleware stacks, and the app's options apply after packages. — (src: package.go:119-150). UNVERIFIED: how a package ships its own React page components. See Inertia/Vite notes, other fork.

### Multi-factor authentication
- **MFA: NOT SUPPORTED / NOT FOUND.** No TOTP, two-factor challenge, recovery-code API or passkeys exist in the docs or source. A grep for totp, two-factor, 2fa, recovery code, webauthn and passkey found only one mention: the encryption docs use `RecoveryCodes *crypt.Encrypted[[]string] json:"-"` as an example of an encrypted model field. — https://laravel.com/go/docs/encryption#encrypted-lists-and-structs (src: crypt/encrypted.go:20)
- Building blocks a package could use: `auth.Validate` followed by a pending-login session value, then `auth.Login` after the code is checked. Other pieces: `crypt.Encrypted[T]` for the TOTP secret and recovery codes, `rate` for throttling, and `hash.Check`. TOTP itself needs a third-party library. (Inference.)
- Also missing: password-confirmation middleware (Laravel's `password.confirm`) and impersonation. Neither was found in the docs or source.

## Authorization

- No Gate registry and no policy classes. **A policy is a plain function that returns `auth.Ability[U]`**, and "There's nothing to register". — https://laravel.com/go/docs/authorization#writing-policies
- Core types (src: auth/policy.go):
  - `type Ability[U any] func(user *U) error`: guests are denied without calling it.
  - `type GuestAbility[U any] func(user *U) error`: also runs for guests, with a nil user. — https://laravel.com/go/docs/authorization#guests
  - `type Denial struct { Status int; Message string }`. `auth.Allow(bool) error` gives 403 "This action is unauthorized.", `auth.Deny(msg)` gives 403, `auth.DenyAsNotFound()` gives 404, and `auth.DenyWithStatus(code)` uses the given code. — https://laravel.com/go/docs/authorization#denying-with-a-message
- The record is passed by **closure capture**, which keeps it type-checked by generics: `func UpdatePost(post *models.Post) auth.Ability[models.User] { return func(user *models.User) error { return auth.Allow(user.ID == post.UserID) } }`. — https://laravel.com/go/docs/authorization#writing-policies
- Conventional names: `ViewAnyPost`, `ViewPost`, `CreatePost`, `UpdatePost`, `DeletePost`, `RestorePost`, `ForceDeletePost`. — https://laravel.com/go/docs/authorization#writing-policies
- Resource-level abilities (no record) take no args, e.g. `CreatePost()`, `ViewAdminDashboard()`. Record-level abilities take records, possibly several (`MovePost(post, category)`). Abilities that need a DB query take `ctx` first: `DeletePost(ctx, post)`. A non-Denial error becomes a 500. — https://laravel.com/go/docs/authorization#abilities-without-a-record, https://laravel.com/go/docs/authorization#abilities-that-query-the-database
- **Before-hooks / super-admin:** there is no built-in before hook. The documented pattern is a wrapper such as `orAdmin(ability auth.Ability[U]) auth.Ability[U]`, applied to each ability by hand. — https://laravel.com/go/docs/authorization#allowing-administrators-everything
- Checks (src: auth/policy.go):
  - `func Authorize[U any, A ~func(user *U) error](ctx context.Context, ability A) error` returns nil or the Denial. Pass it to `web.Fail(err)` to get the denial's status.
  - `func Can[U any, A ~func(user *U) error](ctx context.Context, ability A) (bool, error)`. The error is set only on failure, never on denial.
  - `func AuthorizeFor[U any, A ~func(user *U) error](user *U, ability A) error` and `func Allows[...](user *U, ability A) (bool, error)` check a user or subject that is not taken from ctx, such as a team, or another user in a job. — https://laravel.com/go/docs/authorization#checking-abilities, https://laravel.com/go/docs/authorization#checking-types-other-than-users
  - `Ability[U].Allowed(ctx) (bool, error)` is the method the view `can` / `cannot` funcs use. (src: auth/policy.go; view/view.go:143)
- Form-level: a form type's `Authorize(r *web.Request) error` method runs before validation in `r.Validate[T]()`. — https://laravel.com/go/docs/authorization#authorizing-a-form
- Frontend: compute bools on the server and pass them as props, e.g. `"can": map[string]bool{"update": canUpdate, ...}`. Global ones go through `share` with dotted keys such as `"auth.permissions.post.create"`. — https://laravel.com/go/docs/authorization#sharing-abilities-with-inertia
- **Route-level `can` middleware: NOT FOUND.** No `middleware.Can`-style middleware exists in `middleware/` or `routing/`. Checks happen in handlers or form `Authorize`. (src: grep middleware/, routing/)
- Design note: because abilities are values, an admin `Resource[T]` could take optional funcs such as `ViewAny func() auth.Ability[U]`, `Update func(*T) auth.Ability[U]` and `Delete func(*T) auth.Ability[U]`, and call `auth.Can(r, res.Update(&rec))` per row to build `can` maps. (Inference; this is consistent with the API.)
- Testing: unit-test an ability directly with `policies.UpdatePost(&post)(&user)`, and feature-test with `ActingAs`, `.AssertForbidden()` and `.AssertJSONPath("message", ...)`. — https://laravel.com/go/docs/authorization#testing

## Email verification (brief)
- Routes behind `Authenticate`: `verification.notice` (GET), a resend POST (throttled with `middleware.ThrottlePerMinute(6).WithBucket(...)`), and `verification.verify` at `/email/verify/{id}/{hash}`. The app refuses to start if params are missing. — https://laravel.com/go/docs/verification#setting-up-verification
- Functions:
  - `func SendVerificationLink[U any, P interface{ *U; mail.Recipient }](r *web.Request, user P) error` queues `auth.VerificationEmail`. The signed link is valid for 60 minutes, and nothing is sent if the user is already verified.
  - `SendVerificationLinkWith[U](r, user, func(ctx, user *U, link string) error)` and `VerificationLink[U](r, user) (string, error)` also exist. — https://laravel.com/go/docs/verification#sending-verification-links (src: auth/verification.go:31-59)
- `func VerifyEmail[U any](r *web.Request) (*U, error)`. It returns errors `urls.ErrExpired`, `urls.ErrInvalidSignature` and `auth.ErrInvalidVerificationLink` (all 403), and redirects a guest to login. The user must implement `MailAddress() mail.Address`. — https://laravel.com/go/docs/verification#verifying-the-email (src: auth/verification.go:105)
- `auth.RequireVerifiedEmail{}` redirects to `verification.notice`, or returns 403 for JSON. — https://laravel.com/go/docs/verification#requiring-a-verified-email
- When the email changes, update `"email_verified_at": nil` and send again. The old links stop working because the hash is tied to the current email. — https://laravel.com/go/docs/verification#changing-the-email

## Password reset (brief)
- Four routes behind `RedirectIfAuthenticated`. The reset form route is named `password.reset` and has `{token}`. — https://laravel.com/go/docs/passwords#routing
- `func SendResetLink[U any, P interface{ *U; mail.Recipient }](r *web.Request, email string) error`. It does not reveal whether the account exists, throttles repeat requests within 60 seconds, and queues the mail. `SendResetLinkWith[U](r, email, func(ctx, user *U, link string) error)` lets you send your own mailable. — https://laravel.com/go/docs/passwords#sending-reset-links (src: auth/passwords.go:49-69)
- `func ResetPassword[U any](r *web.Request, email, token, password string) (*U, error)`: single-use token, valid 60 minutes. It returns a validation error on `email` saying "This password reset token is invalid.", logs out all devices, and does **not** log the user in. `ValidateResetToken[U](r, email, token)` checks a token without consuming it. — https://laravel.com/go/docs/passwords#resetting-the-password (src: auth/passwords.go:127-143)
- Tokens live in the default cache store, which must be shared across servers. Mail needs a queue worker. — https://laravel.com/go/docs/passwords#preparing-your-application

## Hashing and encryption (brief)
- `hash.Make(ctx, pw) (string, error)` uses bcrypt with `BCRYPT_ROUNDS` (default 12, and 4 under `laraveltest.New`). `hash.Check(plain, hash) bool`. The `hash.Password` validation rule enforces the 72-byte limit, and `hash.ErrTooLong` is returned when it is exceeded. — https://laravel.com/go/docs/hashing#hashing-passwords, https://laravel.com/go/docs/hashing#password-length
- `crypt.EncryptString`, `DecryptString`, `Encrypt` and `Decrypt[T]` use AES-256-CBC by default, take the key from `APP_KEY`, and rotate keys through `APP_PREVIOUS_KEYS`. — https://laravel.com/go/docs/encryption#using-the-encrypter
- Encrypted model columns: `crypt.Encrypted[T]` fields, e.g. `GitHubToken *crypt.Encrypted[string] json:"-" db:"github_token"`. Values are encrypted on write and decrypted on load. **They refuse to encode as JSON**, so they need `json:"-"`. Store them in `text` columns. Encrypted columns cannot be queried with WHERE. Admin forms and tables must special-case these fields: a generic JSON serialization of the model fails without the tag. — https://laravel.com/go/docs/encryption#encrypting-model-columns, https://laravel.com/go/docs/encryption#querying-encrypted-columns

## Social login (brief)
- The `auth/social` package supports Google, GitHub and Microsoft. `social.Redirect(r, social.Provider(name))` and `social.User(r, provider)` return a profile (ID, name, email and token). The app then calls `auth.Login`. Default callback: `/auth/{provider}/callback`. — https://laravel.com/go/docs/social-login#routing, https://laravel.com/go/docs/social-login#logging-the-user-in
- Extra OAuth2 providers are added with `app.SocialProvider(name, social.OAuth2{...})`, which is also available on a package's Registrar. Tests use `FakeSocial`. — https://laravel.com/go/docs/social-login#adding-providers (src: package.go:262)

## Notifications

- A notification is any type with `Messages(notifiable N) (notification.Messages, error)`, i.e. `type Notification[N any] interface { Messages(notifiable N) (Messages, error) }`. `Messages` receives **no ctx**: it cannot query the DB or build URLs, so pass data in through fields. — https://laravel.com/go/docs/notifications#writing-notifications (src: notification/notification.go:43)
- `type Messages struct { Mail mail.Mailable; Channels []any }`. The channel is chosen by the Go type of each message (`sms.Text`, `slack.Message`, or package types). — (src: notification/notification.go:52)
- Built-in channels are **mail, sms and slack only**, plus package channels. Each notifiable implements `MailAddress()`, `SMSNumber()` or `SlackRoute()`. A zero value skips that channel, and a missing method panics. — https://laravel.com/go/docs/notifications#notifiables (src: grep `NewChannel(`: notification/mail.go, sms/channel.go, slack/route.go)
- **Database channel: NOT SUPPORTED / NOT FOUND.** There are no stored notifications, no `notifications` table or migration, no `read_at` / unread APIs, and no listing helpers. No `NewChannel("database"...)` exists in the source, and the docs never mention it. (src: grep for `read_at`, `notifiable_id` and `"notifications"` table: none)
- **Broadcast notification channel: NOT SUPPORTED / NOT FOUND.** Notifications have no broadcast channel. Use `broadcast.Send` or broadcast events yourself (see below).
- Sending:
  - `notification.Send(ctx, n, notifiables...)` and `notification.Queue(ctx, n, notifiables...)`. `SendAll` and `QueueAll` take a slice of models.
  - Builders: `notification.OnQueue(q).Delay(d).OnConnection(c).Queue(...)`.
  - Queue dispatches one job per notifiable per channel, and waits for the transaction to commit. — https://laravel.com/go/docs/notifications#sending-notifications, https://laravel.com/go/docs/notifications#queueing-notifications (src: notification/context.go)
- On-demand recipients: `notification.Routes{"mail": mail.Addr(...), "slack": slack.Route{...}}`. — https://laravel.com/go/docs/notifications#on-demand-notifications
- **Custom channel**, which is how a package could implement a database channel:
  - `func NewChannel[N any, R comparable, M any](name string, route func(notifiable N) R, send func(ctx context.Context, route R, message M) error) notification.Channel`
  - R and M must round-trip through JSON. An optional `Validate() error` on M runs at build time, and an error with `Permanent() bool` stops retries.
  - Register it from a package with `app.NotificationChannels(Channel)`, or from the app with `Options.NotificationChannels`. Duplicate names or message types fail startup. — https://laravel.com/go/docs/notifications#writing-a-channel (src: notification/channel.go:57, package.go:340)
  - Example: an admin package could define a `adminnotify.Message{Title, Body, Icon, URL...}` with a route func such as `Notifiable.AdminNotificationKey() string` (user ID), and a send func that inserts into its own `admin_notifications` table, which it ships as a migration, and then calls `broadcast.Send` to a private user channel. (Inference.)
- Testing: `notificationtest.New(client)` returns a fake with `AssertSent[T]`, `AssertSentTo[T](notifiable, match...)`, `AssertNotSentTo`, `AssertSentTimes`, `AssertNotSent`, `AssertNothingSent` and `Sent[T]()`. `Sent` has `Notification`, `Queued`, `Mail`, `Mailable[T]()` and `Message[T]()`. — https://laravel.com/go/docs/notifications#testing

## Broadcasting / websockets

- Connections are set by `BROADCAST_CONNECTION`: `reverb`, `log` or `discard` (the default when unset). With log or discard, every private or presence subscription gets a 403. The local server is `laravel reverb:start`, and production uses Laravel Cloud managed Reverb. Env vars: `REVERB_APP_ID`, `REVERB_APP_KEY`, `REVERB_APP_SECRET`, `REVERB_HOST`, `REVERB_PORT` and `REVERB_SCHEME`. — https://laravel.com/go/docs/broadcasting#configuration (src: reverb.go:29)
- Broadcasts are delivered **through the queue** (`BROADCAST_QUEUE_CONNECTION`, `BROADCAST_QUEUE`), so a worker must run. A `BroadcastNow() bool` method publishes immediately. Inside a transaction, publishing waits for the commit. — https://laravel.com/go/docs/broadcasting#delivery-and-transactions
- Broadcast events: any event with `BroadcastOn() []broadcast.Channel`. Optional methods: `BroadcastWith() any`, `BroadcastAs() string`, `BroadcastWhen() bool`, `BroadcastVia() string`, `BroadcastQueue() (conn, queue string)` and `BroadcastProps` (for Inertia live props). The payload is the event's JSON encoding. — https://laravel.com/go/docs/broadcasting#broadcasting-events, https://laravel.com/go/docs/broadcasting#custom-broadcasts, https://laravel.com/go/docs/broadcasting#dispatch-options
- Channels: `broadcast.Public(name)`, `broadcast.Private(name)` and `broadcast.Presence(name) Channel`. Names allow letters, digits and `_ - = @ , . ;`. — https://laravel.com/go/docs/broadcasting#channels (src: broadcast/broadcast.go:73-87)
- One-off sends (useful for import/export progress and notification pushes):
  - `func Send(ctx context.Context, channel Channel, name string, payload any) error` goes through the queue, and `SendNow` publishes immediately.
  - Builders: `broadcast.Via`, `OnConnection` and `OnQueue`.
  - No listeners run.
  - Echo names that contain dots need a leading dot (`'.export.progress'`). — https://laravel.com/go/docs/broadcasting#one-off-broadcasts (src: broadcast/context.go:33-68)
- `broadcast.ToOthers(r)` excludes the sender's socket using the `X-Socket-ID` header. `ExceptSocket(ctx, id)` excludes a specific socket. — https://laravel.com/go/docs/broadcasting#dispatch-options (src: broadcast/socket.go)
- **Private channel authorization:**
  - App: `routes/channels.go` exports `func Channels(channel *routing.Channels)`, which is passed as `Routes.Channels`.
  - Echo is served at `POST /broadcasting/auth`.
  - `channel.Private("orders.{order}", func(r *web.Request) (bool, error))` and `channel.Presence("teams.{team}", func(r *web.Request) (*broadcast.Member, error))`. The callback reads `r.User[U]()`, `r.PathValue` and `model.FromRoute`.
  - An error with status 401, 403 or 404 becomes a 403 rejection.
  - Unregistered private channels are refused.
  - A callback that returns true allows guests too. — https://laravel.com/go/docs/broadcasting#authorizing-subscriptions (src: routing/channels.go:67-137)
- **Packages can register channels** with `app.Channels(func(channel *routing.Channels){...})`. Package patterns match before the app's, so prefix them (e.g. `billing.invoices.{invoice}`). Leave `Via` to the app. — (src: package.go:164-173)
- Frontend:
  - Install `npm install @laravel/echo-react laravel-echo pusher-js`, call `configureEcho({ broadcaster: 'reverb', namespace: false })`, and expose the `VITE_REVERB_*` env vars.
  - Hooks: `useEcho(channel, event, cb)` (private by default), `useEchoPublic`, `useEchoPresence` and `useConnectionStatus`.
  - Use `socketId.resolveUsing(() => echo().socketId())` for Inertia requests. — https://laravel.com/go/docs/broadcasting#receiving-broadcasts
- Inertia **live props**: `inertia.Lazy(fn).Live(EventValue)` partial-reloads a prop when a matching broadcast arrives. The docs name "an unread notification count" as an example. This is a natural fit for an admin notification bell. — https://laravel.com/go/docs/inertia#live-props
- Reverb speaks the Pusher protocol and supports public, private, presence, cache channels (`cache-*`) and client events (`client-*`). — https://laravel.com/go/docs/websockets#the-pusher-protocol
- Testing: `broadcasttest.New(client)` provides `AssertBroadcasted(func(e T, b broadcasttest.Broadcast) bool)`, `AssertBroadcastedTimes`, `AssertNotBroadcasted`, `AssertNothingBroadcasted`, `Named("export.progress")`, `b.Payload()` and `b.JSON[T]()`. — https://laravel.com/go/docs/broadcasting#testing

## Events (brief)
- An event is a plain struct. A listener is `func(ctx context.Context, e T) error`, registered with `laravel.Listen(fn)` in `listeners.All` / `Options.Listeners`. An interface event type matches every event that implements it, and `any` matches all events, which is useful for audit logs. — https://laravel.com/go/docs/events#defining-listeners, https://laravel.com/go/docs/events#listening-for-several-events
- Packages register listeners with `app.Listeners(laravel.Listen(...))`. They run before the app's listeners. — https://laravel.com/go/docs/events#listeners-from-packages
- `event.Dispatch(ctx, e) error` runs listeners synchronously. The first error stops the rest. Inside a transaction, listeners run after the commit. `laravel.Background` runs work in the background. — https://laravel.com/go/docs/events#dispatching-events, https://laravel.com/go/docs/events#failures
- Queued listeners: a builder func `func(e Event) Job` plus a job with `Handle(ctx)`. — https://laravel.com/go/docs/events#queued-listeners
- Model events: `model.Created[M]`, `model.Updated[M]` (with `e.Changes` and `e.Changed(col)` giving Old/New) and `model.Deleted[M]`, all carrying `e.Model`. `event.Muted(ctx)` suppresses them. They are useful for an admin activity log. — https://laravel.com/go/docs/models#events
- Testing: `eventtest.New(client, eventtest.Only(...)/Except(...))` provides `AssertDispatched[T]` / `AssertDispatched(func(e T) bool)`, `AssertDispatchedTimes`, `AssertNotDispatched`, `AssertNothingDispatched` and `Dispatched[T]()`. — https://laravel.com/go/docs/events#testing-events


## Console commands (Q10)

Base URL for citations: `https://laravel.com/go/docs/<slug>`.

### Defining commands
- A command is any type implementing `laravel.Command`: `Name() string`, `Description() string`, `Run(ctx context.Context, c *console.Console) error`. — https://laravel.com/go/docs/console#writing-commands (src: command.go)
- Optional methods are detected by interface: `Flags(flags *flag.FlagSet)` (standard library `flag`), `Arguments() []laravel.Argument`, `Aliases() []string`, `Signals() []os.Signal`, `LongRunning() bool`, `WithTicks() bool`. — https://laravel.com/go/docs/console#arguments-and-options, #registering-commands, #handling-signals, #long-running-commands (src: command.go)
- `type Argument struct { Name, Description string; Required, Many bool }`. Positional args arrive in `c.Args` (`[]string`). If a required arg is missing, the command exits with status 2. A command with no `Arguments` method rejects any args. — https://laravel.com/go/docs/console#arguments-and-options (src: command.go)
- Reserved global flags: `-q/--quiet`, `-v/-vv/-vvv`, `-n/--no-interaction`, `-h`. Commands can't declare these. — https://laravel.com/go/docs/console#arguments-and-options
- When a command is a pointer to a struct, each run gets a fresh copy (made with reflect), so flag values don't leak between runs. — (src: command.go `fresh`)
- Exit codes: `nil` gives 0. An error gives 1, and the error is printed and reported. A usage error gives 2. `return console.Exit(n)` exits with n and prints nothing. `console.Usagef(...)` prints usage and exits 2. A context cancelled by a signal gives 130. — https://laravel.com/go/docs/console#exit-status (src: command.go, console/console.go)
- The `ctx` carries the app, so `config.From(ctx)`, `db`, `model`, `services.From(ctx)` all work. There is no session or cookies. — https://laravel.com/go/docs/console#introduction
- `laravel.Background(ctx, func(ctx) error)` from a command: the process waits up to `SERVER_SHUTDOWN_TIMEOUT` before it exits. — https://laravel.com/go/docs/console#background-work (src: background.go)
- To run a command from Go code, use `func (a *App) Call(ctx, c *console.Console, args ...string) error`. It needs the `*App`. No ctx-based way to get `*App` from inside a package command was found (UNVERIFIED). — (src: command.go)

### Registering commands (app and packages)
- The app lists commands in `commands/commands.go` as `var All = []laravel.Command{...}`, and `bootstrap/app.go` passes `Commands: commands.All`. — https://laravel.com/go/docs/console#registering-commands
- **Packages register commands with `app.Commands(cmds ...Command)` inside `Register(app *laravel.Registrar) error`.** An app command with the same name replaces the package's. A name or alias that clashes with a Laravel built-in, or that two packages share, stops startup. Names must not contain spaces. — https://laravel.com/go/docs/packages#commands (src: package.go `Registrar.Commands`, command.go `checkCommands`)
- Convention: prefix package commands with the package name (`inspire:list`). `list` groups commands by the prefix before the colon. — https://laravel.com/go/docs/packages#commands
- Package command structs get package state through fields: `app.Commands(&ListQuotes{quotes: q})`. — https://laravel.com/go/docs/packages#commands

### Output, prompts, progress (`*console.Console`)
- Output methods: `Line/Linef`, `NewLine`, `Table(headers []string, rows [][]string)`, `Info/Success/Step/Warn/Error` (each has an `...f` variant), `Note(title, body)`, `Markup("<fg=...;bg=...;options=bold>..</>")`, `console.Escape`, `Paint(tone, text)`, `Verbose/VeryVerbose/Debug`, `c.Verbosity`, `c.Stdout()/c.Stderr()`. Messages go to stderr; Line/Table results go to stdout. — https://laravel.com/go/docs/console#writing-output (src: console/console.go, markup.go)
- Prompts (all take `ctx` and return an error on Ctrl+C): `Ask(ctx, q, opts...) (string, error)`, `Secret`, `Confirm(ctx, q, fallback bool) (bool, error)`, `Choice(ctx, q, []string, opts...)`, `MultiChoice`, `Select[T comparable](ctx, q, []console.Item[T], opts...) (T, error)`, `MultiSelect[T]`. — https://laravel.com/go/docs/console#prompting-for-input, #menus (src: console/prompt.go, menu.go)
- Prompt options: `console.Default(v)`, `Defaults(...)`, `Required()`, `Placeholder(s)`, `Hint(s)`, `Searchable()`, `Validate[T](func(T) error)`, `Suggest(...)`, `SuggestFunc(func(string) []string)`, `Multiline()`. `console.Item[T]{Value, Label, Hint}`. — https://laravel.com/go/docs/console#validating-answers, #suggestions-and-multiline-answers (src: console/prompt.go)
- With `-n`, or when stdin isn't a TTY, each prompt takes its default, and a prompt without a default fails. — https://laravel.com/go/docs/console#running-unattended
- Progress: `c.Progress(total, msg) *Progress` (methods `Advance/Message/Hint/Finish/Cancel/Fail`), `c.Spinner(msg)`, `c.ProgressEach[T](msg, items, func(T, *Progress) error)`, `c.Spin[T](msg, func() (T, error))`, `c.ProgressGroup(msg)`. — https://laravel.com/go/docs/console#showing-progress (src: console/progress.go)
- These primitives are enough for an interactive `admin:install` or `make:admin-resource` wizard (pick a model, pick columns with `MultiSelect`, confirm).

### Code generators (`make:*`)
- Built-in generators: **only `make:command`, `make:job`, `make:migration`**. No `make:model`, `make:policy`, `make:factory`, `make:seeder`, `make:test`, etc. exist in v0.1.1. (A grep of every `Name()` in the module and every docs mention of `make:` turns up only these three.) — https://laravel.com/go/docs/console#writing-commands, https://laravel.com/go/docs/queues#creating-jobs, https://laravel.com/go/docs/migrations#generating-migrations (src: make_command.go, make_job.go, migrate.go)
- How they work. **No stub files and no `embed`ded templates.** Each generator builds Go source inline with `fmt.Sprintf` (`commandStub`, `jobStub`, `migrationStub`), runs it through `go/format.Source`, and writes it with `O_CREATE|O_EXCL` (`createFile`), so it never overwrites. It then edits the `var All = []...{}` composite literal of the registry file (`commands/commands.go`, `jobs/jobs.go`, `database/migrations/migrations.go`) via `go/parser` + AST (`addToAll`/`findAll`), appending the entry before the closing brace. If the file is missing, it creates it from a const template. `make:job pkg.Type` also adds an import (`addImport`), reading the module path from `go.mod`. — (src: make_command.go, make_job.go, migrate.go `addToAll`, `migrationStub`)
- Paths are resolved against `config.App.BasePath` (`APP_BASE_PATH`). Target dirs are hard-coded consts: `commands`, `jobs`, `database/migrations`. — (src: make_command.go `commandsDir`, make_job.go `jobsDir`, migrate.go `migrationsDir`; config/config.go `App.BasePath`)
- `make:migration NAME [--create=t|--table=t]` guesses from the name (`create_posts_table` → `schema.Create(... table.ID(); table.Timestamps())`, `add_x_to_posts_table` → empty `schema.Alter`). The file is named `<UTC timestamp>_<name>.go`, and the function is camelCase of the name. — https://laravel.com/go/docs/migrations#generating-migrations (src: migrate.go)
- **Can packages add `make:` commands? Yes, as ordinary commands.** A package registers e.g. `make:admin-resource` via `app.Commands`. Only exact built-in names are refused, so `make:*` names that don't clash are allowed. (src: command.go `checkCommands`). But every generator helper (`addToAll`, `createFile`, `addImport`, `modulePath`, `commandNames`, the stubs) is **unexported**, so a package must reimplement the "write file + append to `All` list via go/ast" logic itself. (UNVERIFIED that no public generator helper exists elsewhere; none found in the root package's exported funcs.)
- A package generator can get the app root from `config.From(ctx).App.BasePath`. — https://laravel.com/go/docs/console#introduction (src: config/config.go)

### vendor:publish
- `vendor:publish NAMESPACE [VIEW...]` publishes **views only**. It walks the `fs.FS` that a package registered with `app.Views(namespace, files)`, picks `.html` and `.txt` files, and copies them to `resources/views/vendor/<namespace>/...`. Existing files are skipped with a warning. View names use dots for subdirs (`button`, `emails.welcome`). — https://laravel.com/go/docs/packages#views (src: vendor_publish.go)
- **There is no publish mechanism for config, migrations, assets, or frontend (TSX) files.** Apps override package assets by placing files in `public/vendor/<namespace>/`, and views via `resources/views/vendor/<namespace>/`. — https://laravel.com/go/docs/packages#assets, #views (src: package.go `Registrar.Assets/Views`)
- Packages can't use a Laravel-reserved view namespace. Doing so is a startup error. — (src: package.go `Registrar.Views`)
- Implication for an Inertia/React admin: shipping React page components into the app (e.g. `resources/js/pages/admin/...`) or running shadcn would need a package-provided `admin:install`/`admin:publish` command that writes the files itself. Alternatively the package prebuilds its JS with Vite and serves it via `app.Assets` (`/vendor/<ns>/`). The docs show exactly this for "an admin dashboard's scripts": commit `dist`, `//go:embed dist`, Vite `base: '/vendor/dashboard/'`, and fixed output names. — https://laravel.com/go/docs/packages#building-assets-with-vite

### Shelling out (`process` package)
- `process.Run(ctx, program, args...) (*process.Result, error)` (no shell), `process.Shell(ctx, script)` (`sh -c`), `Start/StartShell` for running processes. Builder: `Dir`, `Timeout` (default **60s**; `Timeout(0)` = none), `IdleTimeout`, `Env`, `UnsetEnv`, `WithoutInheritingEnv`, `Input(string)`, `Stdout(w)`, `Stderr(w)`, `Quietly`, `EnsureSuccessful`. — https://laravel.com/go/docs/processes#running-processes, #process-options (src: process/application.go, process/process.go)
- The default working dir is the app base path. `Dir("frontend")` resolves relative paths against it. — https://laravel.com/go/docs/processes#working-directory
- Streaming output into a command: `process.Stdout(c.Stdout()).Stderr(c.Stderr()).Timeout(10*time.Minute).EnsureSuccessful().Run(ctx, "npm", "run", "build")`. So **`npx shadcn@latest add ...` from a package command is feasible**. — https://laravel.com/go/docs/processes#process-output
- Stdin is empty unless `Input` is set, and no TTY passthrough option was found. Interactive CLIs (shadcn prompts) must be run non-interactively (e.g. `--yes`/`--overwrite` flags) or given scripted `Input`. (UNVERIFIED: no TTY API found in process/*.go.)
- Errors: `*process.StartError` (`errors.Is(err, exec.ErrNotFound)` when npx is missing), `*process.ExitError`, `*process.TimeoutError`. — https://laravel.com/go/docs/processes#failed-processes
- Fake in tests: `processtest.New(client)`, `.Respond(pattern, answer)`, `.PreventStrayProcesses()`, `AssertRan`, `AssertRanTimes`, `AssertNotRan`, `AssertRanInOrder`, `AssertRanWhere`, `AssertNothingRan`. — https://laravel.com/go/docs/processes#testing (src: processtest/*.go)

## Queues and jobs (Q11)
- Job = struct with `Handle(ctx context.Context) error`. Exported fields are serialized as JSON. Each job type must be registered (`Options.Jobs` / `jobs.All` for apps; **`app.Jobs(...)` for packages**), or dispatching returns an error. — https://laravel.com/go/docs/queues#creating-jobs, https://laravel.com/go/docs/packages#commands (src: package.go `Registrar.Jobs`)
- Model fields tagged `queue:"model"` (also `*Model` and `[]Model`, plus `queue:"model,connection=x"`) store only IDs and are re-read before `Handle`. A missing row deletes the job unless `FailWhenMissingModels`. — https://laravel.com/go/docs/queues#models-in-jobs
- The job name defaults to `pkgpath.Type`. Use `JobName() string` to get a stable name (important for package jobs). — https://laravel.com/go/docs/queues#job-names
- A job has **no logged-in user**. Pass the user as a model field and use `auth.WithUser` if code checks abilities. — https://laravel.com/go/docs/queues#services-in-jobs
- Dispatch: `queue.Dispatch(ctx, job) (queue.JobID, error)`, `queue.OnConnection(..).OnQueue(..).Delay(d)/DelayUntil(t).Dispatch(...)`, `queue.DispatchSync`, `queue.Bulk(ctx, jobs)`. Dispatch inside `db.Transaction` waits for the commit. — https://laravel.com/go/docs/queues#dispatching-jobs, #jobs-and-database-transactions
- Options via `JobOptions() queue.Options{Queue, Tries, Backoff, Timeout (default 60s), RetryFor, MaxErrors, DebounceFor, MaxWait, FailWhenMissingModels}`. — https://laravel.com/go/docs/queues#job-options
- Inside a job: `queue.AttemptOf(ctx)` gives `Number()`, `ID()`, `Name()`, `Connection()`, `Queue()`, `PrependToChain`, `AppendToChain`, `AddToBatch`, `CancelBatch`. A job can return `queue.Release(d)`, `queue.Delete()`, or `queue.Fail(err)`. An optional `Failed(ctx, err) error` method runs on permanent failure. — https://laravel.com/go/docs/queues#inside-a-job, #handling-failures
- Middleware: `queue.Middleware` = `func(ctx, next func(ctx) error) error`, assigned per job (see the docs section). — https://laravel.com/go/docs/queues#job-middleware
- Chains: `queue.NewChain(jobs...).Then(...).Catch(cb).Dispatch(ctx)`. Callbacks are structs with `Catch(ctx, err) error` and are also registered in jobs. — https://laravel.com/go/docs/queues#job-chains
- **Batches (the import/export fit):** `queue.NewBatch(jobs...).Name("Import CSV").Then(cb).Catch(cb).Finally(cb).AllowFailures().OnQueue(..).Dispatch(ctx) (queue.BatchID, error)`. Callback methods are `Then(ctx) error`, `Catch(ctx, err) error`, `Finally(ctx) error`, each optionally taking `*queue.Batch` after `ctx`. A batch may hold chains, and a chain may hold batches. — https://laravel.com/go/docs/queues#job-batches, #batch-callbacks
- A job can grow its own batch with `queue.AttemptOf(ctx).AddToBatch(...)` (the "SplitImport" pattern). Cancel with `attempt.CancelBatch()` or `queue.CancelBatch(ctx, id)`. — https://laravel.com/go/docs/queues#adding-jobs-and-cancelling-batches
- **Progress:** `queue.FindBatch(ctx, queue.BatchID) (*queue.Batch, bool, error)`. `Batch{ID, Name, TotalJobs, PendingJobs, FailedJobs, CreatedAt, CancelledAt, FinishedAt}` plus `ProcessedJobs()`, `Progress()` (0–100), `Finished()`, `Cancelled()`. JSON encoding adds `processed_jobs` and `progress`, so you can poll it with `web.JSON(batch)`. — https://laravel.com/go/docs/queues#inspecting-batches (src: queue/batch.go)
- Progress is **batch-level only** (jobs done / total). No per-job percentage API and no owner/user column on `job_batches`, so an admin "exports" table linking user → batch ID → file path must be the package's own table. (UNVERIFIED that no per-job progress API exists; none in queue/batch.go.)
- Tables: `queue.CreateTables(ctx)` creates `jobs`, `failed_jobs`, `job_batches`, `job_batch_jobs`. The starter app's `0001_01_01_000002_create_jobs_table` migration calls it. Batch records always live on the default DB. — https://laravel.com/go/docs/queues#the-jobs-table, #the-batches-tables
- Commands: `queue:work`, `queue:retry`, `queue:retry-batch`, `queue:prune-batches [--hours --unfinished --cancelled]`, `queue:failed`, `queue:forget`, `queue:flush`, `queue:clear`, `queue:restart`. — https://laravel.com/go/docs/queues#pruning-batches, #failed-jobs (src: queue_commands.go)
- Drivers: `database` (the default when a DB exists), `redis`, `sqs`, `cloud`, `sync`, `discard`. Tests force `sync`. — https://laravel.com/go/docs/queues#drivers, #testing
- Workflows are the alternative for long multi-step processes (see below).

## Testing (Q12)

### Building the client
- `laraveltest.New(t testing.TB, options laravel.Options, with ...laraveltest.Option) *laraveltest.Client`. It builds a fresh app per call, so tests can run under `t.Parallel()`. It reads `.env.testing` (else `.env`), forces `APP_ENV=testing`, fills in-memory fallbacks and an `APP_KEY`, and logs to `t.Output()`. — https://laravel.com/go/docs/testing#configuring-your-tests (src: laraveltest/laraveltest.go)
- Starter `tests/tests.go` (verbatim keys): `laraveltest.Env(map[string]string{"APP_ENV":"testing","APP_DEBUG":"true","BCRYPT_ROUNDS":"4","BROADCAST_CONNECTION":"discard","CACHE_STORE":"memory","FEATURE_STORE":"memory","INERTIA_SSR":"false","MAIL_MAILER":"log","OTEL_SDK_DISABLED":"true","QUEUE_CONNECTION":"sync","SEARCH_ENGINE":"database","SESSION_DRIVER":"memory","SMS_SENDER":"log","WORKFLOW_STORE":"memory"})`, `laraveltest.RefreshDatabase`, then `laraveltest.New(t, bootstrap.Options(), with...)`. (The starter repo adds `SEARCH_ENGINE`, which the docs snippet lacks.) — starter app tests/tests.go (gh laravel/go@0.x); https://laravel.com/go/docs/testing#writing-tests
- Options: `Env(map)`, `RefreshDatabase` (a value, not a func), `SeedOnce(names...)`, `FakeDisk(names...)`, `Queue(name)`, `Lottery(results)`, `OptionFunc(func(t, *laravel.Options))`. `laraveltest.Config()` returns a test config for calling `laravel.New` yourself. — https://laravel.com/go/docs/testing, https://laravel.com/go/docs/packages#testing-packages (src: laraveltest/laraveltest.go, database.go, storage.go)
- **Package testing pattern:** a `newApp(t, with...)` helper that calls `laraveltest.New(t, laravel.Options{Drivers: []db.Driver{sqlite.Driver}, Packages: []laravel.Package{pkg.New()}, Routes: ...}, append([]Option{Env({"DATABASE_URL":"sqlite::memory:"}), RefreshDatabase}, with...)...)`. Package migrations are applied, because `RefreshDatabase` calls `laravel.Migrations(options)`, which merges package and app migrations. — https://laravel.com/go/docs/packages#testing-packages (src: laravel.go `Migrations`)

### Requests (embedded `*webtest.Client`)
- `Get, Head, Delete(path)`, `Post/Put/Patch(path, url.Values)` (form posts), `GetJSON`, `PostJSON/PutJSON/PatchJSON(path, any)`, `DeleteJSON(path, body...)`, `PostBody/PutBody/PatchBody(path, contentType, []byte)`, `Upload(path, url.Values, ...webtest.File)`, `Do(*http.Request)`. All return `*webtest.Response`. — https://laravel.com/go/docs/testing#making-requests (src: webtest/webtest.go)
- Client modifiers (each returns a client sharing the cookie jar): `WithHeader(k, v)`, `WithToken(tok)`, `WithIP`, `WithCookie`, `WithSession(map)`, `From(referer)`, `WithoutRedirects()`, `WithContext(func)`, `NewBrowser()` (new jar). Redirects are followed by default. Requests carry `Sec-Fetch-Site: same-origin`, which passes CSRF. — https://laravel.com/go/docs/testing#customizing-request-headers, #cookies-and-sessions, #following-redirects
- **`ActingAs[U any](user *U) *Client`** is generic over any user type (it wraps `auth.WithUser(ctx, user)`), so it works for an admin model as well as `models.User`. `client.ActingAs(&u).Context()` carries the user for direct calls. — https://laravel.com/go/docs/testing#acting-as-a-user (src: laraveltest/auth.go)
- Auth assertions: `AssertAuthenticated()`, `AssertAuthenticatedAs[U](&user)`, `AssertGuest()`. They read the session, so a request made with `ActingAs` counts as a guest's unless the handler logged in. — https://laravel.com/go/docs/testing#acting-as-a-user (src: webtest/auth.go)
- URL helpers: `client.Route(name, params...)`, `SignedRoute`, `TemporarySignedRoute`. — https://laravel.com/go/docs/testing#named-routes (src: laraveltest/urls.go)
- `FakeSocial(provider, *social.Profile)` and `FakeSocialDenied(provider)`. — (src: laraveltest/auth.go)

### Response assertions
- Status: `AssertStatus`, `AssertOK`, `AssertCreated`, `AssertNoContent`, `AssertForbidden`, `AssertNotFound`, `AssertUnprocessable`, ... (the full list is in the docs table). Redirects: `AssertRedirect`, `AssertRedirectContains`, `AssertRedirectToRoute`, `AssertRedirectBack`, `AssertRedirectBackWithErrors(fields...)`, `AssertRedirectBackWithoutErrors`. — https://laravel.com/go/docs/testing#status-assertions, #redirect-assertions
- Validation: `AssertInvalid(fields...)`, `AssertValid(fields...)`, `AssertInvalidMessage(field, text)`, plus `...In(bag, ...)`. They read either the 422 JSON or the session errors. — https://laravel.com/go/docs/testing#validation-assertions
- Session: `AssertSessionHas`, `AssertSessionMissing`, `AssertSessionPresent`, `AssertSessionWhere[T]`, `AssertSessionHasInput`, `AssertSessionMissingInput`. Cookies: `AssertCookie`, `AssertCookieExpired`, `AssertCookiePresent`, `AssertCookieMissing`. — https://laravel.com/go/docs/testing#cookies-and-sessions
- Content/headers/errors: `AssertSee`, `AssertDontSee`, `AssertSeeInOrder`, `AssertSeeHTML`, `AssertHeader*`, `AssertDownload`, `AssertError(target)`, `AssertErrorWhere[E]`, `AssertReported`, `AssertNotReported`, `AssertNothingReported`. Fields `Status`, `Header`, `Body`, `Request`, and `res.JSON[T]()`. — https://laravel.com/go/docs/testing#inspecting-responses-directly, #testing-errors (src: webtest/response.go)
- JSON: `AssertJSON(partial)`, `AssertExactJSON`, `AssertSimilarJSON`, `AssertJSONPath`, `AssertJSONPathWhere`, `AssertJSONMissingPath`, `AssertJSONCount`, `AssertJSONFragment`, `AssertJSONMissing`, `AssertJSONStructure`, `AssertExactJSONStructure`, `AssertJSONMatches(func(*webtest.JSON))`. The fluent `*webtest.JSON` has `Has/HasAny/Missing/Equals/Where/Contains/Count/CountBetween/Scope/First/Each/Etc`. — https://laravel.com/go/docs/testing#testing-json-apis, #fluent-json-assertions

### Inertia assertions
- `AssertInertia(component)`, `AssertProp(path, want)` (compares after JSON encoding), `AssertPropMissing`, `AssertDeferred(props...)`, `AssertDeferredIn(group, props...)`, `AssertFlash`, `AssertFlashMissing`, `AssertInertiaMatches(func(*webtest.JSON))`, `Prop[T](path)`, `Flash[T](path)`, `AssertTitle`, `AssertMeta`. — https://laravel.com/go/docs/inertia#testing-pages (src: webtest/inertia.go)
- Partial reloads: `ReloadOnly(props...)` sends `X-Inertia: true`, `X-Inertia-Version`, `X-Inertia-Partial-Component`, and `X-Inertia-Partial-Data`. `ReloadExcept` sends `X-Inertia-Partial-Except`. `Reload()`, `LoadDeferredProps()`, `LoadDeferredGroups(groups...)`. — https://laravel.com/go/docs/inertia#testing-partial-reloads (src: webtest/inertia.go `reload`)
- **Gotcha for package-shipped pages:** when `<BasePath>/resources/js/pages` exists, `AssertInertia` also requires a file `<component>.{tsx,jsx,ts,js,vue,svelte}` there and fails otherwise. Admin pages that live in the package (not copied into the app) would fail `AssertInertia` in app-level tests. In package tests whose BasePath has no `resources/js/pages`, the check is skipped. — (src: webtest/inertia.go `AssertInertia`)
- An initial `Get` without `X-Inertia` parses the page JSON from the HTML. Form posts via `client.Post` are plain form submissions (no `X-Inertia` header). To mimic Inertia's XHR form submits, a helper would need `WithHeader("X-Inertia","true")` + `PostJSON`. (UNVERIFIED how the inertia middleware treats such test requests; read https://laravel.com/go/docs/inertia#forms.)
- The starter's welcome test: `client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)`. — starter app tests/feature/welcome_test.go

### Database in tests
- `RefreshDatabase` gives each test package a numbered DB copy (`<db>_test_N`) on Postgres/MySQL, or a fresh in-memory DB on SQLite. It is rebuilt from migrations (or a schema dump) when code changes. Each client runs in a never-committed transaction, so app transactions become savepoints. IDs aren't reset. Don't create tables in tests. — https://laravel.com/go/docs/testing#refreshing-the-database (src: laraveltest/database.go)
- Seeding: `client.Seed(names...)` runs inside the test transaction. `laraveltest.SeedOnce(names...)` runs once per copy and commits. — https://laravel.com/go/docs/testing#seeding-the-database
- Assertions: `AssertDatabaseHas(table, db.Values)`, `AssertDatabaseMissing`, `AssertDatabaseCount(table, n)`, `AssertDatabaseEmpty`, `AssertModelExists[M](&m)`, `AssertModelMissing[M](&m)`, `OnConnection(name)`. A `nil` value matches NULL. — https://laravel.com/go/docs/testing#database-assertions (src: laraveltest/database.go, factory.go)
- Factories on the client: `Create[M](f *factory.Factory[M], states ...func(*M)) M`, `CreateMany[M](n, f, ...)`, `InsertMany[M](n, f, ...)`, `Make[M](f, ...)`, `Faker()`. — https://laravel.com/go/docs/factories#creating-models-with-factories (src: laraveltest/factory.go)
- `client.Context()` carries the app, the transaction, and the faker. Always pass it, never `t.Context()` (that panics). — https://laravel.com/go/docs/testing#calling-your-code-directly
- Other helpers: time travel with `Travel(d)`, `TravelTo(t)`, `Now()`, `Freeze()`, `FreezeSecond()`, `TravelBack()`; `Tick(name)`; `Disk(name).AssertExists/AssertMissing/AssertContents`; `Attempt(job, ...queuetest.AttemptOption) *queuetest.Result`; `Command(line, ...CommandOption) *CommandResult`; `CommandArgs`. — https://laravel.com/go/docs/testing#time-travel (src: laraveltest/*.go)
- Console tests: `client.Command("x --flag", laraveltest.Answer(question, answer), laraveltest.Signal(os.Interrupt))`, then `AssertSuccessful/AssertFailed/AssertExitCode/AssertOutputContains/AssertErrorOutputContains/AssertOutputMissing/AssertErrorOutputMissing/AssertNoOutput`. Commands do real work: generators write files under BasePath. — https://laravel.com/go/docs/console#testing-commands (src: laraveltest/command.go)

### Fakes (installed on the client, one per kind)
- `queuetest.New(client, queuetest.Only(...)/Except(...))`: `AssertPushed[T](match...)`, `AssertPushedTimes[T]`, `AssertNotPushed[T]`, `AssertNothingPushed`, `Pushed[T]()`, `AssertChained[T](next...)`, `AssertPushedWithoutChain[T]`, `Batches()`, `AssertBatched(func(queue.Batched) bool)`, `AssertBatchCount`, `AssertNothingBatched`. `queuetest.Job[T]{Job, ID, Connection, Queue, Delay, Chain}`. Attempt results: `AssertSucceeded/Released/ReleasedAfter/Deleted/Failed/FailedWith/Chained/BatchCancelled`, fields `Chained` and `AddedToBatch`. Options `queuetest.Number(n)` and `InBatch()`. — https://laravel.com/go/docs/queues#faking-the-queue, #testing-a-job, #testing-batches (src: queuetest/*.go)
- `notificationtest.New(client)`: `AssertSent[T]`, `AssertSentTo[T](notifiable, match...)`, `AssertNotSentTo[T]`, `AssertSentTimes[T]`, `AssertNotSent[T]`, `AssertNothingSent`, `Sent[T]()`. `Sent[T].Message[M]()` and `.Mailable[M]()` read the rendered message. — https://laravel.com/go/docs/notifications#testing (src: notificationtest/*.go)
- `mailtest.New(client)`: `AssertSent[M]`, `AssertSentTimes[M]`, `AssertNotSent[M]`, `AssertQueued[M]`, `AssertQueuedTimes[M]`, `AssertNothingSent`, `Sent[M]()`, `Queued[M]()`. — https://laravel.com/go/docs/mail#testing (src: mailtest/*.go)
- `eventtest.New(client, Only/Except)`: `AssertDispatched[E]`, `AssertDispatchedTimes[E]`, `AssertNotDispatched[E]`, `AssertNothingDispatched`, `Dispatched[E]()`. — https://laravel.com/go/docs/events#testing-events (src: eventtest/*.go)
- `broadcasttest.New(client)`: `AssertBroadcasted[E]`, `AssertBroadcastedTimes[E]`, `AssertNotBroadcasted[E]`, `AssertNothingBroadcasted`, `Broadcasts()`, `Named(name)`. — https://laravel.com/go/docs/broadcasting#testing (src: broadcasttest/*.go)
- Others: `httpclienttest`, `processtest`, `slacktest`, `smstest`, `feature.Fake(ctx, flag, v)`, `laraveltest.FakeDisk`. Fakes take `interface{ Context() context.Context }`, so a package's own fake or helper can accept the same shape. — https://laravel.com/go/docs/testing#fakes

### What an admin package should add (design notes, not framework facts)
- There are no framework helpers for "fill form and submit", "call table action", "assert table rows/columns", or "assert notification in DB". These would be package-level wrappers over `*laraveltest.Client` (e.g. `admintest.Resource(client, "posts").List().AssertRows(...)`) built on `Get` + `AssertInertia` + `Prop[T]` + `PostJSON/Post` + `AssertInvalid`. Watch the `AssertInertia` page-file check above.
- The starter skill tells contributors to cover, per endpoint: unauthenticated, unauthorized/cross-tenant (403/404), invalid input, and the happy path (response plus DB state plus side effects). — starter app .agents/skills/testing-laravel-go-apps/SKILL.md

## Migrations, seeding, factories (Q13)
- A migration is `db.Migration{Name string; Run func(ctx) error; NoTransaction bool}`. Each runs in a transaction with its `migrations` row, except MySQL/MariaDB DDL, which auto-commits. **Forward only: no `down`, no rollback command.** — https://laravel.com/go/docs/migrations#migration-structure, #changing-a-migration-that-has-run (src: db/migrate.go)
- The app registers migrations with `Options.Migrations = migrations.All`. **Packages call `app.Migrations(migrations.All...)` in `Register`.** — https://laravel.com/go/docs/migrations#package-migrations, https://laravel.com/go/docs/packages#migrations (src: package.go `Registrar.Migrations`)
- **Ordering:** package and app migrations are merged and run **in name order** (lexical), whatever the slice order. Duplicate names stop `migrate`. Name package migrations with a creation timestamp (`2026_11_11_090000_create_invoices_table`) so they run after the tables they depend on (e.g. `users`). The starter's base migrations use `0001_01_01_00000N_...`. — https://laravel.com/go/docs/migrations#registering-migrations, https://laravel.com/go/docs/packages#migrations
- Commands: `migrate [--force --database --seed --seeder --schema-path --schema-only]`, `migrate:fresh`, `migrate:status` (shows `pending, out of order` and `ran, not registered`), `schema:dump [--prune --path --database --without-migration-data]`. The `migrate` lock makes concurrent runs safe. — https://laravel.com/go/docs/migrations#running-migrations (src: migrate.go)
- Framework table helpers that can be used as `Run` directly: `cache.CreateTables`, `feature.CreateTable`, `queue.CreateTables`, `session.CreateTable`, `workflow.CreateTables`. **There is no notifications-table helper.** (See notifications notes from fork B.) — https://laravel.com/go/docs/migrations#framework-tables (src: grep `func CreateTable` → cache/, feature/, queue/, session/, workflow/)
- Starter app migrations: `0001_01_01_000000_create_users_table` (users with `id`, `name`, `email` unique, `email_verified_at`, `password`, `remember_token`, timestamps; it also calls `session.CreateTable`), `..._000001_create_cache_table`, `..._000002_create_jobs_table`. — starter app database/migrations/*.go
- Cross-DB package migrations: use the schema builder; for raw SQL switch on `db.From(ctx).Dialect()` (`db.Postgres`, `db.SQLite`, `db.MySQL`, `db.MariaDB`). — https://laravel.com/go/docs/migrations#supporting-several-databases
- Blueprint highlights: `ID()`, `ForeignID("user_id").Constrained().CascadeOnDelete()`, `String`, `Text`, `JSON/JSONB`, `Timestamp`, `Timestamps()`, `SoftDeletes()`, `Morphs/UUIDMorphs/ULIDMorphs` (+Nullable), `UUID/ULID`, `Enum`, `Index(...)`, `Unique(...)`, `FullText(...)`. — https://laravel.com/go/docs/schema#column-types
- **Runtime schema introspection** (useful for column inference): `schema.HasTable`, `HasColumn(s)`, `Tables`, `Columns(ctx, table) ([]db.ColumnInfo, error)` with `ColumnInfo{Name, Type (DB-specific string), Nullable, Default *string, AutoIncrement, Comment}`, `Indexes` (`IndexInfo{Name, Columns, Unique, Primary...}`), `ForeignKeys`, `Types` (Postgres enums). Types are reported raw per dialect. — https://laravel.com/go/docs/schema#inspecting-the-schema (src: schema/schema.go, db/schema_inspect.go)
- Seeders: `laravel.Seeder{Name string; WithoutEvents bool; Run func(ctx) error}`. The app passes `Options.Seeders`. **Packages use `app.Seeders(...)`, and these run before the app's seeders.** An app seeder with the same name replaces the package's. Use the package-prefix convention (`billing:plans`). One transaction per `db:seed` run. `laravel.CallSeeder(ctx, name)` runs another seeder at most once per run. — https://laravel.com/go/docs/seeding, https://laravel.com/go/docs/packages#seeders (src: seed.go, package.go)
- Rows the app needs before serving (e.g. default roles) belong in a migration. Seeders are for dev/demo data. — https://laravel.com/go/docs/seeding#seeders-you-can-run-again
- Factories: `factory.New(func(fake *factory.Faker) M) *factory.Factory[M]`, with `.State(fns...)`, `.Sequence(func(fake, *M, i))`, `.For(rel, modelOrFactory)`, `.Has(rel, n, f)`, `.HasOne`, `.HasWith`, `.Attach`, `.AttachWith`, `.Recycle(models...)`, `.AfterCreating(func(ctx, *M) error)`. Context methods `Create(ctx, overrides...)`, `CreateMany(ctx, n)`, `InsertMany(ctx, n)`. Relation names are snake_case field names. Factories go through `model.Create`, so hooks and events run. — https://laravel.com/go/docs/factories (src: factory/*.go)
- No factory registry: factories are package variables, so a generic admin test helper can't look up "the factory for M". The app or package must pass `*factory.Factory[M]` explicitly. — https://laravel.com/go/docs/factories#introduction ("You don't register factories or states anywhere")

## Package registrar summary (for the planner)
- `Register(app *laravel.Registrar) error` methods: `Env`, `Config`, `Services`, `Web`, `API`, `Bare`, `Channels`, `Middleware`, `Views`, `ViewFuncs`, `Assets`, `Migrations`, `Seeders`, `Commands`, `Jobs`, `Workflows`, `Schedule`, `Listeners`, `Ticks`, `Features`, `Errors`, `LogHandler`, `CacheStore`, `SessionStore`, `FeatureStore`, `WorkflowStore`, `Mailer`, `QueueConnection`, `NotificationChannels`, `SlackActions`, `SearchEngine`, `SocialProvider`. — https://laravel.com/go/docs/packages#what-a-package-can-add (src: package.go, workflows.go)
- `Register` may be called more than once on the same value, so it must be idempotent (assign state, don't append). — https://laravel.com/go/docs/packages#checks-at-startup
- Packages register in list order. The app's own options always apply after every package (it can remove package middleware, override commands, and replace seeders). — https://laravel.com/go/docs/packages#listing-the-package
- Package services: `app.Services(v)` + `laravel.ServicesOf[*T](ctx)`. Two services of the same type stop startup. — https://laravel.com/go/docs/packages#services
- **No Registrar method for Inertia pages, shared Inertia props, or frontend source**. Nothing in the docs covers a package shipping Inertia page components. (UNVERIFIED; inertia.md/vite.md have no package section.)

## Brief: cache, workflows, mail, tasks
- Cache: `CACHE_STORE` = `memory` (default when unset), `database` (the starter default; `cache.CreateTables`), `redis`, `failover`, `discard`. API: `cache.Remember(ctx, key, ttl, func(ctx) (T, error))`, `Has`, `Forget`, `Flush`, counters, atomic locks. Packages can add stores with `app.CacheStore`. No cache-tags API found. — https://laravel.com/go/docs/cache#configuration, #using-the-cache, #atomic-locks
- Workflows: durable multi-step runs. A type with `Handle(run *workflow.Run) error` and steps `run.Do`, `run.Step`, `run.Sleep`, waits/resumes (webhook URLs, inboxes). `workflow.Start(ctx, wf)` returns a run ID. `workflow.Find(ctx, id)` returns a `RunInfo` that serializes to JSON (Status, Steps, Output, Error, Attributes), and there is `workflow.Cancel`. Tables come from `workflow.CreateTables`. Packages register with `app.Workflows`. A possible fit for long imports/exports with progress per step. — https://laravel.com/go/docs/workflows#starting-runs, #inspecting-and-cancelling-runs (src: workflows.go)
- Mail: a mailable is a type with `Build() mail.Message{Subject, View, Data, To, CC, ...}`. Views are `html/template` (`resources/views/mails/...`), and a plain-text version is generated automatically. Send with `mail.To(...).Send/Queue(ctx, m)`. Transports: Resend, SES, log, or a custom `app.Mailer`. — https://laravel.com/go/docs/mail#writing-mailables, #sending-mail
- Tasks: `task.Run(ctx, fns...)` runs functions concurrently (handy for dashboard widgets/stats queries). There are also timeouts and background tasks. Ticks: `laravel.Tick{Name, Every, Immediately, Jitter, RunOnShutdown, When, Run}` run in serve/workers, and packages add them with `app.Ticks`. — https://laravel.com/go/docs/tasks#running-work-concurrently, #ticks


## Extra checks done during the merge
- A handler panic, such as one from an unknown column in `model.Builder`, is recovered and rendered as an error response (500) by `web.Handler.Respond`. The code comment reads: "Any [Fail] response or panic is rendered as an error response and reported when it is a server error." Validating up front is still better than returning 500s for bad sort params. (src: web/web.go:72-79)
- Route name prefixes exist: `route.Prefix("/admin").Name("admin.")` registers names such as `admin.users.index`. — https://laravel.com/go/docs/routing#route-name-prefixes (src: routing/router.go:256)
- `auth.Authenticate{}` is an empty struct that always redirects to the route named exactly `login`, and the target can't be configured (src: auth/middleware.go:17-22). An admin package with its own login page at `admin.login` needs its own "authenticate" middleware built on `auth.Check(r)`, or has to rely on the app's `login` route. (Inference)
- `Options.Morphs` and `Options.Searchable` are fields on `laravel.Options` only. No `Registrar` method touches them, so a package cannot add morph types or searchable models. The app has to list them. (src: laravel.go:224-233; package.go, where no matching Registrar method exists)
- Multi-tenancy: no tenancy helpers exist anywhere in the docs or source. The only "tenant" mentions are examples of log context values (`log.With(r, "tenant", ...)`) and HTTP client headers. — https://laravel.com/go/docs/context , https://laravel.com/go/docs/logging#adding-context. The building blocks are a middleware, `db.Connection`/`db.Open` for a database per tenant, Builder scopes for row-level tenancy, and route `Domain(...)` for subdomains (src: routing/router.go `Domain`).
- `db` row scanning: `scansWhole` treats any non-struct destination as a single column (src: db/scan.go:175), and scan.go has no map destination support. `db.Table(...).Get[map[string]any]` is therefore most likely NOT SUPPORTED. Use a struct, or `db.From(ctx).QueryContext` with `database/sql` for dynamic column sets (UNVERIFIED by running).

## Missing for an admin framework (Q14)
- **MFA / 2FA**: NOT SUPPORTED. Build it on `auth.Validate` + session pending state + `auth.Login`, `crypt.Encrypted[T]` for secrets and recovery codes, `rate` for throttling, and a third-party TOTP library. — https://laravel.com/go/docs/authentication#handling-a-failed-login-yourself
- **Separate admin user model / guard**: NOT SUPPORTED, because there is one `auth.Session[U]` with fixed session keys. The panel should be generic over the app's `U` and gated by an ability.
- **Database notifications** (table, read/unread, listing): NOT SUPPORTED. Build them with `notification.NewChannel` + a package migration + `broadcast.Send` + Inertia `Live` props.
- **Soft deletes in the ORM**: NOT SUPPORTED. Only the `SoftDeletes()` column helper exists.
- **Mass assignment / fill-from-map on create**: NOT SUPPORTED. Use reflection with `db.Fields`. `model.Update` takes `db.Values`.
- **Relationship/field metadata API**: NOT SUPPORTED. Parse `model:`/`db:` tags yourself. `db.Fields`, `db.ColumnName`, `db.TableName`, `model.KeyField` and `schema.Columns` help.
- **Global scopes, global model events, enum metadata**: NOT SUPPORTED.
- **Relation counts without model changes**: NOT SUPPORTED, because `WithCount` needs declared fields.
- **Package-shipped Inertia pages / publishing TSX or config or migrations**: NOT SUPPORTED by `vendor:publish`, and there is no Registrar hook. The documented route is a prebuilt Vite bundle served with `app.Assets`. Otherwise, a package `admin:install` command writes files itself.
- **Generators**: only `make:command`, `make:job` and `make:migration` exist, and their helpers are unexported.
- **Route-level `can` middleware, Gate registry, before-hook, impersonation, password-confirm middleware**: NOT SUPPORTED.
- **Multi-tenancy helpers**: NOT SUPPORTED (see above).
- **Per-job progress, batch ownership**: NOT SUPPORTED. Use a package exports/imports table.
- **Rollback migrations**: NOT SUPPORTED (forward-only).

## Gaps and UNVERIFIED items
Data layer
- UNVERIFIED: how `model.Update` handles an unknown column key when the model has no `Updating` hook (whether it panics or fails at the DB). (src hint: model/write.go:421)
- UNVERIFIED: whether `db.Table(...).Get[map[string]any]` works. Source reading suggests it does not (see above).
- A qualified `other_table.col` name passes model column validation unchecked (src: model/model.go:404-418). Treat this as a security note, not a gap.
- `WhereHas[R]`/`WithQuery[R]`/`WithCountQuery[R]` need R at compile time. A generic `Resource[T]` can only use the string-only forms unless the resource definition supplies typed callbacks.
- The module requires `go 1.27` (generic methods), and the admin package must target the same Go version. (src: go.mod)

Auth / authorization / notifications
- The multi-guard collision (fixed `_auth.web.id` / `remember_web` keys) comes from reading the source and was not tested at runtime. UNVERIFIED.
- UNVERIFIED: the feasibility of a hand-rolled second guard via `auth.Via`. `Attempt`/`Login` are tied to the session guard.
- How an admin login route coexists with the app's `login` route: `auth.Authenticate` hard-codes `login` (verified), but the overall design choice remains open.
- Notification `Messages(notifiable)` receives no ctx, so a database-notification channel's message must carry all its data.
- Private channels return 403 unless `BROADCAST_CONNECTION=reverb`. Live features need Reverb plus a queue worker.

Console / packages / testing
- UNVERIFIED: no exported generator helpers anywhere (none found in the root package).
- UNVERIFIED: no way to obtain `*laravel.App` from a ctx inside a package command to `Call` another command such as `migrate`. The fallback is to shell out to `os.Args[0]`.
- UNVERIFIED: `process` has no TTY passthrough, so interactive `npx shadcn` prompts need `--yes`-style flags.
- `AssertInertia` requires `resources/js/pages/<component>.{tsx,...}` to exist whenever that directory exists in the app (src: webtest/inertia.go). This affects package pages that are not copied into the app.
- UNVERIFIED: how `client.Post` vs an Inertia-style XHR (`X-Inertia: true` + JSON) interacts with the Inertia middleware's redirect/validation handling in tests.
- No factory registry exists, so generic test helpers must be handed the `*factory.Factory[M]`.
- There is no documented Registrar method for Inertia shared props from a package. A package could use `app.Middleware` to wrap or replace the Inertia middleware. UNVERIFIED how that composes with the app's own `inertia.Middleware{Share: ...}`.
