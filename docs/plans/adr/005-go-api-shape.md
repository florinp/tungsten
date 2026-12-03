# ADR-005: Go API shape

- **Status:** Accepted (planning)
- **Related:** ADR-001, ADR-002, ADR-006, `subsystems/resources-and-pages.md`, `subsystems/schemas.md`

## Context

The brief asks for Filament's developer experience (a resource in about 50 lines) in idiomatic Go, with no static `make()`, no traits and no container magic. Any reflection must be justified. This ADR settles three questions:

1. Chained methods or functional options?
2. Is a resource generic over its record type?
3. How do callbacks receive the record, the form state and the request with type safety?

Facts that shape the answer:

- Laravel for Go is itself generic-heavy: `model.Query[T]()`, `auth.User[U](ctx)`, `auth.Ability[U]`, `laravel.ServicesOf[T]`. It also uses Go generic methods such as `func (b *Builder[T]) WhereHas[R any]`, which requires Go 1.27 (research/laravel-go.md Part C, "Querying a model type generically").
- `*web.Request` implements `context.Context`, and every model function takes a `context.Context` (https://laravel.com/go/docs/models#introduction).
- Policies are values: `auth.Ability[U]` is `func(*U) error` (https://laravel.com/go/docs/authorization#writing-policies).
- Filament's closures receive parameters injected by name (`$state`, `$get`, `$record`, `$operation`, …). Go cannot do that (research/filament.md, "Livewire-coupled mechanisms").

## Options

### 1. Chained methods on pointer builders (chosen)

```go
form.TextInput("title").Label("Title").Required().MaxLength(255)
```

- **For:** the feel the brief asks for, and every option discoverable by typing `.`. Each component type exposes only the methods that make sense for it.
- **Against:** Go has no inheritance. Shared methods (`Label`, `Hidden`, `ColumnSpan`, `VisibleWhen` …) must return the concrete type for chaining to continue, so they must be written once per type.

### 2. Functional options

```go
form.TextInput("title", form.Label("Title"), form.Required(), form.MaxLength(255))
```

- **For:** a common Go idiom, and easy to extend from other packages.
- **Against:**
  - Options are package-level functions in one namespace, so `form.MaxLength` also type-checks when passed to `form.Toggle`. Making that a compile error needs one option type per field kind, which defeats the idiom.
  - Discoverability drops, because the IDE lists every option in the package.
  - Conditional options (`VisibleWhen(form.Field(...))`) read worse.

### 3. Config struct literals

```go
form.TextInput{Name: "title", Required: true, MaxLength: 255}
```

- **For:** zero magic, and every option visible in godoc as a field.
- **Against:**
  - It cannot tell "unset" from zero (`MaxLength: 0`).
  - Nested layouts become deeply indented literals.
  - Conditions and callbacks are still needed, so the style ends up mixed.
  - It reads furthest from the requested feel.

## Decision

### Builders: chained methods, with shared methods generated

- Each component is a struct type with unexported fields, created by a constructor that takes the required arguments: `form.TextInput(name string) *form.TextInputField`. Type names carry a kind suffix (`TextInputField`, `TextColumn[T]`, `TextEntry`, `SectionLayout`), and constructors keep the Filament name for familiarity.
- **Shared behaviour** lives in exported embedded base structs that are generic over the concrete type, so promoted methods return the concrete type and chaining continues:

  ```go
  // package form
  type FieldBase[S any] struct {
  	self     S
  	name     string
  	label    string
  	visible  *cond.Condition
  	// ...
  }

  func (b *FieldBase[S]) Label(label string) S                 { b.label = label; return b.self }
  func (b *FieldBase[S]) VisibleWhen(c cond.Condition) S        { b.visible = &c; return b.self }
  func (b *FieldBase[S]) Required() S                           { /* ... */ return b.self }

  type TextInputField struct {
  	FieldBase[*TextInputField]
  	maxLength int
  }

  func TextInput(name string) *TextInputField {
  	f := &TextInputField{}
  	f.FieldBase = newFieldBase(f, name)
  	return f
  }

  func (f *TextInputField) MaxLength(n int) *TextInputField { f.maxLength = n; return f }
  ```

  - **Justification:** there is no reflection, no code generation and no runtime cost. `form.TextInput("t").Label("T").MaxLength(9)` type-checks because `Label` returns `*TextInputField`. The self-referential type argument (`FieldBase[*TextInputField]`) is legal because it goes through a pointer.
  - **Cost:** pkg.go.dev lists the shared methods under the embedded `FieldBase` rather than on each type. The docs site compensates with a per-component reference page generated from the Go source.
  - **Alternatives rejected:**
    - Builders returning an interface. That loses the type-specific methods after the first shared call.
    - A forwarding-method generator (`go generate` writing `func (f *TextInputField) Label(...) *TextInputField` for each type). It gives slightly better godoc, but generated code in the repository plus a generator to maintain is a worse trade.
- **Builders are not safe for concurrent mutation**, and they don't need to be. A definition function such as `Form`, `Table` or `Infolist` builds a fresh tree on every call, and the framework calls it per request (ADR-002 rebuilds on eval). The cost is a few microseconds per form. Building per request is what lets definitions read the request (`c.User`, the record, feature flags) without hidden state.

### Resources are generic over the record type

```go
type Definition[T any] interface {
	Form(s *schema.Schema) *schema.Schema
	Table(t *table.Table[T]) *table.Table[T]
}

func New[T any](def Definition[T]) *Resource[T]
```

Registration is explicit and names the type once:

```go
panel.Resources(
	resource.New[models.Post](PostResource{}),
)
```

Go's type inference cannot recover `T` from a value's method set, so `New[models.Post]` is spelled out. That one line is the only place it appears. `*Resource[T]` satisfies the non-generic `resource.Any` interface, which the panel stores.

**Why generic:** the table, the data source, record hooks, authorization and relation managers all handle `T` values. Being generic makes those type-checked (`func(p models.Post) string`) and lets `data.Models[T]` call `model.Query[T]()` directly.

**Why the form schema is not generic:** schemas are reused outside resources (action modals, filters, dashboard filters, auth pages), where no record exists. Forms address state by path, so `T` would add no checking to `form.TextInput("title")`. When a form callback needs the record, it calls the generic accessor `schema.RecordOf[T](c)`.

### Typed values through methods on generic owners

Go 1.27 allows methods to declare type parameters of their own. Laravel for Go uses this, for example `func (b *Builder[T]) WithQuery[R any](...)` (src: model/load.go:76). We use it where a component needs a second type, as in `form.Repeater("comments").RelationshipOf[models.Comment]("comments")`. We do **not** rely on generic methods to satisfy interfaces; whether Go 1.27 allows that is UNVERIFIED.

Components that need the resource's `T` are instead created **by a method on the generic owner**, so `T` is inferred from the owner and the developer writes no type arguments:

```go
func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.Columns(
		t.Text("title").Searchable().Sortable().
			Description(func(p models.Post) string { return p.Slug }),
		t.Badge("status").Color(func(p models.Post) theme.Color { return statusColor(p.Status) }),
		t.DateTime("published_at").Sortable(),
	).RecordActions(
		t.EditAction(),
		t.Action("publish").Icon(icon.Send).RequiresConfirmation().
			Handle(func(c action.Context, p *models.Post) error {
				return model.Update(c, p, db.Values{"status": "published"})
			}),
	)
}
```

`t.Text`, `t.Badge`, `t.Filter`, `t.Action` and `t.BulkAction` return `*table.TextColumn[T]`, `*action.RecordAction[T]` (through an `action.Factory[T]` that `table.Table[T]` embeds) and so on, so every callback is typed by `T` without the developer writing `[models.Post]`.

### Callback signatures

Each callback takes one **context struct** for its context, plus typed values where a record exists. This replaces Filament's injection by parameter name:

| Context | Type | Carries | Example callback |
|---|---|---|---|
| Schema component | `schema.Context` | `context.Context` (embedded); `Operation`; `State schema.State`; `Record any`; `User()`; `Panel`; `Resource` | `OptionsFrom(func(c schema.Context) ([]form.Option, error))` |
| State write | `schema.Setter` | `Value(path, v)`, `Clear(path)` | `AfterStateUpdated(func(c schema.Context, set schema.Setter) error)` |
| Table cell | the typed record | `func(p T) string`, or `func(ctx context.Context, p T) (string, error)` when I/O is needed | `t.Text("x").FormatUsing(func(p models.Post) string)` |
| Record action | `action.Context` + `*T` | `context.Context`; `Data schema.State` (the modal form); `Arguments map[string]any`; `Parent *action.Context`; `Notify(...)`; `Redirect(url)`; `Halt()`; `Cancel()` | `Handle(func(c action.Context, p *T) error)` |
| Bulk action | `action.Context` + `[]T` | the same, plus `SelectedQuery()` for "all matching" | `Handle(func(c action.Context, ps []models.Post) error)` |
| Resource hooks | `resource.Context` + `*T` | `context.Context`; `Operation`; `Panel` | `BeforeSave(c resource.Context, p *T, state schema.State) error` |
| Query scoping | `resource.Context` + `*model.Builder[T]` | | `Query(c resource.Context, q *model.Builder[T]) *model.Builder[T]` |

Context structs embed `context.Context`, so `model.Find(c, ...)`, `auth.Authorize(c, ...)` and `laravel.ServicesOf[T](c)` work directly. This follows Laravel for Go's own choice of making `*web.Request` a `context.Context` (https://laravel.com/go/docs/handlers). Contexts are created per request and never stored beyond it.

`schema.State` offers typed getters that never panic: `String(path) string`, `Int(path) int64`, `Float(path) float64`, `Bool(path) bool`, `Time(path) (time.Time, bool)`, `Strings(path) []string` and `Path(path) any`, plus `Set(path, v)` for hooks that change state before saving (full list in `subsystems/schemas.md`). It also offers `Decode[T](state, path) (T, error)` for structured values. The record accessor is `schema.RecordOf[T](c) (*T, bool)`. It returns `false` when there is no record (create) or the type differs. A mismatch is a programming error, which `tungsten:doctor` and debug-mode panics surface.

### Optional behaviour through optional interfaces, not configuration bags

A resource definition opts into extra behaviour by implementing more methods. The framework detects them with type assertions, the standard library idiom (compare `io.WriterTo`, or the `RouteKeyName()` and `TableName()` methods in Laravel for Go: https://laravel.com/go/docs/models#table-and-column-names):

```go
func (PostResource) Configure(c *resource.Config)                                    // slug, labels, navigation, record title
func (PostResource) Infolist(s *schema.Schema) *schema.Schema                         // view page
func (PostResource) Relations() []resource.Relation                                  // relation managers
func (PostResource) Query(c resource.Context, q *model.Builder[models.Post]) *model.Builder[models.Post]
func (PostResource) Can(c resource.Context, a resource.Ability, p *models.Post) error // authorization (ADR-010)
func (PostResource) BeforeSave(c resource.Context, p *models.Post, s schema.State) error
func (PostResource) AfterSave(c resource.Context, p *models.Post) error
func (PostResource) Source() data.Source[models.Post]                                // non-model data (ADR-006)
```

The full list, with each method's lifecycle point, is in `subsystems/resources-and-pages.md`. Each optional interface is a named type, for example `resource.WithInfolist` and `resource.Authorizer[T]`, so a developer can assert compliance at compile time:

```go
var _ resource.Authorizer[models.Post] = PostResource{}
```

### Startup checks instead of runtime surprises

When the admin package's `Register` runs, it builds every definition once with a probe context and validates them. A failure stops the app from starting, with an error that names the package and the resource, which is the documented behaviour for package startup checks (https://laravel.com/go/docs/packages#checks-at-startup). The checks:

- Column and field names exist in `T`'s field map (`db.Fields` plus `json` tags; ADR-006).
- Relationship names exist as `model:"..."` fields.
- Sortable and searchable columns map to real database columns.
- No two components share an ID.
- Custom component keys are well-formed.

Because `Register` may run more than once (https://laravel.com/go/docs/packages#checks-at-startup), each run assigns its results rather than appending them.

### Reflection: where and why

| Use | Why it is needed | Cost and containment |
|---|---|---|
| Field map for `T` from `db.Fields(reflect.Type)` and `json` tags (ADR-006) | Map state keys and column names to struct fields and database columns; Laravel for Go exposes exactly this API for reflection-based callers | Built once per `T` at startup and cached |
| Filling state from a record and applying state to a record (`encoding/json` round trip plus field-map assignment) | There is no mass assignment in Laravel for Go (research/laravel-go.md Part C, "Mass assignment") | Contained in `data.Models[T]`; custom sources bypass it |
| Synthesized validation target (`reflect.StructOf`; ADR-008) | `validation.For` needs struct field pointers | Built once per schema shape and cached |
| Parsing `model:"..."` tags for relationships | No relationship metadata API exists | Startup only |
| Condition operators over form state (`cond`; added in M2) | State values are `any`: JSON numbers and lists, or whatever a hook wrote, such as `[]string` or a nil `*time.Time`; the operators must treat them as the browser treats JSON | Kind checks on single values in `cond.go`; no type construction |

Everything else is plain typed code. Developers never need reflection.

## Consequences

- The resource file reads like the brief's sketch, and every callback is type-checked.
- **Cost:** shared builder methods appear under the embedded `FieldBase[S]`, `ColumnBase[T, S]` and `ComponentBase[S]` in godoc, not on each concrete type.
- **Cost:** Go 1.27 or newer is required, the same floor as Laravel for Go (src: go.mod).
- **Cost:** two ways to reach the record. Table and action callbacks receive `T` directly; schema callbacks call `schema.RecordOf[T](c)`. The split follows from schemas being reused outside resources, and the docs explain it once.
