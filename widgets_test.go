package tungsten_test

import (
	"context"
	"strings"
	"testing"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

func TestTheDashboardLoadsEachWidgetAfterThePage(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	draft := client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "draft" })
	published := client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "published" })

	d := admin.Dashboard().
		AssertWidgetVisible("overview").
		AssertWidgetVisible("by_status").
		AssertWidgetVisible("latest_posts").
		AssertWidgetVisible("secret").
		// Each widget is a deferred group of its own.
		AssertWidgetDeferred("overview").
		AssertWidgetDeferred("by_status").
		AssertWidgetDeferred("latest_posts")
	// Lazy(false) sends the data with the page.
	d.AssertStat("eager", "Eager", "1")

	d.LoadWidgets().
		AssertStat("overview", "Posts", "2").
		AssertStat("overview", "Published", "1").
		AssertChartLabels("by_status", "Draft", "Published").
		AssertChartSeries("by_status", "posts", []float64{1, 1}).
		AssertTableRecords("latest_posts", published, draft).
		// A failing widget is reported and shows its error state; the
		// others still load.
		AssertWidgetFailed("broken")
	if s := d.Stats("overview")[0]; len(s.Chart) != 3 {
		t.Errorf("the posts stat has the sparkline %v", s.Chart)
	}

	var props wire.StatsWidgetProps
	node, _ := d.Widget("overview")
	tungstentest.DecodeProps(t, node, &props)
	if props.PollMS != 10000 || !props.Lazy || node.Span == nil || !node.Span.Full {
		t.Errorf("the overview widget is %+v, span %+v", props, node.Span)
	}
	var chart wire.ChartWidgetProps
	node, _ = d.Widget("by_status")
	tungstentest.DecodeProps(t, node, &chart)
	if chart.ChartType != "bar" || chart.Heading != "Posts by status" || chart.PollMS != 0 {
		t.Errorf("the chart widget is %+v", chart)
	}
}

func TestAPolledWidgetReloadsItsOwnDataOnly(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	client.Create(testapp.Posts)

	d := admin.Dashboard().LoadWidgets().AssertStat("overview", "Posts", "1")
	client.Create(testapp.Posts)
	d.ReloadWidget("overview").AssertStat("overview", "Posts", "2")
	// Only the polled widget's data came back.
	d.Response().AssertPropMissing("data.widgets.by_status").AssertPropMissing("data.tables.latest_posts")
}

func TestAWidgetTheUserMayNotSeeIsLeftOut(t *testing.T) {
	client := newClient(t)
	readonly := client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Email = testapp.ReadOnlyEmail })

	tungstentest.Panel(t, client, "admin").ActingAs(&readonly).Dashboard().
		AssertWidgetVisible("overview").
		AssertWidgetHidden("secret")
}

func TestATableWidgetPagesWithItsOwnParameters(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	posts := client.CreateMany(4, testapp.Posts)

	d := admin.Dashboard().LoadWidgets().AssertTableRecords("latest_posts", posts[3], posts[2], posts[1])
	if meta := d.Table("latest_posts").Meta; meta.Total != 4 || meta.PerPage != 3 {
		t.Errorf("the table widget's meta is %+v", meta)
	}
	var props wire.TableProps
	node, _ := d.Widget("latest_posts")
	tungstentest.DecodeProps(t, node.Children[0], &props)
	if props.ParamPrefix != "latest_posts_" {
		t.Errorf("the table's parameter prefix is %q", props.ParamPrefix)
	}

	res := admin.Client().Get("/admin?latest_posts_page=2")
	page := res.LoadDeferredGroups("widget:latest_posts").Prop[wire.TableData]("data.tables.latest_posts")
	if len(page.Rows) != 1 || page.Rows[0].Key != keyText(posts[0].ID) {
		t.Errorf("the second page shows %+v", page.Rows)
	}
}

func TestResourcePagesShowHeaderWidgetsWithTheirRecord(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	article := client.Create(testapp.Articles)
	client.CreateMany(3, testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &article.ID })

	admin.View("articles", article).Widgets().
		AssertWidgetDeferred("article_stats").
		LoadWidgets().
		AssertStat("article_stats", "Comments", "3")
	admin.Edit("articles", article).Widgets().AssertWidgetHidden("article_stats")
}

func TestWidgetMistakesFailAtStartup(t *testing.T) {
	stats := func(id string) *widget.StatsWidget {
		return widget.Stats(id).Stats(func(widget.Context) ([]widget.Stat, error) { return nil, nil })
	}
	for name, ws := range map[string][]widget.Widget{
		"two widgets have the ID": {stats("a"), stats("a")},
		`must be lowercase`:       {stats("Bad-ID")},
		"needs Stats":             {widget.Stats("empty")},
		"unknown chart type":      {widget.Chart("c").Type("polar").Data(func(widget.Context) (widget.ChartData, error) { return widget.ChartData{}, nil })},
		"can't have actions": {widget.Table("t", func(t *table.Table[testapp.Post]) *table.Table[testapp.Post] {
			return t.Columns(t.Text("title")).RecordActions(t.EditAction())
		})},
		`no field with JSON name "nope"`: {widget.Table("t", func(t *table.Table[testapp.Post]) *table.Table[testapp.Post] { return t.Columns(t.Text("nope")) })},
		`and not "main"`:                 {stats("main")},
	} {
		p := panel.New[testapp.User]("x").UseAppLogin("login").
			Access(func(context.Context, *testapp.User) error { return nil }).
			Dashboard(ws...)
		err := p.Check()
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: Check() = %v", name, err)
		}
	}
	if err := widget.Check(stats("ok")); err != nil {
		t.Errorf("a valid widget fails: %v", err)
	}
}
