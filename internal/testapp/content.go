package testapp

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/schema"

	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	tschema "github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/wire"
)

// Page has one field of each M12 kind: a rich editor, a markdown editor, a
// code editor and a builder.
type Page struct {
	ID        int64                   `json:"id"`
	Title     string                  `json:"title"`
	Body      string                  `json:"body"`
	Summary   string                  `json:"summary"`
	Config    string                  `json:"config"`
	Content   db.JSON[[]ContentBlock] `json:"content"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`
}

// ContentBlock is one block of a page's builder.
type ContentBlock struct {
	Type string         `json:"type"`
	Data map[string]any `json:"data"`
}

// PagesMigration creates the pages table.
var PagesMigration = db.Migration{Name: "0008_create_pages_table", Run: func(ctx context.Context) error {
	return schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("body").Default("")
		table.Text("summary").Default("")
		table.Text("config").Default("")
		table.JSON("content").Default("[]")
		table.Timestamps()
	})
}}

// Pages makes pages with no content.
var Pages = factory.New(func(fake *factory.Faker) Page {
	return Page{Title: fake.Sentence(), Content: db.NewJSON([]ContentBlock{})}
})

// ContentPanel is a panel with only the pages resource.
func ContentPanel() *panel.Panel[User] {
	return panel.New[User]("admin").UseAppLogin("login").Resources(resource.New[Page](PageResource{}))
}

// PageResource edits pages.
type PageResource struct{}

func (PageResource) Configure(c *resource.Config) { c.RecordTitle = "title" }

func (PageResource) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(
		form.TextInput("title").Required(),
		form.RichEditor("body").Required().MaxLength(50),
		form.MarkdownEditor("summary").MaxLength(500),
		form.CodeEditor("config").Language(wire.CodeJSON),
		form.Builder("content").Collapsible().Cloneable().Blocks(
			form.Block("heading").ItemLabel("text").Schema(
				form.TextInput("text").Required(),
				form.Select("level").Options(form.Option{Value: "h2", Label: "H2"}, form.Option{Value: "h3", Label: "H3"}).Default("h2"),
				// Shown for top-level headings only: the condition reads
				// this block's level.
				form.TextInput("anchor").VisibleWhen(form.Field("level").Eq("h2")),
				// Live inside a block: the hook writes this block's slug.
				form.TextInput("title").Live().AfterStateUpdated(func(c tschema.Context, set tschema.Setter) error {
					set.Value("slug", strings.ToLower(strings.ReplaceAll(c.State.String(c.Scope+".title"), " ", "-")))
					return nil
				}),
				form.TextInput("slug"),
			),
			// The same field name as the heading's, in another block.
			form.Block("paragraph").Schema(form.RichEditor("text").Required()),
			form.Block("links").MaxItems(1).Schema(
				form.Repeater("items").Schema(form.TextInput("url").Required()),
			),
		),
	)
}

func (PageResource) Infolist(s *tschema.Schema) *tschema.Schema {
	return s.Components(
		entry.Text("title"),
		entry.Text("body").HTML(),
		entry.Text("summary").Markdown(),
	)
}

func (PageResource) Table(t *table.Table[Page]) *table.Table[Page] {
	return t.Columns(
		t.Text("title"),
		t.Text("body").HTML(),
		t.Text("summary").Markdown(),
	)
}
