package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// writerIn makes a writer who belongs to teams.
func writerIn(t *testing.T, client *laraveltest.Client, teams ...*models.Team) models.User {
	t.Helper()

	writer := client.Create(factories.User)
	for _, team := range teams {
		if err := model.AttachTo(client.Context(), team, "members", writer.ID); err != nil {
			t.Fatal(err)
		}
	}

	return writer
}

func TestEachTeamSeesItsOwnPitches(t *testing.T) {
	client := tests.New(t)
	acme := client.Create(factories.Team, func(t *models.Team) { t.Name, t.Slug = "Acme", "acme" })
	globex := client.Create(factories.Team, func(t *models.Team) { t.Name, t.Slug = "Globex", "globex" })
	writer := writerIn(t, client, &acme, &globex)
	ours := client.Create(factories.Pitch, func(p *models.Pitch) { p.TeamID = acme.ID })
	theirs := client.Create(factories.Pitch, func(p *models.Pitch) { p.TeamID = globex.ID })
	app := tungstentest.Panel(t, client, "app").ActingAs(&writer)

	app.Tenant("acme").List("pitches").AssertCanSeeRecords(ours).AssertCanNotSeeRecords(theirs)
	app.Tenant("globex").List("pitches").AssertCanSeeRecords(theirs).AssertCount(1)

	// Globex's pitch can't be reached from Acme, whatever the request.
	app.Tenant("acme").AssertCannotReach(app.Tenant("globex"), func(g *tungstentest.PanelTester) {
		g.Edit("pitches", theirs).Fill(tungstentest.State{"title": "Renamed"}).Submit().AssertHasNoErrors()
	})

	// A new pitch joins the team it was made in, and titles are unique
	// within a team.
	app.Tenant("acme").Create("pitches").Fill(tungstentest.State{"title": theirs.Title}).Submit().AssertHasNoErrors()
	client.AssertDatabaseHas("pitches", db.Values{"title": theirs.Title, "team_id": acme.ID})
	app.Tenant("acme").Create("pitches").Fill(tungstentest.State{"title": theirs.Title}).Submit().AssertHasErrors("title")
}

func TestWritersMoveBetweenTheirTeams(t *testing.T) {
	client := tests.New(t)
	acme := client.Create(factories.Team, func(t *models.Team) { t.Name, t.Slug = "Acme", "acme" })
	globex := client.Create(factories.Team, func(t *models.Team) { t.Name, t.Slug = "Globex", "globex" })
	writer := writerIn(t, client, &acme)
	app := tungstentest.Panel(t, client, "app").ActingAs(&writer)

	res := app.Visit("")
	if len(res.Redirects) == 0 || res.Redirects[len(res.Redirects)-1].Header.Get("Location") != "/app/acme" {
		t.Errorf("GET /app didn't go to the writer's team")
	}
	if res := app.Tenant(globex.Slug).Visit("/pitches"); res.Status != http.StatusNotFound {
		t.Errorf("another team's pitches answered %d, want 404", res.Status)
	}

	shared := app.Tenant("acme").Shared()
	if shared.Tenant == nil || shared.Tenant.Current.Label != "Acme" || len(shared.Tenant.Switcher) != 1 {
		t.Fatalf("the team switcher is %+v", shared.Tenant)
	}
	// Posts are the whole blog's, so they show in every team.
	client.Create(factories.Post, factories.Published)
	app.Tenant("acme").List("posts").AssertCount(1)
}

func TestAWriterCreatesAndRenamesATeam(t *testing.T) {
	client := tests.New(t)
	writer := writerIn(t, client)
	app := tungstentest.Panel(t, client, "app").ActingAs(&writer)

	app.TenantRegistration().Fill(tungstentest.State{"name": "Initech", "slug": "initech"}).Submit().
		AssertHasNoErrors().AssertRedirectedTo("/app/initech")
	app.Tenant("initech").TenantProfile().Fill(tungstentest.State{"name": "Initrode", "slug": "initrode"}).Submit().
		AssertHasNoErrors().AssertRedirectedTo("/app/initrode/tenant-profile")
	client.AssertDatabaseHas("teams", db.Values{"name": "Initrode", "slug": "initrode"})
}

func TestATeamsSlugIsFreeAndNotReserved(t *testing.T) {
	client := tests.New(t)
	acme := client.Create(factories.Team, func(team *models.Team) { team.Slug = "acme" })
	globex := client.Create(factories.Team, func(team *models.Team) { team.Slug = "globex" })
	writer := writerIn(t, client, &acme, &globex)
	app := tungstentest.Panel(t, client, "app").ActingAs(&writer)

	app.TenantRegistration().Fill(tungstentest.State{"name": "Acme 2", "slug": "acme"}).Submit().AssertHasErrors("slug")
	app.TenantRegistration().Fill(tungstentest.State{"name": "New", "slug": "new"}).Submit().AssertHasErrors("slug")
	// A team keeps its own slug, but can't take another's.
	app.Tenant("acme").TenantProfile().Fill(tungstentest.State{"name": "Acme Corp", "slug": "acme"}).Submit().AssertHasNoErrors()
	app.Tenant("acme").TenantProfile().Fill(tungstentest.State{"name": "Acme Corp", "slug": "globex"}).Submit().AssertHasErrors("slug")
}
