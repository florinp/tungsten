package resource

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/wire"
)

var errNoSelection error = &action.Error{Status: http.StatusUnprocessableEntity, Message: "Select at least one record."}

// runBulkAction runs a bulk action on the posted selection (ADR-007). The
// records are loaded through the resource's scope: listed keys outside it
// are dropped, and an "all matching" selection is the table's own query,
// parsed from the posted query string with the table's allowlist.
func (r *Resource[T]) runBulkAction(req *web.Request, c Context, t *table.Table[T], a *action.BulkAction[T], run wire.ActionRun) *web.Response {
	sel := run.Selection
	if sel == nil || !sel.All && len(sel.Keys) == 0 {
		return web.Fail(errNoSelection)
	}
	env := r.env(c)
	if err := a.Allowed(action.NewContext(req, run.Data), env); err != nil {
		return web.Fail(err)
	}

	selected := func(ctx context.Context) *model.Builder[T] {
		return r.source.WhereKeys(r.source.Builder(ctx), sel.Keys)
	}
	if sel.All {
		values, err := url.ParseQuery(sel.Query)
		if err != nil {
			return web.Fail(&table.ErrBadQuery{Message: "The selection's query is malformed."})
		}
		fields := r.source.Fields()
		q, _, err := t.Parse(values, fields)
		if err != nil {
			return web.Fail(err)
		}
		selected = func(ctx context.Context) *model.Builder[T] {
			b := t.Apply(table.Context{Context: ctx, Panel: r.host.ID()}, fields, q, r.source.Builder(ctx))
			return r.source.WhereNotKeys(b, sel.Except)
		}
	}

	if a.ChunkSize() == 0 {
		count, err := selected(req).Count(req)
		if err != nil {
			return web.Fail(err)
		}
		if limit := r.host.BulkLimit(); count > limit {
			notify.Flash(req, notify.Danger("Too many records selected").
				Body(fmt.Sprintf("This action runs on at most %d records at a time. Narrow the selection and try again.", limit)))
			return web.Back()
		}
	}

	return r.runInTransaction(req, func(ctx context.Context) (notify.Notification, error) {
		c.Context = ctx
		return a.Run(action.NewContext(ctx, run.Data), r.env(c), r.chunks(ctx, selected(ctx), a.ChunkSize()))
	})
}

// chunks yields the records b matches in key order: in chunks of size, or
// all at once when size is 0.
func (r *Resource[T]) chunks(ctx context.Context, b *model.Builder[T], size int) iter.Seq2[[]T, error] {
	if size > 0 {
		return b.ChunkByID(ctx, size)
	}

	return func(yield func([]T, error) bool) {
		yield(b.OrderBy(r.source.Fields().Key().Column).Get(ctx))
	}
}
