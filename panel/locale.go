package panel

import (
	"context"
	"slices"
	"strings"

	laravellang "go.laravel.com/lang"
	"go.laravel.com/web"
	"golang.org/x/text/language"

	"github.com/florinp/tungsten/lang"
)

// localeKey is the session key of the locale the user picked.
const localeKey = "tungsten.locale"

// localeOf returns the locale for r: the one the user picked, else the
// best match for the browser's Accept-Language, else the panel's default. A
// panel without Locales follows the app's locale instead.
func (p *Panel[U]) localeOf(r *web.Request) string {
	if len(p.locales) == 0 {
		return p.defaultLocale(r)
	}
	if r.HasSession() {
		if picked, ok := r.Session().Get(localeKey).(string); ok && slices.Contains(p.locales, picked) {
			return picked
		}
	}
	if len(p.locales) == 1 {
		return p.locales[0]
	}
	if accept := r.Header.Get("Accept-Language"); accept != "" {
		tags, _, err := language.ParseAcceptLanguage(accept)
		if err == nil && len(tags) > 0 {
			_, i, confidence := p.matcher().Match(tags...)
			if confidence >= language.High {
				return p.locales[i]
			}
		}
	}

	return p.locales[0]
}

// defaultLocale returns the first of the panel's locales, or without any the
// catalogue's match for Laravel's locale in ctx, else English.
func (p *Panel[U]) defaultLocale(ctx context.Context) string {
	if len(p.locales) > 0 {
		return p.locales[0]
	}
	if locale, ok := p.catalogue.Match(laravellang.Locale(ctx)); ok {
		return locale
	}

	return lang.Fallback
}

// withLocale returns ctx with the panel's text in locale. When the panel
// picks its own locales, Laravel's text is in it too: lang.Get, and the mail,
// notifications and jobs sent with ctx. Otherwise the panel follows Laravel's
// locale and leaves it as it is, since the panel may lack a catalogue for it.
func (p *Panel[U]) withLocale(ctx context.Context, locale string) context.Context {
	if len(p.locales) > 0 {
		ctx = laravellang.WithLocale(ctx, locale)
	}

	return lang.WithLocale(ctx, p.catalogue, locale)
}

func (p *Panel[U]) matcher() language.Matcher {
	tags := make([]language.Tag, len(p.locales))
	for i, l := range p.locales {
		tags[i] = language.Make(strings.ReplaceAll(l, "_", "-"))
	}

	return language.NewMatcher(tags)
}

// switchLocale handles POST /{panel}/-/locale: it keeps the picked locale
// in the session and goes back.
func (p *Panel[U]) switchLocale(r *web.Request) *web.Response {
	in, err := r.Bind[struct {
		Locale string `json:"locale"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(p.locales, in.Locale) {
		return web.Abort(422)
	}
	if r.HasSession() {
		r.Session().Put(localeKey, in.Locale)
	}

	return web.Back()
}
