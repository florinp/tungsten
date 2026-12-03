# ADR-014: Database notifications and the notification bell

- **Status:** Accepted (planning). Scheduled after v1 (milestone M9). Flash notifications are v1 (`subsystems/notifications.md`).
- **Related:** ADR-007 (queued actions report completion), `subsystems/notifications.md`

## Context

Filament has two kinds of notification (research/filament.md §11):

- **Flash toasts**, sent from the same request.
- **Database notifications**, stored in Laravel's `notifications` table and shown in a slide-over with a bell and an unread count. They are refreshed by polling or pushed over broadcasting.

Queued exports, imports and bulk actions depend on the database kind to report completion.

Laravel for Go has no database notification channel (research/laravel-go.md Part C, "Notifications"):

- There is no table, no `read_at`, and no listing API.
- Packages can add channels with `notification.NewChannel[N, R, M](name, route, send)`.
- Packages can ship migrations (https://laravel.com/go/docs/packages#migrations).
- Broadcasting via Reverb and Inertia live props exist: `inertia.Lazy(fn).Live(event)` partial-reloads a prop when a matching broadcast arrives, and the docs use "an unread notification count" as their example. Live props need Inertia client 3.11 and Echo (https://laravel.com/go/docs/inertia#live-props).
- `usePoll` exists in the Inertia client (research/inertia-client.md §7).

## Options

### A. A package-provided `admin` notification channel and table, delivered by live props with a polling fallback (chosen)

### B. Store notifications in the session or cache only

- **For:** no migration.
- **Against:** notifications are lost on logout or expiry, and they cannot reach a user from a queued job running outside the request.

### C. Require Reverb and push only

- **Against:** it forces Reverb on every admin user, and broadcasting defaults to `discard` (https://laravel.com/go/docs/broadcasting#configuration).

## Decision

**A.**

- **Migration** `tungsten_notifications`, with these columns:
  - `id` (ULID)
  - `user_id`
  - `panel`
  - `type`
  - `data` (JSON holding title, body, icon, colour, actions and a URL)
  - `read_at`
  - `created_at`
- **Channel:** `notify.Channel()` is built with `notification.NewChannel("tungsten", route, send)`. It inserts a row and, when broadcasting is configured, calls `broadcast.Send` to the private channel `tungsten.notifications.{userID}`.
- **Sending:** `notify.Database(...)` builds a `notify.Notification`, and `notify.Send(ctx, user, n)` uses the channel. Developers can also make any Laravel for Go notification route to `"tungsten"`.
- **Read API:** internal routes `GET /{panel}/-/notifications`, `POST …/{id}/read`, `POST …/read-all` and `DELETE …/{id}`.
- **Client:**
  - The shared prop `tungsten.unread` is wrapped in `Lazy(...).Live(notify.Created{})` when broadcasting is on.
  - Otherwise the bell uses `usePoll(panel.NotificationPolling, { only: ['tungsten.unread'] })`, every 30 s by default and paused in background tabs.
  - The slide-over (a shadcn `Sheet`) fetches the list through `http` when it opens.
- **Pruning:** a scheduled task registered through `app.Schedule` deletes read notifications older than 30 days by default (https://laravel.com/go/docs/scheduling).

## Consequences

- Queued work can report back to the user who started it, even across logouts.
- **Cost:** one migration and one channel to maintain.
- **Cost:** real-time updates need Reverb and Echo set up in the host. Without them, polling works out of the box.

## Milestone 9 result (2026-12-04): as built

- **Table.** `tungsten_notifications` stores `data` as `TEXT`, not JSON: unresolved `lang.Key` texts hold NUL markers, which Postgres JSON types refuse. `user_id` is the key as text (notifications.md Q3). `panel` is `""` for a notification shown in every panel. IDs are ULIDs made monotonic within a process, so notifications sent in the same millisecond list in order; the list pages by `?before=<id>`.
- **API.** `notify.Send[U](ctx, user, n)` takes the panel from the context (`notify.WithPanel`, set by panel requests and queued jobs). `notify.SendTo(ctx, notify.Route{User, Panel}, n)` sends by key. `notify.Channel` is the `tungsten` notification channel; a notifiable implements `TungstenRoute() notify.Route`. A notification gained `Action(label, url)` links and `Type(kind)`. There is no `notify.Database`; any `notify.Notification` is stored.
- **Broadcast.** When `Broadcasting.Connection` is neither empty nor `discard`, storing a notification broadcasts `notify.Created` (`tungsten.notification.created`) on `private-tungsten.notifications.{user}`, with no payload. The package authorizes the channel for a signed-in user whose key matches, in any panel with the bell whose access gate lets them in.
- **Panel.** `DatabaseNotifications()`, `NotificationPolling(d)` and `LiveNotifications()`. Without `LiveNotifications` the count is a lazy prop that `usePoll` reloads; with it, `inertia.Lazy(...).Live(notify.Created{User: key})`. The routes are `GET /-/notifications`, `POST /-/notifications/{id}/read`, `POST /-/notifications/read-all` and `DELETE /-/notifications/{id}`; changes answer `{unread}`, and an ID outside the user's inbox answers 404. A panel whose resources have queued actions must call `DatabaseNotifications()` (startup check).
- **Registration.** Only when a panel has the bell does the package register the two migrations (`tungsten_notifications`, `tungsten_runs`), the channel, the run jobs, the broadcast channel authorization and the daily `tungsten:prune-notifications` task (read notifications and finished runs older than 30 days).
- **Client.** `useDatabaseNotifications(open)` in `@tungsten-admin/core`; the `notifications` registry item renders the bell and the sheet in the shell header after the `topbar.end` hook. Toasts show a notification's first link as their action.
