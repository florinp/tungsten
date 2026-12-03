package admin

import (
	"go.laravel.com/str"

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
			// The slug follows the title on create: one request when the
			// title loses focus, not one per keystroke.
			form.TextInput("title").Required().MaxLength(255).
				Live(form.OnBlur()).
				AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
					if c.Operation == schema.Create {
						set.Value("slug", str.Slug(c.State.String("title")))
					}
					return nil
				}),
			form.TextInput("slug").Required().MaxLength(255).Unique().
				Regex(`^[a-z0-9]+(?:-[a-z0-9]+)*$`).
				ValidationMessage("regex", "The slug may only hold lowercase letters, digits and dashes.").
				Prefix("/posts/"),
			form.Select("status").Options(
				form.Option{Value: string(models.PostDraft), Label: "Draft"},
				form.Option{Value: string(models.PostPublished), Label: "Published"},
			).Default(string(models.PostDraft)).Required(),
			// Shown, required and saved only for published posts.
			form.DateTimePicker("published_at").Label("Published at").
				VisibleWhen(form.Field("status").Eq(string(models.PostPublished))).
				RequiredWhen(form.Field("status").Eq(string(models.PostPublished))),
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
