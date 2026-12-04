package action

import (
	"fmt"
	"iter"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// BulkAction is an action on the records selected in a table.
type BulkAction[T any] struct {
	ActionBase[*BulkAction[T]]
	authorize     func(c Context) error
	authorizeEach bool
	chunk         int
	keep          bool
	handle        func(c Context, recs []T) error
}

// Authorize sets a check that must pass before the action is shown or run.
// For DeleteBulkAction it replaces the resource's DeleteAny check.
func (a *BulkAction[T]) Authorize(fn func(c Context) error) *BulkAction[T] {
	a.authorize = fn

	return a
}

// AuthorizeEach also checks each selected record, and skips those the user
// may not change: the resource's Delete ability for DeleteBulkAction, and
// its Update ability for other bulk actions. The notification says how many
// were skipped.
func (a *BulkAction[T]) AuthorizeEach() *BulkAction[T] {
	a.authorizeEach = true

	return a
}

// Chunked processes the selection in chunks of size records, ordered by
// key, so Handle is called once per chunk. A chunked action may run on any
// number of records; others refuse a selection over the panel's bulk limit.
func (a *BulkAction[T]) Chunked(size int) *BulkAction[T] {
	a.chunk = size

	return a
}

// KeepSelection keeps the records selected after the action succeeds.
func (a *BulkAction[T]) KeepSelection() *BulkAction[T] {
	a.keep = true

	return a
}

// Handle sets the code the action runs on the selected records.
func (a *BulkAction[T]) Handle(fn func(c Context, recs []T) error) *BulkAction[T] {
	a.handle = fn

	return a
}

// Check reports a bulk action with nothing to run.
func (a *BulkAction[T]) Check() error {
	if len(a.footer) > 0 {
		return fmt.Errorf("action %q: bulk actions can't have footer actions", a.Name())
	}
	if a.builtin != remove && a.handle == nil && (a.job == nil || a.job.Kind == BulkJob) {
		return fmt.Errorf("action %q has no Handle", a.Name())
	}

	return nil
}

// ChunkSize returns the size of the action's chunks, or 0 when it handles
// the whole selection at once.
func (a *BulkAction[T]) ChunkSize() int { return a.chunk }

// Node renders the action's button with ID id, and reports false when the
// user may not run it.
func (a *BulkAction[T]) Node(c Context, id string, env Env[T]) (wire.Node, bool) {
	if err := a.allowed(c, env); err != nil {
		if why := reason(err); why != "" {
			return disable(a.node(id, "run", false), why), true
		}
		return wire.Node{}, false
	}
	node := a.node(id, "run", a.hasForm())
	props := node.Props.(wire.ActionProps)
	props.DeselectAfter = !a.keep
	node.Props = props

	return node, true
}

// Allowed checks whether the user may run the action at all, before any
// record is loaded. The error's status is 403.
func (a *BulkAction[T]) Allowed(c Context, env Env[T]) error { return a.allowed(c, env) }

// Fill returns the modal form's starting state: its fields' defaults.
func (a *BulkAction[T]) Fill(_ Context, defaults schema.State) (schema.State, error) {
	return defaults, nil
}

// Run runs the action over the selected records, which chunks yields, and
// returns the notification to show. Call Allowed first.
func (a *BulkAction[T]) Run(c Context, env Env[T], chunks iter.Seq2[[]T, error]) (notify.Notification, error) {
	total, skipped := 0, 0
	for recs, err := range chunks {
		if err != nil {
			return notify.Notification{}, err
		}
		n, err := a.RunChunk(c, env, recs)
		if err != nil {
			return notify.Notification{}, err
		}
		total += len(recs)
		skipped += n
	}

	return a.Outcome(c, total, skipped), nil
}

// RunChunk runs the action on one chunk of the selection, and returns how
// many records it skipped because the user may not change them
// (AuthorizeEach).
func (a *BulkAction[T]) RunChunk(c Context, env Env[T], recs []T) (skipped int, err error) {
	if a.authorizeEach {
		allowed := recs[:0:0]
		for i := range recs {
			if a.allowedFor(c, env, &recs[i]) == nil {
				allowed = append(allowed, recs[i])
			}
		}
		skipped = len(recs) - len(allowed)
		recs = allowed
	}
	if len(recs) == 0 {
		return skipped, nil
	}

	return skipped, a.runOn(c, env, recs)
}

// Outcome returns the notification for a run over total records, of which
// skipped were skipped.
func (a *BulkAction[T]) Outcome(c Context, total, skipped int) notify.Notification {
	if skipped > 0 && skipped == total {
		return notify.Warning(lang.Key("actions.bulk.nothing-changed.title")).Body(lang.Key("actions.bulk.nothing-changed.body"))
	}
	fallback := notify.Success(lang.Key("notifications.done"))
	if a.builtin == remove {
		fallback = notify.Success(lang.Key("notifications.deleted"))
	}
	n := a.notification(c, fallback)
	if skipped > 0 {
		n = n.Body(lang.Key("actions.bulk.skipped", lang.Args{"skipped": skipped, "total": total}))
	}

	return n
}

func (a *BulkAction[T]) runOn(c Context, env Env[T], recs []T) error {
	if a.builtin == remove && a.handle == nil {
		for i := range recs {
			if err := env.Delete(c, &recs[i]); err != nil {
				return err
			}
		}
		return nil
	}
	if a.handle != nil {
		return a.handle(c, recs)
	}

	return nil
}

func (a *BulkAction[T]) allowed(c Context, env Env[T]) error {
	if a.authorize != nil {
		return a.authorize(c)
	}
	if a.builtin == remove {
		return env.CanDeleteAny(c)
	}

	return nil
}

func (a *BulkAction[T]) allowedFor(c Context, env Env[T], rec *T) error {
	if a.builtin == remove {
		return env.CanDelete(c, rec)
	}

	return env.CanUpdate(c, rec)
}
