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

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/schedule"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/internal/upload"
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
	app.Commands(
		&InstallCommand{}, &PluginCommand{}, &UpgradeCommand{doctor: &DoctorCommand{panels: p.panels}}, &DoctorCommand{panels: p.panels},
		&MakeResourceCommand{}, &MakePanelCommand{}, &MakePageCommand{}, &MakeWidgetCommand{}, &MakeUserCommand{panels: p.panels},
	)
	app.Schedule(func(_ context.Context, s *schedule.Schedule) {
		s.Call(PruneUploadsTask, p.PruneUploads).Hourly()
	})

	return nil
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
