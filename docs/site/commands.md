# Commands

Tungsten adds these commands to the `laravel` CLI. Run `laravel list` to see them with the app's own.

## tungsten:install

Installs the admin UI into the app's frontend: the `@tungsten` registry items and `@tungsten-admin/core`. It asks no questions.

```sh
laravel tungsten:install
```

The steps, in order:

1. Checks that the app has a `package.json`, and that `node`, `npm` and `npx` are on the `PATH`.
2. Runs `npx -y shadcn@4.24.0 init --base <base> --preset <preset> --yes` when the app has no `components.json`.
3. Reads the `style` in `components.json` to pick the base adapter: the `slot` item for a `base-*` style, `slot-radix` for a `radix-*` one. Other styles are refused.
4. Runs `npm install --save-exact @tungsten-admin/core@<version>`.
5. Runs `npx tungsten sync florinp/tungsten-registry/panel#v<version> florinp/tungsten-registry/slot#v<version>`, plus any opt-in items. The registry is a [GitHub registry](https://ui.shadcn.com/docs/registry/github), so the shadcn CLI reads the items straight from the repository at the version's tag. The `tungsten` bin comes with `@tungsten-admin/core`; it installs registry items with shadcn's API and never overwrites a file that exists. `resources/js/tungsten.tsx` is created once and is yours after that: a reinstall keeps it as it is. shadcn adds a dependency the registry pins to one version, such as `recharts@3.8.0`, as `^3.8.0`; the sync writes the exact version back to `package.json` and runs `npm install` to update the lock file. A version you changed to something else is left alone.
6. Writes `resources/js/components/tungsten/.tungsten-lock.json`, with the version, the registry it installed from and the SHA-256 of each installed file.
7. Writes the [agent skills](./installation.md#agent-skills) to `.agents/skills/` and records them in the lock. A skill file that exists is left alone, unless the lock shows it unchanged since an earlier install, in which case it is replaced; a skill you deleted stays deleted.
8. Prints how to register a panel, the [head script](./installation.md#add-the-head-script), and, when `AGENTS.md` doesn't name them yet, the lines that list the skills there.

| Flag | Default | Use |
|---|---|---|
| `--dry-run` | off | Print each step's command without running it. |
| `--skip-npm` | off | Only check the app; run no npm or npx command. |
| `--base` | `base` | The component library `shadcn init` sets up when the app has none: `base` or `radix`. |
| `--preset` | `nova` | The shadcn preset `shadcn init` uses when the app has none. |
| `--registry` | `florinp/tungsten-registry#v<version>` | Where the `@tungsten` items come from: a GitHub repository and ref, or a directory built by the registry's `scripts/build-local.mjs`. |
| `--core` | `@tungsten-admin/core@<version>` | The npm package spec of the core package, such as a path to a packed `.tgz`. |
| `--skip-skills` | off | Don't write the agent skills. |
| `--with` | none | Opt-in items to install too, separated by commas: `rich-editor`, `markdown-editor`, `code-editor`, `builder` ([Editors](./forms.md#editors)), `query-builder`, `table-grouping`, `table-summaries`, `table-reorder` ([Tables](./tables.md#query-builder)) and `global-search` ([Global search](./panels.md#global-search)). |

`<version>` is `panel.Version`, currently `0.2.1`. The shadcn CLI version is pinned too, since its commands are not a public API.

The lock records the opt-in items; running the command again keeps them, and `tungsten:upgrade` updates them with the panel. Running the command again also keeps the plugin records in the lock file. Files that exist are left alone; use [`tungsten:upgrade`](#tungsten-upgrade) to update them.

## tungsten:plugin

Installs a plugin's registry items. The plugin's Go module comes from `go get`; this is the second of the two install commands ([Plugins](./plugins.md)).

```sh
laravel tungsten:plugin @announcements=https://example.com/r/{name}.json @announcements/banner
```

| Argument | Meaning |
|---|---|
| `@namespace=url` | The plugin's registry namespace and URL. The namespace is lower-case kebab case, such as `@acme-blog`, and may not be `@tungsten` or `@shadcn`. The URL needs a `{name}` placeholder. |
| `items...` | The registry items to install, each in the namespace, such as `@announcements/banner`. |

| Flag | Use |
|---|---|
| `--dry-run` | Print each step without changing anything. |

The command needs `components.json` and the lock file, so run `tungsten:install` first. It:

1. Adds the namespace to `components.json`.
2. Runs `npx tungsten sync <items>`, which never overwrites existing files.
3. Records the files the sync wrote, found by hashing `resources/js` before and after, in `.tungsten-lock.json` under `plugins.<namespace>`, with the URL and items.
4. Prints the import line for each installed `register.ts`, to add to `resources/js/tungsten.tsx`. It does not edit that file.
5. Reminds you to add the plugin to the panel in Go and to run `laravel migrate`.

## tungsten:upgrade

```sh
laravel tungsten:upgrade [--dry-run] [--restore] [--force a.tsx,b.tsx] [--registry <source>] [--core <spec>] [--skip-skills]
```

Moves the installed UI and the agent skills to the Go module's version. Pristine files are replaced, modified files are kept with a diff, a copy of the new version and an agent prompt under `storage/framework/tungsten-upgrade/<version>/`, and deleted files stay deleted. It ends by running `tungsten:doctor`. See [Upgrading](./upgrading.md) for the steps and flags.

## tungsten:doctor

```sh
laravel tungsten:doctor [--strict]
```

Prints a table of checks, each OK, WARN or FAIL, with the fix:

| Check | What it compares |
|---|---|
| Laravel for Go | the `go.laravel.com` version in the binary against the tested range (v0.2.0 up to below v0.3.0, the minor line Tungsten follows) |
| Installed UI version and protocol | the lock file's `version` and `protocol` against the Go module's |
| Installed files | each file in the lock against its hash: unchanged, changed, deleted |
| `@tungsten-admin/core` | `node_modules/@tungsten-admin/core/package.json` against the Go module's version |
| `@tungsten` registry | the registry the lock says the UI was installed from is this version's tag (a local build passes) |
| Theme tokens | `resources/css/app.css` defines `--primary`, `--destructive`, `--success`, `--warning` and `--info` |
| Panel UI | every node type the panel's resources, pages, dashboard and render hooks render has an entry in the installed `renderers.tsx` or in an opt-in item's `components/tungsten/extras/*.ts` |
| Panel opt-in items | the opt-in items the panel's fields, tables and global search need are installed; the fix names `laravel tungsten:install --with <items>` |
| Custom components | every custom key used in Go is a string key in `resources/js/tungsten.tsx` or in a plugin's installed files |
| Plugins | the panel's plugins and the plugin registries in the lock |

The panels are rendered without a request, with a blank record. A part that fails to render that way is reported as a warning. The custom-key check is a text search, so it can miss keys built at runtime.

It exits with status 1 when a check fails, and with `--strict` also when one warns, for CI. It runs no subprocess, so it never meets a shadcn prompt.

## make:tungsten-resource

```sh
laravel make:tungsten-resource Post [--view] [--simple] [--empty] [--db] [--register] [--panel admin] [--dir admin] [--models models] [--no-test] [--force]
```

Reads the model's struct from `models/` with `go/parser` (the app need not compile) and writes `admin/posts.go` with a field and a column for each model field:

| Model field | Form | Column |
|---|---|---|
| `ID`, `json:"-"`, `crypt.*` | skipped | skipped |
| `CreatedAt`, `UpdatedAt` | skipped | `t.DateTime(x).Sortable().Toggleable(true)` |
| `string` named like `email` | `form.TextInput(x).Email().MaxLength(255)` | `t.Text(x)` |
| `string` named `body`, `content`, `description`, ... (or a `text` column with `--db`) | `form.Textarea(x)` | skipped |
| `string` | `form.TextInput(x).MaxLength(255)` (the column's length with `--db`) | `t.Text(x)`, the first two searchable |
| `bool` | `form.Toggle(x)` | `t.Boolean(x)` and a ternary filter |
| integers, floats, `numeric.Decimal` | `form.TextInput(x).Integer()` or `.Numeric()` | `t.Text(x).Sortable()` |
| `time.Time` | `form.DateTimePicker(x)` | `t.DateTime(x).Sortable()` |
| a string type with constants in `models` | `form.Select(x).Options(...)` | `t.Badge(x)` and a select filter |
| `db.JSON[map[string]string]`, `db.JSON[[]string]` | `form.KeyValue(x)`, `form.TagsInput(x)` | skipped |
| `AuthorID` beside `Author *User` with `model:"belongs_to"` | `form.Select("author_id").Relationship("author", "name").Searchable()` | `t.Text("author.name")` |
| `[]Tag` with `model:"belongs_to_many"` | `form.Select("tags").Relationship("tags", "name").Multiple().Searchable()` | skipped |
| `model:"has_many"` | skipped; the command suggests a relation manager | skipped |

Fields that are not pointers and have no `db:",default"` tag are `Required()`. The related title is the first of `name`, `title`, `label` and `email` on the related model. A field it has no builder for gets a TODO comment.

It also writes `tests/feature/posts_resource_test.go`, a smoke test that signs in a `factories.User` to the panel (`--panel`), opens the list, and submits an empty create form expecting an error on the first required field. It needs `tests.New` and the starter's User factory. If the panel's Access gate checks a role, give the factory call that state.

- `--view` adds an `Infolist`, which gives the resource a view page.
- `--simple` sets `c.Simple = true`: create and edit happen in modals.
- `--empty` leaves the form and table empty, with TODO comments.
- `--db` reads the table's columns with `schema.Columns`, for string lengths and text columns. The database must be migrated.
- `--register` adds `resource.New[models.Post](PostResource{})` to `var Resources = []resource.Any{...}` in `admin/resources.go`, creating the file if needed. Pass the list to your panel with `.Resources(admin.Resources...)`. Without it, the command prints the line to add. No generator edits `bootstrap/app.go`.

The resource has no `Can` method, so every user the panel lets in may do everything with it, as for any resource without one; the file ends with a commented example.

## make:tungsten-page

```sh
laravel make:tungsten-page Settings [--form | --react] [--react-dir admin] [--dir admin] [--force]
```

Writes `admin/settings_page.go` with `func SettingsPage() *panel.CustomPage`:

- by default, a `Content` page that shows `State` as entries;
- with `--form`, a `Form` that `State` fills and `Save` stores;
- with `--react`, a `Handle` page that calls `tungsten.Render(r, "admin/Settings", props)`, and `resources/js/pages/admin/Settings.tsx` with `PageHeader` and `Settings.layout = [AdminLayout, { config }]`.

Register it with `.Pages(admin.SettingsPage())`.

## make:tungsten-widget

```sh
laravel make:tungsten-widget PostsOverview [--chart | --table=Post | --react] [--dir admin] [--models models] [--force]
```

Writes `admin/posts_overview_widget.go` with `func PostsOverviewWidget() widget.Widget`: a `widget.Stats` by default, a line `widget.Chart` with `--chart`, a `widget.Table` of the model's latest records with `--table`, or a `widget.Custom` with `--react`. With `--react` it also writes `resources/js/components/admin/posts-overview.tsx`, which reads its data with `useWidget`, and prints the line to register it in `tungsten.tsx`:

```tsx
'app.posts-overview': { kind: 'widget', component: PostsOverview },
```

Add the widget with `.Dashboard(admin.PostsOverviewWidget())`.

## make:tungsten-panel

```sh
laravel make:tungsten-panel admin [--path /admin] [--dir admin] [--tenant Team] [--force]
```

Writes `admin/admin_panel.go` with `func AdminPanel() *panel.Panel[models.User]` and `.Resources(Resources...)`, and an empty `admin/resources.go` when there is none. The user type comes from `auth.Session[...]` in `bootstrap/app.go`, else `models.User`. Register the panel with `tungsten.New(admin.AdminPanel())` in `Packages`. The panel has no Access gate; the file has a commented example.

With `--tenant Team` the panel gets [tenancy](/tenancy) over `models.Team`, with a `Tenants` query through the `team_user` join table, and starts with no resources: the shared `Resources` list is left for panels without tenancy, and `resources.go` is not written.

## make:tungsten-user

```sh
laravel make:tungsten-user [--panel admin] [--name Ada --email ada@example.com --password ...]
```

Creates a user who can sign in: it asks for the name, email and password (hidden), or reads the flags, hashes the password with `hash.Make` and saves the user with `model.Create`. The user type needs string `Name`, `Email` and `Password` fields. It writes no file. When the panel's Access gate refuses the new user, it says so; in the sample app, set `is_admin` for the admin panel. With `-n`, give every flag.

## tungsten:prune-uploads

Not a command but a scheduled task, registered by the package to run hourly. It deletes files that file upload fields staged more than a day ago and no form saved, on each panel's upload disk.
