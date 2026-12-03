package admin

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"

	"app/models"
)

type PostResource struct{}

func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.FileText, Sort: 1}
	c.RecordTitle = "title"
}

// NavigationBadge counts the drafts beside Posts in the navigation.
func (PostResource) NavigationBadge(ctx context.Context) (resource.Badge, error) {
	drafts, err := model.Query[models.Post]().Where("status", "=", string(models.PostDraft)).Count(ctx)
	if err != nil || drafts == 0 {
		return resource.Badge{}, err
	}

	return resource.Badge{Text: strconv.Itoa(drafts), Color: theme.Warning, Tooltip: "Drafts"}, nil
}

func (PostResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		layout.Section("Post").Columns(2).Schema(
			// The slug follows the title on create: one request when the
			// title loses focus, not one per keystroke.
			form.TextInput("title").Label(lang.Key("posts.fields.title")).Required().MaxLength(255).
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
			form.Select("status").Options(postStatuses...).Default(string(models.PostDraft)).Required(),
			// Shown, required and saved only for published posts.
			form.DateTimePicker("published_at").Label("Published at").
				VisibleWhen(form.Field("status").Eq(string(models.PostPublished))).
				RequiredWhen(form.Field("status").Eq(string(models.PostPublished))),
			form.Textarea("body").Rows(8).ColumnSpanFull(),
			form.Toggle("featured").HelperText("Featured posts are shown first on the home page."),
		),
	)
}

var postStatuses = []form.Option{
	{Value: string(models.PostDraft), Label: "Draft"},
	{Value: string(models.PostPublished), Label: "Published"},
}

func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Tabs(
			t.Tab("all", "All"),
			t.Tab("drafts", "Drafts").Icon(icon.Pencil).CountBadge().Query(withStatus(models.PostDraft)),
			t.Tab("published", "Published").Icon(icon.Send).CountBadge().Query(withStatus(models.PostPublished)),
			t.Tab("featured", "Featured").Icon(icon.Star).Query(func(_ table.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
				return q.WhereEq("featured", true)
			}),
		).
		Columns(
			t.Text("title").Sortable().Searchable().Wrap().
				Description(func(p models.Post) string { return "/posts/" + p.Slug }),
			t.Badge("status").Sortable().
				FormatUsing(func(p models.Post) string { return statusLabel(p.Status) }).
				Color(func(p models.Post) theme.Color {
					if p.Status == models.PostPublished {
						return theme.Success
					}
					return theme.Gray
				}),
			t.Boolean("featured").Alignment(table.AlignCenter).Toggleable(false),
			t.DateTime("published_at").Label("Published").Since().Sortable().Toggleable(false),
			t.Text("body").Limit(60).Searchable(table.Individually(), table.NotGlobal()).Toggleable(true),
			t.DateTime("created_at").Label("Created").Sortable().Toggleable(true).VisibleFrom("md"),
		).
		Filters(
			t.SelectFilter("status").Options(postStatuses...),
			t.TernaryFilter("featured"),
			t.DateRangeFilter("created_at").Label("Created"),
			t.Filter("published_between").Label("Published between").
				Schema(form.DatePicker("from"), form.DatePicker("until")).
				Query(func(q *model.Builder[models.Post], s schema.State) *model.Builder[models.Post] {
					if from, ok := s.Time("from"); ok {
						q = q.WhereDate("published_at", ">=", from)
					}
					if until, ok := s.Time("until"); ok {
						q = q.WhereDate("published_at", "<=", until)
					}
					return q
				}),
		).
		DefaultSort("-created_at").
		PersistInSession().
		Poll(30*time.Second).
		EmptyState("No posts yet", "Posts you write show up here.", icon.FileText).
		HeaderActions(
			action.New("publish_drafts").Label("Publish all drafts").Icon(icon.Send).
				RequiresConfirmation().
				ModalDescription("Every draft goes live now.").
				Handle(func(c action.Context) error {
					drafts, err := model.Query[models.Post]().WhereEq("status", models.PostDraft).Get(c)
					if err != nil {
						return err
					}
					return publish(c, drafts)
				}).
				SuccessNotification(notify.Success("Drafts published")),
		).
		RecordActions(
			// Edits in a slide-over; its Preview reads the unsaved text.
			t.EditAction().SlideOver().Modal(action.TwoXL).ConfirmClose().ModalFooterActions(preview()),
			changeStatus(t),
			t.DeleteAction(),
		).
		BulkActions(
			t.BulkAction("publish").Icon(icon.Send).Handle(publish).
				SuccessNotification(notify.Success("Published")),
			t.DeleteBulkAction().AuthorizeEach(),
		)
}

// preview shows the post as typed in the edit slide-over, before it is
// saved. It reads the slide-over's state as its parent's data.
func preview() *action.Action {
	return action.New("preview").Icon(icon.Eye).Color(theme.Gray).ViewOnly().ModalHeading("Preview").
		Schema(
			form.Text("headline").Label("Title").ContentUsing(func(c schema.Context) (string, error) {
				return c.State.String("headline"), nil
			}),
			form.Text("text").Label("Body").ContentUsing(func(c schema.Context) (string, error) {
				return c.State.String("text"), nil
			}),
		).
		FillUsing(func(c action.Context) (schema.State, error) {
			return schema.State{
				"headline": c.Parent.Data.String("title"),
				"text":     c.Parent.Data.String("body"),
			}, nil
		})
}

// changeStatus moves a post between draft and published in a modal form.
// A published post needs a publish date.
func changeStatus(t *table.Table[models.Post]) *action.RecordAction[models.Post] {
	return t.Action("change_status").Label("Change status").Icon(icon.Send).Color(theme.Gray).DeepLinkable().
		Modal(action.Medium).
		ModalDescription("Drafts are hidden from readers.").
		Schema(
			form.Select("status").Options(postStatuses...).Required(),
			form.DateTimePicker("published_at").Label("Published at").
				VisibleWhen(form.Field("status").Eq(string(models.PostPublished))).
				RequiredWhen(form.Field("status").Eq(string(models.PostPublished))),
		).
		FillUsing(func(_ action.Context, p *models.Post) (schema.State, error) {
			state := schema.State{"status": string(p.Status)}
			if p.PublishedAt != nil {
				state["published_at"] = p.PublishedAt.UTC().Format(time.RFC3339)
			}
			return state, nil
		}).
		Handle(func(c action.Context, p *models.Post) error {
			values := db.Values{"status": c.Data.String("status"), "published_at": nil}
			if at, ok := c.Data.Time("published_at"); ok && c.Data.String("status") == string(models.PostPublished) {
				values["published_at"] = at.UTC()
			}
			return model.Update(c, p, values)
		}).
		SuccessNotification(notify.Success("Status changed"))
}

// Can keeps featured posts from being deleted: they are on the home page.
func (PostResource) Can(_ resource.Context, a resource.Ability, p *models.Post) error {
	if a == resource.Delete && p != nil && p.Featured {
		return auth.Deny("Unfeature the post before deleting it.")
	}

	return nil
}

func withStatus(status models.PostStatus) func(table.Context, *model.Builder[models.Post]) *model.Builder[models.Post] {
	return func(_ table.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereEq("status", status)
	}
}

func statusLabel(status models.PostStatus) string {
	if status == models.PostPublished {
		return "Published"
	}

	return "Draft"
}

// publish makes drafts published now; published posts keep their date.
func publish(c action.Context, posts []models.Post) error {
	now := date.Now(c).UTC().Truncate(time.Second)
	for i := range posts {
		if posts[i].Status == models.PostPublished {
			continue
		}
		err := model.Update(c, &posts[i], db.Values{"status": models.PostPublished, "published_at": now})
		if err != nil {
			return err
		}
	}

	return nil
}
