package tungsten_test

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"github.com/florinp/tungsten"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

func clientWith(t *testing.T, panels ...panel.Any) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, testapp.OptionsWith(panels...),
		laraveltest.Env(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        "base64:dHVuZ3N0ZW4tdGVzdC1rZXktMzItYnl0ZXMtbG9uZyE=",
			"DATABASE_URL":   "sqlite::memory:",
			"SESSION_DRIVER": "memory",
			"CACHE_STORE":    "memory",
			"BCRYPT_ROUNDS":  "4",
		}),
		laraveltest.RefreshDatabase,
	)
}

// ownLogin is the test panel with its own login page.
func ownLogin() *panel.Panel[testapp.User] {
	return panel.New[testapp.User]("admin").
		Resources(resource.New[testapp.Post](testapp.PostResource{}))
}

func TestThePanelsOwnLoginPage(t *testing.T) {
	client := clientWith(t, ownLogin())
	client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Email = "ada@example.com" })
	admin := tungstentest.Panel(t, client, "admin")

	client.WithoutRedirects().Get("/admin/posts").AssertRedirect("/admin/login")
	login := admin.LoginPage()
	if kind := login.PageProps().Kind; kind != "auth.login" {
		t.Errorf("the login page's kind is %q", kind)
	}
	admin.Login("ada@example.com", "wrong").AssertErrorMessage("email", "These credentials do not match our records.")
	admin.Login("ada@example.com", "password").AssertHasNoErrors()
	client.Get("/admin/posts").AssertOK()
	// Signed-in users skip the login page.
	client.WithoutRedirects().Get("/admin/login").AssertRedirect("/admin")
}

func TestSignInFormsDontGuardUnsavedChanges(t *testing.T) {
	client := clientWith(t, ownLogin().Profile())
	ada := client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Email = "ada@example.com" })
	admin := tungstentest.Panel(t, client, "admin")

	// Leaving the login page for "Forgot your password?" with an address
	// typed in must not ask first; the profile page is a form worth
	// guarding.
	if !formProps(t, admin.LoginPage().PageProps()).Unguarded {
		t.Errorf("the login form guards unsaved changes")
	}
	if formProps(t, admin.ActingAs(&ada).Profile().PageProps()).Unguarded {
		t.Errorf("the profile form doesn't guard unsaved changes")
	}
}

// formProps returns the props of the page's form.
func formProps(t *testing.T, page wire.Page) wire.FormProps {
	t.Helper()

	for _, n := range page.Body {
		if n.Type == "form" {
			var props wire.FormProps
			raw, err := json.Marshal(n.Props)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(raw, &props); err != nil {
				t.Fatal(err)
			}
			return props
		}
	}
	t.Fatalf("the page has no form")

	return wire.FormProps{}
}

func TestTheBeforeHookDecidesFirst(t *testing.T) {
	p := testapp.Panel().Before(func(_ context.Context, u *testapp.User, _ resource.Ability) (bool, bool) {
		return true, u.Email == "root@example.com"
	})
	client := clientWith(t, p)
	locked := client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "locked" })
	root := client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Email = "root@example.com" })
	other := client.Create(testapp.Users, testapp.Admin)

	edit := fmt.Sprintf("/admin/posts/%d/edit", locked.ID)
	client.NewBrowser().ActingAs(&other).Get(edit).AssertForbidden()
	client.NewBrowser().ActingAs(&root).Get(edit).AssertOK()
}

func TestStrictAuthorizationNeedsACanMethod(t *testing.T) {
	p := panel.New[testapp.User]("admin").StrictAuthorization().
		Resources(resource.New[testapp.Category](testapp.CategoryResource{}))

	err := p.Check()
	if err == nil || !strings.Contains(err.Error(), "categories has no Can method") {
		t.Errorf("Check() = %v", err)
	}
	tp := testapp.Panel()
	if err := tp.Check(); err != nil {
		t.Fatal(err)
	}
	if got := tp.Unauthorized(); len(got) != 3 {
		t.Errorf("the resources without Can are %v, want events, categories and articles", got)
	}
}

func TestPasswordResetNeedsAMailAddressAndAResetRoute(t *testing.T) {
	err := panel.New[testapp.User]("admin").PasswordReset().Check()
	if err == nil || !strings.Contains(err.Error(), "MailAddress") {
		t.Errorf("Check() = %v, want the missing mail.Recipient named", err)
	}

	err = tungsten.CheckResetRoute([]web.Route{{Name: "login"}})
	if err == nil || !strings.Contains(err.Error(), "RegisterGlobalResetRoute()") {
		t.Errorf("CheckResetRoute = %v", err)
	}
	if err := tungsten.CheckResetRoute([]web.Route{{Name: "password.reset"}}); err != nil {
		t.Errorf("with the route, CheckResetRoute = %v", err)
	}
}

func TestErrorsRenderInsideThePanel(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)

	res := admin.Visit("/no-such-page")
	res.AssertStatus(http.StatusNotFound)
	page := res.Prop[wire.Page]("page")
	if page.Kind != "error" || page.Title != "Not found" {
		t.Errorf("the 404 page is %+v", page)
	}
	if res.Prop[wire.Shared]("tungsten").User == nil {
		t.Error("the error page has no shell")
	}
}

func TestTheNavigationHasTheDashboardAndResources(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).
		AssertNavigationGroup("", "Dashboard", "Events", "Categories", "Articles").
		AssertNavigationGroup("Content", "Posts")
}

func TestMFARegistrationAndVerificationCheckTheUserType(t *testing.T) {
	cases := map[string]struct {
		p    *panel.Panel[testapp.User]
		want string
	}{
		"no method":          {panel.New[testapp.User]("admin").MFA(mfa.Required()), "MFA needs a method"},
		"another user type":  {panel.New[testapp.User]("admin").MFA(mfa.App(), mfa.RequiredFor(func(context.Context, *testapp.Post) bool { return true })), "mfa.RequiredFor takes a func of *testapp.Post"},
		"email without mail": {panel.New[testapp.User]("admin").MFA(mfa.Email()), "mfa.Email mails users their codes"},
		"verification":       {panel.New[testapp.User]("admin").EmailVerification(), "EmailVerifiedAt"},
		"verification needs": {panel.New[testapp.User]("admin").EmailVerification(), "auth.MustVerifyEmail"},
	}
	for name, c := range cases {
		if err := c.p.Check(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", name, err, c.want)
		}
	}
	if err := panel.New[testapp.User]("admin").MFA(mfa.App(), mfa.RequiredFor(func(context.Context, *testapp.User) bool { return true })).Registration().Check(); err != nil {
		t.Errorf("a valid panel fails: %v", err)
	}
}
