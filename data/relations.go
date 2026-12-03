package data

import (
	"cmp"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"go.laravel.com/db"
)

// RelationKind is the kind of a relationship, as its model tag names it.
type RelationKind string

const (
	BelongsTo     RelationKind = "belongs_to"
	HasOne        RelationKind = "has_one"
	HasMany       RelationKind = "has_many"
	BelongsToMany RelationKind = "belongs_to_many"
)

// Relation is a relationship field of a model, declared with a model tag
// such as model:"has_many" (https://laravel.com/go/docs/model-relationships).
// Laravel for Go has no API for this metadata, so the tags are read here
// with the same naming rules.
type Relation struct {
	// Name is the relationship's name: its field's name in snake case.
	Name string
	Kind RelationKind
	// Related is the related model's type.
	Related reflect.Type
	// Count is the JSON name of the field that model:"count" fills with
	// the number of related rows, or "".
	Count string
	// Scoped relationships keep only the rows a scope method allows.
	Scoped bool
	// Index is the relationship field's index in the parent struct.
	Index []int

	parent                             *FieldMap
	foreignKey, ownerKey, localKey     string
	table, parentColumn, relatedColumn string
}

// Relation returns the relationship named name.
func (m *FieldMap) Relation(name string) (*Relation, bool) {
	r, ok := m.relations[name]

	return r, ok
}

// Relations returns the relationships, in field order.
func (m *FieldMap) Relations() []*Relation {
	out := make([]*Relation, len(m.order))
	for i, name := range m.order {
		out[i] = m.relations[name]
	}

	return out
}

// RelatedFields returns the related model's field map.
func (r *Relation) RelatedFields() (*FieldMap, error) {
	return FieldMapOf(r.Related)
}

// ForeignKey returns the column that links the two models: the parent's
// column for belongs_to, and the related model's column for has_one and
// has_many.
func (r *Relation) ForeignKey() string {
	if r.Kind == BelongsTo {
		return cmp.Or(r.foreignKey, r.Name+"_id")
	}

	return cmp.Or(r.foreignKey, db.ColumnName(r.parent.typ.Name())+"_id")
}

// OwnerKey returns the related model's column a belongs_to foreign key
// holds: its key unless the tag names another.
func (r *Relation) OwnerKey() (string, error) {
	if r.ownerKey != "" {
		return r.ownerKey, nil
	}
	related, err := r.RelatedFields()
	if err != nil {
		return "", err
	}

	return related.Key().Column, nil
}

// LocalKey returns the parent's column that a has_one or has_many foreign
// key holds: its key unless the tag names another.
func (r *Relation) LocalKey() string {
	return cmp.Or(r.localKey, r.parent.key.Column)
}

// JoinTable returns a belongs_to_many relationship's join table and its two
// key columns.
func (r *Relation) JoinTable() (table, parentColumn, relatedColumn string) {
	names := []string{db.ColumnName(r.parent.typ.Name()), db.ColumnName(r.Related.Name())}
	if names[1] < names[0] {
		names[0], names[1] = names[1], names[0]
	}

	return cmp.Or(r.table, strings.Join(names, "_")),
		cmp.Or(r.parentColumn, db.ColumnName(r.parent.typ.Name())+"_id"),
		cmp.Or(r.relatedColumn, db.ColumnName(r.Related.Name())+"_id")
}

// readRelations reads the fields with a model tag.
func (m *FieldMap) readRelations() error {
	t := m.typ
	counts := map[string]string{}
	for i := range t.NumField() {
		f := t.Field(i)
		tag, ok := f.Tag.Lookup("model")
		if !ok || !f.IsExported() {
			continue
		}
		kind, opts, _ := strings.Cut(tag, ",")
		if kind == "count" {
			name, ok := jsonName(f)
			if ok {
				counts[db.ColumnName(strings.TrimSuffix(f.Name, "Count"))] = name
			}
			continue
		}
		if strings.Contains(kind, "=") || kind == "join" {
			continue
		}

		related := f.Type
		for related.Kind() == reflect.Pointer || related.Kind() == reflect.Slice {
			related = related.Elem()
		}
		r := &Relation{Name: db.ColumnName(f.Name), Kind: RelationKind(kind), Related: related, Index: f.Index, parent: m}
		for opt := range strings.SplitSeq(opts, ",") {
			key, value, _ := strings.Cut(opt, "=")
			switch key {
			case "foreign_key":
				r.foreignKey = value
			case "owner_key":
				r.ownerKey = value
			case "local_key":
				r.localKey = value
			case "table":
				r.table = value
			case "parent_column":
				r.parentColumn = value
			case "related_column":
				r.relatedColumn = value
			case "scope":
				r.Scoped = true
			}
		}
		if related.Kind() != reflect.Struct && related.Kind() != reflect.Interface {
			return fmt.Errorf("data: %s.%s is a relationship to %s, which is not a model", t, f.Name, f.Type)
		}
		m.relations[r.Name] = r
		m.order = append(m.order, r.Name)
	}
	for name, field := range counts {
		if r, ok := m.relations[name]; ok {
			r.Count = field
		}
	}

	return nil
}

// Column is a table column or infolist entry's path resolved against a
// record type: a field of the type, or a field of a related model, such as
// "author.name".
type Column struct {
	// Relations are the relationships the path passes through, in order.
	Relations []*Relation
	// Field is the field the path ends at, on the last related model.
	Field MappedField
}

// RelationPath returns the dotted relationship path, such as
// "author" or "comments.user", or "" for a field of the record type.
func (c Column) RelationPath() string {
	names := make([]string, len(c.Relations))
	for i, r := range c.Relations {
		names[i] = r.Name
	}

	return strings.Join(names, ".")
}

// Resolve resolves a dotted path, such as "author.name", through the record
// type's relationships to a field.
func (m *FieldMap) Resolve(path string) (Column, error) {
	parts := strings.Split(path, ".")
	fields := m
	var col Column
	for _, part := range parts[:len(parts)-1] {
		r, ok := fields.Relation(part)
		if !ok {
			return Column{}, fmt.Errorf("%s has no relationship %q", fields.typ, part)
		}
		if r.Related.Kind() != reflect.Struct {
			return Column{}, fmt.Errorf("%s's relationship %q is polymorphic, so its columns can't be read by name", fields.typ, part)
		}
		related, err := r.RelatedFields()
		if err != nil {
			return Column{}, err
		}
		col.Relations = append(col.Relations, r)
		fields = related
	}
	last := parts[len(parts)-1]
	field, ok := fields.Field(last)
	if !ok {
		return Column{}, fmt.Errorf("%s has no field with JSON name %q", fields.typ, last)
	}
	col.Field = field

	return col, nil
}

// SortSubquery returns the scalar subquery that sorts records by a
// column of a belongs_to related model: the related row's value of
// column. Other relationships hold many rows, or none, so they can't sort.
func (r *Relation) SortSubquery(column string) (*db.Query, error) {
	if r.Kind != BelongsTo || r.Scoped {
		return nil, fmt.Errorf("only an unscoped belongs_to relationship can sort, and %q is a %s", r.Name, r.Kind)
	}
	related, err := r.RelatedFields()
	if err != nil {
		return nil, err
	}
	owner, err := r.OwnerKey()
	if err != nil {
		return nil, err
	}

	// The alias keeps a relationship to the parent's own table, such as a
	// category's parent, from reading the inner table as the outer one.
	const alias = "tungsten_sort"

	return db.Table(related.table+" as "+alias).
		Select(alias+"."+column).
		WhereColumn(alias+"."+owner, "=", r.parent.Column(r.ForeignKey())).
		Limit(1), nil
}

// LocalValue returns the value of a has_one or has_many relationship's
// local key in owner, a pointer to the parent record.
func (r *Relation) LocalValue(owner any) (any, bool) {
	v := reflect.ValueOf(owner)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil, false
		}
		v = v.Elem()
	}
	if v.Type() != r.parent.typ {
		return nil, false
	}
	field, ok := r.parent.FieldByColumn(r.LocalKey())
	if !ok {
		return nil, false
	}

	return v.FieldByIndex(field.Index).Interface(), true
}

// ParseKey converts a key sent as text to the kind of field f, so integer
// keys are bound as integers on every database. Text that is not a valid
// integer for an integer field reports false.
func ParseKey(f MappedField, key string) (any, bool) {
	t := f.Type
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(key, 10, 64)
		return n, err == nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(key, 10, 64)
		return n, err == nil
	}

	return key, true
}
