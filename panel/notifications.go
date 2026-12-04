package panel

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"reflect"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/internal/runs"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/tenancy"
	"github.com/florinp/tungsten/wire"
)

// DefaultNotificationPolling is how often the bell asks for new database
// notifications when the panel has no LiveNotifications.
const DefaultNotificationPolling = 30 * time.Second

// notifications configures the bell (ADR-014).
type notifications struct {
	on   bool
	poll time.Duration
	live bool
}

// DatabaseNotifications adds the bell to the panel's shell: a list of the
// signed-in user's database notifications, sent with notify.Send. Queued
// actions, such as exports and imports, report through it, so a panel
// whose resources have any needs it.
func (p *Panel[U]) DatabaseNotifications() *Panel[U] {
	p.notifications.on = true
	if p.notifications.poll == 0 {
		p.notifications.poll = DefaultNotificationPolling
	}

	return p
}

// NotificationPolling sets how often the bell asks for new notifications.
// The default is 30 seconds; 0 stops polling.
func (p *Panel[U]) NotificationPolling(every time.Duration) *Panel[U] {
	p.DatabaseNotifications()
	p.notifications.poll = max(every, 0)
	if every == 0 {
		p.notifications.poll = -1
	}

	return p
}

// LiveNotifications refreshes the bell as soon as a notification is
// stored, through a live prop that listens on the user's private channel,
// instead of polling. It needs broadcasting set up (BROADCAST_CONNECTION),
// Laravel Echo in the browser, and Inertia 3.11 or later.
func (p *Panel[U]) LiveNotifications() *Panel[U] {
	p.DatabaseNotifications()
	p.notifications.live = true

	return p
}

// HasDatabaseNotifications reports whether the panel shows the bell.
func (p *Panel[U]) HasDatabaseNotifications() bool { return p.notifications.on }

// checkNotifications reports resources whose queued actions would have no
// way to report back.
func (p *Panel[U]) checkNotifications() []error {
	if p.notifications.on {
		return nil
	}
	var errs []error
	for _, r := range p.resources {
		if r.Queues() {
			errs = append(errs, fmt.Errorf("panel %s: resource %s has actions that run on the queue, which report through database notifications: call DatabaseNotifications() on the panel", p.id, r.Slug()))
		}
	}

	return errs
}

// shareNotifications adds the bell's configuration and the unread count to
// the shell's props.
func (p *Panel[U]) shareNotifications(r *web.Request, shared *wire.Shared) {
	if !p.notifications.on {
		return
	}
	cfg := &wire.NotificationsConfig{URL: p.base(r) + "/-/notifications", Live: p.notifications.live}
	if !p.notifications.live && p.notifications.poll > 0 {
		cfg.PollSeconds = max(1, int(p.notifications.poll/time.Second))
	}
	shared.Notifications = cfg
	in := p.inbox(r)
	unread := inertia.Lazy(func(ctx context.Context) (int, error) { return in.Unread(ctx) })
	if p.notifications.live {
		unread = unread.Live(notify.Created{User: in.User})
	}
	inertia.Share(r, "tungsten.unread", unread)
}

// inbox is the signed-in user's inbox in the panel.
func (p *Panel[U]) inbox(ctx context.Context) notify.Inbox {
	return notify.Inbox{User: userKey[U](ctx), Panel: p.id}
}

// notificationRoutes registers the bell's endpoints, and the downloads of
// queued actions' files.
func (p *Panel[U]) notificationRoutes(group *routing.Router) {
	if p.notifications.on {
		group.Get("/-/notifications", p.listNotifications).Name("internal.notifications.index")
		group.Post("/-/notifications/read-all", p.readAllNotifications).Name("internal.notifications.read-all")
		group.Post("/-/notifications/{id}/read", p.readNotification).Name("internal.notifications.read")
		group.Delete("/-/notifications/{id}", p.deleteNotification).Name("internal.notifications.destroy")
	}
	group.Get("/-/exports/{run}/download", p.downloadRun(runs.KindExport)).Name("internal.exports.download")
	group.Get("/-/imports/{run}/failed-rows", p.downloadRun(runs.KindImport)).Name("internal.imports.failed-rows")
}

// listNotifications answers GET /{panel}/-/notifications with a page of
// the user's notifications, newest first: ?before=<id> pages back.
func (p *Panel[U]) listNotifications(r *web.Request) *web.Response {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	list, err := p.inbox(r).List(r, r.URL.Query().Get("before"), limit)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

func (p *Panel[U]) readNotification(r *web.Request) *web.Response {
	return p.inboxChange(r, p.inbox(r).MarkRead(r, r.PathValue("id")))
}

func (p *Panel[U]) readAllNotifications(r *web.Request) *web.Response {
	return p.inboxChange(r, p.inbox(r).MarkAllRead(r))
}

func (p *Panel[U]) deleteNotification(r *web.Request) *web.Response {
	return p.inboxChange(r, p.inbox(r).Delete(r, r.PathValue("id")))
}

// inboxChange answers a change to the inbox with the new unread count. An
// ID outside the user's inbox answers 404, as one that doesn't exist.
func (p *Panel[U]) inboxChange(r *web.Request, err error) *web.Response {
	if errors.Is(err, notify.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	unread, err := p.inbox(r).Unread(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int{"unread": unread})
}

// downloadRun answers the download of a queued action's file. Only the
// user who started the run may download it, from the panel it ran in:
// anyone else gets 404, as for a run that doesn't exist.
func (p *Panel[U]) downloadRun(kind string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		run, err := runs.Find(r, r.PathValue("run"))
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if err != nil {
			return web.Fail(err)
		}
		key := userKey[U](r)
		if key == "" || run.UserID != key || run.Panel != p.id || run.Kind != kind || run.File == "" {
			return web.Abort(http.StatusNotFound)
		}
		// A run's file belongs to the tenant it ran in.
		if tenant, _ := tenancy.Key(r); run.Tenant != tenant {
			return web.Abort(http.StatusNotFound)
		}
		disk := storage.From(r)
		if ok, err := disk.Exists(r, run.File); err != nil || !ok {
			return web.Abort(http.StatusNotFound)
		}

		return web.DiskDownload(disk, run.File, path.Base(run.File))
	}
}

// Run steps: the tungsten package's runner hands each job of a queued
// action to the panel it was started in.

// RunPart runs part n of a run.
func (p *Panel[U]) RunPart(ctx context.Context, run runs.Run, n int, after string) (string, bool, error) {
	var next string
	var more bool
	err := p.asRunUser(ctx, run, func(ctx context.Context, r resource.Any) error {
		var err error
		next, more, err = r.RunPart(ctx, run, n, after)
		return err
	})

	return next, more, err
}

// RunDone finishes a run and notifies its user.
func (p *Panel[U]) RunDone(ctx context.Context, run runs.Run, failed error) error {
	// The counters moved since the job loaded the run.
	run, err := runs.Find(ctx, run.ID)
	if err != nil {
		return err
	}
	err = p.asRunUser(ctx, run, func(ctx context.Context, r resource.Any) error {
		n, err := r.FinishRun(ctx, run, failed)
		if err != nil {
			return err
		}
		return notify.SendTo(ctx, notify.Route{User: run.UserID, Panel: p.id}, n)
	})
	if err != nil {
		// The user lost access, or the resource is gone: say so anyway, as
		// far as the run's user still exists.
		_ = runs.Finish(ctx, run.ID, runs.Failed, "")
		n := notify.Danger(lang.Key("actions.queued.failed.title")).Body(lang.Key("actions.queued.unavailable"))
		return notify.SendTo(ctx, notify.Route{User: run.UserID, Panel: p.id}, n.Type(run.Kind))
	}

	return nil
}

// RunCleanup deletes a run's part files.
func (p *Panel[U]) RunCleanup(ctx context.Context, run runs.Run) error {
	r, ok := p.resourceBySlug(run.Resource)
	if !ok {
		return nil
	}

	return r.CleanupRun(ctx, run)
}

func (p *Panel[U]) resourceBySlug(slug string) (resource.Any, bool) {
	for _, r := range p.resources {
		if r.Slug() == slug {
			return r, true
		}
	}

	return nil, false
}

var errRunUser = errors.New("tungsten: the user who started the run can no longer use the panel")

// asRunUser runs fn as the user who started run, in the panel and locale
// the run was started in, after checking the panel's Access gate again.
func (p *Panel[U]) asRunUser(ctx context.Context, run runs.Run, fn func(ctx context.Context, r resource.Any) error) error {
	r, ok := p.resourceBySlug(run.Resource)
	if !ok {
		return fmt.Errorf("tungsten: panel %s has no resource %s", p.id, run.Resource)
	}
	u, err := p.findUser(ctx, run.UserID)
	if err != nil {
		return errors.Join(errRunUser, err)
	}
	if err := p.allowed(ctx, u); err != nil {
		return errors.Join(errRunUser, err)
	}
	if p.tenancy != nil {
		// The job runs in the tenant the run started in, if the user
		// may still use it.
		t, err := p.tenancy.Resolve(ctx, u, run.Tenant)
		if err != nil {
			return errors.Join(errRunUser, err)
		}
		ctx = tenancy.WithTenant(ctx, t, p.tenancy.ForeignKey())
	}
	locale := run.Locale
	if p.catalogue == nil || !p.catalogue.Has(locale) {
		locale = p.locales[0]
	}
	ctx = lang.WithLocale(ctx, p.catalogue, locale)
	ctx = context.WithValue(ctx, currentKey{}, current{id: p.id, base: p.base, plugin: p.plugin})
	ctx = notify.WithPanel(auth.WithUser(ctx, u), p.id)

	return fn(ctx, r)
}

// findUser loads the user whose key, as text, is key.
func (p *Panel[U]) findUser(ctx context.Context, key string) (*U, error) {
	field, err := model.KeyField(reflect.TypeFor[U]())
	if err != nil {
		return nil, err
	}
	var id any = key
	switch field.Type.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if id, err = strconv.ParseInt(key, 10, 64); err != nil {
			return nil, err
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if id, err = strconv.ParseUint(key, 10, 64); err != nil {
			return nil, err
		}
	}
	u, err := model.Find[U](ctx, id)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

// OwnsNotifications reports whether the signed-in user of r is the user
// with key user, and may use the panel: the private channel of a user's
// notifications is theirs alone.
func (p *Panel[U]) OwnsNotifications(r *web.Request, user string) bool {
	u := auth.User[U](r)
	if !p.notifications.on || u == nil || p.allowed(r, u) != nil {
		return false
	}
	key := userKey[U](r)

	return key != "" && key == user
}
