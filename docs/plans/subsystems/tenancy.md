# Subsystem: multi-tenancy

Multi-tenancy lets one panel serve many tenants (teams, companies, workspaces). Each request runs "inside" one tenant: every list, find, create, option lookup and uniqueness rule is scoped to it, and every URL carries it. A user can belong to several tenants and switch between them.

Laravel for Go has no global scopes and no tenancy helpers (research/laravel-go.md Part C, "Missing for an admin framework"). Scoping is therefore enforced in the framework's data-source layer, the one path every admin read and write takes (ADR-006, ADR-010).

**Status:** later (milestone M10). It is designed now so that v1 types (`data.Source[T]`, URL building, validation rules) already leave room for it.

| Feature | Status | Reason |
|---|---|---|
| Route-parameter tenancy (`/app/{team}/...`) | later | ADR-010 |
| Domain tenancy (`{team}.example.com`) | later | `routing.Router.Domain` supports host parameters (https://laravel.com/go/docs/routing#domain-routing) |
| Scoped sources: list, find, create, update, delete, options, unique and exists rules | later | ADR-010 option A |
| Indirect ownership (`TenantVia("project.team_id")`) | later | Uses `WhereRelation` (https://laravel.com/go/docs/model-relationships#filtering-by-related-models) |
| Tenant switcher, tenant menu | later | Filament parity (research/filament.md §13) |
| Register-tenant page, edit-tenant-profile page | later | Schema pages; no new mechanism |
| Many-to-many tenant association on create (attach after create) | later | `model.Attach` (https://laravel.com/go/docs/model-relationships#attaching-and-syncing-join-rows) |
| Billing provider hook (`requiresTenantSubscription`) | later, after tenancy | No first-party billing in Laravel for Go; a plugin can provide it through `tenancy.SubscriptionGate` |
| Global-scope tenancy on models | dropped | Laravel for Go has no global scopes (ADR-010) |
| Tenancy through Livewire model restoration | dropped | No server component state. Every record is reloaded through the scoped source on every request, which closes Filament's documented gap (research/filament.md §13) |

## Responsibilities

- Resolve the tenant from the route parameter or the host, before any panel handler runs.
- Check `CanAccess(user, tenant)` on every request. It is security-critical against URL guessing.
- Put the tenant in the request context and expose `tenancy.Current[Tn](ctx)`.
- Wrap every `data.Source[T]` of a tenant panel in `tenancy.Scoped[T]`.
- Constrain options lookups, relationship selects, `Unique` and `Exists` rules, relation managers, bulk "all matching" queries and exports.
- Add the tenant parameter to every URL the panel generates: navigation, breadcrumbs, redirects and action URLs.
- Provide the tenant switcher data, the default tenant after login, and redirect users without a tenant to registration (when enabled).
- **Startup check:** every model-backed resource of a tenant panel is either scoped (its foreign key is in its `data.FieldMap`) or explicitly declares `TenantNone` or `TenantVia`.

**Not responsible for:**

- **Authorization.** `Can` still runs, and the docs repeat Filament's warning that scoping is not authorization.
- **Code outside the admin** (the app's own handlers and jobs). `tenancy.Scope[T](ctx, q)` is offered for custom pages.
- **Database-per-tenant or schema-per-tenant.** That is a different pattern, and a custom `data.Source` can do it.

## Go API sketch

```go
package tenancy

type Config[U, Tn any] struct {
	Param      string                                                         // route parameter name, e.g. "team"
	Domain     string                                                         // alternative: "{team}.example.com"
	RouteKey   string                                                         // tenant column the URL uses, e.g. "slug"; default the key
	Resolve    func(ctx context.Context, key string) (*Tn, error)             // nil, db.ErrNotFound → 404
	CanAccess  func(ctx context.Context, u *U, t *Tn) error                   // required; denial → 404 (not 403, to avoid confirming existence)
	Tenants    func(ctx context.Context, u *U) ([]Tn, error)                  // for the switcher
	Default    func(ctx context.Context, u *U) (*Tn, error)                   // optional; else the first of Tenants
	ForeignKey string                                                         // default scoping column, e.g. "team_id"
	Label      func(t *Tn) string                                             // switcher label
	Register   *schema.Schema                                                 // optional register-tenant page
	OnRegister func(c schema.Context, u *U, state schema.State) (*Tn, error)
	Profile    *schema.Schema                                                 // optional edit-tenant page
}

func New[U, Tn any](cfg Config[U, Tn]) *Tenancy[U, Tn]

// Access from any admin callback or custom page.
func Current[Tn any](ctx context.Context) (*Tn, bool)
func Key(ctx context.Context) (string, bool)                                   // the tenant's key as a string

// For custom pages that query models directly.
func Scope[T any](ctx context.Context, q *model.Builder[T]) *model.Builder[T]

// The source wrapper (framework-internal, exported for custom sources).
func Scoped[T any](src data.Source[T], rule Rule) data.Source[T]

type Rule struct {
	Column   string // "team_id"
	Via      string // "project.team_id": WhereRelation("project", "team_id", "=", key)
	None     bool
}
```

Per-resource override, in `Configure` (ADR-005):

```go
func (ProjectResource) Configure(c *resource.Config) {
	c.Tenancy = resource.TenantColumn("team_id")        // default when ForeignKey is set
}
func (TaskResource) Configure(c *resource.Config) {
	c.Tenancy = resource.TenantVia("project.team_id")   // ownership through a relation
}
func (CountryResource) Configure(c *resource.Config) {
	c.Tenancy = resource.TenantNone                     // shared lookup data
}
```

Panel usage:

```go
panel.New[models.User]("app").Path("/app").
	Tenancy(tenancy.New(tenancy.Config[models.User, models.Team]{
		Param:      "team",
		RouteKey:   "slug",
		ForeignKey: "team_id",
		Resolve: func(ctx context.Context, slug string) (*models.Team, error) {
			t, err := model.Query[models.Team]().Where("slug", "=", slug).First(ctx)
			return &t, err
		},
		CanAccess: func(ctx context.Context, u *models.User, t *models.Team) error {
			ok, err := model.Query[models.Membership]().
				Where("user_id", "=", u.ID).Where("team_id", "=", t.ID).Exists(ctx)
			if err != nil { return err }
			if !ok { return auth.Deny("") }
			return nil
		},
		Tenants: func(ctx context.Context, u *models.User) ([]models.Team, error) {
			return model.Query[models.Team]().WhereRelation("members", "users.id", "=", u.ID).Get(ctx)
		},
		Label: func(t *models.Team) string { return t.Name },
	})).
	Resources(resource.New[models.Project](ProjectResource{}))
```

`First`, `Exists` and `Get` are model builder methods (https://laravel.com/go/docs/models#retrieving-models). The exact `Exists` signature is UNVERIFIED.

## Wire and TypeScript

```ts
// shared admin prop
interface TenantShared {
  current: { key: string; label: string; avatarUrl?: string };
  switcher: { key: string; label: string; url: string }[];  // url: the same page in the other tenant, or its dashboard
  menu: WireNode[];                                          // action nodes: profile, register, billing (plugin)
  searchable: boolean;                                       // > 10 tenants
}
```

**Registry component:** `components/tungsten/tenant-switcher.tsx`, shown in the sidebar header.

**Hooks:** `useTenant()` in core returns `tungsten.tenant`. URLs always come from the server, so the client never builds tenant URLs.

## shadcn components

| Part | shadcn | Extra library | Gap |
|---|---|---|---|
| Switcher | `sidebar` (`SidebarMenuButton` in the header), `dropdown-menu`, `avatar` | none | none |
| Searchable switcher (> 10 tenants) | `command` inside `popover` | `cmdk` (via `command`) | none |
| Register and profile pages | the standard schema components | none | none |

The shadcn Sidebar docs show a team switcher in the sidebar header (research/shadcn.md §5, "Sidebar component"). We follow that layout.

## Server lifecycle

1. **Routes.** The panel group gets `Prefix("/app/{team}")`, or `Domain("{team}.example.com")` (https://laravel.com/go/docs/routing#domain-routing). A non-`APP_URL` host must be in `TrustHosts` (research/laravel-go.md Part B §2). Auth routes (login, password reset) stay outside the tenant prefix.
2. **Tenant middleware**, after `panel.Authenticate[U]`:
   1. Read the key with `r.PathValue("team")` (https://laravel.com/go/docs/routing; src: routing/router.go).
   2. Call `Resolve`.
   3. Call `CanAccess`. A denial gives 404.
   4. Store the tenant in the request context.
   5. Remember the last tenant in the session (`tungsten.tenant.<panel>`).
3. **A request without a tenant** (`/app`) redirects to `Default(user)`, or to the remembered tenant. With no tenant at all, it goes to the register-tenant page when configured, otherwise 403.
4. **Data.** Every resource's `Source()` is wrapped once at startup in `tenancy.Scoped`:
   - `List`, `Count` and `Each` add `Where(column, key)`, or `WhereRelation(...)` for `Via`.
   - `Find` adds the same constraint. A row outside the tenant gives `db.ErrNotFound`, and therefore 404.
   - `Create` sets the foreign key through the `data.FieldMap` before the insert. For `Via` rules, the developer's form must select a parent that is itself scoped; the parent's `Exists` rule is tenant-constrained.
   - `Update` and `Delete` always load through the scoped `Find`, and never take a client-provided record directly.
5. **Rules and lookups.**
   - The options endpoint builds its query through the related type's scoped source when one is registered, or adds the column constraint when the related table has the foreign key.
   - `model.Unique[T]` and `model.Exists[T]` rules generated by ADR-008 get the tenant constraint. Whether these rules accept extra `Where` constraints is UNVERIFIED (research/laravel-go.md Part B §6); the fallback is a framework rule that runs a scoped `Exists` query.
6. **URLs.** The panel's URL builder passes `team=<key>` to `urls.Route` (https://laravel.com/go/docs/urls#urls-for-routes) for every panel route. Developers who link from app code call `tungsten.URL(ctx, "app.projects.edit", "project", p)`, which adds the current tenant.
7. **Queued work** (exports, imports, queued bulk actions) stores the tenant key in the job. The job restores it into the context with `tenancy.WithTenant(ctx, key)` before using scoped sources. Jobs have no logged-in user or request (https://laravel.com/go/docs/queues#services-in-jobs).

## Dependencies

- **Subsystems:** `auth-and-mfa.md` (runs after access), `resources-and-pages.md` (`Configure.Tenancy`), `forms.md` (options and validation), `tables.md` (scoped list), `actions.md` (bulk and queued actions), `panels.md` (route prefix, URL builder), `navigation.md` (switcher placement).
- **ADRs:** ADR-006 (`data.Source`, `FieldMap`), ADR-008 (rule constraints), ADR-010 (decision), ADR-011 (routes).
- **Laravel for Go:**
  - routing `Prefix`, `Domain`, `r.PathValue` (https://laravel.com/go/docs/routing#route-groups, #domain-routing)
  - `model.Query[T]` with `Where` and `WhereRelation` (https://laravel.com/go/docs/models#filtering-models)
  - session (https://laravel.com/go/docs/session)
  - `urls.Route` (https://laravel.com/go/docs/urls)
  - queues (https://laravel.com/go/docs/queues)

## Testing (tungstentest)

```go
admin := tungstentest.Panel(client, "app").ActingAs(&ada).Tenant("acme")        // prefixes every URL with /app/acme
admin.List("projects").AssertCanSeeRecords(acmeProject).AssertCanNotSeeRecords(globexProject)
admin.Edit("projects", globexProject.ID).AssertNotFound()                     // record from another tenant
tungstentest.Panel(client, "app").ActingAs(&ada).Tenant("globex").Get("").AssertNotFound() // not a member
admin.Create("projects").Fill(tungstentest.State{"name": "X"}).Submit().AssertHasNoErrors()
client.AssertDatabaseHas("projects", db.Values{"name": "X", "team_id": acme.ID})
admin.Options("tasks.project_id", "").AssertOptionsMissing(globexProject.ID)  // options endpoint is scoped
```

A conformance test in `tungstentest` (`tungstentest.AssertTenantIsolation(t, panel, resources...)`) seeds two tenants and runs list, find, update, delete, options and bulk "all matching" for each resource. It fails if any request reaches the other tenant's rows.

## Open questions

1. **Denied tenant access: 404 or 403?** **Recommended:** 404, so tenant existence is not confirmed. 403 can be made configurable.
2. **Should `CanAccess` be required, or default to "member of `Tenants`"?** **Recommended:** default to checking that the tenant is in `Tenants(user)`, which costs one query. An explicit `CanAccess` replaces it.
3. **Do `model.Unique` and `model.Exists` accept extra constraints?** **Recommended:** verify in the M10 spike. If they do not, ship `tenancy.Unique[T](column)` and `tenancy.Exists[T]()` rules.
4. **Tenant-aware file storage paths** (`tenants/<key>/...`). **Recommended:** on by default for uploads in tenant panels (ADR-015), configurable.
