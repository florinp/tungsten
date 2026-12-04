// Package tenancy lets one panel serve many tenants, such as teams: every
// request runs inside one tenant, named by a URL segment or a subdomain,
// and every record the panel lists, finds, creates or validates against is
// scoped to it (ADR-010, subsystems/tenancy.md).
//
//	panel.New[models.User]("app").
//		Tenancy(tenancy.New(tenancy.Config[models.User, models.Team]{
//			RouteKey: "slug",
//			Tenants: func(ctx context.Context, u *models.User) ([]models.Team, error) {
//				return model.Query[models.Team]().WhereRelation("members", "id", "=", u.ID).Get(ctx)
//			},
//		}))
//
// Scoping is not authorization: a resource's Can method still decides
// what a member may do.
package tenancy

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/schema"
)

// Config configures a panel's tenancy, for users of type U and tenants of
// type Tn. Only Tenants is required.
type Config[U, Tn any] struct {
	// Param names the tenant's route parameter. In route mode the panel's
	// pages are served under /{panel}/{param}. The default is "tenant",
	// or the parameter Domain names.
	Param string
	// Domain serves the panel on a subdomain per tenant instead, such as
	// "{tenant}.example.com". Hosts that are not APP_URL or one of its
	// subdomains must be trusted with middleware.TrustHosts.
	Domain string
	// RouteKey is the tenant's column that URLs carry, such as "slug". The
	// default is the tenant's primary key.
	RouteKey string
	// ForeignKey is the column that ties a record to its tenant, such as
	// "team_id". The default is the tenant type's name in snake case with
	// "_id".
	ForeignKey string
	// Resolve loads the tenant whose RouteKey is key. It returns an error
	// that satisfies db.IsNotFound when there is none. The default queries
	// the tenant's table.
	Resolve func(ctx context.Context, key string) (*Tn, error)
	// CanAccess decides whether u may use tenant t. A denial answers 404,
	// as for a tenant that doesn't exist, so tenants' existence does not
	// leak (S17). The default allows the tenants Tenants lists.
	CanAccess func(ctx context.Context, u *U, t *Tn) error
	// Tenants lists the tenants u belongs to, for the tenant switcher and
	// the default access check.
	Tenants func(ctx context.Context, u *U) ([]Tn, error)
	// Default picks the tenant a user lands in. The default is the tenant
	// they used last, else the first of Tenants.
	Default func(ctx context.Context, u *U) (*Tn, error)
	// Label names a tenant in the switcher. The default is its "name"
	// field, else its route key.
	Label func(t *Tn) string
	// AvatarURL returns an image shown beside the tenant's label.
	AvatarURL func(t *Tn) string
	// Register adds a page where users create a tenant, at
	// /{panel}/new, with this form. Users without a tenant are sent to it.
	// OnRegister creates the tenant from the validated state and makes u a
	// member.
	Register   func(s *schema.Schema) *schema.Schema
	OnRegister func(ctx context.Context, u *U, state schema.State) (*Tn, error)
	// Profile adds a page where members edit the current tenant, at
	// /{panel}/{tenant}/tenant-profile, with this form, filled from the
	// tenant's fields. SaveProfile saves the validated state.
	// CanEditProfile limits who may open it; by default every member may.
	Profile        func(s *schema.Schema) *schema.Schema
	SaveProfile    func(ctx context.Context, t *Tn, state schema.State) error
	CanEditProfile func(ctx context.Context, u *U, t *Tn) error
}

// Tenant is a tenant as the panel handles it, whatever its type.
type Tenant struct {
	// Key is the tenant's route key as text, as URLs carry it.
	Key string
	// ID is the tenant's primary key, as foreign keys hold it.
	ID any
	// Label and AvatarURL show the tenant in the switcher.
	Label     string
	AvatarURL string
	// Record is the tenant, a *Tn.
	Record any
}

// ErrNotFound is returned for a tenant that doesn't exist or that the user
// may not use. Panels answer it with 404.
var ErrNotFound = errors.New("tenancy: no such tenant")

// Any is a tenancy for users of type U, whatever its tenant type, as a
// panel holds it. *Tenancy implements it; its methods are called by the
// panel.
type Any[U any] interface {
	Check() error
	// Param is the tenant's route or host parameter.
	Param() string
	// Domain is the host pattern in domain mode, or "".
	Domain() string
	// ForeignKey is the default column records are scoped by.
	ForeignKey() string
	// Resolve returns the tenant with route key key that u may use, or
	// ErrNotFound.
	Resolve(ctx context.Context, u *U, key string) (Tenant, error)
	// Tenants lists u's tenants.
	Tenants(ctx context.Context, u *U) ([]Tenant, error)
	// Default picks u's tenant when the URL names none; remembered is the
	// key of the tenant they used last, or "".
	Default(ctx context.Context, u *U, remembered string) (Tenant, bool, error)
	// RegisterForm is the register page's form, or nil; Register creates
	// a tenant from its validated state.
	RegisterForm() *schema.Schema
	Register(ctx context.Context, u *U, state schema.State) (Tenant, error)
	// ProfileForm is the profile page's form, or nil.
	ProfileForm() *schema.Schema
	ProfileState(ctx context.Context, t Tenant) (schema.State, error)
	CanEditProfile(ctx context.Context, u *U, t Tenant) error
	// SaveProfile saves the profile and returns the tenant as saved, whose
	// route key may have changed.
	SaveProfile(ctx context.Context, t Tenant, state schema.State) (Tenant, error)
}

// Tenancy is a panel's tenancy. Make one with New and pass it to the
// panel's Tenancy method.
type Tenancy[U, Tn any] struct {
	cfg    Config[U, Tn]
	fields *data.FieldMap
	err    error
	// routeKey is the field the route key is read from.
	routeKey data.MappedField
}

// New returns the tenancy cfg describes. Mistakes in cfg are reported when
// the panel is checked, at startup.
func New[U, Tn any](cfg Config[U, Tn]) *Tenancy[U, Tn] {
	t := &Tenancy[U, Tn]{cfg: cfg}
	t.fields, t.err = data.NewFieldMap[Tn]()
	if t.err != nil {
		return t
	}
	if t.cfg.ForeignKey == "" {
		t.cfg.ForeignKey = db.ColumnName(reflect.TypeFor[Tn]().Name()) + "_id"
	}
	if t.cfg.Param == "" {
		if m := domainParam.FindStringSubmatch(cfg.Domain); m != nil {
			t.cfg.Param = m[1]
		} else {
			t.cfg.Param = "tenant"
		}
	}
	t.routeKey = t.fields.Key()
	if cfg.RouteKey != "" {
		t.routeKey, _ = t.fields.ColumnField(cfg.RouteKey)
	}

	return t
}

var (
	domainParam = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)
	paramName   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// Check reports mistakes in the configuration.
func (t *Tenancy[U, Tn]) Check() error {
	if t.err != nil {
		return fmt.Errorf("tenancy: %w", t.err)
	}
	var errs []error
	if t.cfg.Tenants == nil {
		errs = append(errs, errors.New("tenancy: Tenants is required: it lists a user's tenants for the switcher and the access check"))
	}
	if !paramName.MatchString(t.cfg.Param) {
		errs = append(errs, fmt.Errorf("tenancy: %q is not a valid route parameter name", t.cfg.Param))
	}
	if t.cfg.Domain != "" {
		params := domainParam.FindAllStringSubmatch(t.cfg.Domain, -1)
		if len(params) != 1 || params[0][1] != t.cfg.Param {
			errs = append(errs, fmt.Errorf("tenancy: the domain %q must hold the one parameter {%s}", t.cfg.Domain, t.cfg.Param))
		}
	}
	if t.cfg.RouteKey != "" && t.routeKey.Column == "" {
		errs = append(errs, fmt.Errorf("tenancy: %s has no column %q to use as the route key", t.fields.Type(), t.cfg.RouteKey))
	}
	if (t.cfg.Register == nil) != (t.cfg.OnRegister == nil) {
		errs = append(errs, errors.New("tenancy: Register and OnRegister go together"))
	}
	if (t.cfg.Profile == nil) != (t.cfg.SaveProfile == nil) {
		errs = append(errs, errors.New("tenancy: Profile and SaveProfile go together"))
	}
	for name, f := range map[string]*schema.Schema{"register": t.RegisterForm(), "profile": t.ProfileForm()} {
		if f == nil {
			continue
		}
		if err := f.Check(); err != nil {
			errs = append(errs, fmt.Errorf("tenancy: the %s form: %w", name, err))
		}
	}

	return errors.Join(errs...)
}

// Param returns the tenant's route or host parameter.
func (t *Tenancy[U, Tn]) Param() string { return t.cfg.Param }

// Domain returns the host pattern in domain mode, or "".
func (t *Tenancy[U, Tn]) Domain() string { return t.cfg.Domain }

// ForeignKey returns the default column records are scoped by.
func (t *Tenancy[U, Tn]) ForeignKey() string { return t.cfg.ForeignKey }

// Resolve returns the tenant with route key key, if u may use it.
func (t *Tenancy[U, Tn]) Resolve(ctx context.Context, u *U, key string) (Tenant, error) {
	rec, err := t.find(ctx, key)
	if db.IsNotFound(err) {
		return Tenant{}, ErrNotFound
	}
	if err != nil {
		return Tenant{}, err
	}
	if err := t.access(ctx, u, rec); err != nil {
		return Tenant{}, errors.Join(ErrNotFound, err)
	}

	return t.tenant(rec), nil
}

func (t *Tenancy[U, Tn]) find(ctx context.Context, key string) (*Tn, error) {
	if t.cfg.Resolve != nil {
		rec, err := t.cfg.Resolve(ctx, key)
		if err == nil && rec == nil {
			err = &db.NotFoundError{}
		}
		return rec, err
	}
	value, ok := data.ParseKey(t.routeKey, key)
	if !ok {
		return nil, &db.NotFoundError{}
	}
	rec, err := model.Query[Tn]().WhereEq(t.routeKey.Column, value).First(ctx)
	if err != nil {
		return nil, err
	}

	return &rec, nil
}

// access applies CanAccess, or checks that rec is one of u's tenants.
func (t *Tenancy[U, Tn]) access(ctx context.Context, u *U, rec *Tn) error {
	if u == nil {
		return errors.New("tenancy: no user")
	}
	if t.cfg.CanAccess != nil {
		return t.cfg.CanAccess(ctx, u, rec)
	}
	list, err := t.cfg.Tenants(ctx, u)
	if err != nil {
		return err
	}
	id := t.idOf(rec)
	if slices.ContainsFunc(list, func(other Tn) bool { return fmt.Sprint(t.idOf(&other)) == fmt.Sprint(id) }) {
		return nil
	}

	return errors.New("tenancy: the user is not a member")
}

// Tenants lists u's tenants.
func (t *Tenancy[U, Tn]) Tenants(ctx context.Context, u *U) ([]Tenant, error) {
	list, err := t.cfg.Tenants(ctx, u)
	if err != nil {
		return nil, err
	}
	out := make([]Tenant, len(list))
	for i := range list {
		out[i] = t.tenant(&list[i])
	}

	return out, nil
}

// Default picks u's tenant: Default's, else the remembered one if u may
// still use it, else the first of their tenants.
func (t *Tenancy[U, Tn]) Default(ctx context.Context, u *U, remembered string) (Tenant, bool, error) {
	if t.cfg.Default != nil {
		rec, err := t.cfg.Default(ctx, u)
		if err != nil || rec == nil {
			return Tenant{}, false, err
		}
		return t.tenant(rec), true, nil
	}
	if remembered != "" {
		if tn, err := t.Resolve(ctx, u, remembered); err == nil {
			return tn, true, nil
		}
	}
	list, err := t.Tenants(ctx, u)
	if err != nil || len(list) == 0 {
		return Tenant{}, false, err
	}

	return list[0], true, nil
}

// RegisterForm returns the register page's form, or nil.
func (t *Tenancy[U, Tn]) RegisterForm() *schema.Schema {
	if t.cfg.Register == nil {
		return nil
	}

	return t.cfg.Register(schema.New("form"))
}

// Register creates a tenant for u from the register form's state.
func (t *Tenancy[U, Tn]) Register(ctx context.Context, u *U, state schema.State) (Tenant, error) {
	rec, err := t.cfg.OnRegister(ctx, u, state)
	if err != nil {
		return Tenant{}, err
	}
	if rec == nil {
		return Tenant{}, errors.New("tenancy: OnRegister returned no tenant")
	}

	return t.tenant(rec), nil
}

// ProfileForm returns the profile page's form, or nil.
func (t *Tenancy[U, Tn]) ProfileForm() *schema.Schema {
	if t.cfg.Profile == nil {
		return nil
	}

	return t.cfg.Profile(schema.New("form"))
}

// ProfileState returns the profile form's state: the value of the
// tenant's field each form field names, by JSON name.
func (t *Tenancy[U, Tn]) ProfileState(ctx context.Context, tn Tenant) (schema.State, error) {
	encoded, err := json.Marshal(tn.Record)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	if err := json.Unmarshal(encoded, &raw); err != nil {
		return nil, err
	}
	state := schema.State{}
	sc := schema.Context{Context: ctx, Operation: schema.Edit, State: state}
	for _, f := range t.ProfileForm().Fields() {
		info := f.FieldInfo(sc)
		if value, ok := raw[info.Name]; ok && !info.Virtual {
			state[info.Name] = value
		} else {
			state[info.Name] = info.Default
		}
	}

	return state, nil
}

// CanEditProfile decides whether u may edit tenant tn's profile.
func (t *Tenancy[U, Tn]) CanEditProfile(ctx context.Context, u *U, tn Tenant) error {
	if t.cfg.CanEditProfile == nil {
		return nil
	}

	return t.cfg.CanEditProfile(ctx, u, tn.Record.(*Tn))
}

// SaveProfile saves the profile form's validated state to tn, and returns
// the tenant as saved.
func (t *Tenancy[U, Tn]) SaveProfile(ctx context.Context, tn Tenant, state schema.State) (Tenant, error) {
	rec := tn.Record.(*Tn)
	if err := t.cfg.SaveProfile(ctx, rec, state); err != nil {
		return tn, err
	}

	return t.tenant(rec), nil
}

func (t *Tenancy[U, Tn]) tenant(rec *Tn) Tenant {
	v := reflect.ValueOf(rec).Elem()
	tn := Tenant{
		Key:    fmt.Sprint(v.FieldByIndex(t.routeKey.Index).Interface()),
		ID:     t.idOf(rec),
		Record: rec,
	}
	switch {
	case t.cfg.Label != nil:
		tn.Label = t.cfg.Label(rec)
	default:
		if name, ok := t.fields.Field("name"); ok {
			tn.Label = fmt.Sprint(v.FieldByIndex(name.Index).Interface())
		}
	}
	if tn.Label == "" {
		tn.Label = tn.Key
	}
	if t.cfg.AvatarURL != nil {
		tn.AvatarURL = t.cfg.AvatarURL(rec)
	}

	return tn
}

func (t *Tenancy[U, Tn]) idOf(rec *Tn) any {
	return reflect.ValueOf(rec).Elem().FieldByIndex(t.fields.Key().Index).Interface()
}

type contextKey struct{}

// WithTenant returns ctx running in tenant t: data sources scope records by
// foreignKey, unless a resource says otherwise. Panels call it for every
// request, and queued jobs call it to restore the tenant they started in.
func WithTenant(ctx context.Context, t Tenant, foreignKey string) context.Context {
	ctx = context.WithValue(ctx, contextKey{}, t)

	return data.WithTenant(ctx, data.Tenant{Column: foreignKey, Value: t.ID})
}

// From returns the tenant ctx runs in.
func From(ctx context.Context) (Tenant, bool) {
	t, ok := ctx.Value(contextKey{}).(Tenant)

	return t, ok
}

// Current returns the tenant ctx runs in, as a *Tn.
func Current[Tn any](ctx context.Context) (*Tn, bool) {
	t, ok := From(ctx)
	if !ok {
		return nil, false
	}
	rec, ok := t.Record.(*Tn)

	return rec, ok
}

// Key returns the route key of the tenant ctx runs in.
func Key(ctx context.Context) (string, bool) {
	t, ok := From(ctx)

	return t.Key, ok
}

// Scope narrows q to the tenant ctx runs in, by the panel's foreign key,
// when T has that column. Custom pages, widgets and actions that query
// models themselves, instead of through a resource, scope with it:
//
//	n, err := tenancy.Scope(ctx, model.Query[models.Project]()).Count(ctx)
func Scope[T any](ctx context.Context, q *model.Builder[T]) *model.Builder[T] {
	return data.ScopeTenant(ctx, q)
}

// Scoped wraps a resource's own source so that it keeps to the request's
// tenant by column: another tenant's records are never found, updated or
// deleted, new records get the tenant's key, and a List that returns
// another tenant's record fails. Resources in a tenant panel wrap their
// source this way themselves; Scoped is for sources used elsewhere. It
// panics if T is not a struct with a primary key and the column.
func Scoped[T any](src data.Source[T], column string) data.Source[T] {
	fields, err := data.NewFieldMap[T]()
	if err != nil {
		panic(err)
	}
	rule := data.TenantRule{Column: column}
	if err := data.CheckTenantRule(fields, rule); err != nil {
		panic(err)
	}

	return data.ScopeSource(src, fields, rule)
}
