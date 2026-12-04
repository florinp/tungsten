# Tables

A resource's `Table` method builds its list page. The table receives `*table.Table[T]`, whose methods make columns, filters, tabs and actions for `T`.

```go
func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Columns(
			t.Text("title").Sortable().Searchable().Wrap().
				Description(func(p models.Post) string { return "/posts/" + p.Slug }),
			t.Text("author.name").Label("Author").Sortable().Searchable(),
			t.Count("comments").Sortable(),
			t.Badge("status").Sortable().
				FormatUsing(func(p models.Post) string { return statusLabel(p.Status) }).
				Color(func(p models.Post) theme.Color {
					if p.Status == models.PostPublished {
						return theme.Success
					}
					return theme.Gray
				}),
			t.Boolean("featured").Alignment(table.AlignCenter),
			t.DateTime("published_at").Label("Published").Since().Sortable(),
		).
		Filters(
			t.SelectFilter("status").Options(postStatuses...),
			t.TernaryFilter("featured"),
		).
		DefaultSort("-created_at").
		RecordActions(t.ViewAction(), t.EditAction(), t.DeleteAction()).
		BulkActions(t.DeleteBulkAction().AuthorizeEach())
}
```

The table's state lives in the URL query, so a link reproduces the view. A sort, filter or column the table does not declare is a 400.

## Columns

| Constructor | Notable methods |
|---|---|
| `t.Text(name)` | `FormatUsing`, `Description`, `Color`, `IconUsing`, `Limit`, `DateTimeFormat`, `Date`, `Time`, `Since`, `Markdown`, `HTML` |
| `t.Badge(name)` | A text column drawn as a badge. |
| `t.DateTime(name)` | A text column formatted as a date and time. |
| `t.Count(relation)` | The number of related records. The model needs a field that `model:"count"` fills, such as `CommentsCount *int` tagged `json:"comments_count,omitzero" model:"count"`. |
| `t.Boolean(name)` | A check or cross icon. |
| `t.Icon(name)` | `Icons(map[string]icon.Icon)`, `Colors`, `IconUsing`, `Color`, `Size` |
| `t.Image(name)` | `ImageUsing`, `Alt`, `Circular`, `Size` |
| `t.Color(name)` | A colour swatch. |

Every column has `Label`, `Sortable`, `Searchable`, `Toggleable(hiddenByDefault)`, `Alignment`, `Width`, `VisibleFrom("md")`, `Wrap`, `Tooltip`, `URL` and `OpenURLInNewTab`.

`Markdown()` and `HTML()` show the value as sanitized HTML, as [entries](./infolists.md#markdown-and-html) do. With `Limit(n)` the cell shows the first `n` characters of the text instead, without markup.

A dotted name such as `author.name` reads a `belongs_to` relationship and loads it eagerly. `tags.name` lists a `belongs_to_many` relationship's values. A column on a field the model does not have is a startup error.

## Search

`Searchable()` adds the column to the table's global search. Options change that:

```go
t.Text("name").Searchable(table.Individually())                       // its own search box too
t.Text("body").Searchable(table.Individually(), table.NotGlobal())     // its own box only
```

## Sorting and paging

```go
t.DefaultSort("-created_at").     // newest first; need not be sortable
	PerPageOptions(5, 10, 25).    // the first is the default
	Pagination(table.Simple)      // skip the count; table.LengthAware is the default
```

## Filters

```go
t.SelectFilter("category").Multiple().Options(categories...),
t.TernaryFilter("active").TrueLabel("Active").FalseLabel("Inactive"),
t.TernaryFilter("ends_at").Label("Has an end").Nullable(),
t.DateRangeFilter("starts_at").Label("Starts"),
t.Filter("price_range").Label("Price").
	Schema(form.TextInput("min").Numeric().Prefix("$"), form.TextInput("max").Numeric().Prefix("$")).
	Query(func(q *model.Builder[models.KitchenSink], s schema.State) *model.Builder[models.KitchenSink] {
		if s.String("min") != "" {
			q = q.WhereGe("price", s.Float("min"))
		}
		if s.String("max") != "" {
			q = q.WhereLe("price", s.Float("max"))
		}
		return q
	}).
	Indicate(func(s schema.State) []string {
		return []string{fmt.Sprintf("Price: $%s to $%s", cmp.Or(s.String("min"), "0"), cmp.Or(s.String("max"), "∞"))}
	}),
```

- `SelectFilter(column)` filters by one value, or several with `Multiple()`.
- `TernaryFilter(column)` is yes, no or any. `Nullable()` makes the choices "has a value" and "has none", for a nullable column.
- `DateRangeFilter(column)` takes a from and until date.
- `Filter(name)` has a form of its own (`Schema`) and a `Query` callback. `Indicate` sets the chips shown while it is active.

Every filter has `Label` and `Live()`, which applies it as soon as it changes.

## Tabs

Tabs split the list above the table. Each has its own query, and `CountBadge` shows how many records it holds:

```go
t.Tabs(
	t.Tab("all", "All"),
	t.Tab("drafts", "Drafts").Icon(icon.Pencil).CountBadge().Query(withStatus(models.PostDraft)),
	t.Tab("featured", "Featured").Icon(icon.Star).
		Query(func(_ table.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereEq("featured", true)
		}),
)
```

## Actions

```go
t.RecordActions(
	t.ViewAction(),
	t.EditAction().SlideOver(),
	t.Action("change_status").Schema(form.Select("status").Options(postStatuses...).Required()).
		Handle(func(c action.Context, p *models.Post) error {
			return model.Update(c, p, db.Values{"status": c.Data.String("status")})
		}),
	t.DeleteAction(),
).
HeaderActions(
	action.New("publish_drafts").Label("Publish all drafts").RequiresConfirmation().
		Handle(func(c action.Context) error { /* ... */ return nil }),
).
BulkActions(
	t.BulkAction("publish").Icon(icon.Send).Handle(publish).
		SuccessNotification(notify.Success("Published")),
	t.DeleteBulkAction().AuthorizeEach(),
)
```

- Record actions run on one row: `t.ViewAction()`, `t.EditAction()`, `t.DeleteAction()` and `t.Action(name)`.
- Header actions sit above the table and have no record: `action.New(name)`.
- Bulk actions run on the selected rows, or on every record that matches the filters: `t.BulkAction(name)` and `t.DeleteBulkAction()`.

`DeleteBulkAction` needs the `DeleteAny` ability. `AuthorizeEach()` also checks each record and skips those the user may not change. A bulk action refuses more records than the panel's `BulkLimit` unless it is `Chunked(size)` or `Queued()`. See [Actions](./actions.md). `ExportAction`, `ExportBulkAction` and `ImportAction` make CSV exports and imports ([Notifications, exports and imports](./notifications.md)).

## Polling, persistence and the empty state

```go
t.Poll(30*time.Second).        // reload the rows while the page is open
	PersistInSession().         // restore filters and sort when the user comes back
	EmptyState("No posts yet", "Posts you write show up here.", icon.FileText)
```

`ExposeToWidgets()` passes the list's query to the page's header widgets, so their figures follow the search, filters and tab ([Widgets](./widgets.md#stats-that-follow-the-table)).
