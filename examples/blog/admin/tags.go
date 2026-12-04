package admin

import (
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"

	"app/models"
)

// TagResource lists the posts' tags, in modals on its list page. The
// global search finds tags by name.
type TagResource struct{}

func (TagResource) Configure(c *resource.Config) {
	c.Simple = true
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.Tag, Sort: 4}
	c.RecordTitle = "name"
	c.GlobalSearch = []string{"name"}
}

func (TagResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("name").Required().MaxLength(50).Unique())
}

func (TagResource) Table(t *table.Table[models.Tag]) *table.Table[models.Tag] {
	return t.
		Columns(t.Text("name").Sortable().Searchable(), t.DateTime("created_at").Label("Created").Sortable()).
		DefaultSort("name").
		RecordActions(t.EditAction(), t.DeleteAction())
}
