// Package validate runs Laravel for Go validation rules over form state that
// has no Go struct of its own (ADR-008).
//
// validation.For is generic over a compile-time struct type, so a schema
// built at run time cannot be validated through a reflect.StructOf target.
// Instead the state goes into a static wrapper with one map field, and a
// single dispatching rule under rule.Each looks up each key's real rules.
// This is the ADR-008 fallback; the spike that chose it is recorded there.
package validate

import (
	"context"
	"errors"
	"maps"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// Field is one value to validate: its state path, the label used in
// messages, and its rules.
type Field struct {
	Path  string
	Label string
	Rules []validation.Rule
}

// Validate checks state against fields and returns the failures keyed by
// state path, in the order of fields. Keys of state that no field declares
// are ignored. An error is returned only when a rule fails with something
// other than a validation failure, such as a database error.
func Validate(ctx context.Context, fields []Field, state map[string]any) (validation.Errors, error) {
	byPath := make(map[string]Field, len(fields))
	for _, f := range fields {
		byPath[f.Path] = f
	}

	// Every declared path is sent, so rule.Each visits fields the client
	// left out and Required sees them as blank...
	data := make(map[string]any, len(fields))
	for _, f := range fields {
		data[f.Path] = state[f.Path]
	}

	target := &wrapper{Data: maps.Clone(data)}
	rules := validation.For(target, rule.Field(&target.Data, rule.Each(dispatch{fields: byPath})))

	errs, err := validation.Validator{Rules: rules}.Validate(ctx, validation.Input{
		Target: target,
		Data:   map[string]any{wrapperKey: data},
	})
	if err != nil {
		return nil, err
	}

	return reorder(errs, fields), nil
}

const wrapperKey = "data"

type wrapper struct {
	Data map[string]any `json:"data"`
}

// dispatch runs the rules declared for the field the engine is visiting.
type dispatch struct {
	fields map[string]Field
}

func (dispatch) Implicit() bool { return true }

func (d dispatch) Validate(ctx context.Context, field validation.Field) error {
	f, ok := d.fields[strings.TrimPrefix(field.Path, wrapperKey+".")]
	if !ok {
		return nil
	}

	for _, r := range f.Rules {
		if field.Empty() && !isImplicit(r) {
			continue
		}
		err := r.Validate(ctx, field)
		if err == nil {
			continue
		}
		var failure *validation.Failure
		if !errors.As(err, &failure) {
			return err
		}

		return labelled(failure, f.Label)
	}

	return nil
}

// labelled sets the failure's :attribute placeholders to the field's label,
// which the engine would otherwise fill with the wrapper path ("data.title").
func labelled(failure *validation.Failure, label string) *validation.Failure {
	out := *failure
	out.Replace = maps.Clone(failure.Replace)
	if out.Replace == nil {
		out.Replace = map[string]string{}
	}
	out.Replace["attribute"] = label
	out.Replace["Attribute"] = upperFirst(label)
	out.Replace["ATTRIBUTE"] = strings.ToUpper(label)

	return &out
}

func isImplicit(r validation.Rule) bool {
	i, ok := r.(interface{ Implicit() bool })

	return ok && i.Implicit()
}

// reorder strips the wrapper prefix from each path and lists the errors in
// the order the fields were declared.
func reorder(errs validation.Errors, fields []Field) validation.Errors {
	byPath := map[string][]string{}
	for path, messages := range errs.All() {
		byPath[strings.TrimPrefix(path, wrapperKey+".")] = messages
	}

	var out validation.Errors
	for _, f := range fields {
		for _, message := range byPath[f.Path] {
			out.Add(f.Path, message)
		}
	}

	return out
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}
