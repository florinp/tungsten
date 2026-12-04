package resource

import (
	"net/http"
	"net/url"
	"slices"

	"go.laravel.com/web"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/wire"
)

// maxReorder is the most rows one reorder request may name: a page.
const maxReorder = 500

var errReorderDenied = &web.Error{Status: http.StatusForbidden, Message: "This action is unauthorized."}

// Reorder answers the reorder endpoint: it puts the list table's rows with
// keys in that order, after the panel has verified the page signature.
// The user needs the ViewAny and Reorder abilities, and every key must be
// a record the table's tab shows within the resource's scope and tenant;
// otherwise nothing changes (404). The positions are written in one
// transaction (data.Models.Reorder).
func (r *Resource[T]) Reorder(req *web.Request, rr wire.ReorderRequest) *web.Response {
	c := Context{Context: req, Panel: r.host.ID(), Page: ListPage}
	if rr.Route != r.routeName("index") || r.relation != nil {
		return web.Fail(errUnknownAction)
	}
	if err := r.can(c, ViewAny, nil); err != nil {
		return web.Fail(err)
	}
	t := r.table()
	if rr.Table != t.ID() || t.ReorderColumn() == "" {
		return web.Fail(errUnknownAction)
	}
	if err := r.can(c, Reorder, nil); err != nil {
		return web.Fail(errReorderDenied)
	}
	if len(rr.Keys) == 0 || len(rr.Keys) > maxReorder || len(slices.Compact(slices.Sorted(slices.Values(rr.Keys)))) != len(rr.Keys) {
		return web.Fail(&table.ErrBadQuery{Message: lang.T(req, "tables.errors.reorder-keys")})
	}
	values, err := url.ParseQuery(rr.Query)
	if err != nil {
		return web.Fail(&table.ErrBadQuery{Message: lang.T(req, "tables.errors.selection-malformed")})
	}
	values.Set("reorder", "1")
	values.Del("page")
	fields := r.source.Fields()
	q, _, err := t.Parse(req, values, fields)
	if err != nil {
		return web.Fail(err)
	}
	column, _ := fields.Field(t.ReorderColumn())
	if r.custom != nil {
		err = r.custom.(data.Reorderer).Reorder(req, q, column.Column, rr.Keys)
	} else {
		tc := table.Context{Context: req, Panel: r.host.ID()}
		err = r.source.Reorder(req, t.Apply(tc, fields, q, r.source.Builder(req)), column.Column, rr.Keys)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
