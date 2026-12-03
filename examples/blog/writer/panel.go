// Package writer is the blog's second panel, at /app, for every signed-in
// user. It shares the app's own login page and has a theme of its own.
package writer

import (
	"context"

	"go.laravel.com/auth"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/theme/palette"

	"go.laravel.com/model"

	"app/models"
)

// Panel is the writers' panel.
func Panel() *panel.Panel[models.User] {
	return panel.New[models.User]("app").
		Brand("Blog Writers").
		UseAppLogin("login").
		Theme(theme.Theme{
			Primary:  palette.Emerald,
			Gray:     palette.Stone,
			Radius:   theme.Rem(0.75),
			Font:     theme.Font{Family: "'Instrument Sans', ui-sans-serif, sans-serif", URL: "https://fonts.bunny.net/css?family=instrument-sans:400,500,600"},
			DarkMode: theme.DarkModeLight,
		}).
		StrictAuthorization().
		Resources(resource.New[models.Post](PostResource{}))
}

// PostResource lists the published posts, read-only.
type PostResource struct{}

func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Icon: icon.FileText}
	c.Simple = true
}

func (PostResource) Form(s *schema.Schema) *schema.Schema { return s }

// Query keeps drafts out of the writers' panel.
func (PostResource) Query(_ context.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
	return q.Where("status", "=", string(models.PostPublished))
}

func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Columns(
			t.Text("title").Searchable().Sortable(),
			t.DateTime("published_at").Sortable(),
		).
		DefaultSort("-published_at")
}

// Can lets writers read posts and nothing else.
func (PostResource) Can(_ resource.Context, a resource.Ability, _ *models.Post) error {
	if a == resource.ViewAny || a == resource.View {
		return nil
	}

	return auth.Deny("")
}
