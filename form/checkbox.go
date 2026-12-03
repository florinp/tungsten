package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// CheckboxField is a checkbox holding a boolean.
type CheckboxField struct {
	FieldBase[*CheckboxField]
	accepted bool
}

// Checkbox returns a checkbox bound to the state path name. Its create-form
// value is false.
func Checkbox(name string) *CheckboxField {
	f := &CheckboxField{}
	f.FieldBase = newFieldBase(f, name)
	f.defaultVal = false

	return f
}

// Accepted requires the box to be ticked, such as for terms of service.
func (f *CheckboxField) Accepted() *CheckboxField {
	f.accepted = true

	return f
}

func (f *CheckboxField) typeRules(schema.Context) []validation.Rule {
	if f.accepted {
		return []validation.Rule{rule.Accepted}
	}

	return []validation.Rule{rule.Boolean}
}

// Node renders the field.
func (f *CheckboxField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	props := f.props(at)
	props.Required = props.Required || f.accepted

	return f.node(at, "field.checkbox", wire.CheckboxProps{FieldProps: props}), nil
}
