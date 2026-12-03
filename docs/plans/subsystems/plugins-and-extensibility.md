# Subsystem: plugins and extensibility

This subsystem defines every way to extend the framework: a plugin that adds resources, pages and widgets to a panel; a custom field, column, entry or widget backed by the developer's own React component; render hooks that inject content into the shell; overriding a built-in renderer; and a custom data source.

All of it is explicit. A plugin is a Go value the app passes to a panel, and a React component is registered by key in a file the developer owns (fixed decision 6, ADR-003).

**Status:**

| Feature | Status | Reason |
|---|---|---|
| `plugin.Plugin` with `ID` + `Register(panel.Registrar)` | v1 | Filament's panel plugin contract (research/filament.md §14) |
| Optional `Boot(*laravel.Registrar)`, letting a plugin add migrations, commands, jobs, routes and assets to the app | v1 | Plugins that store data need migrations (https://laravel.com/go/docs/packages) |
| Custom components by key (`resources/js/tungsten.tsx`) | v1 | ADR-003 |
| Overriding built-in renderers (`overrides`) | v1 | ADR-003 |
| Render hooks (Go nodes placed in named shell slots) | v1 | Replaces Blade render hooks (research/filament.md §15) |
| Plugin registry items (UI shipped as shadcn source) | v1 | ADR-003 |
| Global component defaults (`configureUsing`) | v1 as `panel.Defaults` | Common Filament pattern; done with explicit functions, not static state |
| Custom data sources | v1 | ADR-006 |
| Plugins registered several times with different configuration | v1 | Plugins are values, so this comes for free |
| A plugin catalogue site | later | Ecosystem, not framework |
| Macros on framework types | dropped | Go has no macros. Use wrapper functions and custom components |
| Runtime plugin discovery (scanning `go.mod`, auto-registration) | dropped | Explicit registration (fixed decision 6) |
| Icon aliases (`FilamentIcon::register`) | later | Icons are Lucide names chosen per component; an alias table is cheap to add later |

## Responsibilities

- Define `plugin.Plugin`, `panel.Registrar`, `hook.Name`, `panel.Defaults` and the custom component protocol (`type: "custom"`, `component: "<key>"`).
- Apply plugins in a defined order (panel options first, then plugins in list order), with the same idempotency rules as Laravel for Go packages.
- Report a missing frontend registration in debug mode: a Go definition references key `acme.map-picker`, but `tungsten.tsx` does not register it.
- Document how a plugin is packaged: one Go module plus a registry plus an optional migration.

**Not responsible for:** shipping or versioning third-party plugins, and sandboxing them. A plugin is trusted Go code running in the app.

## Go API sketch

```go
package plugin

type Plugin interface {
	ID() string                         // unique per panel, e.g. "acme-blog"
	Register(p panel.Registrar) error   // add resources, pages, widgets, hooks, navigation, user-menu items
}

// Optional: called once while the admin package registers with the app,
// before panels are built. Use it for app-level things a panel registrar cannot do.
// Note: unlike Filament's boot(), which runs per request, this runs once at startup.
type Booter interface {
	Boot(app *laravel.Registrar) error
}
```

Where `laravel.Registrar` is the package registrar Laravel for Go passes to packages. It exposes `Migrations`, `Commands`, `Jobs`, `Listeners`, `Web`, `Assets`, `Schedule`, `NotificationChannels` and more (https://laravel.com/go/docs/packages; src: package.go).

```go
package panel

// Registrar is the non-generic view of a panel that plugins receive.
type Registrar interface {
	ID() string
	Path() string
	Resources(rs ...resource.Any) Registrar
	Pages(ps ...page.Any) Registrar
	Widgets(ws ...widget.Widget) Registrar               // dashboard widgets
	NavigationItems(items ...nav.Item) Registrar
	NavigationGroups(groups ...nav.Group) Registrar
	UserMenuItems(items ...action.Action) Registrar
	RenderHook(name hook.Name, nodes ...schema.Component) Registrar
	ScopedRenderHook(name hook.Name, scope hook.Scope, nodes ...schema.Component) Registrar
	Middleware(mw ...web.Middleware) Registrar           // added to the panel's route group
	Translations(fsys fs.FS) Registrar                   // lang/<locale>.json (ADR-012)
	Defaults(d Defaults) Registrar
	Plugin(id string) (plugin.Plugin, bool)              // read another plugin's config
}

// Defaults configures every component of a kind in this panel (Filament's configureUsing).
type Defaults struct {
	TextInput func(f *form.TextInputField)
	Select    func(f *form.SelectField)
	Table     func(t table.Any)                          // e.g. default pagination size
	Action    func(a action.Any)
	// one field per component kind
}
```

`*panel.Panel[U]` satisfies `Registrar`, so the developer's own panel code and plugins use the same methods.

A realistic plugin:

```go
package blog // module github.com/acme/admin-blog

type Plugin struct {
	navGroup string
	comments bool
}

func New() *Plugin                          { return &Plugin{navGroup: "Blog"} }
func (p *Plugin) NavigationGroup(g string) *Plugin { p.navGroup = g; return p }
func (p *Plugin) WithComments() *Plugin            { p.comments = true; return p }

func (p *Plugin) ID() string { return "acme-blog" }

func (p *Plugin) Register(r panel.Registrar) error {
	r.Resources(resource.New[Post](postResource{group: p.navGroup}))
	if p.comments {
		r.Resources(resource.New[Comment](commentResource{group: p.navGroup}))
	}
	r.Widgets(widget.Stats("acme-blog.stats").Stats(blogStats))
	r.RenderHook(hook.SidebarFooter, widget.Custom("acme-blog.writing-streak"))
	return nil
}

func (p *Plugin) Boot(app *laravel.Registrar) error {
	app.Migrations(migrations.All...) // posts, comments tables
	app.Commands(&importWordPress{})
	return nil
}
```

The app uses it like this:

```go
panel.New[models.User]("admin").Plugins(
	blog.New().NavigationGroup("Content").WithComments(),
)
```

### Custom components (Go side)

```go
form.Custom("acme.map-picker", "location").                 // a field: has a state path
	Props(map[string]any{"zoom": 12}).Required()
table.Custom[T](t, "acme.sparkline", "views").               // a column: per-row value from a typed callback
	Value(func(p models.Post) any { return p.ViewsLast30Days })
entry.Custom("acme.timeline", "events")                      // an infolist entry
widget.Custom("acme.revenue-map").Data(fn)                   // a widget
layout.Custom("acme.two-pane").Schema(...)                   // a layout with children
action.Custom("acme.color-dialog")                           // an action whose modal body is a custom component
page.Custom("acme.kanban").Data(fn)                          // a custom page rendered through tungsten/Page with page.kind "custom"
```

The `Props` passed are serialized as the node's `props.config`. Typed props come from any struct with `json` tags.

## Wire and TypeScript

```ts
// node of a custom component (ADR-001)
interface CustomNode extends WireNode<{ config: unknown }> { type: 'custom'; component: string }

// resources/js/tungsten.tsx: developer-owned, installed once
import { defineAdmin } from '@tungsten-admin/core';
import { registerAdminComponents as acmeBlog } from '@/components/acme-blog/register'; // installed by the plugin's registry item
import { MapPicker } from '@/components/map-picker';
import { RatingField } from '@/components/rating-field';

export default defineAdmin({
  components: {
    'acme.rating': RatingField,                                   // bare component (as in ADR-003): no kind check
    'acme.map-picker': { kind: 'field', component: MapPicker },   // with kind: core warns if Go uses the key as another kind
    ...acmeBlog(),                                                // a plugin's components map

  },
  overrides: { 'field.toggle': MyToggle },                       // replace a built-in renderer everywhere
});
```

The contracts by kind, all from `@tungsten-admin/core`:

| Kind | Props | Notes |
|---|---|---|
| `field` | `FieldProps<Config, Value>` (ADR-004): `value`, `onChange`, `onBlur`, `id`, `disabled`, `readOnly`, `required`, `invalid`, `error`, `describedBy`, `node` | Dirty tracking, errors, conditions and `Live` work without extra code |
| `column` | `{ node, cell: { value: unknown; formatted?: string }, record: { key: string } }` | The cell value is computed on the server |
| `entry` | `{ node, value: unknown }` | |
| `layout` | `{ node, children: ReactNode }` | Children are rendered by the framework |
| `widget` | `WidgetProps<Config, Data>` (`widgets.md`) | Data through `data.widgets.<id>` |
| `action-modal` | `{ node, data, setData, close() }` | Submit goes through the normal action run (ADR-007) |
| `page` | `{ node, data }`, rendered inside `AdminLayout` | |

**Hooks for custom components:** `useFieldState(path)`, `useFormValue(path)` (read another field), `useSetFormValue()`, `useEval()` (trigger a live eval), `useAction(id)` (open a framework action from a custom component), `useWidgetData(node)`, `useAdmin()` (the shell props) and `useT()`.

**Plugin registry items:**

- A plugin publishes a shadcn registry: a static JSON registry on its own domain, or a `github.com/owner/repo` registry, since GitHub registries work without `{style}` substitution when the plugin needs no per-base variants (research/shadcn.md §9, "GitHub registries").
- Its items declare `registryDependencies` on `@tungsten/...` items and on stock shadcn items. Cross-registry dependencies are supported (research/shadcn.md §9, "Cross-registry dependencies").
- Files target `@components/acme-blog/...`.
- Items carry `meta.protocol` (ADR-001).

The app installs a plugin with:

```sh
go get github.com/acme/admin-blog
laravel tungsten:plugin acme-blog=https://acme.dev/r/{style}/{name}.json @acme-blog/plugin
```

`tungsten:plugin` runs `shadcn registry add` and then the sync bin (`console-generators.md`). It adds the plugin's files to `.tungsten-lock.json`, so that `tungsten:upgrade` covers them too. The developer adds the import line to `tungsten.tsx` by hand; the command prints it.

## Render hooks

Hooks are named slots in the registry's shell components. Go code places `schema.Component` nodes into them, so a hook renders built-in components (a text entry, an action button, a widget) or a custom React component. HTML strings are never sent.

| `hook.Name` | Rendered in |
|---|---|
| `hook.HeadEnd` | Not a React slot. Go adds `head` metadata through `head.Merge` (https://laravel.com/go/docs/head) |
| `hook.BodyStart`, `hook.BodyEnd` | `admin-shell.tsx`, outside the sidebar |
| `hook.SidebarStart`, `hook.SidebarNavStart`, `hook.SidebarNavEnd`, `hook.SidebarFooter` | `app-sidebar.tsx` (`SidebarHeader`, `SidebarContent`, `SidebarFooter`) |
| `hook.TopbarStart`, `hook.TopbarEnd` | `site-header.tsx` |
| `hook.UserMenuBefore`, `hook.UserMenuAfter` | `user-menu.tsx` |
| `hook.ContentStart`, `hook.ContentEnd` | `admin-page.tsx`, around the page body |
| `hook.PageHeaderActionsBefore`, `hook.PageHeaderActionsAfter` | `page-header.tsx` |
| `hook.PageHeaderWidgetsBefore`, `hook.PageFooterWidgetsAfter` | `admin-page.tsx` |
| `hook.ListTableBefore`, `hook.ListTableAfter` | the `resource.list` page body |
| `hook.TableToolbarStart`, `hook.TableToolbarEnd` | `data-table-toolbar.tsx` |
| `hook.FormBefore`, `hook.FormAfter` | create and edit page bodies |
| `hook.ModalSchemaBefore`, `hook.ModalSchemaAfter` | `action-modal.tsx` |
| `hook.AuthLoginFormBefore`, `hook.AuthLoginFormAfter` | the `auth.login` page |
| `hook.Footer` | `admin-shell.tsx` |

**Scopes:**

- `hook.ScopeResource("posts")` renders on that resource's pages only.
- `hook.ScopePage("resource.edit")` renders on pages of that kind.
- `hook.ScopeRoute("admin.posts.edit")` renders on that route only.

Hook nodes are evaluated per request, so `VisibleUsing` and authorization apply. They travel in `tungsten.hooks` (shared, for shell slots) or `page.hooks` (page slots). Shell components render them with `<HookSlot name="sidebar.nav.start" />` from core. A developer who edits the shell can move a slot anywhere.

## Extension points

| Want to… | Go | React | Covered in |
|---|---|---|---|
| Add a field type | `form.Custom(key, path)` | register `{kind:'field'}` | `forms.md` |
| Add a column type | `table.Custom[T](t, key, name)` | register `{kind:'column'}` | `tables.md` |
| Add an infolist entry | `entry.Custom(key, path)` | register `{kind:'entry'}` | `infolists.md` |
| Add a layout | `layout.Custom(key)` | register `{kind:'layout'}` | `schemas.md` |
| Add a widget | `widget.Custom(key)` | register `{kind:'widget'}` | `widgets.md` |
| Add a page | `page.Custom(key)` with `page.kind: "custom"`, or `tungsten.Render(r, "MyPage", props)` for a standalone Inertia page | a component, or `resources/js/pages/MyPage.tsx` with `<AdminLayout>` | ADR-011, `resources-and-pages.md` |
| Add an action with custom UI | `action.Custom(key)` | register `{kind:'action-modal'}` | `actions.md` |
| Restyle any built-in | none | edit `resources/js/components/tungsten/**`, or `overrides` | ADR-003 |
| Different data | implement `data.Source[T]` | none | ADR-006 |
| Theme | `theme.Theme`, or edit tokens in `app.css` | none | `theming-and-i18n.md` |
| Inject into the shell | `RenderHook(hook.X, nodes...)` | `<HookSlot>` in edited shell files | this document |
| Panel-wide defaults | `panel.Defaults{...}` | none | this document |
| App-level setup from a plugin | `Boot(app *laravel.Registrar)` | none | this document |

## shadcn components

The extension mechanism adds no shadcn components of its own. The debug-mode "unknown component" placeholder uses `alert`, and `<HookSlot>` renders nothing itself.

## Server lifecycle

1. The app lists `tungsten.New(panels...)` in `Packages`. When Laravel for Go calls `tungsten.Package.Register(app)`, these steps run (https://laravel.com/go/docs/packages#writing-a-package):
   1. For each panel, apply its options.
   2. For each plugin, in list order, call `Register(panelRegistrar)`.
   3. Call `Boot(app)` on plugins that implement `Booter`, once per plugin ID across panels. A plugin used in two panels boots once.
   4. Build and validate every definition (ADR-005 startup checks), including duplicate plugin IDs per panel and duplicate component IDs.
   5. Mount routes with `app.Web(...)`.
2. `Register` must be idempotent, because Laravel for Go may call a package's `Register` more than once (https://laravel.com/go/docs/packages#checks-at-startup). The admin rebuilds its registries from scratch on each call.
3. **Per request:** render hooks and `Defaults` apply while definitions are built (ADR-005: built per request).
4. **Debug mode only:** the panel exposes the custom keys it uses at `/{panel}/-/doctor` (ADR-003). Core compares them with the `defineAdmin` registrations and logs the missing keys.

## Dependencies

- **Subsystems:** all component subsystems (`forms.md`, `tables.md`, `infolists.md`, `widgets.md`, `actions.md`, `schemas.md`), `panels.md`, `console-generators.md` (`tungsten:plugin`, `make:tungsten-field`, `make:tungsten-plugin`), `theming-and-i18n.md`.
- **Laravel for Go:**
  - `laravel.Package`, `laravel.Registrar` (https://laravel.com/go/docs/packages; src: package.go)
  - migrations from packages (https://laravel.com/go/docs/packages#migrations)
  - commands from packages (https://laravel.com/go/docs/packages#commands)
  - head metadata (https://laravel.com/go/docs/head)
- **shadcn:** namespaced and cross-registry dependencies (research/shadcn.md §9).

## Testing (tungstentest)

Plugins are tested like packages: build an app with the plugin in a panel (https://laravel.com/go/docs/packages#testing-packages):

```go
client := laraveltest.New(t, laravel.Options{
	Drivers:  []db.Driver{sqlite.Driver},
	Packages: []laravel.Package{tungsten.New(panel.New[testuser.User]("admin").Plugins(blog.New().WithComments()))},
}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)

tungstentest.Panel(client, "admin").ActingAs(&u).
	AssertNavigationHas("Blog", "Posts").
	AssertRenderHook(hook.SidebarFooter, "acme-blog.writing-streak").
	List("posts").AssertOK()
```

`tungstentest.User` (`testuser.User`) is a ready-made user model with a migration, for plugin tests that have no app.

## As built (M8, first half, 2026-12-04)

**Contract.** `plugin.Plugin` is an alias of `panel.Plugin` (`ID() string`, `Register(panel.Registrar) error`), because `panel` cannot import `plugin`. `plugin.Booter` adds `Boot(*laravel.Registrar) error`. `panel.Registrar` has `ID`, `Path`, `Resources`, `Pages(...*panel.CustomPage)`, `Widgets`, `NavigationGroups`, `NavigationItems`, `UserMenuItems`, `RenderHook`, `ScopedRenderHook`, `Middleware`, `Translations` and `Plugin(id)`. `Defaults` is not built yet. Go has no covariant return types, so `*Panel[U]` does not satisfy `Registrar`; plugins get an adapter over the panel instead. The app passes plugins with `Panel.Plugins(...)` and lists them with `PluginList()`.

**Order and idempotency.** The panel keeps the app's own settings apart from what plugins add. `Check()` rebuilds the effective lists from scratch: the app's parts first, then each plugin in list order. A second `Register` of the package gives the same result. A plugin's translations go before the app's, so the app's strings win. Startup fails for an empty or duplicate plugin ID, for a `Register` error (wrapped as `panel admin: plugin x: ...`), for an unknown hook slot and for a hook that holds a field.

**Boot.** `Boot` runs before the panels are checked, once per plugin ID across panels, each time the package registers. Laravel for Go may register a package more than once, each time with a fresh registrar, so `Boot` must add the same things every time.

**Error pages.** M5 renders error pages through panel middleware, not `Registrar.Errors`, because the kernel runs error handlers outside the Inertia middleware. Plugins follow the same path: `Registrar.Middleware` is the hook for a plugin that wants to change error responses. There is no `Registrar.Errors`.

**Render hooks.** Every slot in the table above exists as a `hook.Name` constant except `HeadEnd`; for the head, use `head.Merge` in a middleware. Hooks render per request in the share middleware into `tungsten.hooks` (shared), never `page.hooks`. Scopes match a page derived from the route name: `ScopeResource(slug)`, `ScopePage(kind)` (such as `resource.edit`, `dashboard`, `custom`, `auth.login`) and `ScopeRoute(pattern)`. A guest, or a user the panel refuses, sees only the `auth.*` slots. A hook that fails is reported and left out. `layout.Custom(key).PropsUsing(fn)` computes a custom block's props on each request, such as a banner's records. Core exports `HookSlot`, `useHook` and `hookNodes`. `PageHeader` from the registry's `page.tsx` places the `page.header.actions.*` slots. A React page rendered with `tungsten.Render` shows the shell's slots but not `content.start` or `content.end`, which `AdminPage` places.

**Browser strings.** A plugin's `Translations` are marked `lang.ForBrowser`, so their keys reach the browser in `tungsten.messages` with the framework's. The app's own catalogues stay server-side.

**Installing a plugin.** Two commands:

```sh
go get github.com/florinp/tungsten/examples/plugins/announcements
laravel tungsten:plugin @announcements=https://example.com/r/{name}.json @announcements/banner
```

`tungsten:plugin` checks the namespace (`@lower-kebab`, not `@tungsten` or `@shadcn`), the `{name}` placeholder and that every item is in the namespace. It adds the namespace to `components.json`, runs `npx tungsten sync <items>` (the same never-overwrite sync as `tungsten:install`), and records the files the sync wrote, found by hashing `resources/js` before and after, in `.tungsten-lock.json` under `plugins.<namespace>` with the URL and items. `tungsten:install` keeps those records when it runs again. If an installed file is named `register.ts(x)`, the command prints the import line for `tungsten.tsx`. It does not edit that file. `--dry-run` prints the steps. It does not use `shadcn registry add`.

**The example plugin** is `examples/plugins/announcements`, its own Go module. It adds an Announcements resource (with English and German strings), a `content.start` banner (`layout.Custom("announcements.banner").PropsUsing(...)`), and a migration through `Boot`. Its registry (`registry.json`, built with `node build.mjs` into `public/r`) has one item, `banner`, with `banner.tsx` and `register.ts`, which exports `components` to spread into `defineAdmin`. Its tests use `tungstentest/testuser`. The blog requires it through a `replace` and installed it with the two commands.

**Testing.** `tungstentest/testuser` has `User`, `Users` (factory), `Admin`, `Migrations`, `Env`, `Panel(id)` (admins only, signing in at the app's `/login`) and `Options(panels, migrations...)`. `PanelTester` gained `Page`, `PageForm`, `Hooks`, `AssertRenderHook`, `AssertRenderHookOn` and `AssertRenderHookMissing`.

**Not built yet:** `panel.Defaults`, the debug-mode `/{panel}/-/doctor` endpoint, `plugin.Requires` and protocol checks, and `make:tungsten-plugin`.

## Open questions

1. **Should `Boot` receive the `laravel.Registrar` directly, or a narrowed interface?** **Recommended:** the real `*laravel.Registrar`. Plugins are trusted, and narrowing it would need constant upkeep.
2. **Auto-editing `tungsten.tsx` when installing a plugin.** **Recommended:** no. Print the import line. It is a developer-owned file, and explicit registration applies to React too.
3. **Should a custom `kind` be declared in Go too, so the startup check can verify a field key is used as a field?** **Recommended:** yes. `form.Custom` emits `kind: "field"` in the node, and core warns when the registered kind differs.
4. **Plugin protocol compatibility.** **Recommended:** plugins declare `meta.protocol` in their registry items and a `plugin.Requires("v0.4")` constraint. `tungsten:doctor` checks both.
