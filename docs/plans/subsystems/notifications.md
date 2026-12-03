# Subsystem: notifications

This subsystem tells the admin user what happened. There are two kinds:

- **Flash notifications** are toasts that arrive with the response to the user's own request ("Saved", "Post published", "3 of 50 skipped").
- **Database notifications** are stored per user, shown behind a bell with an unread count, and can be sent from anywhere, including queued jobs.

Flash notifications ride on Inertia's first-class `flash` field. Database notifications need a channel and a table that Laravel for Go does not have (ADR-014).

**Status:**

| Feature | Status | Reason |
|---|---|---|
| Flash toasts from Go (title, body, status colour and icon, duration, persistent, actions) | v1 | Every create, save, delete and action needs feedback (ADR-007) |
| Client-side toasts from custom React (`notify()` in core) | v1 | Escape hatch parity with Filament's JS API (research/filament.md §11) |
| Toast position | v1 | Config only |
| Database notifications, bell, slide-over, read and unread, mark all read | later (M9) | Needs the channel and table from ADR-014 |
| Polling fallback for the bell | later (with database notifications) | `usePoll` (research/inertia-client.md §4.6) |
| Live updates over Reverb (live props, real-time toasts) | later | Needs Reverb and Echo in the host (https://laravel.com/go/docs/inertia#live-props) |
| Markdown in the body | v1 (restricted) | Rendered on the server to a small safe subset: bold, italic, links, code |
| Livewire `dispatch()` events from notification actions | dropped | No Livewire. Notification actions are URLs or admin actions (ADR-007) |

## Responsibilities

- The `notify.Notification` value type and its builders, shared by both kinds.
- **Flash delivery:** `inertia.Flash(r, "tungsten.notifications", list)` appends to a per-request list, so several notifications in one request all show.
- **The toaster:** one Sonner `<Toaster>` in the shell that renders each flashed notification once.
- **Database delivery (later):** the `tungsten` channel, the `tungsten_notifications` table, read and unread endpoints, the bell, the slide-over, and pruning (ADR-014).
- **Default notifications** for built-in pages and actions ("Created", "Saved", "Deleted"). They are translatable (ADR-012) and can be overridden per resource or action.

**Not responsible for:** mail, SMS or Slack notifications. Those are Laravel for Go's own channels (https://laravel.com/go/docs/notifications); developers can send to them alongside ours.

## Go API sketch

```go
package notify

type Status string

const (
	Success Status = "success"
	Warning Status = "warning"
	Danger  Status = "danger"
	Info    Status = "info"
)

type Notification struct {
	ID         string        // generated (ULID) when empty; lets the client dedupe
	Title      string
	Body       string        // restricted markdown, rendered to safe HTML on the server
	Status     Status        // sets the default icon and colour
	Icon       icon.Name
	Color      theme.Color
	Duration   time.Duration // 0 = default (6s); Persistent() sets -1
	Actions    []Action
}

type Action struct {
	Label     string
	URL       string
	NewTab    bool
	MarkRead  bool          // database notifications only
	Close     bool
	Color     theme.Color
}

// Constructors and chained builders (ADR-005 style).
func New(title string) *Builder
func Success(title string) *Builder         // New(title).Status(Success)
func Warning(title string) *Builder
func Danger(title string) *Builder
func Info(title string) *Builder

func (b *Builder) Body(text string) *Builder
func (b *Builder) Icon(i icon.Name) *Builder
func (b *Builder) Duration(d time.Duration) *Builder
func (b *Builder) Persistent() *Builder
func (b *Builder) Action(a Action) *Builder
func (b *Builder) Build() Notification

// Flash: delivered with the current response or the next page after a redirect.
func Flash(ctx context.Context, n *Builder)

// Database (later, ADR-014): stored for a user, optionally broadcast.
func Send[U any](ctx context.Context, user *U, n *Builder) error
func Channel() notification.Channel  // the "admin" channel for Laravel for Go notifications
```

Usage inside an action handler (ADR-007), where `action.Context` exposes `Notify`:

```go
Handle(func(c action.Context, p *models.Post) error {
	if err := publish(c, p); err != nil {
		return err                                  // the failure notification is flashed automatically
	}
	url, err := urls.Route(c, "posts.show", "post", p) // name/value pairs; a model fills its route key (https://laravel.com/go/docs/urls#urls-for-routes)
	if err != nil {
		return err
	}
	c.Notify(notify.Success("Published").Body("**" + p.Title + "** is live.").
		Action(notify.Action{Label: "View", URL: url, NewTab: true}))
	return nil
})
```

Inside resource hooks or custom handlers: `notify.Flash(r, notify.Warning("Slug changed"))`. From a queued export job (later): `notify.Send(ctx, &user, notify.Success("Export ready").Action(...))`.

Overriding the defaults on a resource:

```go
func (PostResource) Configure(c *resource.Config) {
	c.Notifications.Created = notify.Success("Post drafted")
	c.Notifications.Deleted = nil // no toast
}
```

## Wire and TypeScript

Flash notifications live in the page's top-level `flash` object, not in props (research/inertia-client.md §4.9; https://laravel.com/go/docs/inertia#flash-data):

```ts
// page.flash["tungsten.notifications"]
interface WireNotification {
  id: string;
  title: string;
  bodyHtml?: string;          // sanitized on the server
  status?: 'success' | 'warning' | 'danger' | 'info';
  icon?: string;              // lucide name
  color?: SemanticColor;
  durationMs: number | null;  // null = persistent
  actions: { label: string; url?: string; newTab?: boolean; markRead?: boolean; close?: boolean; color?: SemanticColor }[];
}
```

Database notifications (later):

```ts
// shared prop tungsten.unread: number (Lazy + Live or polled)
// GET /{panel}/-/notifications → { items: (WireNotification & { readAt: string | null; createdAt: string })[]; next?: string }
```

**`@tungsten-admin/core`:**

- `useFlashNotifications(onNotify)` subscribes to `router.on('flash')` (research/inertia-client.md §4.9). It deduplicates by `id`, because flash can also arrive on a first page load.
- `notify(n: Partial<WireNotification>)` gives custom React code the same toasts.
- `useDatabaseNotifications()` (later) returns `{ unread, items, loadMore, markRead, markAllRead, remove }`.

**Registry components:**

- `components/tungsten/toaster.tsx` maps a `WireNotification` to Sonner's `toast()`. Status maps to `toast.success`, `toast.warning`, `toast.error` and `toast.info`. Actions map to `action` and `cancel` buttons, or to custom JSX when there are more than two.
- `components/tungsten/notifications-bell.tsx` and `notifications-sheet.tsx` are later.

## shadcn components

| Part | shadcn | Extra library | Gap |
|---|---|---|---|
| Toasts | `sonner` | `sonner`, plus `next-themes` installed by the item but unused (ADR-009; research/shadcn.md §5) | On the Base UI base, the shadcn docs list `toast` instead of `sonner`, but the `sonner` registry item exists for all bases (research/shadcn.md §5). We use `sonner` on every base for one code path |
| Bell (later) | `button`, `badge` | none | none |
| Slide-over list (later) | `sheet`, `scroll-area`, `item`, `empty`, `button`, `separator`, `skeleton` | none | none |

## Server lifecycle

**Flash:**

1. A handler, hook or action calls `notify.Flash` or `c.Notify`. The notification is appended to a request-scoped list.
2. When the response is written, the list is passed to `inertia.Flash(r, "tungsten.notifications", list)` (https://laravel.com/go/docs/inertia#flash-data). On a redirect it survives into the next page through the session, as Inertia flash does. It is not stored in history state (research/inertia-client.md §4.9).
3. The client's flash listener shows each toast once.
4. For JSON endpoints (`/-/eval`, `/-/actions/mount`), notifications travel in the JSON body as `notifications: WireNotification[]`, and core shows them the same way.

**Database (later; ADR-014):**

1. `notify.Send` writes a row to `tungsten_notifications` through the `tungsten` channel (`notification.NewChannel`; research/laravel-go.md Part C, "Notifications").
2. When broadcasting is configured, `broadcast.Send` goes to `tungsten.notifications.{userID}` (https://laravel.com/go/docs/broadcasting).
3. The bell's `tungsten.unread` count refreshes through the live prop, or through polling every 30 s by default.
4. Opening the sheet fetches the list through Inertia `http` (research/inertia-client.md §5). Read and unread changes POST to internal endpoints.
5. A scheduled prune deletes read rows older than 30 days (https://laravel.com/go/docs/scheduling).

## Dependencies

- **Subsystems:** `actions.md` (success and failure notifications), `resources-and-pages.md` (defaults for create, save and delete), `theming-and-i18n.md` (colours and translated defaults), `panels.md` (toaster in the shell, `panel.DatabaseNotifications()`).
- **Laravel for Go:**
  - `inertia.Flash` (https://laravel.com/go/docs/inertia#flash-data)
  - `notification.NewChannel` (research/laravel-go.md Part C, "Notifications"; src: notification/)
  - package migrations (https://laravel.com/go/docs/packages#migrations)
  - `broadcast.Send` and Reverb (https://laravel.com/go/docs/broadcasting)
  - live props (https://laravel.com/go/docs/inertia#live-props)
  - scheduling (https://laravel.com/go/docs/scheduling)

## Testing (tungstentest)

```go
admin.Edit("posts", p.ID).Fill(tungstentest.State{"title": "New"}).Submit().
	AssertNotified("Saved")                               // reads Flash[T]("tungsten.notifications")
admin.List("posts").CallRecordAction("publish", p.ID).
	AssertNotifiedWith(func(n notify.Notification) bool { return n.Status == notify.Success })
admin.List("posts").CallRecordAction("archive", p.ID).AssertNotNotified()

// later: database notifications
tungstentest.AssertDatabaseNotified(client, &user, "Export ready")
```

These are built on `Flash[T]` and `AssertFlash` (https://laravel.com/go/docs/inertia#testing-pages).

## Open questions

1. **Sonner or the base-native Toast on Base UI hosts?** **Recommended:** Sonner on all bases. It means one code path, it is available as a registry item for every base, and its API covers actions and promise toasts.
2. **Markdown in bodies:** a full Markdown library or a tiny safe subset? **Recommended:** the subset (bold, italic, code, links), rendered on the server. It needs no HTML sanitizer dependency.
3. **Should database notifications reuse the app's `models.User` key type or store it as a string?** **Recommended:** a string `user_id` column, so it works with int64, UUID and ULID keys (https://laravel.com/go/docs/models#primary-keys).

## Milestone 9 result (2026-12-04)

Database notifications are built as ADR-014 describes; its "Milestone 9 result" lists the API as built. Open questions took the recommended answers: Sonner on every base (toasts also show a notification's first link), and a string `user_id`. Markdown bodies are not built. `tungstentest` gained `Notifications`, `DatabaseNotification`, `AssertDatabaseNotified`, `AssertNotDatabaseNotified`, `AssertUnreadNotifications`, `MarkNotificationRead`, `MarkAllNotificationsRead`, `DeleteNotification`, `Fetch`, `Download` and `ActionTester.Upload`; mounting an export header action sends the list's query as the browser does.
