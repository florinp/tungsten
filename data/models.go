package data

import (
	"context"
	"fmt"
	"reflect"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

// Models is the Source for model structs, built on model.Query[T]().
type Models[T any] struct {
	fields *FieldMap
	scope  func(ctx context.Context, q *model.Builder[T]) *model.Builder[T]
}

// NewModels returns the model source for T. scope, when not nil, narrows
// every query, including the lookup of a single record.
func NewModels[T any](scope func(ctx context.Context, q *model.Builder[T]) *model.Builder[T]) (*Models[T], error) {
	fields, err := NewFieldMap[T]()
	if err != nil {
		return nil, err
	}

	return &Models[T]{fields: fields, scope: scope}, nil
}

// Fields returns T's field map.
func (m *Models[T]) Fields() *FieldMap { return m.fields }

// List returns one page of records, sorted as q asks with the primary key as
// a tiebreaker so pages are stable.
func (m *Models[T]) List(ctx context.Context, q Query) (Page[T], error) {
	query := m.query(ctx)
	for _, s := range q.Sort {
		direction := db.Asc
		if s.Desc {
			direction = db.Desc
		}
		query = query.OrderByDirection(s.Column, direction)
	}
	query = query.OrderBy(m.fields.key.Column)

	paginator, err := query.Paginate(ctx, pagination.Page{Number: q.Page, Size: q.PerPage})
	if err != nil {
		return Page[T]{}, err
	}

	return Page[T]{
		Items:   paginator.Items(),
		Total:   paginator.Total(),
		Page:    paginator.CurrentPage(),
		PerPage: paginator.PerPage(),
	}, nil
}

// Find returns the record whose key is key, within the scope.
func (m *Models[T]) Find(ctx context.Context, key string) (T, error) {
	value, err := m.parseKey(key)
	if err != nil {
		var zero T
		return zero, &db.NotFoundError{}
	}

	return m.query(ctx).WhereEq(m.fields.key.Column, value).First(ctx)
}

// Create inserts rec.
func (m *Models[T]) Create(ctx context.Context, rec *T) error {
	return model.Create(ctx, rec)
}

// Update writes the changed columns of rec. It writes nothing when nothing
// changed.
func (m *Models[T]) Update(ctx context.Context, rec *T, changed Values) error {
	if len(changed) == 0 {
		return nil
	}

	return model.Update(ctx, rec, db.Values(changed))
}

// Delete deletes rec.
func (m *Models[T]) Delete(ctx context.Context, rec *T) error {
	return model.Delete(ctx, rec)
}

// Key returns rec's primary key as text.
func (m *Models[T]) Key(rec T) string {
	return fmt.Sprint(reflect.ValueOf(rec).FieldByIndex(m.fields.key.Index).Interface())
}

func (m *Models[T]) query(ctx context.Context) *model.Builder[T] {
	q := model.Query[T]()
	if m.scope != nil {
		q = m.scope(ctx, q)
	}

	return q
}

// parseKey converts key to the key field's kind, so integer keys are bound
// as integers on every database.
func (m *Models[T]) parseKey(key string) (any, error) {
	switch m.fields.key.Type.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.ParseInt(key, 10, 64)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.ParseUint(key, 10, 64)
	}

	return key, nil
}
