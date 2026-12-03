package resource

import (
	"encoding/json/v2"
	"reflect"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/schema"
)

// recordState is the form state of rec: the value of each form field, read
// through the record's JSON encoding so it matches what the browser sends.
func (r *Resource[T]) recordState(rec T, infos []schema.FieldInfo) (schema.State, error) {
	raw, err := encode(rec)
	if err != nil {
		return nil, err
	}

	state := make(schema.State, len(infos))
	for _, info := range infos {
		state[info.Name] = raw[info.Name]
	}

	return state, nil
}

// apply writes the state of each form field into rec's struct field. Keys
// the form does not declare are never written, so a crafted request cannot
// set other columns.
func (r *Resource[T]) apply(rec *T, infos []schema.FieldInfo, state map[string]any) *web.Response {
	target := reflect.ValueOf(rec).Elem()
	var errs validation.Errors
	for _, info := range infos {
		value, ok := state[info.Name]
		if !ok {
			continue
		}
		field, _ := r.source.Fields().Field(info.Name)
		decoded, err := decodeAs(value, field.Type)
		if err != nil {
			errs.Add(info.Name, "The "+info.Label+" field is invalid.")
			continue
		}
		target.FieldByIndex(field.Index).Set(decoded)
	}
	if len(errs) > 0 {
		return web.InvalidErrors(errs)
	}

	return nil
}

// changed returns the columns of the form fields, with their values in
// updated. model.Update writes only those that differ from before.
func (r *Resource[T]) changed(before, updated T, infos []schema.FieldInfo) data.Values {
	from, to := reflect.ValueOf(before), reflect.ValueOf(updated)
	values := data.Values{}
	for _, info := range infos {
		field, _ := r.source.Fields().Field(info.Name)
		next := to.FieldByIndex(field.Index).Interface()
		if !reflect.DeepEqual(from.FieldByIndex(field.Index).Interface(), next) {
			values[field.Column] = next
		}
	}

	return values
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
