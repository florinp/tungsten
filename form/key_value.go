package form

import (
	"context"

	"go.laravel.com/validation"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// KeyValueField edits an object of string keys and values, such as a
// db.JSON[map[string]string] column, as rows of two inputs.
type KeyValueField struct {
	FieldBase[*KeyValueField]
	keyLabel         lang.Text
	valueLabel       lang.Text
	keyPlaceholder   lang.Text
	valuePlaceholder lang.Text
	addLabel         lang.Text
	addable          bool
	deletable        bool
	editableKeys     bool
}

// KeyValue returns a key-value editor bound to the state path name. Its
// create-form value is an empty object.
func KeyValue(name string) *KeyValueField {
	f := &KeyValueField{keyLabel: lang.Key("forms.key-value.key"), valueLabel: lang.Key("forms.key-value.value"), addLabel: lang.Key("forms.key-value.add"), addable: true, deletable: true, editableKeys: true}
	f.FieldBase = newFieldBase(f, name)
	f.defaultVal = map[string]any{}

	return f
}

// KeyLabel sets the heading of the keys column.
func (f *KeyValueField) KeyLabel(label lang.Text) *KeyValueField {
	f.keyLabel = label

	return f
}

// ValueLabel sets the heading of the values column.
func (f *KeyValueField) ValueLabel(label lang.Text) *KeyValueField {
	f.valueLabel = label

	return f
}

// KeyPlaceholder sets the placeholder of key inputs.
func (f *KeyValueField) KeyPlaceholder(text lang.Text) *KeyValueField {
	f.keyPlaceholder = text

	return f
}

// ValuePlaceholder sets the placeholder of value inputs.
func (f *KeyValueField) ValuePlaceholder(text lang.Text) *KeyValueField {
	f.valuePlaceholder = text

	return f
}

// AddLabel sets the label of the button that adds a row.
func (f *KeyValueField) AddLabel(label lang.Text) *KeyValueField {
	f.addLabel = label

	return f
}

// Addable sets whether the user may add rows.
func (f *KeyValueField) Addable(on bool) *KeyValueField {
	f.addable = on

	return f
}

// Deletable sets whether the user may delete rows.
func (f *KeyValueField) Deletable(on bool) *KeyValueField {
	f.deletable = on

	return f
}

// EditableKeys sets whether the user may change existing keys.
func (f *KeyValueField) EditableKeys(on bool) *KeyValueField {
	f.editableKeys = on

	return f
}

func (f *KeyValueField) typeRules(schema.Context) []validation.Rule {
	return []validation.Rule{stringMap{}}
}

// Node renders the field.
func (f *KeyValueField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.key-value", wire.KeyValueProps{
		FieldProps:       f.props(at),
		KeyLabel:         string(f.keyLabel),
		ValueLabel:       string(f.valueLabel),
		KeyPlaceholder:   string(f.keyPlaceholder),
		ValuePlaceholder: string(f.valuePlaceholder),
		AddLabel:         string(f.addLabel),
		Addable:          f.addable,
		Deletable:        f.deletable,
		EditableKeys:     f.editableKeys,
	}), nil
}

// stringMap requires an object whose values are all text.
type stringMap struct{}

func (stringMap) Validate(ctx context.Context, f validation.Field) error {
	m, ok := f.Value.(map[string]any)
	if ok {
		for _, v := range m {
			if _, isText := v.(string); !isText {
				ok = false
				break
			}
		}
	}
	if ok {
		return nil
	}

	message, _ := lang.Lookup(ctx, "forms.key-value.invalid")

	return f.Fail(message)
}
