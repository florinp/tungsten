package form

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// TagsInputField collects a list of short texts, typed one at a time.
type TagsInputField struct {
	FieldBase[*TagsInputField]
	placeholder lang.Text
	suggestions []string
	splitKeys   []string
	maxItems    int
}

// TagsInput returns a tags input bound to the state path name. Its value is
// a list of strings; its create-form value is an empty list.
func TagsInput(name string) *TagsInputField {
	f := &TagsInputField{splitKeys: []string{"Enter", ","}}
	f.FieldBase = newFieldBase(f, name)
	f.defaultVal = []any{}

	return f
}

// Placeholder sets the text shown in the empty input.
func (f *TagsInputField) Placeholder(text lang.Text) *TagsInputField {
	f.placeholder = text

	return f
}

// Suggestions offers tags to pick as the user types.
func (f *TagsInputField) Suggestions(tags ...string) *TagsInputField {
	f.suggestions = tags

	return f
}

// SplitKeys sets the keys that finish a tag. The default is Enter and ",".
func (f *TagsInputField) SplitKeys(keys ...string) *TagsInputField {
	f.splitKeys = keys

	return f
}

// MaxItems allows at most n tags.
func (f *TagsInputField) MaxItems(n int) *TagsInputField {
	f.maxItems = n

	return f
}

func (f *TagsInputField) typeRules(schema.Context) []validation.Rule {
	rules := []validation.Rule{rule.List, stringItems{}}
	if f.maxItems > 0 {
		rules = append(rules, rule.Max(f.maxItems))
	}

	return rules
}

// Node renders the field.
func (f *TagsInputField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.tags-input", wire.TagsInputProps{
		FieldProps:  f.props(at),
		Placeholder: string(f.placeholder),
		Suggestions: f.suggestions,
		SplitKeys:   f.splitKeys,
	}), nil
}

// stringItems requires every item of a list to be text.
type stringItems struct{}

func (stringItems) Validate(ctx context.Context, f validation.Field) error {
	list, _ := f.Value.([]any)
	for _, item := range list {
		if _, ok := item.(string); !ok {
			message, _ := lang.Lookup(ctx, "forms.tags.invalid")
			return f.Fail(message)
		}
	}

	return nil
}
