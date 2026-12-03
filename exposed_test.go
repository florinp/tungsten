package tungsten_test

import (
	"strconv"
	"testing"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/widget"
	"github.com/florinp/tungsten/wire"
)

// reportResource lists posts with a stats widget that counts what the
// table shows.
type reportResource struct{}

func (reportResource) Configure(c *resource.Config) { c.Slug = "reports" }

func (reportResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("title"))
}

func (reportResource) Table(t *table.Table[testapp.Post]) *table.Table[testapp.Post] {
	return t.Columns(t.Text("title").Searchable()).
		Filters(t.SelectFilter("status").Options(form.Option{Value: "draft", Label: "Draft"}, form.Option{Value: "published", Label: "Published"})).
		ExposeToWidgets()
}

func (reportResource) HeaderWidgets(page resource.PageKind) []widget.Widget {
	if page != resource.ListPage {
		return nil
	}
	return []widget.Widget{widget.Stats("shown").Stats(func(c widget.Context) ([]widget.Stat, error) {
		q, ok := resource.QueryFor[testapp.Post](c)
		if !ok {
			return []widget.Stat{{Label: "Shown", Value: "not exposed"}}, nil
		}
		n, err := q.Count(c)
		if err != nil {
			return nil, err
		}
		tq, _ := resource.TableQuery(c)
		return []widget.Stat{{Label: "Shown", Value: strconv.Itoa(n)}, {Label: "Search", Value: tq.Search}}, nil
	})}
}

func (reportResource) FooterWidgets(resource.PageKind) []widget.Widget { return nil }

func statusChart() widget.Widget {
	return widget.Chart("by_status").Type(widget.Bar).
		Filter(form.Option{Value: "all", Label: "All"}, form.Option{Value: "published", Label: "Published"}).
		Data(func(c widget.Context) (widget.ChartData, error) {
			q := model.Query[testapp.Post]()
			if c.Filter == "published" {
				q = q.WhereEq("status", "published")
			}
			n, err := q.Count(c)
			return widget.ChartData{Labels: []string{"Posts"}, Datasets: []widget.Dataset{{Key: "posts", Data: []float64{float64(n)}}}}, err
		})
}

func TestHeaderWidgetsFollowAnExposedTable(t *testing.T) {
	p := panel.New[testapp.User]("admin").UseAppLogin("login").
		Resources(resource.New[testapp.Post](reportResource{})).
		Dashboard(statusChart())
	client := newPluginClient(t, p)
	admin := adminPanel(t, client)
	client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "draft"; p.Title = "Go notes" })
	client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "published"; p.Title = "Go tips" })
	client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "published"; p.Title = "PHP tips" })

	list := admin.List("reports")
	list.Widgets().LoadWidgets().AssertStat("shown", "Shown", "3")
	// The browser's reload after a change brings the widget's data along.
	list.Filter("status", "published").Search("go")
	if stats := list.Response().Prop[wire.StatsData]("data.widgets.shown").Stats; len(stats) == 0 || stats[0].Value != "1" {
		t.Errorf("the reload brought the stats %v", stats)
	}
	list.Widgets().LoadWidgets().AssertStat("shown", "Shown", "1").AssertStat("shown", "Search", "go")

	var props wire.TableProps
	tungstentest.DecodeProps(t, list.TableNode(), &props)
	if len(props.Reloads) != 1 || props.Reloads[0] != "data.widgets.shown" {
		t.Errorf("the table reloads %v with its rows", props.Reloads)
	}
}

func TestAChartFilterReachesItsData(t *testing.T) {
	client := newPluginClient(t, panel.New[testapp.User]("admin").UseAppLogin("login").Dashboard(statusChart()))
	admin := adminPanel(t, client)
	client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "draft" })
	client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "published" })

	d := admin.Dashboard().AssertChartFilter("by_status", "all").LoadWidgets().AssertChartSeries("by_status", "posts", []float64{2})
	d.FilterChart("by_status", "published").AssertChartFilter("by_status", "published").AssertChartSeries("by_status", "posts", []float64{1})
	// A value that is not an option falls back to the first.
	d.FilterChart("by_status", "secret").AssertChartFilter("by_status", "all").AssertChartSeries("by_status", "posts", []float64{2})
}
