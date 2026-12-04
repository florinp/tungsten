# ADR-002: Dynamic behaviour without closures

- **Status:** Accepted (planning)
- **Related:** ADR-001 (wire protocol), ADR-004 (client forms), ADR-005 (Go API shape), ADR-008 (validation)

## Context

Filament passes closures everywhere, and they run on the server inside a Livewire round trip (research/filament.md, "Schemas package" and "Livewire-coupled mechanisms"). Typical cases:

1. **Visibility and disabled state** that depend on another field: `->visible(fn (Get $get) => $get('status') === 'published')`.
2. **Required state** that depends on another field.
3. **Dependent options**: a city select whose options depend on the country select.
4. **Derived values**: `afterStateUpdated(fn (Set $set, $state) => $set('slug', Str::slug($state)))`.
5. **Options and labels computed from the database or the record.**
6. **Repeater items**: add, remove and reorder, where each item has its own conditions.

Go closures cannot cross the wire. Each round trip costs a network hop: 30 to 150 ms for an admin used on the same continent, more on poor links. The three candidates below are judged on latency, expressiveness and developer experience.

## Options

### A. Server re-evaluation only

Every interaction posts the form state to the server. The server rebuilds the schema with that state, re-runs the Go callbacks, and returns a new tree. This is what Livewire does.

- **Latency:** one round trip per interaction for every dynamic rule, including the trivial "show this when status is published". Toggling a select visibly lags. Debouncing hides some of it but makes typing-driven rules feel sticky.
- **Expressiveness:** total. Any Go code can run.
- **Developer experience:** closest to Filament. Every rule is a Go closure.
- **Other costs:** server load scales with keystrokes, and the response must be merged into client state without clobbering what the user typed in the meantime (a race Livewire handles with its own state syncing).

### B. Declarative conditions evaluated in the browser only

Conditions are data (an expression tree) that the browser evaluates against the current form state.

- **Latency:** zero.
- **Expressiveness:** limited to the condition grammar. It cannot load options from the database or compute a slug with Go code.
- **Developer experience:** a small DSL to learn. There is no escape hatch for logic beyond the grammar.

### C. Hybrid: browser conditions for state predicates, server evaluation for everything else (chosen)

Rules that are pure predicates over the form state compile to a `cond.Condition` that the browser evaluates. Rules that need Go (database access, the record, arbitrary computation, writing other fields) run on the server through a targeted re-evaluation request that a field explicitly opts into with `.Live()`.

## Decision

**Option C.** The two halves work as follows.

### Client-side conditions

The grammar is a JSON expression tree that the Go builders produce. Developers never write it by hand.

```go
// package cond
type Condition struct {
	Op   string      `json:"op"`             // "eq","ne","in","nin","gt","gte","lt","lte","filled","blank","truthy","falsy","matches","and","or","not","operation"
	Path string      `json:"path,omitzero"`  // state path, relative to the component's container (repeater item) unless it starts with "/"
	Arg  any         `json:"arg,omitzero"`   // literal (string, number, bool, []any)
	Args []Condition `json:"args,omitzero"`  // for and/or/not
}
```

The Go surface reads like the sketch in the brief:

```go
form.DateTimePicker("published_at").
	VisibleWhen(form.Field("status").Eq("published")),

form.TextInput("company_name").
	RequiredWhen(form.Field("type").In("business", "nonprofit")),

form.Toggle("notify").
	DisabledWhen(form.Field("email").Blank().Or(form.OnOperation(schema.View))),
```

- `form.Field(path)` returns a `cond.Ref` with methods `Eq`, `Ne`, `In`, `NotIn`, `Gt`, `Gte`, `Lt`, `Lte`, `Filled`, `Blank`, `Truthy`, `Falsy` and `Matches(regexp string)`. Conditions compose with `And`, `Or` and `Not`. `form.OnOperation(op)` tests `schema.Create`, `schema.Edit` or `schema.View`, which the client knows from the page kind.
- **Scope rule.** Inside a repeater or builder item, a relative path resolves within the same item, as Filament's `$get('../x')` does. A leading `/` resolves from the form root.
- **Comparison semantics** are defined once in `@tungsten-admin/core` (`evaluate(condition, state, scope)`) and once in Go (`cond.Eval`), and shared fixture tests check that both agree. Specifically:
  - Strings compare exactly.
  - Numbers compare numerically after parsing.
  - `filled` means not null, not `""`, and not an empty array.
- **The server re-checks conditions on submit.** A field hidden by a condition is not validated and not saved. This uses Filament's `dehydrated` semantics: hidden fields are dropped, so a client that bypasses the UI cannot write a hidden field (ADR-008).

### Server re-evaluation (`Live`)

```go
form.Select("country_id").
	Relationship("country", "name").
	Live(),                                 // changes trigger server evaluation of dependents

form.Select("city_id").
	OptionsFrom(func(c schema.Context) ([]form.Option, error) {
		return cityOptions(c, c.State.Int("country_id"))
	}).
	DependsOn("country_id"),                // re-evaluated when country_id changes

form.TextInput("title").
	Live(form.OnBlur()).
	AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
		if c.Operation == schema.Create {
			set.Value("slug", str.Slug(c.State.String("title")))
		}
		return nil
	}),
```

- **Trigger.** A field marked `.Live()` triggers evaluation on `change` (the default), on `blur` (`form.OnBlur()`), or after a pause (`form.Debounce(400*time.Millisecond)`).
- **Request.** The client sends `POST /{panel}/-/eval` through Inertia's `useHttp` (research/inertia-client.md §5) with this body:
  - `signature` (ADR-001: identifies the page, record and operation, signed with HMAC)
  - `schema`: which schema on the page, such as `form` or `action:<id>`
  - `changed`: the path that changed
  - `state`: the full current form state
- **Server.** The server verifies the signature and re-authorizes: the user may still view this page and record. It rebuilds the schema from the Go definition with the submitted state, then:
  1. runs `AfterStateUpdated` for `changed`, collecting `set` operations;
  2. re-evaluates every component whose `DependsOn` includes `changed`, or a path written in step 1. That covers options, labels, server-side visibility and default values.
- **Response.** A JSON `wire.EvalResult`:
  - `set`: values to write into the form state
  - `patch`: replacement `wire.Node`s by ID
  - `errors`: optional
- **Stateless.** There is no server-side form session. Everything needed to rebuild the schema is in the signed page reference plus the posted state.
- **Race handling.** Each eval request carries a sequence number, and the client drops responses older than the latest one for the same `changed` path. `set` writes skip any field the user edited after the request left (a per-field "edited since" counter in the form store; ADR-004). Fields being patched show a skeleton for at most 150 ms, then a spinner.
- **Server-only visibility.** `VisibleUsing(func(c schema.Context) bool)` also exists. It is evaluated when the page renders and on eval responses. It is the fallback when a rule cannot be written as a `cond.Condition`, such as a rule that checks a permission or a record relation. As built (review fix, 2026-12-04): the values of fields it hides, outside repeater items, are left out of `data.record` on the edit page, of an edit or view modal's mounted state, and of an eval response's `set` (`Schema.HiddenOnServer`). They stay inactive, so saving leaves their columns alone (`TestServerHiddenFieldsNeverReachTheBrowser`).

### What goes where

| Need | Mechanism | Round trip |
|---|---|---|
| Show, hide, disable or require based on other fields | `VisibleWhen`, `DisabledWhen`, `RequiredWhen` | none |
| Show based on operation (create, edit, view) | `form.OnOperation`, or `VisibleOn(schema.Edit)` | none |
| Show based on permission or record data | `VisibleUsing` / `DisabledUsing` (server, at render) | none at interaction time |
| Options depending on another field | `OptionsFrom` + `DependsOn` | one, on change |
| Searchable options (large tables) | `Searchable()`, which calls `GET /{panel}/-/options` (ADR-006) | one per debounced keystroke |
| Write another field (slug from title) | `Live()` + `AfterStateUpdated` | one |
| Computed preview (a total) | `Live()` + `entry.Text("total").StateFrom(...)` + `DependsOn` | one |
| Repeater add, remove and reorder | client only; item templates ship in the tree | none |

## Consequences

- **Latency.** The common cases (visibility and required-ness) feel instant. Server work happens only where a developer asked for it with `Live()` or `DependsOn`, so every round trip is visible in the definition.
- **Expressiveness.** Nothing is lost compared with Filament: anything that is not a state predicate can use `Live()`.
- **Developer experience.** Two vocabularies, `...When` (browser) and `...Using` (server), with a naming rule that makes the difference obvious. `make:tungsten-resource` and the docs show both.
- **Cost.** Condition semantics are implemented twice, in Go and TypeScript. Shared fixtures (`cond/testdata/*.json`, consumed by both test suites) contain drift.
- **Cost.** The eval endpoint rebuilds the full schema per request. For very large forms this is CPU work proportional to the schema size, which is acceptable at admin traffic levels. Milestone 2 measures it.
- **Security.** The eval endpoint is a read path that runs developer callbacks with user-supplied state. It needs the same authorization as rendering the page, must never persist anything, and must rate-limit per user (`middleware.ThrottlePerMinute`; https://laravel.com/go/docs/rate-limiting#throttling-routes).

## Rejected

- **A alone:** visible lag on the most common interactions, and keystroke-driven server load. Filament can afford it because Livewire is already a stateful round trip; under Inertia it would be a bolted-on second protocol for every field.
- **B alone:** no dependent options and no derived values. Developers would fall back to custom React for very common admin needs, which contradicts fixed decision 4.
- **Compiling Go closures to JavaScript (for example with a restricted subset or WASM):** a toolchain cost out of all proportion, and it would still not reach the database.

## Milestone 2 result (2026-12-03)

Built as decided, with these details:

- **Endpoints.** `POST /-/eval` and `POST /-/validate-step` share one throttle bucket (600 a minute per user) and check the signed page reference and the page's authorization (create, or find plus update) before running anything. A forged reference gets a `403`.
- **What eval does.** It runs the changed field's `AfterStateUpdated`, if the field is active, and applies its writes to the state. It then re-renders every component whose `DependsOn` names the changed path or a written path. The answer is `{set, patch}`. Patches replace nodes by ID. A hidden component that depends on other fields renders as a `placeholder` node, so a patch can replace it later.
- **Repeater items.** Items share one template, so node IDs inside them are template IDs, such as `form.links.*.icon`. A patch for a node inside an item carries the item's concrete path in `scope` and replaces the node in that item only. The form's `patches` prop carries the same kind of per-item renders for the items the form opens with, so a dependent select in each item starts with its own options.
- **Triggers.** `Live()` sends on change, `Live(form.OnBlur())` once per blur when the value changed, and `Live(form.Debounce(d))` after a pause. A field that another component depends on becomes live on change. The browser drops stale answers, and does not overwrite a field the user edited after the request was sent.
- **Known limits.** Item patches are keyed by item position; the repeater renumbers them when items move, are cloned or are deleted. An item added in the browser shows the template's render until one of its dependencies changes. A field made live only because another component depends on it sends one request per change, which is a lot while typing in a text input. Such a field can set `Live(form.OnBlur())` itself.

## Milestone 4 note (2026-12-03)

A form inside an action modal sends `mounted: ActionCall` with its eval and step requests, and the schema ID from its mount (`action` or `form`). The server re-resolves and re-authorizes the action stack before evaluating (ADR-007, "Milestone 4 result").
