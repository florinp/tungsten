# Widgets

Widgets are blocks of figures, charts and tables. They go on the panel's dashboard, on more dashboards made as custom pages, and above or below a resource's pages.

## The dashboard

The dashboard is the panel's home page, at `/{panel}`:

```go
panel.New[models.User]("admin").
	Dashboard(Widgets()...).
	DashboardColumns(2)
```

```go
func Widgets() []widget.Widget {
	return []widget.Widget{
		widget.Stats("overview").Columns(4).Poll(10 * time.Second).Stats(overview),
		widget.Chart("posts_per_month").Type(widget.Area).Heading("Posts per month").
			Description("Posts created in the last six months.").
			Filter(form.Option{Value: "all", Label: "All posts"}, form.Option{Value: "published", Label: "Published"}).
			Data(postsPerMonth),
		widget.Chart("posts_by_status").Type(widget.Doughnut).Heading("Posts by status").Data(postsByStatus),
		widget.Table("latest_posts", func(t *table.Table[models.Post]) *table.Table[models.Post] {
			return t.
				Columns(
					t.Text("title").URL(func(p models.Post) string { return fmt.Sprintf("/admin/posts/%d", p.ID) }),
					t.Badge("status"),
					t.DateTime("created_at").Label("Created").Since(),
				).
				Pagination(table.Simple).
				PerPageOptions(5)
		}).Heading("Latest posts").Query(func(_ widget.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.OrderByDesc("created_at")
		}),
	}
}
```

Widget IDs are lower-case letters, digits and underscores, unique on a page.

Every widget has `Heading`, `Description`, `ColumnSpan(n)` (or `widget.Full`), `Sort`, `Poll`, `Lazy` and `CanView(fn)`. A widget `CanView` refuses is left out, and its data is never computed.

## Stats

```go
widget.Stats("overview").Columns(4).Stats(func(c widget.Context) ([]widget.Stat, error) {
	posts, err := model.Query[models.Post]().Count(c)
	if err != nil {
		return nil, err
	}
	return []widget.Stat{
		{Label: "Posts", Value: number.Format(float64(posts), 0), Icon: icon.FileText, URL: "/admin/posts",
			Description: "7 this week", DescriptionIcon: icon.TrendingUp, Color: theme.Success,
			Chart: []float64{0, 1, 0, 2, 1, 0, 3}},
	}, nil
})
```

A `widget.Stat` has `Label`, `Value` (shown as given, so format it on the server), `Description`, `DescriptionIcon`, `Icon`, `Color`, `Chart` (a sparkline's points) and `URL`. `Columns(n)` sets cards a row; the default is 3.

## Charts

```go
func postsByStatus(c widget.Context) (widget.ChartData, error) {
	drafts, err := model.Query[models.Post]().WhereEq("status", models.PostDraft).Count(c)
	if err != nil {
		return widget.ChartData{}, err
	}
	published, err := model.Query[models.Post]().WhereEq("status", models.PostPublished).Count(c)
	if err != nil {
		return widget.ChartData{}, err
	}

	return widget.ChartData{
		Labels:   []string{"Draft", "Published"},
		Datasets: []widget.Dataset{{Key: "posts", Label: "Posts", Data: []float64{float64(drafts), float64(published)}}},
	}, nil
}
```

`Type` takes `widget.Line` (the default), `Bar`, `Area`, `Pie`, `Doughnut`, `Radar` or `Scatter`. A `Dataset` has a `Key`, a `Label`, `Data` (one value per label), `Points` for scatter charts and an optional `Color`. `MaxHeight(px)` limits the chart's height.

### Filters

`Filter(options...)` adds a select to the chart's header. The chosen value reaches `Data` as `c.Filter`; the first option is the default:

```go
q := model.Query[models.Post]().Where("created_at", ">=", first)
if c.Filter == string(models.PostPublished) {
	q = q.WhereEq("status", models.PostPublished)
}
```

The value is kept in the URL, as `widgets[<id>][filter]`. The server checks it against the options, so `Data` only ever sees one of them. Changing it reloads that chart only.

## Tables

`widget.Table[T](id, def)` shows a table of `T`. `Query` narrows or orders its records. A table widget takes no actions, and its query parameters are prefixed with its ID, such as `latest_posts_page=2`.

## Custom widgets

`widget.Custom(id, key)` draws a React component you register. `Props` passes fixed config; `Data` computes data each time the widget loads. See [Custom components](./custom-components.md#widgets).

## Loading and polling

Each widget loads after the page has painted, in a deferred request of its own, so a slow query holds up only its widget. `Lazy(false)` sends the data with the page instead. A widget whose function fails shows an error; the others still load.

`Poll(d)` reloads a widget's data every `d` while the page is open, without reloading the page. Only that widget's function runs. Widgets do not poll unless asked to.

## Resource page widgets

A resource definition with `HeaderWidgets` and `FooterWidgets` methods shows widgets on its list, edit and view pages:

```go
func (PostResource) HeaderWidgets(page resource.PageKind) []widget.Widget {
	if page != resource.ListPage {
		return nil
	}

	return []widget.Widget{widget.Stats("post_stats").Columns(4).Stats(postStats)}
}

func (PostResource) FooterWidgets(resource.PageKind) []widget.Widget { return nil }
```

On edit and view pages the widget's context holds the page's record. Read it with `widget.RecordOf[models.Post](c)`. A widget ID must not match the name of a relation manager on the page.

### Stats that follow the table

When the list's table calls `ExposeToWidgets()`, its header widgets get the list's query. `resource.QueryFor[T](c)` returns a builder with the resource's scope, the search, the filters and the tab applied, and the widgets reload whenever the table changes:

```go
if q, ok := resource.QueryFor[models.Post](c); ok {
	n, err := q.Count(c)
	if err != nil {
		return nil, err
	}
	stats = append(stats, widget.Stat{Label: "Shown", Value: strconv.Itoa(n), Icon: icon.Eye})
}
```

A resource with its own [data source](./data-sources.md) has no builder; `resource.TableQuery(c)` returns its validated `data.Query` instead.

## More dashboards

Another dashboard is a [custom page](./custom-pages.md) with a `Widgets` body:

```go
panel.Page("links-dashboard").Title("Links dashboard").
	Navigation(resource.Nav{Group: "Examples", Icon: icon.TrendingUp}).
	Columns(2).
	Widgets(widget.Stats("link_stats").Lazy(false).Stats(linkStats))
```
