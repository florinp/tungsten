package admin

import (
	"go.laravel.com/str"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"

	"app/models"
)

// CategoryResource is a simple resource: it has a list page only, and
// creates, edits and shows categories in modals there.
type CategoryResource struct{}

func (CategoryResource) Configure(c *resource.Config) {
	c.Simple = true
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.Tag, Sort: 2}
	c.PluralLabel = "Categories"
	c.RecordTitle = "name"
}

func (CategoryResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("name").Required().MaxLength(80).
			Live(form.OnBlur()).
			AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
				if c.Operation == schema.Create {
					set.Value("slug", str.Slug(c.State.String("name")))
				}
				return nil
			}),
		form.TextInput("slug").Required().MaxLength(80).Unique().
			Regex(`^[a-z0-9]+(?:-[a-z0-9]+)*$`).
			ValidationMessage("regex", "The slug may only hold lowercase letters, digits and dashes."),
		form.Textarea("description").Rows(3),
	)
}

func (CategoryResource) Table(t *table.Table[models.Category]) *table.Table[models.Category] {
	return t.
		Columns(
			t.Text("name").Sortable().Searchable(),
			t.Text("sort_order").Label("Order").Sortable().Toggleable(true),
			t.Text("slug"),
			t.Text("description").Limit(60).Toggleable(true),
		).
		// Admins with the Reorder ability drag rows to change sort_order
		// (the table-reorder registry item).
		DefaultSort("sort_order").
		Reorderable("sort_order").
		EmptyState("No categories yet", "Create one to group posts by topic.", icon.Tag).
		RecordActions(t.ViewAction(), t.EditAction(), t.DeleteAction())
}
