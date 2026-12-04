package admin

import (
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/number"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/widget"

	"app/models"
)

// Widgets are the dashboard's widgets. Each loads after the page, in a
// deferred group of its own; the overview polls.
func Widgets() []widget.Widget {
	return []widget.Widget{
		widget.Stats("overview").Columns(4).Poll(10 * time.Second).Stats(overview),
		widget.Chart("posts_per_month").Type(widget.Area).Heading("Posts per month").
			Description("Posts created in the last six months.").
			Filter(form.Option{Value: "all", Label: "All posts"}, form.Option{Value: string(models.PostPublished), Label: "Published"}).
			Data(postsPerMonth),
		widget.Chart("posts_by_status").Type(widget.Doughnut).Heading("Posts by status").Data(postsByStatus),
		widget.Table("latest_posts", func(t *table.Table[models.Post]) *table.Table[models.Post] {
			return t.
				Columns(
					t.Text("title").URL(func(p models.Post) string { return fmt.Sprintf("/admin/posts/%d", p.ID) }),
					t.Text("author.name").Label("Author"),
					t.Badge("status").FormatUsing(func(p models.Post) string { return statusLabel(p.Status) }),
					t.DateTime("created_at").Label("Created").Since(),
				).
				Pagination(table.Simple).
				PerPageOptions(5)
		}).Heading("Latest posts").Query(func(_ widget.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.OrderByDesc("created_at")
		}),
	}
}

// overview counts posts and comments, with the posts created on each of
// the past seven days as a sparkline.
func overview(c widget.Context) ([]widget.Stat, error) {
	posts, err := model.Query[models.Post]().Get(c)
	if err != nil {
		return nil, err
	}
	comments, err := model.Query[models.Comment]().Count(c)
	if err != nil {
		return nil, err
	}
	today := date.Now(c).UTC().Truncate(24 * time.Hour)
	week := make([]float64, 7)
	published, drafts := 0, 0
	for _, p := range posts {
		if p.Status == models.PostPublished {
			published++
		} else {
			drafts++
		}
		if days := int(today.Sub(p.CreatedAt.UTC().Truncate(24*time.Hour)).Hours() / 24); days >= 0 && days < 7 {
			week[6-days]++
		}
	}

	return []widget.Stat{
		{Label: "Posts", Value: number.Format(float64(len(posts)), 0), Description: lang.Text(number.Format(sum(week), 0) + " this week"),
			DescriptionIcon: icon.TrendingUp, Color: theme.Success, Chart: week, Icon: icon.FileText, URL: "/admin/posts"},
		// Every card says something under its number, so the row reads evenly.
		{Label: "Published", Value: number.Format(float64(published), 0), Description: lang.Text(share(published, len(posts)) + " of posts"),
			Icon: icon.Send, Color: theme.Info},
		{Label: "Drafts", Value: number.Format(float64(drafts), 0), Description: lang.Text(share(drafts, len(posts)) + " of posts"),
			Icon: icon.Pencil, Color: theme.Warning},
		{Label: "Comments", Value: number.Format(float64(comments), 0), Description: lang.Text(perPost(comments, len(posts)) + " per post"),
			Icon: icon.MessageSquare},
	}, nil
}

// share is part as a whole percentage of total, such as "71%".
func share(part, total int) string {
	if total == 0 {
		return "0%"
	}

	return number.Format(float64(part)*100/float64(total), 0) + "%"
}

// perPost is count over posts with one decimal, such as "1.5".
func perPost(count, posts int) string {
	if posts == 0 {
		return "0"
	}

	return number.Format(float64(count)/float64(posts), 1)
}

func sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}

	return total
}

// postsPerMonth counts the posts created in each of the last six months,
// or only the published ones when the chart's filter says so.
func postsPerMonth(c widget.Context) (widget.ChartData, error) {
	now := date.Now(c).UTC()
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -5, 0)
	q := model.Query[models.Post]().Where("created_at", ">=", first)
	if c.Filter == string(models.PostPublished) {
		q = q.WhereEq("status", models.PostPublished)
	}
	posts, err := q.Get(c)
	if err != nil {
		return widget.ChartData{}, err
	}
	labels := make([]string, 6)
	counts := make([]float64, 6)
	for i := range labels {
		labels[i] = first.AddDate(0, i, 0).Format("Jan")
	}
	for _, p := range posts {
		at := p.CreatedAt.UTC()
		i := (at.Year()-first.Year())*12 + int(at.Month()) - int(first.Month())
		if i >= 0 && i < 6 {
			counts[i]++
		}
	}

	return widget.ChartData{Labels: labels, Datasets: []widget.Dataset{{Key: "posts", Label: "Posts", Data: counts}}}, nil
}

// postsByStatus counts the drafts and the published posts.
func postsByStatus(c widget.Context) (widget.ChartData, error) {
	var data []float64
	for _, status := range []models.PostStatus{models.PostDraft, models.PostPublished} {
		n, err := model.Query[models.Post]().WhereEq("status", status).Count(c)
		if err != nil {
			return widget.ChartData{}, err
		}
		data = append(data, float64(n))
	}

	return widget.ChartData{
		Labels:   []string{statusLabel(models.PostDraft), statusLabel(models.PostPublished)},
		Datasets: []widget.Dataset{{Key: "posts", Label: "Posts", Data: data}},
	}, nil
}
