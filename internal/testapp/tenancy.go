package testapp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	tschema "github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/tenancy"
	"github.com/florinp/tungsten/widget"
)

// Team is the tenant of the "app" panel.
type Team struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Users     []User    `json:"users,omitzero" model:"belongs_to_many,table=team_user"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Project belongs to a team by its team_id column.
type Project struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	Name      string    `json:"name"`
	Logo      *string   `json:"logo"`
	Position  int       `json:"position"`
	Tasks     []Task    `json:"tasks,omitzero" model:"has_many"`
	Tags      []Tag     `json:"tags,omitzero" model:"belongs_to_many,table=project_tag"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Task belongs to a team, and maybe to one of its projects.
type Task struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	ProjectID *int64    `json:"project_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Tag belongs to a team; projects are tagged through project_tag.
type Tag struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Note has no team_id: it belongs to a team through its project.
type Note struct {
	ID        int64     `json:"id"`
	ProjectID int64     `json:"project_id"`
	Project   *Project  `json:"project,omitzero" model:"belongs_to"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Label is shared by every team.
type Label struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TenantMigration creates the tables of the "app" panel.
var TenantMigration = db.Migration{Name: "0007_create_tenant_tables", Run: func(ctx context.Context) error {
	steps := []func() error{
		func() error {
			return schema.Create(ctx, "teams", func(t *schema.Blueprint) {
				t.ID()
				t.String("name")
				t.String("slug").Unique()
				t.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "team_user", func(t *schema.Blueprint) {
				t.ForeignID("team_id")
				t.ForeignID("user_id")
				t.Primary("team_id", "user_id")
			})
		},
		func() error {
			return schema.Create(ctx, "projects", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("team_id")
				t.String("name")
				t.String("logo").Nullable()
				t.Integer("position").Default(0)
				t.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "tasks", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("team_id")
				t.ForeignID("project_id").Nullable()
				t.String("title")
				t.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "tags", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("team_id")
				t.String("name")
				t.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "project_tag", func(t *schema.Blueprint) {
				t.ForeignID("project_id")
				t.ForeignID("tag_id")
				t.Primary("project_id", "tag_id")
			})
		},
		func() error {
			return schema.Create(ctx, "notes", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("project_id")
				t.Text("body")
				t.Timestamps()
			})
		},
		func() error {
			return schema.Create(ctx, "labels", func(t *schema.Blueprint) {
				t.ID()
				t.String("name")
				t.Timestamps()
			})
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}

	return nil
}}

// Teams makes teams.
var Teams = factory.New(func(fake *factory.Faker) Team {
	name := fake.Unique().Word()

	return Team{Name: name, Slug: strings.ToLower(name)}
})

// Projects makes projects; set TeamID.
var Projects = factory.New(func(fake *factory.Faker) Project {
	return Project{Name: fake.Sentence()}
})

// Tasks makes tasks; set TeamID.
var Tasks = factory.New(func(fake *factory.Faker) Task { return Task{Title: fake.Sentence()} })

// Tags makes tags; set TeamID.
var Tags = factory.New(func(fake *factory.Faker) Tag { return Tag{Name: fake.Unique().Word()} })

// Notes makes notes; set ProjectID.
var Notes = factory.New(func(fake *factory.Faker) Note { return Note{Body: fake.Sentence()} })

// Labels makes labels.
var Labels = factory.New(func(fake *factory.Faker) Label { return Label{Name: fake.Unique().Word()} })

// UserTeams lists the teams u is a member of, by name.
func UserTeams(ctx context.Context, u *User) ([]Team, error) {
	return model.Query[Team]().
		WhereIn("id", db.Table("team_user").Select("team_id").Where("user_id", "=", u.ID)).
		OrderBy("name").
		Get(ctx)
}

// TeamTenancy is the "app" panel's tenancy: teams by slug, in the URL's
// path, or on a subdomain of example.test when domain is set.
func TeamTenancy(domain string) *tenancy.Tenancy[User, Team] {
	return tenancy.New(tenancy.Config[User, Team]{
		Domain:   domain,
		RouteKey: "slug",
		Tenants:  UserTeams,
		Register: func(s *tschema.Schema) *tschema.Schema {
			return s.Components(form.TextInput("name").Required(), form.TextInput("slug").Required().Regex(`^[a-z0-9-]+$`))
		},
		OnRegister: func(ctx context.Context, u *User, state tschema.State) (*Team, error) {
			team := Team{Name: state.String("name"), Slug: state.String("slug")}
			if err := model.Create(ctx, &team); err != nil {
				return nil, err
			}
			return &team, model.AttachTo(ctx, &team, "users", u.ID)
		},
		Profile: func(s *tschema.Schema) *tschema.Schema {
			return s.Components(form.TextInput("name").Required(), form.TextInput("slug").Required().Regex(`^[a-z0-9-]+$`))
		},
		SaveProfile: func(ctx context.Context, t *Team, state tschema.State) error {
			return model.Update(ctx, t, db.Values{"name": state.String("name"), "slug": state.String("slug")})
		},
		// Only the team's first member, its owner, edits its settings.
		CanEditProfile: func(ctx context.Context, u *User, t *Team) error {
			first, err := db.Table("team_user").Where("team_id", "=", t.ID).Min[int64](ctx, "user_id")
			if err != nil {
				return err
			}
			if first != u.ID {
				return auth.Deny("")
			}
			return nil
		},
	})
}

// TenantPanel is the "app" panel: projects, notes, labels and a page, per
// team. domain is "" for teams in the URL's path.
func TenantPanel(domain string, plugins ...panel.Plugin) *panel.Panel[User] {
	return panel.New[User]("app").
		UseAppLogin("login").
		Tenancy(TeamTenancy(domain)).
		GlobalSearch().
		Resources(
			resource.New[Project](ProjectResource{}),
			resource.New[Note](NoteResource{}),
			resource.New[Label](LabelResource{}),
		).
		Pages(panel.Page("overview").Title("Overview").Component("app.overview").
			Data(func(ctx context.Context) (any, error) {
				return tenancy.Scope(ctx, model.Query[Project]()).OrderBy("name").Pluck[string](ctx, "name")
			})).
		Dashboard(
			widget.Stats("projects").Stats(func(c widget.Context) ([]widget.Stat, error) {
				n, err := tenancy.Scope(c, model.Query[Project]()).Count(c)
				return []widget.Stat{{Label: "Projects", Value: fmt.Sprint(n)}}, err
			}),
			widget.Table("latest_projects", func(t *table.Table[Project]) *table.Table[Project] {
				return t.Columns(t.Text("name"))
			}),
		).
		Plugins(plugins...).
		DatabaseNotifications()
}

// TagsPlugin adds the tags resource to a panel.
type TagsPlugin struct{}

func (TagsPlugin) ID() string { return "tags" }

func (TagsPlugin) Register(r panel.Registrar) error {
	r.Resources(resource.New[Tag](TagResource{}))

	return nil
}

// ProjectResource is scoped by team_id.
type ProjectResource struct{}

func (ProjectResource) Configure(c *resource.Config) {
	c.RecordTitle = "name"
	c.GlobalSearch = []string{"name"}
}

func (ProjectResource) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(
		// The name is unique within the team.
		form.TextInput("name").Required().Unique().Live(form.OnBlur()),
		form.FileUpload("logo").Directory("logos"),
		layout.Actions(
			action.New("ping").Handle(func(c action.Context) error {
				c.Notify(notify.Success("Pong"))
				return nil
			}),
		),
	)
}

func (ProjectResource) Table(t *table.Table[Project]) *table.Table[Project] {
	return t.
		Columns(t.Text("name").Searchable().Sortable()).
		Reorderable("position").
		RecordActions(t.ViewAction(), t.EditAction(), t.DeleteAction(),
			t.Action("rename").
				Schema(form.TextInput("name").Required()).
				ModalFooterActions(
					action.New("preview").ViewOnly().
						Schema(form.Text("heading").ContentUsing(func(c tschema.Context) (string, error) {
							return c.State.String("heading"), nil
						})).
						FillUsing(func(c action.Context) (tschema.State, error) {
							return tschema.State{"heading": strings.ToUpper(c.Parent.Data.String("name"))}, nil
						}),
				).
				Handle(func(c action.Context, p *Project) error {
					return model.Update(c, p, db.Values{"name": c.Data.String("name")})
				}),
		).
		HeaderActions(t.ExportAction(), t.ImportAction()).
		BulkActions(t.DeleteBulkAction(), t.ExportBulkAction(table.ExportColumn[Project]{Name: "name"}))
}

// HeaderActions adds, on the edit page, a rename action with a nested
// preview, and a wizard that plans a task.
func (ProjectResource) HeaderActions(page resource.PageKind, a *action.Factory[Project]) []action.Any {
	switch page {
	case resource.ListPage:
		return []action.Any{a.CreateAction()}
	case resource.EditPage:
		return []action.Any{
			a.DeleteAction(),
			a.Action("rename").
				Schema(form.TextInput("name").Required()).
				ModalFooterActions(
					action.New("preview").ViewOnly().
						Schema(form.Text("heading").ContentUsing(func(c tschema.Context) (string, error) {
							return c.State.String("heading"), nil
						})).
						FillUsing(func(c action.Context) (tschema.State, error) {
							return tschema.State{"heading": strings.ToUpper(c.Parent.Data.String("name"))}, nil
						}),
				).
				Handle(func(c action.Context, p *Project) error {
					return model.Update(c, p, db.Values{"name": c.Data.String("name")})
				}),
			a.Action("plan").
				Schema(layout.Wizard(
					layout.Step("Task").Schema(form.TextInput("title").Required()),
					layout.Step("Confirm").Schema(form.Toggle("sure")),
				)).
				Handle(func(c action.Context, p *Project) error {
					return model.Create(c, &Task{TeamID: p.TeamID, ProjectID: &p.ID, Title: c.Data.String("title")})
				}),
		}
	}

	return nil
}

func (ProjectResource) Infolist(s *tschema.Schema) *tschema.Schema {
	return s.Components(entry.Text("name"))
}

func (ProjectResource) HeaderWidgets(page resource.PageKind) []widget.Widget {
	if page != resource.ViewPage {
		return nil
	}
	return []widget.Widget{
		widget.Stats("project_tasks").Stats(func(c widget.Context) ([]widget.Stat, error) {
			p, _ := widget.RecordOf[Project](c)
			n, err := model.Query[Task]().Where("project_id", "=", p.ID).Count(c)
			return []widget.Stat{{Label: "Tasks", Value: fmt.Sprint(n)}}, err
		}),
	}
}

func (ProjectResource) FooterWidgets(resource.PageKind) []widget.Widget { return nil }

func (ProjectResource) Relations() []resource.Relation {
	return []resource.Relation{
		resource.Manage[Project, Task]("tasks", TasksRelation{}),
		resource.Manage[Project, Tag]("tags", TagsRelation{}),
	}
}

// TasksRelation manages a project's tasks.
type TasksRelation struct{}

func (TasksRelation) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(form.TextInput("title").Required())
}

func (TasksRelation) Table(t *table.Table[Task]) *table.Table[Task] {
	return t.Columns(t.Text("title").Searchable())
}

func (TasksRelation) ConfigureRelation(c *resource.RelationConfig) { c.RecordTitle = "title" }

// TagsRelation manages a project's tags.
type TagsRelation struct{}

func (TagsRelation) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(form.TextInput("name").Required())
}

func (TagsRelation) Table(t *table.Table[Tag]) *table.Table[Tag] {
	return t.Columns(t.Text("name").Searchable())
}

// NoteResource is scoped through its project.
type NoteResource struct{}

func (NoteResource) Configure(c *resource.Config) {
	c.Tenancy = resource.TenantVia("project.team_id")
	c.RecordTitle = "body"
}

func (NoteResource) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(
		form.Select("project_id").Relationship("project", "name").Searchable().Required(),
		form.Textarea("body").Required(),
	)
}

func (NoteResource) Table(t *table.Table[Note]) *table.Table[Note] {
	return t.Columns(t.Text("body"), t.Text("project.name")).RecordActions(t.EditAction())
}

// LabelResource is shared by every team.
type LabelResource struct{}

func (LabelResource) Configure(c *resource.Config) { c.Tenancy = resource.TenantNone }

func (LabelResource) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(form.TextInput("name").Required())
}

func (LabelResource) Table(t *table.Table[Label]) *table.Table[Label] {
	return t.Columns(t.Text("name"))
}

// TagResource is a plugin's resource, scoped by team_id.
type TagResource struct{}

func (TagResource) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(form.TextInput("name").Required())
}

func (TagResource) Table(t *table.Table[Tag]) *table.Table[Tag] {
	return t.Columns(t.Text("name")).RecordActions(t.EditAction())
}
