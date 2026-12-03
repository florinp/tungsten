package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// ColorFormat is how a color picker writes its value.
type ColorFormat string

const (
	// Hex is "#rrggbb".
	Hex ColorFormat = "hex"
	// RGB is "rgb(r, g, b)".
	RGB ColorFormat = "rgb"
	// RGBA is "rgba(r, g, b, a)".
	RGBA ColorFormat = "rgba"
	// HSL is "hsl(h, s%, l%)".
	HSL ColorFormat = "hsl"
)

// ColorPickerField picks a color.
type ColorPickerField struct {
	FieldBase[*ColorPickerField]
	format ColorFormat
}

// ColorPicker returns a color picker bound to the state path name, writing
// hex colors unless Format says otherwise.
func ColorPicker(name string) *ColorPickerField {
	f := &ColorPickerField{format: Hex}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Format sets how the value is written.
func (f *ColorPickerField) Format(format ColorFormat) *ColorPickerField {
	f.format = format

	return f
}

func (f *ColorPickerField) typeRules(schema.Context) []validation.Rule {
	switch f.format {
	case RGB:
		return []validation.Rule{rule.Regex(`^rgb\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}\s*\)$`)}
	case RGBA:
		return []validation.Rule{rule.Regex(`^rgba\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*(0|1|0?\.\d+)\s*\)$`)}
	case HSL:
		return []validation.Rule{rule.Regex(`^hsl\(\s*\d{1,3}\s*,\s*\d{1,3}%\s*,\s*\d{1,3}%\s*\)$`)}
	}

	return []validation.Rule{rule.HexColor}
}

// Node renders the field.
func (f *ColorPickerField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.color-picker", wire.ColorPickerProps{
		FieldProps: f.props(at),
		Format:     string(f.format),
	}), nil
}
