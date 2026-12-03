package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/internal/validate"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// TextInputField is a single-line text input.
type TextInputField struct {
	FieldBase[*TextInputField]
	inputType    string
	placeholder  lang.Text
	minLength    int
	maxLength    int
	numeric      bool
	integer      bool
	minValue     *float64
	maxValue     *float64
	step         *float64
	prefix       lang.Text
	suffix       lang.Text
	prefixIcon   icon.Icon
	suffixIcon   icon.Icon
	mask         string
	revealable   bool
	autocomplete string
	regex        string
	confirmed    bool
}

// TextInput returns a text input bound to the state path name.
func TextInput(name string) *TextInputField {
	f := &TextInputField{inputType: "text"}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Placeholder sets the input's placeholder.
func (f *TextInputField) Placeholder(text lang.Text) *TextInputField {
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

// URL makes the input a URL input and validates the address.
func (f *TextInputField) URL() *TextInputField {
	f.inputType = "url"

	return f
}

// Tel makes the input a telephone number input.
func (f *TextInputField) Tel() *TextInputField {
	f.inputType = "tel"

	return f
}

// Password makes the input hide what is typed.
func (f *TextInputField) Password() *TextInputField {
	f.inputType = "password"

	return f
}

// Revealable adds a button that shows a password.
func (f *TextInputField) Revealable() *TextInputField {
	f.revealable = true

	return f
}

// Numeric makes the input a number input whose value is a number, and
// validates it as one.
func (f *TextInputField) Numeric() *TextInputField {
	f.inputType = "number"
	f.numeric = true

	return f
}

// Integer makes the input a number input that accepts whole numbers only.
func (f *TextInputField) Integer() *TextInputField {
	f.Numeric()
	f.integer = true
	if f.step == nil {
		one := 1.0
		f.step = &one
	}

	return f
}

// MinValue requires a number of at least n. It makes the input numeric.
func (f *TextInputField) MinValue(n float64) *TextInputField {
	f.Numeric()
	f.minValue = &n

	return f
}

// MaxValue requires a number of at most n. It makes the input numeric.
func (f *TextInputField) MaxValue(n float64) *TextInputField {
	f.Numeric()
	f.maxValue = &n

	return f
}

// Step sets the amount the number input's arrows change the value by.
func (f *TextInputField) Step(n float64) *TextInputField {
	f.step = &n

	return f
}

// Prefix shows text before the value, such as "$" or "https://".
func (f *TextInputField) Prefix(text lang.Text) *TextInputField {
	f.prefix = text

	return f
}

// Suffix shows text after the value, such as "kg".
func (f *TextInputField) Suffix(text lang.Text) *TextInputField {
	f.suffix = text

	return f
}

// PrefixIcon shows an icon before the value.
func (f *TextInputField) PrefixIcon(i icon.Icon) *TextInputField {
	f.prefixIcon = i

	return f
}

// SuffixIcon shows an icon after the value.
func (f *TextInputField) SuffixIcon(i icon.Icon) *TextInputField {
	f.suffixIcon = i

	return f
}

// Mask formats the value as it is typed. In pattern, "0" is a digit, "a" a
// letter, "*" a letter or digit, and "\\" makes the next character literal;
// every other character is a literal, such as "(000) 000-0000". The value
// is saved with the mask's literals.
func (f *TextInputField) Mask(pattern string) *TextInputField {
	f.mask = pattern

	return f
}

// Regex requires the value to match the regular expression pattern.
func (f *TextInputField) Regex(pattern string) *TextInputField {
	f.regex = pattern

	return f
}

// Confirmed requires the value to equal the field named like this one with
// a "_confirmation" suffix, such as "password_confirmation". Declare that
// field with Dehydrated(false).
func (f *TextInputField) Confirmed() *TextInputField {
	f.confirmed = true

	return f
}

// Autocomplete sets the input's autocomplete attribute, such as "email".
func (f *TextInputField) Autocomplete(value string) *TextInputField {
	f.autocomplete = value

	return f
}

func (f *TextInputField) typeRules(schema.Context) []validation.Rule {
	var rules []validation.Rule
	switch {
	case f.integer:
		rules = append(rules, rule.Integer)
	case f.numeric:
		rules = append(rules, rule.Numeric)
	}
	if f.minValue != nil {
		rules = append(rules, rule.Min(*f.minValue))
	}
	if f.maxValue != nil {
		rules = append(rules, rule.Max(*f.maxValue))
	}
	if f.minLength > 0 {
		rules = append(rules, rule.Min(f.minLength))
	}
	if f.maxLength > 0 {
		rules = append(rules, rule.Max(f.maxLength))
	}
	switch f.inputType {
	case "email":
		rules = append(rules, rule.Email)
	case "url":
		rules = append(rules, rule.URL)
	}
	if f.regex != "" {
		rules = append(rules, rule.Regex(f.regex))
	}
	if f.confirmed {
		rules = append(rules, validate.Confirmed())
	}

	return rules
}

// Node renders the field.
func (f *TextInputField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.text-input", wire.TextInputProps{
		FieldProps:   f.props(at),
		InputType:    f.inputType,
		Placeholder:  string(f.placeholder),
		MinLength:    f.minLength,
		MaxLength:    f.maxLength,
		Min:          f.minValue,
		Max:          f.maxValue,
		Step:         f.step,
		Prefix:       string(f.prefix),
		Suffix:       string(f.suffix),
		PrefixIcon:   string(f.prefixIcon),
		SuffixIcon:   string(f.suffixIcon),
		Mask:         f.mask,
		Revealable:   f.revealable,
		Autocomplete: f.autocomplete,
	}), nil
}
