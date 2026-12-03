# Authentication

A panel signs users in with the app's own Laravel for Go authentication. The user type is the panel's type parameter, `panel.New[models.User]`, and the app must sign that type in:

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Web.Append(auth.Session[models.User]{})
	m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
},
```

## The login page

Each panel has its own login page at `/{panel}/login`. Guests who open a panel page are sent there, and back to the page they wanted after signing in. Failed logins are throttled per identifier and IP address: 5 a minute by default, changed with `LoginThrottle(n)`.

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

`Profile()` adds a page at `/{panel}/profile` where users change their name, email and password. The user type needs `name` and `email` fields. The shell shows the user's name and email from the same fields; `UserDisplay(fn)` changes that:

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

## Not built yet

Multi-factor authentication, registration and email verification are planned after 1.0.
