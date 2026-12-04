# ADR-011: One Inertia page component and the panel's URL scheme

- **Status:** Accepted (planning)
- **Related:** ADR-001, ADR-003, `subsystems/panels.md`, `subsystems/resources-and-pages.md`

## Context

The host app's Inertia setup is fixed by Laravel for Go and the starter kit:

- The app's root view mounts the Inertia app, and `resources/js/app.tsx` resolves page names to `resources/js/pages/<Name>.tsx` through `@inertiajs/vite`, which offers a single pages directory option. Anything else needs a custom `resolve` (research/inertia-client.md §2).
- `AssertInertia` in tests fails if `resources/js/pages/<component>.tsx` is missing while that directory exists (src: webtest/inertia.go).
- The app installs exactly one `inertia.Middleware` with one asset `Version`, and a version mismatch answers 409 before any handler runs (src: inertia/inertia.go `Handle`).
- Packages add routes with `app.Web(func(r *routing.Router, cfg *config.Config))`, which runs inside the app's web stack with sessions, CSRF and Inertia. Groups take `Prefix`, `Name`, `Domain` and `Middleware` (https://laravel.com/go/docs/packages#routes; https://laravel.com/go/docs/routing#route-groups).

Two questions: which Inertia component names does the panel render, and what URLs does it own?

## Options

### A. One generic component, `tungsten/Page`, for every panel page (chosen)

Every panel response is `inertia.Render(r, "tungsten/Page", props)`. The `page.kind` and `page.body` props (ADR-001) decide what renders.

- **For:** one file to install, and React keeps the shell mounted across admin visits because the component type never changes. `AssertInertia(t, "tungsten/Page")` works.
- **Against:** Inertia devtools and logs show the same component name everywhere, which is mitigated by `page.kind` and the route name in props. A developer's custom page also renders through `tungsten/Page`, unless they choose option B per page.

### B. One component per page kind (`admin/List`, `admin/Edit`, `admin/Dashboard`, …)

- **For:** readable component names, and code splitting per kind.
- **Against:** about eight files to install and upgrade, the shell remounts between kinds unless each uses a persistent layout, and the dispatch logic is duplicated.

### C. A custom resolver in the host that maps `admin::*` into `node_modules`

- **Against:** it requires editing the host's `app.tsx` resolver, `AssertInertia` cannot see the files, and it relies on globs into `node_modules` (UNVERIFIED).

## Decision

**A.** Custom pages written by the developer in React (the escape hatch) are ordinary Inertia pages in `resources/js/pages/...`. They wrap themselves in the panel shell with `<AdminLayout>` from the registry, and the Go side renders them with `tungsten.Render(r, "billing/Overview", props)`. That helper adds the shared `tungsten.*` props and the navigation, so the sidebar matches.

### URL scheme

A panel registered as `panel.New[U]("admin").Path("/admin")` owns these routes, all named under `<panelID>.`:

| URL | Route name | Page kind |
|---|---|---|
| `GET /admin` | `admin.dashboard` | `dashboard` |
| `GET /admin/login`, `POST /admin/login`, `POST /admin/logout` | `admin.login`, `admin.login.store`, `admin.logout` | `auth.login` |
| `GET /admin/password/forgot`, `POST …`, `GET /admin/password/reset/{token}`, `POST …` | `admin.password.*` | `auth.password-request`, `auth.password-reset` |
| `GET /admin/profile`, `PUT /admin/profile` | `admin.profile`, `admin.profile.update` | `auth.profile` |
| `GET /admin/{resource}` | `admin.{resource}.index` | `resource.list` |
| `GET /admin/{resource}/create`, `POST /admin/{resource}` | `admin.{resource}.create`, `admin.{resource}.store` | `resource.create` |
| `GET /admin/{resource}/{key}` | `admin.{resource}.view` | `resource.view` (only when the resource has an infolist) |
| `GET /admin/{resource}/{key}/edit`, `PUT /admin/{resource}/{key}` | `admin.{resource}.edit`, `admin.{resource}.update` | `resource.edit` |
| `DELETE /admin/{resource}/{key}` | `admin.{resource}.destroy` | (redirect) |
| `GET /admin/pages/{slug}` | `admin.pages.{slug}` | `custom` |
| `POST /admin/-/eval` | `admin.internal.eval` | JSON (ADR-002) |
| `GET /admin/-/options` | `admin.internal.options` | JSON |
| `POST /admin/-/actions/mount`, `/-/actions/validate-step` | `admin.internal.actions.*` | JSON (ADR-007) |
| `POST /admin/-/actions/run` | `admin.internal.actions.run` | Inertia visit (ADR-007) |
| `POST /admin/-/uploads`, `DELETE /admin/-/uploads/{id}` | `admin.internal.uploads.*` | JSON (ADR-015) |
| `GET /admin/-/search` | `admin.internal.search` | JSON (global search, M12) |
| `POST /admin/-/reorder` | `admin.internal.reorder` | 204 (table reorder, M12) |

- `{resource}` is a fixed slug per resource. Routes are registered per resource with literal paths, not as a parameter, so route names and `urls.Route` work and unknown slugs give the router's normal 404.
- `-` is reserved as a resource slug, and startup rejects a resource named `-`.
- Tenancy (ADR-010) inserts `/{tenant}` after the panel path. Domain-based panels use `routing.Domain`.
- Every route goes through the app's web stack plus `panel.Authenticate[U]` (except the auth pages), the tenant middleware when configured, and the panel's own `Middleware(...)`.
- Internal JSON endpoints get the rate limit middleware (`rate`; 120 requests a minute per user by default).

## Consequences

- One installed page file, and the shell persists across navigation.
- Route names are predictable, so developers can link from app code with `urls.Route(ctx, "admin.posts.edit", "key", id)` (https://laravel.com/go/docs/urls).
- **Cost:** `page.kind` dispatch is ours to keep coherent, and custom pages must import `AdminLayout` themselves.

## Milestone 6 result (2026-12-03)

- New internal routes, in the throttled live group: `POST /{panel}/-/options` (`<panel>.internal.options`), `POST /{panel}/-/uploads` (`<panel>.internal.uploads.store`) and `DELETE /{panel}/-/uploads/{token}` (`<panel>.internal.uploads.destroy`). The options endpoint is a `POST` with a JSON body, not a `GET`, because it carries the form state the server needs to check the field is visible.
- `wire.Page` gained `relations`: the edit page's relation manager tabs, each `{name, label, table}`. Their rows are deferred props in the group `relations`, at `data.tables.<name>` (not `data.tables.relation.<name>`); the name `main` is reserved. A relation table's URL parameters carry the prefix `<name>_`, such as `comments_search`, from `TableProps.paramPrefix`, so several tables share one URL.
- Relation manager actions have the IDs `table.<name>.header.<action>`, `table.<name>.record.<action>` and `table.<name>.bulk.<action>`. They are posted with the edit page's reference. The server authorizes `Update` on the owner's edit page first, then runs the action on the relation's own resource.

## Milestone 7 result (2026-12-03)

- The view route `GET /{panel}/{slug}/{key}` (`<panel>.<slug>.view`) is registered only for a resource with an infolist that is neither simple nor a relation. It is a page of kind `resource.view`, and its signed reference uses operation `view`, so actions posted from it are checked against the view page (and the View ability), not the edit page.
- The dashboard (`<panel>.dashboard`) renders the panel's widgets as the page body.
- `wire.Page` gained `header` and `footer`: the resource-page widget grids, rendered above the body and below the relation tabs.

## Milestone 8 result, first half (2026-12-04)

Custom pages keep the single component. `panel.Page(slug)` with a `Content`, `Form`, `Component` or `Widgets` body renders `tungsten/Page` with the kind `custom` (or `dashboard`) at `/{panel}/pages/{slug}`. A `Component` body is a node `{type: "custom", component: key, props: {kind: "page", config, data}}`, and core warns when the key is registered with another kind. The escape hatch is a `Handle` page whose handler calls `tungsten.Render(r, "admin/Reports", props)`: it renders the app's own Inertia page with the panel's shared props, and that page uses `Page.layout = [AdminLayout, { config }]` and `PageHeader` from `@/components/tungsten/page`. `tungsten.Render` fails outside a `Handle` page, so it cannot skip the page's `Can` check.

## Milestone 10 result (2026-12-04)

A panel with tenancy keeps one route set and moves it under a tenant group: `/{panel}/{tenant}/...` in route mode, `Domain("{team}.example.com").Prefix("/{panel}")` in domain mode. Login, logout, locale and password routes stay at `/{panel}`, with `GET /{panel}` (send the user to a tenant) and `/{panel}/new` (register). Every URL the panel builds starts from `base(ctx)`, the panel path plus the request's tenant, so pages, navigation, breadcrumbs, actions, the bell and downloads need no tenant argument. `panel.URL(ctx, path)` exposes it, and the plugin registrar's `Path(ctx)` replaced `Path()`. The page kinds `tenant.register` and `tenant.profile` render the two tenant pages with `tungsten/Page`.

## Milestone 11 result (2026-12-04)

New routes, all at `/{panel}` beside login and named under the panel's ID: `mfa.challenge` (and `.store`, `.email`), `mfa.setup`, `mfa.continue`, `mfa.app` (and `.store`), `mfa.recovery-codes` (and `.store`), `mfa.email` (and `.send`, `.store`), `mfa.disable` (and `.store`, with `{method}`), `register` (and `.store`), `verification.notice`, `verification.send` and `verification.verify` (`/email/verify/{id}/{hash}`). Verification links are signed against `<panel>.verification.verify`, so no global route name is claimed. The new page kinds (`auth.register`, `auth.email-verification`, `auth.mfa-challenge`, `auth.mfa-setup`, `auth.mfa-app`, `auth.mfa-email`, `auth.mfa-confirm`, `auth.mfa-recovery-codes`) render with `tungsten/Page`; `pageLayout` draws every `auth.*` kind but `auth.profile` in the simple layout.

## Milestone 12 result (2026-12-04)

`GET /{panel}/-/search` is registered only when the panel calls `GlobalSearch()`, and is throttled. `POST /{panel}/-/reorder` (`internal.reorder`) was added for table reorder and answers 204; the browser then reloads the table's prop. Both sit in the panel group, so authentication, tenancy and the verified-email check apply.
