package testapp

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/florinp/tungsten"
	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/notify"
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
		BulkLimit(20).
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
	statuses := []form.Option{{Value: "draft", Label: "Draft"}, {Value: "published", Label: "Published"}, {Value: "locked", Label: "Locked"}}
	byStatus := func(status string) func(table.Context, *model.Builder[Post]) *model.Builder[Post] {
		return func(_ table.Context, q *model.Builder[Post]) *model.Builder[Post] { return q.WhereEq("status", status) }
	}

	return t.
		Tabs(
			t.Tab("all", "All"),
			t.Tab("drafts", "Drafts").Query(byStatus("draft")).CountBadge(),
			t.Tab("published", "Published").Query(byStatus("published")).CountBadge(),
		).
		Columns(
			t.Text("title").Sortable().Searchable(),
			t.Text("status").Sortable(),
			t.Text("featured"),
			t.Text("slug").Searchable(),
			t.Text("body").Searchable(table.Individually(), table.NotGlobal()).Toggleable(true),
		).
		Filters(
			t.SelectFilter("status").Multiple().Options(statuses...),
			t.TernaryFilter("featured"),
			t.DateRangeFilter("published_at"),
			t.Filter("title_starts").Schema(form.TextInput("prefix")).
				Query(func(q *model.Builder[Post], s schema.State) *model.Builder[Post] {
					return q.WhereLike("title", s.String("prefix")+"%", false)
				}),
		).
		DefaultSort("-created_at").
		PersistInSession().
		RecordActions(t.EditAction(), t.DeleteAction()).
		HeaderActions(
			action.New("feature_drafts").RequiresConfirmation().
				Handle(func(c action.Context) error {
					drafts, err := model.Query[Post]().WhereEq("status", "draft").Get(c)
					if err != nil {
						return err
					}
					return feature(c, drafts)
				}).
				SuccessNotification(notify.Success("Drafts featured")),
			action.New("never").VisibleUsing(func(action.Context) bool { return false }).
				Handle(func(action.Context) error { return nil }),
		).
		BulkActions(
			t.DeleteBulkAction().AuthorizeEach(),
			t.BulkAction("feature").Handle(feature).Chunked(2),
		)
}

func feature(c action.Context, posts []Post) error {
	for i := range posts {
		if err := model.Update(c, &posts[i], db.Values{"featured": true}); err != nil {
			return err
		}
	}

	return nil
}

// Query leaves hidden posts out of every list, lookup and action.
func (PostResource) Query(_ context.Context, q *model.Builder[Post]) *model.Builder[Post] {
	return q.WhereNe("status", "hidden")
}

// Can locks posts whose status is "locked": nobody may edit or delete them.
// The read-only admin may not delete in bulk.
func (PostResource) Can(c resource.Context, a resource.Ability, p *Post) error {
	if (a == resource.Update || a == resource.Delete) && p != nil && p.Status == "locked" {
		return auth.Deny("This post is locked.")
	}
	if u := auth.User[User](c); a == resource.DeleteAny && u != nil && u.Email == ReadOnlyEmail {
		return auth.Deny("You may not delete posts in bulk.")
	}

	return nil
}

// ReadOnlyEmail is the email of an admin who may not delete posts in bulk.
const ReadOnlyEmail = "readonly@example.com"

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
	return t.
		Columns(t.Text("name").Sortable()).
		Pagination(table.Simple).
		Poll(5*time.Second).
		EmptyState("No events", "Create an event to see it here.", icon.Calendar)
}
