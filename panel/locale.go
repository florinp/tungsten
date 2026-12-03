package panel

import (
	"slices"
	"strings"

	"go.laravel.com/web"
	"golang.org/x/text/language"
)

// localeKey is the session key of the locale the user picked.
const localeKey = "tungsten.locale"

// localeOf returns the locale for r: the one the user picked, else the
// best match for the browser's Accept-Language, else the panel's default.
func (p *Panel[U]) localeOf(r *web.Request) string {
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
