package form

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// SelectField is a choice from a list of options. Submitted values must be
// one of the options.
type SelectField struct {
	FieldBase[*SelectField]
	choices
	relationship
	placeholder lang.Text
	searchable  bool
	multiple    bool
	preload     bool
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

// OptionsFrom computes the choices on the server, per request, such as
// cities of the chosen country. Pair it with DependsOn so the options are
// computed again when the fields they read change (ADR-002).
func (f *SelectField) OptionsFrom(fn func(c schema.Context) ([]Option, error)) *SelectField {
	f.from = fn

	return f
}

// Relationship makes the options the records of the record type's
// relationship named name, titled by their field titleField, such as
// Select("author_id").Relationship("author", "name").
//
// For a belongs_to relationship, the field is the foreign key, such as
// "author_id". With Multiple, the relationship is a belongs_to_many one,
// the field is named after it, such as "tags", and saving the form syncs
// the join table after the record is saved. The related records are those
// the panel's resource for their type lists, within its scope, or every
// row of their table when the panel has none; RelationshipQuery narrows
// them further.
func (f *SelectField) Relationship(name, titleField string) *SelectField {
	f.relName = name
	f.relTitle = titleField

	return f
}

// OptionsQuery makes the options the rows of the query fn returns, valued
// by keyColumn and titled by titleColumn, both qualified with their table,
// such as "users.id" and "users.name". Only those rows are accepted. A
// searchable select searches them on the server, through the panel's
// options endpoint.
func (f *SelectField) OptionsQuery(fn func(ctx context.Context) *db.Query, keyColumn, titleColumn string) *SelectField {
	f.direct = true
	f.b = &schema.RelationBinding{Query: fn}
	f.keyColumn = keyColumn
	f.titleColumn = titleColumn

	return f
}

// RelationshipQuery narrows the related records the field offers and
// accepts, such as to authors who are active.
func (f *SelectField) RelationshipQuery(fn func(ctx context.Context, q *db.Query) *db.Query) *SelectField {
	f.modify = fn

	return f
}

// Searchable lets the user type to filter the options. A relationship
// select then searches on the server, unless Preload is set.
func (f *SelectField) Searchable() *SelectField {
	f.searchable = true

	return f
}

// Preload ships every option of a searchable relationship select with the
// form, so it filters in the browser.
func (f *SelectField) Preload() *SelectField {
	f.preload = true

	return f
}

// Multiple lets the user choose any number of options; the value is a
// list.
func (f *SelectField) Multiple() *SelectField {
	f.multiple = true
	if f.defaultVal == nil {
		f.defaultVal = []any{}
	}

	return f
}

// IsMultiple reports whether the field holds several values.
func (f *SelectField) IsMultiple() bool { return f.multiple }

// Placeholder sets the text shown when nothing is chosen.
func (f *SelectField) Placeholder(text lang.Text) *SelectField {
	f.placeholder = text

	return f
}

// BindRelation binds the field to its relationship.
func (f *SelectField) BindRelation(b schema.RelationBinding) error {
	if !f.multiple {
		if err := f.bind(b, f.name, data.BelongsTo); err != nil {
			return err
		}
		if fk := b.Relation.ForeignKey(); fk != f.name {
			if field, ok := ownerField(b, fk); !ok || field != f.name {
				return fmt.Errorf("form: field %q: the belongs_to relationship %q is saved in the column %q, so name the field after that column", f.name, f.relName, fk)
			}
		}
		return nil
	}
	if f.name != f.relName {
		return fmt.Errorf("form: field %q: a multiple relationship select is named after its relationship, %q", f.name, f.relName)
	}

	return f.bind(b, f.name, data.BelongsToMany)
}

// ownerField returns the JSON name of the parent's foreign key column.
func ownerField(b schema.RelationBinding, column string) (string, bool) {
	if b.Owner == nil {
		return "", false
	}
	field, ok := b.Owner.FieldByColumn(column)

	return field.JSON, ok
}

// remote reports whether the browser searches the options on the server.
func (f *SelectField) remote() bool {
	return f.relationship.on() && f.searchable && !f.preload
}

// Related reports whether the value is a list of related keys, saved to a
// join table rather than to a column.
func (f *SelectField) Related() bool { return f.relName != "" && f.multiple }

// LoadState returns the keys of the record's related records, as text.
func (f *SelectField) LoadState(c schema.Context) (any, error) { return loadKeys(c, &f.relationship) }

// SaveState syncs the record's related records to the chosen keys.
func (f *SelectField) SaveState(c schema.Context, value any) error {
	return syncKeys(c, &f.relationship, value)
}

// FormatState shows a belongs_to key as text, as the options carry it.
func (f *SelectField) FormatState(_ schema.Context, value any) (any, error) {
	if f.relName == "" || f.multiple || value == nil {
		return value, nil
	}

	return keyText(value), nil
}

// DehydrateState converts a chosen belongs_to key back to the key's type.
func (f *SelectField) DehydrateState(_ schema.Context, value any) (any, error) {
	if f.relName == "" || f.multiple {
		return value, nil
	}
	keys := f.parseKeys(keysOf(value))
	if len(keys) == 0 {
		return nil, nil
	}

	return keys[0], nil
}

// SearchOptions answers the options endpoint for a remote select.
func (f *SelectField) SearchOptions(c schema.Context, search string) (wire.OptionsResult, error) {
	if !f.remote() {
		return wire.OptionsResult{}, errNotSearchable
	}

	return f.search(c, search)
}

func (f *SelectField) typeRules(c schema.Context) []validation.Rule {
	var rules []validation.Rule
	if f.multiple {
		rules = append(rules, rule.List)
	}
	if f.relationship.on() {
		return append(rules, f.existsRule())
	}

	return append(rules, f.rule(c)...)
}

// Node renders the field.
func (f *SelectField) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	var (
		options []Option
		err     error
	)
	switch {
	case f.remote():
		value, _ := c.State.Path(at.Path(f.name))
		options, err = f.chosen(c, keysOf(value))
	case f.relationship.on():
		options, err = f.all(c)
	default:
		options, err = f.list(c)
	}
	if err != nil {
		return wire.Node{}, err
	}

	return f.node(at, "field.select", wire.SelectProps{
		FieldProps:  f.props(at),
		Placeholder: string(f.placeholder),
		Options:     wireOptions(options),
		Searchable:  f.searchable,
		Multiple:    f.multiple,
		Remote:      f.remote(),
	}), nil
}
