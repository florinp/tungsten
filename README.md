# Tungsten

[![Tests](https://github.com/florinp/tungsten/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/florinp/tungsten/actions/workflows/ci.yml)
[![Docs](https://github.com/florinp/tungsten/actions/workflows/docs.yml/badge.svg?branch=main)](https://florinp.github.io/tungsten/)

Tungsten is an admin panel framework for [Laravel for Go](https://laravel.com/go), modelled on Filament. You write panels, resources, forms, tables, actions and widgets in Go. The browser draws them with Inertia, React and shadcn/ui, and the React components are copied into your app, so you can edit them like any other shadcn component.

The name comes from the metal light-bulb filaments are made of.

The version is `0.3.0`, for Laravel for Go v0.3: Tungsten's major and minor version follow Laravel for Go's, and the patch is its own. The Go module is this repository, the npm package [`@tungsten-admin/core`](https://www.npmjs.com/package/@tungsten-admin/core) is published from [tungsten-core](https://github.com/florinp/tungsten-core), and the component registry is [tungsten-registry](https://github.com/florinp/tungsten-registry), read straight from GitHub. See [Getting started](#getting-started), or read the [documentation](https://florinp.github.io/tungsten/).

## What it looks like

One resource file gives you a list page with search, sorting, filters and pagination, plus create, edit and view pages and a delete action with confirmation.

```go
type PostResource struct{}

func (PostResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			form.TextInput("title").Required().MaxLength(255),
			form.TextInput("slug").Required().Unique(),
			form.Select("status").Options(
				form.Option{Value: "draft", Label: "Draft"},
				form.Option{Value: "published", Label: "Published"},
			).Default("draft").Required(),
			form.DateTimePicker("published_at").
				VisibleWhen(form.Field("status").Eq("published")),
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
		Filters(t.TernaryFilter("featured")).
		RecordActions(t.EditAction(), t.DeleteAction())
}
```

Register it on a panel and hand the panel to the app in `bootstrap/app.go`:

```go
Packages: []laravel.Package{
	tungsten.New(
		panel.New[models.User]("admin").
			Brand("Blog Admin").
			Resources(resource.New[models.Post](admin.PostResource{})),
	),
},
```

That serves the posts pages at `/admin/posts`, behind the panel's own login page, with navigation and a dashboard.

The app checks every panel when it starts. A form field that isn't a column on the model, a filter on a missing column, or two panels with the same ID stops the app and prints every problem at once, rather than one per restart.

## How it works

Go handles all the behaviour. On each request the server runs your resource definition and sends the browser a tree of nodes, such as `field.text-input` or `column.badge`, with their props. Every panel page is one Inertia component, `tungsten/Page`, which looks up a React renderer for each node.

Validation, authorization, queries and actions all run on the server. Conditions like `VisibleWhen` run in both places, so the form reacts while you type and the server checks the same rule on submit.

There are three parts:

| Part | What it is | Who owns it |
|---|---|---|
| `github.com/florinp/tungsten` | The Go module. Panels, resources, forms, tables, actions, widgets, auth and the CLI commands. | The framework. Update with `go get`. |
| `@tungsten-admin/core` ([tungsten-core](https://github.com/florinp/tungsten-core)) | A headless npm package with the wire types, the renderer registry and the form, table and action hooks. No markup. | The framework. `tungsten:install` pins the exact version. |
| The `@tungsten` shadcn registry ([tungsten-registry](https://github.com/florinp/tungsten-registry)) | The React components for the shell, fields, columns, entries, modals and widgets. A GitHub registry: the shadcn CLI installs straight from the repository, at the tag of this version. | You. They're copied into `resources/js/components/tungsten/`. |

`.tungsten-lock.json` records a hash of every installed file, so `laravel tungsten:upgrade` can tell which files you edited and which it can safely replace.

## Features

- Forms with text, select, toggle, date, file upload, repeater, rich text, markdown, code and builder fields, laid out in sections, grids, tabs and wizards.
- Server-driven tables with search, sorting, four filter kinds, tabs, toggleable columns, bulk actions, grouping, summaries and drag reordering.
- Actions with confirmation and form modals. Long imports and exports run as queued jobs and report back through database notifications.
- Infolists for view pages, dashboard widgets (stats, charts, tables), and relation managers.
- Custom pages that render your own Inertia component inside the panel shell.
- Custom data sources, for records that don't come from the database.
- Multiple panels per app, multi-tenancy, MFA, registration and email verification.
- Theming, dark mode, right-to-left layouts and translations.
- Plugins that bundle resources, pages, migrations and components.
- `tungstentest`, a test package that drives pages, forms and actions from Go at handler speed, without a browser.

The [roadmap](docs/plans/90-roadmap.md) lists what each milestone shipped and, at the bottom, what is still unbuilt or only partly met.

## Requirements

- Go 1.27 or later
- Node.js and npm
- A Laravel for Go app with the React starter (`laravel new --go`)

## Getting started

Start from a Laravel for Go app with the React starter, and add the Go module:

```sh
laravel new --go myapp
cd myapp
go get github.com/florinp/tungsten
```

The `make:tungsten-*` and `tungsten:*` commands come with the package, so register it first, with no panels yet, in `Packages` in `bootstrap/app.go`:

```go
import "github.com/florinp/tungsten"

func Options() laravel.Options {
	return laravel.Options{
		// ...
		Packages: []laravel.Package{
			tungsten.New(),
		},
	}
}
```

Generate a panel, then pass it to `tungsten.New` (and import `app/admin`):

```sh
laravel make:tungsten-panel admin    # writes admin/admin_panel.go and admin/resources.go
```

```go
tungsten.New(admin.AdminPanel()),
```

Install the admin UI. The command asks no questions: it adds `@tungsten-admin/core` from npm, copies the React components from the registry at this version's tag into `resources/js/components/tungsten/`, and writes the [agent skills](#agent-skills) to `.agents/skills/`.

```sh
laravel tungsten:install
```

It ends by printing a short script. Paste it into `resources/views/app.html`, right after `{{.Head}}`, so a dark panel doesn't flash white on reload. It also prints the lines that list the skills in `AGENTS.md`.

Add a resource, migrate, create a user and run the app. The starter's database is Postgres, so the `DATABASE_URL` in `.env` must point at a running server.

```sh
laravel make:tungsten-resource User --register    # admin/users.go and a smoke test
laravel migrate
laravel make:tungsten-user
laravel dev
```

Open `/admin` and sign in with the user you just created. Until you give the panel an Access gate, every signed-in user may use it; `admin/admin_panel.go` has a commented example.

From here:

- Generate resources for your other models with `make:tungsten-resource <Model> --register`. It reads the model's fields and writes a form, a table and a smoke test you run with `go test ./...`.
- Add pages and dashboard widgets with `make:tungsten-page` and `make:tungsten-widget`.
- Run `laravel tungsten:doctor` when something looks wrong, and `laravel tungsten:upgrade` after you upgrade the Go module.

[docs/site/installation.md](docs/site/installation.md) covers each step in detail, and [docs/site/commands.md](docs/site/commands.md) every command.

## Running the sample app

`examples/blog` is a Laravel for Go app with two panels: an admin panel at `/admin` and a writers' panel at `/app`. It uses every field, column, entry and widget type, a custom data source, custom pages and an example plugin. Its admin UI is already installed and committed, and `@tungsten-admin/core` comes from npm.

```sh
cd examples/blog
cp .env.example .env && laravel key:generate
npm install
npm run build
laravel migrate:fresh --seed
laravel serve
```

Sign in at `/admin` as `test@example.com` with the password `password`.

To try unreleased changes to the components or the core package, build them from checkouts of [tungsten-core](https://github.com/florinp/tungsten-core) and [tungsten-registry](https://github.com/florinp/tungsten-registry) next to this repository and reinstall from those:

```sh
# From the directory that holds tungsten, tungsten-core and tungsten-registry
(cd tungsten-core && npm install && npm pack)         # tungsten-admin-core-0.3.0.tgz
node tungsten-registry/scripts/build-local.mjs        # writes tungsten-registry/dist

cd tungsten/examples/blog
laravel tungsten:upgrade \
  --registry ../../../tungsten-registry/dist \
  --core ../../../tungsten-core/tungsten-admin-core-0.3.0.tgz
```

That points the blog's `package.json` and lock file at the local builds, so don't commit those two changes.

## Documentation

The user docs are published at **https://florinp.github.io/tungsten/**. Their source is in [`docs/site`](docs/site/index.md), as a VitePress site that deploys to GitHub Pages on every push to `main` that changes it. To run it locally (it serves at `http://localhost:5173/tungsten/`):

```sh
cd docs/site && npm install && npm run dev
```

Start with [panels](docs/site/panels.md), [resources](docs/site/resources.md), [forms](docs/site/forms.md) and [tables](docs/site/tables.md).

The design work lives in [`docs/plans`](docs/plans/README.md). It has the vision and scope, the architecture, one ADR per design decision, and the research notes on Laravel for Go, Filament, shadcn and Inertia that the decisions cite.

## Agent skills

[`skills/`](skills) holds skills for coding agents, in the style of the ones the Laravel for Go starter ships in `.agents/skills/`. They point the agent at the Markdown docs of the installed Tungsten version, which come with the Go module, so the agent reads the real API instead of guessing from Filament. `laravel tungsten:install` writes them to the app's `.agents/skills/`, and `tungsten:upgrade` updates the ones the app hasn't changed:

| Skill | Covers |
|---|---|
| `writing-tungsten-panels` | Finding the docs, panels, resources, generators, startup checks, conventions |
| `tungsten-forms-and-infolists` | Fields, layouts, conditions, validation, live fields, uploads, view pages |
| `tungsten-tables-and-actions` | Columns, filters, tabs, actions, modals, exports, imports, data sources |
| `tungsten-widgets-and-pages` | Dashboards, widgets, custom pages |
| `tungsten-auth-and-tenancy` | Access gates, `Can`, sign-in features, tenant scoping |
| `tungsten-frontend` | Custom React components, the installed UI, theming, upgrades |
| `testing-tungsten-panels` | `tungstentest` |

List them in the app's `AGENTS.md`, as `examples/blog/AGENTS.md` does; the install prints the lines. The sample app links to `skills/` instead of copying it.

## Repository layout

| Path | Contents |
|---|---|
| `/` (root package) | The `tungsten` package and its CLI commands |
| `panel`, `resource`, `form`, `table`, `action`, `layout`, `entry`, `widget`, `schema` | The public Go API |
| `data`, `cond`, `wire`, `tenancy`, `mfa`, `notify`, `plugin` | Data sources, conditions, the wire protocol and the optional subsystems |
| `tungstentest` | Test helpers for apps |
| `skills` | Skills for coding agents working on Tungsten apps |
| `examples/blog` | The sample app |
| `examples/plugins/announcements` | An example plugin |
| `scripts/fixture.sh` | Installs the UI into a fresh starter and type-checks it, as CI does |

## Development

CI runs these. Run them before pushing:

```sh
gofmt -l .
go vet ./... && go test ./...
(cd examples/blog && go test ./...)
(cd examples/plugins/announcements && go test ./...)
(cd docs/site && npm ci && npm run build)
```

Two root tests read the other repositories from checkouts next to this one, and skip without them: the upgrade test reads `../tungsten-registry` (or `TUNGSTEN_REGISTRY_DIR`), and the tsgen test checks the wire types in `../tungsten-core` (or `TUNGSTEN_CORE_DIR`). The upgrade test also reads M7's registry from an older commit with `git archive`, so it needs full git history.

The wire types in `@tungsten-admin/core` are generated from `wire` and `cond`. After changing either, run `TUNGSTEN_DIR=../tungsten scripts/sync-go.sh` in tungsten-core.

`scripts/fixture.sh <base|radix> <dir>` installs the admin UI into a fresh starter for one shadcn base and builds it, from local builds of `../tungsten-registry` and `../tungsten-core`. CI runs it for both bases, the `maia` preset and the opt-in components.

## License

MIT. See [LICENSE](LICENSE).
