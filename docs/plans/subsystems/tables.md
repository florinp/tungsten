# Subsystem: Tables

`table.Table[T]` is a server-driven table over a `data.Source[T]` (ADR-006). The developer declares columns, filters, tabs and actions in Go through methods on the table, so every callback is typed by `T` (ADR-005). The server runs the query, formats every cell, and resolves per-row action visibility. The browser renders rows, keeps the table state in the URL, and does row selection, without a client table library. The same type powers resource lists, relation managers and table widgets.

**Status**

| Feature | Status | Reason |
|---|---|---|
| Columns: Text, Badge, Icon, Image, Boolean, Color, DateTime | v1 | 00 |
| Filters: select, ternary, date range, custom (schema form + query) | v1 | 00 |
| Global search and per-column search; sort; default sort | v1 | 00 |
| Pagination: length-aware and simple; per-page choice | v1 | 00 |
| Row, header and bulk actions; action groups | v1 | 00, `actions.md` |
| Empty state; column toggle (show/hide); polling | v1 | 00 |
| List tabs (`?tab=`) with counts | v1 | ADR-006 reserves `tab` / `data.Query.Scopes`. Not named in 00's row (flagged in the hand-back) |
| Row click to a URL or action; striped rows | v1 | Cheap |
| `PersistInSession()` | v1 | ADR-006 §4 |
| Summaries, grouping, drag reorder | M12 | 00 |
| Inline-editable columns | later | 00 |
| Column resizing, pinning, virtualization (TanStack Table in manual mode) | later | ADR-006 "revisit trigger" |
| Query builder filter | M12 | 00 |
| Infinite scroll | later | 00 |
| Cursor pagination | later | The paginator exists (https://laravel.com/go/docs/pagination), but cursor URLs complicate the URL-state contract |
| `contentGrid` (card layout) | later | A layout variant |
| `ViewColumn` (Blade) | dropped | `t.Custom(key, name)` with a React component |

## Responsibilities

- Build columns, filters, tabs and actions as `wire.Node`s with stable IDs (`table.<id>.column.<name>`).
- Parse and validate the table state from the URL into `data.Query`. Unknown sort, search or filter keys are rejected with 400 (ADR-006 §2 allowlist).
- Run the query pipeline through `data.Source[T]` and produce `data.tables.<id>` rows with formatted cells.
- Compute per-row action visibility and disabled state (ADR-010).
- Serve the filter forms' options (`/-/options`) and bulk-action "all matching" queries (`actions.md`).

**Not responsible for:** running actions (`actions.md`), or building SQL outside the source (ADR-006).

## Go API sketch

```go
package table

type Table[T any] struct {
	*action.Factory[T]          // t.Action, t.EditAction, t.DeleteAction, t.BulkAction, ... (actions.md)
	/* id, columns, filters, tabs, ... */
}

func (t *Table[T]) Columns(cs ...Column[T]) *Table[T]
func (t *Table[T]) Filters(fs ...Filter[T]) *Table[T]
func (t *Table[T]) Tabs(ts ...*Tab[T]) *Table[T]
func (t *Table[T]) RecordActions(as ...action.Any) *Table[T]
func (t *Table[T]) HeaderActions(as ...action.Any) *Table[T]
func (t *Table[T]) BulkActions(as ...action.Any) *Table[T]
func (t *Table[T]) DefaultSort(spec string) *Table[T]              // "-published_at", "title"
func (t *Table[T]) PerPage(def int, options ...int) *Table[T]      // default 25; options 10, 25, 50, 100
func (t *Table[T]) Pagination(mode PaginationMode) *Table[T]       // table.LengthAware (default), table.Simple
func (t *Table[T]) Searchable(on bool) *Table[T]                   // default: true when any column is searchable
func (t *Table[T]) RecordURL(fn func(rec T) string) *Table[T]      // default: edit or view URL when authorized
func (t *Table[T]) Striped() *Table[T]
func (t *Table[T]) Poll(every time.Duration) *Table[T]
func (t *Table[T]) PersistInSession() *Table[T]
func (t *Table[T]) EmptyState(heading, description string, icon icon.Name) *Table[T]
func (t *Table[T]) EmptyStateActions(as ...action.Any) *Table[T]
func (t *Table[T]) Query(fn func(c Context, q *model.Builder[T]) *model.Builder[T]) *Table[T] // table-level scope (widgets, relations)

// Column constructors are methods, so T is inferred (ADR-005).
func (t *Table[T]) Text(name string) *TextColumn[T]
func (t *Table[T]) Badge(name string) *TextColumn[T]                // Text with badge styling
func (t *Table[T]) DateTime(name string) *TextColumn[T]             // Text with date formatting; .Date(), .Time(), .Since()
func (t *Table[T]) Icon(name string) *IconColumn[T]
func (t *Table[T]) Boolean(name string) *IconColumn[T]              // check / x icons
func (t *Table[T]) Image(name string) *ImageColumn[T]
func (t *Table[T]) Color(name string) *ColorColumn[T]
func (t *Table[T]) Count(relation string) *TextColumn[T]            // needs a model:"count" field (ADR-006 §5)
func (t *Table[T]) Custom(component, name string) *CustomColumn[T]

// Shared column API through ColumnBase[T, S].
type ColumnBase[T, S any] struct { /* ... */ }
func (c *ColumnBase[T, S]) Label(s string) S
func (c *ColumnBase[T, S]) Sortable() S
func (c *ColumnBase[T, S]) SortUsing(fn func(q *model.Builder[T], dir db.Direction) *model.Builder[T]) S
func (c *ColumnBase[T, S]) Searchable(opts ...SearchOption) S       // table.Individually(), table.NotGlobal()
func (c *ColumnBase[T, S]) Toggleable(hiddenByDefault bool) S
func (c *ColumnBase[T, S]) Alignment(a Align) S
func (c *ColumnBase[T, S]) Width(css string) S
func (c *ColumnBase[T, S]) VisibleFrom(bp string) S                 // "md"
func (c *ColumnBase[T, S]) Tooltip(fn func(rec T) string) S
func (c *ColumnBase[T, S]) URL(fn func(rec T) string) S
func (c *ColumnBase[T, S]) Placeholder(s string) S

// TextColumn-specific.
func (c *TextColumn[T]) FormatUsing(fn func(rec T) string) *TextColumn[T]
func (c *TextColumn[T]) Description(fn func(rec T) string) *TextColumn[T]
func (c *TextColumn[T]) Color(fn func(rec T) theme.Color) *TextColumn[T]
func (c *TextColumn[T]) IconUsing(fn func(rec T) icon.Name) *TextColumn[T]
func (c *TextColumn[T]) Limit(chars int) *TextColumn[T]
func (c *TextColumn[T]) Money(currency string) *TextColumn[T]
func (c *TextColumn[T]) Numeric(decimals int) *TextColumn[T]
func (c *TextColumn[T]) Copyable() *TextColumn[T]
func (c *TextColumn[T]) Wrap() *TextColumn[T]

// Filters.
func (t *Table[T]) SelectFilter(column string) *SelectFilter[T]     // .Options(...), .Relationship(rel, titleCol), .Multiple(), .Searchable()
func (t *Table[T]) TernaryFilter(column string) *TernaryFilter[T]   // .TrueLabel(), .FalseLabel(), .Nullable()
func (t *Table[T]) DateRangeFilter(column string) *DateRangeFilter[T]
func (t *Table[T]) Filter(name string) *CustomFilter[T]             // .Schema(cs...) + .Query(fn) + .Indicate(fn)
func (f *CustomFilter[T]) Query(fn func(q *model.Builder[T], s schema.State) *model.Builder[T]) *CustomFilter[T]

// Tabs above the table. The first tab is the default.
func (t *Table[T]) Tab(id, label string) *Tab[T]
func (tb *Tab[T]) Query(fn func(c Context, q *model.Builder[T]) *model.Builder[T]) *Tab[T]
func (tb *Tab[T]) CountBadge() *Tab[T]                              // count of the tab's query, deferred
func (tb *Tab[T]) Icon(i icon.Name) *Tab[T]

// Context for table callbacks that need the request (tables also live outside resources, e.g. widgets).
type Context struct {
	context.Context
	Panel string
}
```

**Usage:**

```go
func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Tabs(
			t.Tab("all", "All"),
			t.Tab("drafts", "Drafts").Query(func(c table.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
				return q.Where("status", "=", "draft")
			}).CountBadge(),
		).
		Columns(
			t.Text("title").Searchable().Sortable().Description(func(p models.Post) string { return p.Slug }),
			t.Text("author.name").Label("Author").Searchable(),
			t.Badge("status").Color(statusColor),
			t.DateTime("published_at").Sortable().Since().Toggleable(false),
		).
		Filters(
			t.SelectFilter("status").Options(statusOptions...),
			t.Filter("published_between").
				Schema(form.DatePicker("from"), form.DatePicker("until")).
				Query(func(q *model.Builder[models.Post], s schema.State) *model.Builder[models.Post] {
					if from, ok := s.Time("from"); ok { q = q.Where("published_at", ">=", from) }
					if until, ok := s.Time("until"); ok { q = q.Where("published_at", "<=", until) }
					return q
				}),
		).
		DefaultSort("-published_at").
		RecordActions(t.EditAction(), t.DeleteAction()).
		BulkActions(t.DeleteBulkAction())
}
```

## URL state

The table state is in the query string, as specified in ADR-006 §4:

```
?page=2&per_page=25&sort=-published_at&search=go&filters[status]=draft&filters[published_between][from]=2026-01-01&tab=drafts&cols=-published_at
```

| Param | Meaning | Validation |
|---|---|---|
| `page` | 1-based page | Read with `r.Page(size)`; invalid input means page 1 (https://laravel.com/go/docs/pagination#multiple-paginators-per-page) |
| `per_page` | page size | Must be one of `PerPage` options; else default. Parsed by us, since `r.Page` takes the size as an argument (same doc) |
| `sort` | `col` or `-col`, comma-separated | Every column must be declared `Sortable()`; else 400 |
| `search` | global term | Max 200 chars; terms are split on whitespace |
| `search_cols[<col>]` | per-column search | The column must be `Searchable(table.Individually())` |
| `filters[<id>]…` | filter state | Decoded with the filter's schema and validated with its rules; unknown IDs give 400 |
| `tab` | active tab | Must be a declared tab ID |
| `cols` | hidden toggleable columns (`-name`) | Must be `Toggleable` |

- Relation-manager and widget tables prefix their parameters with the table ID (`comments_page`, `comments_sort`), using the same named-page mechanism (`r.PageNamed`; same doc).
- The client changes state with `router.get(url, query, { only: ['data.tables.<id>'], preserveState: true, preserveScroll: true, replace: true })`. Search is debounced by 300 ms (ADR-006).
- Filters apply on the "Apply" button, which is Filament's deferred-filter default (research/filament.md §7). `.Live()` on a filter applies it immediately.

## Server behaviour: query pipeline

Implemented by `data.Models[T]` (ADR-006 §1). The order matches Filament's table query pipeline (research/filament.md, "Lifecycles worth copying" 5):

1. **Authorize** `Can(ViewAny)` (ADR-010).
2. **Parse** the URL into `data.Query` and allowlist the identifiers (ADR-006 §2). Restore from the session when `PersistInSession` is set and no table parameters are present.
3. **Base query:**
   1. `model.Query[T]()`
   2. resource `Scoper.Query`
   3. tenant scope (later)
   4. table `Query` (relation managers use `model.Related[R, T](owner, rel)`; https://laravel.com/go/docs/model-relationships#querying-related-models)
4. **Tab:** the active tab's `Query`.
5. **Filters:** each active filter's query function with its decoded state. Built-in filters generate `Where`/`WhereIn`/`WhereNull` on their column. Relationship select filters use `WhereRelation` (https://laravel.com/go/docs/model-relationships#filtering-by-related-models).
6. **Search:** global terms, AND'ed per term and OR'ed across searchable columns inside `WhereGroup`, with `WhereLike(col, "%t%", false)`. Relation columns use `OrWhereRelation` (ADR-006 §1; src: model/query.go:175, clauses.go:133).
7. **Sort:** `OrderByDirection(col, dir)` or the column's `SortUsing`, then the primary key as a tiebreaker (src: model/clauses.go:178).
8. **Eager load:** relations referenced by visible columns, plus `EagerLoad()` (`With`; src: model/load.go:52).
9. **Paginate:** `Paginate` or `SimplePaginate` (src: model/paginate.go:15,22). `WithQueryString()` keeps the state in the links (https://laravel.com/go/docs/pagination).
10. **Rows:** for each record:
    1. compute the `key` (`Source.Key`);
    2. compute each visible column's `Cell` with its typed callbacks;
    3. compute `actions[id] = {visible, disabled}` from each record action's `VisibleUsing`/`DisabledUsing` and `Can`;
    4. compute the row `url` from `RecordURL`, defaulting to edit if `Can(Update)`, else view if `Can(View)`.
11. **Tab badges** (counts) run as a deferred group so they don't block the rows.

A table with a custom `data.Source[T]` skips steps 3 to 9 and receives the validated `data.Query`. Built-in filters then reach the source as `Query.Filters` values, and a source that does not support a declared filter must reject it at startup (`data.Capabilities`, see open questions).

## Wire / TypeScript

The node is `type: "table"`, with the columns and filters in slots:

```ts
export interface TableProps {
    id: string;                                   // "main", "relation.comments", "widget.latest"
    searchable: boolean; striped: boolean; pollMs?: number;
    perPageOptions: number[]; pagination: 'length-aware' | 'simple';
    emptyState: { heading: string; description?: string; icon?: IconName };
    tabs?: { id: string; label: string; icon?: IconName; badgeKey?: string }[];
    filtersApply: 'button' | 'live';
    // node.slots: columns: WireNode<ColumnProps>[], filters: WireNode[], recordActions, headerActions, bulkActions, emptyStateActions
}
export interface ColumnProps {
    name: string; label: string; sortable: boolean; searchable: 'global' | 'individual' | 'both' | false;
    toggleable: boolean; hiddenByDefault: boolean; align: 'start' | 'center' | 'end'; width?: string; visibleFrom?: string;
}
// column node types: column.text (badge/date via props), column.icon, column.image, column.color, custom
export interface Cell {
    value: string | number | boolean | null | string[];   // raw, only when needed (copyable, color)
    text?: string;                                        // formatted for display
    description?: string; color?: SemanticColor; icon?: IconName; badge?: boolean;
    url?: string; tooltip?: string; image?: { src: string; alt?: string; circular?: boolean };
}
export interface TableData {                               // data.tables.<id> (ADR-006 §4)
    rows: { key: string; cells: Record<string, Cell>; actions: Record<string, { visible: boolean; disabled: boolean }>; url?: string }[];
    meta: { page: number; perPage: number; total: number | null; from: number; to: number; hasMore: boolean };
    state: { sort: string[]; search: string; filters: Record<string, unknown>; tab?: string; hidden: string[] };
}
```

**React contract.** The registry file `components/tungsten/table/data-table.tsx` receives `{ node: WireNode<TableProps> }` and reads `data.tables[node.props.id]`. Core hooks:

- `useTableState(id)`: reads `state` and produces Inertia visits (sort, page, search, filter, tab, columns) with the reload rules above.
- `useTableSelection(id)`: explicit keys, or "all matching" minus exceptions (ADR-007).
- `useColumnVisibility(id)`.
- `<CellRenderer column={...} cell={...}/>`, which dispatches on the column node type.

Each column type is its own small registry file (`cells/text-cell.tsx`, …) that developers can restyle.

## shadcn components

- `table`
- `pagination`
- `input` / `input-group` (search)
- `dropdown-menu` (column toggle, row action groups)
- `checkbox` (selection)
- `badge`
- `button`
- `popover` (filters dropdown; `sheet` on mobile)
- `tabs` (list tabs)
- `empty`
- `skeleton` (loading rows)
- `tooltip`
- `avatar` (image column, circular)
- `select` (per page)
- `calendar` (date range filter)

No TanStack Table in v1 (ADR-006 §4). Gap: none.

## Dependencies

- **Subsystems:** `actions.md` (record, bulk and header actions; the selection protocol), `resources-and-pages.md` (list page, `Scoper`, `Can`), `forms.md` (filter schemas), `widgets.md` (table widget), `navigation.md` (tab badges use the same deferred pattern).
- **ADRs:** 001, 005, 006, 010.
- **Laravel for Go:** the model builder methods cited above, `pagination` (https://laravel.com/go/docs/pagination), and `inertia.Defer` for relation-manager tables and tab counts (https://laravel.com/go/docs/inertia#deferred-props).

## Testing

- `tungstentest.List(slug)`:
  - `.Search(q)`, `.SortBy("-col")`, `.Filter("status", "draft")`, `.Tab("drafts")`, `.Page(2)`
  - `AssertCanSeeRecords(...)`, `AssertCanNotSeeRecords(...)`, `AssertRecordOrder(...)`, `AssertCell(rec, "status", "Draft")`, `AssertRowActionHidden(rec, "delete")`, `AssertTotal(n)`
- Each step is a real GET with `ReloadOnly("data.tables.main")` (https://laravel.com/go/docs/inertia#testing-partial-reloads).
- A bad sort column asserts 400.

## Open questions

1. **Filters apply on a button (deferred) or live?** Recommended: deferred by default, as Filament does, with `.Live()` per filter.
2. **How does a custom `data.Source[T]` declare which filters, sorts and searches it supports?** Recommended: an optional `data.Capabilities` interface returning the supported column names. The startup check fails when a table declares more than the source supports.
3. **Should global search across relation columns be allowed by default?** Recommended: yes, through `OrWhereRelation`. It adds a subquery per relation column, which `tungsten:doctor` lists for large tables.
4. **Should `Count(relation)` require a model field?** Recommended: yes (ADR-006 §5). The startup error prints the exact field to add.

## Milestone 3 result (2026-12-03)

Built as sketched, with these decisions:

- **URL state.** `page`, `per_page`, `sort`, `search`, `search_cols[col]`, `filters[name]` (with `[]` or numeric indexes for lists and `[field]` for date range and form filters), `tab`, and `cols`. `cols` lists changes from the defaults: `body` shows a column hidden by default, `-status` hides one. `table.Parse` checks every part against the definition and answers `400` for anything unknown: a column that isn't sortable or searchable on its own, a filter or option the table lacks, a bad date, a field a form filter doesn't have, an unknown tab, a column that isn't toggleable. A search is capped at 200 characters. The parsed state comes back in `TableState`, so the browser builds URLs from what the server accepted.
- **Search.** Each search term must match at least one globally searchable column (one `WhereGroup` of `OrWhereLike` per term). Per-column search is a `WhereLike` per column. `Searchable(table.Individually(), table.NotGlobal())` picks the modes.
- **Filters** are deferred (an "Apply filters" button), as recommended. `.Live()` applies one at once, and a live form filter applies 500 ms after typing stops. A custom filter (`t.Filter(name).Schema(...).Query(...)`) renders its fields in one form with the other filters (`useTableFilters`); its state is read with `schema.State` getters and is not rule-validated. Its default indicators are "Label: value" per field, with dates as "Jan 2, 2006"; `Indicate` replaces them. Removing an indicator clears its field, or the whole filter.
- **Computed columns** (`FormatUsing`, `IconUsing`, `ImageUsing`) need not be model fields, and can't be sorted or searched. `Check` fails at startup for a sortable or searchable column that isn't a field.
- **Relation columns** (`author.name`) can't be sorted or searched yet; `Check` says so. Open question 3 waits for M6.
- **Open question 2 (S7) is deferred.** Resources list only `data.Models`; `data.Capabilities` comes with the first custom source in a resource.
- **Tabs.** The first tab is the default and stays out of the URL. A tab's query applies before filters and search. `CountBadge()` counts the tab's own query, without filters or search, in the deferred prop `data.tabs.<table id>`. Actions reload it with the table.
- **Simple pagination** uses `SimplePaginate`: `meta.total` and `meta.lastPage` are `-1`, and `meta.hasMore` drives the Next button.
- **`PersistInSession`** saves the table's query string under `tungsten.tables.<route>.<table id>` once it parses, and restores it for a URL with no table parameters. A saved state that no longer parses is dropped. The searches (`search`, `search_cols[...]`) are left out of the saved state unless `PersistSearchInSession()` is set, so coming back never opens on an old search's near-empty list. The browser sends `page=1` for the default view, so resetting doesn't bring the saved one back.
- **Polling** reloads `data.tables.<id>` with Inertia's `usePoll`.
- **Selection** is cleared when the search, filters or tab change. "Select all" sends `{all, except, query}`, where `query` is the state's matching query (tab, search, filters), not the address bar. A persisted table's address bar may be empty.

## As built (M8, first half)

- **`data.Capabilities`.** A custom source may implement `Capabilities() data.Supports` (`Sorts`, `Searches`, `Filters`, `Scopes`). At startup, `Table.Requires()` (sortable and searchable columns, the default sort, filter names and tab IDs) is compared with it, and every missing name is an error, such as "the table declares the sort url, which its source does not support". A source without the method is trusted.
- **`data.Slice[T](items, key)`** is an in-memory source for tests, prototypes and small lists. `Sortable`, `Searchable`, `Filter(name, match)`, `Scope(id, match)` and `NewKey(fn)` configure it, and `Capabilities` reports what was configured. Sorts and searches use the records' JSON names.
- **HTTP source.** The blog's `admin.HTTPSource[T]` (`examples/blog/admin/httpsource.go`) is the worked example: it maps `data.Query` to `page`, `per_page`, `sort`, `search` and filter parameters, maps 404 to `db.NotFoundError` and declares its `Supports`. The links resource reads the demo API at `/api/demo/links` (`services/linkapi`).
- `Table.ExposeToWidgets()` and `wire.TableProps.Reloads` are described in `widgets.md`.

## As built (M12, first half)

- `t.Text(name).Markdown()` and `t.Text(name).HTML()` render the cell as sanitized HTML, as the entries do (`infolists.md`). The cell's `text` is the plain text, and `Limit(n)` shortens it and drops the HTML, so a list shows a one-line excerpt. Search still matches the stored value.
- `ListTester.AssertCellHTML(record, column, html)`.

## As built (M12, second half)

Each feature is an opt-in registry item: `query-builder`, `table-grouping`, `table-summaries` and `table-reorder`. The table node's `ColumnNodes()` reports pseudo types (`filter.query-builder`, `table.groups`, `table.summaries`, `table.reorder`), so `tungsten:doctor` and the missing-item note name the item. The base `table.tsx` resolves the parts through the registry and passes them `TableParts`; without the items it renders as before.

- **Query builder.** `t.QueryBuilderFilter(name).Constraints(...)` with `TextConstraint`, `NumberConstraint`, `DateConstraint`, `BooleanConstraint`, `SelectConstraint` and `RelationshipConstraint`. The state is JSON text in `filters[<name>]` (at most 8 KB), decoded strictly. Every group type, constraint, operator and value is checked against the declared constraints; anything else is 400. Rules without a value are dropped. Each rule may be negated (`not`), `Nullable()` adds `filled`. `MaxDepth` defaults to 1 nested level and `MaxRules` to 20. Text constraints may name a belongs_to field (`author.name`, through `WhereRelation`); relationship constraints count with `HasCount` and match related values with `RelatedBy(column)`. LIKE values are not escaped, the same as the table search. The indicator is one chip that reads the tree out.
- **Grouping.** `t.Groups(t.Group(column)...)`, `DefaultGroup`, `Label`, `Date()` (by day), `TitleUsing` and `DescriptionUsing`. The URL carries `group` (`-col` descending, `none` for no default group). Rows are ordered by the group, then the sort, and paged as usual; `TableData.Groups` describes the page's groups with their full counts (one grouped count query). Custom sources group when they support the sort; their counts are -1 (unknown) and `data.Supports.Groups` is checked at startup.
- **Summaries.** `Summarize(table.Sum(), table.Average(), table.Count(), table.Range())` with `Label`, `Decimals` and `Money`. Computed in SQL over the matching query (search, filters, tab), for the page when there is more than one page, and per group on every page that shows the group. Custom sources need `data.Summarizer`; `data.Slice` has `Summarizable`.
- **Reorder.** `t.Reorderable(column)` on an integer field. `reorder=1` shows the rows by that column and refuses search, filters, sort or a group (`reorder-view`, 400); a tab still applies. The resource's `Reorder` ability gates the toggle, the view (403) and `POST /{panel}/-/reorder` (403). The POST takes 1 to 500 distinct keys, parses the list's query with `reorder=1` and calls `Reorder` on the scoped query plus the tab. The records' existing positions are shuffled into the new order in one transaction with `LockForUpdate`; a key outside the scope is 404 and nothing changes. Relation managers can't be reorderable. The browser saves on each drop (dnd-kit, keyboard sensor included) and reloads the table.

## Review fix (2026-12-04): LIKE escaping

Table search, column search, global search, relationship option search and the query builder's text tests build their patterns with `data.LikePattern`, which escapes `%`, `_` and the escape character `!`. The escape is `!` rather than a backslash, because MySQL string literals treat a backslash as an escape of their own. Direct columns use `data.WhereLike`/`data.LikeSQL`, which write go.laravel.com's case-insensitive `WhereLike` SQL per dialect (`ilike` on PostgreSQL, `lower() like lower()` on MySQL and MariaDB) plus `escape '!'`. Relation paths pass `data.LikeValue(pattern)`, a `db.Raw("? escape '!'")`, as the value of `WhereRelation`, so their match follows the column's collation as before (case-sensitive on PostgreSQL). Tests: `TestLikeWildcardsInSearchesMatchThemselves`, `TestOptionsSearchTreatsLikeWildcardsAsText`, `TestAColumnSearchesOnItsOwn`.
