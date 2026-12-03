package resource

import (
	"context"
	"reflect"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Options answers the options endpoint for a select that searches on the
// server. Like the other live endpoints, it authorizes the page or the
// mounted action again and walks the form with the browser's state, so
// only a field the user can see and change answers.
func (r *Resource[T]) Options(req *web.Request, o wire.OptionsRequest) *web.Response {
	if rr, _, res, ok := r.relationFor(req, o.PageRef, o.Mounted); ok {
		if res != nil {
			return res
		}
		return rr.Options(req, o)
	}
	e, sc, res := r.liveField(req, o.PageRef, o.Mounted, o.Schema, o.State, o.Field)
	if res != nil {
		return res
	}

	return answerOptions(req, e, sc, o.Search)
}

func answerOptions(req *web.Request, e schema.Entry, sc schema.Context, search string) *web.Response {
	f, ok := e.Field.(schema.OptionSearcher)
	if !ok {
		return web.Fail(errUnknownAction)
	}
	result, err := f.SearchOptions(e.Context(sc), search)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(lang.Localize(req, result))
}

// Upload answers the uploads endpoint: it validates the file with the
// field's rules and stages it (ADR-015). The page or action is authorized
// as for Options.
func (r *Resource[T]) Upload(req *web.Request, u wire.UploadRequest, file *web.Upload) *web.Response {
	if rr, _, res, ok := r.relationFor(req, u.PageRef, u.Mounted); ok {
		if res != nil {
			return res
		}
		return rr.Upload(req, u, file)
	}
	e, sc, res := r.liveField(req, u.PageRef, u.Mounted, u.Schema, u.State, u.Field)
	if res != nil {
		return res
	}

	return answerUpload(e, sc, file)
}

func answerUpload(e schema.Entry, sc schema.Context, file *web.Upload) *web.Response {
	f, ok := e.Field.(schema.Uploader)
	if !ok {
		return web.Fail(errUnknownAction)
	}
	staged, err := f.StageUpload(e.Context(sc), e.ID(), file)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(staged)
}

// liveField returns the active field with node ID id in the form a live
// request is for.
func (r *Resource[T]) liveField(req *web.Request, ref wire.PageRef, mounted *wire.ActionCall, schemaID string, state map[string]any, id string) (schema.Entry, schema.Context, *web.Response) {
	form, sc, res := r.liveForm(req, ref, mounted, schemaID, state)
	if res != nil {
		return schema.Entry{}, sc, res
	}

	return activeEntry(form, sc, id)
}

func activeEntry(form *schema.Schema, sc schema.Context, id string) (schema.Entry, schema.Context, *web.Response) {
	for _, e := range form.Entries(sc) {
		if e.ID() == id && e.Active() {
			return e, sc, nil
		}
	}

	return schema.Entry{}, sc, web.Fail(errUnknownAction)
}

// RecordType returns the resource's record type.
func (r *Resource[T]) RecordType() reflect.Type { return reflect.TypeFor[T]() }

// SelectQuery returns the query of the resource's records, within its
// scope, selecting their key.
func (r *Resource[T]) SelectQuery(ctx context.Context) *db.Query {
	if r.custom != nil {
		return nil
	}

	return r.source.Builder(ctx).Select(r.source.Fields().Key().Column)
}
