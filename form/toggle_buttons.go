package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// ToggleButtonsField is a choice shown as a row of buttons. Options may
// carry an Icon and a Color.
type ToggleButtonsField struct {
	FieldBase[*ToggleButtonsField]
	choices
	multiple bool
	grouped  bool
}

// ToggleButtons returns toggle buttons bound to the state path name.
func ToggleButtons(name string) *ToggleButtonsField {
	f := &ToggleButtonsField{}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Options sets the choices.
func (f *ToggleButtonsField) Options(options ...Option) *ToggleButtonsField {
	f.options = options

	return f
}

// OptionsFrom computes the choices on the server; see SelectField.OptionsFrom.
func (f *ToggleButtonsField) OptionsFrom(fn func(c schema.Context) ([]Option, error)) *ToggleButtonsField {
	f.from = fn

	return f
}

// Multiple lets more than one button be on; the value is then a list.
func (f *ToggleButtonsField) Multiple() *ToggleButtonsField {
	f.multiple = true
	if f.defaultVal == nil {
		f.defaultVal = []any{}
	}

	return f
}

// Grouped joins the buttons into one control.
func (f *ToggleButtonsField) Grouped() *ToggleButtonsField {
	f.grouped = true

	return f
}

func (f *ToggleButtonsField) typeRules(c schema.Context) []validation.Rule {
	if f.multiple {
		return append([]validation.Rule{rule.List}, f.rule(c)...)
	}

	return f.rule(c)
}

// Node renders the field.
func (f *ToggleButtonsField) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	options, err := f.list(c)
	if err != nil {
		return wire.Node{}, err
	}

	return f.node(at, "field.toggle-buttons", wire.ToggleButtonsProps{
		FieldProps: f.props(at),
		Options:    wireOptions(options),
		Multiple:   f.multiple,
		Grouped:    f.grouped,
	}), nil
}
