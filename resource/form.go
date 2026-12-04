package resource

import (
	"context"
	"encoding/json/v2"
	"maps"
	"reflect"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// A form submission goes through these steps (ADR-002, ADR-008):
//
//  1. Walk the form with the submitted state, which settles each field's
//     visibility, disabled state and RequiredWhen, and expands repeaters
//     per item.
//  2. Validate the active fields only: hidden and disabled fields are
//     skipped.
//  3. Dehydrate: keep the values of active, non-virtual fields, which drops
//     undeclared keys, also inside repeater items.
//  4. Apply each top-level saved value to the record's struct field.

// submission is a validated form submission.
type submission struct {
	// saved holds the values to save, by top-level field name.
	saved schema.State
	// names lists the top-level fields in saved, in form order.
	names []string
	// fields are the form's top-level fields, by name.
	fields map[string]schema.Field
}

// newSubmission returns the submission of saved, a validated and
// dehydrated state of form.
func newSubmission(form *schema.Schema, saved schema.State) submission {
	sub := submission{saved: saved, fields: map[string]schema.Field{}}
	sc := schema.Context{Context: context.Background()}
	for _, f := range form.Fields() {
		name := f.FieldInfo(sc).Name
		sub.fields[name] = f
		if _, ok := saved[name]; ok && !slices.Contains(sub.names, name) {
			sub.names = append(sub.names, name)
		}
	}

	return sub
}

// related reports whether the field named name is saved through a
// relationship rather than into a column.
func (s submission) related(name string) (schema.Related, bool) {
	f, ok := s.fields[name].(schema.Related)

	return f, ok && f.Related()
}

// submit validates the state in sc for the form, and returns what to save.
// rec is the record being edited, or nil on create.
func (r *Resource[T]) submit(sc schema.Context, rec *T) (submission, *web.Response) {
	form := r.form()
	entries := form.Entries(sc)
	if res := r.validate(sc, entries, rec); res != nil {
		return submission{}, res
	}

	return newSubmission(form, schema.Dehydrate(entries, sc.State)), nil
}

// validate returns a failed response listing every invalid active field in
// entries, or nil.
func (r *Resource[T]) validate(sc schema.Context, entries []schema.Entry, rec *T) *web.Response {
	return r.validateIn(sc, entries, rec, "")
}

// validateIn is validate with the errors in the error bag named bag, or
// the request's own when bag is "".
func (r *Resource[T]) validateIn(sc schema.Context, entries []schema.Entry, rec *T, bag string) *web.Response {
	errs, err := r.validationErrors(sc, entries, rec)
	if err != nil {
		return web.Fail(err)
	}
	if len(errs) > 0 {
		return web.Fail(&web.InputError{Fields: errs, Bag: bag})
	}

	return nil
}

// validationErrors validates the active entries' state with their rules,
// and a uniqueness check for unique fields, ignoring rec.
func (r *Resource[T]) validationErrors(sc schema.Context, entries []schema.Entry, rec *T) (validation.Errors, error) {
	fields := make([]validate.Field, 0, len(entries))
	for _, e := range entries {
		if !e.Active() {
			continue
		}
		rules := e.Info.Rules
		if e.Info.Unique {
			rules = append(slices.Clip(rules), r.unique(sc, e.Info.Name, rec))
		}
		fields = append(fields, validate.Field{
			Path:     e.Path,
			Label:    e.Info.Label,
			Required: e.Required,
			Rules:    rules,
			Messages: e.Info.Messages,
			Scope:    e.Scope,
		})
	}

	return validate.Validate(sc, fields, sc.State)
}

// unique is the rule that no other record has the value in the column of
// the field named name. In a panel with tenancy, other records are those
// of the request's tenant (S18): model.Unique takes the tenant scope as a
// WhereGroup. The source scopes by its rule, or, as in a relation
// manager, by the tenant's column when the type has it.
func (r *Resource[T]) unique(ctx context.Context, name string, rec *T) validation.Rule {
	field, _ := r.source.Fields().Field(name)
	u := model.Unique[T](field.Column)
	if rec != nil {
		u = u.Ignore(rec)
	}
	u = u.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] { return r.source.TenantScope(ctx, q) })

	return u
}

// defaults is the state of a create form: each field's default.
func defaults(form *schema.Schema, sc schema.Context) schema.State {
	state := schema.State{}
	for _, f := range form.Fields() {
		info := f.FieldInfo(sc)
		state[info.Name] = info.Default
	}

	return state
}

// recordState is the form state of rec: the value of each form field, read
// through the record's JSON encoding so it matches what the browser sends,
// or loaded through its relationship.
func (r *Resource[T]) recordState(rec T, form *schema.Schema, sc schema.Context) (schema.State, error) {
	raw, err := encode(rec)
	if err != nil {
		return nil, err
	}

	sc.Record = &rec
	state := schema.State{}
	for _, f := range form.Fields() {
		info := f.FieldInfo(sc)
		if info.Virtual {
			state[info.Name] = info.Default
			continue
		}
		if rf, ok := f.(schema.Related); ok && rf.Related() {
			if state[info.Name], err = rf.LoadState(sc); err != nil {
				return nil, err
			}
			continue
		}
		value := raw[info.Name]
		if fm, ok := f.(schema.Formatter); ok {
			if value, err = fm.FormatState(sc, value); err != nil {
				return nil, err
			}
		}
		state[info.Name] = value
	}
	// Values written outside the form, such as by a seeder or an import,
	// are cleaned before the browser sees them, as they are on save.
	sc.State = state
	form.Sanitize(sc)

	return state, nil
}

// browserState is the record's form state as the browser may see it:
// without the values of the fields VisibleUsing hides on the server. Those
// fields are inactive, so a save leaves their columns alone.
func (r *Resource[T]) browserState(rec T, form *schema.Schema, sc schema.Context, state schema.State) schema.State {
	sc.Record, sc.State = &rec, state
	hidden := form.HiddenOnServer(sc)
	if len(hidden) == 0 {
		return state
	}
	out := maps.Clone(state)
	for _, name := range hidden {
		delete(out, name)
	}

	return out
}

// submissionOf returns the submission of a validated, dehydrated state of
// the resource's form, as an action's modal sends it.
func (r *Resource[T]) submissionOf(state schema.State) submission {
	return newSubmission(r.form(), state)
}

// apply writes each saved value into rec's struct field. Keys the form does
// not declare are never written, so a crafted request cannot set other
// columns. A field that changes its value before it is saved, such as a
// file upload, does so first, with sc. A value that doesn't fit its field
// is an *web.InputError, with messages in the locale of sc.
func (r *Resource[T]) apply(sc schema.Context, rec *T, sub submission) error {
	target := reflect.ValueOf(rec).Elem()
	var errs validation.Errors
	for _, name := range sub.names {
		field, ok := r.source.Fields().Field(name)
		if !ok {
			continue
		}
		if _, ok := sub.related(name); ok {
			continue
		}
		value := sub.saved[name]
		if d, ok := sub.fields[name].(schema.Dehydrator); ok {
			var err error
			if value, err = d.DehydrateState(sc, value); err != nil {
				return err
			}
		}
		decoded, err := decodeAs(value, field.Type)
		if err != nil {
			errs.Add(name, lang.T(sc, "resources.field-invalid", lang.Args{"attribute": schema.Headline(name)}))
			continue
		}
		target.FieldByIndex(field.Index).Set(decoded)
	}
	if len(errs) > 0 {
		return &web.InputError{Fields: errs}
	}

	return nil
}

// save creates rec, or updates it when op is schema.Edit, with the
// submission, then saves the fields that live in its relationships, all
// in one transaction.
func (r *Resource[T]) save(ctx context.Context, op schema.Operation, rec *T, sub submission) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		sc := schema.Context{Context: ctx, Operation: op}
		if op == schema.Edit {
			sc.Record = rec
		}
		updated := *rec
		if err := r.apply(sc, &updated, sub); err != nil {
			return err
		}
		var err error
		if op == schema.Edit && r.custom != nil {
			// A custom source gets the record as saved, with the
			// changed columns for a partial write.
			changed := r.changed(*rec, updated, sub)
			*rec = updated
			err = r.custom.Update(ctx, rec, changed)
		} else if op == schema.Edit {
			err = r.source.Update(ctx, rec, r.changed(*rec, updated, sub))
		} else {
			*rec = updated
			if r.relation != nil {
				err = r.relation.create(ctx, rec)
			} else {
				err = r.writer().Create(ctx, rec)
			}
		}
		if err != nil {
			return err
		}

		sc.Record = rec
		for _, name := range sub.names {
			if f, ok := sub.related(name); ok {
				if err := f.SaveState(sc, sub.saved[name]); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// changed returns the columns of the saved fields, with their values in
// updated. model.Update writes only those that differ from before.
func (r *Resource[T]) changed(before, updated T, sub submission) data.Values {
	from, to := reflect.ValueOf(before), reflect.ValueOf(updated)
	values := data.Values{}
	for _, name := range sub.names {
		field, ok := r.source.Fields().Field(name)
		if !ok {
			continue
		}
		next := to.FieldByIndex(field.Index).Interface()
		if !reflect.DeepEqual(from.FieldByIndex(field.Index).Interface(), next) {
			values[field.Column] = next
		}
	}

	return values
}

func (r *Resource[T]) formNode(form *schema.Schema, sc schema.Context, actionURL, method string, submit lang.Text) (wire.Node, error) {
	children, err := form.Nodes(sc)
	if err != nil {
		return wire.Node{}, err
	}
	patches, err := form.ItemPatches(sc)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{
		ID:   form.ID(),
		Type: "form",
		Props: wire.FormProps{
			Action:      actionURL,
			Method:      method,
			SubmitLabel: string(submit),
			CancelURL:   r.indexURL(sc),
			Patches:     patches,
		},
		Children: children,
	}, nil
}

func decodeAs(value any, t reflect.Type) (reflect.Value, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return reflect.Value{}, err
	}
	out := reflect.New(t)
	if err := json.Unmarshal(encoded, out.Interface()); err != nil {
		return reflect.Value{}, err
	}

	return out.Elem(), nil
}

func encode(rec any) (map[string]any, error) {
	encoded, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	err = json.Unmarshal(encoded, &raw)

	return raw, err
}
