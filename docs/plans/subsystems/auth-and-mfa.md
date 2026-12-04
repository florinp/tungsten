# Subsystem: authentication, authorization and MFA

This subsystem decides who may enter a panel and what they may do inside it. It ships the panel's auth pages: login, logout, password reset and profile. It maps the app's existing Laravel for Go policies onto resource pages and actions, and it designs MFA now so that v1 does not block it.

Everything rests on Laravel for Go's single session guard, `auth.Session[U]`. The panel is generic over that `U` (ADR-010).

**Status:**

| Feature | Status | Reason |
|---|---|---|
| Panel access gate `panel.Access(fn)` | v1 | Replaces Filament's `canAccessPanel` |
| Own authenticate middleware `panel.Authenticate[U]` | v1 | `auth.Authenticate{}` hard-codes the route `login` (src: auth/middleware.go:17-22) |
| Login (throttled, remember me), logout | v1 | Required for a usable panel |
| Password reset (request and reset) | v1 | Laravel for Go provides the primitives (https://laravel.com/go/docs/passwords) |
| Profile page (name, email, password change) | v1 | Uses `auth.UpdatePassword` + `auth.CurrentPassword` (https://laravel.com/go/docs/authentication#logging-out-other-devices) |
| Resource authorization through the optional `Can` + `panel.Before` | v1 | ADR-010 |
| `panel.StrictAuthorization()` | v1 (opt-in) | Default off, with a debug-mode warning (open question) |
| `panel.UseAppLogin(route)` | v1 | Apps that already have a login page |
| MFA: app TOTP, email codes, recovery codes, required MFA | later (M11) | Not in Laravel for Go; security-sensitive, so it gets its own milestone (research/laravel-go.md Part C, "Multi-factor authentication") |
| Registration, email verification | later (M11) | Laravel for Go has the verification primitives (https://laravel.com/go/docs/verification); low priority for back offices |
| Email-change verification | later | Needs signed URLs and a pending-email store (https://laravel.com/go/docs/urls#signed-urls) |
| Separate admin guard or user model | dropped | One guard with fixed session keys (src: session/session.go:56, auth/guard.go:28-35; UNVERIFIED at runtime) |
| Swappable response contracts (`LoginResponse`, …) | dropped | Replaced by `panel.AfterLogin(fn)` and by replacing whole pages |
| Re-confirming the password before sensitive actions | later | No password-confirm middleware in Laravel for Go (research/laravel-go.md Part C, "Missing") |

## Responsibilities

- Route registration for the auth pages under `<panel>.login`, `<panel>.password.*` and `<panel>.profile` (ADR-011).
- **Guest handling:** redirect to the panel login, remembering the intended URL.
- **The access gate** after authentication, on every panel request.
- **Login throttling** per email and IP.
- **Authorization checks** for every page, row, action, eval, options and upload request. Results go to the client only as `visible` and `disabled` flags.
- **The user menu data:** name, email, avatar URL, profile link, logout.
- **MFA (later):** challenge flow, setup and disable on the profile page, recovery codes, and enforcement middleware.

**Not responsible for:**

- user storage, hashing, sessions or remember-me cookies (Laravel for Go: https://laravel.com/go/docs/authentication)
- defining policies (they stay in the app as `auth.Ability[U]` functions; https://laravel.com/go/docs/authorization#writing-policies)
- social login (the app can add it and use `panel.UseAppLogin`)

## Go API sketch

```go
// Panel configuration (package panel).
func New[U any](id string) *Panel[U]

func (p *Panel[U]) Access(fn func(ctx context.Context, u *U) error) *Panel[U]
func (p *Panel[U]) Before(fn func(ctx context.Context, u *U, a resource.Ability) (allow, decided bool)) *Panel[U]
func (p *Panel[U]) StrictAuthorization() *Panel[U]
func (p *Panel[U]) Login(opts ...auth.LoginOption) *Panel[U]          // package "github.com/florinp/tungsten/auth" imported as adminauth
func (p *Panel[U]) UseAppLogin(routeName string) *Panel[U]
func (p *Panel[U]) Profile(opts ...auth.ProfileOption) *Panel[U]
func (p *Panel[U]) LogoutOnDenied() *Panel[U]
func (p *Panel[U]) UserDisplay(fn func(u *U) panel.UserInfo) *Panel[U] // name, email, avatar URL

// Password reset needs *U to implement mail.Recipient. A method cannot add that constraint to U,
// so it is checked at startup (any(new(U)).(mail.Recipient)), and a failure stops the app with a clear error.
// The reset pages exist only when this is called.
func (p *Panel[U]) PasswordReset(opts ...PasswordResetOption) *Panel[U]
func RegisterGlobalResetRoute() PasswordResetOption // adds a "password.reset" route if the app has none (see below)

type UserInfo struct {
	Name, Email, AvatarURL string
}
```

To avoid a name clash with `go.laravel.com/auth`, the framework's auth package is `github.com/florinp/tungsten/adminauth`:

```go
package adminauth

type LoginOption func(*loginConfig)

func Schema(fn func(s *schema.Schema) *schema.Schema) LoginOption   // add fields (e.g. a terms checkbox)
func Throttle(perMinute int) LoginOption                              // default 5 per email+IP
func Remember(enabled bool) LoginOption                               // default true
func Page(p page.Custom) LoginOption                                  // replace the whole page with a custom Inertia page

type ProfileOption func(*profileConfig)

func ProfileSchema(fn func(s *schema.Schema) *schema.Schema) ProfileOption
func ProfileSave[U any](fn func(c schema.Context, u *U, state schema.State) error) ProfileOption
```

Resource authorization is the optional `Can` method (ADR-005, ADR-010):

```go
type Authorizer[T any] interface {
	Can(c resource.Context, a resource.Ability, rec *T) error // rec is nil for ViewAny, Create, DeleteAny
}
```

The method receives the app's existing policies:

```go
// policies/posts.go (app code, unchanged Laravel for Go style)
func UpdatePost(p *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, u *models.User) error {
		if u.ID == p.AuthorID || u.IsAdmin { return nil }
		return auth.Deny("You don't own this post.")
	}
}
```

### MFA sketch (later)

```go
package mfa

type Provider interface {
	ID() string                                         // "app", "email"
	Label(ctx context.Context) string
	Enabled(ctx context.Context, userKey string) (bool, error)
	Challenge(ctx context.Context, userKey string) (*schema.Schema, error)  // fields shown at login
	Verify(ctx context.Context, userKey string, state schema.State) error   // returns form.Invalid on a bad code
	Manage(ctx context.Context, userKey string) []action.Action             // set up / disable / regenerate, shown on the profile page
}

// Optional: run before showing the challenge (send the email code).
type BeforeChallenger interface {
	BeforeChallenge(ctx context.Context, userKey string) error
}

func App(opts ...AppOption) Provider        // TOTP; RecoveryCodes(n), CodeWindow(steps), Issuer(name)
func Email(opts ...EmailOption) Provider    // 6-digit code, TTL 10 min, hashed in cache

// panel.New[models.User]("admin").MFA(mfa.Required(), mfa.App(mfa.RecoveryCodes(8)), mfa.Email())
```

MFA state lives in the package's own table by default (ADR-010; open question 1):

| Column | Type | Notes |
|---|---|---|
| `user_key` | string, primary | works for int64, UUID and ULID keys |
| `app_secret` | text, encrypted | `crypt.Encrypted[string]` (https://laravel.com/go/docs/encryption) |
| `recovery_codes` | text, encrypted JSON of hashes | each code is hashed with `hash.Make` (https://laravel.com/go/docs/hashing) and removed on use |
| `email_enabled` | bool | |
| `last_used_step` | int | the last accepted TOTP time step, to block replay within the window |
| `confirmed_at` | timestamp nullable | set after the first successful code |

## Wire and TypeScript

Auth pages are ordinary schema pages rendered through `tungsten/Page` with `page.kind` set to `auth.login`, `auth.password-request`, `auth.password-reset` or `auth.profile` (ADR-001, ADR-011). The later MFA pages add `auth.mfa-challenge` and `auth.mfa-setup`. They need no extra React. The registry provides one layout, `components/tungsten/layouts/simple-layout.tsx`: a centred card with the brand, which Filament calls the "simple layout".

Shared shell props relevant here:

```ts
interface AdminShared {
  user: { name: string; email: string; avatarUrl?: string } | null;
  userMenu: WireNode[];              // action nodes: profile, logout, plugin items
  auth: { canResetPassword: boolean; hasProfile: boolean };
}
```

Two new field types:

- `field.password`, with a reveal toggle through `input-group`.
- `field.one-time-code` (later), using `input-otp`. Props: `{ length: number; pattern: 'digits' | 'alphanumeric' }`.

Authorization reaches the client only as flags:

```ts
interface ActionFlags { visible: boolean; disabled: boolean; tooltip?: string } // tooltip: the denial message when shown disabled
```

## shadcn components

| Part | shadcn | Extra library | Gap |
|---|---|---|---|
| Simple layout | `card`, `field`, `input`, `button`, `checkbox`, `separator` | none | none |
| Password field | `input-group`, `button` | none | none |
| One-time code (later) | `input-otp` | `input-otp` (research/shadcn.md §5) | none |
| QR code for TOTP setup (later) | none | `qrcode` npm, or an SVG generated in Go by a QR library (UNVERIFIED choice) | **Gap:** shadcn has no QR component. Recommended: generate the SVG on the server |
| User menu | `dropdown-menu`, `avatar` | none | none |
| Recovery codes display (later) | `card`, `button` (copy, download), `alert` | none | none |

## Server lifecycle

**Request to a protected panel route:**

1. The app's web stack runs (session, CSRF, `auth.Session[U]`, `inertia.Middleware`).
2. `panel.Authenticate[U]`: if `auth.Check(r)` is false (https://laravel.com/go/docs/authentication#retrieving-the-logged-in-user), it stores the intended URL and redirects to `<panel>.login`, or returns 401 for JSON.
3. If MFA is required (later) and the session lacks `tungsten.mfa.passed`, it redirects to the challenge or setup page.
4. It runs the `Access` function. On an error: 403 with the denial message, or a logout and redirect when `LogoutOnDenied` is set.
5. Tenant middleware runs, when tenancy is configured (`tenancy.md`).
6. In the handler, every resource check calls `panel.Before`, then the definition's `Can`. A missing `Can` means allow, or a startup error under strict mode.

**Login POST:**

1. Rate limit per `email|ip` with `rate` (https://laravel.com/go/docs/rate-limiting). When exceeded, the email field gets a "Too many attempts. Try again in N seconds." error.
2. Validate the login schema (ADR-008).
3. **Without MFA:** `auth.Attempt(r, email, password, remember)` (https://laravel.com/go/docs/authentication#authenticating-users). On failure, the email field gets the error "These credentials do not match our records." Then the `Access` function runs; if it denies, the user is logged out with an error. On success: `auth.RedirectIntendedRoute(r, "<panel>.dashboard")` (https://laravel.com/go/docs/responses#redirecting-to-the-intended-page).
4. **With MFA enabled for the user (later):**
   1. `auth.Validate[U]` checks the credentials without logging in.
   2. The user key, the remember flag and an expiry of now + 5 min go into the session (`tungsten.mfa.pending`).
   3. `BeforeChallenge` runs, for example to send the email code.
   4. Redirect to the challenge page.
5. **Challenge POST (later):**
   1. Rate limit.
   2. `Provider.Verify`. A recovery code is accepted as an alternative and consumed.
   3. Then `auth.Login[U]`, a session regenerate (https://laravel.com/go/docs/authentication#logging-in-manually), `tungsten.mfa.passed`, and a redirect to the intended URL.

**Password reset:**

1. **Request.** The page calls `auth.SendResetLinkWith[U](r, email, send)` (src: auth/passwords.go:49-69). Like `SendResetLink`, it gives the same answer whether or not the account exists, and it throttles repeat requests within 60 s (https://laravel.com/go/docs/passwords#sending-reset-links).
2. **Link rewriting.** Laravel for Go always builds the link from the route named exactly `password.reset` (src: auth/passwords.go:31-36, 90). Our `send` callback therefore:
   1. takes the `token` query value out of the generated link;
   2. builds the panel's own link with `urls.Route(r, "<panel>.password.reset", "token", token, "email", email)` (https://laravel.com/go/docs/urls#urls-for-routes);
   3. mails it with a framework mailable (ADR-010).
3. **The app must still have a `password.reset` route,** because the framework builds the original link from it. When the app has none, `panel.PasswordReset(panel.RegisterGlobalResetRoute())` registers a `password.reset` route that redirects to the first panel's reset page. Whether a missing route fails when a link is sent or at startup is UNVERIFIED. `tungsten:doctor` checks that the route exists either way.
4. **Reset.** `auth.ResetPassword[U](r, email, token, password)`. It does not log the user in (https://laravel.com/go/docs/passwords#resetting-the-password), so the user is redirected to login with a status notification.

**Logout:** `auth.Logout`, `inertia.ClearHistory(r)` when history encryption is on (https://laravel.com/go/docs/inertia#history-encryption), then a redirect to `<panel>.login`.

## Dependencies

- **Subsystems:** `panels.md` (middleware and route mounting), `resources-and-pages.md` (abilities per page), `actions.md` (`Authorize` per action), `schemas.md` and `forms.md` (auth pages are schemas), `notifications.md` (status toasts), `tenancy.md` (runs after access), `testing-helpers.md`.
- **Laravel for Go:**
  - Auth: `auth.Session[U]`, `auth.Attempt`, `auth.Validate`, `auth.Login`, `auth.Logout`, `auth.Check`, `auth.User` (https://laravel.com/go/docs/authentication)
  - Policies: `auth.Authorize`, `auth.Can`, `auth.Deny` (https://laravel.com/go/docs/authorization)
  - Password reset: `auth.SendResetLink`, `auth.ResetPassword` (https://laravel.com/go/docs/passwords)
  - `rate` (https://laravel.com/go/docs/rate-limiting)
  - `crypt.Encrypted` (https://laravel.com/go/docs/encryption)
  - cache, for email codes (https://laravel.com/go/docs/cache)
  - package migrations, for the MFA table (https://laravel.com/go/docs/packages#migrations)

## Testing (tungstentest)

```go
guest := tungstentest.Panel(client, "admin")
guest.Get("posts").AssertRedirectToRoute("admin.login")
guest.Login("ada@example.com", "secret").AssertRedirectToRoute("admin.dashboard")
guest.Login("ada@example.com", "wrong").AssertHasErrors("email")

tungstentest.Panel(client, "admin").ActingAs(&customer).Get("posts").AssertForbidden() // Access denies

admin := tungstentest.Panel(client, "admin").ActingAs(&editor)
admin.List("posts").AssertRecordActionHidden("delete", othersPost.ID)            // Can denied
admin.List("posts").CallRecordAction("delete", othersPost.ID).AssertForbidden()   // a crafted request still fails

// later
guest.Login("mfa@example.com", "secret").AssertRedirectToRoute("admin.mfa.challenge")
guest.MFA(tungstentest.TOTP(secret)).AssertRedirectToRoute("admin.dashboard")
```

`tungstentest.TOTP(secret)` computes the current code using the time from `client.Now()` (https://laravel.com/go/docs/testing#time-travel).

## Open questions

1. **MFA storage: a package table, or interface methods on the app's `U`?** **Recommended:** the package table (`tungsten_mfa`), so no model change is needed. Offer `mfa.UserStore` for apps that want columns on `users`. **M11:** the package table; `mfa.UserStore` is not built.
2. **TOTP library.** **Recommended:** `github.com/pquerna/otp` (UNVERIFIED for 2026 maintenance), with a fallback of implementing RFC 6238 directly. It is about 60 lines plus test vectors. **M11:** RFC 6238 directly (U13, S19).
3. **Strict authorization by default?** **Recommended:** off in v1, with a startup warning in debug mode listing resources without `Can`. Turn it on by default at 1.0.
4. **Should denied row actions be hidden or shown disabled?** **Recommended:** hidden by default. `.ShowWhenDenied()` shows them disabled with the denial message as a tooltip.
5. **Apps without a `password.reset` route.** Should `RegisterGlobalResetRoute` be the default? **Recommended:** no. Detect the missing route at startup and fail with a message naming the option, so that the package never silently claims a global route name.
6. **Login identifier other than email** (username). **Recommended:** `adminauth.Identifier("username")`, passed through to `auth.Attempt`. Whether `auth.Attempt` supports a non-email column is UNVERIFIED; if it does not, use `auth.Validate`-style manual lookup + `auth.Login`.

## As built (M5)

Login, logout, password reset and profile are built as described in ADR-010, "Milestone 5 result". U22 is settled: a username login needs `auth.Session[U]{Username: "username"}` in the app and `panel.LoginIdentifier("username")` on the panel.

**One user type with a role column (R9).** Laravel for Go has one guard, so admins and other users share a model. Give it a role column, such as the blog's `is_admin`, and gate each panel on it: the blog's `/admin` panel refuses users without `is_admin` in `Access`, and its `/app` panel lets every user in. A `Before` hook can read the same column for a super-admin.

## As built (M11)

```go
panel.New[models.User]("admin").
	MFA(mfa.App(mfa.Issuer("Blog Admin")), mfa.Email(), mfa.RequiredFor(func(ctx context.Context, u *models.User) bool { return u.IsAdmin }))

panel.New[models.User]("app").Registration().EmailVerification()
```

**Options.** `mfa.App(...)` takes `Issuer`, `RecoveryCodes(n)` (8 by default; 0 turns them off) and `Window(steps)` (1). `mfa.Email(...)` takes `Lifetime` (10 minutes). `mfa.Required()` makes every user set up a method; `mfa.RequiredFor[U](fn)` picks some. `Check` refuses a panel with no method, a `RequiredFor` of another user type, or email codes without `mail.Recipient`. The provider interface from the sketch is not built: the two methods are fixed, which kept the challenge and setup pages simple.

**Storage.** `tungsten_mfa` (migration `mfa.Migration`, registered by `tungsten.Register` when a panel has MFA): `user_key`, `app_secret` (encrypted with `crypt`), `app_confirmed_at`, `recovery_codes` (encrypted JSON of HMAC hashes), `email_enabled`, `last_used_step`, timestamps. Email codes live in the cache under `tungsten.mfa.email:<user>` as a hash, for their lifetime.

**Sign-in.** A right password for a user with a method puts `{user, panel, remember, expires}` under `tungsten.mfa.pending` (five minutes) and shows `/{panel}/mfa/challenge`. The user is not signed in: every panel URL redirects to the challenge. A right code calls `auth.Login`, which regenerates the session, and stores the user's key under `tungsten.mfa.passed`. A user signed in some other way gives a code the same way (step-up). A user who must set up a method and has none is sent to `/{panel}/mfa/setup`, which lists the methods; the setup pages and `Continue` are the only panel pages they reach.

**Codes.** App codes accept one step either side; `UPDATE ... WHERE last_used_step < step` makes each step usable once. Recovery codes are ten characters from a 32-letter alphabet (`xxxxx-xxxxx`), shown once after setup and after regenerating, and removed on use. Email codes are six digits, sent when the challenge opens (if email is the first method) and on request, at most two a minute. Code checks count against `tungsten.mfa:<user>` at the panel's throttle (5 a minute), across browsers. Review fix (2026-12-04): the profile page asks for the current password to change the email address as well as the password. Each code check, and each login, is counted with `rate.Attempt` before the code or password is checked, and a success clears the count. Before, `rate.Check` ran first and `rate.Hit` only after a failure, so parallel requests could all pass the check.

**Turning off and regenerating** need the password or a code (app or recovery). When the last method goes and MFA is required, the user is sent to setup.

**Registration** (`/{panel}/register`) uses the profile's name, email and password fields and rules, is throttled per IP like the login, signs the user in and, with verification on, sends the link. It is a guest page, so it doesn't collide with tenant registration at `/{panel}/new`.

**Email verification** puts `/{panel}/email/verify` (the notice), `POST /{panel}/email/verification-notification` (six a minute) and `/{panel}/email/verify/{id}/{hash}` (signed, one hour) behind the authenticate, access and MFA gates and in front of everything else. An email change on the profile clears the verified column and sends a new link. `make:tungsten-user` marks users verified.

**Frontend.** Every `auth.*` page but the profile uses the simple layout. New nodes: `field.one-time-code` (shadcn `input-otp`), `mfa.qr-code` (an SVG data URL from `rsc.io/qr`), `mfa.recovery-codes` (copy and download), `mfa.methods`. A `link` node with `method: "post"` posts. The user menu links to the MFA page.

