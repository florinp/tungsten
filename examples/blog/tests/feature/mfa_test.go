package feature_test

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// adminWith creates an admin with email, who signs in with "password".
func adminWith(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()

	return client.Create(factories.User, factories.Admin, func(u *models.User) { u.Email = email })
}

// withApp gives u an authenticator app with secret, as if they had set
// it up earlier, and returns secret.
func withApp(t *testing.T, client *laraveltest.Client, u models.User) string {
	t.Helper()

	secret := mfa.NewSecret()
	if err := mfa.EnableApp(client.Context(), strconv.FormatInt(u.ID, 10), secret, 0, nil); err != nil {
		t.Fatal(err)
	}

	return secret
}

func TestSigningInWithRequiredMFAForcesSetup(t *testing.T) {
	client := tests.New(t)
	adminWith(t, client, "mfa@example.com")
	panel := tungstentest.Panel(t, client, "admin")

	setup := panel.Login("mfa@example.com", "password").AssertHasNoErrors().AssertRedirectedTo("/admin/mfa/setup")
	if kind := setup.PageProps().Kind; kind != "auth.mfa-setup" {
		t.Fatalf("after signing in, the page is %q", kind)
	}
	// Every panel page and endpoint waits for the setup.
	client.WithoutRedirects().Get("/admin/posts").AssertRedirect("/admin/mfa/setup")
	client.WithHeader("Accept", "application/json").PostJSON("/admin/-/eval", map[string]any{}).AssertStatus(http.StatusForbidden)

	secret, codes := panel.SetUpApp()
	if len(codes) != 8 {
		t.Fatalf("setup showed %d recovery codes, want 8", len(codes))
	}
	client.Get("/admin/posts").AssertOK()
	if m := panel.MFAMethods(); !m["app"].Enabled || m["recovery"].Description != "8 codes left" {
		t.Errorf("the MFA page lists %+v", m)
	}

	// The next sign-in asks for a code. The setup's code was used, so
	// wait for the next one.
	panel.Logout()
	client.Travel(mfa.Period)
	panel.Login("mfa@example.com", "password").AssertRedirectedTo("/admin/mfa/challenge")
	client.WithoutRedirects().Get("/admin/posts").AssertRedirect("/admin/mfa/challenge")
	panel.CompleteMFA(panel.TOTP(secret)).AssertHasNoErrors().AssertRedirectedTo("/admin/posts")
	client.Get("/admin/posts").AssertOK()
}

func TestRecoveryCodesAreSingleUse(t *testing.T) {
	client := tests.New(t)
	adminWith(t, client, "ada@example.com")
	panel := tungstentest.Panel(t, client, "admin")
	panel.Login("ada@example.com", "password").AssertHasNoErrors().AssertRedirectedTo("/admin")
	_, codes := panel.SetUpApp()

	panel.Logout()
	panel.Login("ada@example.com", "password")
	panel.CompleteMFA(codes[0], "recovery").AssertHasNoErrors().AssertRedirectedTo("/admin")
	if left := panel.MFAMethods()["recovery"].Description; left != "7 codes left" {
		t.Errorf("after one recovery code, the MFA page says %q", left)
	}

	panel.Logout()
	panel.Login("ada@example.com", "password")
	panel.CompleteMFA(codes[0], "recovery").AssertErrorMessage("code", "The code is invalid.")
	panel.CompleteMFA(strings.ToUpper(codes[1]), "recovery").AssertHasNoErrors()
}

func TestMFASecretsAreEncryptedAndRecoveryCodesHashed(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	panel := tungstentest.Panel(t, client, "admin").ActingAs(&user)
	secret, codes := panel.SetUpApp()

	var row struct {
		AppSecret     string
		RecoveryCodes string
	}
	if err := db.Table(mfa.Table).WhereEq("user_key", strconv.FormatInt(user.ID, 10)).FirstInto(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(row.AppSecret, secret) {
		t.Error("the secret is stored as typed")
	}
	if plain, err := crypt.DecryptString(client.Context(), row.AppSecret); err != nil || plain != secret {
		t.Errorf("the stored secret decrypts to %q (%v)", plain, err)
	}
	hashes, err := crypt.Decrypt[[]string](client.Context(), row.RecoveryCodes)
	if err != nil || len(hashes) != len(codes) {
		t.Fatalf("the recovery codes decrypt to %d hashes (%v)", len(hashes), err)
	}
	for _, c := range codes {
		if strings.Contains(row.RecoveryCodes, c) || strings.Contains(strings.Join(hashes, " "), c) {
			t.Errorf("the recovery code %s is stored as typed", c)
		}
	}
}

func TestAppCodesAllowOneStepOfDriftAndWorkOnce(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	secret := withApp(t, client, user)
	panel := tungstentest.Panel(t, client, "admin")
	now := client.Now()

	panel.Login("ada@example.com", "password").AssertRedirectedTo("/admin/mfa/challenge")
	panel.CompleteMFA(tungstentest.TOTP(secret, now.Add(-2*mfa.Period))).AssertErrorMessage("code", "The code is invalid.")
	previous := tungstentest.TOTP(secret, now.Add(-mfa.Period))
	panel.CompleteMFA(previous).AssertHasNoErrors()

	// The same code, or an older one, doesn't sign in again.
	panel.Logout()
	panel.Login("ada@example.com", "password")
	panel.CompleteMFA(previous).AssertErrorMessage("code", "The code is invalid.")
	panel.CompleteMFA(tungstentest.TOTP(secret, now.Add(mfa.Period))).AssertHasNoErrors()
}

func TestTheChallengeIsThrottled(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	secret := withApp(t, client, user)
	panel := tungstentest.Panel(t, client, "admin")
	panel.Login("ada@example.com", "password")

	for range 5 {
		panel.CompleteMFA("000000")
	}
	form := panel.CompleteMFA(panel.TOTP(secret)).AssertHasErrors("code")
	if msg := form.Errors()["code"]; !strings.HasPrefix(msg, "Too many attempts.") {
		t.Errorf("the sixth code says %q", msg)
	}
	// From another browser too: attempts count per user.
	other := tungstentest.Panel(t, client.NewBrowser(), "admin")
	other.Login("ada@example.com", "password")
	other.CompleteMFA(panel.TOTP(secret)).AssertHasErrors("code")
}

func TestASignInAwaitingItsCodeReachesNoPanelPage(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	withApp(t, client, user)
	panel := tungstentest.Panel(t, client, "admin")
	panel.Login("ada@example.com", "password").AssertRedirectedTo("/admin/mfa/challenge")

	browser := client.WithoutRedirects()
	for _, path := range []string{"/admin", "/admin/posts", "/admin/profile", "/admin/mfa/setup", "/admin/mfa/app"} {
		browser.Get(path).AssertRedirect("/admin/mfa/challenge")
	}
	json := client.WithHeader("Accept", "application/json")
	json.PostJSON("/admin/-/eval", map[string]any{}).AssertStatus(http.StatusUnauthorized)
	json.PostJSON("/admin/-/actions/mount", map[string]any{}).AssertStatus(http.StatusUnauthorized)
	// The user isn't signed in anywhere else either.
	browser.Get("/app").AssertRedirect("/login")

	// The second step expires.
	client.Travel(6 * time.Minute)
	browser.Get("/admin/mfa/challenge").AssertRedirect("/admin/login")
}

func TestSignedInUsersGiveTheirCodeInEveryPanel(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	secret := withApp(t, client, user)
	// Signed in without a code, as through the app's own login page.
	panel := tungstentest.Panel(t, client, "admin").ActingAs(&user)

	panel.Client().WithoutRedirects().Get("/admin/posts").AssertRedirect("/admin/mfa/challenge")
	panel.Client().WithHeader("Accept", "application/json").PostJSON("/admin/-/eval", map[string]any{}).AssertStatus(http.StatusForbidden)
	panel.CompleteMFA(panel.TOTP(secret)).AssertHasNoErrors().AssertRedirectedTo("/admin/posts")
	panel.Client().Get("/admin/posts").AssertOK()
}

func TestTurningOffMFANeedsThePasswordOrACode(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	panel := tungstentest.Panel(t, client, "admin").ActingAs(&user)
	secret, _ := panel.SetUpApp()

	panel.DisableMFA("app").Submit().AssertErrorMessage("password", "Enter your password or a code.")
	panel.DisableMFA("app").Fill(tungstentest.State{"password": "wrong"}).Submit().AssertErrorMessage("password", "The password or code is incorrect.")
	panel.DisableMFA("app").Fill(tungstentest.State{"code": "000000"}).Submit().AssertErrorMessage("password", "The password or code is incorrect.")
	panel.DisableMFA("app").Fill(tungstentest.State{"password": "password"}).Submit().AssertHasNoErrors().AssertNotified("Two-factor method turned off.")
	if panel.MFAMethods()["app"].Enabled {
		t.Fatal("the app is still on")
	}

	secret, _ = panel.SetUpApp()
	client.Travel(mfa.Period)
	panel.DisableMFA("app").Fill(tungstentest.State{"code": panel.TOTP(secret)}).Submit().AssertHasNoErrors()
	if panel.MFAMethods()["app"].Enabled {
		t.Fatal("a code didn't turn the app off")
	}
}

func TestNewRecoveryCodesReplaceTheOldOnes(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	panel := tungstentest.Panel(t, client, "admin").ActingAs(&user)
	_, old := panel.SetUpApp()

	fresh := tungstentest.RecoveryCodes(t, panel.RegenerateRecoveryCodes().Fill(tungstentest.State{"code": old[0]}).Submit().AssertHasNoErrors())
	if len(fresh) != 8 || fresh[0] == old[0] {
		t.Fatalf("new codes %v", fresh)
	}
	other := tungstentest.Panel(t, client.NewBrowser(), "admin")
	other.Login("ada@example.com", "password")
	other.CompleteMFA(old[1], "recovery").AssertErrorMessage("code", "The code is invalid.")
	other.CompleteMFA(fresh[1], "recovery").AssertHasNoErrors()
}

func TestEmailCodesExpireAndWorkOnce(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	user := adminWith(t, client, "ada@example.com")
	panel := tungstentest.Panel(t, client, "admin")
	panel.Login("ada@example.com", "password").AssertHasNoErrors()

	// Turning email codes on checks a code reaches the user.
	panel.EmailSetup().Submit().AssertNotified("We sent you a code.").
		Fill(tungstentest.State{"code": "000000"}).Submit().AssertErrorMessage("code", "The code is invalid.").
		Fill(tungstentest.State{"code": tungstentest.EmailCode(t, sent, "ada@example.com")}).Submit().AssertHasNoErrors()
	if !panel.MFAMethods()["email"].Enabled {
		t.Fatal("email codes are off")
	}

	// Signing in sends a code, which works once.
	panel.Logout()
	client.Travel(time.Minute)
	panel.Login("ada@example.com", "password").AssertRedirectedTo("/admin/mfa/challenge")
	code := tungstentest.EmailCode(t, sent, "ada@example.com")
	panel.CompleteMFA(code).AssertHasNoErrors()

	other := tungstentest.Panel(t, client.NewBrowser(), "admin").ActingAs(&user)
	other.CompleteMFA(code, "email").AssertErrorMessage("code", "The code is invalid.")

	// A code expires after ten minutes.
	client.Travel(time.Minute)
	other.Client().Post("/admin/mfa/challenge/email", nil)
	code = tungstentest.EmailCode(t, sent, "ada@example.com")
	client.Travel(11 * time.Minute)
	other.CompleteMFA(code, "email").AssertErrorMessage("code", "The code is invalid.")
}

func TestTheChallengeThrottleHoldsAgainstConcurrentCodes(t *testing.T) {
	client := tests.New(t)
	user := adminWith(t, client, "ada@example.com")
	withApp(t, client, user)

	// Twelve browsers wait for their code, then all send a wrong one at
	// once. Each attempt counts before its code is checked, so no more
	// than the limit of five are checked at all.
	const n = 12
	forms := make([]*tungstentest.FormTester, n)
	for i := range forms {
		panel := tungstentest.Panel(t, client.NewBrowser(), "admin")
		panel.Login("ada@example.com", "password")
		forms[i] = panel.MFAChallenge().Fill(tungstentest.State{"code": "000000"})
	}
	var wg sync.WaitGroup
	for _, f := range forms {
		wg.Go(func() { f.Submit() })
	}
	wg.Wait()

	checked := 0
	for _, f := range forms {
		if msg := f.Errors()["code"]; !strings.HasPrefix(msg, "Too many attempts.") {
			checked++
		}
	}
	if checked > 5 {
		t.Errorf("%d of %d concurrent codes were checked, want at most 5", checked, n)
	}
}
