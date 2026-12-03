package form

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// CheckboxListField picks any number of options; its value is a list of
// option values.
type CheckboxListField struct {
	FieldBase[*CheckboxListField]
	choices
	relationship
	columns        int
	searchable     bool
	bulkToggleable bool
	minItems       int
	maxItems       int
}

// CheckboxList returns a list of checkboxes bound to the state path name.
// Its create-form value is an empty list.
func CheckboxList(name string) *CheckboxListField {
	f := &CheckboxListField{columns: 1}
	f.FieldBase = newFieldBase(f, name)
	f.defaultVal = []any{}

	return f
}

// Options sets the choices.
func (f *CheckboxListField) Options(options ...Option) *CheckboxListField {
	f.options = options

	return f
}

// OptionsFrom computes the choices on the server; see SelectField.OptionsFrom.
func (f *CheckboxListField) OptionsFrom(fn func(c schema.Context) ([]Option, error)) *CheckboxListField {
	f.from = fn

	return f
}

// Relationship makes the options the records of the record type's
// belongs_to_many relationship named name, titled by their field
// titleField, such as CheckboxList("tags").Relationship("tags", "name").
// The field is named after the relationship. Saving the form syncs the
// join table after the record is saved; see SelectField.Relationship.
func (f *CheckboxListField) Relationship(name, titleField string) *CheckboxListField {
	f.relName = name
	f.relTitle = titleField

	return f
}

// RelationshipQuery narrows the related records the field offers and
// accepts.
func (f *CheckboxListField) RelationshipQuery(fn func(ctx context.Context, q *db.Query) *db.Query) *CheckboxListField {
	f.modify = fn

	return f
}

// BindRelation binds the field to its relationship.
func (f *CheckboxListField) BindRelation(b schema.RelationBinding) error {
	if f.name != f.relName {
		return fmt.Errorf("form: field %q: a relationship checkbox list is named after its relationship, %q", f.name, f.relName)
	}

	return f.bind(b, f.name, data.BelongsToMany)
}

// Related reports whether the value is a list of related keys.
func (f *CheckboxListField) Related() bool { return f.relationship.on() }

// LoadState returns the keys of the record's related records, as text.
func (f *CheckboxListField) LoadState(c schema.Context) (any, error) {
	return loadKeys(c, &f.relationship)
}

// SaveState syncs the record's related records to the ticked keys.
func (f *CheckboxListField) SaveState(c schema.Context, value any) error {
	return syncKeys(c, &f.relationship, value)
}

// Columns lays the options out in n columns.
func (f *CheckboxListField) Columns(n int) *CheckboxListField {
	f.columns = n

	return f
}

// Searchable adds a box that filters the options.
func (f *CheckboxListField) Searchable() *CheckboxListField {
	f.searchable = true

	return f
}

// BulkToggleable adds buttons that tick and untick every option.
func (f *CheckboxListField) BulkToggleable() *CheckboxListField {
	f.bulkToggleable = true

	return f
}

// MinItems requires at least n ticked options.
func (f *CheckboxListField) MinItems(n int) *CheckboxListField {
	f.minItems = n

	return f
}

// MaxItems allows at most n ticked options.
func (f *CheckboxListField) MaxItems(n int) *CheckboxListField {
	f.maxItems = n

	return f
}

func (f *CheckboxListField) typeRules(c schema.Context) []validation.Rule {
	rules := []validation.Rule{rule.List}
	if f.minItems > 0 {
		rules = append(rules, rule.Min(f.minItems))
	}
	if f.maxItems > 0 {
		rules = append(rules, rule.Max(f.maxItems))
	}

	if f.relationship.on() {
		return append(rules, f.existsRule())
	}

	return append(rules, f.rule(c)...)
}

// Node renders the field.
func (f *CheckboxListField) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	var (
		options []Option
		err     error
	)
	if f.relationship.on() {
		options, err = f.all(c)
	} else {
		options, err = f.list(c)
	}
	if err != nil {
		return wire.Node{}, err
	}

	return f.node(at, "field.checkbox-list", wire.CheckboxListProps{
		FieldProps:     f.props(at),
		Options:        wireOptions(options),
		Columns:        f.columns,
		Searchable:     f.searchable,
		BulkToggleable: f.bulkToggleable,
	}), nil
}
