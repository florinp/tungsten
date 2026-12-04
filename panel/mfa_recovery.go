package panel

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/mfa"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// recoveryCodesPage shows new recovery codes. They are not stored, so
// this is the only time they show.
func (p *Panel[U]) recoveryCodesPage(r *web.Request, title lang.Text, codes []string) *web.Response {
	body := []wire.Node{
		{ID: "mfa.recovery-codes", Type: "mfa.recovery-codes", Props: wire.RecoveryCodesProps{Codes: codes, Filename: p.id + "-recovery-codes.txt"}},
		{ID: "link.0", Type: "link", Props: wire.LinkProps{Label: lang.T(r, "auth.mfa.continue"), URL: p.path + "/mfa/continue"}},
	}

	return p.simplePage(r, "auth.mfa-recovery-codes", title, lang.Key("auth.mfa.recovery.instructions"), body, nil)
}

// confirmForm asks for the current password, or a code from the app or a
// recovery code when the user has the app.
func confirmForm(app bool) *schema.Schema {
	s := schema.New("form")
	fields := []schema.Component{
		form.TextInput("password").Password().Revealable().Autofocus().Autocomplete("current-password").Label(lang.Key("auth.fields.current_password")),
	}
	if app {
		fields = append(fields, form.TextInput("code").Autocomplete("one-time-code").Label(lang.Key("auth.mfa.fields.confirm-code")).HelperText(lang.Key("auth.mfa.confirm.code-help")))
	}

	return s.Components(fields...)
}

// confirmed checks the password or code of a confirm form. It answers nil
// when either is right, and an error response otherwise.
func (p *Panel[U]) confirmed(r *web.Request, key string, st mfa.State, state schema.State) *web.Response {
	password, code := state.String("password"), state.String("code")
	if password == "" && (code == "" || !st.App) {
		return web.Invalid("password", lang.T(r, "auth.mfa.confirm.missing"))
	}
	if res := p.limitCodes(r, key, "password"); res != nil {
		return res
	}
	var ok bool
	if password != "" {
		ok = auth.CheckPassword(r, password)
	} else {
		var err error
		if ok, err = p.verifyCode(r, key, st, "app", code); err == nil && !ok && len(st.Codes) > 0 {
			ok, err = p.verifyCode(r, key, st, "recovery", code)
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	if !ok {
		return p.failed(r, "password", "auth.mfa.confirm.failed")
	}
	p.cleared(r, key)

	return nil
}

func (p *Panel[U]) disableMethod(r *web.Request, st mfa.State) (string, bool) {
	method := r.PathValue("method")
	switch {
	case method == "app" && p.mfa.App != nil && st.App:
		return method, true
	case method == "email" && p.mfa.Email != nil && st.Email:
		return method, true
	}

	return "", false
}

// disablePage asks for the password or a code before a method is turned
// off.
func (p *Panel[U]) disablePage(r *web.Request) *web.Response {
	st, err := mfa.Load(r, keyOf(auth.User[U](r)))
	if err != nil {
		return web.Fail(err)
	}
	method, ok := p.disableMethod(r, st)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return p.authPage(r, "auth.mfa-confirm", lang.Key("auth.mfa.disable."+method), lang.Key("auth.mfa.confirm.description"),
		confirmForm(st.App), p.path+"/mfa/disable/"+method, "post", lang.Key("auth.mfa.turn-off"),
		map[string]any{"password": "", "code": ""}, wire.LinkProps{Label: lang.T(r, "auth.mfa.cancel"), URL: p.path + "/mfa/setup"})
}

// disable handles POST /{panel}/mfa/disable/{method}.
func (p *Panel[U]) disable(r *web.Request) *web.Response {
	state, err := r.Bind[schema.State]()
	if err != nil {
		return web.Fail(err)
	}
	key := keyOf(auth.User[U](r))
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	method, ok := p.disableMethod(r, st)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	if res := p.confirmed(r, key, st, state); res != nil {
		return res
	}
	if method == "app" {
		err = mfa.DisableApp(r, key)
	} else {
		err = mfa.SetEmail(r, key, false)
	}
	if err != nil {
		return web.Fail(err)
	}
	notify.Flash(r, notify.Success(lang.Key("auth.mfa.disabled")))

	return web.Redirect(p.path + "/mfa/setup")
}

// regeneratePage asks for the password or a code before new recovery
// codes replace the old ones.
func (p *Panel[U]) regeneratePage(r *web.Request) *web.Response {
	st, err := mfa.Load(r, keyOf(auth.User[U](r)))
	if err != nil {
		return web.Fail(err)
	}
	if !st.App {
		return web.Redirect(p.path + "/mfa/setup")
	}

	return p.authPage(r, "auth.mfa-confirm", lang.Key("auth.mfa.recovery.regenerate"), lang.Key("auth.mfa.recovery.regenerate-description"),
		confirmForm(true), p.path+"/mfa/recovery-codes", "post", lang.Key("auth.mfa.recovery.regenerate"),
		map[string]any{"password": "", "code": ""}, wire.LinkProps{Label: lang.T(r, "auth.mfa.cancel"), URL: p.path + "/mfa/setup"})
}

// regenerate handles POST /{panel}/mfa/recovery-codes.
func (p *Panel[U]) regenerate(r *web.Request) *web.Response {
	state, err := r.Bind[schema.State]()
	if err != nil {
		return web.Fail(err)
	}
	key := keyOf(auth.User[U](r))
	st, err := mfa.Load(r, key)
	if err != nil {
		return web.Fail(err)
	}
	if !st.App {
		return web.Redirect(p.path + "/mfa/setup")
	}
	if res := p.confirmed(r, key, st, state); res != nil {
		return res
	}
	codes := mfa.NewRecoveryCodes(p.mfa.App.RecoveryCodes)
	if err := mfa.ReplaceRecoveryCodes(r, key, mfa.HashAll(p.mfaKey(), codes)); err != nil {
		return web.Fail(err)
	}

	return p.recoveryCodesPage(r, lang.Key("auth.mfa.recovery.new"), codes)
}
