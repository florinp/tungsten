package feature_test

import (
	"net/http"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func views(n int) func(p *models.Post) { return func(p *models.Post) { p.Views = n } }

func TestTheAdvancedFilterFindsPostsByNestedRules(t *testing.T) {
	client := tests.New(t)
	popular := client.Create(factories.Post, titled("Go generics"), views(900))
	quiet := client.Create(factories.Post, titled("Go modules"), views(3))
	star := client.Create(factories.Post, titled("Crabs"), views(5), featured)
	tag := client.Create(factories.Tag, func(x *models.Tag) { x.Name = "rust" })
	if err := model.AttachTo(client.Context(), &star, "tags", tag.ID); err != nil {
		t.Fatal(err)
	}

	panel := admin(t, client)
	list := panel.List("posts")
	list.QueryBuilder("advanced", tungstentest.All(
		tungstentest.Rule("title", "contains", "go"),
		tungstentest.Any(tungstentest.Rule("views", "at_least", "100"), tungstentest.Rule("featured", "true", nil)),
	)).AssertCanSeeRecords(popular).AssertCanNotSeeRecords(quiet, star).
		AssertFilterIndicators(`Advanced: Title contains “go” and (Views is at least 100 or Featured is true)`)
	list.QueryBuilder("advanced", tungstentest.All(tungstentest.Rule("tags", "related_to", []string{"rust"}))).
		AssertCanSeeRecords(star).AssertCount(1)
	list.QueryBuilder("advanced", tungstentest.All(tungstentest.Not(tungstentest.Rule("tags", "has_min", "1")))).
		AssertCanSeeRecords(popular, quiet).AssertCount(2)

	panel.Client().Get(`/admin/posts?filters[advanced]={"type":"and","rules":[{"constraint":"password","operator":"contains","value":"x"}]}`).
		AssertStatus(http.StatusBadRequest)
}

func TestPostsGroupByStatusWithSummariesOfViews(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, views(10))
	client.Create(factories.Post, views(30))
	client.Create(factories.Post, views(1000), factories.Published)

	admin(t, client).List("posts").
		AssertSummary("views", "Sum", "1,040").
		AssertSummary("views", "Average", "347").
		AssertSummary("views", "Range", "10 – 1,000").
		GroupBy("status").
		AssertGroups("Draft", "Published").
		AssertGroupCount("Draft", 2).
		AssertGroupSummary("Draft", "views", "Sum", "40")
}

func TestAdminsDragCategoriesIntoOrder(t *testing.T) {
	client := tests.New(t)
	at := func(name string, n int) func(c *models.Category) {
		return func(c *models.Category) { c.Name, c.SortOrder = name, n }
	}
	a := client.Create(factories.Category, at("Go", 1))
	b := client.Create(factories.Category, at("Laravel", 2))
	c := client.Create(factories.Category, at("Design", 3))

	admin(t, client).List("categories").StartReordering().
		AssertRecordOrder(a, b, c).
		Reorder(c, a, b).
		AssertRecordOrder(c, a, b)
	client.AssertDatabaseHas("categories", db.Values{"id": c.ID, "sort_order": 1})
	client.AssertDatabaseHas("categories", db.Values{"id": b.ID, "sort_order": 3})
}

func TestTheGlobalSearchFindsPostsTagsAndAuthors(t *testing.T) {
	client := tests.New(t)
	writer := client.Create(factories.User, factories.Admin, func(u *models.User) { u.Name = "Rob Pike" })
	reader := client.Create(factories.User, func(u *models.User) { u.Name = "Rob Reader" })
	post := client.Create(factories.Post, titled("Robust servers"), func(p *models.Post) { p.AuthorID = &writer.ID })
	client.Create(factories.Tag, func(x *models.Tag) { x.Name = "robotics" })

	admin(t, client).GlobalSearch("rob").
		AssertGroups("posts", "tags", "authors").
		AssertSees("Robust servers", "robotics", "Rob Pike").
		// Authors are admins: the resource's query leaves readers out.
		AssertDoesNotSee(reader.Name).
		AssertResultURL("Robust servers", "/admin/posts/"+strconv.FormatInt(post.ID, 10))
	results := admin(t, client).GlobalSearch("robust").Results()
	if d := results.Groups[0].Results[0].Details; len(d) != 2 || d[1].Value != "Rob Pike" {
		t.Errorf("the post's details are %+v, want its author", d)
	}
}
