---
name: writing-tungsten-panels
description: Builds and changes Tungsten admin panels in a Laravel for Go app, using the installed Tungsten version's Markdown docs, the make:tungsten-* generators and the startup checks. Use when adding or changing a panel, a resource, its pages, navigation, plugins or translations, or any code under the app's panel packages (such as admin/).
---

# Writing Tungsten Panels

Tungsten is an admin panel framework for Laravel for Go, modelled on Filament. Panels, resources, forms, tables, actions and widgets are written in Go; the browser draws them with Inertia, React and shadcn/ui.

## 1. Consult the Installed Tungsten Docs

The `github.com/florinp/tungsten` module ships its user docs as Markdown, for the exact version the app depends on. Read the relevant page before using or changing a Tungsten API. Never translate Filament PHP into Go by guesswork: the names often match, but the shapes don't, and many Filament features don't exist.

Locate the docs directory:

```sh
.agents/skills/writing-tungsten-panels/scripts/docs-path.sh
```

| Topic | Page |
| --- | --- |
| Install, first panel, head script | `installation.md` |
| Panels, navigation, global search | `panels.md` |
| Resources, `Can`, `Query`, header actions, relation managers | `resources.md` |
| Fields, layouts, conditions, validation, live fields, uploads | `forms.md` |
| Columns, search, filters, tabs, grouping, summaries, reordering | `tables.md` |
| Actions, modals, toasts, bulk actions | `actions.md` |
| View pages | `infolists.md` |
| Dashboards and widgets | `widgets.md` |
| Custom pages | `custom-pages.md` |
| React components of your own | `custom-components.md` |
| Records from an API or memory | `data-sources.md` |
| Login, access gate, profile, MFA, registration | `auth.md` |
| Tenancy | `tenancy.md` |
| Bell notifications, exports, imports, queued actions | `notifications.md` |
| Plugins and render hooks | `plugins.md` |
| Theme, translations | `theming.md`, `i18n.md` |
| Every command | `commands.md` |
| `tungstentest` | `testing.md` |
| Upgrades and the lock file | `upgrading.md` |

Tungsten runs on Laravel for Go: for models, migrations, factories, validation rules, auth and queues, use the `writing-laravel-go-apps` skill and the `go.laravel.com` docs.

## 2. How It Works

- Go owns all behaviour. Each request runs the resource definition on the server and sends the browser a tree of nodes (`field.text-input`, `column.badge`, `widget.stats`) with their props. Every panel page renders one Inertia component, `tungsten/Page`.
- Validation, authorization, queries and actions run on the server only. Conditions such as `VisibleWhen` run in both places: the form reacts while the user types, and the server checks the same rule on submit.
- Definitions are built for each request, so callbacks may close over anything.
- The app checks every panel when it starts and prints every problem at once: a field or column naming no model field, a filter on a missing column, a duplicate panel ID, a custom page with two bodies. Read the startup error; it names the resource and the fix.

There are three parts. The Go module and `@tungsten-admin/core` (npm) belong to the framework. The React components in `resources/js/components/tungsten/` came from the `@tungsten` registry but belong to the app; see the `tungsten-frontend` skill before editing them.

## 3. Where Things Live

| Thing | Location |
| --- | --- |
| Panel registration | `Packages: []laravel.Package{tungsten.New(admin.AdminPanel())}` in `bootstrap/app.go` |
| A panel | `admin/admin_panel.go` (`make:tungsten-panel admin`), one package per panel (`admin/`, `writer/`) |
| The panel's resource list | `var Resources = []resource.Any{...}` in `admin/resources.go` |
| One resource | `admin/<plural>.go`, such as `admin/posts.go`, holding the definition, its relation definitions and its option lists |
| Custom pages | `admin/<name>_page.go` (`make:tungsten-page`), or grouped in `admin/pages.go` |
| Widgets | `admin/<name>_widget.go` (`make:tungsten-widget`), or grouped in `admin/dashboard.go` |
| Panel tests | `tests/feature/<plural>_resource_test.go`, `package feature_test` |
| React components of the app | `resources/js/components/admin/`, registered in `resources/js/tungsten.tsx` |
| Catalogues | `lang/<locale>.json`, embedded with `//go:embed *.json` |

Match the app's existing layout: look at sibling files in the panel package before adding one.

## 4. Start From the Generators

The generators write files the app then owns. They never edit `bootstrap/app.go` and never overwrite without `--force`; they print the line that registers what they wrote.

```sh
laravel make:tungsten-panel admin                 # admin/admin_panel.go, admin/resources.go
laravel make:tungsten-resource Post --register    # admin/posts.go and a smoke test, added to admin/resources.go
laravel make:tungsten-resource Category --simple --register   # list page only, modals for the rest
laravel make:tungsten-resource Post --view        # adds an Infolist, so a view page
laravel make:tungsten-page Settings --form        # admin/settings_page.go
laravel make:tungsten-widget PostsOverview --chart
laravel make:tungsten-user
```

`make:tungsten-resource` reads the model's struct (the app need not compile) and writes a field and a column for each model field, `Required()` for non-pointer fields, relationship selects for `belongs_to`, and a smoke test. Then refine the result by hand. Use `--db` after migrating to read string lengths and text columns.

## 5. A Resource

A definition is a Go type with `Form` and `Table`, wrapped with `resource.New[T]`. Everything else is an optional method:

```go
type PostResource struct{}

func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.FileText, Sort: 1}
	c.RecordTitle = "title"
}

func (PostResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			form.TextInput("title").Required().MaxLength(255),
			form.Select("status").Options(postStatuses...).Default("draft").Required(),
			form.Textarea("body").Rows(8).ColumnSpanFull(),
		),
	)
}

func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Columns(
			t.Text("title").Searchable().Sortable(),
			t.Badge("status"),
			t.DateTime("published_at").Sortable().Since(),
		).
		DefaultSort("-created_at").
		RecordActions(t.EditAction(), t.DeleteAction())
}

func (PostResource) Can(_ resource.Context, a resource.Ability, p *models.Post) error {
	if a == resource.Delete && p != nil && p.Featured {
		return auth.Deny("Unfeature the post before deleting it.")
	}

	return nil
}
```

| Optional method | Effect |
| --- | --- |
| `Configure(c *resource.Config)` | `Slug`, `Label`, `PluralLabel`, `RecordTitle`, `Navigation`, `Simple`, `GlobalSearch`, `Tenancy` |
| `Can(c, ability, rec) error` | The one place a resource authorizes (`tungsten-auth-and-tenancy` skill) |
| `Query(ctx, q) *model.Builder[T]` | Scopes every query: the list and the record lookup; outside the scope is a 404 |
| `Infolist(s)` | Adds the view page |
| `HeaderActions(page, a)` | Replaces the default header actions per page kind |
| `Relations() []resource.Relation` | Relation managers, with `resource.Manage[Parent, Child](name, def)` |
| `HeaderWidgets(page)`, `FooterWidgets(page)` | Widgets above and below the list, edit and view pages |
| `NavigationBadge(ctx)` | A deferred sidebar badge |
| `GlobalSearchDetails(c, rec)` | Lines under a global search result |
| `Source() data.Source[T]` | Records from somewhere other than the model's table |

There are no Filament-style lifecycle hooks (`mutateFormDataBeforeCreate`, `afterSave`, observers on the resource). Put save-time logic in the model, in an action, or in a field's `AfterStateUpdated`; don't invent methods the resource package doesn't define.

## 6. Conventions

- Field, column and entry names are state paths: the model's JSON field names (`published_at`), or dotted relationship paths (`author.name`, `tags.name`). A name that isn't a field or a relationship is a startup error unless the field is `Dehydrated(false)`.
- Name things in the user's terms and let defaults work: the label of `published_at` is already "Published at", and the slug of `KitchenSink` is `kitchen-sinks`. Set `Label` only when the default reads wrong.
- Keep option lists, status-to-colour functions and small helpers in the resource's file, below the definition. Share them between form, table and infolist rather than repeating literals.
- Use semantic colours (`theme.Success`, `theme.Danger`, `theme.Gray`), never palette shades, in Go.
- Every builder method that takes a label takes a `lang.Text`, from `github.com/florinp/tungsten/lang`. Use `lang.Key("posts.fields.title")` in apps with more than one locale, or `lang.Trans("Title")` when the app keeps its translations in Laravel's own `lang` files (`i18n.md`).
- Query models with `go.laravel.com/model` inside callbacks, and pass the callback's context (`c`, `ctx`) through. In a tenant panel, scope your own queries with `tenancy.Scope`.
- Opt-in UI (rich, markdown and code editors, builder, query builder, grouping, summaries, reordering, global search) needs `laravel tungsten:install --with <items>`. A field without its UI shows a note with the command, and `tungsten:doctor` names the missing items.
- Write comments only for a non-obvious why, as the rest of the app does.

## 7. Verify

```sh
go build ./... && go test ./...      # the startup checks run in every test that boots the app
laravel tungsten:doctor               # the UI, opt-in items, custom keys and plugins against the Go code
```

Add or update a `tungstentest` test for each resource you change (`testing-tungsten-panels` skill). Load the panel in the browser only to check how it looks; the tests cover behaviour.
