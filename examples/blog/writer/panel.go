// Package writer is the blog's second panel, at /app, for every signed-in
// user. It shares the app's own login page, lets visitors sign up, and has
// a theme of its own.
// Writers work in teams: the panel has tenancy, so its pages are under
// /app/{team}, with a team switcher, and each team sees its own pitches.
package writer

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/tenancy"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/theme/palette"

	"app/models"
)

// Panel is the writers' panel.
func Panel() *panel.Panel[models.User] {
	return panel.New[models.User]("app").
		Brand("Blog Writers").
		UseAppLogin("login").
		// Anyone may sign up at /app/register, and must verify their
		// email address before they write.
		Registration().
		EmailVerification().
		Profile().
		Theme(theme.Theme{
			Primary:  palette.Emerald,
			Gray:     palette.Stone,
			Radius:   theme.Rem(0.75),
			Font:     theme.Font{Family: "'Instrument Sans', ui-sans-serif, sans-serif", URL: "https://fonts.bunny.net/css?family=instrument-sans:400,500,600"},
			DarkMode: theme.DarkModeLight,
		}).
		StrictAuthorization().
		Tenancy(Teams()).
		Resources(
			resource.New[models.Pitch](PitchResource{}),
			resource.New[models.Post](PostResource{}),
		)
}

// Teams is the panel's tenancy: teams by slug, which any member may
// rename, and which any user may create.
func Teams() *tenancy.Tenancy[models.User, models.Team] {
	return tenancy.New(tenancy.Config[models.User, models.Team]{
		RouteKey: "slug",
		Tenants:  UserTeams,
		Register: teamForm,
		OnRegister: func(ctx context.Context, u *models.User, state schema.State) (*models.Team, error) {
			team := models.Team{Name: state.String("name"), Slug: state.String("slug")}
			if err := model.Create(ctx, &team); err != nil {
				return nil, err
			}
			return &team, model.AttachTo(ctx, &team, "members", u.ID)
		},
		Profile: teamForm,
		SaveProfile: func(ctx context.Context, t *models.Team, state schema.State) error {
			return model.Update(ctx, t, db.Values{"name": state.String("name"), "slug": state.String("slug")})
		},
	})
}

// UserTeams lists the teams u writes for, by name.
func UserTeams(ctx context.Context, u *models.User) ([]models.Team, error) {
	return model.Query[models.Team]().
		WhereIn("id", db.Table("team_user").Select("team_id").Where("user_id", "=", u.ID)).
		OrderBy("name").
		Get(ctx)
}

func teamForm(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("name").Required().MaxLength(100),
		form.TextInput("slug").Required().MaxLength(50).Regex(`^[a-z0-9-]+$`).
			Rules(rule.NotIn(reservedSlugs...), freeSlug{}).
			HelperText("Lower-case letters, digits and dashes; the team's pages are under /app/{slug}."),
	)
}

// reservedSlugs are the panel's own paths beside /app/{team}, which a team
// with such a slug could never reach.
var reservedSlugs = []string{"new", "login", "logout", "password", "register", "email", "mfa", "-"}

// freeSlug checks that no other team has the slug. On the profile page the
// request runs in the team being edited, which keeps its own slug.
type freeSlug struct{}

func (freeSlug) Validate(ctx context.Context, f validation.Field) error {
	unique := model.Unique[models.Team]("slug")
	if team, ok := tenancy.Current[models.Team](ctx); ok {
		unique = unique.Ignore(team)
	}

	return unique.Validate(ctx, f)
}

// PostResource lists the published posts, read-only. Posts are the whole
// blog's, so every team sees them.
type PostResource struct{}

func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Icon: icon.FileText}
	c.Simple = true
	c.Tenancy = resource.TenantNone
}

func (PostResource) Form(s *schema.Schema) *schema.Schema { return s }

// Query keeps drafts out of the writers' panel.
func (PostResource) Query(_ context.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
	return q.Where("status", "=", string(models.PostPublished))
}

func (PostResource) Table(t *table.Table[models.Post]) *table.Table[models.Post] {
	return t.
		Columns(
			t.Text("title").Searchable().Sortable(),
			t.DateTime("published_at").Sortable(),
		).
		DefaultSort("-published_at")
}

// Can lets writers read posts and nothing else.
func (PostResource) Can(_ resource.Context, a resource.Ability, _ *models.Post) error {
	if a == resource.ViewAny || a == resource.View {
		return nil
	}

	return auth.Deny("")
}
