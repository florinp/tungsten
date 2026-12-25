# Authentication

A panel signs users in with the app's own Laravel for Go authentication. The user type is the panel's type parameter, `panel.New[models.User]`. It implements `auth.Authenticatable`, as Laravel for Go needs, with value receivers:

```go
func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string   { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}
```

The panel keys the signed-in user by `AuthIdentifier()`: their two-factor setup, notifications, queued action runs and signed page references. Return the primary key as text.

The app must sign that type in:

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
	m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
},
```

## The login page

Each panel has its own login page at `/{panel}/login`. Guests who open a panel page are sent there, and back to the page they wanted after signing in. Failed logins are throttled per identifier and IP address (an IPv6 /64 network counts as one): 5 a minute by default, changed with `LoginThrottle(n)`.

To sign in by username instead of email, set both sides:

```go
m.Web.Append(auth.Session[models.User]{Username: "username"})

panel.New[models.User]("admin").LoginIdentifier("username")
```

To use the app's own login page, name its route. The blog's writers' panel does this:

```go
panel.New[models.User]("app").UseAppLogin("login")
```

The shell's user menu signs out through `POST /{panel}/logout`.

To send guests on your own routes to a panel's login page instead of the route named `login`, put the panel's middleware on them. Pass the panel value you gave `tungsten.New`:

```go
route.Middleware(panel.Authenticate[models.User]{Panel: adminPanel}).
	Get("/reports", reports.Index)
```

`panel.Authenticate` only checks that someone is signed in, and saves the URL so the login returns to it. It doesn't run the panel's `Access` gate.

## Who may open a panel

`Access` is the gate every panel request passes after sign-in. Return an error to refuse:

```go
panel.New[models.User]("admin").
	Access(func(_ context.Context, u *models.User) error {
		if !u.IsAdmin {
			return auth.Deny("Only admins may use the admin panel.")
		}
		return nil
	})
```

A refused user is signed out again at login with "You can't access this panel.". Inside the panel the gate answers 403, or, with `LogoutOnDenied()`, signs the user out and shows the denial on the login page.

Laravel for Go has one user type per app. Give it a role column, such as the blog's `is_admin`, and check it in each panel's `Access`. A panel without `Access` lets every signed-in user in.

## Password reset

```go
panel.New[models.User]("admin").PasswordReset()
```

This adds "Forgot your password?" to the login page. The user asks for a link by email and picks a new password; a reset does not sign them in. `*models.User` must implement `mail.Recipient`, which is checked at startup.

Laravel for Go builds every reset link from the app's route named `password.reset`. Register one, or call `RegisterGlobalResetRoute()`, which adds `/password/reset/{token}` and sends users on to the panel's reset page. Only one panel may call it. The app fails at startup when a panel sends reset links and no `password.reset` route exists.

## Profile

```go
panel.New[models.User]("admin").Profile()
```

`Profile()` adds a page at `/{panel}/profile` where users change their name, email and password. Changing the email or the password needs the current password. The user type needs `name` and `email` fields. The shell shows the user's name and email from the same fields; `UserDisplay(fn)` changes that:

```go
panel.New[models.User]("admin").UserDisplay(func(u *models.User) panel.UserInfo {
	return panel.UserInfo{Name: u.Name, Email: u.Email, AvatarURL: fmt.Sprintf("/avatars/%d.png", u.ID)}
})
```

## Abilities

Inside a panel, each resource decides what a user may do with its `Can` method, asked for the abilities `ViewAny`, `View`, `Create`, `Update`, `Delete` and `DeleteAny`, and, for relation managers, `Attach`, `Detach`, `Associate` and `Dissociate`. A resource without `Can` allows everything; `StrictAuthorization()` makes that a startup error. `Before` runs ahead of every `Can`. See [Resources](./resources.md#authorization).

Custom pages have their own check, `Can(fn)` ([Custom pages](./custom-pages.md#authorization)). Actions add `Authorize` and `VisibleUsing` ([Actions](./actions.md#visibility-and-authorization)). Widgets add `CanView`.

Read the signed-in user anywhere with a request context:

```go
u := auth.User[models.User](ctx)
```

## Registration

`Registration()` adds a sign-up page at `/{panel}/register` and a link to it from the login page. It asks for a name, email address and password, with the profile page's rules, and is throttled per IP address like the login. The new user is signed in. In a panel with tenancy, the user then registers a team at `/{panel}/new`.

## Email verification

`EmailVerification()` keeps users whose address isn't verified out of the panel. They see a page that says where the link went and sends a new one (six a minute). The link is signed and works for an hour. Registration sends it, and so does changing the address on the profile page, which marks it unverified again. Requests that expect JSON get 403.

The user type implements `auth.MustVerifyEmail`, which the panel and `auth.RequireVerifiedEmail` ask whether the address is verified, and has a `MailAddress() mail.Address` method:

```go
func (u User) HasVerifiedEmail() bool       { return u.EmailVerifiedAt != nil }
func (u User) EmailForVerification() string { return u.Email }
```

It also needs an `EmailVerifiedAt *time.Time` (or `EmailVerified bool`) field: the panel sets it when the link is opened and clears it when the address changes. `make:tungsten-user` creates verified users. The panel checks all of this at startup.

## Expired pages

Laravel for Go answers a form posted with a CSRF token the session no longer has, such as one left open after the session ended, with `403` and `middleware.ErrCSRFTokenMismatch`. In a panel, an Inertia visit that fails this way goes back to the page it came from, which loads a fresh token, with a "The page expired" notification. An action modal that fails to open this way says the same. Other requests that expect JSON get the framework's `403` with its `X-CSRF-Error: token-mismatch` header. The app's own `Errors.Render` runs before the panel's and can handle the error itself.

## Two-factor authentication

```go
panel.New[models.User]("admin").
	MFA(mfa.App(mfa.Issuer("Blog Admin")), mfa.Email(), mfa.Required())
```

| Option | Effect |
|---|---|
| `mfa.App(...)` | Codes from an authenticator app. `Issuer(name)` names the account in the app; `RecoveryCodes(n)` sets how many single-use recovery codes the user gets (8; 0 for none); `Window(steps)` how many 30-second steps either side are accepted (1). |
| `mfa.Email(...)` | Six-digit codes mailed at sign-in. `Lifetime(d)` (10 minutes). The user type needs `MailAddress()`. |
| `mfa.Required()` | Every user must set up a method before using the panel. |
| `mfa.RequiredFor(fn)` | Only the users `fn` picks must, such as admins. |

Users manage their methods at `/{panel}/mfa/setup`, linked from the user menu. Setting up an app shows a QR code and the key, asks for a code to check it, then shows the recovery codes once, with buttons to copy and download them. Turning a method off, or making new recovery codes, needs the password or a code.

After a right password, a user with a method sees the challenge. They are not signed in until the code is right: every panel URL redirects to the challenge, and the sign-in expires after five minutes. Wrong codes are throttled per user (the panel's login throttle). A code from the app works once; so does each email code and recovery code.

A user who signed in somewhere else, such as the app's own login page or another panel, gives a code when they first open the panel.

State lives in the `tungsten_mfa` table, which `tungsten.Register` migrates when a panel has MFA; the user model doesn't change. The app's secret is encrypted with the app key, and recovery codes are stored as keyed hashes, so changing `APP_KEY` makes them unreadable.
