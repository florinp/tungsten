package action

import (
	"net/http"

	"github.com/florinp/tungsten/icon"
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
	a := f.Action("edit").Icon(icon.Pencil).Color(theme.Gray).ModalSubmitLabel("Save changes")
	a.builtin = edit

	return a
}

// ViewAction shows the record in a modal, with the resource's form
// read-only, when the user may view the record.
func (f Factory[T]) ViewAction() *RecordAction[T] {
	a := f.Action("view").Icon(icon.Eye).Color(theme.Gray).ViewOnly()
	a.builtin = view

	return a
}

// DeleteAction returns an action that deletes the record after the user
// confirms, shown only when the user may delete the record. On the
// record's own page it then goes to the list.
func (f Factory[T]) DeleteAction() *RecordAction[T] {
	a := f.Action("delete").
		Icon(icon.Trash).
		Color(theme.Danger).
		RequiresConfirmation().
		ModalHeading("Delete record").
		ModalDescription("Are you sure you would like to do this? This can't be undone.").
		ModalSubmitLabel("Delete")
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
		Label("Delete selected").
		Icon(icon.Trash).
		Color(theme.Danger).
		RequiresConfirmation().
		ModalHeading("Delete selected records").
		ModalDescription("Are you sure you would like to do this? This can't be undone.").
		ModalSubmitLabel("Delete")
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

// Error is an action failure with an HTTP status.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string   { return e.Message }
func (e *Error) StatusCode() int { return e.Status }

var (
	// ErrHidden is returned when an action is run on a record it is hidden
	// for.
	ErrHidden error = &Error{Status: http.StatusForbidden, Message: "This action is unavailable."}
	// ErrNotRunnable is returned when a URL action is posted to the action
	// endpoint.
	ErrNotRunnable error = &Error{Status: http.StatusForbidden, Message: "This action only links to a page."}
)
