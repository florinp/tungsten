# Actions

An action is a button that runs Go code on the server. It may ask for confirmation, open a modal form, or open a modal that only shows information. Actions run in a database transaction.

There are three kinds:

| Kind | Made with | Handler |
|---|---|---|
| Page action, with no record | `action.New(name)`, or `a.PageAction(name)` in `HeaderActions` | `func(c action.Context) error` |
| Record action | `t.Action(name)` in a table, `a.Action(name)` in `HeaderActions` | `func(c action.Context, rec *T) error` |
| Bulk action | `t.BulkAction(name)` | `func(c action.Context, recs []T) error` |

Place them in a table ([Tables](./tables.md#actions)), in a resource page's header ([Resources](./resources.md#header-actions)), in a form with `layout.Actions(...)`, or in another action's modal footer.

## Built-in actions

The table and the header factory make the standard ones: `CreateAction`, `ViewAction`, `EditAction`, `DeleteAction` and `DeleteBulkAction`. (`ForceDeleteAction` and `RestoreAction` are placeholders until the ORM has soft deletes; a panel that uses them fails to start.) Each is shown only to users with the matching ability. `EditAction` links to the edit page; after `Modal()` or `SlideOver()`, or on a simple resource, it edits in a modal:

```go
t.EditAction().SlideOver().Modal(action.TwoXL).ConfirmClose()
```

## Confirmation

```go
action.New("publish_drafts").Label("Publish all drafts").Icon(icon.Send).
	RequiresConfirmation().
	ModalDescription("Every draft goes live now.").
	Handle(func(c action.Context) error {
		drafts, err := model.Query[models.Post]().WhereEq("status", models.PostDraft).Get(c)
		if err != nil {
			return err
		}
		return publish(c, drafts)
	}).
	SuccessNotification(notify.Success("Drafts published"))
```

## Forms in modals

`Schema` gives an action a modal form. Its validated state reaches the handler as `c.Data`. `FillUsing` sets the starting state when the modal opens:

```go
t.Action("change_status").Label("Change status").Icon(icon.Send).Color(theme.Gray).DeepLinkable().
	Modal(action.Medium).
	ModalDescription("Drafts are hidden from readers.").
	Schema(
		form.Select("status").Options(postStatuses...).Required(),
		form.DateTimePicker("published_at").Label("Published at").
			VisibleWhen(form.Field("status").Eq(string(models.PostPublished))).
			RequiredWhen(form.Field("status").Eq(string(models.PostPublished))),
	).
	FillUsing(func(_ action.Context, p *models.Post) (schema.State, error) {
		return schema.State{"status": string(p.Status)}, nil
	}).
	Handle(func(c action.Context, p *models.Post) error {
		values := db.Values{"status": c.Data.String("status"), "published_at": nil}
		if at, ok := c.Data.Time("published_at"); ok && c.Data.String("status") == string(models.PostPublished) {
			values["published_at"] = at.UTC()
		}
		return model.Update(c, p, values)
	}).
	SuccessNotification(notify.Success("Status changed"))
```

Modal forms support the same fields, layouts, conditions, live fields and wizards as resource forms. Their errors stay in the modal and never mark the page's own form.

## Modal settings

| Method | Effect |
|---|---|
| `Modal(width...)` | Opens in a modal, with a width: `action.Small`, `Medium`, `Large`, `ExtraLarge`, `TwoXL` to `FiveXL`, `Full`. |
| `SlideOver()` | Opens the modal as a sheet from the side. |
| `ConfirmClose()` | Asks before closing a modal with unsaved input. |
| `ViewOnly()` | Shows information only, with no submit button. |
| `ModalHeading`, `ModalDescription`, `ModalSubmitLabel`, `ModalCancelLabel` | The modal's text. |
| `ModalFooterActions(as...)` | Actions in the footer, opened on top of this one. |
| `DeepLinkable()` | Lets `?action=<id>&record=<key>` open the modal when the page loads. It never runs the action. |

A footer action reads the modal under it as `c.Parent.Data`. The blog's post edit slide-over has a Preview that shows the unsaved title:

```go
func preview() *action.Action {
	return action.New("preview").Icon(icon.Eye).Color(theme.Gray).ViewOnly().ModalHeading("Preview").
		Schema(
			form.Text("headline").Label("Title").ContentUsing(func(c schema.Context) (string, error) {
				return c.State.String("headline"), nil
			}),
		).
		FillUsing(func(c action.Context) (schema.State, error) {
			return schema.State{"headline": c.Parent.Data.String("title")}, nil
		})
}

t.EditAction().SlideOver().ModalFooterActions(preview())
```

## Visibility and authorization

| Method | Effect |
|---|---|
| `VisibleUsing(fn)` | Hides the action when `fn` returns false. |
| `DisabledUsing(fn)` | Record actions: shows the action disabled. |
| `Authorize(fn)` | A check that must pass before the action is shown or run. |
| `URL(...)` | Makes the action a link. |
| `RateLimit(perMinute)` | Limits runs per user. Extra runs are refused with a notification. |

A hidden action cannot be run, even by a request that names it.

## Inside the handler

`action.Context` embeds the request's context and carries `Data`, `Parent` and `Record`. Its methods change what happens after the handler:

| Call | Effect |
|---|---|
| `c.Notify(n)` | Replaces the success notification. |
| `c.Redirect(url)` | Sends the user to `url`. |
| `return c.Halt()` | Stops, keeps the modal open, rolls back. `c.Halt(action.Commit)` keeps the writes. |
| `return c.Cancel()` | Stops, rolls back, closes the modal. |
| `c.CancelParents()` | Closes the modals under this one too. |

A handler that returns another error rolls back and shows the failure notification.

## Notifications

Notifications are toasts. Make them with `notify.Success`, `notify.Info`, `notify.Warning` or `notify.Danger`, and add text with `Body`:

```go
SuccessNotification(notify.Success("Published").Body("The posts are live."))
FailureNotification(notify.Danger("Publishing failed"))
```

`SuccessRedirect(url)` sends the user elsewhere after a successful run. Outside actions, `notify.Flash(r, n)` shows a notification on the next page. Notifications that stay behind a bell in the header are [database notifications](./notifications.md).

## Bulk actions

```go
t.BulkAction("publish").Icon(icon.Send).Handle(publish).
	SuccessNotification(notify.Success("Published")),
t.DeleteBulkAction().AuthorizeEach(),
```

| Method | Effect |
|---|---|
| `Authorize(fn)` | A check on the whole run. For `DeleteBulkAction` it replaces the `DeleteAny` check. |
| `AuthorizeEach()` | Checks each record (`Delete`, or `Update` for other bulk actions) and skips the refused ones. |
| `Chunked(size)` | Calls `Handle` once per chunk, so the run may exceed the panel's `BulkLimit`. |
| `Queued()` | Runs on the queue, a chunk per job, and reports behind the bell ([Notifications](./notifications.md#queued-bulk-actions)). |
| `KeepSelection()` | Keeps the rows selected after a run. |
