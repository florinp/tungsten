package action

import (
	"fmt"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Action is an action with no record of its own, such as a button above a
// table, in a page's header or in a form.
type Action struct {
	ActionBase[*Action]
	url       string
	visible   func(c Context) bool
	authorize func(c Context) error
	fill      func(c Context) (schema.State, error)
	handle    func(c Context) error
}

// New returns a custom action named name, with no record.
func New(name string) *Action {
	a := &Action{}
	a.ActionBase = newBase(a, name)

	return a
}

// URL makes the action a link to url.
func (a *Action) URL(url string) *Action {
	a.url = url

	return a
}

// VisibleUsing hides the action when fn returns false. A hidden action
// cannot be run, even by a crafted request.
func (a *Action) VisibleUsing(fn func(c Context) bool) *Action {
	a.visible = fn

	return a
}

// Authorize sets a check that must pass before the action is shown or run.
func (a *Action) Authorize(fn func(c Context) error) *Action {
	a.authorize = fn

	return a
}

// FillUsing sets the modal form's starting state, on top of its fields'
// defaults. It runs on the server when the modal opens; a nested action
// can read its parent's state there, as c.Parent.Data.
func (a *Action) FillUsing(fn func(c Context) (schema.State, error)) *Action {
	a.fill = fn

	return a
}

// Handle sets the code the action runs.
func (a *Action) Handle(fn func(c Context) error) *Action {
	a.handle = fn

	return a
}

// Node renders the action's button with ID id, and reports false when the
// action is hidden from the user or the user may not run it. env may be
// nil outside resources, where built-ins are not available.
func (a *Action) Node(c Context, id string, env PageEnv) (wire.Node, bool) {
	if err := a.allowed(c, env); err != nil {
		if why := reason(err); why != "" {
			return disable(a.node(id, "run", false), why), true
		}
		return wire.Node{}, false
	}
	if a.links(env) {
		node := a.node(id, "url", false)
		props := node.Props.(wire.ActionProps)
		props.URL = a.link(env)
		if a.builtin == create && a.label == "" {
			props.Label = string(lang.Key("actions.create.label", lang.Args{"label": lang.Lower(env.Label())}))
		}
		node.Props = props
		return node, true
	}
	node := a.node(id, "run", a.opensModal(env))
	if a.builtin == create {
		props := node.Props.(wire.ActionProps)
		label := lang.Args{"label": lang.Lower(env.Label())}
		if a.label == "" {
			props.Label = string(lang.Key("actions.create.label", label))
		}
		if a.modalHeading == "" {
			props.Modal.Heading = string(lang.Key("actions.create.heading", label))
		}
		if a.modalSubmitLabel == "" {
			props.Modal.SubmitLabel = string(lang.Key("actions.create.submit"))
		}
		node.Props = props
	}

	return node, true
}

// Allowed checks again that the action is visible and allowed. A failure is
// an error whose status is 403.
func (a *Action) Allowed(c Context, env PageEnv) error { return a.allowed(c, env) }

// Fill returns the modal form's starting state: defaults, with what
// FillUsing returns on top.
func (a *Action) Fill(c Context, env PageEnv, defaults schema.State) (schema.State, error) {
	state := defaults
	if a.builtin == create {
		var err error
		if state, err = env.Defaults(c); err != nil {
			return nil, err
		}
	}
	if a.fill != nil {
		more, err := a.fill(c)
		if err != nil {
			return nil, err
		}
		for key, value := range more {
			state[key] = value
		}
	}

	return state, nil
}

// Run runs the action and returns the notification to show. Call Allowed
// first. c.Data holds the validated modal state.
func (a *Action) Run(c Context, env PageEnv) (notify.Notification, error) {
	if a.links(env) || ViewOnly(a) {
		return notify.Notification{}, ErrNotRunnable
	}

	fallback := notify.Success(lang.Key("notifications.done"))
	var err error
	switch {
	case a.handle != nil:
		err = a.handle(c)
	case a.builtin == create:
		err = env.Create(c, c.Data)
		fallback = notify.Success(lang.Key("notifications.created"))
	}
	if err != nil {
		return notify.Notification{}, err
	}

	return a.notification(c, fallback), nil
}

// Check reports an action that neither links anywhere nor runs anything.
func (a *Action) Check() error {
	if a.builtin == custom && a.url == "" && a.handle == nil && !a.viewOnly && a.job == nil {
		return fmt.Errorf("action %q has neither a URL nor Handle", a.Name())
	}

	return nil
}

func (a *Action) links(env PageEnv) bool {
	return a.builtin == create && !a.opensModal(env) || a.url != ""
}

func (a *Action) link(env PageEnv) string {
	if a.builtin == create {
		return env.CreateURL()
	}

	return a.url
}

func (a *Action) allowed(c Context, env PageEnv) error {
	if a.visible != nil && !a.visible(c) {
		return ErrHidden
	}
	if a.builtin == create {
		if env == nil {
			return ErrHidden
		}
		if err := env.CanCreate(c); err != nil {
			return err
		}
	}
	if a.authorize != nil {
		return a.authorize(c)
	}

	return nil
}
