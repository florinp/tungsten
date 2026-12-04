package action

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// Any is any action: *Action, *RecordAction[T] or *BulkAction[T].
type Any interface {
	Name() string
	common() *settings
}

// Width is a modal's width.
type Width string

const (
	Small      Width = "sm"
	Medium     Width = "md"
	Large      Width = "lg"
	ExtraLarge Width = "xl"
	TwoXL      Width = "2xl"
	ThreeXL    Width = "3xl"
	FourXL     Width = "4xl"
	FiveXL     Width = "5xl"
	Full       Width = "full"
)

// settings are what every kind of action shares.
type settings struct {
	name             string
	builtin          builtin
	label            lang.Text
	icon             icon.Icon
	color            theme.Color
	confirm          bool
	modal            bool
	width            Width
	slideOver        bool
	confirmClose     bool
	viewOnly         bool
	modalHeading     lang.Text
	modalDescription lang.Text
	modalSubmitLabel lang.Text
	modalCancelLabel lang.Text
	components       []schema.Component
	footer           []Any
	rateLimit        int
	deepLinkable     bool
	success          *notify.Notification
	failure          *notify.Notification
	successRedirect  string
	// job is set for actions that run on the queue; schemaFor builds the
	// modal form of export and import actions for the resource.
	job       *Job
	schemaFor func(env PageEnv) []schema.Component
}

// ActionBase holds the trigger and modal settings every kind of action
// shares. S is the concrete action type, which each method returns so
// chains keep their type (ADR-005).
type ActionBase[S any] struct {
	self S
	settings
}

func newBase[S any](self S, name string) ActionBase[S] {
	return ActionBase[S]{self: self, settings: settings{name: name}}
}

func (a *ActionBase[S]) common() *settings { return &a.settings }

// Name returns the action's name, unique among the actions beside it.
func (a *ActionBase[S]) Name() string { return a.name }

// Label sets the button's label. The default is the name in words.
func (a *ActionBase[S]) Label(label lang.Text) S {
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

// RequiresConfirmation asks the user to confirm before the action runs. An
// action with a modal form needs no confirmation: its submit button is one.
func (a *ActionBase[S]) RequiresConfirmation() S {
	a.confirm = true

	return a.self
}

// Schema gives the action a modal form. Its state reaches the handler as
// c.Data, validated, and its errors go to the error bag "action:<id>", so
// they never mark the fields of the page's own form (ADR-004).
func (a *ActionBase[S]) Schema(cs ...schema.Component) S {
	a.components = cs

	return a.self
}

// Modal opens the action in a modal, for built-in actions that link to a
// page by default, such as EditAction, and sets the modal's width.
func (a *ActionBase[S]) Modal(width ...Width) S {
	a.modal = true
	if len(width) > 0 {
		a.width = width[0]
	}

	return a.self
}

// SlideOver opens the action's modal as a sheet from the side of the
// screen.
func (a *ActionBase[S]) SlideOver() S {
	a.modal = true
	a.slideOver = true

	return a.self
}

// ConfirmClose asks the user before closing the modal with unsaved input.
func (a *ActionBase[S]) ConfirmClose() S {
	a.confirmClose = true

	return a.self
}

// ViewOnly makes the modal show information only: it has no submit button,
// and the action cannot be run.
func (a *ActionBase[S]) ViewOnly() S {
	a.viewOnly = true

	return a.self
}

// ModalHeading sets the modal's heading.
func (a *ActionBase[S]) ModalHeading(text lang.Text) S {
	a.modalHeading = text

	return a.self
}

// ModalDescription sets the text under the modal's heading.
func (a *ActionBase[S]) ModalDescription(text lang.Text) S {
	a.modalDescription = text

	return a.self
}

// ModalSubmitLabel sets the label of the modal's submit button.
func (a *ActionBase[S]) ModalSubmitLabel(text lang.Text) S {
	a.modalSubmitLabel = text

	return a.self
}

// ModalCancelLabel sets the label of the modal's cancel button.
func (a *ActionBase[S]) ModalCancelLabel(text lang.Text) S {
	a.modalCancelLabel = text

	return a.self
}

// ModalFooterActions adds actions to the modal's footer. They open on top
// of this one, and their handlers read this modal's state as c.Parent.Data.
// A record action among them runs on this action's record.
func (a *ActionBase[S]) ModalFooterActions(as ...Any) S {
	a.footer = as

	return a.self
}

// RateLimit lets each user run the action at most perMinute times a
// minute. Further runs are refused with a notification.
func (a *ActionBase[S]) RateLimit(perMinute int) S {
	a.rateLimit = perMinute

	return a.self
}

// DeepLinkable lets ?action=<id>&record=<key> open the action's modal when
// the page loads. A deep link never runs the action. It is opt-in, since a
// URL naming an action and a record ends up in browser history and logs.
func (a *ActionBase[S]) DeepLinkable() S {
	a.deepLinkable = true

	return a.self
}

// SuccessNotification sets the notification shown after the action ran.
func (a *ActionBase[S]) SuccessNotification(n notify.Notification) S {
	a.success = &n

	return a.self
}

// FailureNotification sets the notification shown when the handler returns
// an error that is not a validation error or a refusal.
func (a *ActionBase[S]) FailureNotification(n notify.Notification) S {
	a.failure = &n

	return a.self
}

// SuccessRedirect sends the user to url after the action ran.
func (a *ActionBase[S]) SuccessRedirect(url string) S {
	a.successRedirect = url

	return a.self
}

// node renders the action's button with ID id. modal says whether the
// action opens a modal form, which built-ins decide per resource.
func (s *settings) node(id, kind string, modal bool) wire.Node {
	props := wire.ActionProps{
		Name:                 s.name,
		Label:                string(s.labelText()),
		Icon:                 string(s.icon),
		Color:                string(s.colorName()),
		Kind:                 kind,
		RequiresConfirmation: s.confirm && !modal,
		ModalHeading:         string(s.modalHeading),
		ModalDescription:     string(s.modalDescription),
		ModalSubmitLabel:     string(s.modalSubmitLabel),
		DeepLinkable:         s.deepLinkable && kind == "run",
		TableQuery:           s.job != nil && s.job.Kind == ExportJob,
	}
	if modal && kind == "run" {
		props.Modal = &wire.ActionModal{
			Heading:      string(s.modalHeading),
			Description:  string(s.modalDescription),
			Width:        string(s.widthName()),
			SlideOver:    s.slideOver,
			SubmitLabel:  string(s.submitLabel()),
			CancelLabel:  string(s.cancelLabel()),
			ConfirmClose: s.confirmClose,
			Danger:       s.colorName() == theme.Danger,
		}
	}

	return wire.Node{ID: id, Type: "action", Props: props}
}

// hasForm reports whether the action has a modal form of its own, or
// footer actions to show in one.
func (s *settings) hasForm() bool {
	return len(s.components) > 0 || s.schemaFor != nil || len(s.footer) > 0 || s.viewOnly
}

func (s *settings) submitLabel() lang.Text {
	switch {
	case s.viewOnly:
		return ""
	case s.modalSubmitLabel != "":
		return s.modalSubmitLabel
	}

	return s.labelText()
}

func (s *settings) cancelLabel() lang.Text {
	if s.modalCancelLabel != "" {
		return s.modalCancelLabel
	}
	if s.viewOnly {
		return lang.Key("actions.close")
	}

	return lang.Key("actions.cancel")
}

func (s *settings) widthName() Width {
	if s.width != "" {
		return s.width
	}
	if s.slideOver {
		return Medium
	}

	return Large
}

// notification returns what to show after a successful run: the handler's,
// else the action's, else fallback.
func (s *settings) notification(c Context, fallback notify.Notification) notify.Notification {
	if n, ok := c.Notification(); ok {
		return n
	}
	if s.success != nil {
		return *s.success
	}

	return fallback
}

func (s *settings) labelText() lang.Text {
	if s.label != "" {
		return s.label
	}

	return lang.Text(schema.Headline(s.name))
}

func (s *settings) colorName() theme.Color {
	if s.color != "" {
		return s.color
	}

	return theme.Primary
}

// reason returns the reason a denial gives the user, such as "Unfeature
// the post before deleting it.", or "" for any other error. An action
// denied with a reason is shown disabled, with the reason, so the user
// knows why; any other refusal hides it.
func reason(err error) string {
	var d *auth.Denial
	if errors.As(err, &d) && d.StatusCode() == http.StatusForbidden {
		return d.Message
	}

	return ""
}

// disable marks an action's node as shown but not runnable, and says why.
func disable(node wire.Node, why string) wire.Node {
	props := node.Props.(wire.ActionProps)
	props.Disabled, props.Tooltip = true, why
	node.Props = props

	return node
}
