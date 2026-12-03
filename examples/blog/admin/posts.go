package admin

import (
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"

	"app/models"
)

type PostResource struct{}

func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.FileText, Sort: 1}
	c.RecordTitle = "title"
}

func (PostResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			form.TextInput("title").Required().MaxLength(255),
			form.Select("status").Options(
				form.Option{Value: string(models.PostDraft), Label: "Draft"},
				form.Option{Value: string(models.PostPublished), Label: "Published"},
			).Default(string(models.PostDraft)).Required(),
			form.Textarea("body").Rows(8).ColumnSpanFull(),
			form.Toggle("featured").HelperText("Featured posts are shown first on the home page."),
		),
	)
}

func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Columns(
			t.Text("title").Sortable(),
			t.Text("status").Sortable().FormatUsing(func(p models.Post) string {
				if p.Status == models.PostPublished {
					return "Published"
				}
				return "Draft"
			}),
			t.Text("featured"),
			t.Text("created_at").Label("Created").Sortable().FormatUsing(func(p models.Post) string {
				return p.CreatedAt.Format("Jan 2, 2006 15:04")
			}),
		).
		DefaultSort("-created_at").
		RecordActions(t.EditAction(), t.DeleteAction())
}
