package data

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Tenant is the tenant a request runs in, as the data layer scopes by it
// (ADR-010): Value is the tenant's key, as foreign keys hold it, and
// Column the panel's default foreign key column, such as "team_id". The
// tenancy package puts it in the context.
type Tenant struct {
	Column string
	Value  any
}

type tenantKey struct{}

// WithTenant returns ctx running in tenant t.
func WithTenant(ctx context.Context, t Tenant) context.Context {
	return context.WithValue(ctx, tenantKey{}, t)
}

// TenantOf returns the tenant ctx runs in.
func TenantOf(ctx context.Context) (Tenant, bool) {
	t, ok := ctx.Value(tenantKey{}).(Tenant)

	return t, ok
}

// TenantRule is how a record type belongs to a tenant: through its own
// Column, through a relationship path in Via, such as "project.team_id",
// or not at all (None, for data shared by every tenant).
type TenantRule struct {
	Column string
	Via    string
	None   bool
}

// errNoTenant is returned when a source scoped to tenants is used outside
// one. It fails closed: such a request reads and writes nothing.
var errNoTenant = errors.New("data: the record type is scoped to tenants, but the request has no tenant")

// CheckTenantRule reports whether rule fits the record type of fields: its
// column, or the last column of its Via path, must exist.
func CheckTenantRule(fields *FieldMap, rule TenantRule) error {
	switch {
	case rule.None:
		return nil
	case rule.Via != "":
		path, column, ok := cutLast(rule.Via)
		if !ok {
			return fmt.Errorf("the tenant path %q must be a relationship and a column, such as \"project.team_id\"", rule.Via)
		}
		current := fields
		for name := range strings.SplitSeq(path, ".") {
			rel, ok := current.Relation(name)
			if !ok {
				return fmt.Errorf("the tenant path %q names %q, which %s has no relationship for", rule.Via, name, current.Type())
			}
			if rel.Related.Kind() != reflect.Struct {
				return fmt.Errorf("the tenant path %q goes through the polymorphic relationship %q", rule.Via, name)
			}
			next, err := rel.RelatedFields()
			if err != nil {
				return err
			}
			current = next
		}
		if _, ok := current.ColumnField(column); !ok {
			return fmt.Errorf("the tenant path %q ends at %s, which has no column %q", rule.Via, current.Type(), column)
		}
		return nil
	case rule.Column != "":
		if _, ok := fields.ColumnField(rule.Column); !ok {
			return fmt.Errorf("%s has no column %q to scope by tenant", fields.Type(), rule.Column)
		}
		return nil
	}

	return errors.New("the tenant rule names no column")
}

func cutLast(path string) (string, string, bool) {
	i := strings.LastIndexByte(path, '.')
	if i <= 0 || i == len(path)-1 {
		return "", "", false
	}

	return path[:i], path[i+1:], true
}

// ruleFor returns the rule that scopes records of fields' type in ctx's
// tenant: the explicit rule, else the tenant's default column when the
// type has it. ok is false when nothing scopes them.
func ruleFor(ctx context.Context, fields *FieldMap, explicit *TenantRule) (rule TenantRule, t Tenant, ok bool, err error) {
	t, inTenant := TenantOf(ctx)
	if explicit != nil {
		if explicit.None {
			return TenantRule{}, t, false, nil
		}
		if !inTenant {
			return *explicit, t, false, errNoTenant
		}
		return *explicit, t, true, nil
	}
	if !inTenant || t.Column == "" {
		return TenantRule{}, t, false, nil
	}
	if _, has := fields.ColumnField(t.Column); !has {
		return TenantRule{}, t, false, nil
	}

	return TenantRule{Column: t.Column}, t, true, nil
}

// scopeBuilder narrows q to ctx's tenant by rule. A rule that has no tenant
// to scope by matches nothing. The constraint goes through Scope, which
// parenthesizes q's earlier conditions when they hold an OR, so it holds
// for every branch of them.
func scopeBuilder[T any](ctx context.Context, fields *FieldMap, explicit *TenantRule, q *model.Builder[T]) *model.Builder[T] {
	rule, t, ok, err := ruleFor(ctx, fields, explicit)
	if err != nil {
		return q.Scope(func(q *model.Builder[T]) *model.Builder[T] { return q.WhereRaw("1 = 0") })
	}
	if !ok {
		return q
	}

	return q.Scope(func(q *model.Builder[T]) *model.Builder[T] {
		if rule.Via != "" {
			path, column, _ := cutLast(rule.Via)
			return q.WhereRelation(path, column, "=", t.Value)
		}
		return q.WhereEq(rule.Column, t.Value)
	})
}

// ScopeTenant narrows q, a query of records of type T, to ctx's tenant
// when T has the tenant's foreign key column. Outside a tenant it returns
// q unchanged. Custom pages and widgets that query models themselves use
// it through tenancy.Scope.
func ScopeTenant[T any](ctx context.Context, q *model.Builder[T]) *model.Builder[T] {
	fields, err := NewFieldMap[T]()
	if err != nil {
		return q
	}

	return scopeBuilder(ctx, fields, nil, q)
}

// ScopeTenantQuery narrows q, a query of the table of fields' type, to
// ctx's tenant when the type has the tenant's foreign key column.
func ScopeTenantQuery(ctx context.Context, fields *FieldMap, q *db.Query) *db.Query {
	rule, t, ok, _ := ruleFor(ctx, fields, nil)
	if !ok {
		return q
	}

	return q.Scope(func(q *db.Query) *db.Query { return q.WhereEq(fields.Column(rule.Column), t.Value) })
}

// FillTenant sets rec's tenant foreign key, rec being a pointer to a
// record of fields' type, to ctx's tenant when the type has the tenant's
// foreign key column. Fields that create related records, such as a
// relationship repeater, call it.
func FillTenant(ctx context.Context, fields *FieldMap, rec any) error {
	return fillTenant(ctx, fields, nil, rec)
}

// fillTenant sets rec's tenant foreign key to ctx's tenant, when a column
// rule scopes the type.
func fillTenant(ctx context.Context, fields *FieldMap, explicit *TenantRule, rec any) error {
	rule, t, ok, err := ruleFor(ctx, fields, explicit)
	if err != nil || !ok || rule.Column == "" {
		return err
	}
	f, _ := fields.ColumnField(rule.Column)

	return setValue(reflect.ValueOf(rec).Elem().FieldByIndex(f.Index), t.Value)
}

// setValue sets the field v to value, converting between integer kinds and
// allocating a pointer field.
func setValue(v reflect.Value, value any) error {
	if v.Kind() == reflect.Pointer {
		p := reflect.New(v.Type().Elem())
		if err := setValue(p.Elem(), value); err != nil {
			return err
		}
		v.Set(p)
		return nil
	}
	x := reflect.ValueOf(value)
	if !x.IsValid() {
		return fmt.Errorf("data: no tenant key to set")
	}
	if !x.Type().ConvertibleTo(v.Type()) {
		return fmt.Errorf("data: a tenant key of type %s does not fit a %s column", x.Type(), v.Type())
	}
	v.Set(x.Convert(v.Type()))

	return nil
}

// belongsToTenant reports whether rec's tenant column holds ctx's tenant,
// when a column rule scopes the type; records of unscoped types belong to
// every tenant.
func belongsToTenant(ctx context.Context, fields *FieldMap, explicit *TenantRule, rec any) (bool, error) {
	rule, t, ok, err := ruleFor(ctx, fields, explicit)
	if err != nil || !ok || rule.Column == "" {
		return err == nil, err
	}
	f, _ := fields.ColumnField(rule.Column)
	v := reflect.ValueOf(rec)
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	got := v.FieldByIndex(f.Index)
	for got.Kind() == reflect.Pointer {
		if got.IsNil() {
			return false, nil
		}
		got = got.Elem()
	}

	return fmt.Sprint(got.Interface()) == fmt.Sprint(t.Value), nil
}

// ScopeSource returns src scoped to the request's tenant by rule, which
// must be a column rule: a record whose column holds another tenant is
// never returned, updated or deleted, and new records get the tenant's
// key. The source should filter by tenant itself, reading data.TenantOf or
// tenancy.Key; a List that returns another tenant's record fails.
func ScopeSource[T any](src Source[T], fields *FieldMap, rule TenantRule) Source[T] {
	return &scopedSource[T]{inner: src, fields: fields, rule: rule}
}

type scopedSource[T any] struct {
	inner  Source[T]
	fields *FieldMap
	rule   TenantRule
}

var errForeignRecord = errors.New("data: the source returned a record of another tenant")

func (s *scopedSource[T]) List(ctx context.Context, q Query) (Page[T], error) {
	if _, _, _, err := ruleFor(ctx, s.fields, &s.rule); err != nil {
		return Page[T]{}, err
	}
	page, err := s.inner.List(ctx, q)
	if err != nil {
		return page, err
	}
	for _, rec := range page.Items {
		ok, err := belongsToTenant(ctx, s.fields, &s.rule, rec)
		if err != nil {
			return Page[T]{}, err
		}
		if !ok {
			return Page[T]{}, errForeignRecord
		}
	}

	return page, nil
}

func (s *scopedSource[T]) Find(ctx context.Context, key string) (T, error) {
	var zero T
	rec, err := s.inner.Find(ctx, key)
	if err != nil {
		return zero, err
	}
	ok, err := belongsToTenant(ctx, s.fields, &s.rule, rec)
	if err != nil {
		return zero, err
	}
	if !ok {
		return zero, &db.NotFoundError{}
	}

	return rec, nil
}

func (s *scopedSource[T]) Create(ctx context.Context, rec *T) error {
	if err := fillTenant(ctx, s.fields, &s.rule, rec); err != nil {
		return err
	}

	return s.inner.Create(ctx, rec)
}

func (s *scopedSource[T]) Update(ctx context.Context, rec *T, changed Values) error {
	ok, err := belongsToTenant(ctx, s.fields, &s.rule, rec)
	if err != nil {
		return err
	}
	if !ok {
		// The record moved to another tenant through a form field: put
		// it back.
		if err := fillTenant(ctx, s.fields, &s.rule, rec); err != nil {
			return err
		}
	}
	delete(changed, s.rule.Column)

	return s.inner.Update(ctx, rec, changed)
}

func (s *scopedSource[T]) Delete(ctx context.Context, rec *T) error {
	ok, err := belongsToTenant(ctx, s.fields, &s.rule, rec)
	if err != nil {
		return err
	}
	if !ok {
		return &db.NotFoundError{}
	}

	return s.inner.Delete(ctx, rec)
}

func (s *scopedSource[T]) Key(rec T) string { return s.inner.Key(rec) }
