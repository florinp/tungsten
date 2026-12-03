package form

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// RepeaterField edits a list of items, each with the same fields, such as a
// db.JSON[[]Variant] column. Items are added, removed and reordered in the
// browser without a request; each item's fields are validated where they
// sit, with errors such as "items.2.name" (ADR-002, ADR-008).
type RepeaterField struct {
	FieldBase[*RepeaterField]
	components  []schema.Component
	simple      bool
	minItems    int
	maxItems    int
	addable     bool
	deletable   bool
	reorderable bool
	cloneable   bool
	collapsible bool
	addLabel    lang.Text
	itemLabel   string
	columns     schema.Grid
	items       relatedItems
	orderColumn string
}

// Repeater returns a repeater bound to the state path name. Its
// create-form value is an empty list.
func Repeater(name string) *RepeaterField {
	f := &RepeaterField{addable: true, deletable: true, reorderable: true, columns: schema.Grid{Default: 1}}
	f.FieldBase = newFieldBase(f, name)
	f.defaultVal = []any{}

	return f
}

// Schema sets the fields of each item. Their names are paths inside the
// item, and their conditions' paths are relative to the item unless they
// start with "/".
func (f *RepeaterField) Schema(components ...schema.Component) *RepeaterField {
	f.components = components
	f.simple = false

	return f
}

// Simple makes each item a single value, edited by field, such as a list of
// strings. The field's name is ignored.
func (f *RepeaterField) Simple(field schema.Field) *RepeaterField {
	f.components = []schema.Component{simpleItem{field}}
	f.simple = true

	return f
}

// MinItems requires at least n items.
func (f *RepeaterField) MinItems(n int) *RepeaterField {
	f.minItems = n

	return f
}

// MaxItems allows at most n items.
func (f *RepeaterField) MaxItems(n int) *RepeaterField {
	f.maxItems = n

	return f
}

// Addable sets whether the user may add items.
func (f *RepeaterField) Addable(on bool) *RepeaterField {
	f.addable = on

	return f
}

// Deletable sets whether the user may delete items.
func (f *RepeaterField) Deletable(on bool) *RepeaterField {
	f.deletable = on

	return f
}

// Reorderable sets whether the user may move items.
func (f *RepeaterField) Reorderable(on bool) *RepeaterField {
	f.reorderable = on

	return f
}

// Cloneable lets the user duplicate an item.
func (f *RepeaterField) Cloneable() *RepeaterField {
	f.cloneable = true

	return f
}

// Collapsible lets the user fold items away.
func (f *RepeaterField) Collapsible() *RepeaterField {
	f.collapsible = true

	return f
}

// AddLabel sets the label of the button that adds an item.
func (f *RepeaterField) AddLabel(label lang.Text) *RepeaterField {
	f.addLabel = label

	return f
}

// ItemLabel titles each item with the value at path inside it.
func (f *RepeaterField) ItemLabel(path string) *RepeaterField {
	f.itemLabel = path

	return f
}

// Grid lays each item's fields out in n columns.
func (f *RepeaterField) Grid(n int) *RepeaterField {
	f.columns = schema.Grid{Default: 1, MD: n}

	return f
}

// ItemComponents returns the components of one item.
func (f *RepeaterField) ItemComponents() []schema.Component { return f.components }

func (f *RepeaterField) typeRules(schema.Context) []validation.Rule {
	rules := []validation.Rule{rule.List}
	if f.minItems > 0 {
		rules = append(rules, rule.Min(f.minItems))
	}
	if f.maxItems > 0 {
		rules = append(rules, rule.Max(f.maxItems))
	}

	return rules
}

// Node renders the repeater, with its item template as its children.
func (f *RepeaterField) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	id := f.ID(at)
	children, err := schema.RenderAll(c, at.Item(id, at.Path(f.name)), f.components)
	if err != nil {
		return wire.Node{}, err
	}
	addLabel := f.addLabel
	if addLabel == "" {
		addLabel = lang.Key("forms.repeater.add")
	}

	node := f.node(at, "field.repeater", wire.RepeaterProps{
		FieldProps:  f.props(at),
		Simple:      f.simple,
		MinItems:    f.minItems,
		MaxItems:    f.maxItems,
		Addable:     f.addable,
		Deletable:   f.deletable,
		Reorderable: f.reorderable,
		Cloneable:   f.cloneable,
		Collapsible: f.collapsible,
		AddLabel:    string(addLabel),
		ItemLabel:   f.itemLabel,
		ItemKey:     f.ItemKey(),
		Columns:     f.columns,
	})
	node.Children = children

	return node, nil
}

// simpleItem is the one field of a simple repeater's item: the item itself,
// so its name is "".
type simpleItem struct {
	schema.Field
}

func (s simpleItem) ID(at schema.Location) string { return at.FieldID("") }

func (s simpleItem) FieldInfo(c schema.Context) schema.FieldInfo {
	info := s.Field.FieldInfo(c)
	info.Name = ""

	return info
}

func (s simpleItem) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	node, err := s.Field.Node(c, at)
	if err != nil {
		return node, err
	}
	node.ID = at.FieldID("")
	node.Path = at.Path("")

	return node, nil
}
