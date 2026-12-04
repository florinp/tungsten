package data

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// FieldMap maps the state keys of a record type, which are its JSON names,
// to struct fields and database columns, and lists the type's
// relationships. It is built once per type.
type FieldMap struct {
	typ    reflect.Type
	table  string
	fields map[string]MappedField
	// columns holds every field with a column, JSON name or not.
	columns   map[string]MappedField
	key       MappedField
	relations map[string]*Relation
	// order lists the relationships in field order.
	order []string
}

// MappedField is one struct field that has both a JSON name and a column.
type MappedField struct {
	JSON   string
	Column string
	Index  []int
	Type   reflect.Type
}

// Nullable reports whether the field can hold NULL: a pointer.
func (f MappedField) Nullable() bool { return f.Type.Kind() == reflect.Pointer }

var fieldMaps sync.Map

// NewFieldMap builds the field map of T, which must be a model struct with a
// primary key.
func NewFieldMap[T any]() (*FieldMap, error) {
	return FieldMapOf(reflect.TypeFor[T]())
}

// FieldMapOf returns the field map of the model struct type t. Maps are
// built once per type and shared, so callers must not change them.
func FieldMapOf(t reflect.Type) (*FieldMap, error) {
	if m, ok := fieldMaps.Load(t); ok {
		return m.(*FieldMap), nil
	}
	m, err := newFieldMap(t)
	if err != nil {
		return nil, err
	}
	stored, _ := fieldMaps.LoadOrStore(t, m)

	return stored.(*FieldMap), nil
}

func newFieldMap(t reflect.Type) (*FieldMap, error) {
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("data: %s is not a struct", t)
	}
	keyField, err := model.KeyField(t)
	if err != nil {
		return nil, fmt.Errorf("data: %s has no primary key: %w", t, err)
	}

	m := &FieldMap{typ: t, table: TableName(t), fields: map[string]MappedField{}, columns: map[string]MappedField{}, relations: map[string]*Relation{}}
	for _, f := range db.Fields(t) {
		sf := t.FieldByIndex(f.Index)
		name, ok := jsonName(sf)
		if _, seen := m.columns[f.Column]; !seen {
			m.columns[f.Column] = MappedField{JSON: name, Column: f.Column, Index: f.Index, Type: sf.Type}
		}
		if !ok {
			continue
		}
		mapped := MappedField{JSON: name, Column: f.Column, Index: f.Index, Type: sf.Type}
		m.fields[name] = mapped
		if sf.Name == keyField.Name && len(f.Index) == len(keyField.Index) {
			m.key = mapped
		}
	}
	if m.key.Column == "" {
		return nil, fmt.Errorf("data: %s's primary key %s has no column", t, keyField.Name)
	}
	if err := m.readRelations(); err != nil {
		return nil, err
	}

	return m, nil
}

// Field returns the field with JSON name name.
func (m *FieldMap) Field(name string) (MappedField, bool) {
	f, ok := m.fields[name]

	return f, ok
}

// FieldByColumn returns the field whose column is column.
func (m *FieldMap) FieldByColumn(column string) (MappedField, bool) {
	for _, f := range m.fields {
		if f.Column == column {
			return f, true
		}
	}

	return MappedField{}, false
}

// ColumnField returns the field whose column is column, including fields
// without a JSON name, such as one tagged json:"-".
func (m *FieldMap) ColumnField(column string) (MappedField, bool) {
	f, ok := m.columns[column]

	return f, ok
}

// Key returns the primary key field.
func (m *FieldMap) Key() MappedField { return m.key }

// Type returns the record type.
func (m *FieldMap) Type() reflect.Type { return m.typ }

// Table returns the record type's table.
func (m *FieldMap) Table() string { return m.table }

// Column returns column qualified with the record type's table.
func (m *FieldMap) Column(column string) string { return m.table + "." + column }

// TableName returns the table of the model struct type t, as Laravel for
// Go names it: its TableName method's answer, or its name in plural snake
// case.
func TableName(t reflect.Type) string {
	if named, ok := reflect.New(t).Interface().(interface{ TableName() string }); ok {
		return named.TableName()
	}

	return db.TableName(t.Name())
}

func jsonName(sf reflect.StructField) (string, bool) {
	tag := sf.Tag.Get("json")
	if tag == "-" {
		return "", false
	}
	name, _, _ := strings.Cut(tag, ",")
	if name == "" {
		name = sf.Name
	}

	return name, true
}
