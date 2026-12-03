package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// TextInputField is a single-line text input.
type TextInputField struct {
	FieldBase[*TextInputField]
	inputType   string
	placeholder string
	minLength   int
	maxLength   int
}

// TextInput returns a text input bound to the state path name.
func TextInput(name string) *TextInputField {
	f := &TextInputField{inputType: "text"}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Placeholder sets the input's placeholder.
func (f *TextInputField) Placeholder(text string) *TextInputField {
	f.placeholder = text

	return f
}

// MinLength requires at least n characters.
func (f *TextInputField) MinLength(n int) *TextInputField {
	f.minLength = n

	return f
}

// MaxLength allows at most n characters.
func (f *TextInputField) MaxLength(n int) *TextInputField {
	f.maxLength = n

	return f
}

// Email makes the input an email input and validates the address.
func (f *TextInputField) Email() *TextInputField {
	f.inputType = "email"

	return f
}

// typeRules returns the rules the field's type adds.
func (f *TextInputField) typeRules() []validation.Rule {
	var specific []validation.Rule
	if f.minLength > 0 {
		specific = append(specific, rule.Min(f.minLength))
	}
	if f.maxLength > 0 {
		specific = append(specific, rule.Max(f.maxLength))
	}
	if f.inputType == "email" {
		specific = append(specific, rule.Email)
	}

	return specific
}

// Node renders the field.
func (f *TextInputField) Node(_ schema.Context, parent string) wire.Node {
	return f.node(parent, "field.text-input", wire.TextInputProps{
		FieldProps:  f.props(),
		InputType:   f.inputType,
		Placeholder: f.placeholder,
		MinLength:   f.minLength,
		MaxLength:   f.maxLength,
	})
}

// TextareaField is a multi-line text input.
type TextareaField struct {
	FieldBase[*TextareaField]
	placeholder string
	rows        int
	maxLength   int
}

// Textarea returns a textarea bound to the state path name.
func Textarea(name string) *TextareaField {
	f := &TextareaField{rows: 4}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Rows sets the textarea's visible height in lines.
func (f *TextareaField) Rows(n int) *TextareaField {
	f.rows = n

	return f
}

// Placeholder sets the textarea's placeholder.
func (f *TextareaField) Placeholder(text string) *TextareaField {
	f.placeholder = text

	return f
}

// MaxLength allows at most n characters.
func (f *TextareaField) MaxLength(n int) *TextareaField {
	f.maxLength = n

	return f
}

// typeRules returns the rules the field's type adds.
func (f *TextareaField) typeRules() []validation.Rule {
	if f.maxLength > 0 {
		return []validation.Rule{rule.Max(f.maxLength)}
	}

	return nil
}

// Node renders the field.
func (f *TextareaField) Node(_ schema.Context, parent string) wire.Node {
	return f.node(parent, "field.textarea", wire.TextareaProps{
		FieldProps:  f.props(),
		Placeholder: f.placeholder,
		Rows:        f.rows,
		MaxLength:   f.maxLength,
	})
}

// Option is one choice of a select.
type Option struct {
	Value string
	Label string
}

// SelectField is a choice from a static list of options. Submitted values
// must be one of the options.
type SelectField struct {
	FieldBase[*SelectField]
	placeholder string
	options     []Option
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

// Placeholder sets the text shown when nothing is chosen.
func (f *SelectField) Placeholder(text string) *SelectField {
	f.placeholder = text

	return f
}

// typeRules returns the rules the field's type adds, which include that the value
// is one of the options.
func (f *SelectField) typeRules() []validation.Rule {
	values := make([]string, len(f.options))
	for i, o := range f.options {
		values[i] = o.Value
	}

	return []validation.Rule{rule.In(values...)}
}

// Node renders the field.
func (f *SelectField) Node(_ schema.Context, parent string) wire.Node {
	options := make([]wire.Option, len(f.options))
	for i, o := range f.options {
		options[i] = wire.Option{Value: o.Value, Label: o.Label}
	}

	return f.node(parent, "field.select", wire.SelectProps{
		FieldProps:  f.props(),
		Placeholder: f.placeholder,
		Options:     options,
	})
}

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

// typeRules returns the rules the field's type adds.
func (f *ToggleField) typeRules() []validation.Rule {
	return []validation.Rule{rule.Boolean}
}

// Node renders the field.
func (f *ToggleField) Node(_ schema.Context, parent string) wire.Node {
	return f.node(parent, "field.toggle", wire.ToggleProps{FieldProps: f.props()})
}
