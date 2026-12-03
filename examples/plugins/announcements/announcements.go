// Package announcements is an example Tungsten plugin. It adds an
// Announcements resource to a panel, and a banner at the top of every
// page that shows the active announcements. It ships Go (this package), a
// migration (Boot) and registry items (registry.json), and installs into
// an app with two commands:
//
//	go get github.com/florinp/tungsten/examples/plugins/announcements
//	laravel tungsten:plugin @announcements=<registry URL>/{name}.json @announcements/banner
//
// Then the app adds it to a panel and registers its components:
//
//	panel.New[models.User]("admin").Plugins(announcements.New().NavigationGroup("Content"))
package announcements

import (
	"context"
	"embed"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/hook"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/plugin"
	"github.com/florinp/tungsten/resource"
	tschema "github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// ID is the plugin's ID.
const ID = "announcements"

// BannerKey is the key the banner's React component is registered under,
// by the registry item's register.ts.
const BannerKey = "announcements.banner"

// Announcement is a message shown above every page of the panel while it
// is active.
type Announcement struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Level     string    `json:"level"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Plugin is the announcements plugin. Make one with New.
type Plugin struct {
	group  string
	sort   int
	banner bool
}

var (
	_ plugin.Plugin = (*Plugin)(nil)
	_ plugin.Booter = (*Plugin)(nil)
)

// New returns the plugin, with the banner on.
func New() *Plugin { return &Plugin{banner: true} }

// NavigationGroup puts the resource in the navigation group name.
func (p *Plugin) NavigationGroup(name string) *Plugin {
	p.group = name

	return p
}

// NavigationSort orders the resource within its group; lower comes first.
func (p *Plugin) NavigationSort(n int) *Plugin {
	p.sort = n

	return p
}

// WithoutBanner leaves the banner out; the resource stays.
func (p *Plugin) WithoutBanner() *Plugin {
	p.banner = false

	return p
}

// ID returns "announcements".
func (*Plugin) ID() string { return ID }

// Register adds the resource, the banner and the plugin's strings.
func (p *Plugin) Register(r panel.Registrar) error {
	r.Resources(resource.New[Announcement](announcementResource{group: p.group, sort: p.sort})).
		Translations(translations)
	if p.banner {
		r.RenderHook(hook.ContentStart, layout.Custom(BannerKey).PropsUsing(banner))
	}

	return nil
}

// Boot adds the plugin's migration to the app.
func (*Plugin) Boot(app *laravel.Registrar) error {
	app.Migrations(Migrations...)

	return nil
}

// Banner is what the banner component gets as props.config.
type Banner struct {
	Announcements []BannerItem `json:"announcements"`
}

// BannerItem is one active announcement.
type BannerItem struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Level string `json:"level"`
}

// banner loads the active announcements, newest first.
func banner(c tschema.Context) (any, error) {
	list, err := model.Query[Announcement]().WhereEq("active", true).OrderByDesc("created_at").Limit(3).Get(c)
	if err != nil {
		return nil, err
	}
	b := Banner{Announcements: []BannerItem{}}
	for _, a := range list {
		b.Announcements = append(b.Announcements, BannerItem{ID: a.ID, Title: a.Title, Body: a.Body, Level: a.Level})
	}

	return b, nil
}

var levels = []form.Option{
	{Value: "info", Label: lang.Key("announcements.levels.info")},
	{Value: "warning", Label: lang.Key("announcements.levels.warning")},
}

type announcementResource struct {
	group string
	sort  int
}

func (d announcementResource) Configure(c *resource.Config) {
	c.Label, c.PluralLabel = lang.Key("announcements.resource.label"), lang.Key("announcements.resource.plural")
	c.RecordTitle = "title"
	c.Navigation = resource.Nav{Group: lang.Text(d.group), Icon: icon.Send, Sort: d.sort}
}

func (announcementResource) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(
		form.TextInput("title").Label(lang.Key("announcements.fields.title")).Required().MaxLength(120),
		form.Textarea("body").Label(lang.Key("announcements.fields.body")).MaxLength(500),
		form.Select("level").Label(lang.Key("announcements.fields.level")).Options(levels...).Default("info").Required(),
		form.Toggle("active").Label(lang.Key("announcements.fields.active")).Default(true),
	)
}

func (announcementResource) Table(t *table.Table[Announcement]) *table.Table[Announcement] {
	return t.Columns(
		t.Text("title").Label(lang.Key("announcements.fields.title")).Searchable().Sortable(),
		t.Badge("level").Label(lang.Key("announcements.fields.level")).
			Color(func(a Announcement) theme.Color {
				if a.Level == "warning" {
					return theme.Warning
				}
				return theme.Info
			}),
		t.Boolean("active").Label(lang.Key("announcements.fields.active")),
		t.DateTime("created_at").Since().Sortable().Alignment(wire.AlignEnd),
	).DefaultSort("-created_at").
		RecordActions(t.EditAction(), t.DeleteAction()).
		BulkActions(t.DeleteBulkAction())
}

//go:embed lang
var translations embed.FS

// Migrations create the announcements table. Boot adds them to the app.
var Migrations = []db.Migration{
	{Name: "2026_12_04_100000_create_announcements_table", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "announcements", func(table *schema.Blueprint) {
			table.ID()
			table.String("title")
			table.Text("body").Default("")
			table.String("level").Default("info")
			table.Boolean("active").Default(true)
			table.Timestamps()
		})
	}},
}
