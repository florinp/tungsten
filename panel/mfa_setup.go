package panel

import (
	"cmp"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// mfaPage lists the user's methods, with links to set each up or turn it
// off. A user who must set one up sees it after signing in.
func (p *Panel[U]) mfaPage(r *web.Request) *web.Response {
	u := auth.User[U](r)
	key := keyOf(u)
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	var methods []wire.MFAMethod
	if p.mfa.App != nil {
		m := wire.MFAMethod{ID: "app", Label: lang.T(r, "auth.mfa.app.label"), Description: lang.T(r, "auth.mfa.app.description"), Enabled: st.App}
		if st.App {
			m.Actions = []wire.LinkProps{{Label: lang.T(r, "auth.mfa.turn-off"), URL: p.path + "/mfa/disable/app"}}
		} else {
			m.Actions = []wire.LinkProps{{Label: lang.T(r, "auth.mfa.set-up"), URL: p.path + "/mfa/app"}}
		}
		methods = append(methods, m)
		if st.App && p.mfa.App.RecoveryCodes > 0 {
			methods = append(methods, wire.MFAMethod{
				ID: "recovery", Label: lang.T(r, "auth.mfa.recovery.label"), Description: lang.Choice(r, "auth.mfa.recovery.left", len(st.Codes)), Enabled: len(st.Codes) > 0,
				Actions: []wire.LinkProps{{Label: lang.T(r, "auth.mfa.recovery.regenerate"), URL: p.path + "/mfa/recovery-codes"}},
			})
		}
	}
	if p.mfa.Email != nil {
		m := wire.MFAMethod{ID: "email", Label: lang.T(r, "auth.mfa.email.label"), Description: lang.T(r, "auth.mfa.email.description"), Enabled: st.Email}
		if st.Email {
			m.Actions = []wire.LinkProps{{Label: lang.T(r, "auth.mfa.turn-off"), URL: p.path + "/mfa/disable/email"}}
		} else {
			m.Actions = []wire.LinkProps{{Label: lang.T(r, "auth.mfa.turn-on"), URL: p.path + "/mfa/email"}}
		}
		methods = append(methods, m)
	}

	title, subheading := lang.Key("auth.mfa.setup.title"), lang.Key("auth.mfa.setup.description")
	link := wire.LinkProps{Label: lang.T(r, "auth.mfa.back", lang.Args{"brand": p.brand}), URL: p.path}
	if !st.Enabled() && p.mfa.Requires(r, u) {
		title, subheading = lang.Key("auth.mfa.setup.required-title"), lang.Key("auth.mfa.setup.required", lang.Args{"brand": p.brand})
		link = wire.LinkProps{Label: lang.T(r, "auth.logout"), URL: p.path + "/logout", Method: "post"}
	}
	body := []wire.Node{
		{ID: "mfa.methods", Type: "mfa.methods", Props: wire.MFAMethodsProps{Methods: methods}},
		{ID: "link.0", Type: "link", Props: link},
	}

	return p.simplePage(r, "auth.mfa-setup", title, subheading, body, nil)
}

// mfaContinue sends the user on after setting up a method: to the page
// they asked for before, or back to the MFA page.
func (p *Panel[U]) mfaContinue(*web.Request) *web.Response {
	return auth.RedirectIntended(p.path + "/mfa/setup")
}

func codeForm() *schema.Schema {
	return schema.New("form").Components(
		form.OneTimeCode("code").Required().Autofocus().Label(lang.Key("auth.mfa.fields.code")),
	)
}

// setupSecret returns the secret of the app being set up, keeping a new
// one, encrypted, in the session until the user confirms it.
func (p *Panel[U]) setupSecret(r *web.Request, create bool) (string, error) {
	if stored := sessionText(r, mfaSetupKey); stored != "" {
		if secret, err := crypt.DecryptString(r, stored); err == nil {
			return secret, nil
		}
	}
	if !create {
		return "", nil
	}
	secret := mfa.NewSecret()
	encrypted, err := crypt.EncryptString(r, secret)
	if err != nil {
		return "", err
	}
	r.Session().Put(mfaSetupKey, encrypted)

	return secret, nil
}

// appSetupPage shows the QR code of a new secret and asks for a code from
// the app, to check it was added.
func (p *Panel[U]) appSetupPage(r *web.Request) *web.Response {
	u := auth.User[U](r)
	st, err := mfa.Load(r, keyOf(u))
	if err != nil {
		return web.Fail(err)
	}
	if st.App {
		return web.Redirect(p.path + "/mfa/setup")
	}
	secret, err := p.setupSecret(r, true)
	if err != nil {
		return web.Fail(err)
	}
	account := ""
	if info := p.shellUser(u); info != nil {
		account = info.Email
	}
	image, err := mfa.QRCode(mfa.URI(cmp.Or(p.mfa.App.Issuer, p.brand), account, secret))
	if err != nil {
		return web.Fail(err)
	}
	formNode, err := p.formNode(r, codeForm(), p.path+"/mfa/app", "post", lang.Key("auth.mfa.app.submit"), map[string]any{"code": ""})
	if err != nil {
		return web.Fail(err)
	}
	body := []wire.Node{
		{ID: "mfa.qr-code", Type: "mfa.qr-code", Props: wire.QRCodeProps{Image: image, Secret: mfa.Grouped(secret), Label: lang.T(r, "auth.mfa.app.qr-label")}},
		formNode,
		{ID: "link.0", Type: "link", Props: wire.LinkProps{Label: lang.T(r, "auth.mfa.cancel"), URL: p.path + "/mfa/setup"}},
	}

	return p.simplePage(r, "auth.mfa-app", lang.Key("auth.mfa.app.title"), lang.Key("auth.mfa.app.instructions"), body, map[string]any{"code": ""})
}

// confirmApp handles POST /{panel}/mfa/app: a right code from the app
// turns it on, and the new recovery codes show once.
func (p *Panel[U]) confirmApp(r *web.Request) *web.Response {
	state, err := r.Bind[schema.State]()
	if err != nil {
		return web.Fail(err)
	}
	key := keyOf(auth.User[U](r))
	secret, err := p.setupSecret(r, false)
	if err != nil {
		return web.Fail(err)
	}
	if secret == "" {
		return web.Redirect(p.path + "/mfa/app")
	}
	if res := check(r, codeForm(), state); res != nil {
		return res
	}
	if res := p.limitCodes(r, key, "code"); res != nil {
		return res
	}
	step, ok := mfa.Verify(secret, state.String("code"), date.Now(r), p.mfa.App.Window, 0)
	if !ok {
		return p.failed(r, "code", "auth.mfa.invalid")
	}
	p.cleared(r, key)
	codes := mfa.NewRecoveryCodes(p.mfa.App.RecoveryCodes)
	if err := mfa.EnableApp(r, key, secret, step, mfa.HashAll(p.mfaKey(), codes)); err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(mfaSetupKey)
	r.Session().Put(mfaPassedKey, key)
	if len(codes) == 0 {
		notify.Flash(r, notify.Success(lang.Key("auth.mfa.app.enabled")))
		return p.mfaContinue(r)
	}

	return p.recoveryCodesPage(r, lang.Key("auth.mfa.app.enabled"), codes)
}

func sessionText(r *web.Request, key string) string {
	if !r.HasSession() {
		return ""
	}
	s, _ := r.Session().Value[string](key)

	return s
}
