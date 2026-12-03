package form

import (
	"go.laravel.com/validation"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// RadioField is a choice from a short list of options, all shown.
type RadioField struct {
	FieldBase[*RadioField]
	choices
	inline bool
}

// Radio returns radio buttons bound to the state path name.
func Radio(name string) *RadioField {
	f := &RadioField{}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Options sets the choices. An option's Description shows under its label.
func (f *RadioField) Options(options ...Option) *RadioField {
	f.options = options

	return f
}

// OptionsFrom computes the choices on the server; see SelectField.OptionsFrom.
func (f *RadioField) OptionsFrom(fn func(c schema.Context) ([]Option, error)) *RadioField {
	f.from = fn

	return f
}

// Boolean offers "Yes" and "No", stored as "1" and "0".
func (f *RadioField) Boolean() *RadioField {
	return f.Options(Option{Value: "1", Label: lang.Key("forms.yes")}, Option{Value: "0", Label: lang.Key("forms.no")})
}

// Inline puts the options side by side.
func (f *RadioField) Inline() *RadioField {
	f.inline = true

	return f
}

func (f *RadioField) typeRules(c schema.Context) []validation.Rule { return f.rule(c) }

// Node renders the field.
func (f *RadioField) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	options, err := f.list(c)
	if err != nil {
		return wire.Node{}, err
	}

	return f.node(at, "field.radio", wire.RadioProps{
		FieldProps: f.props(at),
		Options:    wireOptions(options),
		Inline:     f.inline,
	}), nil
}
