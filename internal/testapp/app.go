package testapp

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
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
	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/widget"
)

//go:embed views
var files embed.FS

// views holds the Inertia root view, for full page loads.
var views, _ = fs.Sub(files, "views")

// Options returns the app's options. Tests run it on an in-memory SQLite
// database.
func Options() laravel.Options { return OptionsWith(Panel()) }

// OptionsWith returns the app's options with panels instead of Panel.
func OptionsWith(panels ...panel.Any) laravel.Options {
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
		Views:      views,
		Packages:   []laravel.Package{tungsten.New(panels...)},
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
		Resources(resource.New[Post](PostResource{}), resource.New[Event](EventResource{}), resource.New[Category](CategoryResource{}), resource.New[Article](ArticleResource{})).
		Dashboard(Widgets()...).
		DatabaseNotifications()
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
		// Actions placed in the form; only saved posts can be retitled.
		layout.Actions(
			action.New("retitle").
				VisibleUsing(func(c action.Context) bool { return c.Record != nil }).
				Schema(form.TextInput("new_title").Required()).
				Handle(func(c action.Context) error {
					return model.Update(c, c.Record.(*Post), db.Values{"title": c.Data.String("new_title")})
				}),
		).Alignment(layout.End),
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
		RecordActions(t.EditAction(), t.DeleteAction(), revise(t), check(t),
			t.Action("change_status").SlideOver().DeepLinkable().
				Schema(
					form.Select("status").Options(
						form.Option{Value: "draft", Label: "Draft"},
						form.Option{Value: "published", Label: "Published"},
					).Required(),
					form.Textarea("reason").Required().MinLength(5),
				).
				FillUsing(func(_ action.Context, p *Post) (schema.State, error) {
					return schema.State{"status": p.Status}, nil
				}).
				VisibleUsing(func(p Post) bool { return p.Status != "published" }).
				Handle(func(c action.Context, p *Post) error {
					return model.Update(c, p, db.Values{"status": c.Data.String("status")})
				}).
				SuccessNotification(notify.Success("Status changed")),
		).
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

// revise edits a post's title and body in a modal. Its footer offers a
// preview of the unsaved text, which reads the modal's state as its
// parent's, and a "publish now" that closes both modals.
func revise(t *table.Table[Post]) *action.RecordAction[Post] {
	return t.Action("revise").
		Schema(form.TextInput("title").Required(), form.Textarea("body")).
		FillUsing(func(_ action.Context, p *Post) (schema.State, error) {
			return schema.State{"title": p.Title, "body": p.Body}, nil
		}).
		ModalFooterActions(
			action.New("preview").ViewOnly().
				Schema(form.Text("heading").ContentUsing(func(c schema.Context) (string, error) {
					return c.State.String("heading"), nil
				})).
				FillUsing(func(c action.Context) (schema.State, error) {
					return schema.State{"heading": strings.ToUpper(c.Parent.Data.String("title"))}, nil
				}),
			t.Action("publish_now").RequiresConfirmation().
				Handle(func(c action.Context, p *Post) error {
					c.CancelParents()
					return model.Update(c, p, db.Values{"status": "published", "title": c.Parent.Data.String("title")})
				}),
			t.Action("never").VisibleUsing(func(Post) bool { return false }).
				Handle(func(action.Context, *Post) error { return nil }),
		).
		Handle(func(c action.Context, p *Post) error {
			return model.Update(c, p, db.Values{"title": c.Data.String("title"), "body": c.Data.String("body")})
		}).
		SuccessNotification(notify.Success("Revised"))
}

// check runs a control-flow path chosen by its "code" field, to test Halt,
// Cancel, failures and redirects.
func check(t *table.Table[Post]) *action.RecordAction[Post] {
	return t.Action("check").
		Schema(form.TextInput("code")).
		FailureNotification(notify.Danger("Check failed")).
		Handle(func(c action.Context, p *Post) error {
			if err := model.Update(c, p, db.Values{"title": "Checked"}); err != nil {
				return err
			}
			switch c.Data.String("code") {
			case "halt":
				c.Notify(notify.Warning("Halted"))
				return c.Halt()
			case "commit":
				return c.Halt(action.Commit)
			case "cancel":
				return c.Cancel()
			case "fail":
				return errors.New("check: boom")
			case "redirect":
				c.Redirect("/admin/events")
			}
			return nil
		})
}

// HeaderActions adds an announcement to the list page and a feature button
// to the edit page, beside the default Create and Delete.
func (PostResource) HeaderActions(page resource.PageKind, a *action.Factory[Post]) []action.Any {
	switch page {
	case resource.ListPage:
		return []action.Any{
			a.CreateAction(),
			a.PageAction("announce").RateLimit(2).
				Schema(form.TextInput("message").Required()).
				Handle(func(c action.Context) error {
					c.Notify(notify.Success(lang.Text("Announced: " + c.Data.String("message"))))
					return nil
				}),
		}
	case resource.EditPage:
		return []action.Any{
			a.DeleteAction(),
			a.Action("feature").RequiresConfirmation().
				VisibleUsing(func(p Post) bool { return !p.Featured }).
				Handle(func(c action.Context, p *Post) error {
					return model.Update(c, p, db.Values{"featured": true})
				}),
			a.Action("note").
				Schema(form.Textarea("note").Required()).
				Handle(func(c action.Context, p *Post) error {
					c.Notify(notify.Success(lang.Text("Noted: " + c.Data.String("note"))))
					return nil
				}),
			a.PageAction("never").VisibleUsing(func(action.Context) bool { return false }).
				Handle(func(action.Context) error { return nil }),
		}
	}

	return nil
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
		HeaderActions(
			// Plans an event through a wizard in a modal.
			action.New("plan").
				Schema(layout.Wizard(
					layout.Step("Details").Schema(form.TextInput("name").Required()),
					layout.Step("Schedule").Schema(
						form.DateTimePicker("starts_at").Required(),
						form.DateTimePicker("ends_at").Required().After("starts_at"),
					),
				)).
				Handle(func(c action.Context) error {
					starts, _ := c.Data.Time("starts_at")
					ends, _ := c.Data.Time("ends_at")
					return model.Create(c, &Event{Name: c.Data.String("name"), StartsAt: starts, EndsAt: ends})
				}),
		).
		Pagination(table.Simple).
		Poll(5*time.Second).
		EmptyState("No events", "Create an event to see it here.", icon.Calendar)
}

// CategoryResource is a simple resource: a list page, with create, edit
// and view in modals.
type CategoryResource struct{}

func (CategoryResource) Configure(c *resource.Config) {
	c.Simple = true
	c.Slug = "categories"
	c.PluralLabel = "Categories"
	c.RecordTitle = "name"
}

func (CategoryResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("name").Required().Unique().
			Live(form.OnBlur()).
			AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
				set.Value("slug", slugify(c.State.String("name")))
				return nil
			}),
		form.TextInput("slug").Required(),
		form.Textarea("description"),
	)
}

// Table exports and imports categories, and describes them with a queued
// bulk action, to test queued actions.
func (CategoryResource) Table(t *table.Table[Category]) *table.Table[Category] {
	return t.
		Columns(t.Text("name").Sortable().Searchable(), t.Text("slug")).
		PersistSearchInSession().
		RecordActions(t.ViewAction(), t.EditAction(), t.DeleteAction()).
		HeaderActions(
			t.ExportAction().Chunked(CategoryChunk),
			t.ImportAction().Chunked(CategoryChunk),
		).
		BulkActions(
			t.ExportBulkAction(
				table.ExportColumn[Category]{Name: "name"},
				table.ExportColumn[Category]{Name: "shout", Label: "Shout", Value: func(c Category) string { return strings.ToUpper(c.Name) }},
			).Chunked(CategoryChunk),
			t.BulkAction("describe").
				Handle(func(c action.Context, cats []Category) error {
					for i := range cats {
						if err := model.Update(c, &cats[i], db.Values{"description": "described"}); err != nil {
							return err
						}
					}
					return nil
				}).
				Queued().Chunked(CategoryChunk),
		)
}

// CategoryChunk is the chunk size of the categories' queued actions, small
// so tests cross chunk boundaries.
const CategoryChunk = 3

// ArticleResource has relationship fields, file uploads, relation columns
// and relation managers.
type ArticleResource struct{}

func (ArticleResource) Configure(c *resource.Config) { c.RecordTitle = "title" }

func (ArticleResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("title").Required(),
		// Only admins may write articles.
		form.Select("author_id").Relationship("author", "name").Searchable().
			RelationshipQuery(func(_ context.Context, q *db.Query) *db.Query { return q.Where("users.is_admin", "=", true) }),
		// The posts resource hides hidden posts, so they can't be chosen.
		form.Select("post_id").Relationship("post", "title").Searchable().
			HiddenWhen(form.Field("title").Eq("secret")),
		form.CheckboxList("categories").Relationship("categories", "name"),
		form.Repeater("comments").RelationshipOf[Comment]("comments").OrderColumn("position").
			Schema(form.TextInput("body").Required()),
		form.FileUpload("cover").Image().Directory("covers").
			HiddenWhen(form.Field("title").Eq("secret")),
		form.FileUpload("gallery").Multiple().Reorderable().MaxSize(64).Directory("gallery"),
	)
}

func (ArticleResource) Table(t *table.Table[Article]) *table.Table[Article] {
	return t.
		Columns(
			t.Text("title").Searchable().Sortable(),
			t.Text("author.name").Label("Author").Searchable().Sortable(),
			t.Text("categories.name").Label("Categories"),
			t.Count("comments").Sortable(),
		).
		RecordActions(t.ViewAction(), t.EditAction())
}

// Infolist shows an article on its view page, with its relationships
// loaded for the entries that read them.
func (ArticleResource) Infolist(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Article").Columns(2).Schema(
			entry.Text("title").Copyable(),
			entry.Text("author.name").Label("Author").Placeholder("Nobody"),
			entry.Badge("categories.name").Label("Categories").Color(theme.Info),
			entry.Text("comments_count").Label("Comments"),
			entry.Image("cover").Disk(""),
			// Settled on the server: only secret articles show it.
			entry.Text("secret").StateFrom(func(schema.Context) (any, error) { return "classified", nil }).
				VisibleWhen(form.Field("title").Eq("secret")),
		),
		entry.Repeatable("comments").Schema(entry.Text("body")),
		layout.Actions(
			action.New("ping").Handle(func(c action.Context) error {
				c.Notify(notify.Success("Pong"))
				return nil
			}),
		),
	)
}

// HeaderWidgets shows the article's comment count above its view page.
func (ArticleResource) HeaderWidgets(page resource.PageKind) []widget.Widget {
	if page != resource.ViewPage {
		return nil
	}
	return []widget.Widget{
		widget.Stats("article_stats").Stats(func(c widget.Context) ([]widget.Stat, error) {
			a, _ := widget.RecordOf[Article](c)
			n, err := model.Query[Comment]().Where("article_id", "=", a.ID).Count(c)
			if err != nil {
				return nil, err
			}
			return []widget.Stat{{Label: "Comments", Value: fmt.Sprint(n)}}, nil
		}),
	}
}

func (ArticleResource) FooterWidgets(resource.PageKind) []widget.Widget { return nil }

func (ArticleResource) Relations() []resource.Relation {
	return []resource.Relation{
		resource.Manage[Article, Comment]("comments", CommentsRelation{}),
		resource.Manage[Article, Category]("categories", CategoriesRelation{}),
	}
}

// CommentsRelation manages an article's comments. Deleting is refused. Its
// infolist adds View to the default row actions.
type CommentsRelation struct{}

func (CommentsRelation) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("body").Required())
}

func (CommentsRelation) Table(t *table.Table[Comment]) *table.Table[Comment] {
	return t.Columns(t.Text("body").Searchable())
}

func (CommentsRelation) Infolist(s *schema.Schema) *schema.Schema {
	return s.Components(entry.Text("body"), entry.Text("position").Numeric(0))
}

func (CommentsRelation) ConfigureRelation(c *resource.RelationConfig) { c.RecordTitle = "body" }

func (CommentsRelation) Can(_ resource.Context, a resource.Ability, _ *Comment) error {
	if a == resource.Delete || a == resource.DeleteAny {
		return auth.Deny("")
	}
	return nil
}

// CategoriesRelation manages an article's categories.
type CategoriesRelation struct{}

func (CategoriesRelation) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("name").Required(), form.TextInput("slug").Required())
}

func (CategoriesRelation) Table(t *table.Table[Category]) *table.Table[Category] {
	return t.Columns(t.Text("name").Searchable().Sortable())
}

// NewExportPanel is an admin panel with only the categories, exported in
// the default chunks, for the export of many rows.
func NewExportPanel() *panel.Panel[User] {
	return panel.New[User]("admin").
		UseAppLogin("login").
		Resources(resource.New[Category](bigCategories{})).
		DatabaseNotifications()
}

// PanelWithoutNotifications has queued actions but no bell, which Check
// refuses.
func PanelWithoutNotifications() *panel.Panel[User] {
	return panel.New[User]("admin").
		UseAppLogin("login").
		Resources(resource.New[Category](CategoryResource{}))
}

// bigCategories exports categories in the default chunks.
type bigCategories struct{ CategoryResource }

func (bigCategories) Table(t *table.Table[Category]) *table.Table[Category] {
	return t.Columns(t.Text("name").Sortable(), t.Text("slug")).HeaderActions(t.ExportAction())
}
