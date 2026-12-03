package testapp

import (
	"errors"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/widget"
)

// Widgets are the dashboard's widgets.
func Widgets() []widget.Widget {
	return []widget.Widget{
		widget.Stats("overview").Poll(10 * time.Second).Stats(func(c widget.Context) ([]widget.Stat, error) {
			total, err := model.Query[Post]().Count(c)
			if err != nil {
				return nil, err
			}
			published, err := model.Query[Post]().Where("status", "=", "published").Count(c)
			if err != nil {
				return nil, err
			}
			return []widget.Stat{
				{Label: "Posts", Value: fmt.Sprint(total), Chart: []float64{1, 2, float64(total)}},
				{Label: "Published", Value: fmt.Sprint(published), Color: theme.Success},
			}, nil
		}),
		widget.Chart("by_status").Type(widget.Bar).Heading("Posts by status").Data(func(c widget.Context) (widget.ChartData, error) {
			var data []float64
			for _, status := range []string{"draft", "published"} {
				n, err := model.Query[Post]().Where("status", "=", status).Count(c)
				if err != nil {
					return widget.ChartData{}, err
				}
				data = append(data, float64(n))
			}
			return widget.ChartData{Labels: []string{"Draft", "Published"}, Datasets: []widget.Dataset{{Key: "posts", Label: "Posts", Data: data}}}, nil
		}),
		widget.Table("latest_posts", func(t *table.Table[Post]) *table.Table[Post] {
			return t.Columns(t.Text("title")).PerPageOptions(3)
		}).Query(func(_ widget.Context, q *model.Builder[Post]) *model.Builder[Post] {
			return q.OrderByDesc("id")
		}),
		// Only the read-only admin is kept from seeing it.
		widget.Stats("secret").CanView(func(c widget.Context) bool {
			u := auth.User[User](c)
			return u != nil && u.Email != ReadOnlyEmail
		}).Stats(func(widget.Context) ([]widget.Stat, error) {
			return []widget.Stat{{Label: "Secret", Value: "42"}}, nil
		}),
		widget.Stats("broken").Stats(func(widget.Context) ([]widget.Stat, error) {
			return nil, errors.New("broken: boom")
		}),
		widget.Stats("eager").Lazy(false).Stats(func(widget.Context) ([]widget.Stat, error) {
			return []widget.Stat{{Label: "Eager", Value: "1"}}, nil
		}),
	}
}
