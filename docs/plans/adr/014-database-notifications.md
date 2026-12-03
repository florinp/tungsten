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
