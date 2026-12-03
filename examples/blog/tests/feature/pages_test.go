package feature_test

import (
	"net/http/httptest"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/florinp/tungsten/examples/plugins/announcements"
	"github.com/florinp/tungsten/hook"
	"github.com/florinp/tungsten/tungstentest"

	blogadmin "app/admin"
	"app/database/factories"
	"app/models"
	"app/services/linkapi"
	"app/tests"
)

func TestTheCustomPagesRenderEachKind(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, factories.Published)
	client.Create(factories.Post)
	a := admin(t, client)

	a.AssertNavigationGroup("Examples", "Links", "Kitchen sinks", "About", "Site settings", "Post board", "Links dashboard", "Reports")
	a.Page("about").AssertOK("tungsten/Page").AssertKind("custom").AssertEntry("posts", "2").AssertEntry("environment", "testing")

	board := a.Page("post-board").AssertKind("custom").Custom()
	columns := board.Data.(map[string]any)
	if len(columns["draft"].([]any)) != 1 || len(columns["published"].([]any)) != 1 {
		t.Errorf("the post board is %v", columns)
	}

	reports := a.Page("reports").AssertOK("admin/Reports")
	if counts := reports.Prop("counts").(map[string]any); counts["draft"] != float64(1) || counts["published"] != float64(1) {
		t.Errorf("the reports page counts %v", counts)
	}
	if reports.PageProps().Title != "Reports" {
		t.Errorf("the reports page is %+v", reports.PageProps())
	}

	a.AssertRenderHook(hook.SidebarFooter, "app.version")
}

func TestTheSiteSettingsPageSavesItsForm(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	a := admin(t, client)

	a.PageForm("site-settings").
		AssertFormState(tungstentest.State{"name": "The blog", "tagline": "", "comments_open": true}).
		Fill(tungstentest.State{"name": ""}).Submit().AssertHasErrors("name").
		Fill(tungstentest.State{"name": "Notes", "tagline": "Short ones", "comments_open": false}).Submit().
		AssertHasNoErrors().AssertNotified("Saved")
	a.PageForm("site-settings").AssertFormState(tungstentest.State{"name": "Notes", "tagline": "Short ones", "comments_open": false})
}

func TestLinksAreListedAndEditedOverHTTP(t *testing.T) {
	store := linkapi.Store()
	api := httptest.NewServer(linkapi.Handler(store))
	t.Cleanup(api.Close)
	t.Setenv("LINKS_API_URL", api.URL)
	client := tests.New(t)
	a := admin(t, client)
	goBlog, laravel, spec := models.Link{ID: 1}, models.Link{ID: 2}, models.Link{ID: 3}

	a.List("links").AssertCount(5).
		AssertRecordOrder(laravel, models.Link{ID: 4}, goBlog, spec, models.Link{ID: 5}).
		Search("go").AssertCanSeeRecords(goBlog, spec).AssertCanNotSeeRecords(laravel).
		Search("").Filter("tag", "php").AssertCount(1).AssertCanSeeRecords(laravel)

	a.Create("links").Fill(tungstentest.State{"title": "Go tour", "url": "https://go.dev/tour", "tag": "go"}).Submit().
		AssertHasNoErrors().AssertRedirectedTo("/admin/links/6/edit")
	a.Edit("links", models.Link{ID: 6}).Fill(tungstentest.State{"title": "A Tour of Go"}).Submit().AssertHasNoErrors()
	if l, _ := store.Find(t.Context(), "6"); l.Title != "A Tour of Go" || l.Tag != "go" {
		t.Errorf("the API has %+v", l)
	}
	a.List("links").CallRecordAction("delete", laravel).AssertCanNotSeeRecords(laravel)
	a.Visit("/links/99/edit").AssertNotFound()

	a.Page("links-dashboard").AssertKind("dashboard").Widgets().AssertStat("link_stats", "Links", "5")
}

func TestTheAnnouncementsPluginIsInstalled(t *testing.T) {
	client := tests.New(t)
	a := admin(t, client)

	// The plugin's Boot added its migration: the table exists.
	a.Create("announcements").Fill(tungstentest.State{"title": "Comments are moderated", "level": "info"}).Submit().AssertHasNoErrors()
	a.AssertRenderHook(hook.ContentStart, announcements.BannerKey).
		AssertRenderHook(hook.SidebarFooter, "app.version")
	if plugins := blogadmin.Panel().PluginList(); len(plugins) != 1 || plugins[0].ID() != announcements.ID {
		t.Errorf("the admin panel has the plugins %v", plugins)
	}
}
