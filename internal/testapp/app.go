package testapp

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
)

// Options returns the app's options. Tests run it on an in-memory SQLite
// database.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web: func(route *routing.Router, cfg *config.Config) {
				route.Get("/login", func(r *web.Request) *web.Response {
					return web.Text("login")
				}).Name("login")
			},
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[User]{})
			m.Web.Append(inertia.Middleware{})
		},
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: Migrations,
		Packages:   []laravel.Package{tungsten.New(Panel())},
	}
}

// Panel is the admin panel: posts, for admins only.
func Panel() *panel.Panel[User] {
	return panel.New[User]("admin").
		Brand("Test").
		UseAppLogin("login").
		Access(func(_ context.Context, u *User) error {
			if !u.IsAdmin {
				return auth.Deny("")
			}
			return nil
		}).
		Resources(resource.New[Post](PostResource{}), resource.New[Event](EventResource{}))
}

// PostResource is the posts resource.
type PostResource struct{}

func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.FileText}
	c.RecordTitle = "title"
}

func (PostResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			form.TextInput("title").Required().MaxLength(255).
				Live(form.OnBlur()).
				AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
					if c.State.String("slug") == "" {
						set.Value("slug", slugify(c.State.String("title")))
					}
					return nil
				}),
			form.TextInput("slug").Unique().DisabledOn(schema.Edit),
			form.Select("status").Options(
				form.Option{Value: "draft", Label: "Draft"},
				form.Option{Value: "published", Label: "Published"},
			).Default("draft").Required(),
			form.DateTimePicker("published_at").
				VisibleWhen(form.Field("status").Eq("published")).
				RequiredWhen(form.Field("status").Eq("published")),
			form.Textarea("body").Rows(6).ColumnSpanFull(),
			form.Toggle("featured"),
		),
		layout.Tabs(
			layout.Tab("Links").Schema(
				form.Repeater("links").Schema(
					form.Select("kind").Options(
						form.Option{Value: "web", Label: "Web"},
						form.Option{Value: "note", Label: "Note"},
					).Default("web").Required(),
					form.TextInput("label").Required(),
					form.TextInput("url").URL().
						VisibleWhen(form.Field("kind").Eq("web")).
						RequiredWhen(form.Field("kind").Eq("web")),
					form.Select("icon").DependsOn("kind").OptionsFrom(func(c schema.Context) ([]form.Option, error) {
						if c.State.String(c.Scope+".kind") == "web" {
							return []form.Option{{Value: "globe", Label: "Globe"}}, nil
						}
						return []form.Option{{Value: "pencil", Label: "Pencil"}}, nil
					}),
				).MaxItems(3),
			),
			layout.Tab("Meta").Schema(
				form.TagsInput("tags"),
				form.Repeater("aliases").Simple(form.TextInput("alias").Required()),
			),
		),
	)
}

// slugify turns a title into a URL slug.
func slugify(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		switch {
		case 'a' <= r && r <= 'z', '0' <= r && r <= '9':
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}

	return strings.TrimSuffix(b.String(), "-")
}

func (PostResource) Table(t *table.Table[Post]) *table.Table[Post] {
	return t.
		Columns(
			t.Text("title").Sortable(),
			t.Text("status").Sortable(),
			t.Text("featured"),
		).
		DefaultSort("-created_at").
		RecordActions(t.EditAction(), t.DeleteAction())
}

// Can locks posts whose status is "locked": nobody may edit or delete them.
func (PostResource) Can(_ resource.Context, a resource.Ability, p *Post) error {
	if (a == resource.Update || a == resource.Delete) && p != nil && p.Status == "locked" {
		return auth.Deny("This post is locked.")
	}

	return nil
}

// EventResource creates events through a wizard.
type EventResource struct{}

func (EventResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Wizard(
			layout.Step("Details").Schema(
				form.TextInput("name").Required(),
			),
			layout.Step("Schedule").Schema(
				form.DateTimePicker("starts_at").Required(),
				form.DateTimePicker("ends_at").Required().After("starts_at"),
			),
		),
	)
}

func (EventResource) Table(t *table.Table[Event]) *table.Table[Event] {
	return t.Columns(t.Text("name").Sortable())
}
