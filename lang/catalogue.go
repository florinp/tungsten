package lang

import (
	"context"
	"embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"golang.org/x/text/language"
)

//go:embed locales/*.json
var framework embed.FS

// Fallback is the locale whose messages are used when a locale lacks a key.
const Fallback = "en"

// Catalogue holds the messages of every locale: the framework's, with an
// app's on top.
type Catalogue struct {
	messages map[string]map[string]string
	// own are the keys the browser needs: the framework's and those of
	// catalogues marked ForBrowser.
	own []string
}

// NewCatalogue returns the framework's catalogue with the messages in each
// of apps on top. Each fs.FS holds files named <locale>.json, such as
// de.json, each a flat JSON object of keys and messages, where a message may
// be an object of plural forms as in Laravel's own files; files in a
// subdirectory named lang are read too, so an embed.FS of "lang/*.json"
// works as it is.
func NewCatalogue(apps ...fs.FS) (*Catalogue, error) {
	c := &Catalogue{messages: map[string]map[string]string{}}
	if err := c.load(framework, "locales"); err != nil {
		return nil, fmt.Errorf("lang: the framework's catalogue: %w", err)
	}
	c.own = slices.Sorted(maps.Keys(c.messages[Fallback]))
	for _, app := range apps {
		if app == nil {
			continue
		}
		dir := "."
		if info, err := fs.Stat(app, "lang"); err == nil && info.IsDir() {
			dir = "lang"
		}
		keys, err := c.loadKeys(app, dir)
		if err != nil {
			return nil, err
		}
		if _, ok := app.(browserFS); ok {
			c.own = slices.Compact(slices.Sorted(slices.Values(append(c.own, keys...))))
		}
	}

	return c, nil
}

// ForBrowser marks a catalogue whose messages the browser needs too, such
// as a plugin's strings for its React components: Client sends its keys
// along with the framework's. An app's other catalogues are resolved on
// the server only.
func ForBrowser(fsys fs.FS) fs.FS { return browserFS{fsys} }

type browserFS struct{ fs.FS }

// loadKeys loads fsys's messages and returns their keys.
func (c *Catalogue) loadKeys(fsys fs.FS, dir string) ([]string, error) {
	before := map[string]map[string]string{}
	for locale, m := range c.messages {
		before[locale] = maps.Clone(m)
	}
	if err := c.load(fsys, dir); err != nil {
		return nil, err
	}
	var keys []string
	for locale, m := range c.messages {
		for key, msg := range m {
			if old, ok := before[locale][key]; !ok || old != msg {
				keys = append(keys, key)
			}
		}
	}

	return keys, nil
}

func (c *Catalogue) load(fsys fs.FS, dir string) error {
	files, err := fs.Glob(fsys, path.Join(dir, "*.json"))
	if err != nil {
		return err
	}
	for _, file := range files {
		locale := strings.TrimSuffix(path.Base(file), ".json")
		if _, err := language.Parse(locale); err != nil {
			return fmt.Errorf("lang: %s: %q is not a locale", file, locale)
		}
		raw, err := fs.ReadFile(fsys, file)
		if err != nil {
			return err
		}
		var entries map[string]jsontext.Value
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("lang: %s: %w", file, err)
		}
		messages := make(map[string]string, len(entries))
		for key, value := range entries {
			text, ok, err := parseMessage(value)
			if err != nil {
				return fmt.Errorf("lang: %s: the message of %q %w", file, key, err)
			}
			if ok {
				messages[key] = text
			}
		}
		if c.messages[locale] == nil {
			c.messages[locale] = map[string]string{}
		}
		maps.Copy(c.messages[locale], messages)
	}

	return nil
}

// Has reports whether the catalogue has messages for locale.
func (c *Catalogue) Has(locale string) bool {
	_, ok := c.messages[locale]

	return ok
}

// Locales returns the locales the catalogue has messages for, sorted.
func (c *Catalogue) Locales() []string { return slices.Sorted(maps.Keys(c.messages)) }

// Match returns the catalogue's locale for locale, as Laravel looks one up:
// whatever its case and separator, and without its region when the region has
// no messages of its own, so "pt_BR" matches "pt-BR", else "pt".
func (c *Catalogue) Match(locale string) (string, bool) {
	normalize := func(l string) string { return strings.ToLower(strings.ReplaceAll(l, "-", "_")) }
	for want := normalize(locale); want != ""; want = want[:max(strings.LastIndexByte(want, '_'), 0)] {
		for _, l := range c.Locales() {
			if normalize(l) == want {
				return l, true
			}
		}
	}

	return "", false
}

// Name returns the locale's own name for itself, such as "Deutsch", from
// its "locale.name" key, or the locale code.
func (c *Catalogue) Name(locale string) string {
	if name := c.messages[locale]["locale.name"]; name != "" {
		return name
	}

	return locale
}

// Dir returns the text direction of locale: its "locale.dir" key, or "rtl"
// for the scripts written right to left.
func (c *Catalogue) Dir(locale string) string {
	if dir := c.messages[locale]["locale.dir"]; dir == "rtl" || dir == "ltr" {
		return dir
	}
	base, _ := language.Make(locale).Base()
	switch base.String() {
	case "ar", "fa", "he", "ur", "ps", "sd", "ug", "yi", "dv", "ckb":
		return "rtl"
	}

	return "ltr"
}

// Message returns the message for key in locale, or in the fallback locale. A
// message with plural forms has them all, for Choice to pick from.
func (c *Catalogue) Message(locale, key string) (string, bool) {
	if text, ok := c.messages[locale][key]; ok {
		return text, true
	}
	text, ok := c.messages[Fallback][key]

	return text, ok
}

// Missing returns the framework's keys that locale has no message for.
func (c *Catalogue) Missing(locale string) []string {
	var missing []string
	for _, key := range c.own {
		if _, ok := c.messages[locale][key]; !ok {
			missing = append(missing, key)
		}
	}

	return missing
}

// Client returns the messages in locale that the browser uses: the
// framework's and those of catalogues marked ForBrowser, every key but the
// validation messages, which the server fills.
func (c *Catalogue) Client(locale string) map[string]string {
	out := make(map[string]string, len(c.own))
	for _, key := range c.own {
		if strings.HasPrefix(key, "validation.") {
			continue
		}
		out[key], _ = c.Message(locale, key)
	}

	return out
}

// translator is a catalogue and the locale to translate into.
type translator struct {
	catalogue *Catalogue
	locale    string
}

func (t translator) lookup(key string) (string, bool) {
	return t.catalogue.Message(t.locale, key)
}

type contextKey struct{}

// WithLocale returns ctx translating with c into locale.
func WithLocale(ctx context.Context, c *Catalogue, locale string) context.Context {
	return context.WithValue(ctx, contextKey{}, translator{catalogue: c, locale: locale})
}

var defaults = sync.OnceValue(func() *Catalogue {
	c, err := NewCatalogue()
	if err != nil {
		panic(err)
	}

	return c
})

// Default returns the framework's own catalogue.
func Default() *Catalogue { return defaults() }

// from returns the translator in ctx, or English with the framework's
// catalogue outside a panel request.
func from(ctx context.Context) translator {
	if ctx != nil {
		if t, ok := ctx.Value(contextKey{}).(translator); ok {
			return t
		}
	}

	return translator{catalogue: defaults(), locale: Fallback}
}
