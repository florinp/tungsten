package validate

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/validation"

	"github.com/florinp/tungsten/lang"
)

// Laravel for Go's own cross-field rules, such as rule.Confirmed and
// rule.After(&f.StartsAt), find the other field through the struct target,
// which the map wrapper does not have. The rules below read the other field
// from the submitted state instead, and fail with the same rule names, so
// their messages are the framework's own.

type formKey struct{}

// form is the state a Validate call checks, reachable from the rules it runs.
type form struct {
	state  map[string]any
	labels map[string]lang.Text
	// scope is the repeater item of the field being checked.
	scope string
}

func formOf(ctx context.Context) *form {
	f, _ := ctx.Value(formKey{}).(*form)
	if f == nil {
		return &form{}
	}

	return f
}

// other returns the value and label of the field at path, which is relative
// to the checked field's repeater item unless it starts with "/".
func (f *form) other(path string) (any, lang.Text) {
	resolved := strings.TrimPrefix(path, "/")
	if !strings.HasPrefix(path, "/") && f.scope != "" {
		resolved = f.scope + "." + path
	}
	value, _ := Lookup(f.state, resolved)
	label, ok := f.labels[resolved]
	if !ok {
		label = lang.Text(strings.ReplaceAll(path[strings.LastIndexByte(path, '/')+1:], "_", " "))
	}

	return value, label
}

// Confirmed requires the field to equal the field named like it with a
// "_confirmation" suffix, such as "password_confirmation" for "password".
func Confirmed() validation.Rule { return confirmed{} }

type confirmed struct{}

func (confirmed) Validate(ctx context.Context, field validation.Field) error {
	name := field.Path[strings.LastIndexByte(field.Path, '.')+1:]
	other, _ := formOf(ctx).other(name + "_confirmation")
	if other == field.Value {
		return nil
	}

	return &validation.Failure{Rule: "confirmed"}
}

// After requires a date or timestamp strictly after the one in the field at
// path. It passes when either is blank; add Required to insist on a value.
func After(path string) validation.Rule {
	return dateRule{name: "after", path: path, ok: func(order int) bool { return order > 0 }}
}

// AfterOrEqual requires a date or timestamp on or after the one at path.
func AfterOrEqual(path string) validation.Rule {
	return dateRule{name: "after_or_equal", path: path, ok: func(order int) bool { return order >= 0 }}
}

// Before requires a date or timestamp strictly before the one at path.
func Before(path string) validation.Rule {
	return dateRule{name: "before", path: path, ok: func(order int) bool { return order < 0 }}
}

// BeforeOrEqual requires a date or timestamp on or before the one at path.
func BeforeOrEqual(path string) validation.Rule {
	return dateRule{name: "before_or_equal", path: path, ok: func(order int) bool { return order <= 0 }}
}

type dateRule struct {
	name string
	path string
	ok   func(order int) bool
}

func (r dateRule) Validate(ctx context.Context, field validation.Field) error {
	otherValue, label := formOf(ctx).other(r.path)
	other, okOther := parseMoment(otherValue)
	if !okOther {
		return nil
	}
	this, ok := parseMoment(field.Value)
	if !ok {
		return &validation.Failure{Rule: "date"}
	}
	if r.ok(this.Compare(other)) {
		return nil
	}

	return &validation.Failure{Rule: r.name, Replace: map[string]string{"date": label.Resolve(ctx)}}
}

// parseMoment reads the ISO-8601 dates and timestamps the date pickers send.
func parseMoment(v any) (time.Time, bool) {
	text, ok := v.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02T15:04", time.DateOnly} {
		if t, err := time.Parse(layout, text); err == nil {
			return t, true
		}
	}

	return time.Time{}, false
}
