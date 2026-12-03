package action

import (
	"net/http"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/theme"
)

// Factory creates actions typed by the record type T. Tables embed it, so
// t.DeleteAction() returns a *RecordAction[T] without type arguments.
type Factory[T any] struct{}

// Action returns a custom record action named name.
func (Factory[T]) Action(name string) *RecordAction[T] {
	return &RecordAction[T]{name: name}
}

// EditAction returns a link to the record's edit page, shown only when the
// user may update the record.
func (Factory[T]) EditAction() *RecordAction[T] {
	return &RecordAction[T]{name: "edit", builtin: edit, icon: icon.Pencil, color: theme.Gray}
}

// DeleteAction returns an action that deletes the record after the user
// confirms, shown only when the user may delete the record.
func (Factory[T]) DeleteAction() *RecordAction[T] {
	return &RecordAction[T]{
		name:             "delete",
		builtin:          remove,
		icon:             icon.Trash,
		color:            theme.Danger,
		confirm:          true,
		modalHeading:     "Delete record",
		modalDescription: "Are you sure you would like to do this? This can't be undone.",
		modalSubmitLabel: "Delete",
	}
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
