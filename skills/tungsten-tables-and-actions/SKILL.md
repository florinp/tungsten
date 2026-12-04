---
name: tungsten-tables-and-actions
description: Builds Tungsten tables and actions in Go: columns, search, filters, tabs, grouping, summaries, reordering, record, header and bulk actions, modal forms, toasts, exports, imports, queued actions and custom data sources. Use when writing or changing a resource's Table, HeaderActions, relation manager tables, or any action handler.
---

# Tungsten Tables & Actions

Read `<docs>/tables.md`, `<docs>/actions.md`, `<docs>/notifications.md` and, for records that don't come from the database, `<docs>/data-sources.md` (locate via `.agents/skills/writing-tungsten-panels/scripts/docs-path.sh`).

## Tables

`Table(t *table.Table[T])` builds the list page. Columns, filters and actions come from `t`, so they are typed to the record:

```go
func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Columns(
			t.Text("title").Sortable().Searchable().Wrap(),
			t.Text("author.name").Label("Author").Sortable().Searchable(),
			t.Count("comments").Sortable(),
			t.Badge("status").Sortable().
				FormatUsing(func(p models.Post) string { return statusLabel(p.Status) }).
				Color(statusColor),
			t.Boolean("featured").Alignment(table.AlignCenter),
			t.DateTime("published_at").Label("Published").Since().Sortable(),
		).
		Filters(
			t.SelectFilter("status").Options(postStatuses...),
			t.TernaryFilter("featured"),
		).
		Tabs(
			t.Tab("all", "All"),
			t.Tab("drafts", "Drafts").CountBadge().Query(withStatus(models.PostDraft)),
		).
		DefaultSort("-created_at").
		RecordActions(t.ViewAction(), t.EditAction(), t.DeleteAction()).
		BulkActions(t.DeleteBulkAction().AuthorizeEach())
}
```

- The table's state lives in the URL. A sort, filter or column the table doesn't declare answers 400, and a column naming no model field is a startup error.
- Dotted names (`author.name`) read a `belongs_to` and eager-load it; `tags.name` lists a `belongs_to_many`. Never load relations by hand for a column.
- `t.Count("comments")` needs a count field on the model: `CommentsCount *int` tagged `json:"comments_count,omitzero" model:"count"`.
- Give every list a `DefaultSort`. Mark only indexed or cheap columns `Sortable` and `Searchable`.
- Search matches each word in some searchable column and escapes `%` and `_`. In your own queries use `data.LikePattern` with `data.WhereLike` rather than concatenating a pattern.
- A custom `t.Filter(name).Schema(...).Query(fn)` receives `schema.State`; read it with `s.String`, `s.Float`. Add `Indicate` so the active filter shows a chip.
- Opt-in: `QueryBuilderFilter` (`query-builder`), `Groups` (`table-grouping`), `Summarize` (`table-summaries`), `Reorderable` (`table-reorder`). Install with `laravel tungsten:install --with ...`.
- `ExposeToWidgets()` lets the list's header widgets read the filtered query (`widgets.md`).

## Actions

| Kind | Made with | Handler |
| --- | --- | --- |
| Page | `action.New(name)`, `a.PageAction(name)` | `func(c action.Context) error` |
| Record | `t.Action(name)`, `a.Action(name)` | `func(c action.Context, rec *T) error` |
| Bulk | `t.BulkAction(name)` | `func(c action.Context, recs []T) error` |

Use the built-ins first: `CreateAction`, `ViewAction`, `EditAction` (`.SlideOver()` or `.Modal()` to edit in place), `DeleteAction`, `DeleteBulkAction`. They already check the resource's `Can`.

```go
t.Action("change_status").Icon(icon.Send).Modal(action.Medium).
	Schema(form.Select("status").Options(postStatuses...).Required()).
	FillUsing(func(_ action.Context, p *models.Post) (schema.State, error) {
		return schema.State{"status": string(p.Status)}, nil
	}).
	Handle(func(c action.Context, p *models.Post) error {
		return model.Update(c, p, db.Values{"status": c.Data.String("status")})
	}).
	SuccessNotification(notify.Success("Status changed"))
```

- Every action runs in a database transaction. Return an error to roll back and show the failure toast; don't open your own transaction.
- `c.Data` holds the modal form's validated state. Read it with `c.Data.String`, `c.Data.Time`; don't decode the request yourself.
- Control flow in a handler: `c.Notify(n)`, `c.Redirect(url)`, `return c.Halt()` (keep the modal open, roll back), `return c.Cancel()`.
- Confirmation for destructive actions: `RequiresConfirmation()` with a `ModalDescription`.
- Hide with `VisibleUsing(fn)`, disable a row's action with `DisabledUsing(fn)`, gate with `Authorize(fn)`. A hidden action is refused even when a request names it, so visibility is a real check, but authorization belongs in the resource's `Can` when it is about the record.
- Toasts: `notify.Success`, `Info`, `Warning`, `Danger`, with `.Body(...)`. Outside actions, `notify.Flash(r, n)`.
- Put slow or external work in a job: dispatch it from the handler, or make a bulk action `Queued()`.

## Bulk Work, Exports and Imports

- A bulk action refuses more records than the panel's `BulkLimit` (10,000) unless `Chunked(size)` or `Queued()`. Add `AuthorizeEach()` to check each record and skip refused ones.
- `Queued()`, `t.ExportAction()`, `t.ExportBulkAction()` and `t.ImportAction(...)` run on the queue and report through the bell: the panel needs `DatabaseNotifications()`, `laravel migrate`, and the app's migrations must create the batch tables. Imports validate each row with the form's create rules and save through the create pipeline, so `Can` applies.

## Header Actions

`HeaderActions(page resource.PageKind, a *action.Factory[T]) []action.Any` replaces the page's defaults, so include `a.CreateAction()` or `a.DeleteAction()` again when you still want them. Record actions (`a.Action`) are allowed on the edit and view pages only.

## Relation Managers

`resource.Manage[Parent, Child]("comments", CommentsRelation{})` in `Relations()`. The relation definition has its own `Form` and `Table`, optional `ConfigureRelation`, `Can` (including `Attach`, `Detach`, `Associate`, `Dissociate`) and `Query`. A table that declares no actions of a kind gets the relationship's defaults.

## Data Sources

A `Source() data.Source[T]` method replaces the model's table: `List`, `Find`, `Create`, `Update`, `Delete`, `Key`. `Find` returns an error satisfying `db.IsNotFound` for a missing record. Implement `data.Capabilities` so the startup check rejects sorts and filters the source can't do. A source can't back relation managers, relationship fields, `Unique`, tab count badges or `Query` callbacks on tabs and filters. Use `data.Slice` for fixed lists and tests.
