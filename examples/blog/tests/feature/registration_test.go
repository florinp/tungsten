package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func register(app *tungstentest.PanelTester, name, email, password string) *tungstentest.FormTester {
	return app.Registration().
		Fill(tungstentest.State{"name": name, "email": email, "password": password, "password_confirmation": password}).
		Submit()
}

func TestVisitorsRegisterAndVerifyTheirAddress(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	app := tungstentest.Panel(t, client, "app")

	page := register(app, "Ada", "ada@example.com", "a-long-password").AssertHasNoErrors().AssertRedirectedTo("/app/email/verify")
	if kind := page.PageProps().Kind; kind != "auth.email-verification" {
		t.Fatalf("after registering, the page is %q", kind)
	}
	user, err := model.Query[models.User]().Where("email", "=", "ada@example.com").First(client.Context())
	if err != nil || user.Name != "Ada" || user.EmailVerifiedAt != nil || user.IsAdmin {
		t.Fatalf("the new user is %+v (%v)", user, err)
	}

	// Until they open the link, the panel shows only the notice.
	client.WithoutRedirects().Get("/app").AssertRedirect("/app/email/verify")
	client.WithoutRedirects().Get("/app/new").AssertRedirect("/app/email/verify")

	link := tungstentest.VerificationLink(t, sent, "ada@example.com")
	if !strings.Contains(link, "/app/email/verify/") {
		t.Fatalf("the link is %q", link)
	}
	res := app.Follow(link)
	res.AssertOK()
	// With no team yet, the writer lands on the page that creates one.
	if got := res.Redirects[len(res.Redirects)-1].Header.Get("Location"); !strings.HasSuffix(got, "/app/new") {
		t.Errorf("after verifying, the writer went to %q", got)
	}
	user, _ = model.Find[models.User](client.Context(), user.ID)
	if user.EmailVerifiedAt == nil {
		t.Error("the address is not verified")
	}
}

func TestRegistrationValidatesLikeTheProfile(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "taken@example.com" })
	app := tungstentest.Panel(t, client, "app")

	app.Registration().Submit().AssertHasErrors("name", "email", "password")
	app.Registration().Fill(tungstentest.State{"name": strings.Repeat("a", 256), "email": "not-an-email", "password": "short", "password_confirmation": "short"}).
		Submit().AssertHasErrors("name", "email", "password")
	app.Registration().Fill(tungstentest.State{"name": "Ada", "email": "ada@example.com", "password": "a-long-password", "password_confirmation": "another-password"}).
		Submit().AssertHasErrors("password")
	register(app, "Ada", "taken@example.com", "a-long-password").AssertErrorMessage("email", "The email address is already in use.")
	client.AssertDatabaseCount("users", 1)
}

func TestRegistrationIsThrottled(t *testing.T) {
	client := tests.New(t)
	app := tungstentest.Panel(t, client, "app")

	for range 5 {
		app.Registration().Submit()
	}
	form := register(app, "Ada", "ada@example.com", "a-long-password").AssertHasErrors("email")
	if msg := form.Errors()["email"]; !strings.HasPrefix(msg, "Too many attempts.") {
		t.Errorf("the sixth attempt says %q", msg)
	}
	client.AssertDatabaseCount("users", 0)
}

func TestSignedInUsersSkipTheRegisterPage(t *testing.T) {
	client := tests.New(t)
	writer := client.Create(factories.User)

	client.ActingAs(&writer).WithoutRedirects().Get("/app/register").AssertRedirect("/app")
}

func TestUnverifiedUsersCannotReachThePanel(t *testing.T) {
	client := tests.New(t)
	acme := client.Create(factories.Team, func(t *models.Team) { t.Slug = "acme" })
	writer := writerIn(t, client, &acme)
	client.Create(factories.User) // someone else
	if err := model.Update(client.Context(), &writer, map[string]any{"email_verified_at": nil}); err != nil {
		t.Fatal(err)
	}
	browser := client.ActingAs(&writer).WithoutRedirects()

	for _, path := range []string{"/app", "/app/new", "/app/acme", "/app/acme/pitches", "/app/acme/profile"} {
		browser.Get(path).AssertRedirect("/app/email/verify")
	}
	client.ActingAs(&writer).WithHeader("Accept", "application/json").PostJSON("/app/acme/-/eval", map[string]any{}).AssertStatus(http.StatusForbidden)
	if kind := tungstentest.Panel(t, client, "app").ActingAs(&writer).VerificationNotice().PageProps().Kind; kind != "auth.email-verification" {
		t.Errorf("the notice's kind is %q", kind)
	}
}

func TestVerificationLinksAreSignedAndExpire(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	acme := client.Create(factories.Team, func(t *models.Team) { t.Slug = "acme" })
	writer := writerIn(t, client, &acme)
	other := client.Create(factories.User)
	for _, u := range []*models.User{&writer, &other} {
		if err := model.Update(client.Context(), u, map[string]any{"email_verified_at": nil}); err != nil {
			t.Fatal(err)
		}
	}
	app := tungstentest.Panel(t, client, "app").ActingAs(&writer)
	app.ResendVerification().AssertOK()
	link := tungstentest.VerificationLink(t, sent, writer.Email)

	// A changed signature, or a link for someone else, is refused.
	u, _ := url.Parse(link)
	q := u.Query()
	q.Set("signature", strings.Repeat("0", len(q.Get("signature"))))
	u.RawQuery = q.Encode()
	app.Follow(u.String()).AssertStatus(http.StatusForbidden)
	tungstentest.Panel(t, client, "app").ActingAs(&other).Follow(link).AssertStatus(http.StatusForbidden)

	// After an hour the link has expired.
	client.Travel(61 * time.Minute)
	res := app.Follow(link)
	res.AssertStatus(http.StatusForbidden)
	res.AssertSee("This verification link has expired.")
	client.WithoutRedirects().ActingAs(&writer).Get("/app/acme").AssertRedirect("/app/email/verify")

	app.ResendVerification().AssertOK()
	app.Follow(tungstentest.VerificationLink(t, sent, writer.Email)).AssertOK()
	client.ActingAs(&writer).Get("/app/acme").AssertOK()
}

func TestNewLinksAreThrottled(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	writer := client.Create(factories.User)
	if err := model.Update(client.Context(), &writer, map[string]any{"email_verified_at": nil}); err != nil {
		t.Fatal(err)
	}
	app := tungstentest.Panel(t, client, "app").ActingAs(&writer)

	for range 7 {
		app.ResendVerification()
	}
	if n := len(sent.Sent[panel.VerifyEmailMail]()); n != 6 {
		t.Errorf("seven requests sent %d links, want 6", n)
	}
}

func TestANewAddressNeedsVerifyingAgain(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	acme := client.Create(factories.Team, func(t *models.Team) { t.Slug = "acme" })
	writer := writerIn(t, client, &acme)
	app := tungstentest.Panel(t, client, "app").ActingAs(&writer).Tenant("acme")

	app.Profile().Fill(tungstentest.State{"email": "new@example.com", "current_password": "password"}).Submit().AssertHasNoErrors()

	user, _ := model.Find[models.User](client.Context(), writer.ID)
	if user.Email != "new@example.com" || user.EmailVerifiedAt != nil {
		t.Fatalf("after the change the user is %+v", user)
	}
	tungstentest.VerificationLink(t, sent, "new@example.com")
	client.ActingAs(&user).WithoutRedirects().Get("/app/acme").AssertRedirect("/app/email/verify")
}

func TestUsersMadeOnTheCommandLineAreVerified(t *testing.T) {
	client := tests.New(t)

	client.Command("make:tungsten-user --name Bo --email bo@example.com --password long-enough --panel app").AssertSuccessful()

	user, err := model.Query[models.User]().Where("email", "=", "bo@example.com").First(client.Context())
	if err != nil || user.EmailVerifiedAt == nil {
		t.Errorf("the user is %+v (%v), want a verified address", user, err)
	}
}
