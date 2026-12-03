package resource

import (
	"slices"

	"go.laravel.com/web"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Eval answers a live change on a create or edit form (ADR-002). The panel
// has verified the page signature; this authorizes the page again, as
// opening it would, and evaluates the form with the browser's state.
// Nothing is saved.
func (r *Resource[T]) Eval(req *web.Request, ev wire.EvalRequest) *web.Response {
	form, sc, res := r.livePage(req, ev.PageRef, ev.Schema, ev.State)
	if res != nil {
		return res
	}
	result, err := form.Evaluate(sc, ev.Changed)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result)
}

// ValidateStep validates the fields of one wizard step with the browser's
// state: 204 when they are valid, 422 with their errors when not.
func (r *Resource[T]) ValidateStep(req *web.Request, st wire.StepRequest) *web.Response {
	form, sc, res := r.livePage(req, st.PageRef, st.Schema, st.State)
	if res != nil {
		return res
	}

	var entries []schema.Entry
	found := false
	for _, e := range form.Entries(sc) {
		if slices.Contains(e.Within, st.Step) {
			entries = append(entries, e)
		}
	}
	form.Walk(sc, func(p schema.Placed) {
		found = found || p.ID() == st.Step
	})
	if !found {
		return web.Fail(errUnknownAction)
	}
	if res := r.validate(sc, entries, recordOf[T](sc)); res != nil {
		return res
	}

	return web.NoContent()
}

// livePage authorizes a live request from the create or edit page named in
// ref, and returns the page's form with the browser's state.
func (r *Resource[T]) livePage(req *web.Request, ref wire.PageRef, schemaID string, state map[string]any) (*schema.Schema, schema.Context, *web.Response) {
	sc := schema.Context{Context: req, State: state}
	if sc.State == nil {
		sc.State = schema.State{}
	}
	switch ref.Route {
	case r.routeName("create"):
		c := Context{Context: req, Operation: schema.Create, Panel: r.host.ID(), Page: CreatePage}
		if err := r.can(c, Create, nil); err != nil {
			return nil, sc, web.Fail(err)
		}
		sc.Operation = schema.Create
	case r.routeName("edit"):
		c := Context{Context: req, Operation: schema.Edit, Panel: r.host.ID(), Page: EditPage}
		rec, err := r.source.Find(req, ref.PageKey)
		if err != nil {
			return nil, sc, web.Fail(err)
		}
		if err := r.can(c, Update, &rec); err != nil {
			return nil, sc, web.Fail(err)
		}
		sc.Operation = schema.Edit
		sc.Record = &rec
	default:
		return nil, sc, web.Fail(errUnknownAction)
	}

	form := r.form()
	if schemaID != form.ID() {
		return nil, sc, web.Fail(errUnknownAction)
	}

	return form, sc, nil
}

func recordOf[T any](sc schema.Context) *T {
	rec, _ := schema.RecordOf[T](sc)

	return rec
}
