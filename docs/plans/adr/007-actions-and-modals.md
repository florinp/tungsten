# ADR-007: Actions and modals

- **Status:** Accepted (planning)
- **Related:** ADR-001, ADR-002, ADR-004, ADR-008, `subsystems/actions.md`, `subsystems/notifications.md`

## Context

In Filament, an action is a button that may open a modal (a confirmation, a form or a wizard), validate input, run server code, and then notify the user and redirect. Actions nest: an action's modal can trigger another action, and `replaceMountedAction` chains one action into the next. Bulk actions run on the selected records. Import and export run as queued job batches. Filament keeps the stack of mounted actions in Livewire state and **re-resolves each action by name on every request**, re-checking authorization for the whole stack (research/filament.md §8 and "Lifecycles worth copying" 3).

Under Inertia there is no server-held component state, so this ADR settles four things:

1. Where modal state lives.
2. How an action is addressed.
3. How nesting works with shadcn `Dialog`, `AlertDialog` and `Sheet`.
4. How bulk actions, import and export run.

## Options for where modal state lives

### A. In client state only, with an action stack in `@tungsten-admin/core` (chosen)

Opening a modal is a client-side state change. Submitting is an Inertia visit to one action endpoint.

- **Latency:** instant open for static modals.
- **Persistence:** the state survives Inertia partial reloads, because the shell stays mounted (ADR-003).
- **Cost:** the modal is not in the URL unless we put it there.

### B. In the URL (`?action=publish&record=12`) as an Inertia visit

Every open is a GET visit that renders the page with the modal mounted.

- **For:** deep links and back-button closing for free.
- **Against:** every open is a round trip, nested modals produce long URLs, and the history fills with modal states.

### C. A third-party Inertia modal router (inertiaui/modal)

It fetches a route as an Inertia page into a modal. It is built and tested for PHP Laravel, so support for a Go backend is uncertain (research/inertia-client.md §6). It is also a dependency that sits outside shadcn.

## Decision

**Option A**, plus opt-in deep links: `?action=<id>&record=<key>` *opens* a modal on page load. Following Filament, a deep link never auto-executes an action. URL state is written with `history.replaceState`, not as an Inertia visit, so it adds no round trip.

### Action addressing

Every action has a stable ID (ADR-001) that encodes where it is declared:

| Declared on | ID pattern | Example |
|---|---|---|
| Page header | `page.<name>` | `page.export` |
| Table header | `table.<tableId>.header.<name>` | `table.main.header.create` |
| Table row | `table.<tableId>.record.<name>` | `table.main.record.delete` |
| Table bulk | `table.<tableId>.bulk.<name>` | `table.main.bulk.delete` |
| Schema component | `schema.<schemaId>.<componentId>.<name>` | `schema.form.title.generate` |
| Nested in another action's modal | `<parentId>/<name>` | `table.main.record.edit/preview` |

The client sends the ID together with the page `signature` (ADR-001) and any record key or keys. The server rebuilds the page definition, finds the action by ID, and re-authorizes. Nothing about the action's identity or authority is trusted from the client except the IDs, and the server resolves those against its own definitions.

### Lifecycle

```
trigger ─▶ mount ─▶ (modal: confirm | form | wizard) ─▶ submit ─▶ server run ─▶ notify / redirect ─▶ unmount
```

1. **Trigger.** A click in the browser. If the action is a URL action (`.URL(...)`), the client navigates and the lifecycle ends.
2. **Mount** (client, with an optional server call).
   - If the node already carries everything the modal needs (a static confirmation, or a form whose initial state is in the node), the client pushes `{id, recordKey(s), data: initialState}` onto the action stack and opens the modal at once.
   - If the action needs server-side filling (an edit modal that fills from the record, or `FillUsing(...)`), the client calls `POST /{panel}/-/actions/mount` through `http` with `{signature, actionId, recordKey(s), parentStack}`.
   - The server authorizes the stack, runs `BeforeFill`, `Fill` and `AfterFill`, and returns `{form: wire.Node[], data: schema.State}`. A skeleton shows inside the already-open modal while this request runs.
   - An action with no modal skips straight to step 4.
3. **Modal.** It renders the action's schema (ADR-004 form runtime, error bag `action:<id>`).
   - `Live` fields call `/-/eval` with `schema: "action:<id>"` (ADR-002).
   - Wizard steps validate each step through `/-/actions/validate-step` (a JSON 422 or 204) before moving on.
   - The modal footer holds Submit, Cancel and any extra footer actions, which are themselves actions that push onto the stack.
4. **Submit.** The client makes an **Inertia visit**:

   ```
   router.post('/{panel}/-/actions/run', { signature, stack, actionId, recordKey(s), data }, {
     errorBag: 'action:<id>', preserveScroll: true, preserveState: true, only: ['data', 'tungsten.badges', 'page'] })
   ```

   Using an Inertia visit means that validation errors, flash notifications, redirects and the refreshed table data all arrive through the normal Inertia channel.
5. **Server run.** These steps happen in order:
   1. Verify the signature.
   2. Rebuild the page.
   3. Resolve every entry of the stack.
   4. Re-check visible, disabled and authorized for each entry.
   5. Rate-limit (when `RateLimit(n)` is declared; https://laravel.com/go/docs/rate-limiting).
   6. Open `db.Transaction`.
   7. Run `BeforeValidate`, validate (ADR-008), and run `AfterValidate`.
   8. Run `Before`, then `Handle(c, record)`, then `After`.
   9. Commit.
   10. Act on the control flow:
       - Success: the default or custom success notification is flashed through `inertia.Flash`, then the response redirects back with 303, or to `c.Redirect(url)`.
       - `c.Halt()`: the server rolls back unless `Halt(action.Commit)`, keeps the modal open, and returns the errors or notification.
       - `c.Cancel()`: the server rolls back and closes the modal.
       - A returned `error`: the server rolls back, flashes the failure notification, and reports 5xx-class errors.
       - A validation error: redirect back with the errors in bag `action:<id>`, and the modal stays open.
6. **Unmount.** The client pops the stack on success: an `onSuccess` visit callback with no errors in the bag. `c.CancelParents()` pops the parents too, and `c.Replace(nextActionId, args)` swaps the current entry for the next one, which is Filament's chaining.

### Nested modals with shadcn

- The stack renders as a list of modal layers. Each layer is a shadcn `Dialog` (default), `AlertDialog` (pure confirmations), or `Sheet` (`.SlideOver()`). Layer `n+1` renders inside layer `n`'s portal tree, so focus trapping and Escape handling stay correct per layer. Both Radix and Base UI support nested dialogs; the per-base variants check this in CI (ADR-003).
- Only the top layer is interactive. Lower layers stay mounted with their form state intact, so a child action can read its parent's data: the server receives the whole stack, and `c.Parent.Data` exposes it.
- Escape or the close button pops one layer. Closing a layer that has unsaved input asks for confirmation when `ConfirmClose()` is set.
- Modal configuration in Go:
  - `.Modal(action.Width(action.Large))`
  - `.SlideOver()`
  - `.ModalHeading(...)`, `.ModalDescription(...)`
  - `.ModalSubmitLabel(...)`
  - `.ModalFooterActions(...)`
  - `.RequiresConfirmation()`, which renders as an `AlertDialog` with a destructive-styled confirm button when the action's colour is danger

### Bulk actions

- Selection lives in the client (`useTableSelection` in core). It holds either an explicit set of keys or "all matching the current query", minus exceptions.
- **Explicit keys:** the server loads the records through the resource's scoped `Source` (`Find` for each key, or one `WhereIn` query) and drops keys outside the scope, so a tampered key list cannot reach other tenants' rows.
- **All matching:** the server rebuilds `data.Query` from the posted query string and runs the action over it. It processes `Source.List` in chunks of 500 when `Chunked()` is set, and otherwise refuses more than 10,000 records with a validation error that suggests the queued variant.
- **Authorization.** `Can(c, resource.DeleteAny, nil)` is checked once by default. `.AuthorizeEach()` checks every record with `Can(c, resource.Delete, &rec)` and skips denied records, then reports "3 of 50 skipped" in the notification. Filament has the same split (research/filament.md, "Lifecycles worth copying" 4).
- **Queued bulk actions:** `.Queued()` dispatches a job batch (https://laravel.com/go/docs/queues#job-batches) and returns at once with a "Started" notification. Completion arrives as a database notification (`subsystems/notifications.md`).

### Import and export: queued jobs, yes

- **Export:** `action.Export[T](exporter)`.
  1. A modal chooses columns and the format: CSV in v1, XLSX later.
  2. The server creates an `tungsten_exports` row (owner user, query, columns, total) and dispatches a `queue.NewBatch` of chunk jobs. Each job writes a part file to the configured disk.
  3. A `Then` callback concatenates the parts and sends a database notification with a temporary download URL (`storage.TemporaryURL`; https://laravel.com/go/docs/filesystem#temporary-urls).
  4. A `Finally` callback cleans up the parts.
  5. Progress is shown with `queue.FindBatch(...).Progress()`, either polled or as a live prop (https://laravel.com/go/docs/queues#inspecting-batches).
- **Import:** `action.Import[T](importer)`.
  1. The file goes through the staged upload endpoint (`subsystems/forms.md`, file upload).
  2. The user maps columns in the modal.
  3. The server creates an `tungsten_imports` row and dispatches chunk jobs. Each row is validated with the importer's schema rules (ADR-008), then filled and saved through `Source.Create` or `Update`.
  4. Failed rows are written to a failed-rows CSV.
  5. A completion notification reports the counts and links the failed rows.
- Both need the queue worker. In tests the queue is `sync` (laravel/go:tests/tests.go), so the same code runs inline.
- Both need tables the package ships as migrations (`app.Migrations`; https://laravel.com/go/docs/packages#migrations). They are planned for after v1 (`00-vision-and-scope.md`), but the action lifecycle already supports them.

### Go API sketch

```go
t.Action("publish").
	Label("Publish").
	Icon(icon.Send).
	Color(theme.Success).
	VisibleUsing(func(p models.Post) bool { return p.Status != "published" }).
	Schema(
		form.DateTimePicker("published_at").Default(time.Now).Required(),
	).
	Authorize(func(c action.Context, p *models.Post) error {
		return auth.Authorize(c, policies.PublishPost(p))
	}).
	Handle(func(c action.Context, p *models.Post) error {
		at, _ := c.Data.Time("published_at") // required by the schema, so present after validation
		return model.Update(c, p, db.Values{"status": "published", "published_at": at})
	}).
	SuccessNotification(notify.Success("Post published"))
```

## Consequences

- Opening a static modal costs no round trip. Submission reuses Inertia's validation, flash and redirect behaviour, so there is one error channel.
- Stateless action resolution means no server memory per open modal, and authorization is re-checked on every submit.
- **Cost:** two endpoints (`mount` as JSON, `run` as an Inertia visit), plus `validate-step` for wizards.
- **Cost:** stable action IDs are part of the protocol. Renaming an action breaks open tabs; they get a "this page changed; reload" notification.
- **Cost:** deep links are opt-in per action (`.DeepLinkable()`), because a URL that names an action and a record leaks intent into browser history and logs.

## Milestone 3 result (2026-12-03)

`ActionRun` gained `selection` (`{keys}` or `{all, except, query}`), and `ActionProps` gained `deselectAfter`. Header and bulk actions use the M1 run path and confirmation dialog, with no mount step and no modal form. The bulk limit is `panel.BulkLimit(n)` (default 10,000). The details are in `subsystems/actions.md`.


## Milestone 4 result (2026-12-03)

The whole lifecycle runs on two endpoints: `POST /-/actions/mount` (JSON) and `POST /-/actions/run` (an Inertia visit). Changes from the plan above:

- **Every modal form mounts.** An action with a schema, footer actions or `ViewOnly()` carries `modal` in its props, and the browser always asks the mount endpoint for its form. There is no static path. Confirmations (`RequiresConfirmation()` with no form) and actions with neither run without a mount. `MountResult` is `{schema, operation, form, data, patches, footer}`.
- **The call.** Mount, run, eval and validate-step all send an `ActionCall`: `{action, recordKey, selection, stack}`. `stack` lists the open parents, bottom first, each with its form state. The server checks that the stack IDs form a prefix chain of the action's ID (`table.main.record.edit` → `table.main.record.edit/preview`), then re-resolves and re-authorizes every frame on every request. A hidden, disabled or unauthorized frame answers 403, including when it is a parent.
- **Parent data.** Each parent's posted state is dehydrated through its schema, not validated, and handed to the child as `c.Parent.Data`. The child sees only fields the parent's schema declares.
- **Eval and steps.** `/-/eval` and `/-/validate-step` take `mounted: ActionCall` instead of `schema: "action:<id>"`. The modal's schema ID is `action` for custom actions and `form` for built-ins that reuse the resource form. There is no `/-/actions/validate-step`; the M2 endpoint serves both.
- **Schema-component actions** have the ID `<layoutId>.<name>`, such as `form.actions.1.retitle`. There is no `schema.` prefix. Only `*action.Action` may be placed in a schema. The server finds it by walking the form with the record's saved state (or the defaults on create), so an action shown only for unsaved input is not reachable. Reading or setting the page form's state from such an action is deferred.
- **Order on run.** Verify the signature, resolve the stack, authorize, rate-limit, validate into bag `action:<id>`, then open the transaction and call `Handle`. Validation runs before the transaction, because it only reads.
- **Outcome.** The run flashes `tungsten.action: {action, status, cancelParents}` with status `success`, `halted`, `cancelled` or `failed`. The browser closes the modal on `success` and `cancelled`, closes every modal on `cancelParents`, and keeps it open on `halted` and `failed`. `Halt()` rolls back unless `Halt(action.Commit)`. A handler error with a status below 500 (such as `auth.Deny`) answers that status. Any other error is reported, rolls back, and flashes the failure notification (default: danger, "The action failed").
- **Rate limiting.** `RateLimit(perMinute)` keys on panel, user and action ID. Over the limit, the run flashes `failed` with a danger "Too many attempts" notification instead of answering 429, so the modal stays open with its input.
- **Not built:** `Replace`, action arguments, "create another", and the `BeforeFill`, `AfterFill`, `Before` and `After` hooks (`FillUsing` and `Handle` cover the blog).

**U11 (nested dialogs in Base UI): holds.** Each layer renders the next one inside its popup's React tree. Base UI then marks the parent `data-nested-dialog-open` and the child `data-nested`, and Escape closes only the top layer. This was checked in the browser with a Preview dialog inside the post Edit sheet, and an `AlertDialog` (ConfirmClose) inside the same sheet. A nested layer renders outside the parent's `<form>`, so a React submit event from the child cannot reach the parent form. The radix variant uses the same files (no base-specific API), but it was not opened in a browser. React Aria was not tested, since no React Aria base exists yet.

## Milestone 7 result (2026-12-03)

- **`ViewAction`** links to the view page when the resource has one. Otherwise it opens a view-only modal that shows the infolist; a resource without an infolist falls back to the disabled form. The modal's mount returns the infolist nodes with `data: {}`. The action's `PageEnv` gained `Infolist()` and `HasViewPage()`, and `Env` gained `ViewURL(rec)`.
- **Actions in infolists** (`layout.Actions(...)` inside `Infolist`) are schema-component actions on the view page. They are resolved by walking the infolist against the record, as form actions are against the form.
- **Read-only relation managers.** On a view page a relation manager's table keeps only its view-only row actions. Header and bulk actions are dropped. The action route re-resolves actions from that read-only table, so actions the page doesn't show can't be run from it.
- **Widgets have no actions yet.** A table widget with actions fails the startup check. Widget actions are later.

## Milestone 9 result (2026-12-04): queued actions

- **One runs table.** Exports, imports and queued bulk actions share `tungsten_runs` (kind, user, panel, resource slug, action node ID, locale, a JSON payload, counters, result file, status), instead of `tungsten_exports` and `tungsten_imports`. Two job types serve all three: `tungsten.runs.part` and the batch callback `tungsten.runs.done` (`Then`, `Catch`, `Finally`). Parts run once (`Tries: 1`), since a retry would count and import rows twice.
- **Builders.** `t.ExportAction(cols...)`, `t.ExportBulkAction(cols...)` and `t.ImportAction(cols...)` on the table, and `BulkAction(...).Queued()`. `Chunked(n)` sets the chunk size (1,000 for exports, 500 for imports and bulk). They belong in a table's header or bulk actions; page headers and relation managers refuse them at startup, and a queued bulk action needs the model source.
- **Run.** The run request authorizes and validates like any other run, records the run, dispatches the batch and flashes an info "Started" notification with outcome `success`. An export header action carries `tableQuery: true`; the browser sends the table's query, sort included, as an "all matching" selection, which the server parses with the table's allowlist.
- **Jobs.** Each job loads the run, finds its panel and resource, loads the user by key, checks the access gate, signs the user in on the context with the run's locale, finds the action on the list table again and checks `ViewAny` and the action's `Allowed`. Exports page with `Simple` offset pages over the stored query (custom sources work); each page is a part file, joined by streaming when the batch finishes. Imports read byte-offset chunks of the uploaded file, which the run request claims from the upload stage; each row is validated with the form's create rules, including unique checks, and saved through the create pipeline, and failures go to part files of failed rows. Queued bulk actions run one keyset chunk per job in key order, each adding the next to the batch, in a transaction each, through `RunChunk`.
- **Downloads.** `GET /{panel}/-/exports/{run}/download` and `GET /{panel}/-/imports/{run}/failed-rows` answer only the user who started the run, in its panel; anyone else gets 404.
