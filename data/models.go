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
	// tenant is the rule a tenant panel's resource set. Without one,
	// records are scoped to the request's tenant when T has its foreign
	// key column.
	tenant *TenantRule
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

// SetTenantRule scopes every query, create and update to the request's
// tenant by rule (ADR-010). A source with a rule reads and writes nothing
// outside a tenant, unless the rule is None.
func (m *Models[T]) SetTenantRule(rule TenantRule) { m.tenant = &rule }

// TenantScope narrows q to the request's tenant, as every lookup is.
func (m *Models[T]) TenantScope(ctx context.Context, q *model.Builder[T]) *model.Builder[T] {
	return scopeBuilder(ctx, m.fields, m.tenant, q)
}

// FillTenant sets rec's tenant foreign key to the request's tenant, when
// T is scoped by a column. Create calls it; so do other ways of inserting,
// such as through a relationship.
func (m *Models[T]) FillTenant(ctx context.Context, rec *T) error {
	return fillTenant(ctx, m.fields, m.tenant, rec)
}

// Fields returns T's field map.
func (m *Models[T]) Fields() *FieldMap { return m.fields }

// List returns one page of records, sorted as q asks with the primary key as
// a tiebreaker so pages are stable. It applies q's paging and sort only:
// tables that search and filter build the query with Builder and page it
// with ListFrom.
func (m *Models[T]) List(ctx context.Context, q Query) (Page[T], error) {
	return m.ListFrom(ctx, m.Builder(ctx), q)
}

// Builder returns the query every lookup starts from: all records, within
// the scope.
func (m *Models[T]) Builder(ctx context.Context) *model.Builder[T] {
	return m.query(ctx)
}

// ListFrom returns one page of the records query matches, sorted and paged
// as q asks.
func (m *Models[T]) ListFrom(ctx context.Context, query *model.Builder[T], q Query) (Page[T], error) {
	for _, s := range groupFirst(q) {
		var err error
		if query, err = m.sort(query, s); err != nil {
			return Page[T]{}, err
		}
	}
	query = query.OrderBy(m.fields.key.Column)
	page := pagination.Page{Number: q.Page, Size: q.PerPage}

	if q.Simple {
		paginator, err := query.SimplePaginate(ctx, page)
		if err != nil {
			return Page[T]{}, err
		}
		return Page[T]{
			Items:   paginator.Items(),
			Total:   -1,
			Page:    paginator.CurrentPage(),
			PerPage: paginator.PerPage(),
			HasMore: paginator.HasMorePages(),
		}, nil
	}

	paginator, err := query.Paginate(ctx, page)
	if err != nil {
		return Page[T]{}, err
	}

	return Page[T]{
		Items:   paginator.Items(),
		Total:   paginator.Total(),
		Page:    paginator.CurrentPage(),
		PerPage: paginator.PerPage(),
		HasMore: paginator.HasMorePages(),
	}, nil
}

// sort adds one order to query.
func (m *Models[T]) sort(query *model.Builder[T], s Sort) (*model.Builder[T], error) {
	if s.Relation == "" {
		direction := db.Asc
		if s.Desc {
			direction = db.Desc
		}
		return query.OrderByDirection(s.Column, direction), nil
	}
	if s.Count {
		if s.Desc {
			return query.OrderByCountDesc(s.Relation), nil
		}
		return query.OrderByCount(s.Relation), nil
	}
	r, ok := m.fields.Relation(s.Relation)
	if !ok {
		return nil, fmt.Errorf("data: %s has no relationship %q", m.fields.Type(), s.Relation)
	}
	sub, err := r.SortSubquery(s.Column)
	if err != nil {
		return nil, err
	}
	if s.Desc {
		return query.OrderBySubDesc(sub), nil
	}

	return query.OrderBySub(sub), nil
}

// WhereKeys narrows query to the records whose keys are in keys. Keys that
// aren't valid for the key's type match nothing.
func (m *Models[T]) WhereKeys(query *model.Builder[T], keys []string) *model.Builder[T] {
	return query.WhereIn(m.fields.key.Column, m.parseKeys(keys))
}

// WhereNotKeys leaves the records whose keys are in keys out of query.
func (m *Models[T]) WhereNotKeys(query *model.Builder[T], keys []string) *model.Builder[T] {
	if len(keys) == 0 {
		return query
	}

	return query.WhereNotIn(m.fields.key.Column, m.parseKeys(keys))
}

func (m *Models[T]) parseKeys(keys []string) []any {
	values := make([]any, 0, len(keys))
	for _, key := range keys {
		if value, err := m.parseKey(key); err == nil {
			values = append(values, value)
		}
	}

	return values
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

// Create inserts rec, in the request's tenant.
func (m *Models[T]) Create(ctx context.Context, rec *T) error {
	if err := m.FillTenant(ctx, rec); err != nil {
		return err
	}

	return model.Create(ctx, rec)
}

// Update writes the changed columns of rec. It writes nothing when nothing
// changed. A record never moves to another tenant: its tenant column is
// left out.
func (m *Models[T]) Update(ctx context.Context, rec *T, changed Values) error {
	if rule, _, ok, err := ruleFor(ctx, m.fields, m.tenant); err != nil {
		return err
	} else if ok && rule.Column != "" {
		delete(changed, rule.Column)
		if err := m.FillTenant(ctx, rec); err != nil {
			return err
		}
	}
	if len(changed) == 0 {
		return nil
	}

	return model.Update(ctx, rec, db.Values(changed))
}

// Delete deletes rec, unless its tenant column holds another tenant.
func (m *Models[T]) Delete(ctx context.Context, rec *T) error {
	ok, err := belongsToTenant(ctx, m.fields, m.tenant, rec)
	if err != nil {
		return err
	}
	if !ok {
		return &db.NotFoundError{}
	}

	return model.Delete(ctx, rec)
}

// Key returns rec's primary key as text.
func (m *Models[T]) Key(rec T) string {
	return fmt.Sprint(reflect.ValueOf(rec).FieldByIndex(m.fields.key.Index).Interface())
}

func (m *Models[T]) query(ctx context.Context) *model.Builder[T] {
	q := model.Query[T]()
	if m.scope != nil {
		// Scope parenthesizes what the scope adds, so an OrWhere in it
		// can't widen the tenant's constraint below.
		q = q.Scope(func(q *model.Builder[T]) *model.Builder[T] { return m.scope(ctx, q) })
	}

	return m.TenantScope(ctx, q)
}

// parseKey converts key to the key field's kind, so integer keys are bound
// as integers on every database.
func (m *Models[T]) parseKey(key string) (any, error) {
	value, ok := ParseKey(m.fields.key, key)
	if !ok {
		return nil, strconv.ErrSyntax
	}

	return value, nil
}

// SelectQuery returns the query every lookup starts from as a query of
// columns, which are qualified with the table, such as for a select's
// options.
func (m *Models[T]) SelectQuery(ctx context.Context, columns ...string) *db.Query {
	return m.Builder(ctx).Select(columns...)
}
