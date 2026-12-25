package tungsten_test

import (
	"fmt"
	"slices"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	laravellang "go.laravel.com/lang"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/internal/runs"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/wire"
)

var german = fstest.MapFS{"de.json": {Data: []byte(`{"locale.name": "Deutsch", "forms.save": "Speichern"}`)}}

// localeClient boots p in an app with German and Spanish text of its own and
// APP_LOCALE set to locale. The returned func gives what lang.Get answered in
// the panel's last request.
func localeClient(t *testing.T, p *panel.Panel[testapp.User], locale string, global ...web.Middleware) (*laraveltest.Client, func() string) {
	t.Helper()
	var greeting string
	p.Middleware(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		greeting = laravellang.Get(r, "Hello")
		return next(r)
	}))
	options := testapp.OptionsWith(p)
	options.Translations = fstest.MapFS{
		"de.json": {Data: []byte(`{"Hello": "Hallo"}`)},
		"es.json": {Data: []byte(`{"Hello": "Hola"}`)},
	}
	middleware := options.Middleware
	options.Middleware = func(m *laravel.Middleware, cfg *config.Config) {
		middleware(m, cfg)
		m.Global.Append(global...)
	}

	return laraveltest.New(t, options, testEnv, laraveltest.Env(map[string]string{"APP_LOCALE": locale}), laraveltest.RefreshDatabase),
		func() string { return greeting }
}

func TestThePanelsLocaleIsLaravelsToo(t *testing.T) {
	client, greeting := localeClient(t, testapp.Panel().Translations(german).Locales("en", "de"), "es")
	admin := adminPanel(t, client)

	if code := admin.Shared().Locale.Code; code != "en" || greeting() != "Hello" {
		t.Errorf("the locale is %q and lang.Get answers %q, want the panel's default over APP_LOCALE", code, greeting())
	}
	admin.SwitchLocale("de")
	if code := admin.Shared().Locale.Code; code != "de" || greeting() != "Hallo" {
		t.Errorf("after switching, the locale is %q and lang.Get answers %q", code, greeting())
	}
}

func TestAPanelWithoutLocalesFollowsTheApp(t *testing.T) {
	negotiate := web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		return next(r.WithContext(laravellang.WithLocale(r, "de")))
	})
	for name, test := range map[string]struct {
		appLocale string
		global    []web.Middleware
		code      string
		save      string
		greeting  string
	}{
		"English":              {"en", nil, "en", "Save", "Hello"},
		"APP_LOCALE":           {"de", nil, "de", "Speichern", "Hallo"},
		"a region":             {"de_AT", nil, "de", "Speichern", "Hallo"},
		"no catalogue":         {"es", nil, "en", "Save", "Hola"},
		"the app's middleware": {"es", []web.Middleware{negotiate}, "de", "Speichern", "Hallo"},
	} {
		t.Run(name, func(t *testing.T) {
			client, greeting := localeClient(t, testapp.Panel().Translations(german), test.appLocale, test.global...)
			admin := adminPanel(t, client)

			locale := admin.Shared().Locale
			if locale.Code != test.code || len(locale.Available) != 0 {
				t.Errorf("the locale is %+v, want %q and no switcher", locale, test.code)
			}
			if save := admin.Visit("").Prop[map[string]string]("tungsten.messages")["forms.save"]; save != test.save {
				t.Errorf("forms.save is %q, want %q", save, test.save)
			}
			if greeting() != test.greeting {
				t.Errorf("lang.Get answers %q, want %q", greeting(), test.greeting)
			}
		})
	}
}

// greetedCategories has a queued bulk action that describes a category with
// what lang.Get answers in its job.
type greetedCategories struct{ testapp.CategoryResource }

func (greetedCategories) Table(t *table.Table[testapp.Category]) *table.Table[testapp.Category] {
	return t.Columns(t.Text("name")).BulkActions(
		t.BulkAction("greet").Handle(func(c action.Context, cats []testapp.Category) error {
			for i := range cats {
				if err := model.Update(c, &cats[i], db.Values{"description": laravellang.Get(c, "Hello")}); err != nil {
					return err
				}
			}
			return nil
		}).Queued(),
	)
}

func TestAQueuedRunsLocaleIsLaravelsToo(t *testing.T) {
	p := panel.New[testapp.User]("admin").UseAppLogin("login").
		Resources(resource.New[testapp.Category](greetedCategories{})).
		DatabaseNotifications().
		Translations(german).Locales("en", "de")
	client, _ := localeClient(t, p, "es")
	seedCategories(t, client, "Apple")
	admin := client.Create(testapp.Users, testapp.Admin)

	// Dispatched outside a request, so only the run says it is German.
	ctx := client.Context()
	run, err := runs.Create(ctx, runs.Run{Kind: runs.KindBulk, UserID: fmt.Sprint(admin.ID), Panel: "admin", Resource: "categories", Action: "table.main.bulk.greet", Locale: "de"},
		runs.Payload{Selection: &wire.Selection{All: true}, Chunk: 10, Parts: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := runs.Dispatch(ctx, run, 1); err != nil {
		t.Fatal(err)
	}
	cat, err := model.Query[testapp.Category]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(cat.Description) != "Hallo" {
		t.Errorf("lang.Get answered %q in the job, want Hallo", fmt.Sprint(cat.Description))
	}
}

func TestTransLabelsUseLaravelsTranslations(t *testing.T) {
	p := testapp.Panel().Translations(german).Locales("en", "de").
		UserMenu(panel.MenuLink(lang.Trans("Hello"), "/hello"), panel.MenuLink(lang.Trans("Hello :name", lang.Args{"name": lang.Trans("Hello")}), "/name"))
	client, _ := localeClient(t, p, "en")
	admin := adminPanel(t, client)

	labels := func() (out []string) {
		for _, item := range admin.Shared().UserMenu {
			out = append(out, item.Label)
		}
		return out
	}
	if got := labels(); !slices.Contains(got, "Hello") || !slices.Contains(got, "Hello Hello") {
		t.Errorf("in English the menu is %q", got)
	}
	admin.SwitchLocale("de")
	if got := labels(); !slices.Contains(got, "Hallo") || !slices.Contains(got, "Hello Hallo") {
		t.Errorf("in German the menu is %q", got)
	}
}
