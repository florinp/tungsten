// Package plugin is the contract of panel plugins
// (subsystems/plugins-and-extensibility.md).
//
// A plugin is one Go module, plus, when it has UI, a shadcn registry of its
// own, and, when it stores data, migrations. The app passes it to a panel:
//
//	panel.New[models.User]("admin").Plugins(announcements.New().NavigationGroup("Content"))
//
// and installs its UI with `laravel tungsten:plugin`.
package plugin

import (
	laravel "go.laravel.com"

	"github.com/florinp/tungsten/panel"
)

// Plugin adds resources, pages, widgets, navigation, render hooks and
// middleware to a panel through panel.Registrar. Register runs each time
// the app starts, so it must add the same things every time.
type Plugin = panel.Plugin

// Booter is a plugin that also adds app-level parts, such as migrations,
// commands, jobs or routes, through the Laravel for Go package registrar.
// Boot runs before the panels are checked, once per plugin ID each time
// the tungsten package registers, even when several panels use the plugin.
// Laravel for Go may register a package more than once at startup, and
// each time with a fresh registrar, so Boot adds the same things each
// time.
type Booter interface {
	Boot(app *laravel.Registrar) error
}
