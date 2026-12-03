# Custom pages

A custom page is a panel page that is not part of a resource, such as settings, a report or a second dashboard. It is served at `/{panel}/pages/{slug}`, inside the panel's shell, with its login, access gate and navigation.

```go
panel.New[models.User]("admin").Pages(Pages()...)
```

```go
panel.Page("about").Title("About").Subheading("What this admin runs on.").
	Navigation(resource.Nav{Group: "Examples", Icon: icon.Eye, Sort: 10}).
	State(aboutState).
	Content(func(_ schema.Context, s *schema.Schema) *schema.Schema {
		return s.Components(
			layout.Section("Build").Columns(3).Schema(
				entry.Text("framework").Label("Tungsten"),
				entry.Text("go").Label("Go"),
				entry.Badge("environment").Label("Environment"),
			),
		)
	})
```

A page slug is lower-case letters, digits and dashes. `Title` and `Subheading` head the page. Without `Navigation` the page has an ungrouped item labelled with its title; `resource.Nav{Hidden: true}` leaves it out.

A page has exactly one body: `Content`, `Form`, `Component`, `Widgets` or `Handle`. Anything else is a startup error.

## Content: a read-only schema

`Content` renders entries and layouts, as an [infolist](./infolists.md) does, from the state that `State` returns:

```go
func aboutState(ctx context.Context) (schema.State, error) {
	posts, err := model.Query[models.Post]().Count(ctx)
	if err != nil {
		return nil, err
	}

	return schema.State{
		"framework":   panel.Version,
		"go":          runtime.Version(),
		"environment": string(config.From(ctx).App.Env),
		"posts":       posts,
	}, nil
}
```

## Form: a form the page saves

`Form` with `Save` makes a settings page. `State` loads the starting values; `Save` receives the validated state of the visible, enabled fields:

```go
panel.Page("site-settings").Title("Site settings").
	Navigation(resource.Nav{Group: "Examples", Icon: icon.Settings, Sort: 11}).
	State(loadSettings).
	Form(func(s *schema.Schema) *schema.Schema {
		return s.Components(layout.Section("Site").Columns(2).Schema(
			form.TextInput("name").Required().MaxLength(60),
			form.TextInput("tagline").MaxLength(120),
			form.Toggle("comments_open").Label("Comments open"),
		))
	}).
	Save(saveSettings)
```

```go
func saveSettings(ctx context.Context, state schema.State) error {
	s := SiteSettings{Name: state.String("name"), Tagline: state.String("tagline"), CommentsOpen: state["comments_open"] == true}
	encoded, err := json.Marshal(s, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}

	return storage.Put(ctx, "site-settings.json", encoded)
}
```

Return a `*web.InputError` from `Save` to show errors on fields. `SubmitLabel` changes the button's label. A page form may not use live fields, file uploads, actions or server-searched selects; those are startup errors.

## Component: a registered React component

`Component(key)` draws the body with a React component registered in `resources/js/tungsten.tsx` with the kind `page`. `Props` passes fixed config; `Data` computes data for each request:

```go
panel.Page("post-board").Title("Post board").Subheading("Posts by status.").
	Navigation(resource.Nav{Group: "Examples", Icon: icon.LayoutDashboard, Sort: 12}).
	Component("app.post-board").
	Props(map[string]any{"columns": []models.PostStatus{models.PostDraft, models.PostPublished}}).
	Data(postBoard)
```

The component receives `props.config` and `props.data`. See [Custom components](./custom-components.md#pages).

## Widgets: another dashboard

`Widgets(...)` makes the page a dashboard. `Columns(n)` sets its grid; the default is 2. See [Widgets](./widgets.md).

```go
panel.Page("links-dashboard").Title("Links dashboard").
	Widgets(widget.Stats("link_stats").Lazy(false).Stats(linkStats))
```

## Handle: a React page of your own

`Handle` makes the page a Laravel for Go handler. Render an Inertia page of your app inside the shell with `tungsten.Render`:

```go
panel.Page("reports").Title("Reports").
	Navigation(resource.Nav{Group: "Examples", Icon: icon.FileText, Sort: 14}).
	Handle(func(r *web.Request) *web.Response {
		counts, err := postCounts(r)
		if err != nil {
			return web.Fail(err)
		}
		return tungsten.Render(r, "admin/Reports", inertia.Props{"counts": counts})
	})
```

`"admin/Reports"` is `resources/js/pages/admin/Reports.tsx`. The props get the page's title and breadcrumbs as `page`, and the shell's props are shared already. The React page wraps itself in `AdminLayout` and draws its header with `PageHeader`, both from the installed `page.tsx`:

```tsx
import { Head } from '@inertiajs/react';
import { AdminLayout, PageHeader } from '@/components/tungsten/page';
import { useWirePage } from '@tungsten-admin/core';
import config from '@/tungsten';

export default function Reports({ counts }: { counts: Record<string, number> }) {
  const page = useWirePage();

  return (
    <>
      <Head title={page.title} />
      <PageHeader title={page.title} subheading="Rendered by a React page of the app's own." />
      <p>{counts.draft ?? 0} drafts, {counts.published ?? 0} published.</p>
    </>
  );
}

Reports.layout = [AdminLayout, { config }];
```

`PageHeader` takes `title`, `subheading`, `actions` and children, and places the page header's render hooks. A `tungsten.Render` page shows the shell's render hooks but not `content.start` or `content.end`.

## Authorization

`Can(fn)` decides who may open the page. Return an error to refuse with 403; the navigation item is shown only to users it allows:

```go
panel.Page("reports").Title("Reports").
	Can(func(ctx context.Context) error {
		if u := auth.User[models.User](ctx); u == nil || !u.IsAdmin {
			return auth.Deny("")
		}
		return nil
	}).
	Handle(reportsHandler)
```

## Not built yet

Custom pages have no header actions.
