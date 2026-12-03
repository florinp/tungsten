package action

import (
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// ActionBase holds the trigger and confirmation settings every kind of
// action shares. S is the concrete action type, which each method returns
// so chains keep their type (ADR-005).
type ActionBase[S any] struct {
	self             S
	name             string
	label            string
	icon             icon.Icon
	color            theme.Color
	confirm          bool
	modalHeading     string
	modalDescription string
	modalSubmitLabel string
	success          *notify.Notification
}

func newBase[S any](self S, name string) ActionBase[S] {
	return ActionBase[S]{self: self, name: name}
}

// Name returns the action's name, unique among the actions beside it.
func (a *ActionBase[S]) Name() string { return a.name }

// Label sets the button's label. The default is the name in words.
func (a *ActionBase[S]) Label(label string) S {
	a.label = label

	return a.self
}

// Icon sets the button's icon.
func (a *ActionBase[S]) Icon(i icon.Icon) S {
	a.icon = i

	return a.self
}

// Color sets the button's colour.
func (a *ActionBase[S]) Color(c theme.Color) S {
	a.color = c

	return a.self
}

// RequiresConfirmation asks the user to confirm before the action runs.
func (a *ActionBase[S]) RequiresConfirmation() S {
	a.confirm = true

	return a.self
}

// ModalHeading sets the confirmation dialog's heading.
func (a *ActionBase[S]) ModalHeading(text string) S {
	a.modalHeading = text

	return a.self
}

// ModalDescription sets the confirmation dialog's text.
func (a *ActionBase[S]) ModalDescription(text string) S {
	a.modalDescription = text

	return a.self
}

// ModalSubmitLabel sets the label of the confirmation dialog's button.
func (a *ActionBase[S]) ModalSubmitLabel(text string) S {
	a.modalSubmitLabel = text

	return a.self
}

// SuccessNotification sets the notification shown after the action ran.
func (a *ActionBase[S]) SuccessNotification(n notify.Notification) S {
	a.success = &n

	return a.self
}

// node renders the action's button as a child of parent.
func (a *ActionBase[S]) node(parent, kind string) wire.Node {
	return wire.Node{
		ID:   schema.ChildID(parent, a.name),
		Type: "action",
		Props: wire.ActionProps{
			Name:                 a.name,
			Label:                a.labelText(),
			Icon:                 string(a.icon),
			Color:                string(a.colorName()),
			Kind:                 kind,
			RequiresConfirmation: a.confirm,
			ModalHeading:         a.modalHeading,
			ModalDescription:     a.modalDescription,
			ModalSubmitLabel:     a.modalSubmitLabel,
		},
	}
}

// notification returns what to show after a successful run: the handler's,
// else the action's, else fallback.
func (a *ActionBase[S]) notification(c Context, fallback notify.Notification) notify.Notification {
	if n, ok := c.Notification(); ok {
		return n
	}
	if a.success != nil {
		return *a.success
	}

	return fallback
}

func (a *ActionBase[S]) labelText() string {
	if a.label != "" {
		return a.label
	}

	return schema.Headline(a.name)
}

func (a *ActionBase[S]) colorName() theme.Color {
	if a.color != "" {
		return a.color
	}

	return theme.Primary
}
