package tungsten_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

func newClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, testapp.Options(),
		laraveltest.Env(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        "base64:dHVuZ3N0ZW4tdGVzdC1rZXktMzItYnl0ZXMtbG9uZyE=",
			"DATABASE_URL":   "sqlite::memory:",
			"SESSION_DRIVER": "memory",
			"CACHE_STORE":    "memory",
			"BCRYPT_ROUNDS":  "4",
		}),
		laraveltest.RefreshDatabase,
	)
}

func adminPanel(t *testing.T, client *laraveltest.Client) *tungstentest.PanelTester {
	t.Helper()

	admin := client.Create(testapp.Users, testapp.Admin)

	return tungstentest.Panel(t, client, "admin").ActingAs(&admin)
}

func TestTheListPageShowsTheRecords(t *testing.T) {
	client := newClient(t)
	posts := client.CreateMany(3, testapp.Posts)

	adminPanel(t, client).List("posts").AssertCanSeeRecords(posts[0], posts[1], posts[2])
}

func TestSortingByAColumnReordersTheRows(t *testing.T) {
	client := newClient(t)
	b := client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Banana" })
	c := client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Cherry" })
	a := client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Apple" })

	list := adminPanel(t, client).List("posts").
		SortBy("title").AssertRecordOrder(a, b, c).
		SortBy("-title").AssertRecordOrder(c, b, a)

	if state := list.Table().State; state.Sort != "-title" {
		t.Errorf("the table's state has sort %q, want -title", state.Sort)
	}
}

func TestSortingByAColumnThatIsNotSortableIsABadRequest(t *testing.T) {
	admin := adminPanel(t, newClient(t))

	for _, sort := range []string{"featured", "-body", "password", "title;drop table posts"} {
		res := admin.Client().Get("/admin/posts?sort=" + url.QueryEscape(sort))
		if res.Status != http.StatusBadRequest {
			t.Errorf("sorting by %q answered %d, want 400", sort, res.Status)
		}
	}
}

func TestTheTableIsPaginated(t *testing.T) {
	client := newClient(t)
	client.CreateMany(25, testapp.Posts)

	list := adminPanel(t, client).List("posts")
	if meta := list.Table().Meta; meta.Total != 25 || meta.PerPage != 10 || meta.LastPage != 3 || len(list.Table().Rows) != 10 {
		t.Fatalf("the first page's meta is %+v with %d rows", meta, len(list.Table().Rows))
	}

	list.Page(3)
	if meta := list.Table().Meta; meta.Page != 3 || meta.From != 21 || meta.To != 25 || len(list.Table().Rows) != 5 {
		t.Errorf("page 3's meta is %+v with %d rows", meta, len(list.Table().Rows))
	}

	list.PerPage(25)
	if rows := list.Table().Rows; len(rows) != 25 {
		t.Errorf("with 25 per page the table has %d rows", len(rows))
	}
}

func TestCreatingWithoutARequiredFieldShowsTheErrorUnderIt(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).Create("posts").
		AssertFormState(tungstentest.State{"title": nil, "status": "draft", "featured": false}).
		Fill(tungstentest.State{"title": "", "status": "archived"}).
		Submit().
		AssertHasErrors("title", "status").
		AssertErrorMessage("title", "The Title field is required.").
		AssertErrorMessage("status", "The selected Status is invalid.").
		AssertFormState(tungstentest.State{"title": "", "status": "archived"})

	client.AssertDatabaseCount("posts", 0)
}

func TestCreatingARecordRedirectsToItsEditPage(t *testing.T) {
	client := newClient(t)

	form := adminPanel(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Hello", "body": "World", "status": "published", "published_at": "2026-12-01T09:30:00Z", "featured": true}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Created").
		AssertFormState(tungstentest.State{"title": "Hello", "status": "published", "featured": true})

	if ns := form.Notifications(); len(ns) != 1 || ns[0].Body != "Hello" {
		t.Errorf("after creating, the notifications are %+v, want one naming the post", ns)
	}
	if page := form.PageProps(); page.Kind != "resource.edit" || page.Title != "Edit Hello" {
		t.Errorf("after creating, the page is %q titled %q", page.Kind, page.Title)
	}
	client.AssertDatabaseHas("posts", db.Values{"title": "Hello", "body": "World", "status": "published", "featured": true})
}

func TestFieldsTheFormDoesNotDeclareAreNotWritten(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Hello", "id": 999, "created_at": "2000-01-01T00:00:00Z"}).
		Submit().
		AssertHasNoErrors()

	client.AssertDatabaseMissing("posts", db.Values{"id": 999})
}

func TestEditingARecordSavesTheChanges(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Old" })

	form := adminPanel(t, client).Edit("posts", post.ID).
		AssertFormState(tungstentest.State{"title": "Old", "status": "draft", "featured": false}).
		Fill(tungstentest.State{"title": "New", "featured": true}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Saved").
		AssertFormState(tungstentest.State{"title": "New", "featured": true})

	if ns := form.Notifications(); len(ns) != 1 || ns[0].Body != "New" {
		t.Errorf("after saving, the notifications are %+v, want one naming the post", ns)
	}

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "New", "featured": true})
}

func TestEditingWithInvalidStateKeepsTheRecord(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Old" })

	adminPanel(t, client).Edit("posts", post.ID).
		Fill(tungstentest.State{"title": ""}).
		Submit().
		AssertErrorMessage("title", "The Title field is required.")

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Old"})
}

func TestEditingARecordThatDoesNotExistIsNotFound(t *testing.T) {
	admin := adminPanel(t, newClient(t))

	admin.Client().Get("/admin/posts/404/edit").AssertNotFound()
	admin.Client().Get("/admin/posts/abc/edit").AssertNotFound()
}

// A row names its record, so a confirmation can say which one it is about.
func TestARowNamesItsRecord(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Hello" })

	rows := adminPanel(t, client).List("posts").Table().Rows
	if len(rows) != 1 || rows[0].Key != fmt.Sprint(post.ID) || rows[0].Title != "Hello" {
		t.Errorf("the rows are %+v, want one titled Hello", rows)
	}
}

func TestTheDeleteRecordActionDeletesTheRecord(t *testing.T) {
	client := newClient(t)
	posts := client.CreateMany(2, testapp.Posts)

	list := adminPanel(t, client).List("posts").
		CallRecordAction("delete", posts[0]).
		AssertStatus(http.StatusOK).
		AssertNotified("Deleted")
	if ns := list.Notifications(); len(ns) != 1 || ns[0].Body != posts[0].Title {
		t.Errorf("after deleting, the notifications are %+v, want one naming %q", ns, posts[0].Title)
	}

	// The browser asked for a partial reload of the table, and got it.
	list.AssertCanSeeRecords(posts[1]).AssertCanNotSeeRecords(posts[0])
	client.AssertModelMissing(&posts[0])
	client.AssertModelExists(&posts[1])
}

func TestEachRowCarriesItsActions(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts)

	list := adminPanel(t, client).List("posts")
	row := list.Table().Rows[0]
	if row.Actions["edit"].URL != fmt.Sprintf("/admin/posts/%d/edit", post.ID) {
		t.Errorf("the edit action's URL is %q", row.Actions["edit"].URL)
	}
	if _, ok := row.Actions["delete"]; !ok {
		t.Errorf("the row has no delete action: %v", row.Actions)
	}
}

func TestAForgedActionIsForbidden(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts)
	list := adminPanel(t, client).List("posts")
	page := list.PageProps()
	valid := wire.ActionRun{Route: page.Route, Signature: page.Signature, Action: "table.main.record.delete", RecordKey: fmt.Sprint(post.ID)}

	forged := map[string]func(r *wire.ActionRun){
		"unknown action":     func(r *wire.ActionRun) { r.Action = "table.main.record.publish" },
		"URL action":         func(r *wire.ActionRun) { r.Action = "table.main.record.edit" },
		"other table":        func(r *wire.ActionRun) { r.Action = "table.other.record.delete" },
		"tampered signature": func(r *wire.ActionRun) { r.Signature = "AAAA" + r.Signature[4:] },
		"missing signature":  func(r *wire.ActionRun) { r.Signature = "" },
		"other route":        func(r *wire.ActionRun) { r.Route = "admin.posts.edit" },
		"other page key":     func(r *wire.ActionRun) { r.PageKey = "1" },
	}
	for name, forge := range forged {
		run := valid
		forge(&run)
		list.RunAction(run)
		if status := list.Response().Status; status != http.StatusForbidden {
			t.Errorf("%s: answered %d, want 403", name, status)
		}
	}
	client.AssertModelExists(&post)
}

func TestTheSignatureIsBoundToTheUser(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts)
	page := adminPanel(t, client).List("posts").PageProps()

	// Another admin replays the first admin's page signature.
	other := adminPanel(t, client).List("posts")
	other.RunAction(wire.ActionRun{Route: page.Route, Signature: page.Signature, Action: "table.main.record.delete", RecordKey: fmt.Sprint(post.ID)}).
		AssertStatus(http.StatusForbidden)
	client.AssertModelExists(&post)
}

func TestAUserFailingTheAccessGateIsForbiddenEverywhere(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts)
	user := client.Create(testapp.Users)
	member := client.ActingAs(&user)

	key := fmt.Sprint(post.ID)
	for _, req := range []struct{ method, path string }{
		{"GET", "/admin"},
		{"GET", "/admin/posts"},
		{"GET", "/admin/posts/create"},
		{"POST", "/admin/posts"},
		{"GET", "/admin/posts/" + key + "/edit"},
		{"PUT", "/admin/posts/" + key},
		{"POST", "/admin/-/actions/run"},
	} {
		var res *webtest.Response
		switch req.method {
		case "GET":
			res = member.Get(req.path)
		case "POST":
			res = member.PostJSON(req.path, map[string]any{"title": "x"})
		case "PUT":
			res = member.PutJSON(req.path, map[string]any{"title": "x"})
		}
		if res.Status != http.StatusForbidden {
			t.Errorf("%s %s answered %d, want 403", req.method, req.path, res.Status)
		}
	}
	client.AssertModelExists(&post)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": post.Title})
}

func TestGuestsAreSentToTheAppsLoginRoute(t *testing.T) {
	client := newClient(t)

	client.WithoutRedirects().Get("/admin/posts").AssertRedirect("/login")
}

func TestTheShellListsTheResourcesInTheNavigation(t *testing.T) {
	client := newClient(t)

	res := adminPanel(t, client).List("posts").Response()
	shared := res.Prop[wire.Shared]("tungsten")
	if shared.Protocol != wire.Protocol || shared.Panel.Brand != "Test" {
		t.Errorf("shared props are %+v", shared)
	}
	if len(shared.Navigation) != 2 || shared.Navigation[1].Label != "Content" {
		t.Fatalf("the navigation is %+v", shared.Navigation)
	}
	item := shared.Navigation[1].Items[0]
	if item.Label != "Posts" || item.URL != "/admin/posts" || !item.Active || item.Icon != "file-text" {
		t.Errorf("the posts item is %+v", item)
	}
}

// A denial that gives a reason shows the action disabled, with the reason,
// and the server still refuses it.
func TestRecordAuthorizationDisablesAndRefusesActions(t *testing.T) {
	client := newClient(t)
	locked := client.Create(testapp.Posts, func(p *testapp.Post) { p.Status = "locked" })
	admin := adminPanel(t, client)

	list := admin.List("posts")
	// Custom actions authorize themselves; the built-ins ask the resource.
	actions := list.Table().Rows[0].Actions
	for _, name := range []string{"edit", "delete"} {
		if a, ok := actions[name]; !ok || !a.Disabled || a.Tooltip != "This post is locked." || a.URL != "" {
			t.Errorf("a locked post's %s is %+v, want it disabled with the reason", name, a)
		}
	}
	list.AssertActionHidden("delete", locked).AssertActionDisabled("delete", "This post is locked.", locked)
	list.CallRecordAction("delete", locked).AssertStatus(http.StatusForbidden)
	admin.Client().Get(fmt.Sprintf("/admin/posts/%d/edit", locked.ID)).AssertForbidden()
	admin.Client().PutJSON(fmt.Sprintf("/admin/posts/%d", locked.ID), map[string]any{"title": "x"}).AssertForbidden()
	client.AssertModelExists(&locked)
}
