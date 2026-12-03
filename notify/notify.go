// Package notify sends notifications to the user: as toasts with the
// response to their own request (Flash), or stored for them and shown
// behind the panel's bell (Send, ADR-014).
package notify

import (
	"encoding/json/v2"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// Notification is a message shown to the user.
type Notification struct {
	status  wire.Status
	title   lang.Text
	body    lang.Text
	actions []wire.NotificationAction
	kind    string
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

// Action adds a link under the notification, such as an export's
// download.
func (n Notification) Action(label lang.Text, url string) Notification {
	n.actions = append(slices.Clip(n.actions), wire.NotificationAction{Label: string(label), URL: url})

	return n
}

// Title returns the notification's title, as it was given.
func (n Notification) Title() lang.Text { return n.title }

// Wire returns the notification as it is sent to the browser. Texts made
// by lang.Key are still unresolved.
func (n Notification) Wire() wire.Notification {
	return wire.Notification{Status: n.status, Title: string(n.title), Body: string(n.body), Actions: n.actions}
}

// FromWire returns the notification w describes.
func FromWire(w wire.Notification) Notification {
	return Notification{status: w.Status, title: lang.Text(w.Title), body: lang.Text(w.Body), actions: w.Actions}
}

// MarshalJSON encodes the notification as its wire form, so a queued
// Laravel notification can carry it to the "tungsten" channel.
func (n Notification) MarshalJSON() ([]byte, error) { return json.Marshal(n.Wire()) }

// UnmarshalJSON decodes what MarshalJSON encodes.
func (n *Notification) UnmarshalJSON(data []byte) error {
	var w wire.Notification
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	*n = FromWire(w)

	return nil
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
