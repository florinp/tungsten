package resource

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/wire"
)

var errNoSelection error = &action.Error{Status: http.StatusUnprocessableEntity, Message: lang.Key("actions.bulk.none-selected")}

// runBulkAction runs a bulk action on the posted selection (ADR-007). The
// records are loaded through the resource's scope: listed keys outside it
// are dropped, and an "all matching" selection is the table's own query,
// parsed from the posted query string with the table's allowlist.
func (r *Resource[T]) runBulkAction(req *web.Request, s *stack[T], a *action.BulkAction[T]) *web.Response {
	if r.custom != nil {
		return r.runCustomBulkAction(req, s, a)
	}
	sel, t := s.sel, s.table
	selected := func(ctx context.Context) *model.Builder[T] {
		return r.source.WhereKeys(r.source.Builder(ctx), sel.Keys)
	}
	if sel.All {
		values, err := url.ParseQuery(sel.Query)
		if err != nil {
			return web.Fail(&table.ErrBadQuery{Message: lang.T(req, "tables.errors.selection-malformed")})
		}
		fields := r.source.Fields()
		q, _, err := t.Parse(req, values, fields)
		if err != nil {
			return web.Fail(err)
		}
		selected = func(ctx context.Context) *model.Builder[T] {
			b := t.Apply(table.Context{Context: ctx, Panel: r.host.ID()}, fields, q, r.source.Builder(ctx))
			return r.source.WhereNotKeys(b, sel.Except)
		}
	}

	top := s.top()
	if a.ChunkSize() == 0 {
		count, err := selected(req).Count(req)
		if err != nil {
			return web.Fail(err)
		}
		if limit := r.host.BulkLimit(); count > limit {
			notify.FlashAction(req, wire.ActionOutcome{Action: top.id, Status: wire.OutcomeFailed},
				notify.Danger(lang.Key("actions.bulk.too-many.title")).
					Body(lang.Key("actions.bulk.too-many.body", lang.Args{"limit": limit})))
			return web.Back()
		}
	}

	return r.runInTransaction(req, top, func(c action.Context) (notify.Notification, error) {
		return a.Run(c, s.env, r.chunks(c, selected(c), a.ChunkSize()))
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

// runCustomBulkAction runs a bulk action on a resource with its own
// source: listed keys are looked up one by one, and an "all matching"
// selection pages through the source with the table's parsed query.
func (r *Resource[T]) runCustomBulkAction(req *web.Request, s *stack[T], a *action.BulkAction[T]) *web.Response {
	sel, t := s.sel, s.table
	var records []T
	if sel.All {
		values, err := url.ParseQuery(sel.Query)
		if err != nil {
			return web.Fail(&table.ErrBadQuery{Message: lang.T(req, "tables.errors.selection-malformed")})
		}
		q, _, err := t.Parse(req, values, r.source.Fields())
		if err != nil {
			return web.Fail(err)
		}
		q.Simple, q.PerPage = false, 100
		for q.Page = 1; ; q.Page++ {
			page, err := r.custom.List(req, q)
			if err != nil {
				return web.Fail(err)
			}
			for _, rec := range page.Items {
				if !slices.Contains(sel.Except, r.keyOf(rec)) {
					records = append(records, rec)
				}
			}
			if !page.HasMore || len(records) > r.host.BulkLimit() {
				break
			}
		}
	} else {
		for _, key := range sel.Keys {
			rec, err := r.custom.Find(req, key)
			if db.IsNotFound(err) {
				continue
			}
			if err != nil {
				return web.Fail(err)
			}
			records = append(records, rec)
		}
	}

	top := s.top()
	if limit := r.host.BulkLimit(); len(records) > limit {
		notify.FlashAction(req, wire.ActionOutcome{Action: top.id, Status: wire.OutcomeFailed},
			notify.Danger(lang.Key("actions.bulk.too-many.title")).
				Body(lang.Key("actions.bulk.too-many.body", lang.Args{"limit": limit})))
		return web.Back()
	}

	return r.runInTransaction(req, top, func(c action.Context) (notify.Notification, error) {
		return a.Run(c, s.env, func(yield func([]T, error) bool) {
			size := a.ChunkSize()
			if size <= 0 {
				size = max(len(records), 1)
			}
			for chunk := range slices.Chunk(records, size) {
				if !yield(chunk, nil) {
					return
				}
			}
		})
	})
}
