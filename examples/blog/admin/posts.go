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
	"github.com/florinp/tungsten/widget"

	"app/models"
)

type PostResource struct{}

func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.FileText, Sort: 1}
	c.RecordTitle = "title"
	// The global search (Cmd+K) finds posts by title, slug or author.
	c.GlobalSearch = []string{"title", "slug", "author.name"}
}

// GlobalSearchDetails shows each search result's author and status.
func (PostResource) GlobalSearchDetails(_ resource.Context, p models.Post) []resource.Detail {
	details := []resource.Detail{{Label: "Status", Value: statusLabel(p.Status)}}
	if p.Author != nil {
		details = append(details, resource.Detail{Label: "Author", Value: p.Author.Name})
	}

	return details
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
			// Required and saved only for published posts. A draft shows it
			// disabled, not hidden, so the Status row is never half empty.
			form.DateTimePicker("published_at").Label("Published at").
				DisabledWhen(form.Field("status").Ne(string(models.PostPublished))).
				RequiredWhen(form.Field("status").Eq(string(models.PostPublished))),
			// Markdown, rendered and sanitized on the server where it is shown.
			form.MarkdownEditor("body").Rows(12).ColumnSpanFull(),
			form.Toggle("featured").HelperText("Featured posts are shown first on the home page."),
		),
		layout.Section("Details").Columns(2).Schema(
			// Searched on the server as the user types: there may be many
			// users, and only admins write posts.
			form.Select("author_id").Label("Author").Relationship("author", "name").Searchable().
				RelationshipQuery(func(_ context.Context, q *db.Query) *db.Query { return q.Where("users.is_admin", "=", true) }),
			form.Select("tags").Relationship("tags", "name").Multiple().Searchable(),
			form.FileUpload("cover").Image().Directory("covers").MaxSize(2048).
				Openable().ColumnSpanFull(),
		),
		form.Repeater("comments").RelationshipOf[models.Comment]("comments").OrderColumn("position").
			ItemLabel("author").Collapsible().Grid(2).
			Schema(
				form.TextInput("author").Required().MaxLength(100),
				form.Toggle("approved"),
				form.Textarea("body").Required().ColumnSpanFull(),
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
			// Every tab counts its posts, so the counts read alike.
			t.Tab("all", "All").CountBadge(),
			t.Tab("drafts", "Drafts").Icon(icon.Pencil).CountBadge().Query(withStatus(models.PostDraft)),
			t.Tab("published", "Published").Icon(icon.Send).CountBadge().Query(withStatus(models.PostPublished)),
			t.Tab("featured", "Featured").Icon(icon.Star).CountBadge().Query(func(_ table.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
				return q.WhereEq("featured", true)
			}),
		).
		Columns(
			t.Text("title").Sortable().Searchable().Wrap().
				Description(func(p models.Post) string { return "/posts/" + p.Slug }),
			t.Text("author.name").Label("Author").Sortable().Searchable().Toggleable(false),
			// Tags are badges, as on the post's page.
			t.Badge("tags.name").Label("Tags").Color(func(models.Post) theme.Color { return theme.Info }).Toggleable(false).VisibleFrom("lg"),
			t.Count("comments").Sortable().Toggleable(false),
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
			// Summaries under the table: for the page and for every post
			// the filters match, computed in SQL.
			t.Text("views").Sortable().Alignment(table.AlignEnd).Toggleable(false).
				Summarize(table.Sum(), table.Average().Decimals(0), table.Range()),
			t.Text("body").Markdown().Limit(60).Searchable(table.Individually(), table.NotGlobal()).Toggleable(true),
			t.DateTime("created_at").Label("Created").Sortable().Toggleable(true).VisibleFrom("md"),
		).
		Filters(
			t.SelectFilter("status").Options(postStatuses...),
			t.TernaryFilter("featured"),
			t.DateRangeFilter("created_at").Label("Created"),
			// Nested "and" and "or" rules, checked on the server against
			// these constraints.
			t.QueryBuilderFilter("advanced").Label("Advanced").Constraints(
				table.TextConstraint("title"),
				table.TextConstraint("author.name").Label("Author"),
				table.NumberConstraint("views").Integer(),
				table.DateConstraint("published_at").Label("Published").Nullable(),
				table.BooleanConstraint("featured"),
				table.SelectConstraint("status").Options(postStatuses...),
				table.RelationshipConstraint("comments"),
				table.RelationshipConstraint("tags").RelatedBy("name").Multiple().OptionsUsing(tagNames),
			),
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
		// Group by status or by publication day; groups collapse.
		Groups(
			t.Group("status"),
			t.Group("published_at").Label("Published day").Date(),
			t.Group("author.name").Label("Author"),
		).
		PersistInSession().
		// The header stats count what the list shows.
		ExposeToWidgets().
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
			// Exports and imports run on the queue, a chunk per job, and
			// report through the bell (ADR-007, ADR-014).
			t.ExportAction(),
			t.ImportAction(
				action.ImportColumn{Name: "title"},
				action.ImportColumn{Name: "slug"},
				action.ImportColumn{Name: "status"},
				action.ImportColumn{Name: "body"},
			),
			notifyMe(),
		).
		RecordActions(
			t.ViewAction(),
			// Edits in a slide-over; its Preview reads the unsaved text.
			t.EditAction().SlideOver().Modal(action.TwoXL).ConfirmClose().ModalFooterActions(preview()),
			changeStatus(t),
			t.DeleteAction(),
		).
		BulkActions(
			t.BulkAction("publish").Icon(icon.Send).Handle(publish).
				SuccessNotification(notify.Success("Published")),
			t.ExportBulkAction(),
			t.DeleteBulkAction().AuthorizeEach(),
		)
}

// notifyMe sends the signed-in admin a database notification, to show the
// bell: it lands in the sheet, and the count goes up on the next poll.
func notifyMe() *action.Action {
	return action.New("notify_me").Label("Send me a notification").Icon(icon.Bell).Color(theme.Gray).
		Handle(func(c action.Context) error {
			return notify.Send(c, auth.User[models.User](c),
				notify.Info("Hello from the blog").Body("Database notifications show up behind the bell."))
		}).
		SuccessNotification(notify.Success("Notification sent"))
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

// HeaderWidgets shows post counts above the list: the posts the list
// shows, with its search, filters and tab (the table calls
// ExposeToWidgets), then all drafts, published and featured posts. The
// edit and view pages have none.
func (PostResource) HeaderWidgets(page resource.PageKind) []widget.Widget {
	if page != resource.ListPage {
		return nil
	}

	return []widget.Widget{
		widget.Stats("post_stats").Columns(4).Stats(func(c widget.Context) ([]widget.Stat, error) {
			var stats []widget.Stat
			if q, ok := resource.QueryFor[models.Post](c); ok {
				n, err := q.Count(c)
				if err != nil {
					return nil, err
				}
				stats = append(stats, widget.Stat{Label: "Shown", Value: strconv.Itoa(n), Icon: icon.Eye})
			}
			for _, tab := range []struct {
				label  lang.Text
				status models.PostStatus
			}{{"Drafts", models.PostDraft}, {"Published", models.PostPublished}} {
				n, err := model.Query[models.Post]().WhereEq("status", tab.status).Count(c)
				if err != nil {
					return nil, err
				}
				stats = append(stats, widget.Stat{Label: tab.label, Value: strconv.Itoa(n)})
			}
			featured, err := model.Query[models.Post]().WhereEq("featured", true).Count(c)
			if err != nil {
				return nil, err
			}
			return append(stats, widget.Stat{Label: "Featured", Value: strconv.Itoa(featured), Icon: icon.Star}), nil
		}),
	}
}

func (PostResource) FooterWidgets(resource.PageKind) []widget.Widget { return nil }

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

// Relations lists the post's comments and tags under its edit form.
func (PostResource) Relations() []resource.Relation {
	return []resource.Relation{
		resource.Manage[models.Post, models.Comment]("comments", CommentsRelation{}),
		resource.Manage[models.Post, models.Tag]("tags", TagsRelation{}),
	}
}

// CommentsRelation manages a post's comments. A comment moves to another
// post through Dissociate here and Associate there.
type CommentsRelation struct{}

func (CommentsRelation) ConfigureRelation(c *resource.RelationConfig) { c.RecordTitle = "author" }

func (CommentsRelation) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("author").Required().MaxLength(100),
		form.Toggle("approved"),
		form.Textarea("body").Required(),
	)
}

func (CommentsRelation) Table(t *table.Table[models.Comment]) *table.Table[models.Comment] {
	return t.
		Columns(
			t.Text("author").Searchable().Sortable(),
			t.Text("body").Limit(80).Searchable(),
			t.Boolean("approved").Alignment(table.AlignCenter),
		).
		EmptyState("No comments yet", "Comments readers leave on the post show up here.", icon.MessageSquare).
		DefaultSort("position")
}

// TagsRelation manages a post's tags: attach existing tags, or create one.
type TagsRelation struct{}

func (TagsRelation) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("name").Required().MaxLength(50))
}

func (TagsRelation) Table(t *table.Table[models.Tag]) *table.Table[models.Tag] {
	return t.Columns(t.Text("name").Searchable().Sortable()).DefaultSort("name")
}

// tagNames are the tags, for the advanced filter's "is related to".
func tagNames(ctx context.Context) ([]form.Option, error) {
	tags, err := model.Query[models.Tag]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	options := make([]form.Option, len(tags))
	for i, tag := range tags {
		options[i] = form.Option{Value: tag.Name, Label: lang.Text(tag.Name)}
	}

	return options, nil
}
