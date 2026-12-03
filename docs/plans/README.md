# Plans: a Filament-style admin framework for Laravel for Go

This folder holds the planning documents. Nothing here is implementation code. Each later session implements one milestone from `90-roadmap.md`.

## Reading order

1. `00-vision-and-scope.md`: goals, non-goals, the end-to-end example, and the v1 boundary.
2. `03-architecture.md`: module layout, wire protocol, request lifecycles.
3. `adr/`: one decision record per design problem.
4. `subsystems/`: one file per scope area.
5. `01-concept-map.md` and `02-component-map.md`: Filament concepts and components mapped to this design.
6. `90-roadmap.md` and `91-risks-and-open-questions.md`.

Research notes with citations are in `research/`: `laravel-go.md`, `filament.md`, `shadcn.md`, `inertia-client.md`.

## Name

The project is called **Tungsten**, after the material light-bulb filaments are made of. The module path is `github.com/florinp/tungsten`, and the reasons for the name are in `91-risks-and-open-questions.md` §3. Every document uses the identifiers below.

Framework-owned names use `tungsten`: the root package, npm `@tungsten-admin/core`, the registry namespace `@tungsten`, host paths, commands, shared props, session keys and package tables. Panel IDs, and so the route names derived from them (`admin.posts.edit`), belong to the developer; the examples use a panel called `admin`.

## Glossary

Every document uses these names. A type named here has this name everywhere.

| Name | Kind | Meaning |
|---|---|---|
| `github.com/florinp/tungsten` | Go module | The framework. Its root package is `tungsten`. |
| `tungsten.New(panels ...panel.Any) *tungsten.Package` | Go | Returns the `laravel.Package` that an app lists in `laravel.Options.Packages`. |
| `panel.Panel[U]` | Go type | One admin panel (for example `/admin`). `U` is the app's user model, such as `models.User`. Built with `panel.New[U](id)`. |
| `panel.Any` | Go interface | A panel of any user type, so `tungsten.New` can accept panels with different `U`. |
| `resource.Resource[T]` | Go type | A registered resource for record type `T`. Built with `resource.New[T](def)`. |
| `resource.Definition[T]` | Go interface | What a developer implements: `Form` and `Table`. Optional interfaces (listed in `subsystems/resources-and-pages.md`) add infolists, pages, relations, hooks and authorization. |
| `resource.Any` | Go interface | A resource of any record type. |
| `schema.Schema` | Go type | An ordered list of components: the one component model shared by forms, infolists and layouts. |
| `schema.Component` | Go interface | Anything that can sit in a schema: fields, entries, layouts, custom components. |
| `schema.State` | Go type | The form state on the server: a JSON-shaped `map[string]any` with typed getters (`String`, `Int`, `Float`, `Bool`, `Time`, `Strings`, `Path`) and `schema.Decode[T](state, path)`. |
| `schema.Context` | Go type | What a server callback receives: the request context, operation, record, state, panel and resource. |
| `schema.Setter` | Go interface | Writes state from a server callback: `Value(path, v)`, `Clear(path)`. |
| `schema.RecordOf[T](c)` | Go func | Returns the record as `*T` inside schema callbacks, or `false` on create. |
| `resource.Context` | Go type | What resource hooks receive: request context, operation, panel. |
| `resource.Ability` | Go enum | `ViewAny`, `View`, `Create`, `Update`, `Delete`, `DeleteAny`, `Restore`, `ForceDelete`, `Reorder`, `Replicate`. Passed to the optional `Can` method (ADR-010). |
| `action.Context` | Go type | What action handlers receive: request context, modal `Data`, `Arguments`, `Parent`, and the `Notify`, `Redirect`, `Halt`, `Cancel` controls. |
| `schema.Operation` | Go enum | `schema.Create`, `schema.Edit`, `schema.View`. |
| `cond.Condition` | Go and wire type | A condition that the browser evaluates, such as `form.Field("status").Eq("published")`. Its grammar is in `adr/002-dynamic-behaviour.md`. |
| `form.*` | Go package | Form fields: `form.TextInput`, `form.Select` and the rest. |
| `layout.*` | Go package | Layout components: `layout.Section`, `layout.Grid`, `layout.Tabs`, `layout.Wizard`, `layout.Fieldset`, `layout.Group`. |
| `entry.*` | Go package | Infolist entries: `entry.Text`, `entry.Badge` and the rest. |
| `table.Table[T]` | Go type | A server-driven table over `T`. Columns, filters and record actions are created through its methods (`t.Text("title")`) so they are typed by `T`. |
| `action.Action` / `action.RecordAction[T]` / `action.BulkAction[T]` | Go types | Actions: without a record, with one record, with selected records. |
| `action.Factory[T]` | Go type | Embedded in `table.Table[T]` (and resource pages); creates `action.RecordAction[T]` and `action.BulkAction[T]` values typed by `T` (`t.Action("publish")`). |
| `table.Context` | Go type | What table-level callbacks receive (request context, panel, resource, current `data.Query`). |
| `panel.Page(slug)` / `panel.CustomPage` | Go | Custom pages inside a panel (ADR-011, `subsystems/panels.md`). |
| `resource.Manage[T, R]` | Go | A relation manager: a related table of `R` shown on `T`'s edit and view pages. |
| `data.Source[T]` | Go interface | Where records come from. `data.Models[T]()` is the default, built on `model.Query[T]()`. |
| `data.Query` | Go type | A normalized table request: page, per page, sort, search, filters. |
| `data.FieldMap` | Go type | Per record type `T`: JSON name ↔ struct field ↔ database column, built at startup (ADR-006). |
| `panel.Authenticate[U]` | Go middleware | The panel's own authentication middleware. It redirects to `<panel>.login` (ADR-010). |
| `lang.T`, `lang.Key` | Go funcs | Translation lookup (ADR-012). |
| `tenancy.New[U, Tn]` | Go func | Tenancy config for a panel (after v1; ADR-010). |
| `widget.*` | Go package | Dashboard widgets: `widget.Stats`, `widget.Chart`, `widget.Table`. |
| `notify.Notification` | Go type | A flash or database notification. |
| `theme.Theme` | Go type | A panel's colours, radius, font and dark-mode policy. |
| `plugin.Plugin` | Go interface | `ID() string` and `Register(p panel.Registrar) error`. |
| `panel.Registrar` | Go interface | What a plugin receives: a non-generic view of a panel to add resources, pages, widgets, render hooks and navigation. |
| `hook.Name` | Go type | A render hook name such as `hook.SidebarNavStart`. |
| `tungstentest` | Go package | Test helpers for apps and plugins. |
| `wire` | Go package | The JSON wire types sent to the browser: `wire.Node`, `wire.Page` and the rest. These are the source of truth for the generated TypeScript types. |
| `@tungsten-admin/core` | npm package | The headless runtime: wire types, renderer registry, form store glue, condition evaluator, action stack and Inertia glue. It contains no UI components. |
| `@tungsten` | shadcn registry namespace | The UI: layout, fields, columns, table, dialogs and pages, installed into the host app as source. |
| `resources/js/pages/tungsten/Page.tsx` | file in the host app | The one Inertia page component the framework renders. |
| `resources/js/components/tungsten/` | folder in the host app | Where the framework's UI registry items install. The developer owns these files. Tracked by `.tungsten-lock.json`. |
| `resources/js/tungsten.tsx` | file in the host app | Developer-owned config: `defineAdmin({ components, overrides })`, which registers custom React components by key. Installed once and never overwritten. |
| `tungsten:install`, `tungsten:upgrade`, `tungsten:doctor`, `make:tungsten-*` | console commands | Commands the package registers. |
| Wire protocol version | integer | `tungsten.protocol` in every page. The current value is `1`. |
| Panel endpoints | URLs | `/{panel}/-/eval`, `/{panel}/-/options`, `/{panel}/-/actions/mount`, `/{panel}/-/actions/validate-step`, `/{panel}/-/actions/run`, `/{panel}/-/uploads`, `/{panel}/-/notifications`, `/{panel}/-/search`. The full route table is in ADR-011. |
| Route names | strings | `<panel>.<resource>.index/create/store/view/edit/update/destroy`, `<panel>.dashboard`, `<panel>.login` (ADR-011). |
| `.tungsten-lock.json` | file in the host app | Hashes of the registry files as installed. Used by `tungsten:upgrade` (ADR-003). |
