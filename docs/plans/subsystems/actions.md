# Subsystem: Actions

An **action** is a button or link that may open a modal (confirmation, form or slide-over), validates input, runs Go code on the server, and then notifies the user and redirects. Actions appear in page headers, table rows, table headers, bulk toolbars, schema components (`layout.Actions`, section headers, field affixes), the user menu and modal footers. This document fixes the Go API, the built-in actions, and the client/server **stack protocol** decided in ADR-007.

**Status**

| Feature | Status | Reason |
|---|---|---|
| Page, header, row, bulk and schema-component actions | v1 | 00 |
| Confirmation, modal forms, slide-overs, nested stack | v1 | ADR-007 |
| Built-ins: Create, Edit, View, Delete, DeleteBulk, Attach, Detach, DetachBulk, Associate, Dissociate, DissociateBulk | v1 | 00 |
| Action groups (dropdown) | v1 | Needed for crowded rows |
| URL actions, opt-in deep links (`?action=`) | v1 | ADR-007 |
| `Halt`, `Cancel`, `CancelParents` | v1 | ADR-007 |
| `Replace` (chaining to another action) | later | 00 |
| Wizard modals (`layout.Wizard` in an action schema) and the `validate-step` endpoint | v1 (M4) | The M2 endpoint serves them |
| Queued bulk actions (`Queued()`) | later | Completion needs database notifications (ADR-014) |
| Import and export | later | ADR-007, ADR-014 |
| Replicate; ForceDelete/Restore | later | 00; soft deletes are not in the ORM (ADR-006 §6). ForceDelete and Restore exist as placeholders that fail the startup check |
| Keyboard shortcuts (`KeyBindings`) | later | Nice to have |
| `actionJs()` (client JS string) | dropped | Use a custom React component |
| Livewire event dispatch from actions | dropped | `c.Redirect`, notifications and Inertia reloads cover it |

## Responsibilities

- Builders for the three action kinds, plus groups and built-ins.
- Stable action IDs by placement (ADR-007 addressing table).
- Serializing actions to `action.*` nodes, with per-row visibility in table data (`tables.md`).
- The endpoints `POST /{panel}/-/actions/mount` (JSON) and `POST /{panel}/-/actions/run` (Inertia visit) (ADR-011).
- Server-side resolution of the whole stack, re-authorization, rate limiting, the transaction, validation, handler execution, notifications and redirects.
- Bulk selection semantics: explicit keys or all matching (ADR-007).

**Not responsible for:** modal form state (ADR-004, `forms.md`), or what a notification looks like (`notifications.md`).

## Go API sketch

```go
package action

// Any is implemented by *Action, *RecordAction[T], *BulkAction[T] and *Group.
type Any interface {
	Name() string
	toWire(b *buildContext) (wire.Node, bool) // unexported
}

type Context struct {
	context.Context
	Data      schema.State           // the modal form's state (validated)
	Arguments map[string]any         // static arguments from Arguments(...) or a deep link
	Parent    *Context               // the action below this one on the stack (nil at the bottom)
	Operation schema.Operation       // "edit/preview" style chain for nested modals
}

func (c Context) Notify(n notify.Notification)
func (c Context) Redirect(url string)
func (c Context) Halt(opts ...HaltOption) error  // keep the modal open; roll back unless action.Commit
func (c Context) Cancel() error                  // close the modal; roll back
func (c Context) CancelParents()                 // also close every parent modal on success
func (c Context) SelectedQuery() data.Query      // bulk "all matching" only

// ActionBase[S] holds the trigger and modal API shared by every kind (ADR-005 embedding).
type ActionBase[S any] struct { /* ... */ }

func (a *ActionBase[S]) Label(s string) S
func (a *ActionBase[S]) Icon(i icon.Name) S
func (a *ActionBase[S]) Color(c theme.Color) S          // theme.Primary (default), theme.Danger, ...
func (a *ActionBase[S]) Size(sz Size) S
func (a *ActionBase[S]) Outlined() S
func (a *ActionBase[S]) Link() S                        // render as a link-style button
func (a *ActionBase[S]) IconButton() S
func (a *ActionBase[S]) Tooltip(s string) S
func (a *ActionBase[S]) URL(url string) S               // pure link action: no request
func (a *ActionBase[S]) OpenInNewTab() S
func (a *ActionBase[S]) RequiresConfirmation() S        // AlertDialog; "Are you sure?" by default
func (a *ActionBase[S]) ModalHeading(s string) S
func (a *ActionBase[S]) ModalDescription(s string) S
func (a *ActionBase[S]) ModalSubmitLabel(s string) S
func (a *ActionBase[S]) ModalCancelLabel(s string) S
func (a *ActionBase[S]) Modal(opts ...ModalOption) S    // action.Width(action.Large), action.StickyFooter()
func (a *ActionBase[S]) SlideOver() S                   // shadcn Sheet
func (a *ActionBase[S]) ConfirmClose() S                // confirm before closing with unsaved input
func (a *ActionBase[S]) Schema(cs ...schema.Component) S // modal form; error bag "action:<id>" (ADR-004)
func (a *ActionBase[S]) ModalFooterActions(as ...Any) S
func (a *ActionBase[S]) Arguments(args map[string]any) S
func (a *ActionBase[S]) RateLimit(perMinute int) S
func (a *ActionBase[S]) DeepLinkable() S                // ?action=<id>&record=<key> opens it (never runs it)
func (a *ActionBase[S]) SuccessNotification(n notify.Notification) S
func (a *ActionBase[S]) FailureNotification(n notify.Notification) S
func (a *ActionBase[S]) SuccessRedirect(url string) S

// Action: no record (page header, table header, schema components, user menu).
type Action struct{ ActionBase[*Action] /* handler */ }
func New(name string) *Action
func (a *Action) VisibleUsing(fn func(c Context) bool) *Action
func (a *Action) Authorize(fn func(c Context) error) *Action
func (a *Action) FillUsing(fn func(c Context) (schema.State, error)) *Action
func (a *Action) Handle(fn func(c Context) error) *Action

// RecordAction[T]: one record (table rows, record page headers).
type RecordAction[T any] struct{ ActionBase[*RecordAction[T]] /* ... */ }
func (a *RecordAction[T]) VisibleUsing(fn func(rec T) bool) *RecordAction[T]
func (a *RecordAction[T]) DisabledUsing(fn func(rec T) bool) *RecordAction[T]
func (a *RecordAction[T]) Authorize(fn func(c Context, rec *T) error) *RecordAction[T]
func (a *RecordAction[T]) FillUsing(fn func(c Context, rec *T) (schema.State, error)) *RecordAction[T]
func (a *RecordAction[T]) Before(fn func(c Context, rec *T) error) *RecordAction[T]
func (a *RecordAction[T]) Handle(fn func(c Context, rec *T) error) *RecordAction[T]
func (a *RecordAction[T]) After(fn func(c Context, rec *T) error) *RecordAction[T]

// BulkAction[T]: the selected records.
type BulkAction[T any] struct{ ActionBase[*BulkAction[T]] /* ... */ }
func (a *BulkAction[T]) Authorize(fn func(c Context) error) *BulkAction[T]  // default: Can(DeleteAny)-style ability
func (a *BulkAction[T]) AuthorizeEach() *BulkAction[T]                    // per-record Can; denied rows are skipped and reported
func (a *BulkAction[T]) Chunked(size int) *BulkAction[T]                  // process "all matching" in chunks
func (a *BulkAction[T]) DeselectAfter(on bool) *BulkAction[T]             // default true
func (a *BulkAction[T]) Handle(fn func(c Context, recs []T) error) *BulkAction[T]

// Group: a dropdown of actions.
func Group(as ...Any) *GroupAction   // .Label(), .Icon(), .Tooltip(), .Button()

// Factory[T] creates typed actions for record type T. table.Table[T] embeds it (tables.md),
// and resources receive one in HeaderActions (resources-and-pages.md).
type Factory[T any] struct { /* resource handle */ }
func (f *Factory[T]) Action(name string) *RecordAction[T]
func (f *Factory[T]) BulkAction(name string) *BulkAction[T]
func (f *Factory[T]) PageAction(name string) *Action
func (f *Factory[T]) ActionGroup(as ...Any) *GroupAction
// Built-ins: see the table below.
```

**Usage** (from ADR-007):

```go
t.Action("publish").
	Label("Publish").Icon(icon.Send).Color(theme.Success).
	VisibleUsing(func(p models.Post) bool { return p.Status != models.PostPublished }).
	Schema(form.DateTimePicker("published_at").Default(time.Now).Required()).
	Authorize(func(c action.Context, p *models.Post) error {
		return auth.Authorize(c, policies.PublishPost(p))
	}).
	Handle(func(c action.Context, p *models.Post) error {
		at, _ := c.Data.Time("published_at")
		return model.Update(c, p, db.Values{"status": models.PostPublished, "published_at": at})
	}).
	SuccessNotification(notify.Success("Post published"))
```

## Built-in actions

| Factory method | Kind | Default behaviour | Authorization (ADR-010) |
|---|---|---|---|
| `CreateAction()` | `*Action` | Link to `<panel>.<slug>.create`. For simple resources and relation managers it opens a modal with the resource form and runs the create pipeline (`resources-and-pages.md`), with "create another" in the footer | `Can(Create, nil)` |
| `EditAction()` | `*RecordAction[T]` | Link to the edit page. For simple resources and relation managers it opens a modal filled through `mount` and runs the edit pipeline | `Can(Update, rec)` |
| `ViewAction()` | `*RecordAction[T]` | Link to the view page, or a read-only modal with the infolist (or the disabled form) | `Can(View, rec)` |
| `DeleteAction()` | `*RecordAction[T]` | `RequiresConfirmation`, colour danger, then the delete pipeline (`BeforeDelete` → `Source.Delete` → `AfterDelete`). On a record page it redirects to the list | `Can(Delete, rec)` |
| `DeleteBulkAction()` | `*BulkAction[T]` | Confirmation, then per record the delete pipeline in one transaction. Uses `model.Destroy[T]` when there are no hooks, so model hooks and events still run (https://laravel.com/go/docs/models#deleting-models) | `Can(DeleteAny, nil)`, or per record with `AuthorizeEach()` |
| `AttachAction()` | `*Action` (relation managers) | Modal with a searchable select of related records not yet attached (plus pivot fields), then `model.Attach` / `model.AttachWith` (src: model/attach.go:28,47) | `Can(Update, owner)` and `View` on the related record |
| `DetachAction()` / `DetachBulkAction()` | record / bulk | Confirmation, then `model.Detach` (src: model/attach.go:84) | `Can(Update, owner)` |
| `AssociateAction()` | `*Action` (has-many) | Modal select of related records, then sets the foreign key with `model.Update` | `Can(Update, owner)` and `View` on the related record |
| `DissociateAction()` / `DissociateBulkAction()` | record / bulk | Sets the foreign key to null. Startup requires a nullable foreign key (a pointer field) | `Can(Update, owner)` |

Filament's relationship actions check no policy (research/filament.md §4). Ours do, as ADR-010 decides.

## Stack protocol (ADR-007)

### Client state

The action stack lives in `@tungsten-admin/core` (`useActionStack()`), a small store outside React Hook Form:

```ts
export interface StackEntry {
    id: string;                       // "table.main.record.publish", "page.export", "table.main.record.edit/preview"
    record?: string;                  // record key for record actions
    selection?: { keys: string[] } | { all: true; except: string[]; query: string }; // bulk; query = table URL query
    arguments?: Record<string, unknown>;
    data: Record<string, unknown>;    // the layer's form state (from useSchemaForm)
    form?: WireNode[];                // set by mount when the server supplies the schema
}
```

The stack renders as nested modal layers: `Dialog` (default), `AlertDialog` (confirmation only) or `Sheet` (`SlideOver`). Only the top layer is interactive, and lower layers keep their state (ADR-007, "Nested modals").

### Mount: `POST /{panel}/-/actions/mount` (JSON through `useHttp`)

This call is needed only when the node says `mount: true`: a server fill (`FillUsing`, edit modals), or a schema built from the record.

```ts
// request
{ signature: string; stack: StackEntry[] /* parents, without data for this layer */; actionId: string; record?: string }
// response 200
{ form: WireNode[]; data: Record<string, unknown> }
// 403 when unauthorized or hidden; 419 when the signature no longer matches the page ("page changed, reload")
```

Server steps: verify the signature → rebuild the page definition → resolve every stack entry by ID → load records through the scoped source → check visible, disabled and authorized for each entry → `BeforeFill` → `FillUsing` or the default fill → `AfterFill`.

### Run: `POST /{panel}/-/actions/run` (an Inertia visit)

```ts
router.post(`/${panel}/-/actions/run`, { signature, stack, actionId, record, selection, data }, {
  errorBag: `action:${actionId}`, preserveScroll: true, preserveState: true,
  only: ['data', 'tungsten.badges', 'page'],
})
```

Server steps, in order (ADR-007 "Server run"):

1. Verify the signature and rebuild the page.
2. Resolve the stack, re-checking visibility, disabled state and authorization for every entry. Any failure gives 403 and no side effects.
3. Rate-limit when `RateLimit(n)` is set, keyed on user and action ID (https://laravel.com/go/docs/rate-limiting).
4. Open `db.Transaction` (https://laravel.com/go/docs/database#transactions).
5. Validate `data` against the action schema (ADR-008). Errors go to the bag `action:<id>`.
6. Load the record (record actions) through `Source.Find`, or the selection (bulk):
   - keys: one `WhereIn` through the scoped source. Keys outside the scope are dropped silently and counted.
   - all: rebuild `data.Query` from `selection.query` with the table's allowlist (`tables.md`), minus `except`. More than 10,000 rows without `Chunked` is rejected.
7. Run `Before`, then `Handle`, then `After`.
8. Commit, or roll back on `Halt` (unless `action.Commit`), `Cancel`, a validation error or any error.
9. Flash the outcome with `inertia.Flash(r, "action", outcome)` (https://laravel.com/go/docs/inertia#flash-data), plus a notification (`notifications.md`):

   ```ts
   type ActionOutcome = { id: string; status: 'success' | 'halted' | 'cancelled' | 'failed'; cancelParents?: boolean; skipped?: number };
   ```

10. Redirect: `c.Redirect(url)` or `SuccessRedirect`, else back (303 after POST; https://laravel.com/go/docs/inertia#redirects).

Client handling after the visit:

| Outcome | Client effect |
|---|---|
| errors in bag `action:<id>` | Stay open. `useSchemaForm` maps the errors to fields (ADR-004) |
| `success` | Pop this layer, plus all parents if `cancelParents`. Clear the bulk selection if `DeselectAfter` |
| `halted` | Stay open, show the flashed notification |
| `cancelled` | Pop this layer |
| `failed` | Stay open, show the failure notification |

**Deep links.** When an action is `DeepLinkable()`, `?action=<id>&record=<key>` on page load pushes that entry (running `mount` if needed) and opens the modal. It never runs the action. URL updates use `history.replaceState`, with no visit (ADR-007).

## Wire / TypeScript

Node types: `action.button` (all kinds; the kind is in props) and `action.group`.

```ts
export interface ActionProps {
    name: string; kind: 'page' | 'record' | 'bulk';
    label: string; icon?: IconName; color: SemanticColor; size: 'sm' | 'default' | 'lg';
    variant: 'default' | 'outline' | 'link' | 'icon'; tooltip?: string;
    url?: string; newTab?: boolean;                       // pure link actions
    confirm?: { heading: string; description?: string; submitLabel: string; danger: boolean };
    modal?: { heading?: string; description?: string; width: 'sm' | 'md' | 'lg' | 'xl' | '2xl' | 'full';
              slideOver: boolean; submitLabel: string; cancelLabel: string; confirmClose: boolean };
    mount: boolean;                                       // call /-/actions/mount before showing the form
    deepLinkable: boolean;
    // node.children: the modal schema when static; node.slots.footer: extra footer actions
}
```

**React contract.**

- `components/tungsten/actions/action-button.tsx` receives `{ node, record?: string }` and calls `useAction(node, { record })`, which returns `{ trigger, pending }`.
- `components/tungsten/actions/action-modals.tsx` is mounted once in the shell. It renders `useActionStack().entries` as layers and uses `<SchemaForm schemaRef={"action:" + id}>` for forms.
- Row visibility comes from `rows[i].actions[id]`, not from the node (`tables.md`).

## shadcn components

- `button`, `button-group`
- `dialog`, `alert-dialog`, `sheet`
- `dropdown-menu` (groups)
- `tooltip`
- `spinner` (pending)
- `badge` (bulk count)
- `field` and the form fields inside modals (`forms.md`)
- `kbd` (later, key bindings)

Gap: none.

## Dependencies

- **Subsystems:** `tables.md` (placement, selection, row visibility), `resources-and-pages.md` (pipelines reused by the built-ins), `forms.md`/`schemas.md` (modal schemas), `notifications.md` (`notify.*`, flash), `auth-and-mfa.md` (`Can`).
- **ADRs:** 001, 002, 004, 005, 007, 008, 010, 011.
- **Laravel for Go:**
  - `db.Transaction` (https://laravel.com/go/docs/database#transactions)
  - `model.Update`/`Delete`/`Destroy`/`Attach`/`Detach` (https://laravel.com/go/docs/models; src as cited)
  - `inertia.Flash` (https://laravel.com/go/docs/inertia#flash-data)
  - rate limiting (https://laravel.com/go/docs/rate-limiting)
  - `auth.Authorize` (https://laravel.com/go/docs/authorization)

## Testing

`tungstentest`:

- `CallRecordAction("publish", key, tungstentest.State{...})`
- `CallBulkAction("delete", keys...)` and `CallBulkActionAll("delete")`
- `CallPageAction("export")`
- `MountAction("edit", key).AssertFormState(...)`
- `AssertActionHidden("delete", key)`, `AssertActionDisabled(...)`
- `AssertHasActionErrors("published_at")`, `AssertNotified("Post published")`, `AssertActionOutcome("halted")`

Each helper posts to the real endpoint with the signature read from the page props (ADR-016).

## Open questions

1. **Should modal-less actions confirm by default when coloured danger?** Recommended: no. Only built-in Delete, Detach and Dissociate confirm by default; custom actions opt in with `RequiresConfirmation()`.
2. **Bulk "all matching" cap?** Recommended: 10,000 without `Chunked()` (ADR-007), configurable per panel.
3. **Does `Replace` (chaining) need server state?** Recommended: no. The outcome carries `{replace: {id, arguments}}` and the client mounts the next action. Implement when it leaves "later".
4. **Should the run endpoint be JSON (`useHttp`) instead of an Inertia visit?** Recommended: keep the Inertia visit (ADR-007). It gives one channel for errors, flash, redirects and refreshed table data.

## Milestone 3 result (2026-12-03)

Header and bulk actions run on the M1 path: `POST /-/actions/run` as an Inertia visit, with an optional `AlertDialog` confirmation and no modal form (M4 adds those).

- **Header actions** (`action.New(name)`) have `URL`, `VisibleUsing`, `Authorize` and `Handle`. A hidden or unauthorized one is left out of the page and answers `403` when run. `CreateAction` is a header link.
- **Bulk actions** (`t.BulkAction(name)`, `t.DeleteBulkAction()`) get a `Selection`: `{keys}` or `{all, except, query}`. The server checks the action first (`403`): `DeleteAny` for `DeleteBulkAction`, or the action's own `Authorize`. Keys are looked up through the resource's scope, so keys outside it are dropped. An "all matching" query is parsed with the table's allowlist (`400` on anything unknown) and applied over the scope, minus `except`.
- **Limit (open question 2).** Without `Chunked(n)`, more than `panel.BulkLimit(n)` records (default 10,000) are refused with a danger notification, "Too many records selected", and nothing runs. Chunked actions walk the selection with `ChunkByID`, which is safe while deleting.
- **`AuthorizeEach()`** checks each record (`Delete` for delete, `Update` otherwise) and skips the ones the user may not change. The success notification then says how many were skipped; when every record is skipped, a warning says nothing changed.
- **Startup check.** A bulk action other than delete needs `Handle`, and a header action needs `URL` or `Handle`.
- A bulk action runs in one transaction. `DeselectAfter` (the default) clears the browser's selection after success; `KeepSelection()` keeps it.


## Milestone 4 result (2026-12-03)

Modal forms, slide-overs, the nested stack, wizards in modals, page header actions and schema-component actions are built. The protocol as built is in ADR-007, "Milestone 4 result". The status table changes: wizard modals are v1 (the M2 `/-/validate-step` serves them); ForceDelete and Restore exist as placeholders that fail the startup check until soft deletes exist.

- **Go API.** Every action kind shares these builders:
  - `Schema(...)` opens a modal form;
  - `Modal(width)` and `SlideOver()` set its form (`action.Small` to `action.Full`; slide-overs default to `Medium`, dialogs to `Large`);
  - `ModalHeading`, `ModalDescription`, `ModalSubmitLabel`, `ModalCancelLabel` and `ConfirmClose()`;
  - `ViewOnly()` gives a modal with no submit button that never runs;
  - `ModalFooterActions(...)` (nested actions; `*action.Action` or record actions, with unique names);
  - `RateLimit(perMinute)`, `DeepLinkable()`, `SuccessNotification`, `FailureNotification` and `SuccessRedirect`.
  - `FillUsing` fills the modal on mount. `action.Context` gained `Parent`, `Record`, `Redirect`, `CancelParents`, `Halt(opts...)` and `Cancel()`.
- **Built-ins.**
  - `CreateAction` links to the create page, or opens a modal on a simple resource.
  - `EditAction` links, or opens a modal with `Modal()` or `SlideOver()` (always on a simple resource). It saves through the resource's form, rules and ability.
  - `ViewAction` opens the resource form, disabled, in a view-only modal. **M7 must replace this with the infolist.** (Done in M7: it links to the view page, or shows the infolist in a modal, and keeps the disabled form only for a resource without an infolist; `subsystems/infolists.md`, "As built (M7)".)
  - `DeleteAction` confirms. On the record's edit page it then goes to the list.
  - `ForceDeleteAction` and `RestoreAction` are placeholders.
- **Header actions.** A resource may implement `WithHeaderActions[T]`. The defaults are Create on the list page and Delete on the edit page (there is no view page yet).
- **Schema actions.** `layout.Actions(as...)` places actions in a form, with `Alignment(layout.Start|Center|End|Between)`.
- **Client.** `@tungsten-admin/core` has an `ActionStackProvider` in the admin layout, `useActions` (`open`, `run`, `close`, `isRunning`), `useActionStack` and `useActionForm`. The stack clears on a visit to another page. The registry item `actions` holds `ActionButton`, `ActionModals` (Dialog, Sheet and AlertDialog layers, a skeleton while mounting, an inline alert when mounting fails) and the `layout.actions` renderer. The table item depends on it.
- **Testing.** `MountAction`, `SetActionData`, `CallAction`, `AssertActionHidden` and `AssertActionVisible` exist on list and form testers. A mounted action adds nested `MountAction`, `ValidateStep`, `AssertActionData`, `AssertHasActionErrors`, `AssertHasNoActionErrors`, `AssertPageErrors`, `AssertOutcome`, `AssertMounted`, `AssertNotified` and `AssertRedirectedTo` (`testing-helpers.md`).

## Milestone 9 result (2026-12-04)

Queued actions are built: `t.ExportAction`, `t.ExportBulkAction`, `t.ImportAction` and `BulkAction(...).Queued()`. How they run, are re-authorized in their jobs and report back is in ADR-007 ("Milestone 9 result: queued actions") and `subsystems/notifications.md`.
