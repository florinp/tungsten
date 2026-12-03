package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// ToggleField is an on/off switch holding a boolean.
type ToggleField struct {
	FieldBase[*ToggleField]
}

// Toggle returns a switch bound to the state path name. Its create-form
// value is false.
func Toggle(name string) *ToggleField {
	f := &ToggleField{}
	f.FieldBase = newFieldBase(f, name)
	f.defaultVal = false

	return f
}

func (f *ToggleField) typeRules(schema.Context) []validation.Rule {
	return []validation.Rule{rule.Boolean}
}

// Node renders the field.
func (f *ToggleField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.toggle", wire.ToggleProps{FieldProps: f.props(at)}), nil
}
