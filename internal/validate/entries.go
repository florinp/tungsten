package validate

import (
	"slices"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/schema"
)

// Entries validates sc.State against the active entries of a form walk:
// hidden and disabled fields are skipped. more, when not nil, returns
// extra rules for an entry, such as a uniqueness check.
func Entries(sc schema.Context, entries []schema.Entry, more func(schema.Entry) []validation.Rule) (validation.Errors, error) {
	fields := make([]Field, 0, len(entries))
	for _, e := range entries {
		if !e.Active() {
			continue
		}
		rules := e.Info.Rules
		if more != nil {
			if extra := more(e); len(extra) > 0 {
				rules = append(slices.Clip(rules), extra...)
			}
		}
		fields = append(fields, Field{
			Path:     e.Path,
			Label:    e.Info.Label,
			Required: e.Required,
			Rules:    rules,
			Messages: e.Info.Messages,
			Scope:    e.Scope,
		})
	}

	return Validate(sc, fields, sc.State)
}

// Submit validates a form submission like Entries and returns what to
// save: the dehydrated state of entries, which keeps only the values of
// active, non-virtual fields. When a field is invalid it returns a response
// that fails with every error, in the error bag named bag ("" for the
// request's own).
func Submit(sc schema.Context, entries []schema.Entry, bag string, more func(schema.Entry) []validation.Rule) (schema.State, *web.Response) {
	errs, err := Entries(sc, entries, more)
	if err != nil {
		return nil, web.Fail(err)
	}
	if len(errs) > 0 {
		return nil, web.Fail(&web.InputError{Fields: errs, Bag: bag})
	}

	return schema.Dehydrate(entries, sc.State), nil
}
