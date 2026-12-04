package form

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"reflect"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/schema"
)

// ItemKey is the state key under which each item of a relationship
// repeater carries its record's key. Items without one are new.
const ItemKey = "id"

// RelationshipOf makes the repeater's items the C records of the record
// type's has_many relationship named name, such as
// Repeater("comments").RelationshipOf[models.Comment]("comments"). The
// repeater is named after the relationship, and its item fields are
// fields of C.
//
// The form loads the records with the record, each item carrying its key.
// Saving the form, after the record is saved, deletes the records whose
// items were removed, updates the others and creates the new ones, all
// through the model's hooks. An item whose key is not one of the loaded
// records is created as a new record, so a browser cannot change another
// record's rows.
func (f *RepeaterField) RelationshipOf[C any](name string) *RepeaterField {
	f.items = &hasMany[C]{relation: name}

	return f
}

// OrderColumn writes each related record's position in the repeater,
// from 0, to column, and loads them in that order.
func (f *RepeaterField) OrderColumn(column string) *RepeaterField {
	f.orderColumn = column

	return f
}

// relatedItems loads and saves a relationship repeater's records.
type relatedItems interface {
	name() string
	bind(b schema.RelationBinding, fields []string, order string) error
	load(ctx context.Context, owner any) ([]map[string]any, error)
	save(ctx context.Context, owner any, items []map[string]any) error
}

// RelationName returns the relationship of a relationship repeater, or "".
func (f *RepeaterField) RelationName() string {
	if f.items == nil {
		return ""
	}

	return f.items.name()
}

// BindRelation binds a relationship repeater.
func (f *RepeaterField) BindRelation(b schema.RelationBinding) error {
	if f.name != f.items.name() {
		return fmt.Errorf("form: repeater %q: a relationship repeater is named after its relationship, %q", f.name, f.items.name())
	}
	if b.Relation.Kind != data.HasMany {
		return fmt.Errorf("form: repeater %q: relationship %q is a %s, but RelationshipOf needs a has_many relationship", f.name, f.items.name(), b.Relation.Kind)
	}
	if f.simple {
		return fmt.Errorf("form: repeater %q: a relationship repeater needs Schema, not Simple", f.name)
	}

	return f.items.bind(b, f.itemFields(), f.orderColumn)
}

// itemFields returns the names of the item template's fields.
func (f *RepeaterField) itemFields() []string {
	var names []string
	for _, field := range schema.New("item").Components(f.components...).Fields() {
		names = append(names, field.FieldInfo(schema.Context{Context: context.Background()}).Name)
	}

	return names
}

// Related reports whether the items are related records.
func (f *RepeaterField) Related() bool { return f.items != nil }

// LoadState returns the items of the record's related records.
func (f *RepeaterField) LoadState(c schema.Context) (any, error) {
	if c.Record == nil {
		return []any{}, nil
	}
	items, err := f.items.load(c, c.Record)
	if err != nil {
		return nil, err
	}
	out := make([]any, len(items))
	for i, item := range items {
		out[i] = item
	}

	return out, nil
}

// ItemKey returns the state key each item's record key is kept under
// through validation, or "" for a repeater that isn't a relationship.
func (f *RepeaterField) ItemKey() string {
	if f.items == nil {
		return ""
	}

	return ItemKey
}

// SaveState saves the validated items as the record's related records.
func (f *RepeaterField) SaveState(c schema.Context, value any) error {
	list, _ := value.([]any)
	items := make([]map[string]any, len(list))
	for i, v := range list {
		items[i], _ = v.(map[string]any)
	}

	return f.items.save(c, c.Record, items)
}

type hasMany[C any] struct {
	relation string
	b        *schema.RelationBinding
	fields   []data.MappedField
	order    *data.MappedField
	fk       data.MappedField
}

func (h *hasMany[C]) name() string { return h.relation }

func (h *hasMany[C]) bind(b schema.RelationBinding, names []string, order string) error {
	if b.Related.Type() != reflect.TypeFor[C]() {
		return fmt.Errorf("form: repeater %q: relationship %q holds %s, not %s", h.relation, h.relation, b.Related.Type(), reflect.TypeFor[C]())
	}
	h.fields = nil
	for _, name := range names {
		field, ok := b.Related.Field(name)
		if !ok {
			return fmt.Errorf("form: repeater %q: item field %q is not a field of %s", h.relation, name, b.Related.Type())
		}
		h.fields = append(h.fields, field)
	}
	fk, ok := b.Related.FieldByColumn(b.Relation.ForeignKey())
	if !ok {
		return fmt.Errorf("form: repeater %q: %s has no field for the foreign key %q", h.relation, b.Related.Type(), b.Relation.ForeignKey())
	}
	h.fk = fk
	h.order = nil
	if order != "" {
		field, ok := b.Related.FieldByColumn(order)
		if !ok {
			return fmt.Errorf("form: repeater %q: the order column %q is not a column of %s", h.relation, order, b.Related.Type())
		}
		h.order = &field
	}
	h.b = &b

	return nil
}

// query returns the owner's related records, in order.
func (h *hasMany[C]) query(owner any) (*model.Builder[C], error) {
	if h.b == nil {
		return nil, errUnbound
	}
	value, ok := h.b.Relation.LocalValue(owner)
	if !ok {
		return nil, fmt.Errorf("form: repeater %q: the record has no key", h.relation)
	}
	q := model.Query[C]().WhereEq(h.fk.Column, value)
	if h.order != nil {
		q = q.OrderBy(h.order.Column)
	}

	return q.OrderBy(h.b.Related.Key().Column), nil
}

func (h *hasMany[C]) load(ctx context.Context, owner any) ([]map[string]any, error) {
	q, err := h.query(owner)
	if err != nil {
		return nil, err
	}
	records, err := q.Get(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, len(records))
	for i, rec := range records {
		raw, err := encodeRecord(rec)
		if err != nil {
			return nil, err
		}
		item := map[string]any{ItemKey: keyText(raw[h.b.Related.Key().JSON])}
		for _, field := range h.fields {
			item[field.JSON] = raw[field.JSON]
		}
		items[i] = item
	}

	return items, nil
}

func (h *hasMany[C]) save(ctx context.Context, owner any, items []map[string]any) error {
	q, err := h.query(owner)
	if err != nil {
		return err
	}
	existing, err := q.Get(ctx)
	if err != nil {
		return err
	}
	byKey := map[string]*C{}
	for i := range existing {
		raw, err := encodeRecord(existing[i])
		if err != nil {
			return err
		}
		byKey[keyText(raw[h.b.Related.Key().JSON])] = &existing[i]
	}
	ownerValue, _ := h.b.Relation.LocalValue(owner)

	kept := map[string]bool{}
	for i, item := range items {
		key := keyText(item[ItemKey])
		rec, found := byKey[key]
		if found && !kept[key] {
			kept[key] = true
			values, err := h.values(item, i)
			if err != nil {
				return err
			}
			if err := model.Update(ctx, rec, values); err != nil {
				return err
			}
			continue
		}

		var created C
		v := reflect.ValueOf(&created).Elem()
		if err := assign(v.FieldByIndex(h.fk.Index), ownerValue); err != nil {
			return err
		}
		values, err := h.values(item, i)
		if err != nil {
			return err
		}
		for _, field := range append(slicesClip(h.fields), h.orderFields()...) {
			if value, ok := values[field.Column]; ok {
				if err := assign(v.FieldByIndex(field.Index), value); err != nil {
					return err
				}
			}
		}
		if err := data.FillTenant(ctx, h.b.Related, &created); err != nil {
			return err
		}
		if err := model.Create(ctx, &created); err != nil {
			return err
		}
	}
	for key, rec := range byKey {
		if !kept[key] {
			if err := model.Delete(ctx, rec); err != nil {
				return err
			}
		}
	}

	return nil
}

func (h *hasMany[C]) orderFields() []data.MappedField {
	if h.order == nil {
		return nil
	}

	return []data.MappedField{*h.order}
}

// values returns the columns of item, decoded to their fields' types, and
// the order column at position.
func (h *hasMany[C]) values(item map[string]any, position int) (db.Values, error) {
	values := db.Values{}
	for _, field := range h.fields {
		value, ok := item[field.JSON]
		if !ok {
			continue
		}
		decoded, err := decodeTo(value, field.Type)
		if err != nil {
			return nil, fmt.Errorf("form: repeater %q: item field %q: %w", h.relation, field.JSON, err)
		}
		values[field.Column] = decoded.Interface()
	}
	if h.order != nil {
		order, err := decodeTo(position, h.order.Type)
		if err != nil {
			return nil, err
		}
		values[h.order.Column] = order.Interface()
	}

	return values, nil
}

func slicesClip(fields []data.MappedField) []data.MappedField {
	return fields[:len(fields):len(fields)]
}

// assign sets dst to value, converting it to dst's type through JSON.
func assign(dst reflect.Value, value any) error {
	decoded, err := decodeTo(value, dst.Type())
	if err != nil {
		return err
	}
	dst.Set(decoded)

	return nil
}

func decodeTo(value any, t reflect.Type) (reflect.Value, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return reflect.Value{}, err
	}
	out := reflect.New(t)
	if err := json.Unmarshal(encoded, out.Interface()); err != nil {
		return reflect.Value{}, err
	}

	return out.Elem(), nil
}

func encodeRecord(rec any) (map[string]any, error) {
	encoded, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	err = json.Unmarshal(encoded, &raw)

	return raw, err
}
