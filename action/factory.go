package action

import (
	"context"
	"net/http"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/theme"
)

// Factory creates actions typed by the record type T. Tables embed it, so
// t.DeleteAction() returns a *RecordAction[T] without type arguments, and
// resources pass one to HeaderActions.
type Factory[T any] struct{}

// Action returns a custom record action named name.
func (Factory[T]) Action(name string) *RecordAction[T] {
	a := &RecordAction[T]{}
	a.ActionBase = newBase(a, name)

	return a
}

// PageAction returns a custom action named name, with no record.
func (Factory[T]) PageAction(name string) *Action { return New(name) }

// EditAction returns a link to the record's edit page, shown only when the
// user may update the record. For simple resources, or after Modal or
// SlideOver, it edits the record in a modal with the resource's form.
func (f Factory[T]) EditAction() *RecordAction[T] {
	a := f.Action("edit").
		Label(lang.Key("actions.edit.label")).
		Icon(icon.Pencil).
		Color(theme.Gray).
		ModalSubmitLabel(lang.Key("actions.edit.submit"))
	a.builtin = edit

	return a
}

// ViewAction shows the record in a modal, with the resource's form
// read-only, when the user may view the record.
func (f Factory[T]) ViewAction() *RecordAction[T] {
	a := f.Action("view").Label(lang.Key("actions.view.label")).Icon(icon.Eye).Color(theme.Gray).ViewOnly()
	a.builtin = view

	return a
}

// DeleteAction returns an action that deletes the record after the user
// confirms, shown only when the user may delete the record. On the
// record's own page it then goes to the list.
func (f Factory[T]) DeleteAction() *RecordAction[T] {
	a := f.Action("delete").
		Label(lang.Key("actions.delete.label")).
		Icon(icon.Trash).
		Color(theme.Danger).
		RequiresConfirmation().
		ModalDescription(lang.Key("actions.delete.description")).
		ModalSubmitLabel(lang.Key("actions.delete.submit"))
	a.builtin = remove

	return a
}

// ForceDeleteAction is a placeholder for deleting a soft-deleted record for
// good. The ORM has no soft deletes yet, so a panel that uses it fails to
// start.
func (f Factory[T]) ForceDeleteAction() *RecordAction[T] {
	a := f.Action("force_delete").Icon(icon.Trash).Color(theme.Danger).RequiresConfirmation()
	a.builtin = forceDelete

	return a
}

// RestoreAction is a placeholder for restoring a soft-deleted record. The
// ORM has no soft deletes yet, so a panel that uses it fails to start.
func (f Factory[T]) RestoreAction() *RecordAction[T] {
	a := f.Action("restore").RequiresConfirmation()
	a.builtin = restore

	return a
}

// BulkAction returns a custom bulk action named name.
func (Factory[T]) BulkAction(name string) *BulkAction[T] {
	a := &BulkAction[T]{}
	a.ActionBase = newBase(a, name)

	return a
}

// DeleteBulkAction returns an action that deletes the selected records
// after the user confirms, one by one so model hooks run, in one
// transaction. It is shown only when the user may delete any record
// (DeleteAny); add AuthorizeEach to check each record too.
func (f Factory[T]) DeleteBulkAction() *BulkAction[T] {
	a := f.BulkAction("delete").
		Label(lang.Key("actions.delete-bulk.label")).
		Icon(icon.Trash).
		Color(theme.Danger).
		RequiresConfirmation().
		ModalHeading(lang.Key("actions.delete-bulk.heading")).
		ModalDescription(lang.Key("actions.delete.description")).
		ModalSubmitLabel(lang.Key("actions.delete.submit"))
	a.builtin = remove

	return a
}

// CreateAction returns a link to the resource's create page, shown only
// when the user may create records. For simple resources, or after Modal
// or SlideOver, it creates the record in a modal with the resource's form.
func (Factory[T]) CreateAction() *Action {
	a := New("create").Icon(icon.Plus)
	a.builtin = create

	return a
}

// Error is an action failure with an HTTP status. Error returns the
// message in English, since it has no request to take a locale from.
type Error struct {
	Status  int
	Message lang.Text
}

func (e *Error) Error() string   { return e.Message.Resolve(context.Background()) }
func (e *Error) StatusCode() int { return e.Status }

var (
	// ErrHidden is returned when an action is run on a record it is hidden
	// for.
	ErrHidden error = &Error{Status: http.StatusForbidden, Message: lang.Key("actions.unavailable")}
	// ErrNotRunnable is returned when a URL action is posted to the action
	// endpoint.
	ErrNotRunnable error = &Error{Status: http.StatusForbidden, Message: lang.Key("actions.not-runnable")}
)
