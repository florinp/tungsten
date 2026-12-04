package form

import (
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// OneTimeCodeField is a code typed into one box per character, such as a
// two-factor code. Browsers offer codes from text messages in it.
type OneTimeCodeField struct {
	FieldBase[*OneTimeCodeField]
	length       int
	alphanumeric bool
}

// OneTimeCode returns a one-time code field bound to the state path name,
// six digits long.
func OneTimeCode(name string) *OneTimeCodeField {
	f := &OneTimeCodeField{length: 6}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Length sets how many characters the code has.
func (f *OneTimeCodeField) Length(n int) *OneTimeCodeField {
	f.length = n

	return f
}

// Alphanumeric accepts letters as well as digits.
func (f *OneTimeCodeField) Alphanumeric() *OneTimeCodeField {
	f.alphanumeric = true

	return f
}

// Node renders the field.
func (f *OneTimeCodeField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	pattern := "digits"
	if f.alphanumeric {
		pattern = "alphanumeric"
	}

	return f.node(at, "field.one-time-code", wire.OneTimeCodeProps{FieldProps: f.props(at), Length: f.length, Pattern: pattern}), nil
}
