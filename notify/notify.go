// Package notify sends notifications to the user as toasts.
package notify

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/wire"
)

// Notification is a message shown to the user.
type Notification struct {
	status wire.Status
	title  string
	body   string
}

// Success returns a success notification titled title.
func Success(title string) Notification {
	return Notification{status: wire.StatusSuccess, title: title}
}

// Info returns an informational notification titled title.
func Info(title string) Notification { return Notification{status: wire.StatusInfo, title: title} }

// Warning returns a warning notification titled title.
func Warning(title string) Notification {
	return Notification{status: wire.StatusWarning, title: title}
}

// Danger returns an error notification titled title.
func Danger(title string) Notification { return Notification{status: wire.StatusDanger, title: title} }

// Body sets the text under the title.
func (n Notification) Body(text string) Notification {
	n.body = text

	return n
}

// Title returns the notification's title.
func (n Notification) Title() string { return n.title }

// Wire returns the notification as it is sent to the browser.
func (n Notification) Wire() wire.Notification {
	return wire.Notification{Status: n.status, Title: n.title, Body: n.body}
}

// FlashKey is the Inertia flash key that carries notifications.
const FlashKey = "tungsten"

// Flash shows ns on the next page the user sees.
func Flash(r *web.Request, ns ...Notification) {
	flash := wire.Flash{Notifications: make([]wire.Notification, len(ns))}
	for i, n := range ns {
		flash.Notifications[i] = n.Wire()
	}
	inertia.Flash(r, FlashKey, flash)
}

// FlashAction shows ns on the next page the user sees, and tells the
// browser how the action run it answers ended (ADR-007).
func FlashAction(r *web.Request, outcome wire.ActionOutcome, ns ...Notification) {
	flash := wire.Flash{Notifications: make([]wire.Notification, len(ns)), Action: &outcome}
	for i, n := range ns {
		flash.Notifications[i] = n.Wire()
	}
	inertia.Flash(r, FlashKey, flash)
}
