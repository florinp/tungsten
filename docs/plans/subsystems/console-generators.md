# Subsystem: console commands and generators

This subsystem covers the commands the admin package registers with the app's `laravel` CLI. There are two groups:

- **Frontend lifecycle commands** install, upgrade and check the shadcn-based UI and the npm runtime (`tungsten:install`, `tungsten:upgrade`, `tungsten:doctor`, `tungsten:plugin`), exactly as decided in ADR-003.
- **Code generators** (`make:tungsten-*`) write Go (and, for custom components, TSX) source files the developer then owns.

Commands are ordinary `laravel.Command` values, registered from the package with `app.Commands(...)` (https://laravel.com/go/docs/packages#commands).

**Status:**

| Command | Status | Reason |
|---|---|---|
| `tungsten:install` | v1 | Required to get any UI (ADR-003) |
| `tungsten:upgrade` | v1 | The only way edited registry files receive updates (ADR-003) |
| `tungsten:doctor` | v1 | Version matching and missing registrations (ADR-003) |
| `tungsten:plugin` | v1 | Installs a plugin's registry items into the lock (`plugins-and-extensibility.md`) |
| `make:tungsten-resource` | v1 | The main productivity generator (Filament's `make:filament-resource --generate`; research/filament.md §17) |
| `make:tungsten-panel`, `make:tungsten-page`, `make:tungsten-widget` | v1 | Small templates |
| `make:tungsten-user` | v1 | Creating the first admin user is a day-one need. There is no `make:user` in Laravel for Go (research/laravel-go.md Part C, "Code generators") |
| `make:tungsten-relation-manager` | later | Needs the relation-manager API to settle first |
| `make:tungsten-field`, `make:tungsten-column`, `make:tungsten-entry` (Go + TSX custom component scaffold) | later | Docs and examples cover v1 |
| `make:tungsten-plugin` | later | A starter repository is enough until there is an ecosystem |
| `make:tungsten-importer`, `make:tungsten-exporter` | later | With import and export (ADR-007) |
| `make:tungsten-theme` | dropped | Folded into `tungsten:install --theme` (ADR-009) |
| Component discovery caching (`filament:cache-components`, `filament:optimize`) | dropped | Nothing is discovered; registration is explicit |
| `filament:assets` (publishing compiled assets) | dropped | There are no prebuilt assets (ADR-003) |

## Responsibilities

- Run `npx`, `npm` and the shadcn CLI non-interactively from Go. `process.Run` has no TTY passthrough, so stdin is empty (research/laravel-go.md Part C, "Shelling out", UNVERIFIED that no TTY API exists).
- Own the lock file `resources/js/components/tungsten/.tungsten-lock.json` and the upgrade algorithm.
- Check versions across the Go module, the npm package and the registry protocol.
- Generate source files with `text/template` + `go/format`, never overwriting (create with `O_EXCL`), and print the registration snippet.
- Read model structs with `go/parser` + `go/ast` (static, no reflection), and optionally the live database schema with `schema.Columns`.

**Not responsible for:**

- editing `bootstrap/app.go` or any panel registration code (fixed decision 6; see open question 1)
- running the app or Vite (`laravel dev` does that)

## Go API sketch

The commands are internal types. The only public API is the set of options for customizing generators.

```go
// internal/console
type Install struct{ panel *tungsten.Package }        // implements laravel.Command

func (*Install) Name() string        { return "tungsten:install" }
func (*Install) Description() string { return "Install the admin UI: shadcn, registry items and @tungsten-admin/core" }
func (c *Install) Flags(f *flag.FlagSet) {
	f.StringVar(&c.base, "base", "base", "shadcn primitive base: base|radix|aria")
	f.StringVar(&c.preset, "preset", "", "shadcn preset passed to init")
	f.BoolVar(&c.theme, "theme", false, "write the panel colours into app.css as a registry theme item")
	f.BoolVar(&c.dryRun, "dry-run", false, "print commands without running them")
	f.BoolVar(&c.skipNPM, "skip-npm", false, "only run Go-side checks")
}
func (c *Install) Run(ctx context.Context, con *console.Console) error

// Registered in tungsten.Package.Register:
// app.Commands(&Install{...}, &Upgrade{...}, &Doctor{...}, &PluginInstall{...},
//              &MakeResource{...}, &MakePanel{...}, &MakePage{...}, &MakeWidget{...}, &MakeUser{...})
```

`laravel.Command` is `Name`/`Description`/`Run`, with optional `Flags(*flag.FlagSet)` and `Arguments()` (https://laravel.com/go/docs/console#writing-commands, #arguments-and-options).

Public customization of generators:

```go
package tungsten

// Generators lets an app replace templates (Filament's replaceable generators).
type Generators struct {
	Templates fs.FS                       // overrides by file name, e.g. "resource.go.tmpl"
	FieldFor  func(f gen.ModelField) string // map a model field to a form builder expression
	ColumnFor func(f gen.ModelField) string
}

// tungsten.New(panels...).WithGenerators(tungsten.Generators{Templates: myTemplates})
```

## Frontend lifecycle commands (ADR-003)

### `tungsten:install`

1. **Preflight.** Find `node`, `npx` and `package.json` under `config.App.BasePath` (https://laravel.com/go/docs/console#introduction). `exec.ErrNotFound` from `process.Run` means Node is missing (https://laravel.com/go/docs/processes#failed-processes); print the manual steps and exit 1.
2. **Init shadcn if needed.** If there is no `components.json` (the starter has none; research/laravel-go.md Part A, "Starter application"), run `npx shadcn@<pinned> init --base <base> --yes [--preset <p>]`. The `-t vite` template is implied by detection (research/shadcn.md §1). All runs use `process.Stdout(con.Stdout()).Stderr(con.Stderr()).Timeout(10*time.Minute).EnsureSuccessful()` (https://laravel.com/go/docs/processes#process-output).
3. **Add the registry namespace.** `npx shadcn@<pinned> registry add @tungsten=https://registry.<domain>/v<version>/{style}/{name}.json`. `{style}` resolves to e.g. `base-nova`, selecting the per-base variant (research/shadcn.md §2, §9).
4. **Install the runtime.** `npm install @tungsten-admin/core@<version> --save-exact`. The version comes from `runtime/debug.ReadBuildInfo` for module `github.com/florinp/tungsten`.
5. **Sync the UI.** `npx tungsten sync @tungsten/panel [items…]`. The bin ships in `@tungsten-admin/core` and calls `addRegistryItems(items, { cwd, overwrite: false })` from `shadcn/registry`, which never prompts and skips existing files (research/shadcn.md §4, "Programmatic alternative"; §9, "Programmatic API"). It prints the list of written files as JSON.
6. **Write the lock.** For each written file, record the SHA-256 of the bytes on disk (after the CLI's transforms), its item name and the version.
7. **Head script and theme.** Insert the five-line dark-mode script into the root view (`resources/views/app.html` in the starter; laravel/go:resources/views/app.html, research/laravel-go.md Part A) between markers, but only if the markers are absent. With `--theme`, also add the panel colours as a `registry:theme` item (ADR-009).
8. **Print next steps:** the Go snippet for `bootstrap/app.go`, the `tungsten.tsx` location and `laravel dev`.

Lock file shape:

```json
{
  "version": "0.4.2",
  "protocol": 1,
  "style": "base-nova",
  "files": {
    "resources/js/components/tungsten/fields/text-input.tsx": { "item": "@tungsten/field-text-input", "sha256": "…" },
    "resources/js/pages/tungsten/Page.tsx": { "item": "@tungsten/page", "sha256": "…" }
  },
  "plugins": { "@acme-blog": { "url": "https://acme.dev/r/{style}/{name}.json", "items": ["@acme-blog/plugin"] } }
}
```

### `tungsten:upgrade`

1. Read the target version (`ReadBuildInfo`) and the lock. If they are equal, print "up to date" and only run doctor.
2. Rewrite the `@tungsten` URL in `components.json` `registries` to the new versioned URL (research/shadcn.md §2). This is a JSON edit that keeps key order.
3. Run `npm install @tungsten-admin/core@<version> --save-exact`.
4. Classify every tracked file: **pristine** (its hash matches the lock), **modified**, or **missing** (deleted by the developer: respected and not restored, unless `--restore`).
5. Delete the pristine files. Run `npx tungsten sync <installed items + new default items>`, which recreates them at the new version, skips modified files, and adds files for items new in this version.
6. For each modified file, run `npx shadcn@<pinned> add <item> --diff <path>` and save the output to `storage/framework/tungsten-upgrade/<version>/<path>.diff`. `--diff` is read-only (research/shadcn.md §4, "Inspecting and syncing upstream changes").
7. Print a summary table (file, state, diff path), the changelog URL for the version, and a ready-made agent prompt: "merge `<diff>` into `<file>`, keeping local changes".
8. Rewrite the lock: new hashes for recreated files; modified files keep their old hash and get `"upstream": "<version>"`, so the next upgrade knows the base.
9. Run `tungsten:doctor`.

Flags: `--dry-run`, `--restore` (recreate missing files), and `--force <path>` (overwrite one modified file after showing its diff).

### `tungsten:doctor`

Checks, each printed as OK, WARN or FAIL with a fix:

| Check | How |
|---|---|
| Go module version vs `node_modules/@tungsten-admin/core/package.json` | `ReadBuildInfo` vs the JSON read |
| Protocol of the installed registry files | `meta.protocol` recorded in the lock vs the Go `tungsten.protocol` (ADR-001) |
| shadcn installed and the `@tungsten` registry configured | read `components.json` |
| Every node type used by the panels has an installed UI item | build the panels once with a probe context, collect node types, compare with the lock's items |
| Every custom component key is registered | static scan of `resources/js/tungsten.tsx` for string keys (best effort), plus the runtime check at `/-/doctor` in debug mode (ADR-003) |
| Semantic colour tokens in `app.css` | text search for `--success:` etc. (ADR-009) |
| `password.reset` route exists when password reset is on | `urls.Has(ctx, "password.reset")` (research/laravel-go.md Part B §2) |
| Translations complete for configured locales | ADR-012 |
| Upstream drift of stock primitives (informational) | `npx shadcn add <deps> --dry-run` |

`--strict` turns WARN into a non-zero exit, for CI. Exit codes use `console.Exit(n)` (https://laravel.com/go/docs/console#exit-status).

## Generators

All generators:

- **Templates.** Rendered with `text/template` from an embedded `templates/` FS, which the app can override through `tungsten.Generators.Templates`. Laravel for Go's own generators use inline `fmt.Sprintf` stubs, and their helpers (`createFile`, `addToAll`, `addImport`, `modulePath`) are unexported (research/laravel-go.md Part C, "Code generators"; src: make_command.go, make_job.go, migrate.go). We therefore reimplement the small parts we need.
- **Formatting.** Output goes through `go/format.Source`. A formatting error is a generator bug: the command prints the raw output and exits 1.
- **Never overwrite.** Files are created with `os.O_CREATE|os.O_EXCL`; `--force` replaces.
- **Module path.** Read from the app's `go.mod` (`golang.org/x/mod/modfile`) for imports.
- **Paths** are relative to `config.App.BasePath`. The default target directory is `admin/` (package `admin`), configurable with `--dir`.
- **Registration is printed,** not inserted. Example output:

  ```
  Created admin/posts.go
  Register it in bootstrap/app.go:
      resource.New[models.Post](appadmin.PostResource{}),
  ```

### `make:tungsten-resource Model [--generate] [--db] [--view] [--simple] [--panel=admin] [--dir=admin]`

1. **Find the model.** Parse `models/*.go` with `go/parser` (`parser.ParseDir` with comments). Find `type <Model> struct`. Error if it is missing, listing the struct types found.
2. **Read the fields** from the AST, without compiling or reflection:
   - name, Go type expression, `json` tag, `db` tag, `model` tag
   - pointer means nullable
   - embedded structs are followed within the same package, as Laravel for Go maps anonymous embedded structs' columns as if declared directly (https://laravel.com/go/docs/database#mapping-rows-to-structs)
3. **Optionally (`--db`) read the live columns** with `schema.Columns(ctx, table)` (https://laravel.com/go/docs/schema#inspecting-the-schema; src: schema/schema.go:128-156) to learn string lengths and nullability. The table name is computed as Laravel for Go does: a `TableName()` method found in the AST, else `db.TableName(TypeName)` (https://laravel.com/go/docs/models#table-and-column-names). Column types are dialect-specific strings (research/laravel-go.md Part C, "Models").
4. **Map fields to builders** (overridable through `Generators.FieldFor` and `ColumnFor`):

| Model field | Form | Column |
|---|---|---|
| `ID`, `CreatedAt`, `UpdatedAt`, `json:"-"`, `crypt.Encrypted[...]` | skipped | `ID` skipped; timestamps → `t.DateTime(...).Sortable().Toggleable(hidden)` |
| `string` named `*email*` | `form.TextInput(x).Email()` | `t.Text(x).Searchable()` |
| `string` with DB type `text` | `form.Textarea(x)` | skipped |
| `string` | `form.TextInput(x).MaxLength(n)` (n from DB when `--db`) | `t.Text(x).Searchable()` (first two string columns) |
| `bool` | `form.Toggle(x)` | `t.Boolean(x)` |
| integer, float, `numeric.Decimal` | `form.TextInput(x).Numeric()` | `t.Text(x).Numeric().Sortable()` |
| `time.Time`, `*time.Time` | `form.DateTimePicker(x)` | `t.DateTime(x).Sortable()` |
| `date.Date` | `form.DatePicker(x)` | `t.Date(x)` |
| named string type with constants in the package (enum) | `form.Select(x).Enum(<consts>)` | `t.Badge(x)` |
| `db.JSON[map[string]string]` | `form.KeyValue(x)` | skipped |
| `XxxID` + `Xxx *T \`model:"belongs_to"\`` | `form.Select("xxx_id").Relationship("xxx", "<title>").Searchable()` | `t.Text("xxx.<title>")` |
| `[]T \`model:"belongs_to_many"\`` | `form.Select(x).Multiple().Relationship(...)` | skipped |
| `[]T \`model:"has_many"\`` | skipped (a relation manager is suggested in the output) | skipped |

   Enum constants are found by scanning `const` blocks for values of the named type. The `<title>` attribute is the first of `name`, `title`, `label` or `email` present on `T`, else `id`.
   `Required()` is added for non-pointer fields without `db:",default"` (https://laravel.com/go/docs/models#database-defaults).
5. **Write the file.** Without `--generate`, the file has empty `Form` and `Table` bodies with TODO comments. With `--view`, an `Infolist` method is added. With `--simple`, `Configure` sets `c.Simple = true` (create and edit in modals).
6. **Print the registration line.**

Example output for the `Post` model in `00-vision-and-scope.md` with `--generate`:

```go
// Code generated by make:tungsten-resource; edit freely.
package admin

type PostResource struct{}

func (PostResource) Configure(c *resource.Config) { c.RecordTitle = "title" }

func (PostResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.Select("author_id").Relationship("author", "name").Searchable().Required(),
		form.TextInput("title").Required().MaxLength(255),
		form.TextInput("slug").Required().MaxLength(255),
		form.Textarea("body").Required(),
		form.Select("status").Enum(models.PostDraft, models.PostPublished).Required(),
		form.Toggle("featured"),
		form.DateTimePicker("published_at"),
	)
}

func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.Columns(
		t.Text("author.name").Label("Author"),
		t.Text("title").Searchable(),
		t.Text("slug").Searchable(),
		t.Badge("status"),
		t.Boolean("featured"),
		t.DateTime("published_at").Sortable(),
		t.DateTime("created_at").Sortable().Toggleable(table.HiddenByDefault),
	).RecordActions(t.EditAction(), t.DeleteAction()).BulkActions(t.DeleteBulkAction())
}
```

The comment line deliberately does not use the `// Code generated … DO NOT EDIT.` form, so that Go tooling does not treat the file as generated.

### Other generators

| Command | Writes | Notes |
|---|---|---|
| `make:tungsten-panel id [--path=/id]` | `admin/<id>_panel.go` with a `func <Id>Panel() *panel.Panel[models.User]` | Detects the user model from `auth.Session[...]` in `bootstrap/app.go` by AST, defaulting to `models.User` |
| `make:tungsten-page Name [--resource=posts]` | `admin/<name>_page.go` (schema page), or with `--react` also `resources/js/pages/tungsten/<Name>.tsx` with `<AdminLayout>` | ADR-011 |
| `make:tungsten-widget Name [--stats\|--chart\|--table=Model] [--react]` | a Go widget constructor; with `--react`, a TSX component + the key to register | `widgets.md` |
| `make:tungsten-user [--panel=admin]` | **Creates a user record** (no file): prompts for name, email and password with `Ask` and `Secret` (https://laravel.com/go/docs/console#prompting-for-input). Hashes with `hash.Make` and saves with `model.Create`. With `-n`, it reads `--name`, `--email`, `--password` | The panel's `Access` gate must allow the user. The command warns if it does not, by running `Access` with the new user |

## shadcn components

None directly. The commands install and diff registry items (research/shadcn.md §4, §9).

## Lifecycle notes

- **No prompts from subprocesses.** Every shadcn invocation is either `init --yes`, `registry add`, `add --diff` (read-only) or `add --dry-run`, or goes through `addRegistryItems` (no prompts). The plain `add -y` still prompts per differing file (research/shadcn.md §4, "Non-interactive use"). Our own prompts use `console` and fall back to defaults with `-n` (https://laravel.com/go/docs/console#running-unattended).
- **Timeouts.** `process.Run` defaults to 60 s (https://laravel.com/go/docs/processes#process-options). Install and upgrade set 10 min for npm steps.
- **Windows.** `npx` is `npx.cmd`. The command resolves it with `exec.LookPath` before `process.Run`.

## Dependencies

- **Subsystems:** `plugins-and-extensibility.md` (`tungsten:plugin`), `theming-and-i18n.md` (`--theme`, doctor checks), `panels.md` (panels built for doctor), `resources-and-pages.md` (`Definition` shape generated), `auth-and-mfa.md` (`make:tungsten-user`, reset route check).
- **Laravel for Go:**
  - console commands, flags, prompts, exit codes (https://laravel.com/go/docs/console)
  - package commands (https://laravel.com/go/docs/packages#commands)
  - `process` (https://laravel.com/go/docs/processes)
  - `schema.Columns` (https://laravel.com/go/docs/schema#inspecting-the-schema)
  - `config.App.BasePath` (src: config/config.go)
  - `hash.Make` (https://laravel.com/go/docs/hashing)
  - `model.Create` (https://laravel.com/go/docs/models#creating-models)
- **shadcn:** CLI `init`, `registry add`, `add --diff/--dry-run`, and `addRegistryItems` (research/shadcn.md §4, §9). The CLI version is pinned per release.
- **Go:** `go/parser`, `go/ast`, `go/format`, `text/template`, `golang.org/x/mod/modfile`, `runtime/debug`.

## Testing

- **Command tests** use `client.Command("make:tungsten-resource Post --generate")` and the `AssertSuccessful` / `AssertOutputContains` assertions (https://laravel.com/go/docs/console#testing-commands) against a fixture app directory with `APP_BASE_PATH` pointing at a temp dir. The generated file is compared with a golden file and must compile: the test runs `go vet` on the fixture module.
- **Install and upgrade tests** fake `npx` and `npm` with `processtest.New(client).Respond(...)` and `AssertRanInOrder(...)` (https://laravel.com/go/docs/processes#testing). The sync bin's JSON output is faked to drive lock writing.
- **The framework's CI** additionally runs the real `tungsten:install` and `tungsten:upgrade` against three fixture host apps, one per base (ADR-003).

## Open questions

1. **Auto-register generated resources by editing Go code?** Laravel for Go's own `make:job` and `make:command` append to `var All` lists through AST edits (research/laravel-go.md Part C, "Code generators"). **Recommended:** print, don't edit, for v1. Panel registration is a builder chain inside `bootstrap/app.go`, not a `var All` list, so an AST edit is fragile. Revisit if users adopt a `var Resources = []resource.Any{...}` convention that `make:tungsten-panel` could generate and later append to.
2. **Where to put generated files:** `admin/` at the app root or `internal/admin/`? **Recommended:** `admin/`, matching Laravel for Go's flat top-level packages (`handlers/`, `models/`; https://laravel.com/go/docs/structure).
3. **The upgrade merge strategy:** `.diff` files or `.upstream` copies side by side? **Recommended:** `.diff` files in `storage/framework/` (not in `resources/`, so Vite never picks them up), with `--upstream-copies` as an option.
4. **Pinning the shadcn CLI.** `npx shadcn@<pinned>` downloads per run when it is not installed. **Recommended:** add `shadcn` as an exact devDependency during install, so runs are offline-capable and reproducible.

## As built (M8, first half, 2026-12-04)

- **`tungsten:plugin` is built** (`plugincmd.go`): `laravel tungsten:plugin [--dry-run] @ns=<url> <items...>`. It writes the namespace to `components.json` with `addRegistry`, runs `npx tungsten sync <items>` through `process`, and stores `plugins.<ns>` (`url`, `items`, `files` with SHA-256) in the lock. `readLock`, `saveLock` and `hashTree` are shared helpers for `tungsten:upgrade` and `tungsten:doctor`. The tests fake the sync with `processtest`.
- **Lock shape.** `{version, files: {path: sha256}, plugins?: {"@ns": {url, items, files}}}`. `tungsten:install` keeps `plugins` when it rewrites the lock.
- **What `tungsten:doctor` can read:** `Panel.PluginList()` for plugins; `Panel.Check()` errors; the custom keys in nodes (`type: "custom"`, `component`, `props.kind` of `field`, `column`, `entry`, `layout`, `widget`, `page`), including render hook nodes in `tungsten.hooks`; the lock's `files` and `plugins`.
- **Generator targets.** The APIs that `make:tungsten-*` should emit are in the roadmap's M8 status paragraph.
- **Not built in the first half:** every `make:tungsten-*` generator, `tungsten:upgrade` and `tungsten:doctor`. They came in the second half, below.

## As built (M8, second half, 2026-12-04)

The user-facing reference is `docs/site/commands.md` and `docs/site/upgrading.md`.

- **Generators** (`make.go`, `internal/gen`). Templates are embedded and every Go file goes through `go/format`; a template that produces invalid Go is a bug the command reports. Models are read with `go/parser` from `models/` (`--models`), so the app does not need to compile: struct fields, embedded structs, `TableName`, `db` and `json` tags, `model:` relation tags, and typed string constants as enums. Files are created with `O_EXCL`; `--force` replaces them.
- **Deviation: `--empty` instead of `--generate`.** Generating the form and table from the model is the default, because an empty resource is rarely what anyone wants. `--empty` writes TODO bodies.
- **Q8 as built.** No generator edits `bootstrap/app.go`. Each prints the line to add. `--register` adds the resource to `var Resources = []resource.Any{...}` in `admin/resources.go` through `go/ast` (creating the file, and adding imports, as needed), and `make:tungsten-panel` writes a panel that calls `.Resources(Resources...)`.
- **Q3 as built.** Generated resources have no `Can` method, so the resource is allow-by-default and the startup warning about resources without `Can` stays visible. The file ends with a commented `Can` example. Generating `Can` returning nil would hide that warning.
- **Smoke test.** `make:tungsten-resource` writes `tests/feature/<name>_resource_test.go` when the app has `tests.New` and `factories.User` (the starter's), else it says why it skipped. The test opens the list and submits an empty create form expecting an error on the first required field (not with `--simple`, whose create is a modal).
- **`--db`** reads `schema.Columns` for string lengths and text columns.
- **`make:tungsten-user`** goes through `panel.Any.CreateUser`, which sets string `Name`, `Email` and `Password` fields by reflection, hashes with `hash.Make`, saves with `model.Create`, and reports whether the panel's Access gate admits the user.
- **`tungsten:doctor`** needs `panel.Any.Inventory`: each resource's form, infolist, table and widgets (`resource.Any.Nodes`), custom pages, the dashboard and render hooks are rendered without a request, with a blank record, through `schema.Inspect`, which recovers per component. A part that cannot render that way is a WARN, not a crash. The custom-key check reads string keys from `tungsten.tsx` and the plugins' installed files. The tested Laravel for Go range is v0.1.1 to below v0.2.0 (R1).
- **U16.** No command calls another app command; see the risks file.
- **Tests.** `make_test.go` (the acceptance test copies `testdata/genapp`, runs the generators, then `go build`, `go vet` and `go test` on the result; plus overwrite, `--register` and `make:tungsten-user` tests), `upgrade_test.go` (builds the registry at M7's commit and at the working tree, installs from the first, edits and deletes files, upgrades with a Go fake of `npx tungsten sync`; plus dry run and doctor tests) and `internal/gen/model_test.go`. The registry test skips under `-short` or without git, node and npx.

## As built (M10, 2026-12-04)

- `make:tungsten-panel <id> --tenant=Team` writes a panel with `Tenancy(tenancy.New(tenancy.Config[models.User, models.Team]{...}))`. `Tenants` queries the teams through the guessed join table (`team_user`, from the two model names in alphabetical order) and `RouteKey` is left at the key. The panel's `Resources()` starts empty and `resources.go` is not written, because the shared `Resources` list is for the panel without tenancy; resources added to the tenant panel need a `team_id` column or `c.Tenancy`.
- `tungsten:doctor` prints one line per panel with tenancy, saying how each resource is scoped, such as "shared by every tenant: labels; projects, tags by team_id; notes via project.team_id".

## As built (M11, 2026-12-04)

- `make:tungsten-user` marks the new user's email verified (an `EmailVerifiedAt` or `EmailVerified` field), so a panel with `EmailVerification()` lets them in.
- `tungsten:doctor` checks the renderers of `field.one-time-code`, `mfa.methods`, `mfa.qr-code` and `mfa.recovery-codes` in apps with an MFA panel. No generator template changed: MFA, registration and verification are one line each on the panel.

## As built (M12, first half, 2026-12-04)

- `tungsten:install --with rich-editor,markdown-editor,code-editor,builder` installs opt-in items with the panel; names may carry the `@tungsten/` prefix, and unknown names fail before anything runs. The lock records them under `items`; later installs keep them, and `tungsten:upgrade` (and its dry run) syncs `@tungsten/panel` plus the recorded items.
- `tungsten:doctor` reads the renderer keys in `components/tungsten/extras/*.ts` along with `renderers.tsx`. A missing renderer that belongs to an opt-in item is reported in a "Panel <id> opt-in items" row that names `laravel tungsten:install --with <items>`; other missing renderers keep the "restore the registry item" advice.
- No generator template changed. `make:tungsten-resource` doesn't guess editors from column types.

## As built (M12, second half, 2026-12-04)

- `--with` accepts `query-builder`, `table-grouping`, `table-summaries`, `table-reorder` and `global-search` too.
- `tungsten:doctor` maps the pseudo types `filter.query-builder`, `table.groups`, `table.summaries`, `table.reorder` and `shell.global-search` to those items, so a panel that uses a feature without its item gets the `--with` fix.
- `make:tungsten-resource` writes a commented `c.GlobalSearch` line under `c.RecordTitle`, naming the title field. Nothing else is guessed.
