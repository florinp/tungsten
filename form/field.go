// Package form holds the form fields.
//
// Each field is a pointer builder created by a constructor named after its
// Filament counterpart, such as TextInput("title"). Methods shared by every
// field live on the embedded FieldBase and return the concrete field type, so
// chains such as form.TextInput("title").Label("Title").MaxLength(255) keep
// their type (ADR-005).
package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// FieldBase holds what every field shares. S is the concrete field type.
type FieldBase[S any] struct {
	self       S
	name       string
	label      string
	helperText string
	required   bool
	columnSpan int
	defaultVal any
	rules      []validation.Rule
}

func newFieldBase[S any](self S, name string) FieldBase[S] {
	return FieldBase[S]{self: self, name: name, columnSpan: 1}
}

// Name returns the field's state path.
func (b *FieldBase[S]) Name() string { return b.name }

// Label sets the field's label. The default is the name in words, such as
// "Published at" for "published_at".
func (b *FieldBase[S]) Label(label string) S {
	b.label = label

	return b.self
}

// HelperText sets the text shown below the field.
func (b *FieldBase[S]) HelperText(text string) S {
	b.helperText = text

	return b.self
}

// Required marks the field required, on the server and in the browser.
func (b *FieldBase[S]) Required() S {
	b.required = true

	return b.self
}

// Default sets the field's value on create forms.
func (b *FieldBase[S]) Default(value any) S {
	b.defaultVal = value

	return b.self
}

// ColumnSpan sets how many grid columns of its layout the field spans.
func (b *FieldBase[S]) ColumnSpan(n int) S {
	b.columnSpan = n

	return b.self
}

// ColumnSpanFull makes the field span every column of its layout.
func (b *FieldBase[S]) ColumnSpanFull() S {
	b.columnSpan = 0

	return b.self
}

// Rules adds Laravel for Go validation rules to the field, run after the
// rules its builder methods declare.
func (b *FieldBase[S]) Rules(rules ...validation.Rule) S {
	b.rules = append(b.rules, rules...)

	return b.self
}

// FieldInfo describes the field for filling, validating and saving.
func (b *FieldBase[S]) FieldInfo(schema.Context) schema.FieldInfo {
	var specific []validation.Rule
	if typed, ok := any(b.self).(interface{ typeRules() []validation.Rule }); ok {
		specific = typed.typeRules()
	}

	return schema.FieldInfo{
		Name:    b.name,
		Label:   b.labelText(),
		Rules:   b.baseRules(specific...),
		Default: b.defaultVal,
	}
}

func (b *FieldBase[S]) labelText() string {
	if b.label != "" {
		return b.label
	}

	return schema.Headline(b.name)
}

func (b *FieldBase[S]) props() wire.FieldProps {
	return wire.FieldProps{
		Label:      b.labelText(),
		HelperText: b.helperText,
		Required:   b.required,
		ColumnSpan: b.columnSpan,
	}
}

// baseRules returns the presence rule followed by the type-specific rules
// and then the developer's own.
func (b *FieldBase[S]) baseRules(specific ...validation.Rule) []validation.Rule {
	var rules []validation.Rule
	if b.required {
		rules = append(rules, rule.Required)
	}
	rules = append(rules, specific...)

	return append(rules, b.rules...)
}

func (b *FieldBase[S]) node(parent, typ string, props any) wire.Node {
	return wire.Node{
		ID:    schema.ChildID(parent, b.name),
		Type:  typ,
		Path:  b.name,
		Props: props,
	}
}
