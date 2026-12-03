package form

import (
	"go.laravel.com/validation"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// SelectField is a choice from a list of options. Submitted values must be
// one of the options.
type SelectField struct {
	FieldBase[*SelectField]
	choices
	placeholder lang.Text
}

// Select returns a select bound to the state path name.
func Select(name string) *SelectField {
	f := &SelectField{}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Options sets the choices.
func (f *SelectField) Options(options ...Option) *SelectField {
	f.options = options

	return f
}

// OptionsFrom computes the choices on the server, per request, such as
// cities of the chosen country. Pair it with DependsOn so the options are
// computed again when the fields they read change (ADR-002).
func (f *SelectField) OptionsFrom(fn func(c schema.Context) ([]Option, error)) *SelectField {
	f.from = fn

	return f
}

// Placeholder sets the text shown when nothing is chosen.
func (f *SelectField) Placeholder(text lang.Text) *SelectField {
	f.placeholder = text

	return f
}

func (f *SelectField) typeRules(c schema.Context) []validation.Rule { return f.rule(c) }

// Node renders the field.
func (f *SelectField) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	options, err := f.list(c)
	if err != nil {
		return wire.Node{}, err
	}

	return f.node(at, "field.select", wire.SelectProps{
		FieldProps:  f.props(at),
		Placeholder: string(f.placeholder),
		Options:     wireOptions(options),
	}), nil
}
