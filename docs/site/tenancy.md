# Tenancy

Tenancy lets one panel serve many tenants, such as teams or companies. Each request runs inside one tenant, and every record the panel lists, finds, creates, updates, deletes or validates against belongs to it. A user can belong to several tenants and switch between them.

## Turning it on

```go
panel.New[models.User]("app").
	Tenancy(tenancy.New(tenancy.Config[models.User, models.Team]{
		RouteKey: "slug",
		Tenants: func(ctx context.Context, u *models.User) ([]models.Team, error) {
			return model.Query[models.Team]().
				WhereIn("id", db.Table("team_user").Select("team_id").Where("user_id", "=", u.ID)).
				OrderBy("name").
				Get(ctx)
		},
	})).
	Resources(resource.New[models.Project](ProjectResource{}))
```

The panel's pages move to `/app/{team}/...`: `/app/acme/projects`, `/app/acme/projects/7/edit`. The sign-in, sign-out and password pages stay at `/app`. Opening `/app` sends the user to their tenant: the one they used last, else the first `Tenants` returns.

`make:tungsten-panel app --tenant=Team` writes a panel like this one ([Commands](/commands)).

| Field | Meaning |
|---|---|
| `Tenants` | Required. The tenants a user belongs to, for the switcher and the access check. |
| `RouteKey` | The tenant column URLs carry, such as `slug`. The default is the primary key. |
| `ForeignKey` | The column that ties a record to its tenant. The default is the tenant type in snake case plus `_id`, such as `team_id`. |
| `CanAccess` | Whether a user may use a tenant. The default allows the tenants `Tenants` lists. |
| `Resolve` | Loads a tenant by its route key. The default queries the tenant's table. |
| `Default` | Picks the tenant a user lands in. |
| `Label`, `AvatarURL` | How the switcher shows a tenant. The label defaults to a `Name` field. |
| `Param` | The route parameter's name. The default is `tenant`. |
| `Domain` | Serves each tenant on its own subdomain instead (see below). |

A tenant that doesn't exist and one the user may not use both answer 404, so a URL never confirms that a tenant exists.

## How records are scoped

Every resource of a tenant panel must say how its records belong to a tenant, or the app stops at startup with a message naming the resource:

```go
// The default: the model has the panel's foreign key column (team_id).
func (ProjectResource) Configure(c *resource.Config) {}

// Another column.
func (InvoiceResource) Configure(c *resource.Config) {
	c.Tenancy = resource.TenantColumn("billing_team_id")
}

// Through a relationship: notes whose project belongs to the team.
func (NoteResource) Configure(c *resource.Config) {
	c.Tenancy = resource.TenantVia("project.team_id")
}

// Shared by every tenant, such as lookup data.
func (CountryResource) Configure(c *resource.Config) {
	c.Tenancy = resource.TenantNone
}
```

With that in place the panel scopes, without further code:

- lists, searches, filters, tab counts, "select all matching" and exports;
- record pages, actions, relation managers and widgets that open a record: another tenant's key answers 404;
- create, which fills the foreign key; update, which never changes it; delete;
- relationship select options, their validation, and attach and associate candidates, when the related table has the foreign key;
- `Unique()`, which checks within the tenant;
- uploads, which are stored under `tenants/<tenant id>/`.

A resource with its own [data source](/data-sources) must filter by tenant itself: read the tenant with `tenancy.Key(ctx)`. The panel fills the column on create and answers 404 for a record of another tenant.

`resource.New` values belong to one panel. Don't pass the same value to a panel with tenancy and one without; call `resource.New` for each.

`tungsten:doctor` lists how each resource of a tenant panel is scoped.

### Code that queries models itself

The panel only scopes what goes through its resources. Code that runs its own queries, in action handlers, stats or chart widgets, or custom pages, scopes them with `tenancy.Scope`:

```go
count, err := tenancy.Scope(ctx, model.Query[models.Project]()).Count(ctx)
```

`tenancy.Current[models.Team](ctx)` returns the tenant itself, and `panel.URL(ctx, "/projects")` builds a link inside the current panel and tenant.

Scoping is not authorization. A member of a team can reach every record of that team that the resource's `Can` method allows.

## The tenant switcher

The sidebar shows the current tenant above the navigation. Its menu lists the user's tenants and, when they are on, links to the tenant's settings and to a new tenant. With more than ten tenants it becomes a popover with a search box. It is the `tenant-switcher` registry item, which `tungsten:install` adds with the shell.

## Registration and profile pages

```go
tenancy.Config[models.User, models.Team]{
	// ...
	Register: teamForm,
	OnRegister: func(ctx context.Context, u *models.User, state schema.State) (*models.Team, error) {
		team := models.Team{Name: state.String("name"), Slug: state.String("slug")}
		if err := model.Create(ctx, &team); err != nil {
			return nil, err
		}
		return &team, model.AttachTo(ctx, &team, "members", u.ID)
	},
	Profile: teamForm,
	SaveProfile: func(ctx context.Context, t *models.Team, state schema.State) error {
		return model.Update(ctx, t, db.Values{"name": state.String("name"), "slug": state.String("slug")})
	},
}
```

`Register` adds `/app/new`, where a user creates a tenant; a user without one is sent there. `Profile` adds the tenant's settings page at `/app/{team}/tenant-profile`, filled from the tenant's fields. `CanEditProfile` limits who may open it. After a save that changes the route key, the panel redirects to the new URL.

The form validates the state before `OnRegister` or `SaveProfile` runs, so check that a slug is free there. In route mode, also reject the slugs `new`, `login`, `logout`, `password` and `-`: a team with one of them would be hidden behind the panel's own pages. The blog's `examples/blog/writer/panel.go` does both.

## Subdomains

```go
tenancy.Config[models.User, models.Team]{
	Domain:   "{team}.example.com",
	RouteKey: "slug",
	// ...
}
```

With `Domain`, the tenant's pages are at `acme.example.com/app/...`, and `/app` on the main host (`APP_URL`) holds the sign-in page and sends users to their tenant's host. Set `SESSION_DOMAIN=.example.com` so the session cookie reaches every subdomain. Subdomains of `APP_URL` are trusted by default; other hosts need `middleware.TrustHosts`.

## Queued work and notifications

Exports, imports and queued bulk actions remember the tenant they started in. Each job resolves it again for the user who started it, so the work stays in that tenant, and fails if the user has left it. A download link works only in its own tenant.

Notifications belong to the user and the panel, not to a tenant: the bell shows the same list in every tenant.

## Testing

```go
app := tungstentest.Panel(t, client, "app").ActingAs(&writer)
acme, globex := app.Tenant("acme"), app.Tenant("globex")

acme.List("projects").AssertCanSeeRecords(apollo).AssertCanNotSeeRecords(zeus)
app.Tenant("initech").Visit("/").AssertNotFound() // not a member of Initech

// Every request the step makes in Globex answers 404 in Acme.
acme.AssertCannotReach(globex, func(g *tungstentest.PanelTester) {
	g.Edit("projects", zeus).MountAction("rename").CallAction()
})

app.TenantRegistration().Fill(tungstentest.State{"name": "Initech", "slug": "initech"}).Submit()
acme.TenantProfile().Fill(tungstentest.State{"name": "Acme Corp"}).Submit()
```

In domain mode, `app.Host("acme.example.com")` sends the requests to the tenant's host. See [Testing](/testing).
