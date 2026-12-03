package data

import (
	"fmt"
	"reflect"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// FieldMap maps the state keys of a record type, which are its JSON names,
// to struct fields and database columns. It is built once per type.
type FieldMap struct {
	typ    reflect.Type
	fields map[string]MappedField
	key    MappedField
}

// MappedField is one struct field that has both a JSON name and a column.
type MappedField struct {
	JSON   string
	Column string
	Index  []int
	Type   reflect.Type
}

// NewFieldMap builds the field map of T, which must be a model struct with a
// primary key.
func NewFieldMap[T any]() (*FieldMap, error) {
	t := reflect.TypeFor[T]()
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("data: %s is not a struct", t)
	}
	keyField, err := model.KeyField(t)
	if err != nil {
		return nil, fmt.Errorf("data: %s has no primary key: %w", t, err)
	}

	m := &FieldMap{typ: t, fields: map[string]MappedField{}}
	for _, f := range db.Fields(t) {
		sf := t.FieldByIndex(f.Index)
		name, ok := jsonName(sf)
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

	return m, nil
}

// Field returns the field with JSON name name.
func (m *FieldMap) Field(name string) (MappedField, bool) {
	f, ok := m.fields[name]

	return f, ok
}

// Key returns the primary key field.
func (m *FieldMap) Key() MappedField { return m.key }

// Type returns the record type.
func (m *FieldMap) Type() reflect.Type { return m.typ }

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
