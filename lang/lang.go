// Package lang translates the panel's text (ADR-012).
//
// The framework embeds an English catalogue of flat dotted keys, such as
// "actions.create.label". An app adds lang/<locale>.json files of its own
// through the panel, and its keys win over the framework's. The panel's
// locale middleware puts a translator for the request's locale in the
// context, which T, Choice and Resolve read.
//
// Builder methods that take a label accept a Text. A string literal
// converts to Text implicitly; Key returns a Text that is looked up in the
// request's locale when the page is sent:
//
//	form.TextInput("title").Label("Title")
//	form.TextInput("title").Label(lang.Key("posts.fields.title"))
package lang

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	laravellang "go.laravel.com/lang"
	"golang.org/x/text/feature/plural"
)

// Text is a label: literal text, or a key made by Key and resolved for the
// request's locale when it is sent.
type Text string

// Args fill a message's :name placeholders.
type Args map[string]any

// A Text made by Key, Trans or Lower starts with a marker no literal starts with.
const (
	keyMarker   = "\x00k:"
	lowerMarker = "\x00l:"
	transMarker = "\x00t:"
	argsSep     = "\x00"
)

// Key returns a Text that resolves to the translation of key, with args
// filled in. An arg may itself be a Text made by Key.
func Key(key string, args ...Args) Text {
	return Text(keyMarker + key + encodeArgs(args))
}

// Trans returns a Text that resolves to Laravel's translation of text, which
// is in English, with args filled in: what lang.Get of go.laravel.com/lang
// answers for the app's own lang files. An arg may itself be a Text.
//
//	form.TextInput("title").Label(lang.Trans("Title"))
//
// Text without a translation reads as written.
func Trans(text string, args ...Args) Text {
	return Text(transMarker + text + encodeArgs(args))
}

// encodeArgs returns args as the end of a marked Text, or "" without any.
func encodeArgs(args []Args) string {
	if len(first(args)) == 0 {
		return ""
	}
	encoded := map[string]string{}
	for name, value := range args[0] {
		encoded[name] = argText(value)
	}
	raw, err := json.Marshal(encoded, json.Deterministic(true))
	if err != nil {
		return ""
	}

	return argsSep + string(raw)
}

// decode splits what follows a marker into its key or text and its args,
// resolved for the locale in ctx.
func decode(ctx context.Context, s string) (string, Args) {
	key, raw, _ := strings.Cut(s, argsSep)
	if raw == "" {
		return key, nil
	}
	var encoded map[string]string
	if json.Unmarshal([]byte(raw), &encoded) != nil {
		return key, nil
	}
	args := make(Args, len(encoded))
	for name, value := range encoded {
		args[name] = Resolve(ctx, value)
	}

	return key, args
}

// laravelText returns Laravel's translation of text. Get panics without an
// application in ctx, such as when an error is logged; text is then used as
// it is.
func laravelText(ctx context.Context, text string, args Args) (out string) {
	defer func() {
		if recover() != nil {
			out = fill(ctx, text, args)
		}
	}()
	pairs := make([]any, 0, 2*len(args))
	for name, value := range args {
		pairs = append(pairs, name, value)
	}

	return laravellang.Get(ctx, text, pairs...)
}

// Lower returns a Text that resolves to t with its first letter in lower
// case, such as a resource's label inside a sentence: "Create post".
func Lower(t Text) Text {
	if !t.marked() {
		return Text(lowerFirst(string(t)))
	}

	return Text(lowerMarker + string(t))
}

// Resolve returns the text for the locale in ctx.
func (t Text) Resolve(ctx context.Context) string {
	return Resolve(ctx, string(t))
}

func (t Text) marked() bool { return marked(string(t)) }

// String returns the text as it is, unresolved; use Resolve to show it.
func (t Text) String() string { return string(t) }

// Resolve returns s with a key made by Key, Trans or Lower looked up for the
// locale in ctx. Any other string is returned as it is.
func Resolve(ctx context.Context, s string) string {
	switch {
	case strings.HasPrefix(s, lowerMarker):
		return lowerFirst(Resolve(ctx, s[len(lowerMarker):]))
	case strings.HasPrefix(s, keyMarker):
		key, args := decode(ctx, s[len(keyMarker):])
		return T(ctx, key, args)
	case strings.HasPrefix(s, transMarker):
		text, args := decode(ctx, s[len(transMarker):])
		return laravelText(ctx, text, args)
	}

	return s
}

func marked(s string) bool {
	return strings.HasPrefix(s, keyMarker) || strings.HasPrefix(s, lowerMarker) || strings.HasPrefix(s, transMarker)
}

// T returns the translation of key for the locale in ctx, with args filled
// in. A key no catalogue has is returned as it is, so a missing
// translation shows and is easy to spot.
func T(ctx context.Context, key string, args ...Args) string {
	tr := from(ctx)
	text, ok := tr.lookup(key)
	if !ok {
		return key
	}

	return fill(ctx, uncounted(text), first(args))
}

// Choice returns the translation of key for count n. The message lists its
// forms separated by "|": "{0} No posts|{1} One post|[2,*] :count posts"
// picks by exact count or range, and "One post|:count posts" picks by the
// locale's plural rules. A message may also be a JSON object of plural forms,
// as in Laravel's translation files, for languages with more than two.
// :count is filled with n.
func Choice(ctx context.Context, key string, n int, args ...Args) string {
	tr := from(ctx)
	text, ok := tr.lookup(key)
	if !ok {
		return key
	}
	values := Args{"count": n}
	maps.Copy(values, first(args))

	return fill(ctx, choose(tr.locale, text, n), values)
}

// Lookup returns the message template for key in the locale in ctx,
// unfilled, and whether a catalogue has it.
func Lookup(ctx context.Context, key string) (string, bool) {
	text, ok := from(ctx).lookup(key)

	return uncounted(text), ok
}

// Locale returns the locale of ctx, such as "de".
func Locale(ctx context.Context) string { return from(ctx).locale }

// Dir returns the text direction of ctx's locale: "ltr" or "rtl".
func Dir(ctx context.Context) string { return from(ctx).catalogue.Dir(from(ctx).locale) }

func first(args []Args) Args {
	if len(args) == 0 {
		return nil
	}

	return args[0]
}

// fill replaces each :name in text with its arg. :Name gives the arg with
// its first letter in upper case and :NAME gives it all in upper case, as
// Laravel's translator does. Longer names are replaced first, so :count
// is not read as :co.
func fill(ctx context.Context, text string, args Args) string {
	if len(args) == 0 || !strings.Contains(text, ":") {
		return text
	}
	names := slices.SortedFunc(maps.Keys(args), func(a, b string) int {
		return cmp.Or(len(b)-len(a), strings.Compare(a, b))
	})
	pairs := make([]string, 0, 6*len(names))
	for _, name := range names {
		value := Resolve(ctx, argText(args[name]))
		pairs = append(pairs,
			":"+strings.ToUpper(name), strings.ToUpper(value),
			":"+upperFirst(name), upperFirst(value),
			":"+name, value,
		)
	}

	return strings.NewReplacer(pairs...).Replace(text)
}

func argText(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case Text:
		return string(v)
	case int:
		return strconv.Itoa(v)
	case nil:
		return ""
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}

	return strings.Trim(string(raw), `"`)
}

// choose picks the form of a "|"-separated message for count n.
func choose(locale, text string, n int) string {
	forms := strings.Split(text, "|")
	if len(forms) == 1 {
		return text
	}
	var plain []string
	for _, form := range forms {
		form = strings.TrimSpace(form)
		if body, ok := matchesCount(locale, form, n); ok {
			return body
		}
		if !strings.HasPrefix(form, "{") && !strings.HasPrefix(form, "[") {
			plain = append(plain, form)
		}
	}
	if len(plain) == 0 {
		return strings.TrimSpace(forms[len(forms)-1])
	}
	if pluralForm(locale, n) == plural.One || len(plain) == 1 {
		return plain[0]
	}

	return plain[1]
}

// matchesCount reports whether form starts with "{n}", "[a,b]", "[a,*]" or a
// plural category of locale such as "{few}", matching n, and returns the form without it.
func matchesCount(locale, form string, n int) (string, bool) {
	if strings.HasPrefix(form, "{") {
		end := strings.Index(form, "}")
		if end < 0 {
			return "", false
		}
		if matchesCategory(locale, form[1:end], n) {
			return strings.TrimSpace(form[end+1:]), true
		}
		for v := range strings.SplitSeq(form[1:end], ",") {
			if want, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && want == n {
				return strings.TrimSpace(form[end+1:]), true
			}
		}
		return "", false
	}
	if strings.HasPrefix(form, "[") {
		end := strings.Index(form, "]")
		if end < 0 {
			return "", false
		}
		low, high, ok := strings.Cut(form[1:end], ",")
		if !ok {
			return "", false
		}
		if lo, err := strconv.Atoi(strings.TrimSpace(low)); strings.TrimSpace(low) != "*" && (err != nil || n < lo) {
			return "", false
		}
		if hi, err := strconv.Atoi(strings.TrimSpace(high)); strings.TrimSpace(high) != "*" && (err != nil || n > hi) {
			return "", false
		}
		return strings.TrimSpace(form[end+1:]), true
	}

	return "", false
}

func lowerFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}

	return string(unicode.ToLower(r)) + s[size:]
}

func upperFirst(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}

	return string(unicode.ToUpper(r)) + s[size:]
}
