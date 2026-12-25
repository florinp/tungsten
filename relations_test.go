package tungsten_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

func keyText(key int64) string { return fmt.Sprint(key) }

func TestASearchableBelongsToSelectSearchesOnTheServer(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	ada := client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Name = "Ada Lovelace" })
	client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Name = "Alan Turing" })
	client.Create(testapp.Users, func(u *testapp.User) { u.Name = "Adam Smith" })

	f := admin.Create("articles")
	f.SearchOptions("author_id", "Ad").AssertOptions("Ada Lovelace")
	// The select ships no options: they are searched.
	var props wire.SelectProps
	tungstentest.DecodeProps(t, f.Field("author_id"), &props)
	if !props.Remote || len(props.Options) != 0 {
		t.Errorf("the author select is %+v, want remote with no options", props)
	}

	f.Fill(tungstentest.State{"title": "Notes", "author_id": keyText(ada.ID)}).Submit().AssertHasNoErrors()
	client.AssertDatabaseHas("articles", db.Values{"title": "Notes", "author_id": ada.ID})
}

func TestOptionsSearchReturnsOnlyRecordsTheScopeAllows(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Visible post" })
	hidden := client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Hidden post"; p.Status = "hidden" })
	client.Create(testapp.Users, func(u *testapp.User) { u.Name = "Not an admin" })

	f := admin.Create("articles")
	f.SearchOptions("post_id", "post").AssertOptions("Visible post")
	// RelationshipQuery narrows the authors to admins.
	f.SearchOptions("author_id", "Not an").AssertOptions()

	// A key outside the scope is refused on submit.
	f.Fill(tungstentest.State{"title": "Notes", "post_id": keyText(hidden.ID)}).Submit().AssertHasErrors("post_id")
}

func TestTheOptionsEndpointIsAuthorized(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	f := admin.Create("articles")

	// A hidden field doesn't answer.
	f.Set("title", "secret")
	if res := f.SearchOptionsResponse("post_id", ""); res.Status != http.StatusNotFound && res.Status != http.StatusForbidden {
		t.Errorf("searching a hidden field answered %d", res.Status)
	}
	f.Set("title", "")

	// A forged page signature is refused.
	forged := wire.OptionsRequest{PageRef: wire.PageRef{Route: "admin.articles.create", Signature: "forged"}, Schema: "form", Field: f.Field("author_id").ID}
	if res := admin.Client().PostJSON("/admin/-/options", forged); res.Status != http.StatusForbidden {
		t.Errorf("a forged search answered %d, want 403", res.Status)
	}

	// Somebody without panel access is refused, even with a signed page.
	user := client.Create(testapp.Users)
	signed := forged
	signed.PageRef = wire.PageRef{Route: f.PageProps().Route, Signature: f.PageProps().Signature}
	if res := client.NewBrowser().ActingAs(&user).PostJSON("/admin/-/options", signed); res.Status != http.StatusForbidden {
		t.Errorf("a user without access answered %d, want 403", res.Status)
	}
}

func TestACheckboxListSyncsAManyToManyRelationship(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	cats := client.CreateMany(3, testapp.Categories)
	article := client.Create(testapp.Articles)
	ctx := client.Context()
	if err := model.AttachTo(ctx, &article, "categories", cats[0].ID); err != nil {
		t.Fatal(err)
	}

	f := admin.Edit("articles", article)
	f.AssertFormState(tungstentest.State{"categories": []string{keyText(cats[0].ID)}})
	f.Set("categories", []string{keyText(cats[1].ID), keyText(cats[2].ID)}).Submit().AssertHasNoErrors()

	client.AssertDatabaseMissing("article_category", db.Values{"article_id": article.ID, "category_id": cats[0].ID})
	client.AssertDatabaseHas("article_category", db.Values{"article_id": article.ID, "category_id": cats[1].ID})
	client.AssertDatabaseHas("article_category", db.Values{"article_id": article.ID, "category_id": cats[2].ID})

	// An unknown key is refused.
	admin.Edit("articles", article).Set("categories", []string{"999"}).Submit().AssertHasErrors("categories")
}

func TestARelationshipRepeaterSavesHasManyRecords(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	article := client.Create(testapp.Articles)
	first := client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &article.ID; c.Body = "First" })
	gone := client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &article.ID; c.Body = "Gone"; c.Position = 1 })
	other := client.Create(testapp.Comments, func(c *testapp.Comment) { c.Body = "Someone else's" })

	f := admin.Edit("articles", article)
	f.AssertFormState(tungstentest.State{"comments": []map[string]any{
		{"id": keyText(first.ID), "body": "First"},
		{"id": keyText(gone.ID), "body": "Gone"},
	}})
	f.Set("comments", []any{
		map[string]any{"body": "New"},
		map[string]any{"id": keyText(first.ID), "body": "First, edited"},
		// Another record's comment can't be taken over: it becomes new.
		map[string]any{"id": keyText(other.ID), "body": "Taken"},
	}).Submit().AssertHasNoErrors()

	client.AssertDatabaseHas("comments", db.Values{"id": first.ID, "body": "First, edited", "position": 1})
	client.AssertDatabaseHas("comments", db.Values{"article_id": article.ID, "body": "New", "position": 0})
	client.AssertDatabaseMissing("comments", db.Values{"id": gone.ID})
	client.AssertDatabaseHas("comments", db.Values{"id": other.ID, "body": "Someone else's"})
	client.AssertDatabaseHas("comments", db.Values{"article_id": article.ID, "body": "Taken", "position": 2})
}

func TestRelationColumnsShowSortAndSearch(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	ada := client.Create(testapp.Users, func(u *testapp.User) { u.Name = "Ada" })
	zed := client.Create(testapp.Users, func(u *testapp.User) { u.Name = "Zed" })
	a := client.Create(testapp.Articles, func(a *testapp.Article) { a.AuthorID = &zed.ID })
	b := client.Create(testapp.Articles, func(a *testapp.Article) { a.AuthorID = &ada.ID })
	client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &a.ID })
	client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &a.ID })
	cat := client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Go" })
	if err := model.AttachTo(client.Context(), &b, "categories", cat.ID); err != nil {
		t.Fatal(err)
	}

	list := admin.List("articles")
	list.AssertCell(a, "author.name", "Zed").AssertCell(a, "comments_count", "2").AssertCell(b, "comments_count", "0")
	list.AssertCell(b, "categories.name", "Go")
	list.SortBy("author.name").AssertRecordOrder(b, a)
	list.SortBy("-comments_count").AssertRecordOrder(a, b)
	list.Search("Zed").AssertCanSeeRecords(a).AssertCanNotSeeRecords(b)
}

func TestARelationManagerListsAndCreatesHasManyRecords(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	article := client.Create(testapp.Articles)
	mine := client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &article.ID; c.Body = "Mine" })
	loose := client.Create(testapp.Comments, func(c *testapp.Comment) { c.Body = "Loose" })

	f := admin.Edit("articles", article)
	comments := f.Relation("comments").AssertCanSeeRecords(mine).AssertCanNotSeeRecords(loose)

	comments.MountAction("create").SetActionData(tungstentest.State{"body": "Added"}).CallAction().AssertHasNoActionErrors()
	client.AssertDatabaseHas("comments", db.Values{"article_id": article.ID, "body": "Added"})

	// Associate offers the comments that aren't the article's, and sets
	// their key.
	a := comments.MountAction("associate")
	a.SearchOptions("records", "").AssertOptions("Loose")
	a.SetActionData(tungstentest.State{"records": []string{keyText(loose.ID)}}).CallAction().AssertHasNoActionErrors()
	client.AssertDatabaseHas("comments", db.Values{"id": loose.ID, "article_id": article.ID})

	comments.Reload().CallRecordAction("dissociate", mine)
	client.AssertDatabaseHas("comments", db.Values{"id": mine.ID, "article_id": nil})

	// The definition refuses delete without a reason, so the action is
	// hidden, not disabled.
	comments.Reload().AssertActionHidden("delete", loose)
	for _, row := range comments.Table().Rows {
		if a, ok := row.Actions["delete"]; ok {
			t.Errorf("row %s has delete %+v, want it hidden", row.Key, a)
		}
	}
}

func TestARelationManagerAttachesAndDetachesManyToManyRecords(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	article := client.Create(testapp.Articles)
	attached := client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Attached" })
	free := client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Free" })
	if err := model.AttachTo(client.Context(), &article, "categories", attached.ID); err != nil {
		t.Fatal(err)
	}

	cats := admin.Edit("articles", article).Relation("categories").AssertRecordOrder(attached)
	a := cats.MountAction("attach")
	a.SearchOptions("records", "").AssertOptions("Free")
	a.SetActionData(tungstentest.State{"records": []string{keyText(free.ID)}}).CallAction().AssertHasNoActionErrors()
	client.AssertDatabaseHas("article_category", db.Values{"article_id": article.ID, "category_id": free.ID})

	// Attaching a record twice, or one that doesn't exist, is refused.
	cats.Reload().MountAction("attach").SetActionData(tungstentest.State{"records": []string{keyText(free.ID)}}).CallAction().AssertHasActionErrors("records")

	cats.Reload().CallRecordAction("detach", attached)
	client.AssertDatabaseMissing("article_category", db.Values{"article_id": article.ID, "category_id": attached.ID})
	client.AssertDatabaseHas("categories", db.Values{"id": attached.ID})

	cats.Reload().Select(free).CallBulkAction("detach")
	client.AssertDatabaseCount("article_category", 0)
}

func TestRelationManagerActionsCheckTheOwnersEditPage(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	article := client.Create(testapp.Articles)
	other := client.Create(testapp.Articles)
	c := client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &other.ID })

	f := admin.Edit("articles", article)
	f.Relation("comments")
	// Another article's comment isn't in this article's relation.
	run := wire.ActionRun{
		PageRef:    wire.PageRef{Route: f.PageProps().Route, PageKey: f.PageProps().RecordKey, Signature: f.PageProps().Signature},
		ActionCall: wire.ActionCall{Action: "table.comments.record.dissociate", RecordKey: keyText(c.ID)},
		Data:       map[string]any{},
	}
	f.RunAction(run)
	client.AssertDatabaseHas("comments", db.Values{"id": c.ID, "article_id": other.ID})
}

// badArticles is ArticleResource with one mistake, set by Form or Table.
type badArticles struct {
	testapp.ArticleResource
	form  func(s *schema.Schema) *schema.Schema
	table func(t *table.Table[testapp.Article]) *table.Table[testapp.Article]
}

func (b badArticles) Form(s *schema.Schema) *schema.Schema {
	if b.form != nil {
		return b.form(s)
	}
	return b.ArticleResource.Form(s)
}

func (b badArticles) Table(t *table.Table[testapp.Article]) *table.Table[testapp.Article] {
	if b.table != nil {
		return b.table(t)
	}
	return b.ArticleResource.Table(t)
}

func TestRelationshipMistakesFailAtStartup(t *testing.T) {
	cases := map[string]struct {
		res  badArticles
		want string
	}{
		"an unknown relationship": {badArticles{form: func(s *schema.Schema) *schema.Schema {
			return s.Components(form.Select("editor_id").Relationship("editor", "name"))
		}}, `has no relationship "editor"`},
		"a belongs_to select not named after its key": {badArticles{form: func(s *schema.Schema) *schema.Schema {
			return s.Components(form.Select("author").Relationship("author", "name"))
		}}, `author_id`},
		"a relationship inside a repeater": {badArticles{form: func(s *schema.Schema) *schema.Schema {
			return s.Components(form.Repeater("links").Schema(form.Select("author_id").Relationship("author", "name")))
		}}, "inside repeater items"},
		"a count without its field": {badArticles{table: func(t *table.Table[testapp.Article]) *table.Table[testapp.Article] {
			return t.Columns(t.Count("categories"))
		}}, "CategoriesCount *int `json:\"categories_count,omitzero\" model:\"count\"`"},
		"an unknown relation column": {badArticles{table: func(t *table.Table[testapp.Article]) *table.Table[testapp.Article] {
			return t.Columns(t.Text("editor.name"))
		}}, `no relationship "editor"`},
	}
	for name, c := range cases {
		err := resource.New[testapp.Article](c.res).Check()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Check() = %v, want %q", name, err, c.want)
		}
	}
}

// hiddenComments is the articles resource with a comments relation
// manager the user may not see.
type hiddenComments struct{ testapp.ArticleResource }

func (hiddenComments) Relations() []resource.Relation {
	return []resource.Relation{resource.Manage[testapp.Article, testapp.Comment]("comments", deniedComments{})}
}

type deniedComments struct{ testapp.CommentsRelation }

func (deniedComments) Can(_ resource.Context, a resource.Ability, _ *testapp.Comment) error {
	if a == resource.ViewAny {
		return auth.Deny("")
	}
	return nil
}

func TestARelationManagerTheUserMayNotSeeTakesNoRequests(t *testing.T) {
	p := panel.New[testapp.User]("hidden").UseAppLogin("login").
		Resources(resource.New[testapp.Article](hiddenComments{}))
	client := laraveltest.New(t, testapp.OptionsWith(testapp.Panel(), p), testEnv, laraveltest.RefreshDatabase)
	admin := client.Create(testapp.Users, testapp.Admin)
	hidden := tungstentest.Panel(t, client, "hidden").ActingAs(&admin)
	article := client.Create(testapp.Articles)
	c := client.Create(testapp.Comments, func(c *testapp.Comment) { c.ArticleID = &article.ID; c.Body = "Kept" })

	f := hidden.Edit("articles", article)
	if tabs := f.PageProps().Relations; len(tabs) != 0 {
		t.Fatalf("the edit page shows the relation tabs %v, want none", tabs)
	}
	ref := wire.PageRef{Route: f.PageProps().Route, PageKey: f.PageProps().RecordKey, Signature: f.PageProps().Signature}

	// Mounting, running and searching the relation's actions are refused.
	mount := hidden.MountRequest(wire.MountRequest{PageRef: ref, ActionCall: wire.ActionCall{Action: "table.comments.header.create"}})
	if mount.Status != http.StatusForbidden && mount.Status != http.StatusNotFound {
		t.Errorf("mounting the hidden relation's create action answered %d, want 403 or 404", mount.Status)
	}
	run := f.RunAction(wire.ActionRun{PageRef: ref, ActionCall: wire.ActionCall{Action: "table.comments.record.edit", RecordKey: keyText(c.ID)}, Data: map[string]any{"body": "Changed"}})
	if run.Status != http.StatusForbidden && run.Status != http.StatusNotFound {
		t.Errorf("running the hidden relation's edit action answered %d, want 403 or 404", run.Status)
	}
	client.AssertDatabaseHas("comments", db.Values{"id": c.ID, "body": "Kept"})
	create := f.RunAction(wire.ActionRun{PageRef: ref, ActionCall: wire.ActionCall{Action: "table.comments.header.create"}, Data: map[string]any{"body": "New"}})
	if create.Status != http.StatusForbidden && create.Status != http.StatusNotFound {
		t.Errorf("running the hidden relation's create action answered %d, want 403 or 404", create.Status)
	}
	client.AssertDatabaseMissing("comments", db.Values{"body": "New"})
}

func TestOptionsSearchTreatsLikeWildcardsAsText(t *testing.T) {
	client := newClient(t)
	admin := adminPanel(t, client)
	client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Name = "Ada 100%" })
	client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Name = "Alan_Turing" })
	client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Name = "Grace" })

	f := admin.Create("articles")
	f.SearchOptions("author_id", "%").AssertOptions("Ada 100%")
	f.SearchOptions("author_id", "_").AssertOptions("Alan_Turing")
}
