package announcements_test

import (
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"github.com/florinp/tungsten/hook"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/tungstentest/testuser"
	"github.com/florinp/tungsten/wire"

	"github.com/florinp/tungsten/examples/plugins/announcements"
)

var notices = factory.New(func(fake *factory.Faker) announcements.Announcement {
	return announcements.Announcement{Title: fake.Sentence(), Level: "info", Active: true}
})

// newPanel serves a test panel with the plugin. The plugin's Boot adds its
// migration, so the test app has its table.
func newPanel(t *testing.T, p *announcements.Plugin, locales ...string) (*laraveltest.Client, *tungstentest.PanelTester) {
	t.Helper()

	admin := testuser.Panel("admin").Plugins(p)
	if len(locales) > 0 {
		admin.Locales(locales[0], locales[1:]...)
	}
	client := laraveltest.New(t, testuser.Options([]panel.Any{admin}),
		laraveltest.Env(testuser.Env), laraveltest.RefreshDatabase)
	user := client.Create(testuser.Users, testuser.Admin)

	return client, tungstentest.Panel(t, client, "admin").ActingAs(&user)
}

func TestThePluginAddsTheResourceInItsGroup(t *testing.T) {
	client, admin := newPanel(t, announcements.New().NavigationGroup("Content"))
	older := client.Create(notices)

	admin.AssertNavigationGroup("Content", "Announcements")
	admin.Create("announcements").
		Fill(tungstentest.State{"title": "Maintenance on Sunday", "level": "warning"}).Submit().AssertHasNoErrors()
	admin.List("announcements").AssertCount(2).AssertCanSeeRecords(older)
}

func TestTheBannerShowsTheActiveAnnouncements(t *testing.T) {
	client, admin := newPanel(t, announcements.New())
	client.Create(notices, func(a *announcements.Announcement) { a.Title = "Shown" })
	client.Create(notices, func(a *announcements.Announcement) { a.Title = "Hidden"; a.Active = false })

	admin.AssertRenderHook(hook.ContentStart, announcements.BannerKey)
	nodes := admin.Hooks("")[string(hook.ContentStart)]
	var props wire.CustomLayoutProps
	tungstentest.DecodeProps(t, nodes[0], &props)
	items := props.Config.(map[string]any)["announcements"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["title"] != "Shown" {
		t.Errorf("the banner shows %v", items)
	}
}

func TestTheBannerCanBeLeftOut(t *testing.T) {
	_, admin := newPanel(t, announcements.New().WithoutBanner())

	admin.AssertRenderHookMissing("", hook.ContentStart, announcements.BannerKey)
}

func TestTheResourceSpeaksGerman(t *testing.T) {
	_, admin := newPanel(t, announcements.New(), "en", "de")

	admin.WithLocale("de").AssertNavigationGroup("", "Dashboard", "Ankündigungen")
}
