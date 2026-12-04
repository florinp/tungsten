---
name: tungsten-widgets-and-pages
description: Builds Tungsten dashboards, widgets (stats, charts, tables, custom), resource page widgets and custom panel pages (content, settings forms, React components, extra dashboards, Inertia handlers). Use when adding to a panel's dashboard, putting figures above a list, or adding a page that isn't part of a resource.
---

# Tungsten Widgets & Custom Pages

Read `<docs>/widgets.md` and `<docs>/custom-pages.md` (locate via `.agents/skills/writing-tungsten-panels/scripts/docs-path.sh`). Generate a starting file with `laravel make:tungsten-widget <Name> [--chart | --table=Model | --react]` or `laravel make:tungsten-page <Name> [--form | --react]`.

## Widgets

```go
func Widgets() []widget.Widget {
	return []widget.Widget{
		widget.Stats("overview").Columns(4).Stats(overview),
		widget.Chart("posts_by_status").Type(widget.Doughnut).Heading("Posts by status").Data(postsByStatus),
		widget.Table("latest_posts", func(t *table.Table[models.Post]) *table.Table[models.Post] {
			return t.Columns(t.Text("title"), t.DateTime("created_at").Since()).PerPageOptions(5)
		}).Heading("Latest posts").Query(func(_ widget.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.OrderByDesc("created_at")
		}),
	}
}

func overview(c widget.Context) ([]widget.Stat, error) {
	posts, err := model.Query[models.Post]().Count(c)
	if err != nil {
		return nil, err
	}

	return []widget.Stat{{Label: "Posts", Value: number.Format(float64(posts), 0), Icon: icon.FileText}}, nil
}
```

Register them with `.Dashboard(Widgets()...)` on the panel.

- IDs are lower-case letters, digits and underscores, unique on the page, and must not match a relation manager's name on a resource page.
- `Value` is shown as given: format numbers, money and dates on the server.
- Widgets load in a deferred request after the page paints, each on its own, so a slow query delays only its widget. Keep `Lazy(false)` for cheap widgets that must be there at first paint.
- Don't poll unless the figure really changes while the page is open; `Poll(d)` reruns the function every `d`.
- `CanView(fn)` hides a widget and skips its query. Use it for figures only some users may see.
- A chart's `Filter(options...)` arrives as `c.Filter`, already checked against the options.
- A table widget takes no actions. Link rows with `URL` on a column instead.
- Count with SQL (`Count`, `WithCount`, grouped queries), never by loading every record.
- In a tenant panel, scope every query a widget runs with `tenancy.Scope(c, ...)`.

## Resource Page Widgets

`HeaderWidgets(page resource.PageKind)` and `FooterWidgets(page)` on the definition. Branch on the page kind and return nil for the others. On edit and view pages read the record with `widget.RecordOf[T](c)`. When the list's table calls `ExposeToWidgets()`, `resource.QueryFor[T](c)` returns the list's query with the search, filters and tab applied, so the figures follow the table.

## Custom Pages

`panel.Page(slug)` served at `/{panel}/pages/{slug}`, registered with `.Pages(...)`. A page has exactly one body; two is a startup error:

| Body | Use for |
| --- | --- |
| `State(fn).Content(fn)` | Read-only information as entries |
| `State(fn).Form(fn).Save(fn)` | A settings page |
| `Component(key).Props(...).Data(fn)` | A React component registered in `tungsten.tsx` with kind `page` |
| `Widgets(...)` | Another dashboard |
| `Handle(func(r *web.Request) *web.Response)` | Your own Inertia page in the shell, via `tungsten.Render(r, "admin/Reports", props)` |

```go
panel.Page("site-settings").Title("Site settings").
	Navigation(resource.Nav{Group: "Settings", Icon: icon.Settings}).
	Can(func(ctx context.Context) error {
		if u := auth.User[models.User](ctx); u == nil || !u.IsAdmin {
			return auth.Deny("")
		}
		return nil
	}).
	State(loadSettings).
	Form(func(s *schema.Schema) *schema.Schema {
		return s.Components(form.TextInput("name").Required().MaxLength(60))
	}).
	Save(saveSettings)
```

- Choose the body that keeps the most in Go: `Content` or `Form` before `Component`, and `Component` before `Handle`. A `Handle` page owns its whole React page and gets no Tungsten schema.
- `Save` receives the validated state of visible, enabled fields only. Return a `*web.InputError` to put errors on fields.
- A page form may not use live fields, file uploads, actions or server-searched selects.
- Custom pages have no header actions. Put actions inside the page's schema with `layout.Actions(...)`.
- Give any page that isn't for every panel user a `Can`; its navigation item is hidden from those it refuses.
- A `Handle` page's React file wraps itself in `AdminLayout` and draws its header with `PageHeader` from `@/components/tungsten/page` (`tungsten-frontend` skill).
