# ADR-010: Authentication, authorization and tenancy

- **Status:** Accepted (planning). MFA and tenancy are designed here but scheduled after v1 (`90-roadmap.md`).
- **Related:** ADR-006 (scoping happens in the data source), ADR-007 (actions re-authorize), `subsystems/auth-and-mfa.md`, `subsystems/tenancy.md`

## Context

Filament provides the following (research/filament.md §12 and §13):

- **Per-panel authentication:** a guard per panel, `canAccessPanel()`, and its own login, registration, password reset, email verification and profile pages.
- **MFA:** app-based TOTP and email codes, plus recovery codes.
- **Authorization:** Laravel policies mapped to pages and actions (`viewAny`, `create`, `update`, `view`, `delete`, `deleteAny`, `forceDelete`, `restore`, `reorder`, `replicate`). A missing policy allows everything unless `strictAuthorization()` is on.
- **Tenancy:** a route parameter or domain names the tenant. `canAccessTenant` checks access, and a global scope plus automatic association enforce it. Filament's own docs warn that tenancy is not authorization.

Laravel for Go provides (research/laravel-go.md Part C, "Authentication" and "Authorization"):

- **One guard per app.** There is one `auth.Session[U]`. The session keys are fixed (`_auth.web.id`, `remember_web`), so a second user type in the same app would collide (src: session/session.go:56, auth/guard.go:28-35, read from source and UNVERIFIED at runtime).
- **Login primitives:** `auth.Attempt(r, email, pw, remember)`, `auth.Validate[U]`, `auth.Login[U]`, `auth.Logout`, `auth.User[U](ctx)` and `auth.Check(ctx)` (https://laravel.com/go/docs/authentication).
- **Middleware:** `auth.Authenticate{}` always redirects to the route named `login` (src: auth/middleware.go:17-22).
- **Password reset:** `auth.SendResetLink[U]`, `auth.ResetPassword[U]`, `auth.UpdatePassword`, `auth.CurrentPassword` (https://laravel.com/go/docs/passwords).
- **Policies:** `auth.Ability[U]` is `func(*U) error` with the record captured by closure. Checks are `auth.Authorize`, `auth.Can`, `auth.AuthorizeFor` and `auth.Allows`. There is no Gate registry and no before-hook; super-admins use a wrapper pattern (https://laravel.com/go/docs/authorization).
- **Not provided:** MFA, global scopes and tenancy helpers.
- **Encrypted fields:** `crypt.Encrypted` model fields exist (https://laravel.com/go/docs/encryption).
- **Rate limiting:** `rate` exists (https://laravel.com/go/docs/rate-limiting).

## Part 1: Authentication

### Options

- **A. The panel is generic over the app's single user type `U`, and access is gated by a function (chosen).** Admins and customers are both `U`. Admin access is decided by `panel.Access(func(c context.Context, u *U) error)`.
- **B. A separate admin user model and guard, as is common in Filament.** It is impossible without patching Laravel for Go's session guard, because of the fixed keys. Shipping our own guard would duplicate session, remember-me and password fingerprinting, all of which are security-sensitive.
- **C. No authentication from the framework.** The developer protects the panel with their own middleware. It is simple, but it fails "a full CRUD resource needs no React" for the login page and leaves every app re-implementing login.

### Decision: A

- `panel.New[models.User]("admin")`. The type argument is the app's `auth.Session[U]` user type.
- **Middleware:** `panel.Authenticate[U]{Panel: id}` is our own middleware.
  - For guests it redirects to the panel's `admin.login` route, or returns 401 for JSON. It also stores the intended URL, so that `auth.RedirectIntendedRoute("admin.dashboard")` works after login (https://laravel.com/go/docs/responses#redirecting-to-the-intended-page).
  - Then it calls the panel's `Access` function. On failure it returns 403, or logs the user out and redirects with a message when `panel.LogoutOnDenied()` is set.
  - It cannot reuse `auth.Authenticate{}`, because that hard-codes the route `login`.
- **Pages the framework ships** are Inertia pages built from schemas, so they need no extra React:
  - **Login:** `auth.Attempt`, throttled per email+IP with `rate` at five attempts a minute, plus "remember me".
  - **Logout**.
  - **Password reset** (request, then reset), using `auth.SendResetLinkWith[U]` and `auth.ResetPassword[U]`.
    - **Constraint found in the source:** the reset link is always built from the route named exactly `password.reset` (src: auth/passwords.go:31-36, 90). The panel's own route is `admin.password.reset`.
    - **Decision:** the request page calls `SendResetLinkWith`, takes the `token` query value out of the generated link, and mails its own admin link built with `urls.Route(r, "<panel>.password.reset", ...)` through a framework mailable.
    - The app must still have *a* `password.reset` route, or `urls.Route` fails. When the app has none, `panel.PasswordReset(panel.RegisterGlobalResetRoute())` registers a `password.reset` route that redirects to the first panel's reset page.
    - Whether a missing route fails at send time or at startup is UNVERIFIED, and is logged in `91`.
    - `U` must satisfy `mail.Recipient` to receive the mail, which a type constraint on the option enforces at compile time.
  - **Profile:** name, email, and password change through `auth.UpdatePassword` + `auth.CurrentPassword`.
  - **Later:** registration and email verification.

  Each page can be turned off or replaced with a custom page (`panel.Login(myPage)`).
- **When the app already has a login page:** `panel.UseAppLogin("login")` skips our login routes and redirects to the app's route.

## Part 2: Authorization

### Options

- **A. An optional `Can` method on the resource definition, receiving an ability enum and the record (chosen).**

  ```go
  func (PostResource) Can(c resource.Context, a resource.Ability, p *models.Post) error {
  	u := auth.User[models.User](c)
  	switch a {
  	case resource.ViewAny, resource.View:
  		return nil
  	case resource.Create:
  		return auth.Authorize(c, policies.CreatePost())
  	case resource.Update, resource.Delete:
  		return auth.Authorize(c, policies.UpdatePost(p))
  	}
  	return auth.Deny("")
  }
  ```

  The developer's existing `auth.Ability[U]` policies are reused unchanged.
- **B. Ability fields on a configuration struct** (`Update func(*T) auth.Ability[U]`, …). It suits the policy style closely but needs nine optional fields, and it has to be generic over both `T` and `U`, so the resource type becomes `Resource[T, U]`. That adds noise everywhere for little gain.
- **C. A string-keyed registry (Gate-like):** `panel.Gate("posts.update", fn)`. Strings lose type safety, and Laravel for Go deliberately has no Gate.

### Decision: A, with these rules

- **Abilities:** `ViewAny`, `View`, `Create`, `Update`, `Delete`, `DeleteAny`, `Restore`, `ForceDelete`, `Reorder` and `Replicate`, matching Filament's list. Custom actions call `Authorize(fn)` themselves (ADR-007).
- **Where checks happen.** Every check is on the server and on every request: page load, eval, options, action mount and action run.
  - Results go to the client only as `visible` and `disabled` flags on nodes and on per-row actions (ADR-006 `rows[].actions`).
  - **The client is never trusted.** A hidden button that is still posted fails with 403.
  - The `ViewAny` check gates the list page and the navigation item.
  - `View`, `Update` and `Delete` are checked per row to decide whether each row's actions show. This is N calls to a plain Go function, so it is cheap.
- **Default when `Can` is not implemented.** The resource allows everything to anyone who passed `panel.Access`, which is Filament's default.
  - `panel.StrictAuthorization()` turns a missing `Can` into a startup error.
  - **Open question (logged in `91`):** should strict be the default? The recommended answer is "strict off in v1, with a startup warning in debug mode".
- **Super-admin.** `panel.Before(func(c context.Context, u *U, a resource.Ability) (allow bool, decided bool))` is checked before every resource's `Can`. The framework thereby provides the before-hook that Laravel for Go leaves to a wrapper pattern.
- **Row visibility is separate from row access.** `ViewAny` does not filter rows, which matches Filament. Row filtering belongs in the resource's `Query` scope (ADR-005), and the docs say so explicitly.
- **Relationship actions** (attach, detach, associate) check `Update` on the owner record and `View` on the related record by default. Filament checks no policy here (research/filament.md §12), and we close that gap.

## Part 3: MFA (after v1, designed now so that v1 does not block it)

| Step | Mechanism |
|---|---|
| Login with MFA enabled | `auth.Validate[U]` checks credentials **without** logging in. The user ID and a short expiry go into the session under `tungsten.mfa.pending`, and the response redirects to `admin.mfa.challenge`. |
| Challenge | A TOTP code is verified with RFC 6238 implemented in `mfa/totp.go` (M11: `github.com/pquerna/otp` is not maintained, U13) against a secret stored in a `crypt.Encrypted[string]` field. Recovery codes are stored as hashes. On success: `auth.Login[U]`, then a session regenerate (https://laravel.com/go/docs/authentication#logging-in-manually). |
| Storage | The developer's `U` implements an interface: `mfa.User` with `MFASecret() *crypt.Encrypted[string]`, `RecoveryCodes() …`, and setters. Alternatively the package's own `tungsten_mfa` table keyed by user ID (migration via `app.Migrations`), which needs no model change. **Default: the package table** (logged in `91`). |
| Enforcement | `panel.MFA(mfa.App(), mfa.Required())`. A required-but-not-set-up user is sent to the setup page after login. |
| Email codes | `mfa.Email()` sends a six-digit code through Laravel for Go mail and keeps a hash in the cache with a 10-minute TTL (https://laravel.com/go/docs/cache). |

## Part 4: Tenancy (after v1)

### Options

- **A. Scoping in the data-source wrapper (chosen).** The tenant is resolved by middleware, and every `data.Source[T]` the panel uses is wrapped with a `tenancy.Scoped` source.
- **B. A global scope on the model.** Laravel for Go has no global scopes (research/laravel-go.md Part C, "Global scopes").
- **C. Developer-written scoping in each resource's `Query`.** It is easy to forget once, and the result is a data leak.

### Decision: A

```go
panel.New[models.User]("app").
	Tenancy(tenancy.New[models.User, models.Team](tenancy.Config[models.User, models.Team]{
		Param:      "team",                                   // routes become /app/{team}/...
		Resolve:    func(c context.Context, key string) (*models.Team, error) { ... },
		CanAccess:  func(c context.Context, u *models.User, t *models.Team) error { ... },
		Tenants:    func(c context.Context, u *models.User) ([]models.Team, error) { ... }, // tenant switcher
		ForeignKey: "team_id",                                 // default scoping column
	}))
```

- **Resolution.** Middleware reads the route parameter, or the host via `routing.Domain` for subdomain tenancy, and calls `Resolve` and then `CanAccess`. It stores the tenant in the request context with `tenancy.Current[Tn](ctx)`. Routes and URLs include `{team}`. The panel's URL builder adds it automatically, so developers never pass it.
- **Scoping.** `tenancy.Scoped[T]` wraps `data.Source[T]` and covers every path:
  - `List` and `Find` add `Where(ForeignKey, tenant.ID)`.
  - `Create` sets the foreign key through the field map.
  - `Update` and `Delete` load through the scoped `Find` first.
  - Options endpoints, relationship selects, `model.Unique` and `model.Exists` rules get the same constraint (ADR-008).
  - A resource opts out with `Configure(c){ c.Tenancy = resource.TenantNone }`, or uses a relationship path for indirect ownership (`resource.TenantVia("project.team_id")`, which uses `WhereRelation`).
- **Startup check.** In a tenant panel, every model-backed resource must either have the foreign key in its field map or declare `TenantNone` or `TenantVia`. Otherwise the app fails to start. This is the guard against the "forgot once" failure of option C.
- **Not authorization.** Tenancy only scopes data. The docs repeat Filament's warning, and `Can` still runs.

## Consequences

- No second guard and no new session machinery. Admin authentication is ordinary Laravel for Go authentication with framework pages on top.
- Policies are reused as written.
- **Cost:** the panel type is generic over `U` (`panel.Panel[U]`). A non-generic `panel.Any` interface erases it for the plugin and package APIs.
- **Cost:** without multiple guards, "admins and customers in separate tables" is not supported. Logged in `91` with the recommended answer "a single `users` table with a role column; or run the admin as a separate binary".
- **Cost:** tenancy scoping lives in the data layer, so a resource that bypasses `data.Source` and queries `model.Query[T]` directly in a custom page must scope by hand. `tenancy.Scope[T](ctx, q)` is offered for that.

## Milestone 11 result (2026-12-04): MFA, registration and verification as built

Part 3 holds. Details are in subsystems/auth-and-mfa.md, "As built (M11)". The differences:

- No TOTP library: `pquerna/otp` is not maintained (U13), so `mfa/totp.go` implements RFC 6238 (S19). The secret is encrypted with `crypt.EncryptString` in `tungsten_mfa.app_secret`, not a `crypt.Encrypted[string]` field.
- Recovery codes and email codes are hashed with HMAC-SHA256 keyed from the app key, not `hash.Make` (S25). Each is used up with a compare-and-swap, so two requests can't both spend one code.
- The app has one guard, so a user can be signed in without having given a code to this panel: through the app's own login, another panel, or `ActingAs`. The session remembers which user gave a code (`tungsten.mfa.passed`); a signed-in user who hasn't is sent to the challenge (step-up), and the success regenerates the session.
- Gates run in this order: authenticate, `Access`, second factor, email verification, tenant resolution. Pages answer with redirects; requests that expect JSON get 403 (signed in) or 401 (a sign-in awaiting its code is still a guest).
- Registration and email verification are panel options, `Registration()` and `EmailVerification()`. Verification reuses `auth.RequireVerifiedEmail` and `auth.VerifyEmail`; the panel signs its own links with `urls.TemporarySignedRoute`, because `auth.VerificationLink` builds links to the global `verification.verify` route only.

## Milestone 10 result (2026-12-04): tenancy as built

Option A holds, with the scoping one layer lower than sketched: `data.Models.query`, which every model lookup goes through, adds the tenant's constraint, and custom sources are wrapped in `data.ScopeSource`. Details are in subsystems/tenancy.md, "As built (M10)". The main differences:

- `CanAccess` is optional and defaults to membership in `Tenants`. Denial and a missing tenant both answer 404 (S17).
- URLs are built from a base path, `/app/{tenant}`, not with `urls.Route`. `panel.URL(ctx, path)` is the helper for app code.
- Page signatures don't include the tenant; a replayed signature meets the scoped lookup and gets 404. Bulk selections drop foreign keys instead of answering 404.
- Queued runs record the tenant and resolve it again, with the run's user, in each job. Notifications stay per user and panel.
- The startup check also refuses one resource value shared by a panel with tenancy and one without.
- Review fix (2026-12-04): a relation manager's `ViewAny` is checked on every request for its actions (mount, run, eval, step, options, uploads), not only when its tab renders (`TestARelationManagerTheUserMayNotSeeTakesNoRequests`). Record actions still check their own ability on the record, as on a list page.
- Review fix (2026-12-04): `Unique()` in a relation manager's form is checked within the tenant (the source's scope falls back to the tenant's column when the related type has it), and a relationship repeater fills the tenant's column of the records it creates (`data.FillTenant`; `TestRelatedRecordsKeepToTheTenant`). CheckboxList and Select relationships only link existing records, whose options and keys were already scoped; builders hold no records.
- Review fix (2026-12-04): every developer-supplied clause group is added with go.laravel.com's `Scope`, which puts it in parentheses: the resource and relation manager `Query` scopes, tab and filter queries (also tab badge counts), and `RelationshipQuery`. The tenant's constraint is added through `Scope` too, which also parenthesizes earlier conditions that hold an `OR`. Before, a tab such as `Where(a).OrWhere(b)` gave `team_id = ? AND a OR b` and leaked other tenants' rows into lists, exports and bulk "all matching" (`TestTheTenantScopeHoldsAgainstOrWhereInScopesTabsAndFilters`).

## Milestone 5 result (2026-12-03): auth as built

- Panels have their own login page by default (`<panel>.login`, `<panel>.login.store`, `<panel>.logout`); `UseAppLogin(route)` keeps the M1 behaviour. Guests are sent to the login route with the intended URL saved under `url.intended`, which `auth.RedirectIntended` reads after a login. Failed logins count per identifier and IP (`LoginThrottle`, 5 a minute by default) with `rate`; past the limit the field error says how long to wait. A user the Access gate refuses is signed out again at login with "You can't access this panel."; inside the panel the gate answers 403, or signs out with `LogoutOnDenied()`.
- `PasswordReset()` adds `<panel>.password.request`, `.email`, `.reset` and `.update`. `*U` must implement `mail.Recipient`, checked at startup. `auth.SendResetLinkWith` builds its link from the app's `password.reset` route, so the panel takes the token out of that link and mails `panel.ResetPasswordMail` with a link to its own reset page, in the requester's locale. A reset does not sign the user in.
- U8/S16: a panel that sends reset links registers a `Bare` callback, which runs after every web route, and panics at startup with a message naming `RegisterGlobalResetRoute()` when no route is named `password.reset` (`tungsten.CheckResetRoute`). `RegisterGlobalResetRoute()` adds `/password/reset/{token}`, which redirects to the panel's reset page; only one panel may call it. An app that registers `password.reset` in its own `Routes.Bare` is checked too early and must use a web route.
- `Profile()` edits `name` and `email` (checked for uniqueness by hand) and changes the password with `auth.CheckPassword` and `auth.UpdatePassword`.
- `Before(fn)` runs in `Resource.can`, the single authorization point, so pages, actions, bulk actions and navigation all see it. Q3: `StrictAuthorization()` makes a resource without `Can` a startup error; without it, debug mode logs a warning listing such resources (skipped when `APP_ENV=testing`).
- U22: username login works when the app sets `auth.Session[U]{Username: "username"}`; `LoginIdentifier("username")` names the form field to match.

## Cleanup after review (2026-12-04)

- `panel.Authenticate[U]{Panel: p}` is exported, so apps can send guests on their own routes to a panel's login page. It checks sign-in only; the `Access` gate stays a separate panel middleware, so the struct has no `Access` step as sketched above.
- Every key derived from the app key goes through `internal/keys.Derive(appKey, label)`, which is HMAC-SHA256(appKey, label): page signatures (`tungsten.page-signature.v1`), upload tokens (`tungsten.upload-token.v1`) and MFA code hashes (`tungsten.mfa.v1`). The MFA key used to be the bytes `"tungsten.mfa:" + appKey`, so recovery codes and pending email codes hashed before this change no longer match. This is pre-release, so there is no migration: users who set up MFA before it regenerate their recovery codes (or set MFA up again). App secrets are unaffected; they are encrypted with `crypt`, not with this key.
- A user's primary key as text has one implementation, `notify.UserKey`. The panel's MFA state, page signatures, upload stages and notification ownership all call it.
