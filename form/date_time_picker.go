package form

import (
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Date and time values travel as ISO-8601 text: "2026-12-03" for dates,
// "14:30" or "14:30:00" for times, and UTC timestamps such as
// "2026-12-03T14:30:00Z", which decode into time.Time fields. Pickers show
// timestamps in UTC.

// DateTimePickerField picks a date, a time, or both.
type DateTimePickerField struct {
	FieldBase[*DateTimePickerField]
	mode           string
	placeholder    lang.Text
	minDate        time.Time
	maxDate        time.Time
	seconds        bool
	native         bool
	firstDayOfWeek int
	compare        []validation.Rule
}

// DateTimePicker returns a picker for a timestamp, bound to the state path
// name.
func DateTimePicker(name string) *DateTimePickerField { return newPicker(name, "datetime") }

// DatePicker returns a picker for a calendar date, bound to the state path
// name.
func DatePicker(name string) *DateTimePickerField { return newPicker(name, "date") }

// TimePicker returns a picker for a time of day, bound to the state path
// name.
func TimePicker(name string) *DateTimePickerField { return newPicker(name, "time") }

func newPicker(name, mode string) *DateTimePickerField {
	f := &DateTimePickerField{mode: mode, firstDayOfWeek: 1}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Placeholder sets the text shown when no value is picked.
func (f *DateTimePickerField) Placeholder(text lang.Text) *DateTimePickerField {
	f.placeholder = text

	return f
}

// MinDate requires a value on or after t.
func (f *DateTimePickerField) MinDate(t time.Time) *DateTimePickerField {
	f.minDate = t

	return f
}

// MaxDate requires a value on or before t.
func (f *DateTimePickerField) MaxDate(t time.Time) *DateTimePickerField {
	f.maxDate = t

	return f
}

// Seconds lets the user pick seconds as well.
func (f *DateTimePickerField) Seconds() *DateTimePickerField {
	f.seconds = true

	return f
}

// Native uses the browser's own date and time inputs.
func (f *DateTimePickerField) Native() *DateTimePickerField {
	f.native = true

	return f
}

// FirstDayOfWeek sets the calendar's first column: time.Sunday to
// time.Saturday. The default is Monday.
func (f *DateTimePickerField) FirstDayOfWeek(d time.Weekday) *DateTimePickerField {
	f.firstDayOfWeek = int(d)

	return f
}

// After requires a value strictly after the value of the field at path,
// such as DateTimePicker("ends_at").After("starts_at"). The path is
// relative to the repeater item, unless it starts with "/".
func (f *DateTimePickerField) After(path string) *DateTimePickerField {
	f.compare = append(f.compare, validate.After(path))

	return f
}

// AfterOrEqual requires a value on or after the value at path.
func (f *DateTimePickerField) AfterOrEqual(path string) *DateTimePickerField {
	f.compare = append(f.compare, validate.AfterOrEqual(path))

	return f
}

// Before requires a value strictly before the value at path.
func (f *DateTimePickerField) Before(path string) *DateTimePickerField {
	f.compare = append(f.compare, validate.Before(path))

	return f
}

// BeforeOrEqual requires a value on or before the value at path.
func (f *DateTimePickerField) BeforeOrEqual(path string) *DateTimePickerField {
	f.compare = append(f.compare, validate.BeforeOrEqual(path))

	return f
}

func (f *DateTimePickerField) layout() string {
	switch f.mode {
	case "date":
		return time.DateOnly
	case "time":
		if f.seconds {
			return time.TimeOnly
		}
		return "15:04"
	}

	return time.RFC3339
}

func (f *DateTimePickerField) typeRules(schema.Context) []validation.Rule {
	var rules []validation.Rule
	switch f.mode {
	case "date":
		rules = append(rules, rule.Date)
	case "time":
		rules = append(rules, rule.DateFormat("15:04", time.TimeOnly))
	default:
		rules = append(rules, rule.DateTime)
	}
	if f.mode != "time" {
		if !f.minDate.IsZero() {
			rules = append(rules, rule.AfterOrEqual(f.minDate))
		}
		if !f.maxDate.IsZero() {
			rules = append(rules, rule.BeforeOrEqual(f.maxDate))
		}
	}

	return append(rules, f.compare...)
}

// Node renders the field.
func (f *DateTimePickerField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	props := wire.DateTimePickerProps{
		FieldProps:     f.props(at),
		Mode:           f.mode,
		Placeholder:    string(f.placeholder),
		Seconds:        f.seconds,
		Native:         f.native,
		FirstDayOfWeek: f.firstDayOfWeek,
	}
	if !f.minDate.IsZero() {
		props.Min = f.minDate.UTC().Format(f.layout())
	}
	if !f.maxDate.IsZero() {
		props.Max = f.maxDate.UTC().Format(f.layout())
	}

	return f.node(at, "field.date-time-picker", props), nil
}
