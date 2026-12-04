package resource

import (
	"fmt"

	"github.com/florinp/tungsten/data"
)

// Tenancy says how a resource's records belong to a tenant, in a panel
// with tenancy (ADR-010). The zero value scopes them by the panel's
// foreign key column, such as "team_id".
type Tenancy struct {
	column string
	via    string
	none   bool
}

// TenantNone marks a resource's records as shared by every tenant, such as
// lookup data. Its records are listed and found in every tenant.
var TenantNone = Tenancy{none: true}

// TenantColumn scopes a resource's records by column instead of the
// panel's foreign key.
func TenantColumn(column string) Tenancy { return Tenancy{column: column} }

// TenantVia scopes a resource's records through a relationship, for
// records that belong to a tenant indirectly: TenantVia("project.team_id")
// keeps the tasks whose project's team_id is the tenant's. A form that
// creates such records must pick the parent, whose options are scoped
// when the parent type is scoped.
func TenantVia(path string) Tenancy { return Tenancy{via: path} }

// ScopeToTenant scopes the resource to the request's tenant, by its
// configured Tenancy or the panel's foreignKey. A tenant panel calls it at
// startup; it fails for a resource that cannot be scoped, so none is
// forgotten.
func (r *Resource[T]) ScopeToTenant(foreignKey string) error {
	if r.err != nil || r.tenant != nil {
		// Check reports the error; a second check has nothing to do.
		return nil
	}
	rule := data.TenantRule{Column: foreignKey}
	switch c := r.config.Tenancy; {
	case c.none:
		rule = data.TenantRule{None: true}
	case c.via != "":
		rule = data.TenantRule{Via: c.via}
	case c.column != "":
		rule = data.TenantRule{Column: c.column}
	}
	fields := r.source.Fields()
	if err := data.CheckTenantRule(fields, rule); err != nil {
		if r.config.Tenancy == (Tenancy{}) {
			return fmt.Errorf("resource %s is not scoped to the tenant: %s has no %q column. Add the column, or set c.Tenancy in Configure to resource.TenantVia(\"<relationship>.%s\") or resource.TenantNone", r.config.Slug, fields.Type(), foreignKey, foreignKey)
		}
		return fmt.Errorf("resource %s: %w", r.config.Slug, err)
	}
	if r.custom != nil && !rule.None {
		if rule.Via != "" {
			return fmt.Errorf("resource %s has its own source, which can't be scoped through a relationship; scope it by a column or make it TenantNone", r.config.Slug)
		}
		r.custom = data.ScopeSource(r.custom, fields, rule)
	}
	r.tenant = &rule
	r.source.SetTenantRule(rule)

	return nil
}

// UsedBy records that panel uses the resource, and whether it has
// tenancy. A resource value scoped to one panel's tenant can't serve a
// panel without tenancy, so that is an error: give each panel its own
// resource.New.
func (r *Resource[T]) UsedBy(panel string, tenancy bool) error {
	if r.tenantPanels == nil {
		r.tenantPanels = map[string]bool{}
	}
	r.tenantPanels[panel] = tenancy
	for other, t := range r.tenantPanels {
		if t != tenancy {
			return fmt.Errorf("resource %s is used by the panels %s and %s, and only one has tenancy; give each panel its own resource.New", r.config.Slug, other, panel)
		}
	}

	return nil
}

// TenantScope describes how the resource is scoped to the tenant, for
// tungsten:doctor: a column, "via" a relationship path, or "shared". It is
// "" until the panel scopes it.
func (r *Resource[T]) TenantScope() string {
	switch {
	case r.tenant == nil:
		return ""
	case r.tenant.None:
		return "shared"
	case r.tenant.Via != "":
		return "via " + r.tenant.Via
	}

	return r.tenant.Column
}
