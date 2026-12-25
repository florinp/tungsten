package tungsten_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/processtest"
	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/runs"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

// teams is a user who belongs to two teams, Acme and Globex, in the
// "app" panel.
type teams struct {
	client        *laraveltest.Client
	user          testapp.User
	acme, globex  testapp.Team
	app           *tungstentest.PanelTester
	inAcme, inGlx *tungstentest.PanelTester
}

func newTeams(t *testing.T) *teams {
	t.Helper()

	return newTeamsWith(t, testapp.TenantPanel("", testapp.TagsPlugin{}))
}

func newTeamsWith(t *testing.T, app panel.Any, opts ...laraveltest.Option) *teams {
	t.Helper()

	opts = append([]laraveltest.Option{testEnv, laraveltest.RefreshDatabase, laraveltest.FakeDisk("local", "public")}, opts...)
	client := laraveltest.New(t, testapp.OptionsWith(testapp.Panel(), app), opts...)
	tm := &teams{client: client}
	tm.user = client.Create(testapp.Users)
	tm.acme = client.Create(testapp.Teams, func(t *testapp.Team) { t.Name, t.Slug = "Acme", "acme" })
	tm.globex = client.Create(testapp.Teams, func(t *testapp.Team) { t.Name, t.Slug = "Globex", "globex" })
	tm.join(t, tm.user, tm.acme, tm.globex)
	tm.app = tungstentest.Panel(t, client, "app").ActingAs(&tm.user)
	tm.inAcme = tm.app.Tenant("acme")
	tm.inGlx = tm.app.Tenant("globex")

	return tm
}

func (tm *teams) join(t *testing.T, u testapp.User, list ...testapp.Team) {
	t.Helper()

	for i := range list {
		if err := model.AttachTo(tm.client.Context(), &list[i], "users", u.ID); err != nil {
			t.Fatal(err)
		}
	}
}

func (tm *teams) project(team testapp.Team, name string) testapp.Project {
	return tm.client.Create(testapp.Projects, func(p *testapp.Project) { p.TeamID, p.Name = team.ID, name })
}

func TestTheTenantPanelSendsTheUserToTheirFirstTeam(t *testing.T) {
	tm := newTeams(t)

	if got := redirectedTo(tm.app.Visit("")); got != "/app/acme" {
		t.Fatalf("GET /app redirects to %q, want /app/acme", got)
	}
	// The panel remembers the team the user used last.
	tm.inGlx.Visit("")
	if got := redirectedTo(tm.app.Visit("")); got != "/app/globex" {
		t.Errorf("after visiting Globex, GET /app redirects to %q", got)
	}
}

// redirectedTo returns where res was last redirected to, or "".
func redirectedTo(res *webtest.Response) string {
	if len(res.Redirects) == 0 {
		return ""
	}

	return res.Redirects[len(res.Redirects)-1].Header.Get("Location")
}

func TestATenantsListShowsOnlyItsRecords(t *testing.T) {
	tm := newTeams(t)
	mine := tm.project(tm.acme, "Apollo")
	theirs := tm.project(tm.globex, "Zeus")

	tm.inAcme.List("projects").AssertCanSeeRecords(mine).AssertCanNotSeeRecords(theirs).AssertCount(1)
	tm.inGlx.List("projects").AssertCanSeeRecords(theirs).AssertCount(1)
}

func TestANonMemberGets404InAnotherTeam(t *testing.T) {
	tm := newTeams(t)
	outsider := tm.client.Create(testapp.Users)
	tm.join(t, outsider, tm.acme)
	theirs := tm.project(tm.globex, "Zeus")
	app := tungstentest.Panel(t, tm.client, "app").ActingAs(&outsider)

	for _, path := range []string{"", "/projects", "/projects/" + keyText(theirs.ID) + "/edit", "/pages/overview", "/tenant-profile", "/nope"} {
		if res := app.Tenant("globex").Visit(path); res.Status != http.StatusNotFound {
			t.Errorf("GET /app/globex%s answered %d to a non-member, want 404", path, res.Status)
		}
	}
	// A team that doesn't exist answers the same.
	if res := app.Tenant("initech").Visit("/projects"); res.Status != http.StatusNotFound {
		t.Errorf("GET /app/initech/projects answered %d, want 404", res.Status)
	}
	if res := app.Tenant("acme").Visit("/projects"); res.Status != http.StatusOK {
		t.Errorf("GET /app/acme/projects answered %d to a member, want 200", res.Status)
	}
}

func TestCreatingARecordSetsItsTenant(t *testing.T) {
	tm := newTeams(t)

	tm.inAcme.Create("projects").Fill(tungstentest.State{"name": "Apollo"}).Submit().AssertHasNoErrors()
	tm.client.AssertDatabaseHas("projects", db.Values{"name": "Apollo", "team_id": tm.acme.ID})

	// A team_id sent with the form is ignored.
	tm.inAcme.Create("projects").Fill(tungstentest.State{"name": "Hermes", "team_id": tm.globex.ID}).Submit().AssertHasNoErrors()
	tm.client.AssertDatabaseHas("projects", db.Values{"name": "Hermes", "team_id": tm.acme.ID})
}

func TestAnUnscopedResourceStopsTheAppFromStarting(t *testing.T) {
	p := panel.New[testapp.User]("app").UseAppLogin("login").
		Tenancy(testapp.TeamTenancy("")).
		Resources(resource.New[orphan](orphanResource{}))
	err := p.Check()
	if err == nil || !strings.Contains(err.Error(), `is not scoped to the tenant`) || !strings.Contains(err.Error(), `"team_id"`) {
		t.Fatalf("Check() = %v, want the unscoped resource reported", err)
	}
}

func TestAResourceValueServesPanelsWithAndWithoutTenancyOnlyOnce(t *testing.T) {
	labels := resource.New[testapp.Label](testapp.LabelResource{})
	admin := panel.New[testapp.User]("admin").UseAppLogin("login").Resources(labels)
	app := panel.New[testapp.User]("app").UseAppLogin("login").Tenancy(testapp.TeamTenancy("")).Resources(labels)
	if err := admin.Check(); err != nil {
		t.Fatal(err)
	}
	if err := app.Check(); err == nil || !strings.Contains(err.Error(), "give each panel its own resource.New") {
		t.Errorf("Check() = %v, want the shared resource reported", err)
	}
}

// orphan has no team_id, and its resource doesn't say how it is scoped.
type orphan struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type orphanResource struct{}

func (orphanResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("name"))
}

func (orphanResource) Table(t *table.Table[orphan]) *table.Table[orphan] {
	return t.Columns(t.Text("name"))
}

// TestNoEndpointReachesAnotherTenantsRecords is the tenancy sweep: the
// user belongs to Acme and Globex, so every request below is valid in
// Globex, and the same request in Acme, with Globex's keys, bodies and
// signatures, must answer 404.
func TestNoEndpointReachesAnotherTenantsRecords(t *testing.T) {
	tm := newTeams(t)
	zeus := tm.project(tm.globex, "Zeus")
	task := tm.client.Create(testapp.Tasks, func(x *testapp.Task) { x.TeamID, x.ProjectID = tm.globex.ID, &zeus.ID })
	note := tm.client.Create(testapp.Notes, func(n *testapp.Note) { n.ProjectID = zeus.ID })
	tag := tm.client.Create(testapp.Tags, func(x *testapp.Tag) { x.TeamID = tm.globex.ID })

	steps := map[string]func(g *tungstentest.PanelTester){
		"edit page": func(g *tungstentest.PanelTester) { g.Edit("projects", zeus) },
		"view page and its widgets": func(g *tungstentest.PanelTester) {
			g.View("projects", zeus).Widgets().LoadWidgets().AssertStat("project_tasks", "Tasks", "1")
		},
		"update": func(g *tungstentest.PanelTester) {
			g.Edit("projects", zeus).Fill(tungstentest.State{"name": "Zeus"}).Submit().AssertHasNoErrors()
		},
		"eval": func(g *tungstentest.PanelTester) { g.Edit("projects", zeus).Eval("name") },
		"options": func(g *tungstentest.PanelTester) {
			g.Edit("notes", note).SearchOptions("project_id", "").AssertOptions(zeus.Name)
		},
		"uploads": func(g *tungstentest.PanelTester) {
			g.Edit("projects", zeus).Upload("logo", tungstentest.NewFile("logo.txt", []byte("logo")))
		},
		"action mount and run": func(g *tungstentest.PanelTester) {
			g.Edit("projects", zeus).MountAction("ping").CallAction().AssertNotified("Pong")
		},
		"nested action stack": func(g *tungstentest.PanelTester) {
			g.Edit("projects", zeus).MountAction("rename").SetActionData(tungstentest.State{"name": "Zeus"}).
				MountAction("preview").AssertMounted(2)
		},
		"validate-step": func(g *tungstentest.PanelTester) {
			g.Edit("projects", zeus).MountAction("plan").SetActionData(tungstentest.State{"title": "Next"}).
				ValidateStep("Task").AssertHasNoActionErrors()
		},
		"relation manager": func(g *tungstentest.PanelTester) {
			g.Edit("projects", zeus).Relation("tasks").AssertCanSeeRecords(task)
		},
		"relation manager action": func(g *tungstentest.PanelTester) {
			g.Edit("projects", zeus).Relation("tags").MountAction("attach").SearchOptions("records", "").AssertOptions(tag.Name)
		},
		"a resource with tenancy through a relationship": func(g *tungstentest.PanelTester) { g.Edit("notes", note) },
		"a plugin's resource":                            func(g *tungstentest.PanelTester) { g.Edit("tags", tag) },
	}
	for name, step := range steps {
		t.Run(name, func(t *testing.T) {
			tm.inAcme.AssertCannotReach(tm.inGlx, step)
		})
	}
	// The global search and reorder endpoints don't answer 404 for a
	// replay: the search answers with the tenant's own results, and a
	// reorder names keys. They are checked by hand.
	t.Run("global search", func(t *testing.T) {
		tm.inGlx.GlobalSearch("Zeus").AssertSees("Zeus")
		tm.inAcme.GlobalSearch("Zeus").AssertDoesNotSee("Zeus")
	})
	t.Run("reorder", func(t *testing.T) {
		apollo := tm.project(tm.acme, "Apollo")
		hera := tm.project(tm.globex, "Hera")
		acme := tm.inAcme.List("projects")
		acme.ReorderKeys(keyText(hera.ID), keyText(zeus.ID)).AssertStatus(http.StatusNotFound)
		acme.ReorderKeys(keyText(zeus.ID), keyText(apollo.ID)).AssertStatus(http.StatusNotFound)
		tm.client.AssertDatabaseHas("projects", db.Values{"id": zeus.ID, "position": 0})
		tm.client.AssertDatabaseHas("projects", db.Values{"id": apollo.ID, "position": 0})
		// The same request works in Globex.
		tm.inGlx.List("projects").ReorderKeys(keyText(hera.ID), keyText(zeus.ID))
		tm.client.AssertDatabaseHas("projects", db.Values{"id": hera.ID, "position": 0})
		tm.client.AssertDatabaseHas("projects", db.Values{"id": zeus.ID, "position": 1})
	})
	tm.client.AssertDatabaseHas("projects", db.Values{"id": zeus.ID, "team_id": tm.globex.ID})
}

// TestTableActionsKeepToTheTenant runs Globex's table actions from Acme's
// list page: a record action answers 404, and a selection of Globex's
// records, or of all matching records, leaves them alone.
func TestTableActionsKeepToTheTenant(t *testing.T) {
	tm := newTeams(t)
	apollo := tm.project(tm.acme, "Apollo")
	zeus := tm.project(tm.globex, "Zeus")
	hera := tm.project(tm.globex, "Hera")

	globex := tm.inGlx.List("projects")
	rename := globex.ActionRun("table.main.record.rename", keyText(zeus.ID))
	rename.Data = map[string]any{"name": "Renamed"}
	tm.inAcme.List("projects").RunAction(rename).AssertStatus(http.StatusNotFound)
	if res := tm.inAcme.MountRequest(wire.MountRequest{PageRef: rename.PageRef, ActionCall: rename.ActionCall}); res.Status != http.StatusNotFound {
		t.Errorf("mounting Globex's record action in Acme answered %d, want 404", res.Status)
	}
	tm.client.AssertDatabaseHas("projects", db.Values{"id": zeus.ID, "name": "Zeus"})
	// The same run works in Globex.
	tm.inGlx.List("projects").RunAction(rename).AssertStatus(http.StatusOK)
	tm.client.AssertDatabaseHas("projects", db.Values{"id": zeus.ID, "name": "Renamed"})

	// A selection of Globex's records deletes nothing in Acme.
	del := globex.ActionRun("table.main.bulk.delete", "")
	del.Selection = &wire.Selection{Keys: []string{keyText(zeus.ID), keyText(hera.ID)}}
	tm.inAcme.List("projects").RunAction(del)
	tm.client.AssertModelExists(&zeus)
	tm.client.AssertModelExists(&hera)

	// Every matching record of Acme is only Acme's.
	tm.inAcme.List("projects").SelectAllMatching().CallBulkAction("delete").AssertStatus(http.StatusOK)
	tm.client.AssertModelMissing(&apollo)
	tm.client.AssertModelExists(&zeus)
	tm.client.AssertModelExists(&hera)
}

func TestRelationshipOptionsAndCandidatesKeepToTheTenant(t *testing.T) {
	tm := newTeams(t)
	apollo := tm.project(tm.acme, "Apollo")
	zeus := tm.project(tm.globex, "Zeus")
	looseA := tm.client.Create(testapp.Tasks, func(x *testapp.Task) { x.TeamID, x.Title = tm.acme.ID, "Loose in Acme" })
	looseG := tm.client.Create(testapp.Tasks, func(x *testapp.Task) { x.TeamID, x.Title = tm.globex.ID, "Loose in Globex" })
	tagA := tm.client.Create(testapp.Tags, func(x *testapp.Tag) { x.TeamID, x.Name = tm.acme.ID, "red" })
	tagG := tm.client.Create(testapp.Tags, func(x *testapp.Tag) { x.TeamID, x.Name = tm.globex.ID, "blue" })

	// A select's options, and the keys it accepts, are the team's.
	f := tm.inAcme.Create("notes")
	f.SearchOptions("project_id", "").AssertOptions("Apollo")
	f.Fill(tungstentest.State{"project_id": keyText(zeus.ID), "body": "Sneaky"}).Submit().AssertHasErrors("project_id")
	tm.client.AssertDatabaseMissing("notes", db.Values{"body": "Sneaky"})
	tm.inAcme.Create("notes").Fill(tungstentest.State{"project_id": keyText(apollo.ID), "body": "Fine"}).Submit().AssertHasNoErrors()
	tm.client.AssertDatabaseHas("notes", db.Values{"body": "Fine", "project_id": apollo.ID})

	// Associate and attach offer the team's records only, and refuse the
	// other team's keys.
	edit := tm.inAcme.Edit("projects", apollo)
	tasks := edit.Relation("tasks")
	tasks.MountAction("associate").SearchOptions("records", "").AssertOptions("Loose in Acme")
	tasks.Reload().MountAction("associate").SetActionData(tungstentest.State{"records": []string{keyText(looseG.ID)}}).CallAction().AssertHasActionErrors("records")
	tm.client.AssertDatabaseHas("tasks", db.Values{"id": looseG.ID, "project_id": nil})
	tasks.Reload().MountAction("associate").SetActionData(tungstentest.State{"records": []string{keyText(looseA.ID)}}).CallAction().AssertHasNoActionErrors()
	tm.client.AssertDatabaseHas("tasks", db.Values{"id": looseA.ID, "project_id": apollo.ID})

	tags := edit.Relation("tags")
	tags.MountAction("attach").SearchOptions("records", "").AssertOptions("red")
	tags.Reload().MountAction("attach").SetActionData(tungstentest.State{"records": []string{keyText(tagG.ID)}}).CallAction().AssertHasActionErrors("records")
	tm.client.AssertDatabaseCount("project_tag", 0)
	tags.Reload().MountAction("attach").SetActionData(tungstentest.State{"records": []string{keyText(tagA.ID)}}).CallAction().AssertHasNoActionErrors()
	tm.client.AssertDatabaseHas("project_tag", db.Values{"project_id": apollo.ID, "tag_id": tagA.ID})

	// A record created in a relation manager gets the tenant too.
	tasks.Reload().MountAction("create").SetActionData(tungstentest.State{"title": "Made here"}).CallAction().AssertHasNoActionErrors()
	tm.client.AssertDatabaseHas("tasks", db.Values{"title": "Made here", "team_id": tm.acme.ID, "project_id": apollo.ID})
}

func TestUniqueIsCheckedWithinTheTenant(t *testing.T) {
	tm := newTeams(t)
	tm.project(tm.globex, "Apollo")

	tm.inAcme.Create("projects").Fill(tungstentest.State{"name": "Apollo"}).Submit().AssertHasNoErrors()
	tm.inAcme.Create("projects").Fill(tungstentest.State{"name": "Apollo"}).Submit().AssertHasErrors("name")
	tm.client.AssertDatabaseCount("projects", 2)
}

func TestSharedResourcesAndPagesInATenant(t *testing.T) {
	tm := newTeams(t)
	tm.project(tm.acme, "Apollo")
	tm.project(tm.acme, "Artemis")
	zeus := tm.project(tm.globex, "Zeus")
	label := tm.client.Create(testapp.Labels)

	// Labels are shared by every team.
	tm.inAcme.List("labels").AssertCanSeeRecords(label)
	tm.inGlx.List("labels").AssertCanSeeRecords(label)

	// The dashboard's widgets count and list the team's projects.
	tm.inAcme.Dashboard().LoadWidgets().
		AssertStat("projects", "Projects", "2").
		AssertTableRecords("latest_projects", tm.projects(t, tm.acme)...)
	tm.inGlx.Dashboard().LoadWidgets().AssertStat("projects", "Projects", "1").AssertTableRecords("latest_projects", zeus)

	// A custom page that scopes its query with tenancy.Scope.
	page := tm.inAcme.Page("overview").AssertOK("tungsten/Page")
	if got := page.Custom().Data; fmt.Sprint(got) != "[Apollo Artemis]" {
		t.Errorf("the overview page's data is %v, want Acme's projects", got)
	}
}

func (tm *teams) projects(t *testing.T, team testapp.Team) []any {
	t.Helper()

	list, err := model.Query[testapp.Project]().Where("team_id", "=", team.ID).OrderBy("id").Get(tm.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	out := make([]any, len(list))
	for i := range list {
		out[i] = list[i]
	}

	return out
}

func TestQueuedExportsAndImportsRunInTheirTenant(t *testing.T) {
	tm := newTeams(t)
	tm.project(tm.acme, "Apollo")
	tm.project(tm.globex, "Zeus")

	// Globex's export holds Globex's projects, and its file is Globex's.
	tm.inGlx.List("projects").MountAction("export").CallAction().AssertNotified("Started")
	n := tm.inGlx.DatabaseNotification("Export completed")
	url := n.Actions[0].URL
	if !strings.HasPrefix(url, "/app/globex/-/exports/") {
		t.Errorf("the download URL is %q, want one in Globex", url)
	}
	res := tm.inGlx.Fetch(http.MethodGet, url)
	if res.Status != http.StatusOK {
		t.Fatalf("the download answered %d: %s", res.Status, res.Body)
	}
	if rows := readCSV(t, res.Body); fmt.Sprint(rows) != "[[Name] [Zeus]]" {
		t.Errorf("Globex's export is %q, want only Zeus", rows)
	}
	// The same file from Acme answers 404.
	if res := tm.inAcme.Fetch(http.MethodGet, strings.Replace(url, "/app/globex/", "/app/acme/", 1)); res.Status != http.StatusNotFound {
		t.Errorf("Globex's download from Acme answered %d, want 404", res.Status)
	}

	// An import in Acme creates Acme's projects.
	tm.inAcme.List("projects").MountAction("import").
		Upload("file", tungstentest.NewFile("projects.csv", []byte("Name\nHermes\nApollo\n"))).
		CallAction().AssertHasNoActionErrors().AssertNotified("Started")
	tm.client.AssertDatabaseHas("projects", db.Values{"name": "Hermes", "team_id": tm.acme.ID})
	// The name is unique within the team, so the second row failed.
	tm.inAcme.AssertDatabaseNotified("Import completed with errors")
	tm.client.AssertDatabaseCount("projects", 3)

	// The bell is the user's, in every team (ADR-014): Globex's export
	// notification shows in Acme too.
	tm.inAcme.AssertDatabaseNotified("Export completed")
}

func TestAQueuedRunRunsOnlyInATenantItsUserStillBelongsTo(t *testing.T) {
	tm := newTeams(t)
	tm.project(tm.globex, "Zeus")
	ctx := tm.client.Context()

	start := func(tenant string) runs.Run {
		run, err := runs.Create(ctx, runs.Run{Kind: runs.KindExport, UserID: keyText(tm.user.ID), Panel: "app", Resource: "projects", Action: "table.main.header.export", Tenant: tenant},
			runs.Payload{Selection: &wire.Selection{All: true}, Chunk: 10, Parts: 1, Columns: []string{"name"}})
		if err != nil {
			t.Fatal(err)
		}
		_ = runs.Dispatch(ctx, run, 1)
		run, err = runs.Find(ctx, run.ID)
		if err != nil {
			t.Fatal(err)
		}
		return run
	}

	// A run without a tenant, in a panel with tenancy, fails closed.
	if run := start(""); run.Status != runs.Failed {
		t.Errorf("a run without a tenant is %q, want failed", run.Status)
	}
	// So does one in a team the user has left.
	if _, err := db.Table("team_user").Where("team_id", "=", tm.globex.ID).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if run := start("globex"); run.Status != runs.Failed || run.File != "" {
		t.Errorf("a run in a team the user left is %+v, want failed without a file", run)
	}
	tm.inAcme.AssertNotDatabaseNotified("Export completed")
}

func TestUploadsAreStoredPerTenant(t *testing.T) {
	tm := newTeams(t)
	zeus := tm.project(tm.globex, "Zeus")
	theirs := "tenants/" + keyText(tm.globex.ID) + "/logos/zeus.txt"
	if err := model.Update(tm.client.Context(), &zeus, db.Values{"logo": theirs}); err != nil {
		t.Fatal(err)
	}

	tm.inAcme.Create("projects").Fill(tungstentest.State{"name": "Apollo"}).
		Upload("logo", tungstentest.NewFile("apollo.txt", []byte("logo"))).
		Submit().AssertHasNoErrors()
	apollo, err := model.Query[testapp.Project]().Where("name", "=", "Apollo").First(tm.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if apollo.Logo == nil || !strings.HasPrefix(*apollo.Logo, "tenants/"+keyText(tm.acme.ID)+"/logos/") {
		t.Fatalf("the logo is saved at %v, want under Acme's directory", apollo.Logo)
	}
	tm.client.Disk("public").AssertExists(*apollo.Logo)

	// The form can't point a record at a file it doesn't have, such as
	// another team's.
	tm.inAcme.Edit("projects", apollo).Fill(tungstentest.State{"logo": []any{map[string]any{"path": theirs}}}).Submit().AssertHasErrors("logo")
	tm.client.AssertDatabaseMissing("projects", db.Values{"id": apollo.ID, "logo": theirs})
}

func TestTheShellShowsTheTenantSwitcher(t *testing.T) {
	tm := newTeams(t)

	shared := tm.inGlx.Shared()
	if shared.Panel.Path != "/app/globex" {
		t.Errorf("the panel's path is %q, want /app/globex", shared.Panel.Path)
	}
	ts := shared.Tenant
	if ts == nil {
		t.Fatal("the shell has no tenant")
	}
	if ts.Current.Key != "globex" || ts.Current.Label != "Globex" || ts.Current.URL != "/app/globex" {
		t.Errorf("the current tenant is %+v", ts.Current)
	}
	var switcher []string
	for _, o := range ts.Switcher {
		switcher = append(switcher, o.Label+" "+o.URL)
	}
	if fmt.Sprint(switcher) != "[Acme /app/acme Globex /app/globex]" {
		t.Errorf("the switcher lists %q", switcher)
	}
	if ts.Searchable {
		t.Error("two teams are searchable, want a plain menu")
	}
	// The user is Globex's first member, so they edit its settings.
	var menu []string
	for _, m := range ts.Menu {
		menu = append(menu, m.Label+" "+m.URL)
	}
	if fmt.Sprint(menu) != "[Team settings /app/globex/tenant-profile New team /app/new]" {
		t.Errorf("the tenant menu is %q", menu)
	}
	// Links in the shell carry the tenant.
	nav := map[string]string{}
	for _, g := range shared.Navigation {
		for _, item := range g.Items {
			nav[item.Label] = item.URL
		}
	}
	if nav["Projects"] != "/app/globex/projects" || nav["Dashboard"] != "/app/globex" || nav["Overview"] != "/app/globex/pages/overview" || nav["Tags"] != "/app/globex/tags" {
		t.Errorf("the navigation links are %v", nav)
	}
	if shared.Notifications == nil || shared.Notifications.URL != "/app/globex/-/notifications" {
		t.Errorf("the bell is %+v", shared.Notifications)
	}

	// With more than ten teams the switcher is searchable.
	for range 10 {
		team := tm.client.Create(testapp.Teams)
		tm.join(t, tm.user, team)
	}
	if !tm.inGlx.Shared().Tenant.Searchable {
		t.Error("twelve teams aren't searchable")
	}
}

func TestRegisteringATeam(t *testing.T) {
	tm := newTeams(t)
	loner := tm.client.Create(testapp.Users)
	app := tungstentest.Panel(t, tm.client, "app").ActingAs(&loner)

	// A user without a team is sent to the register page.
	if got := redirectedTo(app.Visit("")); got != "/app/new" {
		t.Fatalf("GET /app redirects to %q, want /app/new", got)
	}
	app.TenantRegistration().AssertHasNoErrors().
		Fill(tungstentest.State{"name": "Initech", "slug": ""}).Submit().AssertHasErrors("slug")
	app.TenantRegistration().Fill(tungstentest.State{"name": "Initech", "slug": "initech"}).Submit().
		AssertHasNoErrors().AssertRedirectedTo("/app/initech")
	tm.client.AssertDatabaseHas("teams", db.Values{"slug": "initech"})
	app.Tenant("initech").List("projects").AssertCount(0)
}

func TestEditingATeamsProfile(t *testing.T) {
	tm := newTeams(t)

	tm.inAcme.TenantProfile().AssertFormState(tungstentest.State{"name": "Acme", "slug": "acme"}).
		Fill(tungstentest.State{"name": "Acme Corp", "slug": "acme-corp"}).Submit().
		AssertHasNoErrors().AssertRedirectedTo("/app/acme-corp/tenant-profile")
	tm.client.AssertDatabaseHas("teams", db.Values{"id": tm.acme.ID, "name": "Acme Corp", "slug": "acme-corp"})

	// Only the team's first member edits it.
	other := tm.client.Create(testapp.Users)
	tm.join(t, other, tm.acme)
	app := tungstentest.Panel(t, tm.client, "app").ActingAs(&other).Tenant("acme-corp")
	if res := app.Visit("/tenant-profile"); res.Status != http.StatusForbidden {
		t.Errorf("another member's profile page answered %d, want 403", res.Status)
	}
	if menu := app.Shared().Tenant.Menu; len(menu) != 1 || menu[0].URL != "/app/new" {
		t.Errorf("another member's tenant menu is %+v, want only New team", menu)
	}
}

func TestTenantsOnSubdomains(t *testing.T) {
	tm := newTeamsWith(t, testapp.TenantPanel("{team}.example.test"), laraveltest.Env(map[string]string{"APP_URL": "http://example.test:8000"}))
	apollo := tm.project(tm.acme, "Apollo")
	zeus := tm.project(tm.globex, "Zeus")
	acme := tm.app.Host("acme.example.test")
	globex := tm.app.Host("globex.example.test")

	acme.List("projects").AssertCanSeeRecords(apollo).AssertCount(1)
	globex.List("projects").AssertCanSeeRecords(zeus).AssertCount(1)

	// The panel's path on the app's own host goes to the team the user
	// used last, on its host.
	res := tm.app.Fetch(http.MethodGet, "/app")
	if got := res.Header.Get("Location"); res.Status != http.StatusFound || got != "http://globex.example.test:8000/app" {
		t.Errorf("GET /app answered %d to %q, want Globex's host", res.Status, got)
	}

	shared := globex.Shared()
	if shared.Panel.Path != "/app" || shared.Tenant == nil || shared.Tenant.Switcher[0].URL != "http://acme.example.test:8000/app" {
		t.Errorf("the shell is %+v, %+v", shared.Panel, shared.Tenant)
	}
	nav := map[string]string{}
	for _, g := range shared.Navigation {
		for _, item := range g.Items {
			nav[item.Label] = item.URL
		}
	}
	if nav["Projects"] != "/app/projects" {
		t.Errorf("the navigation links are %v", nav)
	}

	acme.AssertCannotReach(globex, func(g *tungstentest.PanelTester) {
		g.Edit("projects", zeus).MountAction("ping").CallAction().AssertNotified("Pong")
	})

	// A non-member's request to the team's host answers 404.
	outsider := tm.client.Create(testapp.Users)
	if res := tungstentest.Panel(t, tm.client, "app").ActingAs(&outsider).Host("globex.example.test").Visit("/projects"); res.Status != http.StatusNotFound {
		t.Errorf("a non-member's visit answered %d, want 404", res.Status)
	}

	// Signing out works from a team's host.
	if res := acme.Logout(); res.Status >= 400 {
		t.Errorf("signing out on a team's host answered %d", res.Status)
	}
}

func TestDoctorListsHowEachResourceIsScoped(t *testing.T) {
	client := laraveltest.New(t, testapp.OptionsWith(testapp.TenantPanel("", testapp.TagsPlugin{})), testEnv,
		laraveltest.Env(map[string]string{"APP_BASE_PATH": t.TempDir()}))
	processtest.New(client).PreventStrayProcesses()

	client.Command("tungsten:doctor").
		AssertOutputContains("shared by every tenant: labels").
		AssertOutputContains("projects, tags by team_id").
		AssertOutputContains("notes via project.team_id")
}

// orProjects has a scope, a tab and a filter that each end in OrWhere.
// Each must stay inside its own parentheses, so the tenant's constraint
// still applies to every branch.
type orProjects struct{}

func (orProjects) Query(_ context.Context, q *model.Builder[testapp.Project]) *model.Builder[testapp.Project] {
	return q.Where("position", ">=", 0).OrWhere("name", "=", "Zeus")
}

func (orProjects) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("name"))
}

func (orProjects) Table(t *table.Table[testapp.Project]) *table.Table[testapp.Project] {
	return t.Columns(t.Text("name")).
		Tabs(
			t.Tab("all", "All"),
			t.Tab("ah", "Apollo or Hera").CountBadge().Query(func(_ table.Context, q *model.Builder[testapp.Project]) *model.Builder[testapp.Project] {
				return q.Where("name", "=", "Apollo").OrWhere("name", "=", "Hera")
			}),
		).
		Filters(t.Filter("either").Schema(form.TextInput("name")).Query(func(q *model.Builder[testapp.Project], s schema.State) *model.Builder[testapp.Project] {
			return q.Where("name", "=", s.String("name")).OrWhere("name", "=", "Hera")
		})).
		RecordActions(t.EditAction()).
		HeaderActions(t.ExportAction()).
		BulkActions(t.DeleteBulkAction())
}

func TestTheTenantScopeHoldsAgainstOrWhereInScopesTabsAndFilters(t *testing.T) {
	app := panel.New[testapp.User]("app").UseAppLogin("login").
		Tenancy(testapp.TeamTenancy("")).
		Resources(resource.New[testapp.Project](orProjects{})).DatabaseNotifications()
	tm := newTeamsWith(t, app)
	apollo := tm.project(tm.acme, "Apollo")
	zeus := tm.project(tm.globex, "Zeus")
	hera := tm.project(tm.globex, "Hera")

	// The scope's OrWhere doesn't reach Globex's Zeus: not in the list,
	// not by key.
	tm.inAcme.List("projects").AssertCanSeeRecords(apollo).AssertCanNotSeeRecords(zeus, hera).AssertCount(1)
	tm.inAcme.AssertCannotReach(tm.inGlx, func(globex *tungstentest.PanelTester) { globex.Edit("projects", zeus) })

	// Nor does the tab's, in the list, its badge count or the export.
	tm.inAcme.List("projects").Tab("ah").AssertCanSeeRecords(apollo).AssertCanNotSeeRecords(zeus, hera).AssertTabCount("ah", 1)
	tm.inAcme.List("projects").Tab("ah").MountAction("export").CallAction().AssertNotified("Started")
	res := tm.inAcme.Fetch(http.MethodGet, tm.inAcme.DatabaseNotification("Export completed").Actions[0].URL)
	if rows := readCSV(t, res.Body); fmt.Sprint(rows) != "[[Name] [Apollo]]" {
		t.Errorf("Acme's export is %q, want only Apollo", rows)
	}

	// Nor the filter's.
	tm.inAcme.List("projects").Filter("either", tungstentest.State{"name": "Apollo"}).AssertCanNotSeeRecords(zeus, hera).AssertCount(1)

	// Deleting every matching record of the tab deletes only Acme's.
	tm.inAcme.List("projects").Tab("ah").SelectAllMatching().CallBulkAction("delete").AssertStatus(http.StatusOK)
	tm.client.AssertModelMissing(&apollo)
	tm.client.AssertModelExists(&zeus)
	tm.client.AssertModelExists(&hera)
}

// taskProjects edits projects with their tasks in a relationship repeater,
// and has a tasks relation manager whose titles are unique.
type taskProjects struct{ testapp.ProjectResource }

func (taskProjects) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("name").Required(),
		form.Repeater("tasks").RelationshipOf[testapp.Task]("tasks").Schema(form.TextInput("title").Required()),
	)
}

func (taskProjects) Relations() []resource.Relation {
	return []resource.Relation{resource.Manage[testapp.Project, testapp.Task]("tasks", uniqueTasks{})}
}

type uniqueTasks struct{ testapp.TasksRelation }

func (uniqueTasks) Form(s *schema.Schema) *schema.Schema {
	return s.Components(form.TextInput("title").Required().Unique())
}

func TestRelatedRecordsKeepToTheTenant(t *testing.T) {
	app := panel.New[testapp.User]("app").UseAppLogin("login").
		Tenancy(testapp.TeamTenancy("")).
		Resources(resource.New[testapp.Project](taskProjects{})).DatabaseNotifications()
	tm := newTeamsWith(t, app)
	apollo := tm.project(tm.acme, "Apollo")
	zeus := tm.project(tm.globex, "Zeus")
	tm.client.Create(testapp.Tasks, func(x *testapp.Task) { x.TeamID, x.ProjectID, x.Title = tm.globex.ID, &zeus.ID, "Shared" })

	// Unique in a relation manager is checked within the tenant: Globex's
	// task doesn't block Acme's, but Acme's own does.
	tasks := tm.inAcme.Edit("projects", apollo).Relation("tasks")
	tasks.MountAction("create").SetActionData(tungstentest.State{"title": "Shared"}).CallAction().AssertHasNoActionErrors()
	tm.client.AssertDatabaseHas("tasks", db.Values{"title": "Shared", "team_id": tm.acme.ID, "project_id": apollo.ID})
	tasks.Reload().MountAction("create").SetActionData(tungstentest.State{"title": "Shared"}).CallAction().AssertHasActionErrors("title")

	// A relationship repeater's new records get the tenant.
	tm.inAcme.Edit("projects", apollo).
		Set("tasks", []any{map[string]any{"title": "From the repeater"}}).
		Submit().AssertHasNoErrors()
	tm.client.AssertDatabaseHas("tasks", db.Values{"title": "From the repeater", "team_id": tm.acme.ID, "project_id": apollo.ID})
}
