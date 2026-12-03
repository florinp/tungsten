// Package action holds actions: buttons that navigate, or that run server
// code after an optional confirmation (ADR-007).
package action

import (
	"context"

	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Context is what action handlers receive. It embeds the request's context,
// so model, auth and service helpers accept it directly.
type Context struct {
	context.Context
	// Data is the state of the action's modal form.
	Data schema.State
	run  *outcome
}

// NewContext returns the context an action runs in. The framework calls it.
func NewContext(ctx context.Context, data schema.State) Context {
	return Context{Context: ctx, Data: data, run: &outcome{}}
}

// Notify replaces the action's success notification with n.
func (c Context) Notify(n notify.Notification) {
	c.run.notification = &n
}

// Notification returns the notification the handler set with Notify.
func (c Context) Notification() (notify.Notification, bool) {
	if c.run == nil || c.run.notification == nil {
		return notify.Notification{}, false
	}

	return *c.run.notification, true
}

type outcome struct {
	notification *notify.Notification
}

// PageEnv is what actions without a record need from the page that shows
// them. The framework implements it.
type PageEnv interface {
	CreateURL() string
	CanCreate(ctx context.Context) error
}

// Env is what record and bulk actions need from the resource that shows
// them: the URL of a record's edit page, how to delete a record, and
// whether the user may. The framework implements it.
type Env[T any] interface {
	PageEnv
	EditURL(rec T) string
	Delete(ctx context.Context, rec *T) error
	CanUpdate(ctx context.Context, rec *T) error
	CanDelete(ctx context.Context, rec *T) error
	CanDeleteAny(ctx context.Context) error
}

type builtin int

const (
	custom builtin = iota
	create
	edit
	remove
)

// RecordAction is an action on one record of type T, such as a table row's
// Delete button.
type RecordAction[T any] struct {
	ActionBase[*RecordAction[T]]
	builtin   builtin
	url       func(rec T) string
	visible   func(rec T) bool
	authorize func(c Context, rec *T) error
	handle    func(c Context, rec *T) error
}

// URL makes the action a link to the URL fn returns for each record.
func (a *RecordAction[T]) URL(fn func(rec T) string) *RecordAction[T] {
	a.url = fn

	return a
}

// VisibleUsing hides the action on records for which fn returns false. A
// hidden action cannot be run, even by a crafted request.
func (a *RecordAction[T]) VisibleUsing(fn func(rec T) bool) *RecordAction[T] {
	a.visible = fn

	return a
}

// Authorize sets a check that must pass, for each record, before the action
// is shown or run.
func (a *RecordAction[T]) Authorize(fn func(c Context, rec *T) error) *RecordAction[T] {
	a.authorize = fn

	return a
}

// Handle sets the code the action runs.
func (a *RecordAction[T]) Handle(fn func(c Context, rec *T) error) *RecordAction[T] {
	a.handle = fn

	return a
}

// Node renders the action's button for a component whose ID is parent.
func (a *RecordAction[T]) Node(parent string) wire.Node {
	kind := "run"
	if a.builtin == edit || a.url != nil {
		kind = "url"
	}

	return a.node(parent, kind)
}

// Row returns the action's state for rec, and false when the action is
// hidden for rec or the user may not run it.
func (a *RecordAction[T]) Row(ctx context.Context, env Env[T], rec T) (wire.RowAction, bool) {
	if err := a.allowed(NewContext(ctx, nil), env, &rec); err != nil {
		return wire.RowAction{}, false
	}

	row := wire.RowAction{}
	switch {
	case a.builtin == edit:
		row.URL = env.EditURL(rec)
	case a.url != nil:
		row.URL = a.url(rec)
	}

	return row, true
}

// Run checks again that the action is visible and allowed for rec, then runs
// it and returns the notification to show. A visibility or authorization
// failure is returned as an error whose status is 403.
func (a *RecordAction[T]) Run(c Context, env Env[T], rec *T) (notify.Notification, error) {
	if a.builtin == edit || a.url != nil {
		return notify.Notification{}, ErrNotRunnable
	}
	if err := a.allowed(c, env, rec); err != nil {
		return notify.Notification{}, err
	}

	var err error
	switch {
	case a.builtin == remove && a.handle == nil:
		err = env.Delete(c, rec)
	case a.handle != nil:
		err = a.handle(c, rec)
	}
	if err != nil {
		return notify.Notification{}, err
	}

	fallback := "Done"
	if a.builtin == remove {
		fallback = "Deleted"
	}

	return a.notification(c, notify.Success(fallback)), nil
}

func (a *RecordAction[T]) allowed(c Context, env Env[T], rec *T) error {
	if a.visible != nil && !a.visible(*rec) {
		return ErrHidden
	}
	switch a.builtin {
	case edit:
		if err := env.CanUpdate(c, rec); err != nil {
			return err
		}
	case remove:
		if err := env.CanDelete(c, rec); err != nil {
			return err
		}
	}
	if a.authorize != nil {
		return a.authorize(c, rec)
	}

	return nil
}
