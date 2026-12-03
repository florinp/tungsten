package resource

import (
	"context"
	"encoding/json/v2"
	"reflect"
	"slices"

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
}

// submit validates the state in sc for the form, and returns what to save.
// rec is the record being edited, or nil on create.
func (r *Resource[T]) submit(sc schema.Context, rec *T) (submission, *web.Response) {
	entries := r.form().Entries(sc)
	if res := r.validate(sc, entries, rec); res != nil {
		return submission{}, res
	}

	sub := submission{saved: schema.Dehydrate(entries, sc.State)}
	for _, e := range entries {
		if e.Scope != "" {
			continue
		}
		if _, ok := sub.saved[e.Info.Name]; ok && !slices.Contains(sub.names, e.Info.Name) {
			sub.names = append(sub.names, e.Info.Name)
		}
	}

	return sub, nil
}

// validate returns a failed response listing every invalid active field in
// entries, or nil.
func (r *Resource[T]) validate(sc schema.Context, entries []schema.Entry, rec *T) *web.Response {
	return r.validateIn(sc, entries, rec, "")
}

// validateIn is validate with the errors in the error bag named bag, or
// the request's own when bag is "".
func (r *Resource[T]) validateIn(sc schema.Context, entries []schema.Entry, rec *T, bag string) *web.Response {
	fields := make([]validate.Field, 0, len(entries))
	for _, e := range entries {
		if !e.Active() {
			continue
		}
		rules := e.Info.Rules
		if e.Info.Unique {
			rules = append(slices.Clip(rules), r.unique(e.Info.Name, rec))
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
	errs, err := validate.Validate(sc, fields, sc.State)
	if err != nil {
		return web.Fail(err)
	}
	if len(errs) > 0 {
		return web.Fail(&web.InputError{Fields: errs, Bag: bag})
	}

	return nil
}

// unique is the rule that no other record has the value in the column of
// the field named name.
func (r *Resource[T]) unique(name string, rec *T) validation.Rule {
	field, _ := r.source.Fields().Field(name)
	u := model.Unique[T](field.Column)
	if rec != nil {
		u = u.Ignore(rec)
	}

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
// through the record's JSON encoding so it matches what the browser sends.
func (r *Resource[T]) recordState(rec T, form *schema.Schema, sc schema.Context) (schema.State, error) {
	raw, err := encode(rec)
	if err != nil {
		return nil, err
	}

	state := schema.State{}
	for _, f := range form.Fields() {
		info := f.FieldInfo(sc)
		if info.Virtual {
			state[info.Name] = info.Default
			continue
		}
		state[info.Name] = raw[info.Name]
	}

	return state, nil
}

// submissionOf returns the submission of a validated, dehydrated state of
// the resource's form, as an action's modal sends it.
func (r *Resource[T]) submissionOf(state schema.State) submission {
	sub := submission{saved: state}
	sc := schema.Context{Context: context.Background()}
	for _, f := range r.form().Fields() {
		name := f.FieldInfo(sc).Name
		if _, ok := state[name]; ok && !slices.Contains(sub.names, name) {
			sub.names = append(sub.names, name)
		}
	}

	return sub
}

// apply writes each saved value into rec's struct field. Keys the form does
// not declare are never written, so a crafted request cannot set other
// columns. A value that doesn't fit its field is an *web.InputError, with
// messages in the locale of ctx.
func (r *Resource[T]) apply(ctx context.Context, rec *T, sub submission) error {
	target := reflect.ValueOf(rec).Elem()
	var errs validation.Errors
	for _, name := range sub.names {
		field, ok := r.source.Fields().Field(name)
		if !ok {
			continue
		}
		decoded, err := decodeAs(sub.saved[name], field.Type)
		if err != nil {
			errs.Add(name, lang.T(ctx, "resources.field-invalid", lang.Args{"attribute": schema.Headline(name)}))
			continue
		}
		target.FieldByIndex(field.Index).Set(decoded)
	}
	if len(errs) > 0 {
		return &web.InputError{Fields: errs}
	}

	return nil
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
			CancelURL:   r.indexURL(),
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
