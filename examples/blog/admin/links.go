package admin

import (
	"cmp"
	"context"
	"os"
	"strconv"

	"go.laravel.com/config"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/wire"

	"app/models"
)

// LinkResource lists and edits the link service's links (services/linkapi)
// over HTTP: a resource whose records are not in the blog's database.
type LinkResource struct{}

// Source is the link service's API. LINKS_API_URL points it elsewhere;
// by default it is the blog's own demo service at /api/demo/links.
func (LinkResource) Source() data.Source[models.Link] {
	return &HTTPSource[models.Link]{
		Base: func(ctx context.Context) string {
			return cmp.Or(os.Getenv("LINKS_API_URL"), config.From(ctx).App.URL+"/api/demo/links")
		},
		KeyOf:    func(l models.Link) string { return strconv.FormatInt(l.ID, 10) },
		Supports: data.Supports{Sorts: []string{"title", "clicks"}, Searches: []string{"title"}, Filters: []string{"tag"}},
	}
}

func (LinkResource) Configure(c *resource.Config) {
	c.RecordTitle = "title"
	c.Navigation = resource.Nav{Group: "Examples", Icon: icon.Link}
}

func (LinkResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("title").Required().MaxLength(120),
		form.TextInput("url").Label("URL").Required().URL(),
		form.Select("tag").Options(tagOptions...).Required(),
	)
}

var tagOptions = []form.Option{{Value: "go", Label: "Go"}, {Value: "php", Label: "PHP"}, {Value: "ui", Label: "UI"}}

func (LinkResource) Table(t *table.Table[models.Link]) *table.Table[models.Link] {
	return t.Columns(
		t.Text("title").Searchable().Sortable(),
		t.Text("url").Label("URL"),
		t.Badge("tag"),
		t.Text("clicks").Alignment(wire.AlignEnd).Sortable(),
	).Filters(
		t.SelectFilter("tag").Options(tagOptions...),
	).DefaultSort("-clicks").
		RecordActions(t.EditAction(), t.DeleteAction()).
		BulkActions(t.DeleteBulkAction())
}
