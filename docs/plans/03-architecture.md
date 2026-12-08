# 03: Architecture

This document shows how the pieces fit together at runtime. The individual decisions are argued in the ADRs; this page links them into one picture.

## 1. The three artifacts and where they live

```mermaid
flowchart LR
    subgraph Repo["github.com/florinp/tungsten (one repo, one version: ADR-013)"]
        GO["Go module<br/>admin, panel, resource, schema, form, layout,<br/>entry, table, action, data, widget, notify,<br/>theme, lang, wire, tungstentest …"]
        CORE["packages/core<br/>npm @tungsten-admin/core<br/>(headless runtime)"]
        REG["registry/<br/>@tungsten shadcn registry<br/>(UI as source, per base × style)"]
    end
    subgraph Host["Host Laravel for Go app"]
        BOOT["bootstrap/app.go<br/>Packages: tungsten.New(panel…)"]
        DEFS["app/admin/*.go<br/>Resource definitions"]
        NM["node_modules/@tungsten-admin/core"]
        UI["resources/js/components/tungsten/**<br/>(developer-owned)"]
        PAGE["resources/js/pages/tungsten/Page.tsx"]
        CFG["resources/js/tungsten.tsx<br/>defineAdmin({components})"]
        SHUI["resources/js/components/ui/**<br/>(stock shadcn, developer-owned)"]
    end
    GO -- go get --> BOOT
    CORE -- npm install --> NM
    REG -- "tungsten:install / tungsten:upgrade<br/>(shadcn CLI + addRegistryItems)" --> UI
    REG --> PAGE
    REG --> CFG
    UI -- imports --> SHUI
    UI -- imports --> NM
    PAGE --> UI
    PAGE --> CFG
```

## 2. Go package layering

Lower layers never import higher ones. `wire` is the leaf that everything serializes into.

```
admin  (laravel.Package: Register wires routes, middleware, commands, migrations, errors)
 └─ panel            Panel[U], navigation, render hooks, auth pages, endpoints
     ├─ resource     Resource[T], Definition[T], pages, relation managers, pipelines
     │   ├─ table    Table[T], columns, filters (typed by T)
     │   ├─ action   Action, RecordAction[T], BulkAction[T], lifecycle
     │   └─ data     Source[T], Models[T], FieldMap, Query
     ├─ widget
     └─ schema       Schema, Component, State, Context, Setter
         ├─ form, layout, entry
         └─ cond     Condition + Go evaluator
 shared:  theme, lang, icon, notify, wire, internal/validate (ADR-008), internal/sign
 later:   tenancy, mfa
 tests:   tungstentest
```

## 3. Boot sequence

The Laravel for Go lifecycle is: packages register, then the app's `Register`, then middleware is built, then package routes, then app routes, then checks (https://laravel.com/go/docs/lifecycle#creating-the-application). Within it, `tungsten.Package.Register(app *laravel.Registrar)` does the following:

1. For each panel:
   - build every resource, page and widget definition once with a probe context;
   - build each `data.FieldMap[T]`;
   - validate the definitions (columns exist, relations exist, no ID collisions, and in a tenant panel every resource is scoped);
   - collect every error.

   Errors are returned from `Register`, so startup is refused with all of them listed (https://laravel.com/go/docs/packages#checks-at-startup).
2. `app.Web(func(route, cfg) {...})` registers each panel group: `route.Prefix(path).Name(id+".").Middleware(panel stack).WithHead(head.Head{Robots: "noindex, nofollow"})`. It adds the auth routes, the resource routes and the internal `/-/` endpoints (ADR-011). Package routes run before the app's routes, so a conflicting app route fails the startup check (https://laravel.com/go/docs/routing).
3. `app.Errors(web.Errors{Render: ...})` renders 403, 404 and 500 for `r.RouteIs("<panel>.*")` as the admin error page inside the shell. The app's own `Render` runs first and can override (https://laravel.com/go/docs/errors#errors-from-packages; research/laravel-go.md Part B §8). Since Laravel for Go v0.3.0 a refused CSRF token is a 403 `middleware.ErrCSRFTokenMismatch`, raised before the panel's middleware; the package's `app.Errors` Render sends a panel's Inertia visit that fails it back to its page with a notice (`Panel.RenderExpired`).
4. `app.Commands(...)` registers `tungsten:install`, `tungsten:upgrade`, `tungsten:doctor` and `make:tungsten-*`.
5. `app.Migrations(...)` adds package tables when the matching features are on: `tungsten_notifications`, `tungsten_exports`, `tungsten_imports`, `tungsten_mfa`, all after v1.
6. `app.Schedule(...)` adds the upload-staging cleanup and, later, notification pruning.

`Register` must be idempotent (https://laravel.com/go/docs/packages#checks-at-startup), so everything it builds is assigned, never appended to package-level state. There is no global state: the panel registry is a value held by the `Admin` and put into the request context by the panel middleware.

## 4. Request pipeline for a panel route

```
global middleware → web group (session, CSRF, auth.Session[U], app's inertia.Middleware, other m.Web)
  → panel group middleware:
      panel.Context        put *Panel and locale into ctx; inertia.Share("tungsten", sharedProps)
      panel.Authenticate[U] guest → <panel>.login; Access(u) → 403
      tenancy.Resolve      (later) {tenant} → ctx; CanAccess
      panel.Middleware(...) developer-supplied
  → handler (resource page / endpoint)
      build definition for this request (ADR-005)
      authorize (ADR-010) → load record via scoped Source (ADR-006)
      render wire.Page → inertia.Render(r, "tungsten/Page", props)  (ADR-001, ADR-011)
```

Shared props come from `inertia.Share(r, "tungsten", ...)` inside panel middleware (https://laravel.com/go/docs/inertia#shared-data). The app's `inertia.Middleware` stays the only Inertia middleware, so there is one asset version and no 409 loop (ADR-003).

## 5. Wire protocol summary (ADR-001)

| Prop | Contents |
|---|---|
| `tungsten` (shared) | `protocol`, `version`, `panel {id, path, brand}`, `navigation`, `user`, `theme` (Once), `messages` (Once), `badges` (Defer), `locale`, `hooks` (render-hook nodes) |
| `page` | `wire.Page {kind, title, breadcrumbs, actions[], body: wire.Node[], signature}` |
| `data.record` | `schema.State` for create, edit and view |
| `data.tables.<id>` | `{rows, meta, state}` (ADR-006) |
| `data.widgets.<id>` | Widget payloads (Defer) |
| `errors` | Laravel for Go validation errors, flat dotted keys, optional bags (ADR-008) |
| `flash` | Notifications (`inertia.Flash`), shown as Sonner toasts |

A `wire.Node` has the shape `{id, type, component?, path?, props, children?, slots?, visible?, disabled?, required?, live?}`. TypeScript types are generated from the `wire` package (`internal/cmd/tsgen` → `packages/core/src/wire.gen.ts`).

## 6. Client runtime

```
Page.tsx  ──>  <AdminApp config={tungsten.tsx}>             (registry: components/tungsten/app.tsx)
                ├─ <PanelTheme theme={tungsten.theme}>     (core: applies CSS vars + dark class; ADR-009)
                ├─ <AdminShell>                          (registry: SidebarProvider/Sidebar/header/breadcrumbs/user menu)
                │    └─ <PageRenderer page={page}>       (core: dispatch on page.kind)
                │         └─ <NodeRenderer node>         (core: registry lookup type → component; overrides from tungsten.tsx)
                │              ├─ field.* → useSchemaForm (react-hook-form) + FieldProps (ADR-004)
                │              ├─ column.* / filter.* → useTableState (URL query; ADR-006)
                │              └─ action.* → useActionStack (ADR-007)
                ├─ <ActionModals>                         (registry: Dialog/AlertDialog/Sheet layers)
                └─ <Toaster>                              (registry: sonner, reads `flash`)
```

## 7. Lifecycles

The diagrams use the `Post` resource from `00-vision-and-scope.md`.

### 7.1 List page load, then sort

```mermaid
sequenceDiagram
    autonumber
    actor U as Browser
    participant R as Laravel for Go router + web stack
    participant P as panel middleware
    participant H as resource list handler
    participant S as data.Models[Post]
    participant DB as database

    U->>R: GET /admin/posts?sort=-published_at&page=1 (X-Inertia)
    R->>R: session, CSRF, auth.Session[User], inertia.Middleware (version check)
    R->>P: panel.Context → inertia.Share("tungsten", nav, theme…)
    P->>P: panel.Authenticate[User] → Access(user)
    P->>H: handler
    H->>H: build Table[Post] for this request (ADR-005)
    H->>H: Can(ctx, ViewAny, nil) (ADR-010)
    H->>H: parse query → data.Query; allowlist sort/search/filter columns (ADR-006)
    H->>S: List(ctx, query)
    S->>DB: model.Query[Post]() + resource Query scope + With("author") + search + filters + OrderByDirection + Paginate
    DB-->>S: rows + total
    S-->>H: data.Page[Post]
    H->>H: per row: cells via typed callbacks; Can(View/Update/Delete, &row) → action flags
    H-->>U: Inertia JSON {component:"tungsten/Page", props:{admin, page, data.tables.main, …}}
    U->>U: AdminShell + Table render (shadcn Table, Pagination, Badge…)
    Note over U: user clicks "Published at" header
    U->>R: GET /admin/posts?sort=published_at (X-Inertia-Partial-Data: data.tables.main)
    R->>H: same pipeline; only data.tables.main is resolved
    H-->>U: {props:{data:{tables:{main:{rows, meta, state}}}}}
    U->>U: table rows replaced; URL updated (replace)
```

### 7.2 Edit form save

```mermaid
sequenceDiagram
    autonumber
    actor U as Browser (useSchemaForm / react-hook-form)
    participant H as resource update handler
    participant V as internal/validate (ADR-008)
    participant S as data.Models[Post]
    participant DB as database

    Note over U: page loaded with data.record = state, page.body = form nodes
    U->>U: user edits; cond.Condition evaluated locally (status=published → published_at visible)
    U->>H: PUT /admin/posts/42 {title, slug, status, published_at, …} (X-Inertia)
    H->>S: Find(ctx, "42") through resource scope (404 if out of scope)
    H->>H: Can(ctx, Update, &post)
    H->>H: rebuild Form schema; evaluate visibility with submitted state; drop hidden/disabled/non-dehydrated
    H->>V: Validate(schema, state, files)
    alt invalid
        V-->>H: validation.Errors {"published_at": [...]} 
        H-->>U: 303 back; session errors → next page props.errors
        U->>U: setError("published_at") → <FieldError>
    else valid
        H->>DB: db.Transaction begin
        H->>H: MutateBeforeSave → BeforeSave(c, &post, state)
        H->>H: apply state to a copy via FieldMap (JSON decode per field); compute changed columns
        H->>S: Update(ctx, &post, changed) → model.Update(ctx, &post, db.Values)
        H->>S: save relationships (Sync many-to-many, repeater children)
        H->>H: AfterSave(c, &post)
        H->>DB: commit
        H->>H: inertia.Flash(notify.Success("Saved"))
        H-->>U: 303 → /admin/posts/42/edit
        U->>U: full reload of page; toast shown; form reset to new defaults
    end
```

### 7.3 Action with a modal form (record action "Publish")

```mermaid
sequenceDiagram
    autonumber
    actor U as Browser (useActionStack)
    participant M as POST /admin/-/actions/mount (JSON)
    participant X as POST /admin/-/actions/run (Inertia)
    participant H as action resolver
    participant DB as database

    U->>U: click "Publish" on row 42
    alt modal needs server fill (FillUsing / edit-style)
        U->>M: {signature, actionId:"table.main.record.publish", recordKey:"42", stack:[]}
        M->>H: verify signature; rebuild page; resolve action; Find(42) via scope; authorize
        H-->>U: {form: wire.Node[], data: {published_at: "2026-12-03T10:00"}}
    else static modal
        U->>U: open Dialog immediately with node.props.form + defaults
    end
    U->>U: user fills modal (Live fields → /-/eval with schema "action:<id>")
    U->>X: router.post {signature, stack, actionId, recordKey, data} errorBag "action:table.main.record.publish"
    X->>H: verify signature; rebuild page; resolve every stack entry; Find(42); re-check visible/disabled/Authorize
    H->>H: rate limit (if declared)
    H->>DB: db.Transaction begin
    H->>H: BeforeValidate → validate modal schema (ADR-008) → AfterValidate
    alt invalid
        H->>DB: rollback
        H-->>U: 303 back, errors in bag → modal stays open, fields show errors
    else valid
        H->>H: Before → Handle(c, &post) → After
        H->>DB: commit
        H->>H: inertia.Flash(success notification)
        H-->>U: 303 back (client reload only: data, tungsten.badges, page)
        U->>U: pop stack, close Dialog, toast, table row updated
    end
```

## 8. Security model (summary)

| Threat | Control | Where |
|---|---|---|
| Forged action, eval or options calls | HMAC page `signature` binding panel, route, record key and operation; the server rebuilds definitions and never trusts client node data | ADR-001, ADR-007 |
| Hidden or disabled field injection | The server re-evaluates conditions and drops those fields before validation and saving | ADR-002, ADR-008 |
| Column injection in sort, search or filter | Allowlist through `FieldMap` plus the declared sortable/searchable columns; unqualified names only | ADR-006 |
| Cross-tenant or out-of-scope record access | Every `Find` goes through the scoped `Source`; bulk keys are re-loaded through scope | ADR-006, ADR-010 |
| Privilege escalation through hidden buttons | `Can` and `Authorize` re-checked on every endpoint | ADR-010 |
| Upload abuse | Validate on upload; signed, per-user, expiring tokens; server-generated paths; cleanup | ADR-015 |
| CSRF | The app's web stack (`ValidateCSRFToken`) covers every panel route, including JSON endpoints, through Inertia's `X-XSRF-TOKEN` header, which the middleware accepts from the `XSRF-TOKEN` cookie | https://laravel.com/go/docs/csrf (src: middleware/csrf.go:19-29); research/inertia-client.md §5 |
| Endpoint flooding | `rate` middleware on `/-/` endpoints; login throttling | ADR-011, ADR-010 |

## 9. Performance budget (to be measured in M1/M2)

| Item | Budget |
|---|---|
| List page server time (25 rows, 6 columns, 1 relation), excluding the database | < 5 ms |
| Edit page payload, 40 fields, gzipped | < 60 KB (ADR-001) |
| `/-/eval` round trip, server time | < 3 ms + the developer callback |
| `@tungsten-admin/core` bundle, gzipped | < 35 KB, excluding React Hook Form |
| Definition build per request (40-field form) | < 100 µs |
