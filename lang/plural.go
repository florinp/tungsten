package lang

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
)

// categories are CLDR's plural categories but other, which stands in for the
// rest.
var categories = map[string]plural.Form{
	"zero": plural.Zero,
	"one":  plural.One,
	"two":  plural.Two,
	"few":  plural.Few,
	"many": plural.Many,
}

// otherForm starts the form that stands in for the rest: a range of every
// count, which versions of the browser's t.choice without categories know.
const otherForm = "[*,*] "

// parseMessage reads a catalogue's message: a string, or an object of plural
// forms as in Laravel's translation files, by category ("few") or exact
// number ("=0"). The forms become one "|"-separated message that Choice and
// the browser's t.choice pick from: "{0} None|{few} A few|[*,*] :count".
// It reports false for forms not written yet: an empty other.
func parseMessage(value jsontext.Value) (string, bool, error) {
	switch value.Kind() {
	case '"':
		var text string
		err := json.Unmarshal(value, &text)

		return text, err == nil, err
	case '{':
	default:
		return "", false, errors.New("must be a string or an object of plural forms")
	}

	var forms map[string]string
	if err := json.Unmarshal(value, &forms); err != nil {
		return "", false, fmt.Errorf("has a plural form that isn't a string: %w", err)
	}
	other, ok := forms["other"]
	if !ok {
		return "", false, errors.New("has plural forms but none named other, which the rest fall back to")
	}
	delete(forms, "other")

	// Exact numbers win over categories, and other takes what is left.
	var exact, named []string
	for _, form := range slices.Sorted(maps.Keys(forms)) {
		text := forms[form]
		if strings.Contains(text, "|") {
			return "", false, fmt.Errorf(`has "|" in the plural form %q, which separates forms`, form)
		}
		number, isNumber := strings.CutPrefix(form, "=")
		_, isCategory := categories[form]
		switch {
		case isNumber:
			f, err := strconv.ParseFloat(number, 64)
			if err != nil {
				return "", false, fmt.Errorf("has the unknown plural form %q", form)
			}
			// Choice counts in whole numbers, so =1.5 never applies.
			if n := int(f); text != "" && float64(n) == f {
				exact = append(exact, fmt.Sprintf("{%d} %s", n, text))
			}
		case !isCategory:
			return "", false, fmt.Errorf("has the unknown plural form %q: use zero, one, two, few, many, other, or a number such as =0", form)
		case text != "":
			named = append(named, "{"+form+"} "+text)
		}
	}
	if strings.Contains(other, "|") {
		return "", false, errors.New(`has "|" in the plural form "other", which separates forms`)
	}

	if len(exact)+len(named) == 0 {
		return other, other != "", nil
	}

	return strings.Join(slices.Concat(exact, named, []string{otherForm + other}), "|"), other != "", nil
}

// uncounted returns text, or its other form when it was an object of plural
// forms, for lookups without a count.
func uncounted(text string) string {
	if i := strings.LastIndex(text, "|"+otherForm); i >= 0 {
		return text[i+1+len(otherForm):]
	}

	return text
}

// matchesCategory reports whether count n is of the named plural category in
// locale.
func matchesCategory(locale, name string, n int) bool {
	form, ok := categories[name]

	return ok && pluralForm(locale, n) == form
}

func pluralForm(locale string, n int) plural.Form {
	tag, _ := language.Parse(locale)

	return plural.Cardinal.MatchPlural(tag, max(n, -n), 0, 0, 0, 0)
}
