# 01: Filament concept map

Each row maps one Filament concept to its equivalent here.

- **Sources:** research/filament.md (Filament v5.x) and the ADRs in `adr/`.
- **Names:** identifiers follow the glossary in `README.md`. A Go identifier that no ADR fixes yet is a proposal for the subsystem doc named in the row.

**Status values:**

| Status | Meaning |
|---|---|
| **ported** | Same concept and the same behaviour, in Go and Inertia form. |
| **redesigned** | The same goal, reached by a different mechanism. The mechanism is named in the row. |
| **deferred** | Designed or planned, but scheduled after v1 (`00-vision-and-scope.md`, `90-roadmap.md`). |
| **dropped** | Not planned. The reason is given. |

## 1. Panels and application wiring

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `Panel` object | `panel.Panel[U]`, built with `panel.New[U](id)` | redesigned | Generic over the app's single user type `U`, because Laravel for Go has one `auth.Session[U]` (ADR-010). |
| `PanelProvider` (service provider) | A panel value passed to `tungsten.New(...)`, listed in `laravel.Options.Packages` | redesigned | No service container. Registration is explicit (fixed decision 6; ADR-013; https://laravel.com/go/docs/packages#listing-the-package). |
| Multiple panels, `default()` | Several `panel.New` values in one `tungsten.New(...)`; there is no "default" | redesigned | Each panel owns a path prefix and route-name prefix (ADR-011). A default panel only exists to support Filament's global helpers, which we do not have. |
| Current panel (`Filament::getCurrentPanel()`) | Known from the route group; callbacks read `Panel` from `schema.Context` / `resource.Context` | redesigned | No global state in Laravel for Go: the app lives in the request context (research/laravel-go.md Part B §1, "Lifecycle"). |
| `path`, `domain`, `domains` | `panel.Path("/admin")`; `routing.Domain` for domain panels | ported (path) / deferred (domain) | Route groups take `Prefix` and `Domain` (https://laravel.com/go/docs/routing#route-groups; ADR-011). |
| `discoverResources` / `discoverPages` / `discoverWidgets` / `discoverClusters` | none | dropped | Explicit registration (fixed decision 6). Laravel for Go itself never scans directories (https://laravel.com/go/docs/structure#adding-your-own-packages). |
| `cacheComponents`, `filament:optimize` | none | dropped | Without discovery there is nothing to cache. Definitions are built and validated once at startup (ADR-005, "Startup checks"). |
| `bootUsing(fn)` | Go code that runs before `tungsten.New`, plus plugin `Register` | redesigned | There is no per-request boot phase. Panel configuration is plain values built at startup. |
| `middleware(...)`, `authMiddleware(...)` | `panel.Middleware(...)`; `panel.Authenticate[U]` | ported | The route group's middleware (ADR-011). Our own authentication middleware is needed because `auth.Authenticate{}` hard-codes the route `login` (ADR-010). |
| Persistent middleware (`isPersistent`) | none | dropped | Exists only because Livewire update requests skip route middleware. Every Inertia and JSON request here goes through the router (research/filament.md, "Livewire-coupled mechanisms"). |
| `routes()`, `authenticatedRoutes()` | Custom pages (`tungsten.Render`) or app routes linking into the panel | redesigned | Custom React pages render inside the panel shell through `tungsten.Render` (ADR-011). |
| Layout options (`maxContentWidth`, `topbar`, `sidebarCollapsibleOnDesktop`, `sidebarWidth`, `collapsibleNavigationGroups`) | `panel.Layout(...)` options sent in the `tungsten` shared prop, rendered by the developer-owned shell files | redesigned | The layout is source the developer owns (ADR-003). Go sets the common switches, and anything beyond them is a file edit. |
| SPA mode (`spa()`, `wire:navigate`), prefetching | Inertia client navigation and Inertia prefetching | redesigned | Inertia provides both (research/inertia-client.md, [prefetch]). |
| `databaseTransactions()` | Resource saves and action runs inside `db.Transaction` | ported | ADR-006 §1 "Writes"; ADR-007 lifecycle step 5. |
| `errorNotifications()` / `registerErrorNotification` | The package registers `web.Errors` through `Registrar.Errors` for panel routes; failures in Inertia visits show a toast | redesigned | Laravel for Go lets packages render errors for their own routes (research/laravel-go.md Part B §8). |
| `unsavedChangesAlerts()` | `panel.UnsavedChangesAlert()`: React Hook Form `dirtyFields` plus `router.on('before')` plus an `AlertDialog` | ported | ADR-004, "Dirty tracking". |

## 2. Resources

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `Resource` class (statics) | `resource.Definition[T]` implemented by a developer struct and registered with `resource.New[T](def)` | redesigned | Go has no static members. Optional behaviour comes from optional interfaces (ADR-005). |
| `$model` | The type parameter `T` | redesigned | Typed callbacks (`func(p models.Post) string`), and `data.Models[T]` calls `model.Query[T]()` (ADR-005, ADR-006). |
| `$modelLabel`, `$pluralModelLabel` | `resource.Config` fields set in `Configure(c *resource.Config)` | ported | ADR-005, "Optional behaviour". |
| `$recordTitleAttribute`, `getRecordTitle()` | `c.RecordTitle` (a JSON field name) | ported | Used in breadcrumbs, delete confirmations and (later) global search. Example in `00-vision-and-scope.md`. |
| `$slug`, `$recordRouteKeyName` | `c.Slug`; the record key comes from `data.Source[T].Key` | ported | ADR-006 §1; routes in ADR-011. |
| `getEloquentQuery()` | Optional `Query(c resource.Context, q *model.Builder[T]) *model.Builder[T]` | ported | The base for list, find, options and actions (ADR-005, ADR-006). |
| `getRecordRouteBindingEloquentQuery()` | `data.Source[T].Find` through the resource's scope | redesigned | Every record load goes through the scoped source. That closes Filament's restoration gap (ADR-006, "Security"). |
| `getPages()` | A fixed page set per resource (index, create, edit, view) plus an optional `Pages()` for custom pages | redesigned | Page kinds with fixed routes (ADR-011). A view page exists only when an infolist is defined. |
| `getRelations()` | Optional `Relations() []resource.Relation` | ported | Relation managers (ADR-006 §5). |
| `RelationGroup` | none in v1 | deferred | Grouping tabs of relation managers is cosmetic. |
| `getWidgets()`, header and footer widgets | Optional `Widgets()` / `HeaderWidgets()` | ported | `subsystems/widgets.md`. |
| `getUrl('edit', ...)` | `urls.Route(ctx, "admin.posts.edit", "key", id)` with predictable route names | redesigned | Route names are `<panel>.<resource>.<page>` (ADR-011). |
| Configurable resources (`$configurationClass`) | Register `resource.New[T](def)` twice with different `def` values and slugs | redesigned | Go values already carry configuration, so no separate configuration class is needed. |
| Nested resources (`$parentResource`) | none in v1 | deferred | Needs nested route parameters and ancestor authorization. Relation managers cover the common case. |
| Singular resources (custom page with one record) | A custom page whose schema loads or creates one record | ported | Documented as a pattern in `subsystems/resources-and-pages.md`. |
| Simple resources (`ManageRecords`, `--simple`) | `c.Simple = true`: create, edit and view open as action modals on the list page | ported | ADR-007 modals; listed as v1 in `00-vision-and-scope.md`. |
| Separate `XForm` / `XTable` / `XInfolist` classes | Plain Go functions returning `*schema.Schema` / `*table.Table[T]` | ported | Already natural in Go: the `Form` method can delegate to any function. |
| `$shouldSkipAuthorization` | Not implementing `Can` | ported | The default allows everything (ADR-010, Part 2). |
| Tenancy statics (`$isScopedToTenant`, `$tenantOwnershipRelationshipName`) | `c.Tenancy = resource.TenantNone` / `resource.TenantVia("project.team_id")` | deferred | ADR-010, Part 4. |
| Soft deletes (`--soft-deletes`, `TrashedFilter`, restore and force delete) | `c.SoftDeletes = "deleted_at"` (proposed) | deferred | The ORM has no soft deletes (ADR-006 §6). |
| Replicate (`ReplicateAction`, `replicate` ability) | `t.ReplicateAction()`; ability `resource.Replicate` | deferred | The ability exists now (ADR-010); the action ships later (`00-vision-and-scope.md`). |

## 3. Pages and page lifecycle

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `ListRecords` | Page kind `list` at `<panel>.<resource>.index` | ported | One Inertia component `tungsten/Page`, dispatched on `page.kind` (ADR-011). |
| List tabs (`getTabs()`, `Tab::make()->modifyQueryUsing()->badge()`) | Optional `Tabs()` returning tab definitions that scope the query; URL `?tab=` | ported | Carried in `data.Query.Scopes` (ADR-006 §1). |
| `CreateRecord`, "create another" | Page kind `create`; `c.CreateAnother` | ported | ADR-011. |
| Create wizard (`HasWizard`) | `layout.Wizard` as the root of the form schema | ported | Steps are validated through `/-/actions/validate-step`, the same mechanism as wizard modals (ADR-007). |
| `EditRecord` | Page kind `edit` | ported | ADR-011. |
| `ViewRecord` (falls back to a disabled form) | Page kind `view`; without `Infolist`, the form is rendered with `schema.View` (fields disabled) | ported | ADR-002 adds the `operation` condition. |
| `ManageRelatedRecords` (relation page) | none in v1 | deferred | Needs record sub-navigation. Relation managers on the edit page cover v1. |
| Custom resource page / custom panel page (`Pages\Page`) | A schema-based custom page (page kind `custom`), or a React page rendered with `tungsten.Render` and wrapped in `<AdminLayout>` | redesigned | ADR-011. React is the escape hatch (fixed decision 4). |
| `SimplePage` (centred auth layout) | Page kind `auth` with a centred `Card` layout | ported | `subsystems/auth-and-mfa.md`. |
| Page `content(Schema)` (page layout is itself a schema) | Fixed layouts per page kind, plus render hooks | redesigned | A reorderable page-content schema adds protocol surface for little v1 value. Render hooks cover the injection points (`subsystems/plugins-and-extensibility.md`). |
| `getHeaderActions()` | Optional `HeaderActions()` → action IDs `page.<name>` | ported | ADR-007, "Action addressing". |
| `getFormActions()` (save and cancel) | Built-in form footer; extra buttons via `FormActions()` | ported | `subsystems/resources-and-pages.md`. |
| Title, heading, subheading, breadcrumb overrides | `wire.Page.Title`, `wire.Page.Breadcrumbs`; optional `Title(c, *T)` | ported | ADR-001. |
| Create pipeline (`authorizeAccess` → transaction → `beforeValidate` → `getState` → `afterValidate` → `mutateFormDataBeforeCreate` → `beforeCreate` → `handleRecordCreation` → `saveRelationships` → `afterCreate` → events → commit → notification → redirect) | The same order with optional hook interfaces (`BeforeSave`, `AfterSave` and the rest; full list in `subsystems/resources-and-pages.md`), `data.Source[T].Create`, and relationship saves in the same transaction | redesigned | The lifecycle is kept (research/filament.md, "Lifecycles worth copying" 2). Hooks are typed methods instead of overridable protected methods (ADR-005, ADR-006 §3). |
| `mutateFormDataBeforeFill` / `BeforeSave` | Per-field `FormatStateUsing` / `DehydrateUsing`, or a resource hook that receives `schema.State` | redesigned | Per-field hooks keep the mapping next to the field (ADR-006 §3). |
| `handleRecordCreation` / `handleRecordUpdate` | A custom `Source()` returning a `data.Source[T]` | redesigned | One seam for every write path (ADR-006 §1). |
| Model events `RecordCreated` / `RecordSaved` | Laravel for Go model events `model.Created[T]` / `model.Updated[T]` (fired by `model.Create` / `model.Update`) | redesigned | We reuse the ORM's events instead of adding admin-specific events (research/laravel-go.md Part C, "Models"). |
| `Halt` / `Cancel` in hooks | Hooks return `form.Invalid(...)` or an error; actions call `c.Halt()` / `c.Cancel()` | redesigned | Go control flow uses returned errors (ADR-007, ADR-008). |
| Redirect after create or edit (`resourceCreatePageRedirect`) | `panel.CreateRedirect(...)` / `panel.EditRedirect(...)` | ported | `subsystems/resources-and-pages.md`. |
| `refreshFormData([...])`, `saveFormComponentOnly()` | none | deferred | Rare. They can be added as action helpers later. |
| `?action=name` opens a page action on load | `.DeepLinkable()` actions; `?action=<id>&record=<key>` | ported | Opt-in, and never auto-executes (ADR-007). |

## 4. Navigation

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| Items generated from resources and pages | Navigation built from registered resources and pages, filtered by `ViewAny` / page access | ported | `resource.Config.Navigation` (example in `00-vision-and-scope.md`); ADR-010. |
| Icon, active icon, label, sort, group, parent item | `resource.Nav{Group, Icon, ActiveIcon, Label, Sort, Parent}` | ported | `subsystems/navigation.md`. |
| Navigation badges (`getNavigationBadge`, colour, tooltip) | Optional `NavigationBadge(c) (string, theme.Color, error)`; sent as the deferred prop `tungsten.badges` | redesigned | Badges are computed in a deferred prop, so a slow count does not block the page (ADR-001 props layout). |
| `shouldRegisterNavigation`, `canAccess` | `c.Navigation.Hidden`; access through `Can(…, ViewAny, nil)` | ported | ADR-010. |
| Custom `NavigationItem` | `panel.NavigationItems(...)` | ported | `subsystems/navigation.md`. |
| `NavigationGroup` (icon, collapsible, order) | `panel.NavigationGroups(...)`; collapsed state stored client-side | ported | The shadcn `Sidebar` keeps its own state in the `sidebar_state` cookie (research/shadcn.md §8, "Sidebar"). |
| `navigation(fn NavigationBuilder)` full override | `panel.Navigation(func(c context.Context, b *nav.Builder))` (proposed) | ported | Explicit builder (`subsystems/navigation.md`). |
| Top navigation (`topNavigation()`) | none in v1 | deferred | A shell variant: an extra registry layout file. |
| Clusters (grouping plus sub-navigation and a breadcrumb) | none in v1 | deferred | `00-vision-and-scope.md`. |
| Record sub-navigation (`getRecordSubNavigation`) | none in v1 | deferred | Needs relation pages first. |
| Breadcrumbs (auto, overridable, `breadcrumbs(false)`) | `wire.Page.Breadcrumbs` built on the server | ported | ADR-001. |
| User menu (items are actions; `profile`, `logout` keys) | `panel.UserMenu(...)` with actions; built-in profile and logout entries | ported | ADR-007 action IDs `page.*` apply. |
| Global search (resource attributes, results, actions, key binding) | `/{panel}/-/search` + a shadcn `Command` dialog with `mod+k` | deferred | Route reserved in ADR-011; listed after v1 in `00-vision-and-scope.md`. |

## 5. Schemas, state and reactivity

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `Schema` (shared by forms, infolists, page content, modals, filter forms) | `schema.Schema` | ported | The one component model (ADR-001; glossary). |
| `Component` base | `schema.Component` interface; shared builders embedded through `FieldBase[S]` / `ComponentBase[S]` | redesigned | Generic embedded bases keep chaining typed (ADR-005). |
| Form, infolist (v3 separate classes, v4+ schema) | `Form(*schema.Schema)` / `Infolist(*schema.Schema)` methods on the definition | ported | ADR-005. |
| State path (`data.title`, dot names) | `wire.Node.Path`; state keys are the record's JSON names | ported | ADR-001, ADR-006 §2. |
| Root `statePath('data')` | none | dropped | Form state is the root of the React Hook Form store, with no `data.` prefix (ADR-004). |
| Repeater item UUID path segments (`items.{uuid}.name`) | Index paths (`items.0.name`); stable React keys through `useFieldArray` `keyName: '__key'` | redesigned | Error keys from Laravel for Go use indexes, so client paths match them (ADR-004, "How server errors reach each shadcn field"). |
| `$get` / `$set` (relative, `../`, absolute) | Conditions use relative paths and `/` for the root (ADR-002). Server callbacks use `schema.State` getters and `schema.Setter` | redesigned | ADR-002, ADR-005. |
| Typed getters (`$get->string()`) | `schema.State.String/Int/Float/Bool/Time/Strings`, `schema.Decode[T]` | ported | ADR-005. |
| `live()`, `live(onBlur:)`, `live(debounce:)` | `.Live()`, `.Live(form.OnBlur())`, `.Live(form.Debounce(d))` → `POST /{panel}/-/eval` | redesigned | A stateless eval endpoint replaces the Livewire round trip (ADR-002). |
| Re-evaluation of every closure after a request | Only server-dependent pieces (`OptionsFrom`, `DependsOn`, `VisibleUsing`) re-run on eval. Browser-evaluable rules never need a request | redesigned | ADR-002 "what goes where" table. |
| `afterStateUpdated(fn($state, $old, $set, $get))` | `.AfterStateUpdated(func(c schema.Context, set schema.Setter) error)` | redesigned | ADR-002, ADR-005. |
| `afterStateUpdatedJs`, `hiddenJs`, `visibleJs`, `Text::js` | `cond.Condition` (`VisibleWhen`, `RequiredWhen`, `DisabledWhen`) evaluated in the browser; custom components for anything else | redesigned | No JS-expression strings in Go code (ADR-002). |
| `hidden(fn)` / `visible(fn)` closures | `VisibleWhen(cond)` (browser) or `VisibleUsing(func(c schema.Context) bool)` (server) | redesigned | ADR-002. |
| `hiddenOn` / `visibleOn` / `disabledOn` (operation strings) | `form.OnOperation(schema.Create, ...)`, the condition op `operation` | ported | ADR-002. Action modals report their action ID as the operation context (ADR-007). |
| `whenTruthy` / `whenFalsy` | The condition ops `truthy` / `falsy` | ported | ADR-002. |
| `partiallyRenderComponentsAfterStateUpdated`, `skipRenderAfterStateUpdated` | `wire.EvalResult.Patch` returns only changed nodes | redesigned | ADR-002. |
| `default()` | `.Default(v)` | ported | ADR-006 §3. |
| `formatStateUsing`, `afterStateHydrated` | `.FormatStateUsing(fn)`, `.AfterStateHydrated(fn)` | ported | ADR-006 §3, "Fill". |
| State casts (Boolean, DateTime, Enum, …) | `encoding/json` decoding into the record's field types, through `data.FieldMap` | redesigned | ADR-006 §2–§3. |
| `beforeStateDehydrated`, `dehydrateStateUsing`, `mutateDehydratedStateUsing` | `.DehydrateUsing(fn)` | redesigned | One hook replaces three (ADR-006 §3). |
| `dehydrated(false)`, `saved(false)`, `dehydratedWhenHidden` | `.Dehydrated(false)`; hidden fields are always dropped | ported | ADR-008, "Which fields are validated". |
| `saveRelationships()` after the owner is saved | Relationship fields save after `Source.Create`/`Update` in the same transaction | ported | ADR-006 §5. |
| Layout `relationship('metadata')` (HasOne, BelongsTo into nested fields) | `layout.Section(...).Relationship("metadata")` (proposed) | deferred | Owner-first save ordering and nullable foreign keys need care (research/filament.md §5). Scheduled with relationships (M6 in `90-roadmap.md`). |
| `columns()`, `columnSpan`, `columnStart`, breakpoints | `.Columns(n)`, `.ColumnSpan(n)`, `.ColumnSpanFull()` with breakpoint options | ported | `subsystems/schemas.md`. |
| Closure dependency injection by parameter name | Typed context structs: `schema.Context`, `action.Context`, `resource.Context`, typed `T` | redesigned | Go has no parameter-name reflection (ADR-005, "Callback signatures"). |
| `$livewire`, `getLivewire()` | none; `Panel` and `Resource` are on the context | dropped | No server-held component (research/filament.md, "Livewire-coupled mechanisms"). |
| Operation chain inside modals (`manage.edit`) | `schema.Operation` plus the action ID | redesigned | ADR-007, "Action addressing". |
| Lazy components (`lazy()`) | Inertia deferred props (`Defer`) | redesigned | ADR-001 props layout. |
| Component polling | `usePoll` with partial reloads (`only`) | redesigned | research/inertia-client.md §7. |
| `#[Exposed]` field methods callable from JS (v5) | none; custom components call `/-/eval` or the app's own routes | dropped | An RPC per component path adds attack surface. Eval covers the main uses (ADR-002). |
| `Field::configureUsing()` global defaults | A developer helper function (`func MoneyInput(name string) *form.TextInputField`) | dropped | No mutable global configuration. Plain functions give the same reuse. |
| Primes (`Text`, `Icon`, `Image`, `UnorderedList`) | Entries with static state inside any schema: `entry.Text("x").State("...")` | redesigned | Forms and infolists share one schema, so entries can sit inside forms (`02-component-map.md`). |
| Enum contracts (`HasLabel`, `HasColor`, `HasIcon`) | Optional methods `Label()`, `Color()`, `Icon()` on a named string type, read by an enum-options helper (proposed `form.EnumOptions[E ~string](values ...E)`) | redesigned | Laravel for Go enums are named string types with constants (https://laravel.com/go/docs/models#enum-columns). |

## 6. Forms and validation

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| Field inventory | `form.*` constructors; one registry file per field | ported / deferred per field | Every field is listed in `02-component-map.md`. |
| Common field chrome (label, helper text, hint, affixes, extra-content slots) | `.Label`, `.HelperText`, `.Hint`, `.Prefix`/`.Suffix`/`.PrefixIcon`; slots limited to `.Before(...)` / `.After(...)` components | ported (slots partially) | The shadcn `Field` family plus `InputGroup` (research/shadcn.md §5, §6). Ten slot positions are reduced to two. |
| Validation methods (`required`, `maxLength`, `unique`, `requiredIf`, …) | Builder methods mapped to Laravel for Go `rule.*` (`Required`, `MaxLength`, `Unique`, `RequiredWhen`, `Rules(...)`) | redesigned | A synthesized struct target per schema runs through `validation.For` (ADR-008). |
| `scopedUnique` / `scopedExists` | `Unique()` / `Exists()`, always scoped by resource query and tenant | redesigned | Scoping is the default, so it cannot be forgotten (ADR-008, ADR-010). |
| `validationMessages`, `validationAttribute` | `.ValidationMessage(rule, text)`, `.Label(...)` | ported | ADR-008, "Labels and messages". |
| Errors keyed by state path | Laravel for Go errors keyed by state path → React Hook Form `setError` | ported | ADR-004, ADR-008. |
| Frontend rule attributes (`required`, `maxlength`) | Optional client hints (`panel.ClientValidation(true)`) | ported | ADR-004. |
| Temporary uploads (Livewire `WithFileUploads`) | Staged upload endpoint `/{panel}/-/uploads` with signed tokens | redesigned | Laravel for Go has no staging (ADR-015). |
| Relationship fields (`Select::relationship`, `CheckboxList::relationship`, `Repeater::relationship`) | `.Relationship("author", "name")`; `RelationshipOf[C]` for repeaters | ported | ADR-006 §5. |
| `MorphToSelect` | none in v1 | deferred | Needs `Morphs` registration plus type-and-key UI (research/laravel-go.md Part C, "Relationships"). |
| `createOptionForm` / `editOptionForm` on selects | Nested action modal from a select suffix action | deferred | Uses ADR-007 nested modals; scheduled with relationships. |

## 7. Tables

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `Table` | `table.Table[T]`; columns, filters and actions are created through its methods | redesigned | Typed by `T` without type arguments (ADR-005). |
| Table query pipeline (base query → tab → `modifyQueryUsing` → filters → search → sort → group → paginate) | `data.Source[T].List(ctx, data.Query)`; `data.Models[T]` applies scope, tab, filters, search, sort and paging in the same order | redesigned | ADR-006 §1. |
| `records(fn)` (non-Eloquent data) | Any `data.Source[T]`; `data.Slice[T]` | ported | ADR-006 §1. |
| `paginated([...])`, simple pagination | `t.PerPageOptions(...)`, `t.Pagination(table.Simple)` | ported | ADR-006 §1. |
| Cursor pagination | none in v1 | deferred | Laravel for Go has cursor paging (research/laravel-go.md Part C, "Pagination"); a UI for it is low priority. |
| URL-persisted table state (`filters`, `search`, `sort`, `tab`, `page`) | Query string `page`, `per_page`, `sort`, `search`, `filters[...]`, `tab` | ported | ADR-006 §4. |
| `persist*InSession` | `t.PersistInSession()` | ported | ADR-006 §4. |
| `deferLoading()` | Table rows as an Inertia deferred prop | redesigned | ADR-001. |
| `poll('10s')` | `t.Poll(10*time.Second)` → `usePoll` reloading `data.tables.<id>` | redesigned | research/inertia-client.md §7. |
| Global and per-column search, `splitSearchTerms` | `.Searchable()`, `.SearchableIndividually()`; terms split and AND'ed | ported | ADR-006 §1. |
| Scout search | `search.Query[T]` when the model is searchable | redesigned | ADR-006 §1 (https://laravel.com/go/docs/search). |
| Sorting (`sortable(fn)`), `defaultSort` | `.Sortable()`, `.SortUsing(fn)`, `t.DefaultSort("-col")` | ported | Relationship sorting needs `SortUsing` (ADR-006). |
| Relationship columns (`author.name`), counts and aggregates | Dot paths with eager loading; `t.Count("comments")` needs a `model:"count"` field | ported (with constraint) | ADR-006 §5. |
| Column manager (`toggleable`) | `.Toggleable()`; visibility kept in the client (`useColumnVisibility`) | ported | ADR-006 §4. |
| `reorderableColumns()`, column resizing | none in v1 | deferred | Revisit trigger for TanStack Table (ADR-006 §4). |
| `recordUrl`, `recordAction` (click-to-open) | `t.RecordURL(func(p T) string)`; default is the edit page | ported | ADR-006 §4: rows carry a resolved `url`. |
| Selection (`selectable`, `maxSelectableRecords`, `selectCurrentPageOnly`) | `useTableSelection` with keys or "all matching" | ported | ADR-007, "Bulk actions". |
| Empty state (heading, description, icon, actions) | `t.EmptyState(...)` → shadcn `Empty` | ported | `02-component-map.md`. |
| Filters: deferred by default with an Apply button; `deferFilters(false)` | Deferred by default; `t.LiveFilters()` | ported | `subsystems/tables.md`. |
| Filter indicators | Badges for active filters, removable | ported | `02-component-map.md`. |
| Filter layouts (dropdown, modal, above content, …) | Popover (default), above content, `Sheet` | ported (three layouts) | Other layouts are file edits. |
| Query builder filter (constraints, operators) | none in v1 | deferred | `00-vision-and-scope.md`. |
| Summaries (`Sum`, `Average`, `Count`, `Range`) | none in v1 | deferred | `00-vision-and-scope.md`. |
| Grouping (`groups`, `defaultGroup`) | none in v1 | deferred | `00-vision-and-scope.md`. |
| Reordering records (`reorderable('sort')`, `reorder` ability) | none in v1; ability `resource.Reorder` reserved | deferred | Drag and drop with `@dnd-kit` later (`02-component-map.md`). |
| Editable columns (`SelectColumn`, `ToggleColumn`, `TextInputColumn`, `CheckboxColumn`) | none in v1 | deferred | They need per-cell validation and authorization through the eval or action endpoints. |
| Content grid and row layouts (`Split`, `Stack`, `Panel`, `contentGrid`) | none in v1 | deferred | A card-grid table variant in the registry. |
| `Table::configureUsing()` | Developer helper functions | dropped | Same reason as `Field::configureUsing`. |

## 8. Actions

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `Action` (trigger plus optional modal plus closure) | `action.Action`, `action.RecordAction[T]`, `action.BulkAction[T]` | ported | ADR-007. |
| Trigger styles (button, link, icon button, badge; colour, size, tooltip, badge count) | `.Button()`, `.Link()`, `.IconButton()`, `.Color(theme.X)`, `.Tooltip(...)` | ported | `02-component-map.md`. |
| `url()` / `openUrlInNewTab()` | `.URL(...)`, `.NewTab()` | ported | ADR-007 step 1. |
| `postToUrl()` | `.PostTo(url)` (an Inertia `router.post`) | ported | `subsystems/actions.md`. |
| `actionJs()` | none | dropped | No JS strings from Go. Use a custom component (ADR-002 rationale). |
| `keyBindings([...])` | none in v1 | deferred | A small client feature (`Kbd` exists in shadcn). |
| `visible` / `hidden` / `disabled` | `.VisibleUsing(func(T) bool)`, `.DisabledUsing(...)`, conditions | ported | Resolved per row on the server (ADR-006 §4). |
| `authorize('update')`, `authorizationTooltip`, `authorizationNotification` | `.Authorize(fn)`; a denied action is hidden by default, or `.DisabledWhenUnauthorized()` shows it disabled with a tooltip | ported | ADR-010. |
| `mountedActions` stack (Livewire property) | A client-side action stack in `@tungsten-admin/core`; the server resolves every entry by stable ID on each request | redesigned | ADR-007. |
| Mount (`fillForm`, `mountUsing`, `beforeFormFilled`, `afterFormFilled`) | Static data in the node, or `POST /{panel}/-/actions/mount` with `BeforeFill` / `Fill` / `AfterFill` | redesigned | ADR-007 step 2. |
| Submit pipeline (re-check stack → rate limit → transaction → validate → `before` → `action` → `after` → notify / redirect) | `POST /{panel}/-/actions/run` as an Inertia visit with the same order | ported | ADR-007 step 5. |
| `Halt` / `Cancel` / failure status | `c.Halt()`, `c.Cancel()`, a returned error, or the failure notification | ported | ADR-007. |
| `rateLimit(n)` | `.RateLimit(n)` with Laravel for Go `rate` | ported | ADR-007 (https://laravel.com/go/docs/rate-limiting). |
| `requiresConfirmation()` | `.RequiresConfirmation()` → `AlertDialog` | ported | ADR-007. |
| Modal options (heading, description, icon, width, submit and cancel labels, footer actions, sticky header) | `.ModalHeading`, `.ModalDescription`, `.Modal(action.Width(...))`, `.ModalSubmitLabel`, `.ModalFooterActions` | ported | ADR-007. |
| `slideOver()` | `.SlideOver()` → `Sheet` | ported | ADR-007. |
| `modalContent(view)` | `.ModalSchema(...)` with entries, or a custom component | redesigned | No Blade views. |
| Wizard in a modal (`steps([...])`) | `layout.Wizard` inside `.Schema(...)` | deferred | `00-vision-and-scope.md` (actions, after v1). The endpoint is already designed (ADR-007). |
| Nested modals, `overlayParentActions`, child reads parent data | Stack layers; `c.Parent.Data` | ported | ADR-007, "Nested modals with shadcn". |
| `cancelParentActions()` | `c.CancelParents()` | ported | ADR-007 step 6. |
| Chaining (`replaceMountedAction`) | `c.Replace(nextActionID, args)` | deferred | Designed in ADR-007; listed after v1 in `00-vision-and-scope.md`. |
| `ActionGroup` (dropdown, button group) | `action.Group(...)` → `DropdownMenu` or `ButtonGroup` | ported | `02-component-map.md`. |
| URL deep links (`?action=`, `?tableAction=`, `tableActionRecord`) | `?action=<id>&record=<key>`, opt-in with `.DeepLinkable()` | redesigned | One parameter scheme for every action location (ADR-007). |
| Header, toolbar and empty-state actions | `t.HeaderActions(...)`, `t.EmptyStateActions(...)` | ported | ADR-007 action IDs. |
| Column (cell-click) actions | `.Action(actionID)` on a column | deferred | `subsystems/tables.md`. |
| Bulk actions (`chunkSelectedRecords`, `authorizeIndividualRecords`, `deselectRecordsAfterCompletion`, success counts) | `.Chunked()`, `.AuthorizeEach()`, deselect by default, "3 of 50 skipped" notifications | ported | ADR-007, "Bulk actions". |
| `accessSelectedRecords()` on normal actions | none | deferred | Uncommon. |
| Prebuilt CRUD actions (`CreateAction`, `EditAction`, `ViewAction`, `DeleteAction`, `DeleteBulkAction`) | `t.CreateAction()`, `t.EditAction()`, `t.ViewAction()`, `t.DeleteAction()`, `t.DeleteBulkAction()` | ported | `02-component-map.md`. |
| `Attach` / `Detach` / `Associate` / `Dissociate` (+ bulk) | Relation-manager actions on `table.Table[R]` | ported | Policies are checked, unlike Filament (ADR-010, Part 2). |
| `ForceDelete` / `Restore` (+ bulk) | none in v1 | deferred | Soft deletes (ADR-006 §6). |
| `ImportAction`, `ExportAction`, `ExportBulkAction` | `action.Import[T](importer)`, `action.Export[T](exporter)` | deferred | Queued batches plus database notifications (ADR-007, ADR-014). |
| `SelectAction` | none | dropped | Filament's usage details are UNVERIFIED (research/filament.md §8). A select with a `.Live()` field in an action modal covers the case. |

## 9. Infolists

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| Entries bound to record state (dot paths into relations) | `entry.*` with paths, filled from the record's JSON | ported | ADR-006 §3. |
| `state(fn)` computed state | `.StateUsing(func(c schema.Context) (any, error))` | ported | Evaluated on the server. |
| Entry prefix and suffix actions, `url`, `tooltip` | `.URL(...)`, `.Tooltip(...)`; entry actions later | ported / deferred | `00-vision-and-scope.md` (inline entry actions are later). |
| `lazyLoadedState` (v5) | Deferred props for slow entries | deferred | Not needed in v1. |
| Layout reuse (same Section, Tabs, Grid) | Same `layout.*` components | ported | One schema model. |

## 10. Widgets and dashboard

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| Base widget (`sort`, `columnSpan`, `canView`, lazy by default, polling) | `widget.*` with `.Sort`, `.ColumnSpan`, `.CanView(fn)`; each widget's data is a deferred prop `data.widgets.<id>`; `.Poll(d)` | redesigned | ADR-001 props layout; `usePoll`. |
| `StatsOverviewWidget` (`Stat` with description, icon, colour, sparkline) | `widget.Stats(widget.Stat(...)...)` | ported | `02-component-map.md`. |
| `ChartWidget` (Chart.js; bar, line, pie, doughnut, radar, polar area, scatter, bubble) | `widget.Chart(kind)` rendered with shadcn `chart` (Recharts) | redesigned | shadcn's chart is Recharts (research/shadcn.md §5). Polar area and bubble support in Recharts is UNVERIFIED. |
| Chart filters (`getFilters()`), dashboard filters (`filtersForm`) | none in v1 | deferred | `00-vision-and-scope.md`. |
| `TableWidget` | `widget.Table(...)` wrapping a `table.Table[T]` | ported | Same table runtime. |
| Custom widgets (Blade, v5 JS renderers) | `widget.Custom("app.key")` + a React component registered in `resources/js/tungsten.tsx` | redesigned | ADR-003, "Custom components by key". |
| Dashboard page, columns | Page kind `dashboard`; `panel.Dashboard(widgets...)`, `.Columns(n)` | ported | ADR-011. |
| Multiple dashboards | Custom pages of kind `dashboard` (proposed) | deferred | Not in the v1 list. |
| Resource widgets with `$record`; `ExposesTableToWidgets` | `HeaderWidgets()` receiving the record; table-linked stats later | ported / deferred | `subsystems/widgets.md`. |
| `AccountWidget` | `widget.Account()` | ported | Cheap and expected. |
| `FilamentInfoWidget` | none | dropped | Product branding, with no user value. |

## 11. Notifications

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| Flash notifications (`Notification::make()->success()->send()`) | `notify.Success(title)` etc., delivered with `inertia.Flash` and shown with Sonner | redesigned | Inertia's first-class `flash` page field (ADR-007; research/laravel-go.md Part A, "Inertia"). |
| Duration, persistent, notification actions | `.Duration(d)`, `.Persistent()`, `.Actions(...)` (URL actions) | ported | `subsystems/notifications.md`. |
| Notifications sent from JavaScript | `useNotify()` in `@tungsten-admin/core` | ported | For custom components. |
| Position and alignment | Sonner `position`, set in the developer-owned toaster file | redesigned | A file edit (ADR-003). |
| Database notifications (bell, slide-over, unread count, mark read) | `notify.Channel()` + the `tungsten_notifications` table + `tungsten.unread` | deferred | ADR-014. |
| Broadcast notifications and live refresh (Echo) | Live props (`Lazy(...).Live(...)`) with a `usePoll` fallback | deferred | ADR-014. |

## 12. Auth, authorization and MFA

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| Login, password reset, profile pages | Built-in panel pages on `auth.Attempt`, `auth.SendResetLink[U]`, `auth.ResetPassword[U]`, `auth.UpdatePassword` | ported | ADR-010, Part 1. |
| Registration, email verification, email change verification | none in v1 | deferred | `00-vision-and-scope.md`. |
| `authGuard`, `authPasswordBroker` | none | dropped | One guard per app (ADR-010). |
| `canAccessPanel()` (`FilamentUser`) | `panel.Access(func(c context.Context, u *U) error)` | ported | ADR-010. |
| `HasName`, `HasAvatar`, default avatar provider (ui-avatars.com) | `panel.UserDisplay(func(u *U) (name, avatarURL string))`; initials fallback in `Avatar` | redesigned | No calls to third-party avatar services by default. |
| `revealablePasswords` | A reveal button in `InputGroup` | ported | `02-component-map.md`. |
| Response contracts (`LoginResponse`, …) | `panel.Login(myPage)`, `panel.UseAppLogin("login")` | redesigned | ADR-010. |
| Guest panels | `panel.Guest()` (proposed) | deferred | Rare for admin panels. |
| Policies → pages and actions (`viewAny` … `replicate`) | Optional `Can(c, resource.Ability, *T) error`, calling the app's `auth.Ability[U]` policies | redesigned | Laravel for Go policies are plain functions (ADR-010, Part 2). |
| `strictAuthorization()` | `panel.StrictAuthorization()` | ported | ADR-010. |
| Super-admin before-hook (Laravel `Gate::before`) | `panel.Before(...)` | redesigned | Laravel for Go has no before-hook, so the panel adds one (ADR-010). |
| `viewAny` does not filter rows | Same; rows are filtered in `Query` | ported | ADR-010. |
| Attach / detach skip policies | They check `Update` on the owner and `View` on the related record | redesigned | Closes a Filament gap (ADR-010). |
| MFA: app TOTP, email codes, recovery codes, required setup, challenge outside login | `panel.MFA(mfa.App(), mfa.Email(), mfa.Required())` | deferred | ADR-010, Part 3. |

## 13. Multi-tenancy

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `tenant(Model, slugAttribute, ownershipRelationship)` | `panel.Tenancy(tenancy.New[U, Tn](tenancy.Config[U, Tn]{...}))` | deferred | ADR-010, Part 4. |
| `HasTenants::getTenants`, `canAccessTenant` | `Config.Tenants`, `Config.CanAccess` | deferred | ADR-010. |
| Route-prefix and domain tenancy | `/{tenant}` segment, or `routing.Domain` | deferred | ADR-010, ADR-011. |
| Global-scope scoping plus auto-association | `tenancy.Scoped[T]` wrapping `data.Source[T]` | redesigned (deferred) | There are no global scopes in Laravel for Go (ADR-010, option B rejected). |
| `scopedUnique` / `scopedExists` | Rules scoped automatically | redesigned (deferred) | ADR-008, ADR-010. |
| Tenant registration and tenant profile pages, tenant menu and switcher | Schema-based pages and a menu in the shell | deferred | `subsystems/tenancy.md`. |
| Tenant billing (`BillingProvider`, Spark) | none | dropped | Out of scope for the framework. A plugin can add middleware and pages. |

## 14. Plugins, render hooks and extension

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `Plugin` contract (`getId`, `register(Panel)`, `boot(Panel)`) | `plugin.Plugin` with `ID()` and `Register(p panel.Registrar) error` | redesigned | No per-request `boot`. The registrar is a non-generic view of the panel (glossary; `subsystems/plugins-and-extensibility.md`). |
| `static make()` resolved from the container | A plain constructor | dropped | No service container. |
| Standalone plugins (custom fields, columns, entries) | A Go constructor returning a `schema.Component` with wire type `custom` + a registry item registering its React key | redesigned | ADR-001, ADR-003. |
| `FilamentAsset::register` (CSS/JS) | The plugin's own shadcn registry items | redesigned | One frontend build in the host (ADR-003). |
| Render hooks returning HTML (`panels::sidebar.nav.start`, …) | `panel.RenderHook(hook.SidebarNavStart, component)` with `schema.Component` values and optional scopes | redesigned | Hooks carry wire nodes, not HTML (`subsystems/plugins-and-extensibility.md`). |
| Render hook scopes (page or resource classes) | `.Scope(...)` by resource or page kind | ported | Same. |
| Macros | none | dropped | Not idiomatic Go. Use helper functions and embedding. |
| Container-bound response classes | Override pages and hooks | redesigned | ADR-010 (`panel.Login(myPage)`). |
| Custom class generators (nette/php-generator) | none | dropped | Generators are plain console commands (`subsystems/console-generators.md`). |

## 15. Theming, icons and i18n

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| Semantic colours (`primary`, `danger`, `warning`, `success`, `info`, `gray`), palette generation | `theme.Theme{Primary, Gray, Colors}`; `theme.Success` etc.; OKLCH generation in Go | ported | ADR-009. |
| Contrast-aware shade selection (`ComponentColorMap`) | Token pairs (`--success` / `--success-foreground`) chosen at palette generation | redesigned | ADR-009. |
| `viteTheme()` per-panel Tailwind build, `make:filament-theme` | none in v1 | deferred | Per-panel CSS builds were rejected for v1 (ADR-009, option C). |
| CSS hook classes (`fi-*`) | none; edit the developer-owned component files | redesigned | The developer owns the markup (ADR-003). |
| Fonts (`font()`, Bunny provider) | `theme.Font{Family, URL}` through head metadata | ported | ADR-009. |
| `monoFont`, `serifFont` | none in v1 | deferred | Set by CSS variables in `app.css` meanwhile. |
| Dark mode (`darkMode`, `defaultThemeMode`, `themeSwitcher`) | `theme.DarkModeOff/Light/Dark/System` + a switcher in the user menu | ported | ADR-009. |
| Brand name, logo, dark logo, favicon | `panel.Brand(...)`, `panel.Logo(light, dark)`, favicon through head metadata | ported | `subsystems/panels.md`. |
| Heroicons, `FilamentIcon::register` aliases | Lucide names as `icon.*` constants (shadcn's default icon library); aliases dropped | redesigned | shadcn rewrites icons to the host's library at install (research/shadcn.md §9). Aliases are replaced by editing files. |
| Translations (about 60 locales, `__()` labels, `translateLabel`) | `lang.T`, `lang.Key`, an embedded JSON catalogue; English in v1 | redesigned | Laravel for Go has no translation system (ADR-012). |
| `filament:check-translations` | A CI check over the catalogue, plus `tungsten:doctor` | redesigned | ADR-012. |
| Auto labels from names | Derived labels (`published_at` → "Published at") | ported | ADR-012. |

## 16. Console generators

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `filament:install --panels` | `laravel tungsten:install` (frontend), and it prints the Go registration snippet | redesigned | It does not edit Go files, because registration is explicit (ADR-003). |
| `filament:upgrade`, `filament:assets` | `laravel tungsten:upgrade` (npm + registry sync + lock) | redesigned | ADR-003. |
| `filament:about` | `laravel tungsten:doctor` | redesigned | Also checks version matching (ADR-003). |
| `make:filament-panel` | `make:tungsten-panel` | ported | `subsystems/console-generators.md`. |
| `make:filament-resource [--generate] [--simple] [--view]` | `make:tungsten-resource` (reads the model with `go/ast`, columns with `schema.Columns`) | ported | `subsystems/console-generators.md`. |
| `make:filament-page`, `make:filament-widget` | `make:tungsten-page`, `make:tungsten-widget` | ported | Same. |
| `make:filament-user` | `make:tungsten-user` | ported | Same. |
| `make:filament-relation-manager` | `make:tungsten-relation-manager` | deferred | `00-vision-and-scope.md`. |
| `make:filament-form-field` / `-infolist-entry` / `-table-column` / `-schema-component` (`--react`) | `make:tungsten-field` (Go constructor + TSX + registration) | deferred | Same. |
| `make:filament-cluster` | none | deferred | Clusters are later. |
| `make:filament-theme` | none | dropped | No per-panel themes in v1 (ADR-009). |
| `make:filament-form` / `-table` / `-schema` / `-livewire-*` | none | dropped | Schemas are plain Go functions, and there are no Livewire components. |
| `make:filament-importer` / `-exporter` | `make:tungsten-importer` / `make:tungsten-exporter` | deferred | Import and export are later (ADR-007). |
| `filament:cache-components`, `filament:optimize`, `make:filament-issue` | none | dropped | No discovery; issue templates belong on GitHub. |

## 17. Testing helpers

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| `livewire(Page::class, …)` testables | `tungstentest.Panel(client, "admin").List/Create/Edit(...)` over `laraveltest` | redesigned | Real HTTP requests with Inertia headers (ADR-016). |
| `Filament::setCurrentPanel`, `setTenant` | `tungstentest.Panel(client, id)`; tenant later | ported / deferred | ADR-016. |
| Form helpers (`fillForm`, `assertHasFormErrors`, `assertFormFieldHidden`, …) | `Fill`, `Submit`, `AssertHasErrors`, `AssertFieldHidden`, `AssertFormState` | ported | Visibility uses `cond.Eval` (ADR-016). |
| Table helpers (`assertCanSeeTableRecords`, `searchTable`, `sortTable`, `filterTable`) | `AssertCanSeeRecords`, `Search`, `SortBy`, `Filter` | ported | ADR-016. |
| Action helpers (`callAction`, `TestAction::make()->table($record)`, `assertActionHidden`) | `CallAction`, `CallRecordAction`, `CallBulkAction`, `AssertActionHidden` | ported | ADR-016. |
| `assertNotified` | `AssertNotified(title)` | ported | ADR-016. |
| `Repeater::fake()` (predictable UUID keys) | Not needed | dropped | Paths are index-based (section 5 of this map). |
| Wizard helpers (`goToNextWizardStep`) | `NextStep()` | deferred | With modal wizards. |
| Summary assertions, `ImportFake` / `ExportFake` | none in v1 | deferred | The features are later. |

## 18. Livewire-coupled mechanisms

| Filament concept | Go / Inertia equivalent | Status | Reason |
|---|---|---|---|
| Server-held component state and snapshot diffing | Stateless requests: the page props (ADR-001) plus explicit state in eval, action and form requests | redesigned | ADR-001, ADR-002, ADR-007. |
| Model re-hydration between requests | Records reloaded by key through the scoped `data.Source` on every request | redesigned | ADR-006, "Security". |
| Livewire events (`dispatch`, `open-modal`, refresh sidebar) | Effects arrive through Inertia responses (flash, redirect, partial reload with `only`); a small client event bus in core for custom components | redesigned | `subsystems/plugins-and-extensibility.md`. |
| Rate limiting keyed on the component | `rate` keyed on user + action ID | redesigned | ADR-007. |
| Session-persisted state (filters, tabs, collapsed sections) | `t.PersistInSession()` for tables; client storage for UI-only state | redesigned | ADR-006 §4. |
| Alpine-only client features (masks, JS select, date picker, FilePond, Chart.js, Mousetrap) | React and shadcn components, plus libraries named in `02-component-map.md` | redesigned | Fixed decision 2. |
