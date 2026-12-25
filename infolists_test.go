package tungsten_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

func TestTheViewPageShowsTheInfolist(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	ada := client.Create(testapp.Users, func(u *testapp.User) { u.Name = "Ada" })
	article := client.Create(testapp.Articles, func(a *testapp.Article) { a.Title = "Notes"; a.AuthorID = &ada.ID })
	cat := client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Go" })
	if err := model.AttachTo(client.Context(), &article, "categories", cat.ID); err != nil {
		t.Fatal(err)
	}
	client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &article.ID; c.Body = "First" })
	client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &article.ID; c.Body = "Second" })

	view := admin.View("articles", article)
	view.AssertEntry("title", "Notes").
		AssertEntry("author.name", "Ada").
		AssertEntry("categories.name", "Go").
		AssertEntryColor("categories.name", "info", 0).
		AssertEntry("comments_count", "2").
		AssertRepeatableCount("comments", 2).
		AssertEntry("comments.1.body", "Second").
		AssertEntryHidden("secret").
		AssertRecordStateHidden().
		AssertActionVisible("edit").
		AssertActionVisible("ping")
	if p := view.PageProps(); p.Kind != "resource.view" || p.Title != "Notes" || p.Operation != "view" {
		t.Errorf("the page is %s %q, %q", p.Kind, p.Title, p.Operation)
	}

	// A blank value shows the placeholder, and a condition is settled on
	// the server.
	secret := client.Create(testapp.Articles, func(a *testapp.Article) { a.Title = "secret" })
	admin.View("articles", secret).
		AssertEntry("author.name", "").
		AssertEntryVisible("secret").
		AssertEntry("secret", "classified")

	// An action in the infolist runs on the view page.
	view.MountAction("ping").CallAction().AssertNotified("Pong")
}

func TestTheViewActionLinksToTheViewPageAndEditLinksBack(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	article := client.Create(testapp.Articles)

	list := admin.List("articles")
	for _, n := range list.TableNode().Slots["recordActions"] {
		var props wire.ActionProps
		tungstentest.DecodeProps(t, n, &props)
		if props.Name == "view" && props.Kind != "url" {
			t.Errorf("the view action is %+v, want a link", props)
		}
	}
	if row := list.Table().Rows[0]; row.Actions["view"].URL != "/admin/articles/"+keyText(article.ID) {
		t.Errorf("the view action links to %q", row.Actions["view"].URL)
	}

	// The edit page offers Delete, then View; the view page offers Edit.
	// View ends the row, where Edit was on the view page, so a second
	// click on Edit doesn't land on Delete.
	edit := admin.Edit("articles", article).AssertActionVisible("view").AssertActionVisible("delete")
	var order []string
	for _, a := range edit.PageProps().Actions {
		order = append(order, a.ID)
	}
	if !slices.Equal(order, []string{"page.delete", "page.view"}) {
		t.Errorf("the edit page's actions are %v, want Delete, then View", order)
	}
	admin.View("articles", article).AssertActionVisible("edit").AssertActionHidden("delete")

	// Resources without an infolist have no view page.
	post := client.Create(testapp.Posts)
	admin.Client().Get("/admin/posts/" + keyText(post.ID)).AssertStatus(http.StatusMethodNotAllowed)
}

func TestTheViewPageIsAuthorized(t *testing.T) {
	client := newClient(t)
	article := client.Create(testapp.Articles)
	user := client.Create(testapp.Users)

	client.ActingAs(&user).Get("/admin/articles/" + keyText(article.ID)).AssertStatus(http.StatusForbidden)
	adminPanel(t, client).Client().Get("/admin/articles/999").AssertStatus(http.StatusNotFound)
}

func TestRelationManagersAreReadOnlyOnTheViewPage(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	article := client.Create(testapp.Articles)
	comment := client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &article.ID; c.Body = "Hello"; c.Position = 1200 })

	view := admin.View("articles", article)
	comments := view.Relation("comments").AssertCanSeeRecords(comment)
	comments.AssertActionHidden("create").AssertActionHidden("associate").
		AssertActionHidden("edit", comment).AssertActionHidden("dissociate", comment).
		AssertActionVisible("view", comment)

	// The View action's modal shows the relation manager's infolist, with
	// the entries' values and none of the record's state.
	modal := comments.MountAction("view", comment).AssertEntry("body", "Hello").AssertEntry("position", "1,200")
	if m := modal.Form(); m.Operation != "view" || len(m.Data) != 0 {
		t.Errorf("the view modal is %+v, want an infolist without state", m)
	}

	// A mutating action is refused on the view page, even when named.
	p := view.PageProps()
	run := wire.ActionRun{
		PageRef:    wire.PageRef{Route: p.Route, PageKey: p.RecordKey, Signature: p.Signature},
		ActionCall: wire.ActionCall{Action: "table.comments.record.dissociate", RecordKey: keyText(comment.ID)},
		Data:       map[string]any{},
	}
	if res := admin.Client().PostJSON("/admin/-/actions/run", run); res.Status != http.StatusForbidden {
		t.Errorf("dissociating from the view page answered %d, want 403", res.Status)
	}

	// On the edit page, the same manager keeps its actions, with View
	// first because it has an infolist.
	admin.Edit("articles", article).Relation("comments").
		AssertActionVisible("view", comment).AssertActionVisible("dissociate", comment)
}

func TestAResourceWithoutAnInfolistViewsItsDisabledForm(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	cat := client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Go" })

	view := admin.List("categories").MountAction("view", cat)
	if m := view.Form(); m.Schema != "form" || len(m.Form) == 0 || m.Form[0].Disabled == nil {
		t.Errorf("the view modal is %+v, want the disabled form", m)
	}
}

// badInfolist is ArticleResource with an infolist mistake.
type badInfolist struct {
	testapp.ArticleResource
	entries []schema.Component
}

func (b badInfolist) Infolist(s *schema.Schema) *schema.Schema { return s.Components(b.entries...) }

func TestInfolistMistakesFailAtStartup(t *testing.T) {
	for want, entries := range map[string][]schema.Component{
		`no field or relationship "nope"`:    {entry.Text("nope")},
		`no field or relationship "editor"`:  {entry.Text("editor.name")},
		`no field or relationship "missing"`: {entry.Repeatable("comments").Schema(entry.Text("missing"))},
	} {
		err := resource.New[testapp.Article](badInfolist{entries: entries}).Check()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Check() = %v, want %q", err, want)
		}
	}
	// Computed entries and JSON keys need no field of their own.
	ok := badInfolist{entries: []schema.Component{
		entry.TextOf("byline", func(a testapp.Article) string { return a.Title }),
		entry.Text("author.name"),
	}}
	if err := resource.New[testapp.Article](ok).Check(); err != nil {
		t.Errorf("a valid infolist fails: %v", err)
	}
}
