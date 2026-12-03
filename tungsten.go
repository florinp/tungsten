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
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/florinp/tungsten/panel"
)

// Package is the Laravel for Go package that serves a set of panels.
type Package struct {
	panels []panel.Any
}

// New returns the package serving panels.
func New(panels ...panel.Any) *Package {
	return &Package{panels: panels}
}

// Register checks every panel and adds their routes and the tungsten:install
// command. A mistake in any panel stops the app from starting.
func (p *Package) Register(app *laravel.Registrar) error {
	ids := map[string]bool{}
	var errs []error
	for _, pn := range p.panels {
		if ids[pn.ID()] {
			errs = append(errs, errors.New("tungsten: two panels use the ID "+pn.ID()))
		}
		ids[pn.ID()] = true
		if err := pn.Check(); err != nil {
			errs = append(errs, err)
		}
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}

	app.Web(func(route *routing.Router, cfg *config.Config) {
		for _, pn := range p.panels {
			pn.Routes(route, cfg)
		}
	})
	app.Commands(&InstallCommand{})

	return nil
}
