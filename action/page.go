package action

import (
	"fmt"

	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/wire"
)

// Action is an action with no record, such as a button above a table.
type Action struct {
	ActionBase[*Action]
	builtin   builtin
	url       string
	visible   func(c Context) bool
	authorize func(c Context) error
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

// Handle sets the code the action runs.
func (a *Action) Handle(fn func(c Context) error) *Action {
	a.handle = fn

	return a
}

// Node renders the action's button as a child of parent, and reports false
// when the action is hidden from the user or the user may not run it.
func (a *Action) Node(c Context, parent string, env PageEnv) (wire.Node, bool) {
	if a.allowed(c, env) != nil {
		return wire.Node{}, false
	}
	if a.links() {
		node := a.node(parent, "url")
		props := node.Props.(wire.ActionProps)
		props.URL = a.link(env)
		node.Props = props
		return node, true
	}

	return a.node(parent, "run"), true
}

// Run checks again that the action is visible and allowed, then runs it and
// returns the notification to show. A visibility or authorization failure
// is returned as an error whose status is 403.
func (a *Action) Run(c Context, env PageEnv) (notify.Notification, error) {
	if a.links() {
		return notify.Notification{}, ErrNotRunnable
	}
	if err := a.allowed(c, env); err != nil {
		return notify.Notification{}, err
	}
	if a.handle != nil {
		if err := a.handle(c); err != nil {
			return notify.Notification{}, err
		}
	}

	return a.notification(c, notify.Success("Done")), nil
}

// Check reports an action that neither links anywhere nor runs anything.
func (a *Action) Check() error {
	if !a.links() && a.handle == nil {
		return fmt.Errorf("header action %q has neither a URL nor Handle", a.Name())
	}

	return nil
}

func (a *Action) links() bool { return a.builtin == create || a.url != "" }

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
		if err := env.CanCreate(c); err != nil {
			return err
		}
	}
	if a.authorize != nil {
		return a.authorize(c)
	}

	return nil
}
