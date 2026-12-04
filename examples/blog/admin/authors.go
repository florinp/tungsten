package admin

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"

	"app/models"
)

// AuthorResource lists the admins, who write the posts. The global search
// finds authors by name or email. Authors sign up elsewhere, so the panel
// only edits their names.
type AuthorResource struct{}

func (AuthorResource) Configure(c *resource.Config) {
	c.Slug = "authors"
	c.Label = "Author"
	c.PluralLabel = "Authors"
	c.Simple = true
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.Users, Sort: 5}
	c.RecordTitle = "name"
	c.GlobalSearch = []string{"name", "email"}
}

// Query keeps the list, the search and every lookup to admins.
func (AuthorResource) Query(_ context.Context, q *model.Builder[models.User]) *model.Builder[models.User] {
	return q.WhereEq("is_admin", true)
}

func (AuthorResource) GlobalSearchDetails(_ resource.Context, u models.User) []resource.Detail {
	return []resource.Detail{{Label: "Email", Value: u.Email}}
}

func (AuthorResource) Can(_ resource.Context, a resource.Ability, _ *models.User) error {
	if a == resource.Create || a == resource.Delete || a == resource.DeleteAny {
		return auth.Deny("Authors sign up on the site.")
	}

	return nil
}

func (AuthorResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("name").Required().MaxLength(255))
}

func (AuthorResource) Table(t *table.Table[models.User]) *table.Table[models.User] {
	return t.
		Columns(t.Text("name").Sortable().Searchable(), t.Text("email").Searchable(), t.DateTime("created_at").Label("Joined").Sortable()).
		DefaultSort("name").
		RecordActions(t.EditAction())
}
