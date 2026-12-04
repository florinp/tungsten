package tungstentest

import (
	"encoding/json/v2"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mailtest"
	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/wire"
)

// TOTP returns an authenticator app's code for secret at time at.
func TOTP(secret string, at time.Time) string {
	code, err := mfa.Code(secret, at)
	if err != nil {
		panic(err)
	}

	return code
}

// TOTP returns an authenticator app's current code for secret, on the
// client's clock, which Travel moves.
func (p *PanelTester) TOTP(secret string) string {
	return TOTP(secret, p.client.Now())
}

// MFAChallenge visits the two-factor challenge, asking for a code from
// method: "app", "email" or "recovery". Without one, the challenge asks
// for the user's first method.
func (p *PanelTester) MFAChallenge(method ...string) *FormTester {
	p.t.Helper()

	target := p.root + "/mfa/challenge"
	if len(method) > 0 {
		target += "?method=" + url.QueryEscape(method[0])
	}

	return p.form(target)
}

// CompleteMFA answers the challenge with code from method, "app" by
// default, and follows the redirect.
//
//	admin.Login("ada@example.com", "password")
//	admin.CompleteMFA(admin.TOTP(secret)).AssertRedirectedTo("/admin")
func (p *PanelTester) CompleteMFA(code string, method ...string) *FormTester {
	p.t.Helper()

	return p.MFAChallenge(method...).Fill(State{"code": code}).Submit()
}

// MFASetup visits the page that lists the user's two-factor methods.
func (p *PanelTester) MFASetup() *FormTester {
	p.t.Helper()

	return p.form(p.root + "/mfa/setup")
}

// MFAMethods returns the methods the MFA page lists, by ID.
func (p *PanelTester) MFAMethods() map[string]wire.MFAMethod {
	p.t.Helper()

	out := map[string]wire.MFAMethod{}
	for _, n := range p.MFASetup().PageProps().Body {
		if n.Type == "mfa.methods" {
			var props wire.MFAMethodsProps
			decode(p.t, n.Props, &props)
			for _, m := range props.Methods {
				out[m.ID] = m
			}
		}
	}

	return out
}

// AppSetup visits the page that sets up an authenticator app.
func (p *PanelTester) AppSetup() *FormTester {
	p.t.Helper()

	return p.form(p.root + "/mfa/app")
}

// SetUpApp sets up an authenticator app for the signed-in user, as they
// would: it reads the key from the setup page and enters the app's
// current code. It returns the key and the recovery codes shown.
func (p *PanelTester) SetUpApp() (secret string, codes []string) {
	p.t.Helper()

	f := p.AppSetup()
	for _, n := range f.PageProps().Body {
		if n.Type == "mfa.qr-code" {
			var props wire.QRCodeProps
			decode(p.t, n.Props, &props)
			secret = strings.ReplaceAll(props.Secret, " ", "")
		}
	}
	if secret == "" {
		p.t.Fatalf("tungstentest: the app setup page shows no key")
	}
	f = f.Fill(State{"code": p.TOTP(secret)}).Submit().AssertHasNoErrors()

	return secret, RecoveryCodes(p.t, f)
}

// EmailSetup visits the page that turns email codes on. Submit its first
// form to send a code, then fill in the code.
func (p *PanelTester) EmailSetup() *FormTester {
	p.t.Helper()

	return p.form(p.root + "/mfa/email")
}

// DisableMFA visits the page that turns off method, "app" or "email",
// once the password or a code confirms it.
func (p *PanelTester) DisableMFA(method string) *FormTester {
	p.t.Helper()

	return p.form(p.root + "/mfa/disable/" + url.PathEscape(method))
}

// RegenerateRecoveryCodes visits the page that replaces the recovery
// codes, once the password or a code confirms it.
func (p *PanelTester) RegenerateRecoveryCodes() *FormTester {
	p.t.Helper()

	return p.form(p.root + "/mfa/recovery-codes")
}

// RecoveryCodes returns the recovery codes a page shows.
func RecoveryCodes(t testing.TB, f *FormTester) []string {
	t.Helper()

	for _, n := range f.PageProps().Body {
		if n.Type == "mfa.recovery-codes" {
			var props wire.RecoveryCodesProps
			decode(t, n.Props, &props)
			return props.Codes
		}
	}

	return nil
}

func decode(t testing.TB, from, to any) {
	t.Helper()

	encoded, err := json.Marshal(from)
	if err == nil {
		err = json.Unmarshal(encoded, to)
	}
	if err != nil {
		t.Fatalf("tungstentest: props don't decode: %v", err)
	}
}

// Registration visits the panel's register page.
func (p *PanelTester) Registration() *FormTester {
	p.t.Helper()

	return p.form(p.root + "/register")
}

// VerificationNotice visits the page that asks the user to verify their
// email address.
func (p *PanelTester) VerificationNotice() *FormTester {
	p.t.Helper()

	return p.form(p.root + "/email/verify")
}

// ResendVerification asks for a new verification link, as the button on
// the verification page does.
func (p *PanelTester) ResendVerification() *webtest.Response {
	p.t.Helper()

	return p.visit(http.MethodPost, p.root+"/email/verification-notification", []byte("{}"), http.Header{"Referer": {p.root + "/email/verify"}})
}

// Follow visits a link from an email, such as a verification link, and
// follows its redirects.
func (p *PanelTester) Follow(link string) *webtest.Response {
	p.t.Helper()

	u, err := url.Parse(link)
	if err != nil {
		p.t.Fatalf("tungstentest: %q is not a link: %v", link, err)
	}

	return p.visit(http.MethodGet, u.RequestURI(), nil, nil)
}

// VerificationLink returns the link in the last verification email sent
// to email.
func VerificationLink(t testing.TB, sent *mailtest.Fake, email string) string {
	t.Helper()

	var link string
	for _, m := range sent.Sent[panel.VerifyEmailMail]() {
		if m.HasTo(email) {
			link = m.Mailable.URL
		}
	}
	if link == "" {
		t.Fatalf("tungstentest: no verification email was sent to %s", email)
	}

	return link
}

// EmailCode returns the code in the last sign-in code email sent to
// email.
func EmailCode(t testing.TB, sent *mailtest.Fake, email string) string {
	t.Helper()

	var code string
	for _, m := range sent.Sent[mfa.CodeMail]() {
		if m.HasTo(email) {
			code = m.Mailable.Code
		}
	}
	if code == "" {
		t.Fatalf("tungstentest: no sign-in code was sent to %s", email)
	}

	return code
}
