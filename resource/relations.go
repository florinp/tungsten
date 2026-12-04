package resource

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/schema"
)

// bindRelations binds the form's relationship fields to the record type's
// relationships (ADR-006 §5).
func (r *Resource[T]) bindRelations(form *schema.Schema) error {
	var errs []error
	form.Template(func(c schema.Component, at schema.Location) {
		f, ok := c.(schema.RelationField)
		if !ok || f.RelationName() == "" {
			return
		}
		id := c.ID(at)
		if at.Prefix != "" {
			errs = append(errs, fmt.Errorf("form field %q: relationship fields are not supported inside repeater items", id))
			return
		}
		b, err := r.binding(f.RelationName())
		if err == nil {
			err = f.BindRelation(b)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("form field %q: %w", id, err))
		}
	})

	return errors.Join(errs...)
}

// binding returns what a field of the relationship named name is bound
// to.
func (r *Resource[T]) binding(name string) (schema.RelationBinding, error) {
	fields := r.source.Fields()
	rel, ok := fields.Relation(name)
	if !ok {
		return schema.RelationBinding{}, fmt.Errorf("%s has no relationship %q; declare it with a model tag, such as model:\"belongs_to\"", fields.Type(), name)
	}
	if rel.Related.Kind() != reflect.Struct {
		return schema.RelationBinding{}, fmt.Errorf("relationship %q is polymorphic, which fields can't use", name)
	}
	related, err := rel.RelatedFields()
	if err != nil {
		return schema.RelationBinding{}, err
	}

	return schema.RelationBinding{
		Relation: rel,
		Owner:    fields,
		Related:  related,
		Query: func(ctx context.Context) *db.Query {
			if r.host != nil {
				if q, ok := r.host.RelatedQuery(ctx, rel.Related); ok {
					return q
				}
			}
			return data.ScopeTenantQuery(ctx, related, db.Table(related.Table()).Select(related.Column(related.Key().Column)))
		},
		LoadKeys: func(ctx context.Context, rec any) ([]string, error) {
			owner, ok := rec.(*T)
			if !ok {
				return nil, fmt.Errorf("resource: loading %q of a %T", name, rec)
			}
			loaded := *owner
			if err := model.Load(ctx, &loaded, name); err != nil {
				return nil, err
			}
			return relatedKeys(reflect.ValueOf(loaded).FieldByIndex(rel.Index), related), nil
		},
		SyncKeys: func(ctx context.Context, rec any, keys []any) error {
			owner, ok := rec.(*T)
			if !ok {
				return fmt.Errorf("resource: syncing %q of a %T", name, rec)
			}
			_, err := model.Sync(ctx, owner, name, keys)
			return err
		},
	}, nil
}

// relatedKeys returns the keys of the related records in v, a slice of
// structs or pointers to them, as text.
func relatedKeys(v reflect.Value, related *data.FieldMap) []string {
	keys := []string{}
	for i := range v.Len() {
		item := v.Index(i)
		for item.Kind() == reflect.Pointer {
			if item.IsNil() {
				break
			}
			item = item.Elem()
		}
		if item.Kind() != reflect.Struct {
			continue
		}
		keys = append(keys, fmt.Sprint(item.FieldByIndex(related.Key().Index).Interface()))
	}

	return keys
}
