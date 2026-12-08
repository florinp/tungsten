---
name: tungsten-auth-and-tenancy
description: Implements who may use a Tungsten panel and what they may do: the panel's Access gate, resource Can methods, Before, StrictAuthorization, action and page checks, login options, profile, registration, email verification, MFA, and multi-tenant panels with record scoping. Use when changing panel access, permissions, sign-in features, or anything in a panel with Tenancy.
---

# Tungsten Authorization & Tenancy

Read `<docs>/auth.md`, `<docs>/resources.md#authorization` and `<docs>/tenancy.md` (locate via `.agents/skills/writing-tungsten-panels/scripts/docs-path.sh`). Sign-in itself is Laravel for Go's: see the `auth-and-authorization` skill for the user model and `auth.Session`.

## The Layers

A request passes these in order. Put each check in its layer rather than repeating it in handlers or callbacks:

1. **Sign-in.** `panel.New[models.User]` uses the app's `auth.Session[models.User]`. Guests go to `/{panel}/login`, or the app's login with `UseAppLogin("login")`.
2. **Panel gate.** `Access(func(ctx, u *models.User) error)` runs on every panel request. A panel without it lets every signed-in user in, so give every panel one.
3. **Resource abilities.** `Can(c resource.Context, a resource.Ability, rec *T) error` on the definition. Pages, actions, bulk actions, navigation, global search, imports and queued jobs all ask it.
4. **Record scope.** `Query(ctx, q)` on the definition, and tenancy. A record outside the scope answers 404.
5. **Extra checks.** Custom pages: `Can(fn)`. Actions: `Authorize(fn)`, `VisibleUsing(fn)`. Widgets: `CanView(fn)`. Relation definitions: their own `Can`.

## Footguns

- **Authorization is allow-by-default.** A resource without `Can` lets every user the panel admits do everything. Debug mode logs a warning naming such resources; `StrictAuthorization()` on the panel makes it a startup error. Turn it on in any panel where users differ in what they may do, and write a `Can` for each resource.
- The abilities are `ViewAny`, `View`, `Create`, `Update`, `Delete`, `DeleteAny`, `Reorder`, and `Attach`, `Detach`, `Associate`, `Dissociate` for relation managers. `rec` is nil for `ViewAny` and `Create`, so guard before dereferencing it.
- Return `nil` to allow and `auth.Deny("message")` to refuse with 403. Read the user with `auth.User[models.User](c)`.
- Use `Before(func(ctx, u, ability) (allow, decided bool))` for super-admins, not a check copied into every `Can`.
- `DeleteBulkAction` checks `DeleteAny` only; add `AuthorizeEach()` when deletion depends on the record.
- Hiding an action with `VisibleUsing` also refuses requests that name it, but don't rely on it for record permissions that belong in `Can`.
- Laravel for Go has one user type per app. Tell admins from other users with a column (`is_admin`, a role) and check it in `Access` and `Can`; don't add a second guard.
- Keep `json:"-"` on `Password`, `RememberToken` and any secret on the user model, so they never reach Inertia props or JSON.
- `panel.New[U]` needs `U` to implement `auth.Authenticatable` with value receivers (`AuthIdentifier`, `AuthPassword`, `AuthRememberToken`); a pointer receiver doesn't satisfy it. The panel keys users by `AuthIdentifier()`, so return the primary key as text.
- Prefer 404 to 403 when a user must not learn that a record exists: narrow `Query` rather than denying `View`.

```go
func Panel() *panel.Panel[models.User] {
	return panel.New[models.User]("admin").
		StrictAuthorization().
		Access(func(_ context.Context, u *models.User) error {
			if !u.IsAdmin {
				return auth.Deny("Only admins may use the admin panel.")
			}
			return nil
		}).
		Resources(Resources...)
}

func (PostResource) Can(c resource.Context, a resource.Ability, p *models.Post) error {
	u := auth.User[models.User](c)
	switch a {
	case resource.ViewAny, resource.View, resource.Create:
		return nil
	case resource.Update, resource.Delete:
		return auth.Allow(p != nil && p.AuthorID == u.ID)
	}

	return auth.Deny("")
}
```

## Sign-in Features

Each is one panel method, with requirements on the user type checked at startup:

| Method | Needs |
| --- | --- |
| `PasswordReset()` / `RegisterGlobalResetRoute()` | `*User` implements `mail.Recipient`; a route named `password.reset` (only one panel may register it) |
| `Profile()` | `name` and `email` fields |
| `Registration()` | as `Profile`; throttled per IP |
| `EmailVerification()` | `User` implements `auth.MustVerifyEmail` (`HasVerifiedEmail`, `EmailForVerification`, value receivers); an `EmailVerifiedAt *time.Time` (or `EmailVerified bool`) field the panel sets; `MailAddress() mail.Address` |
| `MFA(mfa.App(...), mfa.Email(), mfa.Required())` | `laravel migrate` for `tungsten_mfa`; `MailAddress()` for email codes |
| `LoginIdentifier("username")` | the same `Username` on `auth.Session` |

## Tenancy

`Tenancy(tenancy.New(tenancy.Config[models.User, models.Team]{...}))` serves the panel's pages under `/{panel}/{tenant}/...` (or a subdomain with `Domain`). `Tenants` is required: the tenants a user belongs to.

Every resource of a tenant panel must say how its records belong to a tenant, or the app won't start:

```go
func (ProjectResource) Configure(c *resource.Config) {}                                         // the panel's foreign key, such as team_id
func (InvoiceResource) Configure(c *resource.Config) { c.Tenancy = resource.TenantColumn("billing_team_id") }
func (NoteResource) Configure(c *resource.Config)    { c.Tenancy = resource.TenantVia("project.team_id") }
func (CountryResource) Configure(c *resource.Config) { c.Tenancy = resource.TenantNone }       // shared lookup data
```

With that, the panel scopes lists, searches, filters, record pages, actions, relation managers, relationship options, `Unique`, creates (it fills the foreign key) and uploads.

- **The panel only scopes what goes through resources.** Every query you write yourself, in an action handler, a widget, a custom page or a `NavigationBadge`, must be scoped: `tenancy.Scope(ctx, model.Query[models.Project]())`. `Scope` filters by the panel's foreign key only when the model has that column; for records tied through a relationship, filter by the tenant yourself with `tenancy.Current[models.Team](ctx)`.
- A resource with its own data source filters by tenant itself, with `tenancy.Key(ctx)` or `tenancy.Current`.
- Don't pass one `resource.New` value to a tenant panel and a plain one; call `resource.New` for each.
- Scoping is not authorization: a member sees every record of the team that `Can` allows.
- In route mode, reject tenant slugs `new`, `login`, `logout`, `password` and `-` in the registration and profile forms.
- Build links inside the current panel and tenant with `panel.URL(ctx, "/projects")`, never by concatenating the path.

Test isolation with `AssertCannotReach` (`testing-tungsten-panels` skill): it replays every request one tenant made against another and expects 404s.
