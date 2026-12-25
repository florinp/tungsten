package lang_test

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/florinp/tungsten/lang"
)

func german(t *testing.T) context.Context {
	t.Helper()

	c, err := lang.NewCatalogue(fstest.MapFS{
		"lang/de.json": {Data: []byte(`{
			"locale.name": "Deutsch",
			"actions.create.label": "Neu: :label",
			"actions.edit.heading": ":Label bearbeiten",
			"posts.label": "Beitrag",
			"tables.selection.count": "{1} Ein Datensatz ausgewählt|[2,*] :count Datensätze ausgewählt",
			"posts.count": "Ein Beitrag|:count Beiträge"
		}`)},
		"lang/en.json": {Data: []byte(`{"posts.label": "Post", "actions.cancel": "Never mind"}`)},
	})
	if err != nil {
		t.Fatal(err)
	}

	return lang.WithLocale(context.Background(), c, "de")
}

func TestKeysResolveInTheContextsLocale(t *testing.T) {
	ctx := german(t)

	cases := []struct {
		text lang.Text
		want string
	}{
		{"Literal", "Literal"},
		{lang.Key("posts.label"), "Beitrag"},
		{lang.Key("actions.create.label", lang.Args{"label": lang.Key("posts.label")}), "Neu: Beitrag"},
		{lang.Key("actions.edit.heading", lang.Args{"label": lang.Lower(lang.Key("posts.label"))}), "Beitrag bearbeiten"},
		{lang.Key("actions.delete.label"), "Delete"},
		{lang.Key("no.such.key"), "no.such.key"},
	}
	for _, c := range cases {
		if got := c.text.Resolve(ctx); got != c.want {
			t.Errorf("%q resolves to %q, want %q", c.text, got, c.want)
		}
	}
	if got := lang.Key("actions.cancel").Resolve(context.Background()); got != "Cancel" {
		t.Errorf("outside a request, actions.cancel is %q, want the framework's English", got)
	}
}

func TestAppKeysWinOverTheFrameworks(t *testing.T) {
	c, err := lang.NewCatalogue(fstest.MapFS{"en.json": {Data: []byte(`{"actions.cancel": "Never mind"}`)}})
	if err != nil {
		t.Fatal(err)
	}
	if got := lang.T(lang.WithLocale(context.Background(), c, "en"), "actions.cancel"); got != "Never mind" {
		t.Errorf("actions.cancel is %q, want the app's", got)
	}
}

func TestPlaceholdersFollowTheirCase(t *testing.T) {
	c, err := lang.NewCatalogue(fstest.MapFS{"en.json": {Data: []byte(`{"m": ":name, :Name, :NAME; :count of :counter"}`)}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := lang.WithLocale(context.Background(), c, "en")
	got := lang.T(ctx, "m", lang.Args{"name": "ada", "count": 2, "counter": 9})
	if want := "ada, Ada, ADA; 2 of 9"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestChoicePicksAFormByCount(t *testing.T) {
	ctx := german(t)

	cases := []struct {
		key  string
		n    int
		want string
	}{
		{"tables.selection.count", 1, "Ein Datensatz ausgewählt"},
		{"tables.selection.count", 3, "3 Datensätze ausgewählt"},
		{"posts.count", 1, "Ein Beitrag"},
		{"posts.count", 0, "0 Beiträge"},
		{"posts.count", 7, "7 Beiträge"},
	}
	for _, c := range cases {
		if got := lang.Choice(ctx, c.key, c.n); got != c.want {
			t.Errorf("Choice(%s, %d) = %q, want %q", c.key, c.n, got, c.want)
		}
	}
}

type label struct {
	Label string `json:"label"`
	Props any    `json:"props"`
	Items []any  `json:"items"`
	hide  string
}

func TestLocalizeResolvesKeysAnywhereInAValue(t *testing.T) {
	ctx := german(t)
	in := label{
		Label: string(lang.Key("posts.label")),
		Props: map[string]any{"heading": string(lang.Key("actions.edit.heading", lang.Args{"label": "Post"})), "n": 3},
		Items: []any{"plain", &label{Label: string(lang.Key("posts.label"))}},
		hide:  "kept",
	}

	out := lang.Localize(ctx, in)

	if out.Label != "Beitrag" || out.hide != "kept" {
		t.Errorf("the struct localized to %+v", out)
	}
	if got := out.Props.(map[string]any)["heading"]; got != "Post bearbeiten" {
		t.Errorf("the map's heading is %q", got)
	}
	if got := out.Items[1].(*label).Label; got != "Beitrag" {
		t.Errorf("the pointer's label is %q", got)
	}
	if in.Label != string(lang.Key("posts.label")) || in.Items[1].(*label).Label != string(lang.Key("posts.label")) {
		t.Error("Localize changed its input")
	}
}

func TestLocalesKnowTheirNameAndDirection(t *testing.T) {
	c, err := lang.NewCatalogue(fstest.MapFS{
		"de.json": {Data: []byte(`{"locale.name": "Deutsch"}`)},
		"ar.json": {Data: []byte(`{"locale.name": "العربية"}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.Name("de") != "Deutsch" || c.Dir("de") != "ltr" || c.Dir("ar") != "rtl" || c.Name("en") != "English" {
		t.Errorf("de is %s/%s, ar is %s, en is %s", c.Name("de"), c.Dir("de"), c.Dir("ar"), c.Name("en"))
	}
	if missing := c.Missing("de"); len(missing) == 0 {
		t.Error("de misses no keys, want every key but locale.name")
	}
	if len(c.Missing("en")) != 0 {
		t.Errorf("en misses %v", c.Missing("en"))
	}
}

func TestABadCatalogueFailsToLoad(t *testing.T) {
	for name, fsys := range map[string]fstest.MapFS{
		"bad json":   {"de.json": {Data: []byte(`{"a": 1}`)}},
		"no other":   {"de.json": {Data: []byte(`{"a": {"one": "x"}}`)}},
		"bad form":   {"de.json": {Data: []byte(`{"a": {"some": "x", "other": "y"}}`)}},
		"bad number": {"de.json": {Data: []byte(`{"a": {"=x": "x", "other": "y"}}`)}},
		"a pipe":     {"de.json": {Data: []byte(`{"a": {"one": "x|y", "other": "y"}}`)}},
		"bad locale": {"not a locale!.json": {Data: []byte(`{}`)}},
	} {
		if _, err := lang.NewCatalogue(fsys); err == nil {
			t.Errorf("%s: loaded", name)
		}
	}
}

func TestMatchFindsALocaleAsLaravelDoes(t *testing.T) {
	c, err := lang.NewCatalogue(fstest.MapFS{
		"pt.json":    {Data: []byte(`{}`)},
		"pt-BR.json": {Data: []byte(`{}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	for locale, want := range map[string]string{"en": "en", "pt_BR": "pt-BR", "pt_PT": "pt", "PT": "pt", "es": "", "": ""} {
		if got, ok := c.Match(locale); got != want || ok != (want != "") {
			t.Errorf("Match(%q) is %q, %t, want %q", locale, got, ok, want)
		}
	}
}

func TestPluralObjectsPickAFormByCategory(t *testing.T) {
	c, err := lang.NewCatalogue(lang.ForBrowser(fstest.MapFS{"cs.json": {Data: []byte(`{
		"posts.count": {"=0": "Žádné", "one": ":count příspěvek", "few": ":count příspěvky", "other": ":count příspěvků"},
		"tables.selection.count": {"other": ""},
		"tables.groups.count": {"other": ":count skupin"}
	}`)}}))
	if err != nil {
		t.Fatal(err)
	}
	ctx := lang.WithLocale(context.Background(), c, "cs")
	for n, want := range map[int]string{0: "Žádné", 1: "1 příspěvek", 3: "3 příspěvky", 5: "5 příspěvků", 22: "22 příspěvků"} {
		if got := lang.Choice(ctx, "posts.count", n); got != want {
			t.Errorf("%d gives %q, want %q", n, got, want)
		}
	}
	if got := lang.T(ctx, "posts.count", lang.Args{"count": 9}); got != "9 příspěvků" {
		t.Errorf("without a count to choose by, T gives %q, want the other form", got)
	}
	if got := lang.Choice(ctx, "tables.selection.count", 2); got != "2 records selected" {
		t.Errorf("forms not written yet give %q, want English", got)
	}
	if got := lang.Choice(ctx, "tables.groups.count", 1); got != "1 skupin" {
		t.Errorf("a message with only other gives %q", got)
	}
	// The browser's t.choice reads this form.
	if got, want := c.Client("cs")["posts.count"], "{0} Žádné|{few} :count příspěvky|{one} :count příspěvek|[*,*] :count příspěvků"; got != want {
		t.Errorf("the browser gets %q, want %q", got, want)
	}
}

func TestTransReadsAsWrittenOutsideAnApplication(t *testing.T) {
	ctx := german(t)
	text := lang.Trans("Edit :label", lang.Args{"label": lang.Key("posts.label")})
	if got := text.Resolve(ctx); got != "Edit Beitrag" {
		t.Errorf("got %q, want the English text filled in", got)
	}
}
