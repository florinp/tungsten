# Notifications, exports and imports

A panel can keep notifications for each user in the database and show them behind a bell in the header. Exports, imports and queued bulk actions run on the queue and report back through it.

## The bell

```go
panel.New[models.User]("admin").
	DatabaseNotifications()
```

The bell shows the unread count and opens a sheet with the user's notifications, newest first. The user can mark them read, mark all read, delete them and page back to older ones.

| Method | Effect |
|---|---|
| `DatabaseNotifications()` | Adds the bell and the `tungsten_notifications` table. |
| `NotificationPolling(d)` | How often the bell asks for new notifications. The default is 30 seconds; `0` stops polling. |
| `LiveNotifications()` | Refreshes the count as soon as a notification is stored, instead of polling. |

`LiveNotifications` makes the unread count a live prop that listens on the user's private channel `tungsten.notifications.{user}`. It needs broadcasting set up (`BROADCAST_CONNECTION`), Laravel Echo in the browser, and Inertia 3.11 or later. With broadcasting off, which is the default, the bell polls.

The package registers the table's migration, so run `laravel migrate` after turning it on. Read notifications are deleted after 30 days by the scheduled task `tungsten:prune-notifications`.

## Sending notifications

`notify.Send` stores a notification for a user. In a panel request or a queued action's job, it goes to that panel's bell; elsewhere it shows in every panel the user signs in to.

```go
action.New("notify_me").Label("Send me a notification").Icon(icon.Bell).
	Handle(func(c action.Context) error {
		return notify.Send(c, auth.User[models.User](c),
			notify.Info("Hello from the blog").Body("Database notifications show up behind the bell."))
	})
```

A notification may carry links, shown as buttons in the sheet and in toasts:

```go
notify.Success("Report ready").Action("Open", "/admin/reports/7")
```

`notify.SendTo(ctx, notify.Route{User: "7", Panel: "admin"}, n)` sends to a user by key. Laravel for Go notifications reach the bell through the `tungsten` channel, which the package registers: put a `notify.Notification` in `Messages.Channels`, and give the notifiable a `TungstenRoute() notify.Route` method.

The bell's endpoints only read and change the signed-in user's notifications. An ID from another user's inbox answers 404.

## Exports

```go
t.HeaderActions(t.ExportAction()).
	BulkActions(t.ExportBulkAction())
```

`ExportAction` exports what the table shows, under its current search, filters, tab and sort. `ExportBulkAction` exports the selected rows. The user picks the columns in a modal; the cells have the table columns' text. Pass columns of your own to choose them, or to format a value:

```go
t.ExportAction(
	table.ExportColumn[models.Post]{Name: "title"},
	table.ExportColumn[models.Post]{Name: "url", Label: "URL", Value: func(p models.Post) string { return "/posts/" + p.Slug }},
)
```

The export runs as a job batch: one job per chunk of 1,000 rows writes a part file, and when all have finished, the parts are joined into one CSV file on the app's default disk. The user gets a notification with a download link. Only that user can download it, from the same panel. Cells that start with `=`, `+`, `-` or `@` are escaped, so spreadsheets don't run them as formulas. `Chunked(n)` changes the chunk size.

## Imports

```go
t.HeaderActions(t.ImportAction(
	action.ImportColumn{Name: "title"},
	action.ImportColumn{Name: "slug"},
	action.ImportColumn{Name: "status"},
))
```

The user uploads a CSV file whose first row names the columns, then maps each import column to a file column; the mapping is guessed from the header. With no columns, the import has the form's text fields. Each row is validated with the resource form's rules for create, unique checks included, and saved through the create pipeline, so `Can` and the definition's hooks apply. Jobs import 500 rows each.

Rows that fail go to a CSV file of failed rows, with an `Error` column. The completion notification gives the counts and links that file. Only the user who started the import can download it.

## Queued bulk actions

```go
t.BulkAction("archive").Handle(archive).Queued()
```

`Queued()` runs a bulk action on the queue, 500 records per job in key order, each chunk in its own transaction. It needs the default model source. Like `Chunked`, it may run on more records than the panel's `BulkLimit`; use one of them for selections over 10,000 rows. The user gets the action's success notification behind the bell when it finishes.

## Authorization in jobs

Every job of a queued action resolves the action again from the stored run, as the user who started it, in the locale they used. It checks the panel's access gate, the list page's `ViewAny` and the action's own authorization before it touches a record; an import also checks `Create`. A user who lost access gets a failure notification and nothing more is written.

The runs are stored in `tungsten_runs`. Runs and their files are deleted 30 days after they finish.

## Testing

```go
a := admin(t, client)
a.List("posts").Search("an").MountAction("table.main.header.export").
	SetActionData(tungstentest.State{"columns": []any{"title", "status"}}).
	CallAction().AssertNotified("Started")

res := a.Download(a.DatabaseNotification("Export completed"), "Download")

a.List("posts").MountAction("import").
	Upload("file", tungstentest.NewFile("posts.csv", csv)).
	CallAction()
a.AssertDatabaseNotified("Import completed with errors")
```

Tests use the `sync` queue, so a queued action has finished when `CallAction` returns. The app's migrations must create the batch tables (`queue.CreateTables`). See [Testing](./testing.md) for the other helpers.
