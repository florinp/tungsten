package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWrongPasswordsAreTurnedAway(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, factories.Admin, func(u *models.User) { u.Email = "admin@example.com" })

	tungstentest.Panel(t, client, "admin").
		Login("admin@example.com", "wrong").
		AssertErrorMessage("email", "These credentials do not match our records.")
	client.Get("/admin/posts").AssertRedirect("/admin/login")
}

func TestLoginsAreThrottled(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, factories.Admin, func(u *models.User) { u.Email = "admin@example.com" })
	admin := tungstentest.Panel(t, client, "admin")

	for range 5 {
		admin.Login("admin@example.com", "wrong")
	}
	form := admin.Login("admin@example.com", "password").AssertHasErrors("email")
	if msg := form.Errors()["email"]; !strings.HasPrefix(msg, "Too many sign-in attempts.") {
		t.Errorf("the sixth attempt says %q", msg)
	}
}

func TestWritersCannotSignInToTheAdminPanel(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "writer@example.com" })

	tungstentest.Panel(t, client, "admin").
		Login("writer@example.com", "password").
		AssertErrorMessage("email", "You can't access this panel.")
	client.WithoutRedirects().Get("/app/posts").AssertRedirect("/login")
}

func TestSigningOut(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, factories.Admin, func(u *models.User) { u.Email = "admin@example.com" })
	admin := tungstentest.Panel(t, client, "admin")
	admin.Login("admin@example.com", "password").AssertHasNoErrors()

	admin.Logout()

	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
}

func TestResettingAForgottenPassword(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	client.Create(factories.User, factories.Admin, func(u *models.User) { u.Email = "admin@example.com" })
	admin := tungstentest.Panel(t, client, "admin")

	admin.PasswordRequest().
		Fill(tungstentest.State{"email": "admin@example.com"}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("If an account uses that email address, we sent it a link to reset the password.")

	var link string
	sent.AssertSent(func(m panel.ResetPasswordMail, email *mail.Email) bool {
		link = m.URL
		return email.HasTo("admin@example.com") && strings.Contains(email.HTML, m.URL)
	})
	if !strings.Contains(link, "/admin/password/reset/") {
		t.Fatalf("the link is %q, want one to the panel's reset page", link)
	}

	admin.PasswordResetLink(link).
		Fill(tungstentest.State{"password": "new-password", "password_confirmation": "new-password"}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Your password was reset. Sign in with your new password.")

	admin.Login("admin@example.com", "password").AssertHasErrors("email")
	admin.Login("admin@example.com", "new-password").AssertHasNoErrors().AssertRedirectedTo("/admin")
}

func TestUnknownAddressesGetTheSameAnswer(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)

	tungstentest.Panel(t, client, "admin").PasswordRequest().
		Fill(tungstentest.State{"email": "nobody@example.com"}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("If an account uses that email address, we sent it a link to reset the password.")
	sent.AssertNothingSent()
}

func TestTheGlobalResetRouteSendsUsersToThePanel(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/password/reset/abc?email=a%40example.com").
		AssertRedirect("/admin/password/reset/abc?email=a%40example.com")
}

func TestEditingTheProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Admin, func(u *models.User) { u.Email = "admin@example.com" })
	admin := tungstentest.Panel(t, client, "admin")
	admin.Login("admin@example.com", "password")

	admin.Profile().
		Fill(tungstentest.State{"name": "Ada", "password": "new-password", "password_confirmation": "new-password", "current_password": "wrong"}).
		Submit().
		AssertErrorMessage("current_password", "The password is incorrect.")

	admin.Profile().
		Fill(tungstentest.State{"name": "Ada", "password": "new-password", "password_confirmation": "new-password", "current_password": "password"}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Profile saved")

	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "name": "Ada"})
	admin.Logout()
	admin.Login("admin@example.com", "new-password").AssertHasNoErrors()
}

func TestChangingTheEmailNeedsTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Admin, func(u *models.User) { u.Email = "admin@example.com" })
	admin := tungstentest.Panel(t, client, "admin")
	admin.Login("admin@example.com", "password")

	// Somebody at an unlocked screen can't take the account over by
	// changing its address.
	admin.Profile().Fill(tungstentest.State{"email": "thief@example.com"}).Submit().
		AssertErrorMessage("current_password", "The password is incorrect.")
	admin.Profile().Fill(tungstentest.State{"email": "thief@example.com", "current_password": "wrong"}).Submit().
		AssertHasErrors("current_password")
	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "email": "admin@example.com"})

	admin.Profile().Fill(tungstentest.State{"email": "ada@example.com", "current_password": "password"}).Submit().AssertHasNoErrors()
	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "email": "ada@example.com"})
	// The name alone needs no password.
	admin.Profile().Fill(tungstentest.State{"name": "Ada"}).Submit().AssertHasNoErrors()
}

func TestTwoPanelsHaveTheirOwnUsersAndThemes(t *testing.T) {
	client := tests.New(t)
	writer := client.Create(factories.User)
	boss := client.Create(factories.User, factories.Admin)
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Live"; p.Status = models.PostPublished })
	client.Create(factories.Post, func(p *models.Post) { p.Title = "Draft"; p.Status = models.PostDraft })

	team := client.Create(factories.Team)
	if err := model.AttachTo(client.Context(), &team, "members", writer.ID); err != nil {
		t.Fatal(err)
	}

	app := tungstentest.Panel(t, client, "app").ActingAs(&writer).Tenant(team.Slug)
	app.List("posts").AssertCount(1)
	app.AssertNavigationMissing("Categories")
	client.NewBrowser().ActingAs(&writer).Get("/admin/posts").AssertForbidden()

	writers := app.Shared().Theme
	admins := tungstentest.Panel(t, client.NewBrowser(), "admin").ActingAs(&boss).Shared().Theme
	if writers.Light["--primary"] == "" || writers.Light["--primary"] == admins.Light["--primary"] {
		t.Errorf("the panels' primary colours are %q and %q, want two different ones", writers.Light["--primary"], admins.Light["--primary"])
	}
	if writers.DarkMode != "light" || admins.DarkMode != "system" || writers.Font == "" {
		t.Errorf("the writers' theme is %+v and the admins' %+v", writers, admins)
	}
}

func TestDarkModeIsSetBeforeThePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Admin)

	res := client.ActingAs(&user).Get("/admin")
	res.AssertOK().
		AssertSee(`name="tungsten-dark-mode" content="system"`).
		AssertSee(`localStorage.getItem('tungsten.appearance')`)
}

func TestNavigationGroupsAndItems(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Admin)
	client.Create(factories.Post, func(p *models.Post) { p.Status = models.PostDraft })

	admin := tungstentest.Panel(t, client, "admin").ActingAs(&user)
	admin.AssertNavigationGroup("Content", "Posts", "Categories", "Announcements", "Tags", "Authors").
		AssertNavigationGroup("", "Dashboard", "Admin panel")
	shared := admin.Shared()
	if g := shared.Navigation[2]; g.Label != "Examples" || !g.Collapsible {
		t.Errorf("the third group is %+v, want the collapsible Examples group", g)
	}
	if len(shared.UserMenu) != 1 || !shared.UserMenu[0].NewTab || shared.Auth.Profile != "/admin/profile" {
		t.Errorf("the user menu is %+v and the auth links %+v", shared.UserMenu, shared.Auth)
	}

	if shared.Badges != nil {
		t.Errorf("the badges came with the page: %v", shared.Badges)
	}
	if got := admin.Badges(); got["resource.posts"].Text != "1" || got["resource.posts"].Color != "warning" {
		t.Errorf("the badges are %v, want 1 draft", got)
	}
}
