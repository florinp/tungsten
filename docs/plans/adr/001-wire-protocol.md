# ADR-001: Wire protocol between Go definitions and the React renderer

- **Status:** Accepted (planning)
- **Related:** ADR-002 (dynamic behaviour), ADR-003 (frontend distribution), ADR-011 (single page component and URLs)

## Context

A developer declares panels, resources, schemas, tables and actions in Go. The browser must turn those declarations into UI built from shadcn components. The declarations travel as Inertia props, because the host app already runs Inertia (research/laravel-go.md, Part A, "Starter application"). This ADR fixes four things:

1. The JSON shape of a declaration.
2. How the shape is versioned.
3. How the TypeScript types stay in step with Go.
4. How Inertia partial reloads keep payloads small.

Constraints from the research:

- Inertia props are `map[string]any` or a struct passed to `inertia.RenderPage`. Dotted keys nest, and prop wrappers include `Defer`, `Optional`, `Once`, `Merge` and `Always` (https://laravel.com/go/docs/inertia#props, #lazy-deferred-and-other-props).
- The client may request dot-paths in partial reloads (`router.reload({only: ['data.table']})`), and the Go resolver honours nested paths (research/inertia-client.md §1, §4; src: inertia/resolve.go `wants`, `within`).
- Every Inertia component name must map to a file under the host's `resources/js/pages` (research/laravel-go.md Part A, "Consequences"). ADR-011 therefore uses one generic page component, `tungsten/Page`, so everything else about a page has to travel in props.
- Go closures cannot be serialized. ADR-002 covers what replaces them.

## Options

### A. A typed component tree with a discriminated `type` (chosen)

Every schema component, column, filter, action, widget and layout serializes to a `wire.Node`:

```go
// package wire
type Node struct {
	ID        string            `json:"id"`                  // stable within the page; used for React keys, eval targets and action paths
	Type      string            `json:"type"`                // "field.text-input", "layout.section", "column.text", "custom"
	Component string            `json:"component,omitzero"`  // registry key for type "custom" (ADR-003)
	Path      string            `json:"path,omitzero"`       // state path for fields: "title", "items.*.name"
	Props     any               `json:"props"`               // per-type struct, e.g. wire.TextInputProps
	Children  []Node            `json:"children,omitzero"`
	Slots     map[string][]Node `json:"slots,omitzero"`      // named children, e.g. tabs, a section's header actions
	Visible   *cond.Condition   `json:"visible,omitzero"`    // ADR-002
	Disabled  *cond.Condition   `json:"disabled,omitzero"`
	Required  *cond.Condition   `json:"required,omitzero"`
	Live      *wire.Live        `json:"live,omitzero"`       // server re-evaluation trigger (ADR-002)
}
```

A page is a `wire.Page`:

```go
type Page struct {
	Kind        string       `json:"kind"`        // "resource.list", "resource.create", "resource.edit", "resource.view", "dashboard", "custom", "auth.login", "auth.password-request", "auth.password-reset", "auth.profile"
	Title       string       `json:"title"`
	Breadcrumbs []Crumb      `json:"breadcrumbs"`
	Actions     []Node       `json:"actions"`     // header actions
	Body        []Node       `json:"body"`        // the page's schema
	Signature   string       `json:"signature"`   // HMAC of (panel, page route, record key, operation): binds eval and action calls to this page (ADR-007)
}
```

Data is kept apart from structure. The tree says what to draw and `data` says what is in it, so that changing a sort or a page reloads only the data:

| Inertia prop | Contents | Prop wrapper | Reloaded when |
|---|---|---|---|
| `admin` | Panel shell: protocol version, panel id, brand, theme, navigation, user, locale, render hooks | shared via `inertia.Share` from the panel middleware | every full visit; a navigation change |
| `tungsten.badges` | Navigation badge counts | `inertia.Defer(..., "badges")` | after mount; poll or live prop |
| `tungsten.messages` | Translation catalogue for the locale | `inertia.Once(...)` keyed by locale and catalogue hash | locale change |
| `page` | `wire.Page` (structure) | plain | full visit to another page |
| `data.record` | Form state for create, edit or view (`schema.State`) | plain | after save; reset |
| `data.tables.<id>` | Rows, pagination meta, active sort, search and filters | plain (main table), `inertia.Defer` (relation managers) | sort, page, search, filter: `only: ['data.tables.<id>']` |
| `data.widgets.<id>` | Widget payloads | `inertia.Defer(fn, "widgets")` with an optional `.Live(...)` | after mount; polling |

Shared props come from the admin's own route-group middleware with `inertia.Share(r, "tungsten", ...)`. The app's `inertia.Middleware` stays untouched (https://laravel.com/go/docs/inertia#shared-data). The Inertia props `errors` and `flash` keep their standard meaning (ADR-004, ADR-007).

### B. Opaque HTML or JSX fragments rendered on the server

The server renders each component to markup, and the client swaps markup in. This is what Livewire does. It is ruled out by fixed decision 2 (no server-rendered component model), and it would prevent React escape hatches from composing with framework components.

### C. A generic JSON UI schema (JSON Schema plus a uiSchema, as in react-jsonschema-form)

Forms would be described as JSON Schema, with the UI described separately. This has a mature ecosystem, but it cannot express tables, actions, widgets, conditions or layouts with one model, and it splits structure from presentation in a way that fights Filament's one-component-model design. Rejected.

## Decision

**Option A.** The tree has these properties:

- **One node shape for everything.** Fields, entries, layouts, columns, filters, actions and widgets are all `wire.Node`. Only `props` differs by `type`. The React renderer is a lookup table from `type` (or `component` for custom nodes) to a React component (ADR-003).
- **Shell pieces are not nodes.** The sidebar, navigation, user menu, breadcrumbs and badges come from the shared `tungsten.*` props and `page.breadcrumbs`, and are rendered by the shell components directly. Render hooks (`tungsten.hooks`) are the only nodes the shell renders.
- **Type strings** are namespaced: `field.*`, `entry.*`, `layout.*`, `column.*`, `filter.*`, `action.*`, `widget.*`, `page.*`, `custom`. Plugins use `custom` with a namespaced `component` key such as `acme.map-picker`.
- **Stable IDs.** `ID` is derived from the component's position and name (`form.title`, `table.main.column.title`, `table.main.record.delete`). It is never random, so the server can find the same component again when the client sends an eval or action request (ADR-002, ADR-007).
- **State paths** use dots with `*` for repeated items (`items.*.name`). This matches the validation error keys from Laravel for Go (`items.0.name`; https://laravel.com/go/docs/validation#validating-lists) and React Hook Form paths (ADR-004).
- **Labels and strings** are resolved on the server for the request's locale (ADR-012). The client never needs a key-to-string lookup for framework labels, except for the client-only strings in `tungsten.messages`.

### Versioning

- `tungsten.protocol` is an integer, `1` at launch. It increases only on a breaking change: a removed field, a changed meaning, or a renamed type.
- Additive changes do not bump it: a new optional prop, a new node type, a new page kind. The client must ignore unknown props, and it renders unknown node types as a visible "Unknown component `<type>`" placeholder in debug builds (nothing in production).
- `@tungsten-admin/core` declares the protocol versions it supports (`SUPPORTED_PROTOCOLS = [1]`). On a mismatch it renders a full-page error that names the Go module version and the npm package version, and tells the developer to run `laravel tungsten:upgrade`. The Go module version comes from `runtime/debug.ReadBuildInfo`; the module path is known, so no reflection is needed.
- Each registry item carries `meta.protocol` (research/shadcn.md §9: `meta` is free-form). `tungsten:doctor` reports installed items whose protocol does not match.

### Keeping TypeScript in sync with Go

- The Go package `wire` is the source of truth. Every props struct (`wire.TextInputProps`, `wire.SelectProps`, ...) is a plain struct with `json` tags.
- A maintainer-only generator, `internal/cmd/tsgen`, reads the `wire` package with `go/packages` and `go/types` (static analysis, not runtime reflection). It emits `packages/core/src/wire.gen.ts` containing:
  - one interface per struct
  - the `Node` union discriminated on `type`
  - string-literal unions for enums
- `go generate ./wire` runs it. CI fails if the generated file differs from the committed one.
- **Contract tests.** A Go test renders a set of fixture pages (`wire/testdata/*.golden.json`). A TypeScript test loads the same files and checks them against the generated types at compile time and against `zod` schemas, also generated, at run time. A change on either side that breaks the other fails CI.
- App developers do not run the generator. Custom components declare their props in TypeScript, and the Go side passes `map[string]any` or a struct through `Props(...)` (ADR-003, `subsystems/plugins-and-extensibility.md`).

### Partial reloads

| Interaction | Request |
|---|---|
| Sort, paginate, search or filter a table | `router.get(url, query, { only: ['data.tables.main'], preserveState: true, preserveScroll: true, replace: true })`. The table state lives in the query string (ADR-006), so a reload or a shared link reproduces the view. |
| Save a form | The redirect back runs a full reload of the same page. That refreshes `page` too (for example a record title in the breadcrumbs). |
| Run an action | `only: ['data', 'tungsten.badges', 'page']` on the redirect back, plus `flash` (ADR-007). `page` is included because an action can change which actions are visible or authorized. |
| Relation managers and widgets | `inertia.Defer` groups, so the first paint does not wait for them. |
| Navigation badges | A deferred group `badges`; optionally `.Live(event)` when Reverb is configured (https://laravel.com/go/docs/inertia#live-props). |

The page structure (`page`) is not wrapped in `Once`. It depends on the record and on authorization, so caching it on the client would show stale actions after a permission change.

## Consequences

- One Inertia page component and one renderer serve every page kind, which keeps the host-app footprint small (ADR-011).
- **Payload size.** A list page sends the column, filter and action definitions once, then only rows. A wide edit form sends its tree on every full visit. Budget: under 60 KB gzipped for a 40-field form. Milestone 2 measures this (see the roadmap).
- **Cost.** The generator and the contract tests are framework infrastructure that must be maintained. A Go-only change to `wire` is not done until `go generate` runs.
- **Cost.** Stable IDs constrain refactors. Renaming a field changes its ID and invalidates open browser tabs; their eval and action calls get a "page changed, reload" response (ADR-007).
- Unknown-type tolerance lets plugins ship new node types without a protocol bump.

## Rejected alternatives, summarized

- **B (server-rendered markup):** contradicts fixed decision 2 and blocks React escape hatches.
- **C (JSON Schema forms):** cannot express tables, actions, layouts and conditions in one model.
- **Hand-written TypeScript types:** drift is certain in a project where Go and TypeScript change in the same commit.
- **Protobuf or JSON Schema as the shared IDL:** a third language for contributors to learn, and the Go structs would become generated code, which hurts the Go API docs that developers read.

## Milestone 7 result (2026-12-03)

- **One deferred group per widget.** Each widget's data is `data.widgets.<id>`, sent as `inertia.Defer(fn, "widget:<id>").Rescue()`. The groups load in parallel after first paint. A failing widget lands in `rescuedProps`, which `<Deferred rescue>` turns into that widget's error state while the others render. A widget with `Lazy(false)` is a plain lazy prop and comes with the page.
- **Polling is a partial reload of one prop.** `usePoll(pollMs, {only: ['data.widgets.<id>']})` runs only that widget's prop function. Table widgets reuse the table's own poll and `data.tables.<id>`.
- **View pages send display values, not the record.** Entries carry formatted values in their props. There is no `data.record` on a view page, so fields the infolist doesn't show never reach the browser. Custom entries get their raw state in their props.
