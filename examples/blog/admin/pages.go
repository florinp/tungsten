package admin

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"runtime"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/number"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"github.com/florinp/tungsten"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/widget"

	"app/models"
)

// Pages are the admin's custom pages, one of each kind (ADR-011).
func Pages() []*panel.CustomPage {
	examples := resource.Nav{Group: "Examples"}
	return []*panel.CustomPage{
		// A read-only schema.
		panel.Page("about").Title("About").Subheading("What this admin runs on.").
			Navigation(resource.Nav{Group: "Examples", Icon: icon.Eye, Sort: 10}).
			State(aboutState).
			Content(func(_ schema.Context, s *schema.Schema) *schema.Schema {
				return s.Components(
					layout.Section("Build").Columns(3).Schema(
						entry.Text("framework").Label("Tungsten"),
						entry.Text("go").Label("Go"),
						entry.Badge("environment").Label("Environment"),
					),
					layout.Section("Content").Columns(2).Schema(
						entry.Text("posts").Label("Posts"),
						entry.Text("comments").Label("Comments"),
					),
				)
			}),
		// A form saved by the page itself.
		panel.Page("site-settings").Title("Site settings").
			Navigation(resource.Nav{Group: "Examples", Icon: icon.Settings, Sort: 11}).
			State(loadSettings).
			Form(func(s *schema.Schema) *schema.Schema {
				return s.Components(layout.Section("Site").Columns(2).Schema(
					form.TextInput("name").Required().MaxLength(60),
					form.TextInput("tagline").MaxLength(120),
					form.Toggle("comments_open").Label("Comments open"),
				))
			}).
			Save(saveSettings),
		// A React component registered in resources/js/tungsten.tsx.
		panel.Page("post-board").Title("Post board").Subheading("Posts by status.").
			Navigation(resource.Nav{Group: examples.Group, Icon: icon.LayoutDashboard, Sort: 12}).
			Component("app.post-board").Props(map[string]any{"columns": []models.PostStatus{models.PostDraft, models.PostPublished}}).
			Data(postBoard),
		// A dashboard of its own.
		panel.Page("links-dashboard").Title("Links dashboard").
			Navigation(resource.Nav{Group: examples.Group, Icon: icon.TrendingUp, Sort: 13}).
			Widgets(
				widget.Stats("link_stats").Lazy(false).Stats(linkStats),
			),
		// A React page of the app's own, rendered inside the shell.
		panel.Page("reports").Title("Reports").
			Navigation(resource.Nav{Group: examples.Group, Icon: icon.FileText, Sort: 14}).
			Handle(func(r *web.Request) *web.Response {
				counts, err := postCounts(r)
				if err != nil {
					return web.Fail(err)
				}
				return tungsten.Render(r, "admin/Reports", inertia.Props{"counts": counts})
			}),
	}
}

func aboutState(ctx context.Context) (schema.State, error) {
	posts, err := model.Query[models.Post]().Count(ctx)
	if err != nil {
		return nil, err
	}
	comments, err := model.Query[models.Comment]().Count(ctx)
	if err != nil {
		return nil, err
	}

	return schema.State{
		"framework":   panel.Version,
		"go":          runtime.Version(),
		"environment": envName(ctx),
		"posts":       posts,
		"comments":    comments,
	}, nil
}

// settingsFile holds the site settings on the default disk.
const settingsFile = "site-settings.json"

// SiteSettings are the settings the site settings page edits.
type SiteSettings struct {
	Name         string `json:"name"`
	Tagline      string `json:"tagline"`
	CommentsOpen bool   `json:"comments_open"`
}

func loadSettings(ctx context.Context) (schema.State, error) {
	s, err := storage.JSON[SiteSettings](ctx, settingsFile)
	if errors.Is(err, fs.ErrNotExist) {
		s, err = SiteSettings{Name: "The blog", CommentsOpen: true}, nil
	}
	if err != nil {
		return nil, err
	}

	return schema.State{"name": s.Name, "tagline": s.Tagline, "comments_open": s.CommentsOpen}, nil
}

func saveSettings(ctx context.Context, state schema.State) error {
	s := SiteSettings{Name: state.String("name"), Tagline: state.String("tagline"), CommentsOpen: state["comments_open"] == true}
	encoded, err := jsonEncode(s)
	if err != nil {
		return err
	}

	return storage.Put(ctx, settingsFile, encoded)
}

// postBoard lists post titles by status, for the post board.
func postBoard(ctx context.Context) (any, error) {
	posts, err := model.Query[models.Post]().OrderByDesc("created_at").Limit(50).Get(ctx)
	if err != nil {
		return nil, err
	}
	type card struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}
	board := map[models.PostStatus][]card{models.PostDraft: {}, models.PostPublished: {}}
	for _, p := range posts {
		board[p.Status] = append(board[p.Status], card{p.ID, p.Title})
	}

	return board, nil
}

func linkStats(c widget.Context) ([]widget.Stat, error) {
	links, err := LinkResource{}.Source().List(c, dataQueryAll)
	if err != nil {
		return nil, err
	}
	clicks := 0
	for _, l := range links.Items {
		clicks += l.Clicks
	}

	return []widget.Stat{
		{Label: "Links", Value: itoa(links.Total), Icon: icon.Link},
		{Label: "Clicks", Value: itoa(clicks), Icon: icon.TrendingUp},
	}, nil
}

// postCounts counts posts by status, for the reports page.
func postCounts(ctx context.Context) (map[string]int, error) {
	out := map[string]int{}
	for _, status := range []models.PostStatus{models.PostDraft, models.PostPublished} {
		n, err := model.Query[models.Post]().WhereEq("status", status).Count(ctx)
		if err != nil {
			return nil, err
		}
		out[string(status)] = n
	}

	return out, nil
}

// dataQueryAll asks the link service for every link, for the stats.
var dataQueryAll = data.Query{Page: 1, PerPage: 1000}

func envName(ctx context.Context) string { return string(config.From(ctx).App.Env) }

func itoa(n int) string { return number.Format(n) }

func jsonEncode(v any) ([]byte, error) { return json.Marshal(v, jsontext.WithIndent("  ")) }
