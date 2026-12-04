# ADR-008: Validation

- **Status:** Accepted. The M1 spike ruled out Option A; Option B (the map-wrapper) is implemented. See "Spike result".
- **Related:** ADR-002 (hidden fields are skipped), ADR-004 (error display), ADR-006 (applying state), ADR-012 (messages)

## Context

Field rules are declared on the Go builders, for example `form.TextInput("title").Required().MaxLength(255)`. They have to become Laravel for Go validation, and the errors have to reach the React forms in a defined shape.

What Laravel for Go provides (research/laravel-go.md Part B §6; src: validation/*.go):

- **Rule sets are keyed by Go field pointers of a struct.** You write `validation.For(&form, rule.Field(&form.Title, rule.Required, rule.Max(255)))`. `validation.Rules` has no exported constructor, and `Validator.Validate` panics unless `Input.Target` is a pointer to a struct. Laravel for Go has no notion of runtime rule maps (https://laravel.com/go/docs/validation#defining-the-input).
- **But two seams are open:**
  1. `validation.FieldRules` is an interface: `FieldSpec() (ptr any, rules []Rule, label, invalid string)`. `For` resolves `ptr` by address and type against the target's fields, which it indexes by walking the struct with `reflect` (src: validation/for.go `For`, `indexFields`, `fieldKey{addr, typ}`).
  2. `validation.Rule` is an interface (`Validate(ctx, Field) error`), and `rule.*` values implement it.
- `validation.Validator{Rules}.Validate(ctx, validation.Input{Target, Data, Files})` validates bound data against a target. `Data` drives presence checks, so `Required` sees keys that are missing from the input (src: validation/validation.go `Input`).
- A probe confirmed that a map-wrapper workaround (a `Data map[string]any` field plus a dispatching rule under `rule.Each`) works, with limits: errors carry a `data.` prefix, only keys that were sent are checked, there is one message per field, and pointer-based cross-field rules are unavailable (research/laravel-go.md Part B §6, "Workaround").
- **Rules available:**
  - presence: `Required`, `Filled`, `Present`, `Prohibited`
  - text: `Min`, `Max`, `In`, `Email`, `URL`, `Regex`, …
  - numbers and dates: `Between`, `After`, `Before`, …
  - files: `File`, `Image`, `Mimes`, size in KB
  - database: `model.Unique[T]().Ignore(rec)`, `model.Exists[T]()`
  - conditional: `rule.When(cond, ...)`
  - lists: `rule.Each`

  (https://laravel.com/go/docs/validation#rules)
- **Error delivery** is stable and public. Build `validation.Errors` with `Add(path, msg)` and return `web.InvalidErrors(errs)`, or return `&web.InputError{Fields, Bag}`. A browser or Inertia request is then redirected back with the errors flashed, and JSON requests get a 422 (https://laravel.com/go/docs/validation#adding-errors-after-validation, #validation-responses).
- Messages are English only, from an unexported table (research/laravel-go.md Part B §11).

## Options

### A. A synthesized struct target per schema, run through the framework's own validator (chosen)

1. From the schema, build a struct type with `reflect.StructOf`. The type has one field per data-bearing component, with a `json` tag equal to the state key, and nests per repeater, builder and layout-with-relationship. The type is cached by schema shape.
2. Allocate a value of that type with `reflect.New` and decode the submitted state into it with `encoding/json`. Decode errors become per-path `Invalid` entries.
3. Build a `validation.FieldRules` for each field with our own implementation. Its `FieldSpec()` returns `ptr = fieldValue.Addr().Interface()` and the field's translated `[]validation.Rule`.
4. Run `validation.Validator{Rules: validation.For(target, specs...)}.Validate(ctx, validation.Input{Target: target, Data: state, Files: files})`.

- **For:** full use of the framework's engine:
  - presence semantics against `Data`
  - `rule.Each` for repeaters, and nested struct paths that produce `items.0.name` keys natively
  - pointer cross-field rules (`Same`, `GT`, `After` against another field's pointer)
  - file rules against `Files`
  - database rules
  - default messages and labels, and error ordering

  Error keys equal state paths with no prefix.
- **Against:**
  - It depends on `For` accepting a third-party `FieldRules` and on `indexFields` handling `StructOf` types. Both are plausible from the source (they use `reflect` and the `FieldRules` interface) but UNVERIFIED, so this is the M1 spike.
  - Reflection is needed, and is justified in ADR-005.

### B. The map-wrapper dispatcher (the probed workaround)

- **For:** already shown to work against v0.1.1.
- **Against:** a `data.` prefix to strip, `Required` on unsent keys handled separately, one message per field, and no pointer cross-field rules.

### C. Our own rule engine, using Laravel for Go only for error delivery

- **For:** no dependency on validation internals.
- **Against:**
  - It re-implements about 80 rules and their messages, because the message renderer is unexported.
  - It would diverge from the behaviour developers know from Laravel for Go.
  - Database rules would have to be duplicated.

### D. Generated form structs (`go generate` per resource)

- **For:** plain, idiomatic validation code.
- **Against:**
  - The schema is built at runtime and can depend on the request (ADR-005), so generated structs can't represent conditional fields.
  - It adds a code-generation step to every resource change.

## Decision

**Option A**, with **Option B as the documented fallback** if the M1 spike fails. Both sit behind one internal interface, so the fallback changes nothing outside the `validate` package:

```go
// internal/validate
type Validator interface {
	Validate(c schema.Context, s *schema.Schema, state schema.State, files map[string][]validation.File) (validation.Errors, error)
}
```

### Mapping field rules to Laravel for Go rules

| Go builder method | Laravel for Go rule | Client hint (ADR-004) |
|---|---|---|
| `Required()` | `rule.Required` | `required` |
| `RequiredWhen(c)` | `rule.When(cond.Eval(c, state), rule.Required)` | evaluated in the browser |
| `MinLength(n)` / `MaxLength(n)` | `rule.Min(n)` / `rule.Max(n)` on strings | `minLength` / `maxLength` |
| `Numeric()`, `Integer()`, `MinValue(x)`, `MaxValue(x)` | `rule.Numeric`, `rule.Integer`, `rule.Min`, `rule.Max` | `min` / `max` |
| `Email()`, `URL()`, `Regex(re)` | `rule.Email`, `rule.URL`, `rule.Regex(re)` | `pattern` for `Regex` only |
| `In(values...)` / `Options(...)` on selects | `rule.In(optionKeys...)`, added automatically unless `AllowCustomValues()` | none |
| `Unique()` | `model.Unique[T](column).Ignore(record)` on edit (https://laravel.com/go/docs/validation#ignoring-a-row), scoped by tenant (ADR-010) | none |
| `Exists()` and relationship selects | `model.Exists[R]()` or `rule.Exists(table, key)`, scoped by the relation's query and tenant | none |
| `Confirmed()` | `rule.Confirmed` against the synthesized `<name>_confirmation` field | none |
| `After("start_at")` | `rule.After(&target.StartAt)`, a pointer resolved inside the synthesized struct | none |
| File upload `Image()`, `MaxSize(kb)`, `AcceptedTypes(...)` | `rule.Image`, `rule.Max(kb)`, `rule.Mimes(...)` | `accept` attribute |
| Repeater `MinItems(n)` / `MaxItems(n)` | `rule.Min(n)` / `rule.Max(n)` on the slice | none |
| `Rules(r ...validation.Rule)` | passed through verbatim; any Laravel for Go rule or custom rule works | none |

`Required()` also marks the field required in the wire node, which shows the asterisk and sets `aria-required`.

### Which fields are validated

The server evaluates every field's visibility (`VisibleWhen` with the submitted state, and `VisibleUsing` with the request) before validation, with the same semantics as the browser (ADR-002). **Hidden fields, disabled fields and fields marked `Dehydrated(false)` are dropped from both validation and the saved state.** That matches Filament's rule that hidden fields are skipped (research/filament.md, "Lifecycles worth copying" 1), and it stops a crafted request from writing a field the user cannot see.

### Labels and messages

- Each field's label, translated for the request locale (ADR-012), is passed as `label` in `FieldSpec`. Default messages therefore read "The Published at field is required.", not "The published_at field…".
- Per-field overrides: `.ValidationMessage("required", "…")` wraps the rule with `rule.Message(r, text)` (https://laravel.com/go/docs/validation#custom-messages-and-labels).
- For non-English locales, the framework ships message templates per rule name in its translation catalogue and wraps each built-in rule so that a failure's `Message` is the translated template. The engine still fills the `:attribute`, `:max`, … placeholders, because they come from `Failure.Replace` (src: validation/validation.go `Failure`).

### The error shape that reaches React

| Request | Transport | Shape |
|---|---|---|
| Page form submit (Inertia visit) | redirect back; the next page's `errors` prop | `{ "title": "The Title field is required.", "items.0.name": "…" }`. With the app's `AllErrors`, each value is `string[]`. |
| Action modal submit (Inertia visit with `errorBag`) | same, nested under the bag | `{ "action:table.main.record.publish": { "published_at": "…" } }` |
| `/-/eval`, `/-/actions/validate-step` (JSON) | `422` | `{ "message": "…", "errors": { "path": ["…"] } }`, the Laravel for Go JSON shape (https://laravel.com/go/docs/validation#validation-responses), which Inertia's `useHttp` parses (research/inertia-client.md §5, UNVERIFIED exact parser) |
| Errors on paths with no visible field | same transports | rendered in a form-level alert (ADR-004) |

TypeScript type, in `@tungsten-admin/core`:

```ts
export type FieldErrors = Record<string, string | string[]>;
export type PageErrors = FieldErrors & { [bag: `action:${string}`]: FieldErrors };
```

### Handler-side errors

Resource hooks and action handlers can return `form.Invalid("slug", "Already taken")` (a thin wrapper over `web.Invalid`), or a `validation.Errors` they built themselves. These flow through the same channel and land on the right field (https://laravel.com/go/docs/validation#adding-errors-after-validation).

## Consequences

- Developers get Laravel for Go's rules and messages unchanged, including custom rules and database rules, and every error key equals the state path React Hook Form uses.
- **Cost:** reliance on two internals-adjacent behaviours of `validation.For` (third-party `FieldRules` and `StructOf` targets). This is mitigated by the spike, a regression test that runs against each Laravel for Go release in CI, and the fallback behind an interface.
- **Cost:** a cached synthesized type per schema shape. Schemas with request-dependent field sets produce a few variants per resource, which is fine for an admin's traffic.
- **Cost:** translated messages require wrapping every built-in rule. That is mechanical code generated from one table.
- **Open:** whether Laravel for Go would accept upstream a public `validation.RulesFromPaths(map[string][]Rule)` constructor, which would remove the reflection. Logged in `91-risks-and-open-questions.md`.

## Spike result (Milestone 1, 2026-12-03): Option A is not possible; Option B is implemented

Checked against Laravel for Go v0.1.1.

- **Why A fails.** `validation.For[S any](target *S, rules ...FieldRules)` is generic over a compile-time type `S`. A `reflect.StructOf` type has no static name, so it cannot instantiate `For`. `validation.Rules` has no exported constructor, so the rules cannot be built any other way. `Validator.Validate` takes `Input.Target any`, but it panics unless the target is a pointer to a struct that `Rules` was built for. The question this ADR left open (whether `For` accepts third-party `FieldRules` over a `StructOf` target) never arises, because there is no way to call `For` with such a target.
- **What `internal/validate` does instead (Option B, hardened).**
  - The state goes into a static wrapper, `struct{ Data map[string]any `json:"data"` }`. One rule set is built with `validation.For(target, rule.Field(&target.Data, rule.Each(dispatch{…})))`.
  - `dispatch` is an implicit rule. For each key `rule.Each` visits, it looks up that field's declared rules and runs them. It skips non-implicit rules on empty values, as the engine does for a normal field.
  - **Presence.** Every declared path is pre-filled into `Data`, with nil when the client did not send it. `rule.Each` then visits missing fields, so `Required` fails on them. Keys that no field declares are ignored.
  - **Labels.** Each failure's `Replace` map gets `attribute`, `Attribute` and `ATTRIBUTE` set to the field's label. Messages read "The Title field is required.", not "The data.title field is required.".
  - **Paths and order.** The `data.` prefix is stripped, and errors are listed in field-declaration order. Keys equal the state paths React Hook Form uses.
- **What B still lacks, compared with A.**
  - Pointer cross-field rules (`Same`, `GT` against another field) cannot point at a map entry.
  - Each field reports only its first failure.
  - File rules are not wired yet (no file fields in M1).
  - Nested paths for repeaters will need `dispatch` to recurse; they are flat in M1.
- **Tests.** `internal/validate` has unit tests for missing and blank required fields, labels in parameterised messages, optional blank fields skipping their other rules, error order, and undeclared keys being ignored. A rule's non-validation error (such as a database error) is returned as an error, but no test covers that yet. The resource tests check the messages end to end, and the blog's feature tests check the "The Title field is required." message.
- **Upstream ask, now concrete.** A public constructor such as `validation.RulesFromPaths(map[string][]Rule)`, or a non-generic `For` over `reflect.Value`, would let us drop the wrapper and recover cross-field rules. The entry in `91-risks-and-open-questions.md` stands.

## Milestone 2 result (2026-12-03): the mapping as built

Option B now covers the v1 fields. Where the build differs from the table above:

- **Which values are checked.** `schema.Entries` walks the form with the submitted state and gives one entry per concrete path, so the item fields of a repeater are checked at paths such as `links.1.url`. Only active entries are validated: a field hidden by its conditions, or disabled, is neither validated nor saved. `RequiredWhen` is evaluated on the server against the submitted state, with the same `cond` code the browser mirrors.
- **Cross-field rules** (`internal/validate/cross.go`). `Confirmed()`, `After`, `AfterOrEqual`, `Before` and `BeforeOrEqual` read the other value from the state being validated, not through a pointer. They fail with the framework's rule names and messages, such as "The Ends at field must be a date after Starts at.". Paths resolve inside the repeater item, or from the root with a leading `/`.
- **Options.** Static options add `rule.In`. Options computed by `OptionsFrom` are checked by a rule that calls the callback again with the submitted state, so a city outside the chosen country fails.
- **Lists and maps.** `rule.Each` panics outside `validation.For`, so `TagsInput` and `KeyValue` use small rules of their own: a list of strings, and a map of strings to strings. Repeater `MinItems` and `MaxItems` are `rule.List` plus `rule.Min` and `rule.Max`.
- **Dates and colors.** Date pickers use `rule.DateTime`, `rule.Date` or `rule.DateFormat("15:04")` by mode. Color pickers use `rule.HexColor` or a regex for each format.
- **Unique.** `Unique()` adds `model.Unique[T](column).Ignore(record)` in the resource. It is refused inside repeater items by `Schema.Check`, since there is no column to check.
- **Wizard steps.** `POST /-/validate-step` validates the active entries inside one step and answers `204` or a JSON `422`. It needs the same authorization as the page.
- **Still open.** `Exists` and file rules arrive with relationships and uploads (M6). Each field still reports only its first failure.

## Milestone 10 result (2026-12-04): tenant constraints

- S18/U23: `model.Unique[T](column...)` and `model.Exists[T](column...)` both take `Where(column, value)` and `WhereGroup(func(*model.Builder[T]) *model.Builder[T])`. In a panel with tenancy, `Unique()` adds `WhereGroup` with the resource's tenant scope, so a name is unique within the tenant. No `tenancy.Unique` rule was needed.
- Relationship selects check their keys against the relationship's query, which is scoped by the related table's tenant column, so another tenant's key fails like a key that doesn't exist. Attach and associate check their keys the same way.
