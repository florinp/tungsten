// Package tungsten is an admin panel framework for Laravel for Go.
//
// Register panels by listing the package in the app's options:
//
//	Packages: []laravel.Package{
//		tungsten.New(
//			panel.New[models.User]("admin").
//				Resources(resource.New[models.Post](admin.PostResource{})),
//		),
//	},
package tungsten

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/schedule"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/internal/runs"
	"github.com/florinp/tungsten/internal/upload"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/plugin"
)

// Package is the Laravel for Go package that serves a set of panels.
type Package struct {
	panels []panel.Any
}

// New returns the package serving panels.
func New(panels ...panel.Any) *Package {
	return &Package{panels: panels}
}

// Register checks every panel and adds their routes and the tungsten:* and
// make:tungsten-* commands. A mistake in any panel stops the app from starting.
func (p *Package) Register(app *laravel.Registrar) error {
	ids := map[string]bool{}
	var errs []error
	global := 0
	resets := false
	booted := map[string]bool{}
	for _, pn := range p.panels {
		for _, pl := range pn.PluginList() {
			b, ok := pl.(plugin.Booter)
			if !ok || booted[pl.ID()] {
				continue
			}
			booted[pl.ID()] = true
			if err := b.Boot(app); err != nil {
				errs = append(errs, fmt.Errorf("tungsten: plugin %s: %w", pl.ID(), err))
			}
		}
	}
	for _, pn := range p.panels {
		if ids[pn.ID()] {
			errs = append(errs, errors.New("tungsten: two panels use the ID "+pn.ID()))
		}
		ids[pn.ID()] = true
		if err := pn.Check(); err != nil {
			errs = append(errs, err)
		}
		if pn.RegistersGlobalResetRoute() {
			global++
		}
		resets = resets || pn.SendsResetLinks()
	}
	if global > 1 {
		errs = append(errs, errors.New("tungsten: only one panel may call RegisterGlobalResetRoute, since the app has one password.reset route"))
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}

	app.Web(func(route *routing.Router, cfg *config.Config) {
		for _, pn := range p.panels {
			pn.GlobalRoutes(route)
			pn.Routes(route, cfg)
			if unauthorized := pn.Unauthorized(); cfg.App.Debug && cfg.App.Env != "testing" && len(unauthorized) > 0 {
				slog.Warn("tungsten: these resources have no Can method, so every user the panel lets in may do anything with them; call StrictAuthorization to require one",
					"panel", pn.ID(), "resources", strings.Join(unauthorized, ", "))
			}
		}
	})
	if resets {
		// Bare routes come after every web route, so the app's own
		// password.reset route is registered by now.
		app.Bare(func(route *routing.Router, _ *config.Config) {
			if err := CheckResetRoute(route.Routes()); err != nil {
				panic(err)
			}
		})
	}
	// A panel's form posted with a stale CSRF token goes back to its page
	// with a notice, not to the framework's 403 page.
	app.Errors(web.Errors{Render: func(r *web.Request, err error) *web.Response {
		for _, pn := range p.panels {
			if res := pn.RenderExpired(r, err); res != nil {
				return res
			}
		}
		return nil
	}})
	app.Commands(
		&InstallCommand{}, &PluginCommand{}, &UpgradeCommand{doctor: &DoctorCommand{panels: p.panels}}, &DoctorCommand{panels: p.panels},
		&MakeResourceCommand{}, &MakePanelCommand{}, &MakePageCommand{}, &MakeWidgetCommand{}, &MakeUserCommand{panels: p.panels},
	)
	notifies := false
	for _, pn := range p.panels {
		notifies = notifies || pn.HasDatabaseNotifications()
	}
	if notifies {
		p.registerNotifications(app)
	}
	for _, pn := range p.panels {
		if pn.HasMFA() {
			app.Migrations(mfa.Migration)
			break
		}
	}
	app.Schedule(func(_ context.Context, s *schedule.Schedule) {
		s.Call(PruneUploadsTask, p.PruneUploads).Hourly()
		if notifies {
			s.Call(PruneNotificationsTask, p.PruneNotifications).Daily()
		}
	})

	return nil
}

// registerNotifications adds what database notifications and queued
// actions need: their tables, the "tungsten" notification channel, the
// private channel of each user's notifications, and the run jobs.
func (p *Package) registerNotifications(app *laravel.Registrar) {
	app.Migrations(notify.Migration, runs.Migration, runs.TenantMigration)
	app.NotificationChannels(notify.Channel)
	app.Services(&runs.Service{Runner: runner{panels: p.panels}})
	app.Jobs(runs.Jobs...)
	app.Channels(func(channel *routing.Channels) {
		channel.PrivateRequest(notify.ChannelPattern, func(r *web.Request) (bool, error) {
			user := r.PathValue("user")
			for _, pn := range p.panels {
				if pn.OwnsNotifications(r, user) {
					return true, nil
				}
			}
			return false, nil
		})
	})
}

// runner hands each job of a queued action to the panel it was started in.
type runner struct{ panels []panel.Any }

func (rn runner) panel(id string) (panel.Any, error) {
	for _, pn := range rn.panels {
		if pn.ID() == id {
			return pn, nil
		}
	}

	return nil, fmt.Errorf("tungsten: no panel %q runs queued actions", id)
}

func (rn runner) Part(ctx context.Context, run runs.Run, n int, after string) (string, bool, error) {
	pn, err := rn.panel(run.Panel)
	if err != nil {
		return "", false, err
	}

	return pn.RunPart(ctx, run, n, after)
}

func (rn runner) Done(ctx context.Context, run runs.Run, failed error) error {
	pn, err := rn.panel(run.Panel)
	if err != nil {
		return err
	}

	return pn.RunDone(ctx, run, failed)
}

func (rn runner) Cleanup(ctx context.Context, run runs.Run) error {
	pn, err := rn.panel(run.Panel)
	if err != nil {
		return err
	}

	return pn.RunCleanup(ctx, run)
}

// PruneNotificationsTask is the name of the scheduled task that deletes
// old notifications and the files of old queued runs.
const PruneNotificationsTask = "tungsten:prune-notifications"

// NotificationRetention is how long read notifications, and the files of
// finished exports and imports, are kept.
const NotificationRetention = 30 * 24 * time.Hour

// PruneNotifications deletes notifications read more than 30 days ago,
// and the rows and files of runs that finished more than 30 days ago. The
// package schedules it daily when a panel has DatabaseNotifications.
func (p *Package) PruneNotifications(ctx context.Context) error {
	if _, err := notify.Prune(ctx, NotificationRetention); err != nil {
		return err
	}
	old, err := runs.Finished(ctx, date.Now(ctx).UTC().Add(-NotificationRetention))
	if err != nil {
		return err
	}
	disk := storage.From(ctx)
	var errs []error
	for _, run := range old {
		if err := disk.DeleteDirectory(ctx, runs.Dir(run.ID)); err != nil {
			errs = append(errs, err)
			continue
		}
		errs = append(errs, runs.Delete(ctx, run.ID))
	}

	return errors.Join(errs...)
}

// PruneUploadsTask is the name of the scheduled task that deletes staged
// uploads.
const PruneUploadsTask = "tungsten:prune-uploads"

// PruneUploads deletes the files that file upload fields staged more than
// a day ago and that no form saved (ADR-015). The package schedules it
// hourly.
func (p *Package) PruneUploads(ctx context.Context) error {
	seen := map[string]bool{}
	var errs []error
	for _, pn := range p.panels {
		name := pn.StagingDisk()
		if seen[name] {
			continue
		}
		seen[name] = true
		if _, err := upload.Prune(ctx, upload.DiskNamed(ctx, name)); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// CheckResetRoute reports an error unless routes include "password.reset",
// which Laravel for Go builds password reset links from (U8).
func CheckResetRoute(routes []web.Route) error {
	for _, r := range routes {
		if r.Name == "password.reset" {
			return nil
		}
	}

	return errors.New(`tungsten: a panel sends password reset links, which Laravel for Go builds from the route named "password.reset", but the app has none: add one, or call RegisterGlobalResetRoute() on the panel`)
}

// Render renders component, an Inertia page of the app's own such as
// "reports/Overview" (resources/js/pages/reports/Overview.tsx), inside the
// panel's shell (ADR-011). Call it from a custom page's Handle function:
//
//	panel.Page("reports").Title("Reports").Handle(func(r *web.Request) *web.Response {
//		return tungsten.Render(r, "reports/Overview", inertia.Props{"totals": totals})
//	})
//
// The props get the page's title and breadcrumbs as "page", and the
// panel's shell props are shared already. The React page wraps itself in
// AdminLayout: Overview.layout = [AdminLayout, { config }].
func Render(r *web.Request, component string, props inertia.Props) *web.Response {
	return panel.RenderPage(r, component, props)
}
