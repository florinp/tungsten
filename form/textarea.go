package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// TextareaField is a multi-line text input.
type TextareaField struct {
	FieldBase[*TextareaField]
	placeholder lang.Text
	rows        int
	autosize    bool
	minLength   int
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

// Autosize grows the textarea with its content.
func (f *TextareaField) Autosize() *TextareaField {
	f.autosize = true

	return f
}

// Placeholder sets the textarea's placeholder.
func (f *TextareaField) Placeholder(text lang.Text) *TextareaField {
	f.placeholder = text

	return f
}

// MinLength requires at least n characters.
func (f *TextareaField) MinLength(n int) *TextareaField {
	f.minLength = n

	return f
}

// MaxLength allows at most n characters.
func (f *TextareaField) MaxLength(n int) *TextareaField {
	f.maxLength = n

	return f
}

func (f *TextareaField) typeRules(schema.Context) []validation.Rule {
	var rules []validation.Rule
	if f.minLength > 0 {
		rules = append(rules, rule.Min(f.minLength))
	}
	if f.maxLength > 0 {
		rules = append(rules, rule.Max(f.maxLength))
	}

	return rules
}

// Node renders the field.
func (f *TextareaField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.textarea", wire.TextareaProps{
		FieldProps:  f.props(at),
		Placeholder: string(f.placeholder),
		Rows:        f.rows,
		Autosize:    f.autosize,
		MinLength:   f.minLength,
		MaxLength:   f.maxLength,
	}), nil
}
