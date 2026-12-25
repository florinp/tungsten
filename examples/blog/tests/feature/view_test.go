package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/wire"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestThePostViewPageShowsItsInfolist(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Name = "Ada" })
	post := client.Create(factories.Post, factories.Published, func(p *models.Post) {
		p.Title, p.Slug, p.AuthorID = "Hello", "hello", &author.ID
	})
	tag := client.Create(factories.Tag, func(t *models.Tag) { t.Name = "go" })
	if err := model.AttachTo(client.Context(), &post, "tags", tag.ID); err != nil {
		t.Fatal(err)
	}
	bob := client.Create(factories.Comment, func(c *models.Comment) { c.PostID = &post.ID; c.Author = "Bob"; c.Approved = true })

	view := admin(t, client).View("posts", post).
		AssertEntry("title", "Hello").
		AssertEntry("slug", "/posts/hello").
		AssertEntry("status", "Published").
		AssertEntryColor("status", "success").
		AssertEntry("author.name", "Ada").
		AssertEntry("tags.name", "go").
		AssertEntry("published_at", "1 day ago").
		AssertEntry("featured", "No").
		AssertEntry("comments_count", "1").
		// The comments are listed once, in their table, not in the infolist too.
		AssertEntryHidden("comments").
		AssertRecordStateHidden().
		AssertActionVisible("edit")

	// The relation managers are read-only here.
	view.Relation("comments").AssertActionHidden("create").AssertCanSeeRecords(bob)
	view.Relation("tags").AssertActionHidden("attach")

	// A draft hides its publish date.
	draft := client.Create(factories.Post)
	admin(t, client).View("posts", draft).AssertEntryHidden("published_at").AssertEntry("author.name", "")
}

func TestTheViewActionOpensTheViewPage(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	list := admin(t, client).List("posts")
	if url := list.Table().Rows[0].Actions["view"].URL; url != fmt.Sprintf("/admin/posts/%d", post.ID) {
		t.Errorf("the view action links to %q", url)
	}
	admin(t, client).Edit("posts", post).AssertActionVisible("view").AssertActionVisible("delete")
}

func TestTheKitchenSinkViewUsesEveryEntryType(t *testing.T) {
	client := tests.New(t)
	sink := client.Create(factories.KitchenSink, func(k *models.KitchenSink) {
		k.Name, k.Category, k.Price, k.Priority, k.Rating = "Sink", "tools", 1204.5, "high", 4
		k.Metadata = db.NewJSON(map[string]string{"material": "steel"})
		k.Variants = db.NewJSON([]models.KitchenSinkVariant{{SKU: "A1", Label: "Plain", Kind: "regular"}, {SKU: "B2", Label: "Deal", Kind: "sale", Discount: 20}})
	})

	view := admin(t, client).View("kitchen-sinks", sink)
	types := map[string]bool{}
	var visit func(nodes []wire.Node)
	visit = func(nodes []wire.Node) {
		for _, n := range nodes {
			types[n.Type] = true
			if n.Component != "" {
				types[n.Component] = true
			}
			visit(n.Children)
		}
	}
	visit(view.PageProps().Body)
	for _, want := range []string{"infolist", "entry.text", "entry.icon", "entry.image", "entry.color", "entry.key-value", "entry.repeatable", "custom", "app.rating-entry"} {
		if !types[want] {
			t.Errorf("the kitchen sink view has no %s", want)
		}
	}

	view.AssertEntry("headline", "Sink (tools)").
		AssertEntry("price", "$1,204.50").
		AssertEntry("metadata", "material: steel").
		AssertEntry("rating", "4").
		AssertEntry("variants.1.sku", "B2").
		AssertEntry("variants.1.discount", "20%").
		AssertEntryHidden("variants.0.discount").
		AssertEntryColor("category", "info").
		AssertRepeatableCount("variants", 2)
}
