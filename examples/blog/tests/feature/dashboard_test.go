package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"

	"github.com/florinp/tungsten/wire"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheDashboardShowsStatsChartsAndTheLatestPosts(t *testing.T) {
	client := tests.New(t)
	old := client.Create(factories.Post, func(p *models.Post) { p.CreatedAt = time.Now().UTC().Add(-48 * time.Hour) })
	recent := client.Create(factories.Post, factories.Published)
	client.Create(factories.Comment, func(c *models.Comment) { c.PostID = &recent.ID })

	d := admin(t, client).Dashboard().
		AssertWidgetVisible("overview").
		AssertWidgetVisible("posts_per_month").
		AssertWidgetVisible("posts_by_status").
		AssertWidgetVisible("latest_posts").
		// Nothing is computed before the first paint: each widget loads
		// in its own deferred group.
		AssertWidgetDeferred("overview").
		AssertWidgetDeferred("posts_per_month").
		AssertWidgetDeferred("posts_by_status").
		AssertWidgetDeferred("latest_posts").
		LoadWidgets().
		AssertStat("overview", "Posts", "2").
		AssertStat("overview", "Published", "1").
		AssertStat("overview", "Drafts", "1").
		AssertStat("overview", "Comments", "1").
		AssertChartSeries("posts_by_status", "posts", []float64{1, 1}).
		AssertTableRecords("latest_posts", recent, old)

	week := d.Stats("overview")[0].Chart
	if len(week) != 7 || week[6] != 1 || week[4] != 1 {
		t.Errorf("the posts sparkline is %v", week)
	}
	series := d.Chart("posts_per_month")
	if len(series.Labels) != 6 || series.Labels[5] != date.Now(client.Context()).UTC().Format("Jan") {
		t.Errorf("the months are %v", series.Labels)
	}
}

func TestTheOverviewPollsWithoutReloadingThePage(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post)

	d := admin(t, client).Dashboard().LoadWidgets().AssertStat("overview", "Posts", "1")
	client.Create(factories.Post)
	// What the browser's poll sends: a partial reload of the widget's data.
	d.ReloadWidget("overview").AssertStat("overview", "Posts", "2")
	d.Response().AssertPropMissing("page.body").AssertPropMissing("data.widgets.posts_by_status")
}

func TestThePostsListShowsHeaderWidgets(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, factories.Published)
	client.Create(factories.Post, func(p *models.Post) { p.Featured = true })

	admin(t, client).List("posts").Widgets().
		AssertWidgetDeferred("post_stats").
		LoadWidgets().
		AssertStat("post_stats", "Shown", "2").
		AssertStat("post_stats", "Drafts", "1").
		AssertStat("post_stats", "Published", "1").
		AssertStat("post_stats", "Featured", "1")
}

func TestThePostsHeaderStatsFollowTheTable(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, factories.Published)
	client.Create(factories.Post)

	admin(t, client).List("posts").Tab("published").Widgets().LoadWidgets().
		AssertStat("post_stats", "Shown", "1").
		AssertStat("post_stats", "Drafts", "1")
}

func TestThePostsChartFiltersByStatus(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, factories.Published)
	client.Create(factories.Post)

	d := admin(t, client).Dashboard().AssertChartFilter("posts_per_month", "all").LoadWidgets()
	if total(d.Chart("posts_per_month")) != 2 {
		t.Errorf("all posts: %v", d.Chart("posts_per_month"))
	}
	d.FilterChart("posts_per_month", "published")
	if total(d.Chart("posts_per_month")) != 1 {
		t.Errorf("published posts: %v", d.Chart("posts_per_month"))
	}
}

func total(c wire.ChartData) float64 {
	sum := 0.0
	for _, v := range c.Datasets[0].Data {
		sum += v
	}
	return sum
}
