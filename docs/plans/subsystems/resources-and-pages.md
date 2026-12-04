# Subsystem: Resources and pages

A **resource** binds a record type `T` to an admin CRUD surface: a list page with a table, create and edit pages with a form, an optional view page with an infolist, relation managers, and the routes, authorization and lifecycle hooks around them. The developer implements `resource.Definition[T]` (two methods). Every further behaviour is an optional interface the framework detects by type assertion (ADR-005). This document fixes the full list of those interfaces, the page set, and the create, edit and delete pipelines.

**Status**

| Feature | Status | Reason |
|---|---|---|
| List, create, edit, view pages | v1 | Core |
| Record title, labels, slug | v1 | |
| Lifecycle hooks (fill, validate, create, save, delete) | v1 | Filament's main extension points (research/filament.md §4) |
| `Halt` / `Cancel` control flow | v1 | |
| Custom resource pages (record pages, list-level pages) | v1 | Escape hatch inside a resource |
| Relation managers (has-many, belongs-to-many) | v1 | Listed in 00 |
| "Simple" resources (list page only; create and edit in modals) | v1 | Listed in 00 |
| List tabs (`?tab=`) | v1 | ADR-006 already reserves `tab` and `data.Query.Scopes`; see `tables.md` |
| Record sub-navigation | later | 00 |
| Replicate | later | 00 (actions) |
| Soft-delete support (`Config.SoftDeletes`) | later | Not in the ORM (ADR-006 §6) |
| Nested resources (`/courses/{course}/lessons`) | later | Needs parent route binding through the whole page set. Relation managers cover most uses |
| Configurable resources (one definition, several registrations) | dropped | Go can register the same definition twice with different `Config` values from a constructor, so no special mechanism is needed |
| Directory discovery | dropped | Explicit registration (fixed decision 6) |

## Responsibilities

- Wrap a `Definition[T]` in `*resource.Resource[T]` and expose it as `resource.Any` to the panel.
- Derive defaults: slug (kebab-case plural of the type name, e.g. `BlogPost` becomes `blog-posts`), labels, and record title.
- Register the page routes (ADR-011) and render each page as `wire.Page` with its `data.*` props (ADR-001).
- Load records by key only through the resource's scoped `data.Source[T]` (ADR-006), on every request.
- Run the create, edit and delete pipelines, including hooks, the transaction, notifications and redirects.
- Authorize every page and record operation through `Can` (ADR-010).
- Host relation managers as deferred tables on edit and view pages.

**Not responsible for:** field behaviour (`forms.md`), the table query (`tables.md`), action mechanics (`actions.md`), or validation internals (ADR-008).

## Go API sketch

```go
package resource

type Definition[T any] interface {
	Form(s *schema.Schema) *schema.Schema
	Table(t *table.Table[T]) *table.Table[T]
}

func New[T any](def Definition[T]) *Resource[T]

type Resource[T any] struct { /* def, config, field map, source */ }

// Any is what a panel stores.
type Any interface {
	Slug() string
	routes(r *routing.Router, p panelHandle) // unexported
}

type Config struct {
	Slug        string   // default: kebab-case plural of T's name
	Label       string   // default: "Post"
	PluralLabel string   // default: "Posts"
	RecordTitle string   // state key used as the record's title, e.g. "title"; default: "#<key>"
	Navigation  Nav      // navigation.md
	Simple      bool     // list page only; create, edit and view open in modals
	Tenancy     TenantMode // later (ADR-010): TenantDefault, TenantNone, TenantVia("project.team_id")
}

type Context struct {
	context.Context          // the request; satisfies model, auth and services helpers
	Operation schema.Operation
	Panel     string
	Page      PageKind       // ListPage, CreatePage, EditPage, ViewPage, CustomPageKind
}

func (c Context) Halt(opts ...HaltOption) error   // stop; keep the form open; rollback unless resource.Commit
func (c Context) Cancel(opts ...HaltOption) error // stop; leave the page (redirect back to the list)
func (c Context) Notify(n notify.Notification)
func (c Context) Redirect(url string)
```

### Optional interfaces (the full list)

Each optional interface is a named type, so a developer can assert it with `var _ resource.Authorizer[models.Post] = PostResource{}`.

| Interface | Method | Runs at |
|---|---|---|
| `Configurer` | `Configure(c *Config)` | Once, at `resource.New` (startup) |
| `WithInfolist` | `Infolist(s *schema.Schema) *schema.Schema` | View page render; enables the view page and `ViewAction` (`infolists.md`) |
| `WithRelations` | `Relations() []Relation` | Edit and view page render (deferred tables) |
| `WithPages[T]` | `Pages(p *Pages[T])` | Startup: disable or add pages |
| `WithHeaderActions[T]` | `HeaderActions(page PageKind, a *action.Factory[T]) []action.Any` | Each page render; replaces the defaults (list: Create; edit: View, Delete; view: Edit) |
| `WithTitle[T]` | `RecordTitle(rec T) string` | Breadcrumbs, page title, delete confirmations; overrides `Config.RecordTitle` |
| `Scoper[T]` | `Query(c Context, q *model.Builder[T]) *model.Builder[T]` | Every load: list, `Find`, options, bulk keys, exists and unique rules (ADR-006) |
| `WithSource[T]` | `Source() data.Source[T]` | Startup; replaces `data.Models[T]()` (then `Scoper` is ignored, and the source must scope itself) |
| `WithEagerLoad` | `EagerLoad() []string` | Every list and `Find`; added to `With(...)` |
| `Authorizer[T]` | `Can(c Context, a Ability, rec *T) error` | Every page, row, action and endpoint (ADR-010) |
| `WithNavigationBadge` | `NavigationBadge(c Context) (panel.Badge, error)` | Deferred `badges` group (`navigation.md`) |
| `FillMutator[T]` | `MutateBeforeFill(c Context, rec *T, s schema.State) error` | Edit and view: after `rec` is marshalled to state, before the form receives it |
| `BeforeValidator` | `BeforeValidate(c Context, s schema.State) error` | Create and edit: before validation |
| `AfterValidator` | `AfterValidate(c Context, s schema.State) error` | Create and edit: after validation and dehydration |
| `CreateMutator` | `MutateBeforeCreate(c Context, s schema.State) error` | Create: after `AfterValidate`, before state is applied to a new `T` |
| `BeforeCreator[T]` | `BeforeCreate(c Context, rec *T, s schema.State) error` | Create: after state is applied to `rec`, before `Source.Create` |
| `RecordCreator[T]` | `CreateRecord(c Context, rec *T, s schema.State) error` | Create: **replaces** `Source.Create` (Filament's `handleRecordCreation`) |
| `AfterCreator[T]` | `AfterCreate(c Context, rec *T) error` | Create: after relationships are saved, inside the transaction |
| `SaveMutator[T]` | `MutateBeforeSave(c Context, rec *T, s schema.State) error` | Edit: after `AfterValidate`, before state is applied to the loaded record |
| `BeforeSaver[T]` | `BeforeSave(c Context, rec *T, s schema.State) error` | Edit: after state is applied, before `Source.Update` |
| `RecordUpdater[T]` | `UpdateRecord(c Context, rec *T, changed data.Values) error` | Edit: **replaces** `Source.Update` |
| `AfterSaver[T]` | `AfterSave(c Context, rec *T) error` | Edit: after relationships are saved, inside the transaction |
| `BeforeDeleter[T]` | `BeforeDelete(c Context, rec *T) error` | Delete action and bulk delete, per record, before `Source.Delete` |
| `AfterDeleter[T]` | `AfterDelete(c Context, rec *T) error` | Delete: after `Source.Delete`, inside the transaction |
| `WithRedirects` | `RedirectAfter(c Context, op schema.Operation, key string) string` | Create and edit: overrides the default redirect |

`BeforeSave` and `AfterSave` run on **edit only**, as in Filament (research/filament.md §4, "Page lifecycle hooks"). Logic for both operations goes in `AfterValidate` or the model's own `Creating`/`Updating` hooks (https://laravel.com/go/docs/models; research/laravel-go.md Part C, "Models").

### Pages, relation managers and custom pages

```go
type Pages[T any] struct { /* ... */ }
func (p *Pages[T]) Disable(kinds ...PageKind)                        // e.g. no view page
func (p *Pages[T]) Add(pg *Page[T])

// A custom page inside a resource: list-level (/admin/posts/stats) or record-level (/admin/posts/{key}/history).
func ListLevel[T any](slug string) *Page[T]
func RecordLevel[T any](slug string) *Page[T]
func (pg *Page[T]) Title(s string) *Page[T]
func (pg *Page[T]) Content(fn func(c schema.Context, s *schema.Schema) *schema.Schema) *Page[T]
func (pg *Page[T]) Handle(h func(r *web.Request, rec *T) *web.Response) *Page[T] // React escape hatch via tungsten.Render

// Relation managers (ADR-006 §5). Both types are explicit because Go cannot infer them from a value.
type Relation interface{ Name() string }
func Manage[T, R any](relation string, def RelationDefinition[R]) Relation

type RelationDefinition[R any] interface {
	Form(s *schema.Schema) *schema.Schema
	Table(t *table.Table[R]) *table.Table[R]
}
```

**Usage:**

```go
func (PostResource) Relations() []resource.Relation {
	return []resource.Relation{
		resource.Manage[models.Post, models.Comment]("comments", CommentsRelation{}),
		resource.Manage[models.Post, models.Tag]("tags", TagsRelation{}),
	}
}

func (PostResource) MutateBeforeCreate(c resource.Context, s schema.State) error {
	s.Set("author_id", auth.User[models.User](c).ID)
	return nil
}

func (PostResource) AfterCreate(c resource.Context, p *models.Post) error {
	if p.Status != models.PostPublished {
		return nil
	}
	_, err := queue.Dispatch(c, jobs.NotifySubscribers{PostID: p.ID}) // waits for the commit when inside db.Transaction
	return err
}

var _ resource.AfterCreator[models.Post] = PostResource{}
```

`schema.State.Set` writes one path. `queue.Dispatch(ctx, job) (queue.JobID, error)` inside `db.Transaction` waits for the commit (https://laravel.com/go/docs/queues#dispatching-jobs, #jobs-and-database-transactions).

A relation manager's kind (has-many or belongs-to-many) comes from the parent's `model:"..."` tag in the field map. The kind decides the default actions:

| Relation kind | Header actions | Row actions | Bulk |
|---|---|---|---|
| `has_many`, `morph_many` | Create, Associate | Edit, Dissociate, Delete | Dissociate, Delete |
| `belongs_to_many`, `morph_to_many` | Create, Attach | Edit, Detach | Detach |

On a view page, a relation manager is read-only: no mutating actions, as in Filament (research/filament.md §4, "Relation managers").

## Wire / TypeScript

Page kinds are `resource.list`, `resource.create`, `resource.edit` and `resource.view` (ADR-011). Props:

```ts
export interface ResourcePage extends WirePage {
    kind: 'resource.list' | 'resource.create' | 'resource.edit' | 'resource.view';
    resource: { slug: string; label: string; pluralLabel: string; simple: boolean };
    record?: { key: string; title: string };        // edit and view
    body: WireNode[];                               // list: [table node]; create/edit: [form schema]; view: [infolist]
    relations?: { name: string; label: string; table: string }[];  // table id -> data.tables.<id> (deferred)
    formActions?: WireNode[];                       // Save, Save & create another, Cancel
}
// data.record: Record<string, unknown> (ADR-001), the form state for create/edit and the entry state for view.
```

**React contract.** The page-kind components live in the registry (`components/tungsten/pages/*.tsx`):

- `ListPage` renders `<NodeRenderer nodes={page.body}/>`, where the body is the table node (`tables.md`).
- `CreatePage` and `EditPage` render `<SchemaForm>`:
  - `useSchemaForm('form')` (ADR-004)
  - submit via `router.post/put` to `<panel>.<slug>.store/update`
  - form actions in a sticky footer
- `ViewPage` renders `<NodeRenderer nodes={page.body} state={data.record}/>`.
- Relation managers render as `Tabs` under the form, one per relation. Each tab body is a `<Deferred data="data.tables.relation.<name>">` table (research/inertia-client.md §4.2).

## shadcn components

- `card` (form sections; `schemas.md`)
- `tabs` (relation managers)
- `button` (form actions)
- `alert-dialog` (delete; unsaved changes)
- `skeleton` (deferred tables)
- `breadcrumb` (`navigation.md`)

Gap: none.

## Server behaviour

### Load (edit and view)

1. Resolve the key with `r.PathValue("key")` (https://laravel.com/go/docs/routing#route-parameters).
2. Call `Source.Find(ctx, key)`. The default source applies `Scoper.Query` and the tenant scope (ADR-006, ADR-010). `db.IsNotFound` gives 404.
3. `Can(ViewAny)` and then `Can(View)` or `Can(Update)` on the record; a denial gives 403 (ADR-010).
4. Fill:
   1. `json.Marshal(rec)`, limited to the schema's paths;
   2. each field's `FormatStateUsing`;
   3. relationship fields load their state (`forms.md`);
   4. `MutateBeforeFill`.
5. Render `wire.Page` with `data.record`. Relation managers go in as `inertia.Defer` (https://laravel.com/go/docs/inertia#deferred-props).

### Create pipeline (`POST /{panel}/{slug}`)

Mirrors Filament's `CreateRecord::create` (research/filament.md §4).

1. **Authorize:** `Can(Create, nil)`.
2. **Bind:** `r.Bind[map[string]any]()` decodes the body into the raw state. Uploads arrive as tokens (ADR-015), not files (https://laravel.com/go/docs/requests#retrieving-input; research/laravel-go.md Part B §3).
3. **Transaction:** `db.Transaction(ctx, fn)`. Everything below runs with the transaction's ctx (https://laravel.com/go/docs/database#transactions).
4. `BeforeValidate`.
5. **Validate and dehydrate** (ADR-008):
   1. evaluate visibility;
   2. drop hidden, disabled and `Dehydrated(false)` fields;
   3. validate;
   4. per-field `DehydrateStateUsing`.
6. `AfterValidate`.
7. `MutateBeforeCreate`.
8. **Apply** the state to a zero `T` through the field map (ADR-006 §3), then set the tenant foreign key (later).
9. `BeforeCreate`.
10. `CreateRecord` if implemented, else `Source.Create`. Model `Creating` hooks and `Created` events fire inside it (research/laravel-go.md Part C, "Models").
11. **Save relationships:** many-to-many `Sync`, relationship repeaters, file-upload moves, layout relationships (`forms.md`).
12. `AfterCreate`.
13. **Commit.**
14. **Notify:** flash the "Created" notification with `inertia.Flash(r, "notification", n)` (https://laravel.com/go/docs/inertia#flash-data; `notifications.md`).
15. **Redirect:** `RedirectAfter`, else edit (or view when there is no edit page), else list. "Create & create another" (`?another=1`) redirects back to create, with the fields listed in `.KeepWhenCreatingAnother()` passed through the session flash.

### Edit pipeline (`PUT /{panel}/{slug}/{key}`)

1. **Load and authorize:** `Find` through the scope, then `Can(Update, rec)`.
2. Bind the state.
3. Begin the transaction.
4. `BeforeValidate`.
5. Validate and dehydrate. `Unique()` ignores this record (ADR-008).
6. `AfterValidate`.
7. `MutateBeforeSave`.
8. Apply the state to a copy of `rec` and compute `changed` (ADR-006 §3).
9. `BeforeSave`.
10. `UpdateRecord`, else `Source.Update(ctx, &rec, changed)`. Nothing is written when `changed` is empty.
11. Save relationships.
12. `AfterSave`.
13. Commit.
14. Flash the "Saved" notification.
15. Redirect back to edit, so the page reloads with fresh `page` and `data.record` (ADR-001), unless `RedirectAfter` says otherwise.

### Delete (`DELETE /{panel}/{slug}/{key}`, also used by `DeleteAction`)

Load through the scope → `Can(Delete, rec)` → transaction → `BeforeDelete` → `Source.Delete` → `AfterDelete` → commit → flash "Deleted" → redirect to the list. Bulk delete is in `actions.md`.

### Control flow

| Signal | Returned from | Effect |
|---|---|---|
| `return c.Halt()` | any hook | Roll back (or commit with `resource.Commit`). Redirect back with the input and the notification if one was set. The form stays as the user left it. |
| `return c.Cancel()` | any hook | Roll back. Redirect to the list. |
| `return form.Invalid("slug", "Taken")` or `validation.Errors` | any hook | Roll back. Redirect back with errors in the default bag (ADR-008). |
| any other `error` | any hook | Roll back. Report it, then show a 500 page inside the shell (`panels.md`). |

## Dependencies

- **Subsystems:** `schemas.md`, `forms.md`, `tables.md`, `infolists.md`, `actions.md`, `navigation.md`, `notifications.md`, `auth-and-mfa.md` (`Can`).
- **Laravel for Go:**
  - `model.Query[T]`, `model.Create`, `model.Update`, `model.Delete`, `model.Related` (https://laravel.com/go/docs/models; https://laravel.com/go/docs/model-relationships#querying-related-models)
  - `db.Transaction` (https://laravel.com/go/docs/database#transactions)
  - `r.Bind` (https://laravel.com/go/docs/requests#retrieving-input)
  - `inertia.Render`, `inertia.Defer`, `inertia.Flash` (https://laravel.com/go/docs/inertia)
  - Inertia redirects become 303 after PUT and DELETE (https://laravel.com/go/docs/inertia#redirects)
  - `auth.Authorize` (https://laravel.com/go/docs/authorization)

## Testing

`tungstentest`:

- `List(slug)`
- `Create(slug).Fill(state).Submit()`
- `Edit(slug, key).AssertFormState(...)`
- `.Submit().AssertHasErrors(...)`, `AssertHasNoErrors()`, `AssertNotified("Saved")`, `AssertRedirectTo(route)`
- `View(slug, key).AssertEntry("title", "Hello")`
- `Edit(...).Relation("comments").AssertCanSeeRecords(...)`, which loads the deferred table with `LoadDeferredGroups` (https://laravel.com/go/docs/inertia#testing-partial-reloads)

Hook behaviour is asserted with the database assertions (https://laravel.com/go/docs/testing#database-assertions).

## Open questions

1. **Hooks as optional interfaces, or as function fields on `Config`?** Recommended: interfaces (ADR-005). They keep `T` typed and are asserted at compile time.
2. **Should `BeforeSave`/`AfterSave` also run on create, which Rails developers would expect?** Recommended: no. Follow Filament's semantics, and document `AfterValidate` and model hooks for shared logic.
3. **Default redirect after create: edit, view or list?** Recommended: edit if it exists, as in Filament, configurable per panel with `panel.CreateRedirect(resource.ToList)`.
4. **Database transactions on by default?** Recommended: yes. Filament makes them opt-in, but a Go app has no reason to pay for partial writes.
5. **Should `Manage[T, R]` infer `T` from the owning resource?** Recommended: not in v1. A generic method on `*Resource[T]` cannot be called from inside `Relations()` without access to the resource value. Revisit if a `Relations(r *resource.Relations[T])` shape reads better in Milestone 6.

## Milestone 4 result (2026-12-03)

- **Simple resources.** `Config.Simple = true` registers the list page only. The create, store, edit and update routes do not exist (404). `CreateAction`, `EditAction` and `ViewAction` open modals that use the resource's form, rules and abilities. A modal create goes back to the list (open question 3 applies to page creates only).
- **Header actions.** `WithHeaderActions[T]` replaces the defaults: Create on the list page, and Delete on the edit page. View is not a default, because the view page arrives with infolists (M7). Record actions are allowed on the edit page only, and a startup check rejects duplicate names. Header actions run in a transaction (open question 4), as every action does.

## As built (M6)

- A resource lists its relation managers with `Relations() []resource.Relation`, each made by `resource.Manage[T, R](name, definition)`. The definition has `Form` and `Table`, and may have `ConfigureRelation(*resource.RelationConfig)` (label, record label, record title) and `Can`.
- For each owner record, the manager is an inner resource of `R` whose query is `model.Related[R, T](owner, name)`, inside the definition's `Query` scope. It renders on the **edit page only**; view pages come in M7.
- Default actions, added only for the kinds of action the definition's table declares none of: `has_many` gets Create and Associate in the header, Edit, Dissociate and Delete on rows, and Dissociate and Delete in bulk; `belongs_to_many` gets Create and Attach, Edit and Detach, and Detach in bulk. Associate and Dissociate need a nullable foreign key.
- New abilities: `Attach`, `Detach`, `Associate`, `Dissociate`. Every relation action needs `Update` on the owner. The Attach and Associate pickers offer only records within the related resource's scope that aren't linked yet; Associate offers records of other owners too, and moves them. The picker's keys are re-checked against the same query on submit.
- `tungstentest`: `FormTester.Relation(name)` returns a `RelationTester` with `Search`, `SortBy`, `AssertCanSeeRecords`, `AssertRecordOrder`, `MountAction`, `CallRecordAction`, `Select`, `CallBulkAction` and `Reload`. `FormTester.SearchOptions`/`ActionTester.SearchOptions` return options to assert with `AssertOptions` and `AssertHasMore`. `FormTester.Upload`, `UploadResponse`, `DiscardUpload` and the `tungstentest.Image` and `NewFile` helpers cover uploads.

## As built (M7)

- **View pages.** `GET /{slug}/{key}`, named `<panel>.<slug>.view`, exists when the definition implements `WithInfolist`, except on simple resources and relations. The page needs the View ability. Its body is the infolist, rendered statically (`subsystems/infolists.md`). Its title is "View :title" and its breadcrumb is "View". It sends no `data.record`.
- **Default header actions** now depend on the view page. The view page gets Edit. When a view page exists, the edit page gets View and Delete; without one, it gets Delete only. `WithHeaderActions` covers the view page too, and record actions are allowed there.
- **Relation managers on view pages.** They show under the infolist, read-only. Header and bulk actions are dropped, and of the row actions only view-only ones are kept. The server resolves actions from that read-only table, so a forged Dissociate posted from a view page is a 403. This replaces "edit page only" in "As built (M6)".
- **Resource widgets**: see `subsystems/widgets.md`, "As built (M7)". `page.header` and `page.footer` hold the widget grids.

## As built (M8, first half)

- **Custom pages** are `panel.Page(slug)` values, not `page.Custom`. They render through the single `tungsten/Page` component with the kind `custom` (or `dashboard` for widget pages), except `Handle` pages that call `tungsten.Render`. `panel.md` lists the five bodies.
- **Custom sources.** A definition with `Source() data.Source[T]` (`resource.WithSource[T]`) lists, finds, creates, updates and deletes through that source. `T` still needs a key field and JSON names, for the field map. Update gets the record with the new values set, plus the changed values. Bulk actions find the listed keys one by one, or page through `List` for "all matching". Relation managers, relationship fields, `Unique`, tab badges and model `Query` callbacks on tabs and custom filters are refused at startup, because they need a model. A relationship select that points at such a resource has no query and is not resolved through it.

## As built (M12, second half)

- `resource.Reorder` is a new ability, asked for the reorder toggle, view and POST. Resources without `Can` allow it, like the others.
- `Config.GlobalSearch` and `Config.GlobalSearchLimit` opt a resource into the panel's global search (`navigation.md`, "As built (M12)"). `WithGlobalSearchDetails[T]` adds lines under each result; records come with the relationships the table's columns read.
- A custom source must implement `data.Summarizer` when its table has summaries and `data.Reorderer` when it is reorderable; startup says which is missing.
