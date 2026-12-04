# ADR-004: Forms on the client

- **Status:** Accepted (planning)
- **Related:** ADR-001, ADR-002, ADR-007 (actions use the same form runtime), ADR-008 (validation)

## Context

Three libraries overlap here:

- **Inertia's form helpers.** `useForm`, `<Form>` and `useFormContext` handle state, errors, `processing`, `progress`, `isDirty`, `transform`, dot-path keys and Precognition. Server errors arrive as the always-present `errors` prop with flat dotted keys such as `items.0.name`, one string per field, or a list with `AllErrors` (research/inertia-client.md §3; https://laravel.com/go/docs/inertia#validation-errors).
- **shadcn's form guidance.** It builds on the `Field` family (`Field`, `FieldLabel`, `FieldDescription`, `FieldError`, `data-invalid`, `aria-invalid`) and documents React Hook Form, TanStack Form and Formisch. It has no Inertia guidance (research/shadcn.md §6).
- **Our own needs:**
  - nested state with repeaters and builders, including add, remove and reorder
  - per-field dirty and "edited since" tracking for the eval race handling in ADR-002
  - conditions evaluated against live state
  - forms of 50+ fields without re-rendering everything on each keystroke
  - one runtime shared by page forms and action modal forms

This ADR decides who owns field state, submission, dirty tracking and error display, and how server errors reach each shadcn field.

## Options

### A. Inertia `useForm` owns everything

- **For:** first-party, with errors, `processing` and `progress` built in, nested dot-path keys, and no extra dependency.
- **Against:**
  - `data` is one React state object, so every keystroke re-renders every subscriber. Field components cannot subscribe to one path.
  - There is no field-array API for repeaters (stable item IDs, move, insert).
  - There is no per-field dirty or touched state; `isDirty` is form-wide.
  - Its Precognition support needs server support that Laravel for Go lacks (research/laravel-go.md Part B §6, "Precognition").

### B. React Hook Form owns field state, dirty tracking and error display; Inertia's router owns submission (chosen)

- **For:**
  - Fields are uncontrolled or individually subscribed, so re-renders stay per field.
  - `useFieldArray` gives repeaters stable keys plus move, insert and remove.
  - It tracks per-field `dirtyFields` and `touchedFields`.
  - `setError` maps server errors by path.
  - It is the first library shadcn's forms guide documents, so developers know the pattern.
- **Against:** a second dependency, and two error sources to reconcile: client rules and server errors.

### C. TanStack Form

- **For:** fine-grained subscriptions and good array support.
- **Against:** its main advantage is static typing of the form shape, which our forms do not have, because the shape comes from the server at runtime. It is also less familiar to Laravel developers than React Hook Form.

### D. A store of our own (zustand-style, keyed by path)

- **For:** total control.
- **Against:** it re-implements React Hook Form's subscriptions, arrays, dirty tracking and error state, and that is exactly the code we would then maintain.

## Decision

**Option B.** The `@tungsten-admin/core` package provides `useSchemaForm(schemaRef)`, a thin layer on React Hook Form. Each concern has one owner:

| Concern | Owner | How |
|---|---|---|
| Field state | React Hook Form | `defaultValues` = `data.record` (ADR-001); repeaters use `useFieldArray` with `keyName: '__key'`. |
| Condition evaluation | core | `useWatch` on only the paths a node's conditions reference; `evaluate()` from ADR-002. |
| Server re-evaluation | core | `onChange` on `Live` fields calls `/-/eval` through Inertia `http`. `set` results go through `setValue(path, v, { shouldDirty: true })`, skipping paths edited since the request. |
| Dirty tracking | React Hook Form | `formState.dirtyFields`; the unsaved-changes guard hooks `router.on('before')` and opens a shadcn `AlertDialog`. |
| Submission | Inertia router | `router.visit(url, { method, data: dehydrate(values), preserveScroll: true, preserveState: true, errorBag?, onError, onSuccess, onFinish })`. Files make Inertia switch to `multipart/form-data` automatically (research/inertia-client.md §3). `processing` and `progress` come from router events and are exposed by `useSchemaForm`. |
| Server validation | Laravel for Go | `r.Validate`-style flow (ADR-008): on failure, a redirect back plus the `errors` prop. |
| Error display | React Hook Form + shadcn `Field` | An effect copies `page.props.errors` (or `errors.<bag>` for action modals) into `setError(path, { type: 'server', message })` and clears paths that no longer have errors. Each field renders `<Field data-invalid={!!error}>…<FieldError>{error?.message}</FieldError></Field>` and sets `aria-invalid` on the control. |
| Client-side rules (optional) | React Hook Form `rules` | Generated from the Go rules that have exact client equivalents: `required`, `minLength`, `maxLength`, `min`, `max`, `pattern` (ADR-008). They only give early feedback; the server always validates. Off by default; enable with `panel.ClientValidation(true)`. |

### How server errors reach each shadcn field

1. The Go handler returns a validation error. Laravel for Go redirects back, flashes the errors, and the next Inertia response carries `errors: {"title": "…", "items.0.name": "…"}`. With an error bag the shape is `errors: {"action:table.main.record.publish": {...}}` (src: inertia/inertia.go `validationErrors`).
2. `useSchemaForm` reads `usePage().props.errors`, selects the bag the form submitted with, and calls `setError` for each key. Keys are already React Hook Form paths, because both use dots and numeric indexes (ADR-001).
3. A repeater item ID does not change the path. The server receives items in their array order and reports `items.<index>.<field>`, so the index the client sent is the index that comes back.
4. Errors on paths that no field renders (hidden fields, or a server-side `web.Invalid` on a non-field key) show in a form-level `Alert` at the top of the form, so nothing is silently swallowed.
5. A field component reads its own error with `useFieldState(path)` from core, which wraps `useController`/`getFieldState`. That keeps the shadcn field files in the registry tiny and identical in shape.

### Field component contract (registry side)

Every field UI component receives the same props, mirroring Filament v5's JS-renderer contract (research/filament.md, "Livewire-coupled mechanisms", the last bullet):

```ts
// @tungsten-admin/core
export interface FieldProps<P = unknown, V = unknown> {
    node: WireNode<P>;              // the full node: props, path, conditions
    path: string;                   // resolved path, e.g. "items.2.name"
    value: V;
    onChange(value: V): void;       // registers dirtiness and triggers Live eval when configured
    onBlur(): void;
    id: string;                     // for <label htmlFor>
    disabled: boolean;              // evaluated condition OR server flag OR view operation
    readOnly: boolean;
    required: boolean;
    invalid: boolean;
    error?: string;
    describedBy?: string;           // aria-describedby id for help text and errors
}
```

A custom field registered by key (ADR-003) receives the same props, so a developer's React field behaves exactly like a built-in one: dirty tracking, errors, conditions and `Live` all work without extra code.

### Error-bag rule

Page forms (create and edit) use the default bag. Action modal forms use the bag `action:<action-id>` (ADR-007), so that an action modal's errors do not light up fields of the page form underneath it. This needs the `X-Inertia-Error-Bag` header, which Inertia sets from the `errorBag` visit option, and the server's bag nesting (research/inertia-client.md §3).

### `AllErrors`

The app owns `inertia.Middleware`, including `AllErrors` (https://laravel.com/go/docs/inertia#the-inertia-middleware). `useSchemaForm` accepts both shapes: it takes the first element when the value is an array, and passes the whole list to `FieldError`'s `errors` prop when the field wants it. The framework therefore works whichever setting the app chose.

## Consequences

- Large forms stay fast. Repeaters get correct keys. The unsaved-changes guard and eval race handling have the per-field data they need.
- The registry's field files are about 30 to 60 lines each: shadcn markup plus `FieldProps`.
- **Cost:** a dependency on `react-hook-form`, declared as a peer of `@tungsten-admin/core` so the host has one copy.
- **Cost:** two state systems on an action page (React Hook Form inside modals, Inertia for page props). The boundary is explicit: React Hook Form never reads page props except through `useSchemaForm`.
- **Not used:** Inertia's `<Form>` and `useForm`. Developers can still use them on their own custom Inertia pages (ADR-011).
- **Not used:** Precognition, until Laravel for Go supports it. The eval endpoint (ADR-002) can return `errors` for `Live` fields if a developer opts into `LiveValidation()`, which covers the main use.

## Review fix (2026-12-04): unguarded auth forms

The unsaved-changes guard (`useUnsavedChanges`) fired on auth forms: an email typed on the login page, or a code on the MFA challenge, made "Forgot your password?" or "Use a recovery code" ask first. `wire.FormProps.Unguarded` now turns the guard off; the panel sets it on every auth form except the user's and the team's profile, which are edited like records (`TestSignInFormsDontGuardUnsavedChanges`). The registry `form` item passes `isDirty && !props.unguarded` to the hook.
