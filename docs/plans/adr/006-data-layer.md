# ADR-006: Data layer

- **Status:** Accepted (planning)
- **Related:** ADR-001 (`data.tables.<id>` props), ADR-005, ADR-010 (tenancy scoping), `subsystems/tables.md`, `subsystems/forms.md`

## Context

A resource must list, find, create, update and delete records of type `T`, and support these table features:

- pagination
- sorting by a user-chosen column
- search across several columns
- filters
- relationship columns with eager loading
- relationship fields such as a select backed by a relation, a many-to-many checkbox list, or a repeater with its own relationship

These facts from Laravel for Go decide the design (research/laravel-go.md Part C):

- **Models are plain structs.** `model.Query[T]()` returns an immutable `*model.Builder[T]`. Every clause takes column names as runtime strings: `Where(col, op, v)`, `WhereLike(col, pattern, caseSensitive)`, `OrderByDirection(col, db.ParseDirection(s))`, `WhereGroup`, `When`, `Scope`. `Where` operators come from a fixed allowlist, identifiers are quoted, and values are bound (https://laravel.com/go/docs/models#filtering-models, https://laravel.com/go/docs/queries#comparing-columns-and-values).
- **Unknown column names panic**, and a qualified name like `other.col` skips the check. The docs tell callers to allowlist user-supplied column names (https://laravel.com/go/docs/models#filtering-models; src: model/model.go:388-418).
- **Field metadata:** `db.Fields(reflect.Type)` lists each field's database column and index path; `model.KeyField` gives the primary key. There is no relationship metadata API, so `model:"..."` tags must be parsed by us (src: db/scan.go, model/reflected.go).
- **Relationships:** eager loading by name with `With("author", "comments.user")`. Existence filters take strings: `Has`, `WhereRelation`, `HasCount`, `OrderByCount`. `WhereHas[R]` and `WithQuery[R]` need `R` at compile time. `WithCount` needs a `model:"count"` field declared on `T` (https://laravel.com/go/docs/model-relationships#eager-loading).
- **Pagination:** `Paginate(ctx, pagination.Page)` returns a length-aware paginator with Laravel's JSON shape. `WithQueryString()` keeps filters in page links. `r.Page(size)` reads `?page=` (https://laravel.com/go/docs/pagination).
- **No mass assignment.** `model.Update(ctx, &m, db.Values)` writes changed columns only. `model.Create(ctx, &m)` takes a struct (https://laravel.com/go/docs/models#updating-models).
- **No soft deletes** in the ORM (research/laravel-go.md Part C, "Soft deletes").
- **`db.Table(name)`** offers the same clause API without struct validation (https://laravel.com/go/docs/queries).

## Decision

### 1. A `data.Source[T]` interface, with `data.Models[T]` as the default

```go
package data

type Source[T any] interface {
	List(ctx context.Context, q Query) (Page[T], error)
	Find(ctx context.Context, key string) (T, error)                 // returns an error satisfying db.IsNotFound for 404s
	Create(ctx context.Context, rec *T) error
	Update(ctx context.Context, rec *T, changed Values) error         // changed: column -> value
	Delete(ctx context.Context, rec *T) error
	Key(rec T) string
}

// Optional capabilities, detected by type assertion:
type BulkDeleter[T any] interface{ DeleteMany(ctx context.Context, keys []string) (int, error) }
type Counter interface{ Count(ctx context.Context, q Query) (int, error) }  // for "select all matching"
type Exporter[T any] interface{ Each(ctx context.Context, q Query, fn func(T) error) error }

type Query struct {
	Page     int
	PerPage  int
	Sort     []Sort            // validated against the table's sortable columns before it reaches a source
	Search   string            // global table search
	Columns  map[string]string // per-column search
	Filters  map[string]any    // filter id -> decoded filter state
	Scopes   []string          // active tab or scope ids
	With     []string          // relations to eager-load, derived from visible columns
}

type Page[T any] struct {
	Items      []T
	Total      int   // -1 when unknown (simple pagination)
	Page       int
	PerPage    int
	HasMore    bool
}
```

`data.Models[T](opts ...ModelOption) Source[T]` implements the interface on `model.Query[T]()`:

| Query part | Implementation |
|---|---|
| Base | `model.Query[T]()`, then the resource's optional `Query(c, q)` scope (ADR-005), then the tenant scope (ADR-010). |
| Search | `WhereGroup` with `WhereLike(col, "%"+term+"%", false)` OR'ed over the searchable columns. Terms are split on whitespace and AND'ed, as Filament does (research/filament.md §7). Relationship columns (`author.name`) use the `OrWhereRelation` variants. A resource can switch to `search.Query[T]` when its model is in the app's `Options.Searchable` (https://laravel.com/go/docs/search). |
| Filters | Each filter contributes a `func(q *model.Builder[T], state any) *model.Builder[T]`. Built-in filters (select, ternary, date range) generate it from a column name; custom filters take a typed callback created with `t.Filter(...)` (ADR-005). |
| Sort | `OrderByDirection(column, dir)`, with the primary key as a tiebreaker so pages are deterministic. Relationship columns are sortable only with an explicit `SortUsing(func(q, dir) q)`; the docs suggest `OrderBySub` or a join. |
| Eager loading | `With(...)` for every relation path referenced by a visible column or entry, plus the resource's `EagerLoad()` list. |
| Pagination | `Paginate(ctx, pagination.Page{Number, Size})`, or `SimplePaginate` when the table opts into `Pagination(table.Simple)` to skip the count query on large tables. |
| Writes | `model.Create`, `model.Update` with computed `db.Values`, and `model.Delete`. Bulk delete uses `model.Destroy[T]` so hooks and events run (https://laravel.com/go/docs/models#deleting-models). All writes run inside `db.Transaction`, with relationship saves in the same transaction (see section 5). |

**Non-model data:** anything that implements `Source[T]` works, such as an HTTP API, a SQL view through `db.Table`, or an in-memory slice. `data.Slice[T](items, keyFn)` ships for tests and small static lists. The table and form layers never touch `model` directly, only `Source[T]`. Sorting, search and filters reach a custom source as the already-validated `data.Query`.

### 2. Field map: the bridge between state keys, struct fields and columns

At startup the framework builds a `data.FieldMap` for every resource type `T`:

- `json name -> {struct index path, db column, Go type, nullable, isKey}`, from `db.Fields(reflect.TypeFor[T]())` plus each field's `json` tag. Fields with `json:"-"` have no state key.
- `relation name -> {kind, related type, foreign key info}`, parsed from `model:"..."` tags with the same naming rules Laravel for Go documents: the relation name is the field name in snake case (https://laravel.com/go/docs/model-relationships#declaring-relationships).

**State keys are JSON names.** The JSON encoding of `T` is what the browser sees, and `encoding/json` already handles every field type Laravel for Go models use: `time.Time`, `date.Date`, `db.JSON[T]`, `numeric.Decimal` and named string enums (https://laravel.com/go/docs/models#defining-fields).

**Allowlist rule:** a sort, search or filter column reaches `model.Builder` only if it appears in the field map **and** the table declared it sortable, searchable or filterable. Unqualified names are always used, which closes the qualified-name bypass noted above. A request naming anything else gets `400 Bad Request`, never a panic.

### 3. Filling state and applying state

**Fill (edit and view).** The resource loads the record with `Source.Find`, and the form's state is:

1. `json.Marshal(record)`, decoded into `map[string]any` and limited to the paths the schema's fields declare;
2. then per-field `FormatStateUsing` hooks (for example, cents to a decimal string);
3. then relationship fields loading their own state, such as a belongs-to-many's selected keys.

**Apply (create and update).** After validation (ADR-008), the dehydrated state is applied to a copy of the record:

1. For each field with a matching struct field, JSON-decode the field's value into that struct field. Field-by-field decoding reports type errors per path.
2. Fields marked `SaveUsing(fn)` or `Dehydrated(false)`, and relationship fields, are skipped here.
3. `changed` is computed by comparing the column values before and after.
4. `Source.Create` runs, or `Source.Update(ctx, &rec, changed)`. `data.Models` turns `changed` into `db.Values`, so `model.Update` writes only the changed columns and skips the write entirely when nothing changed.

The steps are deliberately explicit, which follows the Laravel for Go guidance against binding request input straight into a model (https://laravel.com/go/docs/models#taking-values-from-a-form). Only fields declared in the schema can be written, so the schema itself is the allowlist that `$fillable` provides in PHP.

### 4. Server-driven tables, with no client table library

The browser never sorts, filters or paginates rows. Table state lives in the **URL query string**:

```
?page=2&per_page=25&sort=-published_at&search=go&filters[status]=draft&filters[published]=1&tab=archived
```

- This gives a shareable and reloadable view, and the back button works. Filament keeps the same state in URL-bound Livewire properties (research/filament.md, "Livewire-coupled mechanisms").
- The client changes state with `router.get(url, query, { only: ['data.tables.<id>'], preserveState: true, preserveScroll: true, replace: true })`. It debounces search at 300 ms and cancels a superseded visit.
- Optional per-user persistence (`table.PersistInSession()`) stores the last query string in the session under the table ID and restores it when the URL has no table parameters.
- The prop `data.tables.<id>` has this shape:

  ```
  {rows: [{key, cells: {<columnId>: Cell}, actions: {<actionId>: {visible, disabled}}, url?}], meta: {page, perPage, total, from, to, hasMore}, state: {sort, search, filters, tab}}
  ```

  - Rows are computed on the server, so per-row formatting, colours, URLs and action visibility are already resolved. That is what lets columns take typed Go callbacks (ADR-005).
  - The rows do **not** repeat the full record, which keeps payloads small. A column needs the raw value as well as the formatted one only when it is editable inline.

**Client table library: none in v1.** The shadcn Data Table guide is a recipe on TanStack Table v9 that assumes client-side row models and does not cover server-side pagination or sorting (research/shadcn.md §7). Its column definitions, row models, sorting and filtering would all go unused. Row selection, column visibility and sticky headers are about 150 lines in `@tungsten-admin/core` (`useTableSelection`, `useColumnVisibility`) on top of shadcn `Table`.

**Revisit trigger:** column resizing, column pinning or row virtualization (planned for later). Those can adopt TanStack Table in manual mode (`manualPagination`, `manualSorting`) inside the registry's table component, without changing the protocol.

### 5. Relationships

| Feature | Mechanism | Notes |
|---|---|---|
| Column or entry `author.name` | Eager-load `author` (`With`) and read through the JSON of the loaded relation | The field map validates that `author` is a relation |
| Select bound to a belongs-to (`author_id`) | `form.Select("author_id").Relationship("author", "name")`; options come from a `Source` for the related type, registered on the panel by type or built ad hoc from the relation's table with `db.Table` | Searchable selects call `GET /{panel}/-/options?field=<id>&q=` (ADR-002) and return at most 50 options |
| Many-to-many (`CheckboxList`, multi-select) | State is a list of related keys; saved after the owner with `model.Sync(ctx, &rec, "tags", keys)` in the same transaction (https://laravel.com/go/docs/model-relationships#attaching-and-syncing-join-rows) | Pivot data through `SyncWith` when the field declares pivot fields |
| Repeater over a has-many | `form.Repeater("comments").Relationship("comments")`. On save: delete removed children, update existing ones, create new ones with `model.CreateRelated`; ordering through an optional order column | Needs the related type, so it uses a generic method: `form.Repeater("comments").RelationshipOf[models.Comment]("comments")` (ADR-005; `subsystems/forms.md`) |
| Relation managers (a related table on edit and view pages) | A `resource.Relation` that wraps a `table.Table[R]` over `model.Related[R, T](parent, relation)` (https://laravel.com/go/docs/model-relationships#querying-related-models) | Deferred prop `data.tables.relation.<name>` (ADR-001) |
| Counts and aggregates in columns | When `T` declares `XxxCount *int \`model:"count"\``, `t.Count("comments")` uses `WithCount`. Otherwise startup fails with the tag to add | This needs a model change, because Laravel for Go has no ad-hoc counts (research/laravel-go.md Part C, "Counting") |

### 6. Soft deletes

They are not in the ORM, so the framework does not invent them in v1. A resource can declare `Configure(c){ c.SoftDeletes = "deleted_at" }` (planned for later, not v1). That would add a `TrashedFilter`, Restore and ForceDelete actions, and a default scope `WhereNull("deleted_at")`, and Delete would become `model.Update(..., db.Values{"deleted_at": now})`. It is listed as a later item in `00-vision-and-scope.md`.

## Consequences

- Tables are fast and stateless on the server, and URLs carry the full view.
- Custom data sources get the same table, form and action UI.
- **Cost:** sorting by a relationship needs an explicit `SortUsing`.
- **Cost:** counts need model fields.
- **Cost:** the field map is a new metadata layer with its own startup validation.
- **Security:** all user-chosen identifiers go through the allowlist, raw SQL is never built from input, and `Find` always runs through the resource's scope (including the tenant scope). That closes the record-restoration gap Filament has for relation-manager owners (research/filament.md, "Livewire-coupled mechanisms", "Model restoration").

## Rejected

- **Only models, with no `Source` interface:** it blocks reports, external APIs and views, all common admin needs.
- **A client table library (TanStack Table) with server-side mode in v1:** it adds bundle weight and an abstraction that duplicates the server-side query model, for no feature v1 needs.
- **Generic "fill struct from map" by reflection only, without JSON:** it would re-implement `encoding/json`'s type conversions for every Laravel for Go field type.
- **Inferring searchable and sortable columns automatically from the database (`schema.Columns`):** too implicit. Exposure must be declared (fixed decision 6, explicitness). `make:tungsten-resource` uses schema inspection to *generate* the declarations instead (`subsystems/console-generators.md`).

## Milestone 3 result (2026-12-03)

- `data.Models` gained `Builder(ctx)` (the scoped base query), `ListFrom(ctx, b, q)` (sorts with the key as a tiebreak, then `Paginate` or `SimplePaginate`), `WhereKeys` and `WhereNotKeys`. The table narrows the scoped builder with its tab, filters and search (`table.Apply`), and the source pages it. Bulk "all matching" selections reuse the same `Apply`, so a bulk action sees exactly the records the list shows.
- `data.Query` gained `Simple`, `Columns` (per-column search), `Filters` and `Scopes` (the tab). A simple page reports `Total` as `-1`.
- The optional `data.Capabilities` interface (S7) is not built. Resources list only models in M3; see `subsystems/tables.md`.

## Milestone 6 result (2026-12-03)

- **Relations in the field map.** `data.FieldMap` reads `belongs_to`, `has_one`, `has_many` and `belongs_to_many` fields, and a `model:"count"` field named `<Relation>Count`. `Resolve("author.name")` follows relations to a field and reports a missing relation or field by name. Keys sent as text are converted to the key's kind by `data.ParseKey`.
- **Relation columns.** `t.Text("author.name")` reads through the relation, with `With("author")` added for eager loading. A path through a to-many relation gives a list, shown joined with commas. `Searchable()` uses `WhereRelation`/`OrWhereRelation` with `like`, so case sensitivity is the database's. `Sortable()` works only on a single, unscoped `belongs_to`, through a scalar subquery with the alias `tungsten_sort`. Other relation paths fail the startup check if marked sortable.
- **Counts.** `t.Count("comments")` is an end-aligned column named after the count field's JSON name (`comments_count`), loaded with `WithCount` and sorted with `OrderByCount`. Without the count field, the startup check names the exact field and tag to add.
- **Relationship fields** (`Select`, `CheckboxList`, `Repeater`) are bound at startup to the record type's relations. A relationship field inside a repeater item is refused at startup. Options come from the panel resource of the related type, within its `Query` scope, or from the related table when no resource serves it. `RelationshipQuery(fn)` narrows them further. A submitted key is checked against the same query, so a key outside the scope fails validation.
- **Saving.** `belongs_to` selects write the foreign key column. `belongs_to_many` fields are loaded with `model.Load` and saved with `model.Sync` after the record, in the same transaction. A has-many repeater updates the items whose `id` belongs to the record, creates the others with the foreign key set, and deletes the missing ones. `OrderColumn(col)` writes each item's position. An unknown or duplicated `id` becomes a new record, so a crafted id can't take over another record's row.

## Milestone 8 result, first half (2026-12-04)

Custom sources are built. A resource definition with `Source() data.Source[T]` uses that source for its list, record pages, forms, actions and bulk actions; `data.Models[T]` stays only for the field map. The optional `data.Capabilities` interface (`Supports{Sorts, Searches, Filters, Scopes}`) is checked against `Table.Requires()` at startup. `data.Slice` is the in-memory source. The blog's links resource uses an HTTP source over a demo REST API, and its tests run the API with `httptest`. Features that need a model (relationships, `Unique`, tab badges, model `Query` callbacks) fail the startup check for a custom source. `Source.Update` is called with the record already holding the new values.

## Milestone 10 result (2026-12-04)

Tenant scoping is in `data.Models`, not in a wrapper source. `query`, which every lookup goes through, applies `TenantScope`: a resource's explicit `TenantRule` (`Column`, `Via`, `None`), set at startup by `SetTenantRule`, or for any other model type the panel reads, the panel's foreign key when the type has that column. With an explicit rule and no tenant in the context the query matches nothing. `Create` calls `FillTenant`; `Update` removes the tenant column from the changed values and fills it again; `Delete` checks that the record belongs to the tenant. A resource's custom source is wrapped in `data.ScopeSource`, which fills the column, maps a foreign record to `db.NotFoundError` on find, update and delete, and fails a `List` that returns one; the source itself must filter (`data.TenantOf(ctx)`). `Relationship` lookups (options, `Exists`, attach and associate candidates) scope the related query by its table's tenant column. The tenant itself is in `tenancy` (`WithTenant`, `From`, `Current`, `Scope`), which `data` reads through a small interface, so `data` doesn't import `tenancy`.

## Milestone 12 result (2026-12-04)

Two optional source interfaces were added in `data/summary.go`. `data.Summarizer` returns aggregates (`sum`, `avg`, `count`, `min`, `max`) over a query, or over given keys; `data.Models` computes them in SQL with the table's query. `data.Reorderer` writes a new order in one transaction; `data.Models` locks the rows, reuses their positions and refuses keys outside the query. `data.Supports` gained `Groups` and `Summaries`. Tenant scoping is unchanged: every new query starts from the scoped builder.
