package tungsten_test

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

func post(title string, edit ...func(p *testapp.Post)) func(p *testapp.Post) {
	return func(p *testapp.Post) {
		p.Title = title
		for _, e := range edit {
			e(p)
		}
	}
}

func status(s string) func(p *testapp.Post) { return func(p *testapp.Post) { p.Status = s } }

func TestSearchMatchesEveryTermInAnySearchableColumn(t *testing.T) {
	client := newClient(t)
	goFast := client.Create(testapp.Posts, post("Go fast"))
	goSlow := client.Create(testapp.Posts, post("Go slow", func(p *testapp.Post) { p.Slug = "fast-enough" }))
	rust := client.Create(testapp.Posts, post("Rust fast"))

	adminPanel(t, client).List("posts").
		Search("go").AssertCanSeeRecords(goFast, goSlow).AssertCanNotSeeRecords(rust).
		Search("GO FAST").AssertCanSeeRecords(goFast, goSlow).AssertCanNotSeeRecords(rust).
		Search("").AssertCount(3)
}

func TestAColumnSearchesOnItsOwn(t *testing.T) {
	client := newClient(t)
	a := client.Create(testapp.Posts, post("A", func(p *testapp.Post) { p.Body = "about gophers" }))
	b := client.Create(testapp.Posts, post("B", func(p *testapp.Post) { p.Body = "about crabs" }))

	admin := adminPanel(t, client)
	admin.List("posts").SearchColumn("body", "gopher").AssertCanSeeRecords(a).AssertCanNotSeeRecords(b)
	// The body is searchable only on its own.
	admin.List("posts").Search("gopher").AssertCount(0)
	admin.Client().Get("/admin/posts?search_cols[title]=A").AssertStatus(http.StatusBadRequest)

	// LIKE wildcards in the term match themselves.
	c := client.Create(testapp.Posts, post("C", func(p *testapp.Post) { p.Body = "50% off" }))
	admin.List("posts").SearchColumn("body", "%").AssertCanSeeRecords(c).AssertCount(1)
	admin.List("posts").SearchColumn("body", "_").AssertCount(0)
}

func TestFiltersNarrowTheRecords(t *testing.T) {
	client := newClient(t)
	at := func(day int) func(p *testapp.Post) {
		return func(p *testapp.Post) {
			when := time.Date(2026, 11, day, 10, 0, 0, 0, time.UTC)
			p.PublishedAt = &when
		}
	}
	draft := client.Create(testapp.Posts, post("Draft"))
	early := client.Create(testapp.Posts, post("Early", status("published"), at(1)))
	late := client.Create(testapp.Posts, post("Late", status("published"), at(20), func(p *testapp.Post) { p.Featured = true }))

	list := adminPanel(t, client).List("posts")
	list.Filter("status", []string{"published"}).AssertCanSeeRecords(early, late).AssertCanNotSeeRecords(draft).
		AssertFilterIndicators("Status: Published")
	list.Filter("featured", true).AssertCanSeeRecords(late).AssertCount(1).
		AssertFilterIndicators("Status: Published", "Featured: Yes")
	list.Filter("featured", false).AssertCanSeeRecords(early).AssertCount(1)
	list.ResetFilters().AssertCount(3).AssertFilterIndicators()

	list.Filter("published_at", tungstentest.State{"from": "2026-11-10"}).AssertCanSeeRecords(late).AssertCount(1).
		AssertFilterIndicators("Published at from Nov 10, 2026")
	list.Filter("published_at", tungstentest.State{"from": "2026-11-01", "until": "2026-11-01"}).AssertCanSeeRecords(early).AssertCount(1)
	list.ResetFilters().Filter("title_starts", tungstentest.State{"prefix": "Ea"}).AssertCanSeeRecords(early).AssertCount(1).
		AssertFilterIndicators("Prefix: Ea")

	if filters := list.Table().State.Filters; filters["title_starts"] == nil {
		t.Errorf("the state's filters are %v", filters)
	}
}

func TestUnknownFiltersAndValuesAreBadRequests(t *testing.T) {
	admin := adminPanel(t, newClient(t))

	for _, query := range []string{
		"filters[secret]=1",
		"filters[status][]=archived",
		"filters[featured]=maybe",
		"filters[published_at][from]=soon",
		"filters[title_starts][other]=x",
		"tab=archived",
		"cols=-title",
		"search_cols[featured]=1",
	} {
		if res := admin.Client().Get("/admin/posts?" + query); res.Status != http.StatusBadRequest {
			t.Errorf("%s answered %d, want 400", query, res.Status)
		}
	}
}

func TestTabsNarrowTheRecordsAndCountThem(t *testing.T) {
	client := newClient(t)
	draft := client.Create(testapp.Posts, post("Draft"))
	published := client.CreateMany(2, testapp.Posts, status("published"))
	client.Create(testapp.Posts, status("hidden"))

	list := adminPanel(t, client).List("posts")
	if tab := list.Table().State.Tab; tab != "all" {
		t.Errorf("the default tab is %q, want all", tab)
	}
	list.AssertCount(3).
		AssertTabCount("drafts", 1).
		AssertTabCount("published", 2).
		Tab("published").AssertCanSeeRecords(published[0], published[1]).AssertCanNotSeeRecords(draft)
	// The counts are deferred: a table reload doesn't send them.
	list.Response().AssertPropMissing("data.tabs")
}

func TestToggleableColumnsCanBeShownAndHidden(t *testing.T) {
	client := newClient(t)
	client.Create(testapp.Posts)

	list := adminPanel(t, client).List("posts").
		AssertColumnVisible("title").
		AssertColumnHidden("body")
	if _, ok := list.Table().Rows[0].Cells["body"]; ok {
		t.Error("a hidden column has cells")
	}
	list.ShowColumn("body").AssertColumnVisible("body")
	if cols := list.Table().State.Columns; !slices.Equal(cols, []string{"body"}) {
		t.Errorf("the state's column changes are %v", cols)
	}
	if _, ok := list.Table().Rows[0].Cells["body"]; !ok {
		t.Error("a shown column has no cells")
	}
	list.HideColumn("body").AssertColumnHidden("body")
}

func TestChangingTheURLReproducesTheView(t *testing.T) {
	client := newClient(t)
	client.Create(testapp.Posts, post("Beta draft"))
	a := client.Create(testapp.Posts, post("Alpha", status("published")))
	b := client.Create(testapp.Posts, post("Beta", status("published")))

	admin := adminPanel(t, client)
	list := admin.List("posts").Tab("published").Search("a").SortBy("-title").ShowColumn("body")
	query, err := url.ParseQuery(list.Query())
	if err != nil || query.Get("tab") != "published" || query.Get("cols") != "body" {
		t.Fatalf("the URL's query is %q", list.Query())
	}
	// Another admin opens the same link.
	shared := adminPanel(t, client).ListAt("posts", list.Query())

	shared.AssertRecordOrder(b, a).AssertColumnVisible("body")
	if got, want := shared.Table().State, list.Table().State; got.Tab != want.Tab || got.Search != want.Search || got.Sort != want.Sort {
		t.Errorf("the shared link's state is %+v, want %+v", got, want)
	}
}

func TestPersistedTablesRestoreTheirState(t *testing.T) {
	client := newClient(t)
	draft := client.Create(testapp.Posts)
	published := client.Create(testapp.Posts, status("published"))

	admin := adminPanel(t, client)
	admin.List("posts").Filter("status", []string{"published"})

	// Coming back with no table parameters restores the filter.
	admin.List("posts").AssertCanSeeRecords(published).AssertCanNotSeeRecords(draft).
		AssertFilterIndicators("Status: Published")
	// The browser resets the view with page=1, which is saved too.
	admin.ListAt("posts", "page=1").AssertCount(2)
	admin.List("posts").AssertCount(2)

	// A bad state is never saved.
	admin.Client().Get("/admin/posts?filters[secret]=1").AssertStatus(http.StatusBadRequest)
	admin.List("posts").AssertCount(2)

	// The search isn't kept: coming back opens the whole list, with the
	// filter the search was made under.
	admin.List("posts").Filter("status", []string{"published"}).Search(published.Title).SearchColumn("body", published.Body)
	if state := admin.List("posts").AssertFilterIndicators("Status: Published").Table().State; state.Search != "" || len(state.SearchColumns) != 0 {
		t.Errorf("the restored state is %+v, want no search", state)
	}
}

func TestATableMayKeepItsSearchInTheSession(t *testing.T) {
	client := newClient(t)
	goCat := client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Go" })
	rust := client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Rust" })

	admin := adminPanel(t, client)
	admin.List("categories").Search("Go")
	admin.List("categories").AssertCanSeeRecords(goCat).AssertCanNotSeeRecords(rust)
}

func TestSimplePaginationDoesNotCount(t *testing.T) {
	client := newClient(t)
	client.CreateMany(12, testapp.Events)

	list := adminPanel(t, client).List("events")
	if meta := list.Table().Meta; meta.Total != -1 || !meta.HasMore || meta.From != 1 || meta.To != 10 {
		t.Errorf("the first page's meta is %+v", meta)
	}
	list.Page(2)
	if meta := list.Table().Meta; meta.HasMore || meta.From != 11 || meta.To != 12 {
		t.Errorf("the last page's meta is %+v", meta)
	}

	props := tableProps(t, list)
	if props.Pagination != wire.PaginationSimple || props.PollMS != 5000 || props.EmptyState.Heading != "No events" {
		t.Errorf("the table's props are %+v", props)
	}
}

func tableProps(t *testing.T, list *tungstentest.ListTester) wire.TableProps {
	t.Helper()

	encoded, err := json.Marshal(list.TableNode().Props)
	if err != nil {
		t.Fatal(err)
	}
	var props wire.TableProps
	if err := json.Unmarshal(encoded, &props); err != nil {
		t.Fatal(err)
	}

	return props
}

func TestBulkDeleteDeletesTheSelectedRecordsInScope(t *testing.T) {
	client := newClient(t)
	posts := client.CreateMany(3, testapp.Posts)
	hidden := client.Create(testapp.Posts, status("hidden"))

	adminPanel(t, client).List("posts").
		Select(posts[0], posts[1], hidden).
		CallBulkAction("delete").
		AssertStatus(http.StatusOK).
		AssertNotified("Deleted").
		AssertCanSeeRecords(posts[2]).
		AssertCount(1)

	client.AssertModelMissing(&posts[0])
	client.AssertModelMissing(&posts[1])
	// The hidden post is outside the resource's scope, so its key is dropped.
	client.AssertModelExists(&hidden)
}

func TestBulkDeleteOverAllMatchingRespectsTheQueryScopeAndAuthorization(t *testing.T) {
	client := newClient(t)
	drafts := client.CreateMany(3, testapp.Posts)
	published := client.Create(testapp.Posts, status("published"))
	locked := client.Create(testapp.Posts, status("locked"))
	hidden := client.Create(testapp.Posts, status("hidden"))

	list := adminPanel(t, client).List("posts").
		Filter("status", []string{"draft", "locked"}).
		SelectAllMatching().
		Deselect(drafts[2]).
		CallBulkAction("delete").
		AssertStatus(http.StatusOK)

	if ns := list.Notifications(); len(ns) != 1 || ns[0].Title != "Deleted" || !strings.Contains(ns[0].Body, "1 of 3") {
		t.Errorf("the notifications are %+v", ns)
	}
	client.AssertModelMissing(&drafts[0])
	client.AssertModelMissing(&drafts[1])
	client.AssertModelExists(&drafts[2]) // deselected
	client.AssertModelExists(&locked)    // skipped: the user may not delete it
	client.AssertModelExists(&published) // not matched by the filter
	client.AssertModelExists(&hidden)    // outside the resource's scope
}

func TestBulkActionsNeedTheirAbility(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts)
	readOnly := client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Email = testapp.ReadOnlyEmail })

	list := tungstentest.Panel(t, client, "admin").ActingAs(&readOnly).List("posts")
	// Delete gives its reason, so the read-only admin sees it disabled.
	var actions []string
	for _, node := range list.TableNode().Slots["bulkActions"] {
		p := node.Props.(map[string]any)
		actions = append(actions, fmt.Sprintf("%s %v %v", node.ID, p["disabled"], p["tooltip"]))
	}
	want := []string{"table.main.bulk.delete true You may not delete posts in bulk.", "table.main.bulk.feature <nil> <nil>"}
	if !slices.Equal(actions, want) {
		t.Errorf("the read-only admin sees the bulk actions %q, want %q", actions, want)
	}
	list.SelectAllMatching().CallBulkAction("delete").AssertStatus(http.StatusForbidden)
	client.AssertModelExists(&post)
}

func TestChunkedBulkActionsRunOverEveryChunk(t *testing.T) {
	client := newClient(t)
	client.CreateMany(5, testapp.Posts)

	adminPanel(t, client).List("posts").SelectAllMatching().CallBulkAction("feature").AssertNotified("Done")
	client.AssertDatabaseCount("posts", 5)
	client.AssertDatabaseMissing("posts", db.Values{"featured": false})
}

func TestBulkActionsRefuseMoreRecordsThanTheLimit(t *testing.T) {
	client := newClient(t)
	client.CreateMany(21, testapp.Posts)

	adminPanel(t, client).List("posts").SelectAllMatching().CallBulkAction("delete").
		AssertNotified("Too many records selected")
	client.AssertDatabaseCount("posts", 21)
}

func TestAnAllMatchingSelectionIsParsedWithTheAllowlist(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts)
	list := adminPanel(t, client).List("posts")
	page := list.PageProps()

	for _, query := range []string{"sort=body", "filters[secret]=1", "%zz"} {
		list.RunAction(wire.ActionRun{
			Route: page.Route, Signature: page.Signature, Action: "table.main.bulk.delete",
			Selection: &wire.Selection{All: true, Query: query},
		}).AssertStatus(http.StatusBadRequest)
	}
	list.RunAction(wire.ActionRun{Route: page.Route, Signature: page.Signature, Action: "table.main.bulk.delete"}).
		AssertStatus(http.StatusUnprocessableEntity)
	client.AssertModelExists(&post)
}

func TestHeaderActionsRunAndHideAsDeclared(t *testing.T) {
	client := newClient(t)
	draft := client.Create(testapp.Posts)

	list := adminPanel(t, client).List("posts")
	header := list.TableNode().Slots["headerActions"]
	if len(header) != 1 || header[0].ID != "table.main.header.feature_drafts" {
		t.Fatalf("the header actions are %+v", header)
	}
	list.CallHeaderAction("feature_drafts").AssertNotified("Drafts featured")
	client.AssertDatabaseHas("posts", db.Values{"id": draft.ID, "featured": true})

	list.CallHeaderAction("never").AssertStatus(http.StatusForbidden)
}

func TestABulkActionThatSkipsEveryRecordSaysNothingChanged(t *testing.T) {
	client := newClient(t)
	locked := client.Create(testapp.Posts, status("locked"))

	adminPanel(t, client).List("posts").Select(locked).CallBulkAction("delete").AssertNotified("Nothing changed")
	client.AssertModelExists(&locked)
}
