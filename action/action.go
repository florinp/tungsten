// Package action holds actions: buttons that navigate, or that run server
// code after an optional confirmation (ADR-007).
package action

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Context is what action handlers receive. It embeds the request's context,
// so model, auth and service helpers accept it directly.
type Context struct {
	context.Context
	// Data is the state of the action's modal form: validated, and limited
	// to the form's fields, when the action runs.
	Data schema.State
	// Parent is the context of the action whose modal opened this one, or
	// nil. Its Data is the parent modal's state as the browser holds it,
	// limited to the parent form's fields but not validated.
	Parent *Context
	// Record is the record the action is on, as a pointer to the resource's
	// record type, or nil. Actions without a record of their own see the
	// record of the page they are on, or of the action under them.
	Record any
	run    *outcome
}

// NewContext returns the context an action runs in. The framework calls it.
func NewContext(ctx context.Context, data schema.State) Context {
	if data == nil {
		data = schema.State{}
	}

	return Context{Context: ctx, Data: data, run: &outcome{}}
}

// Notify replaces the action's success notification with n. After Halt or
// Cancel, n is shown instead of nothing.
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

// Redirect sends the user to url after the action ran.
func (c Context) Redirect(url string) {
	c.run.redirect = url
}

// RedirectURL returns the URL the handler set with Redirect, or "".
func (c Context) RedirectURL() string {
	if c.run == nil {
		return ""
	}

	return c.run.redirect
}

// CancelParents closes the modals under this action too, when it succeeds.
func (c Context) CancelParents() {
	c.run.cancelParents = true
}

// CancelsParents reports whether the handler called CancelParents.
func (c Context) CancelsParents() bool { return c.run != nil && c.run.cancelParents }

// Halt stops the action and keeps its modal open. Return its result from
// the handler. The transaction is rolled back, unless Commit is passed.
func (c Context) Halt(opts ...HaltOption) error {
	return &Interrupt{Status: wire.OutcomeHalted, Commit: slices.Contains(opts, Commit)}
}

// Cancel stops the action, rolls the transaction back and closes the
// modal. Return its result from the handler.
func (c Context) Cancel() error {
	return &Interrupt{Status: wire.OutcomeCancelled}
}

// HaltOption changes what Halt does.
type HaltOption int

// Commit keeps what the handler wrote before it halted.
const Commit HaltOption = 1

// Interrupt is the error Halt and Cancel return.
type Interrupt struct {
	Status wire.OutcomeStatus
	Commit bool
}

func (i *Interrupt) Error() string { return "action " + string(i.Status) }

// Interrupted returns the Interrupt in err's chain, if any.
func Interrupted(err error) (*Interrupt, bool) {
	return errors.AsType[*Interrupt](err)
}

type outcome struct {
	notification  *notify.Notification
	redirect      string
	cancelParents bool
}

// PageEnv is what actions without a record need from the resource whose
// page shows them. The framework implements it.
type PageEnv interface {
	// Simple reports whether the resource creates and edits records in
	// modals rather than on pages.
	Simple() bool
	// Label is the resource's singular label, such as "Post".
	Label() lang.Text
	ListURL() string
	CreateURL() string
	CanCreate(ctx context.Context) error
	// Form returns the resource's form.
	Form() *schema.Schema
	// Infolist returns the resource's infolist, or nil when it has none.
	Infolist() *schema.Schema
	// HasViewPage reports whether records have view pages.
	HasViewPage() bool
	// Defaults returns the create form's starting state.
	Defaults(ctx context.Context) (schema.State, error)
	// Create saves a new record from a validated create form state.
	Create(ctx context.Context, state schema.State) error
}

// Env is what record and bulk actions need from the resource that shows
// them: its URLs, how to save and delete a record, and whether the user
// may. The framework implements it.
type Env[T any] interface {
	PageEnv
	EditURL(rec T) string
	// ViewURL returns the URL of rec's view page, or "" when there is none.
	ViewURL(rec T) string
	// RecordTitle names rec for people, as the record's page does.
	RecordTitle(rec T) string
	// State returns rec's edit form state.
	State(ctx context.Context, rec T) (schema.State, error)
	// Update saves a validated edit form state to rec.
	Update(ctx context.Context, rec *T, state schema.State) error
	Delete(ctx context.Context, rec *T) error
	// OnRecordPage reports whether the actions are on the record's own
	// page, which deleting the record leaves.
	OnRecordPage() bool
	CanView(ctx context.Context, rec *T) error
	CanUpdate(ctx context.Context, rec *T) error
	CanDelete(ctx context.Context, rec *T) error
	CanDeleteAny(ctx context.Context) error
}

type builtin int

const (
	custom builtin = iota
	create
	edit
	view
	remove
	forceDelete
	restore
)

// opensModal reports whether an action shows a modal form: built-ins
// that link to a page do so only for simple resources or when Modal was
// called. View links to the view page when there is one.
func (s *settings) opensModal(env PageEnv) bool {
	switch s.builtin {
	case create, edit:
		return s.modal || env != nil && env.Simple()
	case view:
		return s.modal || env == nil || env.Simple() || !env.HasViewPage()
	case remove, forceDelete, restore:
		return false
	}

	return s.hasForm()
}

// operation returns the schema operation of the action's modal form.
func (s *settings) operation() schema.Operation {
	switch s.builtin {
	case create:
		return schema.Create
	case edit:
		return schema.Edit
	case view:
		return schema.View
	}

	return schema.Operation(s.name)
}

// ModalSchema returns the schema of a's modal form, and the operation it
// is filled for, or false when a has no modal form. Built-in create and
// edit use the resource's form; view uses its infolist, or when it has
// none, its form with every field disabled.
func ModalSchema(a Any, env PageEnv) (*schema.Schema, schema.Operation, bool) {
	s := a.common()
	if !s.opensModal(env) {
		return nil, "", false
	}
	switch s.builtin {
	case view:
		if infolist := env.Infolist(); infolist != nil {
			return infolist, s.operation(), true
		}
		return env.Form(), s.operation(), true
	case create, edit:
		return env.Form(), s.operation(), true
	}

	if s.schemaFor != nil {
		return schema.New("action").Components(s.schemaFor(env)...), s.operation(), true
	}

	return schema.New("action").Components(s.components...), s.operation(), true
}

// Footer returns the actions a's modal offers in its footer.
func Footer(a Any) []Any { return a.common().footer }

// FindFooter returns the footer action of a named name.
func FindFooter(a Any, name string) (Any, bool) {
	for _, child := range a.common().footer {
		if child.Name() == name {
			return child, true
		}
	}

	return nil, false
}

// RateLimit returns how many times a minute each user may run a, or 0 for
// no limit.
func RateLimit(a Any) int { return a.common().rateLimit }

// FailureNotification returns the notification to show when a's handler
// fails.
func FailureNotification(a Any) notify.Notification {
	if n := a.common().failure; n != nil {
		return *n
	}

	return notify.Danger(lang.Key("actions.failed.title")).Body(lang.Key("actions.failed.body"))
}

// SuccessRedirect returns where to send the user after a ran: the
// handler's Redirect, else the action's SuccessRedirect, else "".
func SuccessRedirect(a Any, c Context) string {
	if url := c.RedirectURL(); url != "" {
		return url
	}

	return a.common().successRedirect
}

// ViewOnly reports whether a only shows information and cannot be run.
func ViewOnly(a Any) bool {
	s := a.common()

	return s.viewOnly
}

// ChildID returns the node ID of the footer action named name of the action
// with ID parent.
func ChildID(parent, name string) string { return parent + "/" + name }

// Check reports mistakes in a and its footer actions, such as a built-in
// that is only a placeholder.
func Check(a Any) error {
	var errs []error
	s := a.common()
	switch s.builtin {
	case forceDelete, restore:
		errs = append(errs, fmt.Errorf("action %q needs soft deletes, which the ORM does not support yet", s.name))
	}
	if checker, ok := a.(interface{ Check() error }); ok {
		if err := checker.Check(); err != nil {
			errs = append(errs, err)
		}
	}
	seen := map[string]bool{}
	for _, child := range s.footer {
		if _, ok := child.(*Action); !ok && !isRecordAction(child) {
			errs = append(errs, fmt.Errorf("action %q: footer action %q must be an *action.Action or a record action", s.name, child.Name()))
		}
		if seen[child.Name()] {
			errs = append(errs, fmt.Errorf("action %q has two footer actions named %q", s.name, child.Name()))
		}
		seen[child.Name()] = true
		if err := Check(child); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// recordAction is implemented by *RecordAction[T] for every T.
type recordAction interface {
	Any
	onRecord()
}

func isRecordAction(a Any) bool {
	_, ok := a.(recordAction)

	return ok
}

// RecordAction is an action on one record of type T, such as a table row's
// Delete button, or a header action on a record's edit page.
type RecordAction[T any] struct {
	ActionBase[*RecordAction[T]]
	url       func(rec T) string
	visible   func(rec T) bool
	disabled  func(rec T) bool
	authorize func(c Context, rec *T) error
	fill      func(c Context, rec *T) (schema.State, error)
	handle    func(c Context, rec *T) error
}

func (a *RecordAction[T]) onRecord() {}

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

// DisabledUsing shows the action greyed out on records for which fn
// returns true. A disabled action cannot be run either.
func (a *RecordAction[T]) DisabledUsing(fn func(rec T) bool) *RecordAction[T] {
	a.disabled = fn

	return a
}

// Authorize sets a check that must pass, for each record, before the action
// is shown or run.
func (a *RecordAction[T]) Authorize(fn func(c Context, rec *T) error) *RecordAction[T] {
	a.authorize = fn

	return a
}

// FillUsing sets the modal form's starting state, on top of its fields'
// defaults. It runs on the server when the modal opens.
func (a *RecordAction[T]) FillUsing(fn func(c Context, rec *T) (schema.State, error)) *RecordAction[T] {
	a.fill = fn

	return a
}

// Handle sets the code the action runs.
func (a *RecordAction[T]) Handle(fn func(c Context, rec *T) error) *RecordAction[T] {
	a.handle = fn

	return a
}

// Check reports an action that neither links anywhere nor runs anything.
func (a *RecordAction[T]) Check() error {
	if a.builtin == custom && a.url == nil && a.handle == nil && !a.viewOnly {
		return fmt.Errorf("action %q has neither a URL nor Handle", a.Name())
	}

	return nil
}

func (a *RecordAction[T]) links(env Env[T]) bool {
	return (a.builtin == edit || a.builtin == view) && !a.opensModal(env) || a.url != nil
}

// Node renders the action's button with ID id. Per-record state, such as
// the URL and visibility, travels in each row (Row).
func (a *RecordAction[T]) Node(id string, env Env[T]) wire.Node {
	if a.links(env) {
		return a.node(id, "url", false)
	}
	node := a.node(id, "run", a.opensModal(env))
	if a.modalHeading != "" {
		return node
	}
	props := node.Props.(wire.ActionProps)
	label := lang.Args{"label": lang.Lower(env.Label())}
	switch {
	case a.builtin == remove:
		props.ModalHeading = string(lang.Key("actions.delete.heading", label))
	case props.Modal != nil && a.builtin == edit:
		props.Modal.Heading = string(lang.Key("actions.edit.heading", label))
	case props.Modal != nil && a.builtin == view:
		props.Modal.Heading = string(lang.Key("actions.view.heading", label))
	}
	node.Props = props

	return node
}

// PageNode renders the action's button for the page of rec, with the URL
// set, and reports false when the action is hidden for rec or the user may
// not run it.
func (a *RecordAction[T]) PageNode(c Context, id string, env Env[T], rec T) (wire.Node, bool) {
	row, ok := a.Row(c, env, rec)
	if !ok || row.Disabled && row.Tooltip == "" {
		return wire.Node{}, false
	}
	node := a.Node(id, env)
	if row.Tooltip != "" {
		return disable(node, row.Tooltip), true
	}
	props := node.Props.(wire.ActionProps)
	props.URL = row.URL
	node.Props = props

	return node, true
}

// Row returns the action's state for rec, and false when the action is
// hidden for rec or the user may not run it.
func (a *RecordAction[T]) Row(ctx context.Context, env Env[T], rec T) (wire.RowAction, bool) {
	c, ok := ctx.(Context)
	if !ok {
		c = NewContext(ctx, nil)
	}
	if err := a.allowed(c, env, &rec); err != nil {
		if why := reason(err); why != "" {
			return wire.RowAction{Disabled: true, Tooltip: why}, true
		}
		return wire.RowAction{}, false
	}

	row := wire.RowAction{Disabled: a.disabled != nil && a.disabled(rec)}
	switch {
	case a.url != nil:
		row.URL = a.url(rec)
	case a.links(env) && a.builtin == view:
		row.URL = env.ViewURL(rec)
	case a.links(env):
		row.URL = env.EditURL(rec)
	}

	return row, true
}

// Allowed checks again that the action is visible, enabled and allowed for
// rec. A failure is an error whose status is 403.
func (a *RecordAction[T]) Allowed(c Context, env Env[T], rec *T) error {
	if err := a.allowed(c, env, rec); err != nil {
		return err
	}
	if a.disabled != nil && a.disabled(*rec) {
		return ErrHidden
	}

	return nil
}

// Fill returns the modal form's starting state for rec: the fields'
// defaults, the record's state for built-in edit and view, and what
// FillUsing returns on top.
func (a *RecordAction[T]) Fill(c Context, env Env[T], rec *T, defaults schema.State) (schema.State, error) {
	state := defaults
	if a.builtin == edit || a.builtin == view {
		var err error
		if state, err = env.State(c, *rec); err != nil {
			return nil, err
		}
	}
	if a.fill != nil {
		more, err := a.fill(c, rec)
		if err != nil {
			return nil, err
		}
		for key, value := range more {
			state[key] = value
		}
	}

	return state, nil
}

// Run runs the action on rec and returns the notification to show. Call
// Allowed first. c.Data holds the validated modal state.
func (a *RecordAction[T]) Run(c Context, env Env[T], rec *T) (notify.Notification, error) {
	if a.links(env) || ViewOnly(a) || a.builtin == forceDelete || a.builtin == restore {
		return notify.Notification{}, ErrNotRunnable
	}

	fallback := notify.Success(lang.Key("notifications.done"))
	var err error
	switch {
	case a.handle != nil:
		err = a.handle(c, rec)
	case a.builtin == remove:
		// The record is named before it is gone.
		fallback = notify.Success(lang.Key("notifications.deleted")).Body(lang.Text(env.RecordTitle(*rec)))
		err = env.Delete(c, rec)
		if err == nil && env.OnRecordPage() && c.RedirectURL() == "" {
			c.Redirect(env.ListURL())
		}
	case a.builtin == edit:
		err = env.Update(c, rec, c.Data)
		fallback = notify.Success(lang.Key("notifications.saved")).Body(lang.Text(env.RecordTitle(*rec)))
	}
	if err != nil {
		return notify.Notification{}, err
	}

	return a.notification(c, fallback), nil
}

func (a *RecordAction[T]) allowed(c Context, env Env[T], rec *T) error {
	if a.visible != nil && !a.visible(*rec) {
		return ErrHidden
	}
	var err error
	switch a.builtin {
	case edit:
		err = env.CanUpdate(c, rec)
	case view:
		err = env.CanView(c, rec)
	case remove, forceDelete, restore:
		err = env.CanDelete(c, rec)
	}
	if err != nil {
		return err
	}
	if a.authorize != nil {
		return a.authorize(c, rec)
	}

	return nil
}

// Holder is a schema component that holds actions, such as layout.Actions.
type Holder interface {
	HeldActions() []*Action
}
