// Package notify sends notifications to the user as toasts.
package notify

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// Notification is a message shown to the user.
type Notification struct {
	status wire.Status
	title  lang.Text
	body   lang.Text
}

// Success returns a success notification titled title.
func Success(title lang.Text) Notification {
	return Notification{status: wire.StatusSuccess, title: title}
}

// Info returns an informational notification titled title.
func Info(title lang.Text) Notification { return Notification{status: wire.StatusInfo, title: title} }

// Warning returns a warning notification titled title.
func Warning(title lang.Text) Notification {
	return Notification{status: wire.StatusWarning, title: title}
}

// Danger returns an error notification titled title.
func Danger(title lang.Text) Notification {
	return Notification{status: wire.StatusDanger, title: title}
}

// Body sets the text under the title.
func (n Notification) Body(text lang.Text) Notification {
	n.body = text

	return n
}

// Title returns the notification's title, as it was given.
func (n Notification) Title() lang.Text { return n.title }

// Wire returns the notification as it is sent to the browser.
func (n Notification) Wire() wire.Notification {
	return wire.Notification{Status: n.status, Title: string(n.title), Body: string(n.body)}
}

// FlashKey is the Inertia flash key that carries notifications.
const FlashKey = "tungsten"

// Flash shows ns on the next page the user sees, in the request's locale.
func Flash(r *web.Request, ns ...Notification) {
	flash := wire.Flash{Notifications: make([]wire.Notification, len(ns))}
	for i, n := range ns {
		flash.Notifications[i] = n.Wire()
	}
	inertia.Flash(r, FlashKey, lang.Localize(r, flash))
}

// FlashAction shows ns on the next page the user sees, and tells the
// browser how the action run it answers ended (ADR-007).
func FlashAction(r *web.Request, outcome wire.ActionOutcome, ns ...Notification) {
	flash := wire.Flash{Notifications: make([]wire.Notification, len(ns)), Action: &outcome}
	for i, n := range ns {
		flash.Notifications[i] = n.Wire()
	}
	inertia.Flash(r, FlashKey, lang.Localize(r, flash))
}
