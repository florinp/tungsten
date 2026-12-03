package tungsten_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"github.com/florinp/tungsten"
	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/hook"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/plugin"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

// eventsPlugin adds the events resource, a page, a link and hooks.
type eventsPlugin struct {
	id    string
	group string
	boots *atomic.Int32
	fail  error
}

func (p *eventsPlugin) ID() string { return p.id }

func (p *eventsPlugin) Register(r panel.Registrar) error {
	if p.fail != nil {
		return p.fail
	}
	r.Resources(resource.New[testapp.Event](testapp.EventResource{})).
		Pages(panel.Page("calendar").Title("Calendar").Navigation(resource.Nav{Group: lang.Text(p.group)}).
			Component("events.calendar").Props(map[string]any{"weeks": 4})).
		NavigationItems(panel.Item("Event docs", "https://events.test").Group(lang.Text(p.group))).
		UserMenuItems(panel.MenuLink("Event settings", "/admin/pages/calendar")).
		RenderHook(hook.SidebarFooter, layout.Custom("events.streak").Props(map[string]any{"days": 3})).
		ScopedRenderHook(hook.ContentStart, hook.ScopeResource("events"), layout.Custom("events.banner")).
		ScopedRenderHook(hook.ContentEnd, hook.ScopePage("dashboard"), layout.Custom("events.tip")).
		Translations(fstest.MapFS{"en.json": {Data: []byte(`{"events.hello": "Hello from events"}`)}}).
		Middleware(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			return next(r).WithHeader("X-Events-Plugin", p.id)
		}))
	if _, ok := r.Plugin(p.id); !ok {
		return errors.New("the registrar does not know the plugin itself")
	}

	return nil
}

func (p *eventsPlugin) Boot(*laravel.Registrar) error {
	if p.boots != nil {
		p.boots.Add(1)
	}

	return nil
}

var _ plugin.Booter = (*eventsPlugin)(nil)

func pluginPanel(plugins ...panel.Plugin) *panel.Panel[testapp.User] {
	return panel.New[testapp.User]("admin").UseAppLogin("login").
		Resources(resource.New[testapp.Post](testapp.PostResource{})).
		Plugins(plugins...)
}

func newPluginClient(t *testing.T, panels ...panel.Any) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, testapp.OptionsWith(panels...), testEnv, laraveltest.RefreshDatabase)
}

var testEnv = laraveltest.Env(map[string]string{
	"APP_ENV":        "testing",
	"APP_KEY":        "base64:dHVuZ3N0ZW4tdGVzdC1rZXktMzItYnl0ZXMtbG9uZyE=",
	"DATABASE_URL":   "sqlite::memory:",
	"SESSION_DRIVER": "memory",
	"CACHE_STORE":    "memory",
	"BCRYPT_ROUNDS":  "4",
})

func TestAPluginAddsItsPartsToThePanel(t *testing.T) {
	client := newPluginClient(t, pluginPanel(&eventsPlugin{id: "events", group: "Agenda"}))
	admin := adminPanel(t, client)

	admin.AssertNavigationGroup("", "Dashboard", "Events").
		AssertNavigationGroup("Content", "Posts").
		AssertNavigationGroup("Agenda", "Calendar", "Event docs")
	shared := admin.Shared()
	if len(shared.UserMenu) != 1 || shared.UserMenu[0].Label != "Event settings" {
		t.Errorf("the user menu is %+v", shared.UserMenu)
	}
	// A plugin's strings reach the browser, for its React components.
	if shared.Messages["events.hello"] != "Hello from events" {
		t.Errorf("the browser has the plugin's string %q", shared.Messages["events.hello"])
	}
	admin.List("events").Response().AssertHeader("X-Events-Plugin", "events")
	admin.Page("calendar").AssertOK("tungsten/Page").AssertKind("custom").AssertTitle("Calendar")

	// Hooks: the footer is everywhere, the banner on the events pages, the
	// tip on dashboards only.
	admin.AssertRenderHook(hook.SidebarFooter, "events.streak").
		AssertRenderHook(hook.ContentEnd, "events.tip").
		AssertRenderHookMissing("", hook.ContentStart, "events.banner").
		AssertRenderHookOn("/events", hook.ContentStart, "events.banner").
		AssertRenderHookOn("/events/create", hook.SidebarFooter, "events.streak").
		AssertRenderHookMissing("/posts", hook.ContentStart, "events.banner").
		AssertRenderHookMissing("/events", hook.ContentEnd, "events.tip")
	streak := admin.Hooks("")[string(hook.SidebarFooter)][0]
	var props wire.CustomLayoutProps
	tungstentest.DecodeProps(t, streak, &props)
	if streak.Type != "custom" || props.Kind != "layout" || props.Config.(map[string]any)["days"] != float64(3) {
		t.Errorf("the streak hook is %+v with %+v", streak, props)
	}
}

func TestAGuestSeesOnlyTheLoginPagesHooks(t *testing.T) {
	pn := panel.New[testapp.User]("admin").
		RenderHook(hook.AuthLoginFormBefore, layout.Custom("app.notice")).
		RenderHook(hook.SidebarFooter, layout.Custom("app.secret"))
	client := newPluginClient(t, pn)

	res := client.Get("/admin/login").AssertOK()
	hooks := res.Prop[wire.Shared]("tungsten").Hooks
	if len(hooks[string(hook.AuthLoginFormBefore)]) != 1 || len(hooks[string(hook.SidebarFooter)]) != 0 {
		t.Errorf("a guest got the hooks %+v", hooks)
	}
}

func TestPluginsRegisterAgainFromScratch(t *testing.T) {
	pn := pluginPanel(&eventsPlugin{id: "events"})
	for range 3 {
		if err := pn.Check(); err != nil {
			t.Fatalf("registering again fails: %v", err)
		}
	}
	client := newPluginClient(t, pn)
	nav := adminPanel(t, client).Shared().Navigation
	count := 0
	for _, g := range nav {
		for _, it := range g.Items {
			if it.Label == "Events" {
				count++
			}
		}
	}
	if count != 1 {
		t.Errorf("the events item shows %d times", count)
	}
}

func TestAPluginBootsOnceAcrossPanels(t *testing.T) {
	// Laravel for Go may register a package more than once, and the
	// plugin boots on each registration: as often with two panels as with
	// one.
	var one, two atomic.Int32
	newPluginClient(t, pluginPanel(&eventsPlugin{id: "events", boots: &one}))
	both := &eventsPlugin{id: "events", boots: &two}
	writers := panel.New[testapp.User]("writers").UseAppLogin("login").Plugins(both)
	newPluginClient(t, pluginPanel(both), writers)

	if one.Load() == 0 || two.Load() != one.Load() {
		t.Errorf("the plugin booted %d times with one panel and %d with two", one.Load(), two.Load())
	}
}

func TestPluginMistakesStopTheApp(t *testing.T) {
	cases := map[string]struct {
		panel *panel.Panel[testapp.User]
		want  string
	}{
		"duplicate ID": {pluginPanel(&eventsPlugin{id: "events"}, &eventsPlugin{id: "events"}), `two plugins have the ID "events"`},
		"no ID":        {pluginPanel(&eventsPlugin{}), "has no ID"},
		"failing":      {pluginPanel(&eventsPlugin{id: "events", fail: errors.New("no license")}), "plugin events: no license"},
		"unknown slot": {pluginPanel().RenderHook("sidebar.middle", layout.Custom("x")), `unknown slot "sidebar.middle"`},
		"field in a hook": {
			pluginPanel().RenderHook(hook.TopbarEnd, form.TextInput("q")),
			"holds a field",
		},
		"two bodies": {
			pluginPanel().Pages(panel.Page("both").Component("a").Handle(func(*web.Request) *web.Response { return nil })),
			"give it one of Content, Form, Component, Widgets or Handle",
		},
		"bad slug":       {pluginPanel().Pages(panel.Page("Bad Slug").Component("a")), "lower-case letters"},
		"duplicate page": {pluginPanel().Pages(panel.Page("a").Component("a"), panel.Page("a").Component("b")), `two pages use the slug "a"`},
		"form without save": {
			pluginPanel().Pages(panel.Page("settings").Form(func(s *schema.Schema) *schema.Schema { return s.Components(form.TextInput("name")) })),
			"needs Save",
		},
		"live field on a page": {
			pluginPanel().Pages(panel.Page("settings").Save(func(context.Context, schema.State) error { return nil }).
				Form(func(s *schema.Schema) *schema.Schema { return s.Components(form.TextInput("name").Live()) })),
			"is live, which needs a resource page",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := c.panel.Check()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Check() = %v, want an error with %q", err, c.want)
			}
		})
	}
}

// settings is the state the settings page saves.
type settings struct{ values schema.State }

func pagesPanel(s *settings) *panel.Panel[testapp.User] {
	return pluginPanel().Pages(
		panel.Page("about").Title("About").
			State(func(context.Context) (schema.State, error) {
				return schema.State{"version": "1.2.3", "status": "ok"}, nil
			}).
			Content(func(_ schema.Context, sc *schema.Schema) *schema.Schema {
				return sc.Components(layout.Section("Build").Schema(entry.Text("version"), entry.Badge("status")))
			}),
		panel.Page("settings").Title("Settings").
			State(func(context.Context) (schema.State, error) {
				return schema.State{"site_name": s.values.String("site_name")}, nil
			}).
			Form(func(sc *schema.Schema) *schema.Schema {
				return sc.Components(
					form.TextInput("site_name").Required().MaxLength(20),
					form.Toggle("maintenance"),
				)
			}).
			Save(func(_ context.Context, state schema.State) error {
				s.values = state
				return nil
			}),
		panel.Page("board").Title("Board").Component("app.board").Props(map[string]any{"columns": 3}).
			Data(func(context.Context) (any, error) { return []string{"todo", "done"}, nil }),
		panel.Page("sales").Title("Sales").Columns(3).Widgets(
			widget.Stats("revenue").Lazy(false).Stats(func(widget.Context) ([]widget.Stat, error) {
				return []widget.Stat{{Label: "Revenue", Value: "€1,000"}}, nil
			}),
		),
		panel.Page("reports").Title("Reports").Handle(func(r *web.Request) *web.Response {
			return tungsten.Render(r, "reports/Overview", inertia.Props{"total": 42})
		}),
		panel.Page("secret").Title("Secret").Component("app.secret").
			Can(func(context.Context) error { return auth.Deny("") }),
	)
}

func TestCustomPagesRenderEachKindOfBody(t *testing.T) {
	client := newPluginClient(t, pagesPanel(&settings{}))
	admin := adminPanel(t, client)

	admin.AssertNavigationGroup("", "Dashboard", "About", "Settings", "Board", "Sales", "Reports").
		AssertNavigationMissing("Secret")
	admin.Page("about").AssertOK("tungsten/Page").AssertKind("custom").AssertTitle("About").
		AssertEntry("version", "1.2.3").AssertEntry("status", "ok")

	board := admin.Page("board").AssertKind("custom").Custom()
	if board.Kind != "page" || board.Config.(map[string]any)["columns"] != float64(3) || len(board.Data.([]any)) != 2 {
		t.Errorf("the board page's props are %+v", board)
	}
	admin.Page("sales").AssertKind("dashboard").Widgets().AssertStat("revenue", "Revenue", "€1,000")

	reports := admin.Page("reports").AssertOK("reports/Overview")
	if reports.Prop("total") != float64(42) || reports.PageProps().Title != "Reports" || reports.PageProps().Kind != "custom" {
		t.Errorf("the reports page has total %v and page %+v", reports.Prop("total"), reports.PageProps())
	}
	// The shell's props are shared with a Handle page too.
	if shared := reports.Response().Prop[wire.Shared]("tungsten"); shared.Panel.ID != "admin" || len(shared.Navigation) == 0 {
		t.Errorf("the reports page has the shell %+v", shared.Panel)
	}

	admin.Page("secret").AssertForbidden()
	client.Post("/admin/pages/secret", nil).AssertStatus(http.StatusMethodNotAllowed)
}

func TestACustomPageFormValidatesAndSaves(t *testing.T) {
	s := &settings{values: schema.State{"site_name": "Old"}}
	client := newPluginClient(t, pagesPanel(s))
	admin := adminPanel(t, client)

	f := admin.PageForm("settings").AssertFormState(tungstentest.State{"site_name": "Old", "maintenance": false})
	f.Fill(tungstentest.State{"site_name": ""}).Submit().AssertHasErrors("site_name")
	if s.values.String("site_name") != "Old" {
		t.Fatalf("an invalid form was saved: %v", s.values)
	}
	f.Fill(tungstentest.State{"site_name": "New name", "maintenance": true, "extra": "x"}).Submit().
		AssertHasNoErrors().AssertNotified("Saved").AssertRedirectedTo("/admin/pages/settings")
	if s.values.String("site_name") != "New name" || s.values["maintenance"] != true {
		t.Errorf("the page saved %v", s.values)
	}
	if _, ok := s.values["extra"]; ok {
		t.Errorf("an undeclared key was saved: %v", s.values)
	}
}
