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

Each word of the search must appear in some searchable column, ignoring case. `%` and `_` in a search match themselves, here and in the query builder, the global search and a select's option search. In your own queries, `data.LikePattern(text, data.Contains)` with `data.WhereLike` or `data.LikeValue` does the same.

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

### Query builder

`QueryBuilderFilter` lets users build nested rules, such as "title contains go, and views is at least 100 or featured is true". Its UI is the opt-in `query-builder` item (`laravel tungsten:install --with query-builder`).

```go
t.QueryBuilderFilter("advanced").Label("Advanced").Constraints(
	table.TextConstraint("title"),
	table.TextConstraint("author.name").Label("Author"),
	table.NumberConstraint("views").Integer(),
	table.DateConstraint("published_at").Label("Published").Nullable(),
	table.BooleanConstraint("featured"),
	table.SelectConstraint("status").Options(postStatuses...),
	table.RelationshipConstraint("comments"),
	table.RelationshipConstraint("tags").RelatedBy("name").Multiple().OptionsUsing(tagNames),
)
```

| Constraint | Operators |
|---|---|
| `TextConstraint` | contains, starts with, ends with, equals. A belongs_to field such as `author.name` works too. |
| `NumberConstraint` | equals, greater than, less than, at least, at most. `Integer()` takes whole numbers only. |
| `DateConstraint` | after, before, on, in month, in year. |
| `BooleanConstraint` | is true. |
| `SelectConstraint` | is one of `Options` (or `OptionsUsing`); `Multiple()` picks several. |
| `RelationshipConstraint` | has at least, at most, exactly N records; with `RelatedBy(column)` and options, is related to. |

Every rule can be turned around ("does not contain", "is false"). `Nullable()` adds "is filled" and "is blank". Groups match all of their rules or any of them, and nest `MaxDepth` groups deep (default 1). `MaxRules` caps the rules (default 20).

The tree travels in the URL as JSON in `filters[advanced]`. The server checks every group, constraint, operator and value against the constraints and answers 400 for anything else, so a forged URL can't reach other columns. Rules without a value yet are left out. The filter shows one chip that reads the rules out.

## Grouping

```go
t.Groups(
	t.Group("status"),
	t.Group("published_at").Label("Published day").Date(),
	t.Group("author.name").Label("Author"),
).DefaultGroup("status")
```

Users pick a group above the table, and its order. Rows of a group come together under a heading with the group's title and its number of records, and the group collapses. The rows are ordered by the group first, then by the sort, and paged as usual, so a group may start on one page and go on on the next; its count covers all of its records. The URL keeps the group in `group=status` (`-status` for descending groups, `none` to turn off a `DefaultGroup`).

`Date()` groups a time column by day. `TitleUsing(fn)` and `DescriptionUsing(fn)` set the heading from one of the group's records; by default the title is the text of the table's column of the same name. Grouping is the opt-in `table-grouping` item.

## Summaries

```go
t.Text("views").Summarize(table.Sum(), table.Average().Decimals(0), table.Range()),
t.Text("price").Summarize(table.Sum().Money("USD"), table.Count()),
```

`Sum`, `Average`, `Count` (of records with a value) and `Range` (lowest to highest; dates show in the column's format) appear under the table: for every record the search and filters match, and for the page when there is more than one. Grouped tables show each group's summaries too. They are computed in SQL, with the table's query. Summaries are the opt-in `table-summaries` item.

## Reordering

```go
t.Reorderable("sort_order").DefaultSort("sort_order")
```

Users with the `Reorder` ability ([Authorization](./resources.md#authorization)) get a Reorder button. While reordering, the rows show by the order column, and each row drags by a handle, with the mouse, touch or keyboard. A drop saves the page's new order at once: the rows' existing positions are given out again in the new order, in one transaction. Reordering clears the search, filters, sort and group (a URL that combines them answers 400); a tab still applies. The order column must be an integer field. Reordering is the opt-in `table-reorder` item; dnd-kit loads only while a table is being reordered.

All four items install together with:

```sh
laravel tungsten:install --with query-builder,table-grouping,table-summaries,table-reorder
```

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
	PersistInSession().         // restore filters, sort and tab when the user comes back
	EmptyState("No posts yet", "Posts you write show up here.", icon.FileText)
```

`PersistInSession` doesn't keep the search, so coming back opens the whole list. `PersistSearchInSession()` keeps the searches too.

`ExposeToWidgets()` passes the list's query to the page's header widgets, so their figures follow the search, filters and tab ([Widgets](./widgets.md#stats-that-follow-the-table)).
