package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func titled(title string) func(p *models.Post) { return func(p *models.Post) { p.Title = title } }

func featured(p *models.Post) { p.Featured = true }

func TestSearchingAndFilteringPosts(t *testing.T) {
	client := tests.New(t)
	draft := client.Create(factories.Post, titled("Gophers in spring"))
	published := client.Create(factories.Post, titled("Gophers in autumn"), factories.Published)
	star := client.Create(factories.Post, titled("Crabs"), factories.Published, featured)

	admin(t, client).List("posts").
		Search("gophers").AssertCanSeeRecords(draft, published).AssertCanNotSeeRecords(star).
		Filter("status", "published").AssertCanSeeRecords(published).AssertCount(1).
		AssertFilterIndicators("Status: Published").
		Search("").Filter("featured", true).AssertCanSeeRecords(star).AssertCount(1).
		ResetFilters().AssertCount(3)
}

func TestFilteringPostsByDate(t *testing.T) {
	client := tests.New(t)
	day := func(d int) func(p *models.Post) {
		return func(p *models.Post) {
			at := time.Date(2026, 11, d, 9, 0, 0, 0, time.UTC)
			p.Status, p.PublishedAt = models.PostPublished, &at
		}
	}
	early := client.Create(factories.Post, day(2))
	late := client.Create(factories.Post, day(20))

	admin(t, client).List("posts").
		Filter("published_between", tungstentest.State{"from": "2026-11-10"}).
		AssertCanSeeRecords(late).AssertCanNotSeeRecords(early).
		AssertFilterIndicators("From: Nov 10, 2026").
		Filter("published_between", tungstentest.State{"until": "2026-11-02"}).
		AssertCanSeeRecords(early).AssertCount(1)
}

func TestPostTabsCountTheirPosts(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(2, factories.Post)
	published := client.Create(factories.Post, factories.Published)

	admin(t, client).List("posts").
		AssertTabCount("drafts", 2).
		AssertTabCount("published", 1).
		Tab("published").AssertCanSeeRecords(published).AssertCount(1)
}

func TestPostColumnsCanBeToggled(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post)

	admin(t, client).List("posts").
		AssertColumnVisible("published_at").AssertColumnHidden("body").
		ShowColumn("body").HideColumn("published_at").
		AssertColumnVisible("body").AssertColumnHidden("published_at")
}

func TestAPostListLinkReproducesTheView(t *testing.T) {
	client := tests.New(t)
	a := client.Create(factories.Post, titled("Apple pie"), factories.Published)
	b := client.Create(factories.Post, titled("Apple tart"), factories.Published)
	client.Create(factories.Post, titled("Apple crumble"))

	list := admin(t, client).List("posts").Tab("published").Search("apple").SortBy("-title").ShowColumn("body")
	admin(t, client).ListAt("posts", list.Query()).
		AssertRecordOrder(b, a).AssertColumnVisible("body")
}

func TestSortingPostsOnAColumnThatIsNotSortableIsABadRequest(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Client().Get("/admin/posts?sort=body").AssertStatus(http.StatusBadRequest)
	admin(t, client).Client().Get("/admin/posts?sort=-password").AssertStatus(http.StatusBadRequest)
}

func TestPublishingSelectedPosts(t *testing.T) {
	client := tests.New(t)
	posts := client.CreateMany(3, factories.Post)

	admin(t, client).List("posts").
		Select(posts[0], posts[1]).
		CallBulkAction("publish").
		AssertNotified("Published")

	client.AssertDatabaseHas("posts", db.Values{"id": posts[0].ID, "status": "published"})
	client.AssertDatabaseHas("posts", db.Values{"id": posts[1].ID, "status": "published"})
	client.AssertDatabaseHas("posts", db.Values{"id": posts[2].ID, "status": "draft"})
}

func TestDeletingAllMatchingPostsSkipsFeaturedOnes(t *testing.T) {
	client := tests.New(t)
	drafts := client.CreateMany(2, factories.Post)
	star := client.Create(factories.Post, featured)
	published := client.Create(factories.Post, factories.Published)

	admin(t, client).List("posts").
		Tab("drafts").
		SelectAllMatching().
		CallBulkAction("delete").
		AssertNotified("Deleted")

	client.AssertModelMissing(&drafts[0])
	client.AssertModelMissing(&drafts[1])
	client.AssertModelExists(&star)      // its delete is denied
	client.AssertModelExists(&published) // outside the tab
}

func TestPublishingAllDrafts(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(2, factories.Post)

	admin(t, client).List("posts").CallHeaderAction("publish_drafts").AssertNotified("Drafts published")
	client.AssertDatabaseMissing("posts", db.Values{"status": "draft"})
}

func TestTheKitchenSinkTableShowsEveryColumnType(t *testing.T) {
	client := tests.New(t)
	sink := client.Create(factories.KitchenSink, func(k *models.KitchenSink) {
		k.Name, k.Color, k.Priority, k.Price = "Sink", "#10b981", "high", 12.5
	})

	list := admin(t, client).List("kitchen-sinks").
		AssertCell(sink, "name", "Sink").
		AssertCell(sink, "price", "$12.50").
		AssertCell(sink, "color", "#10b981").
		AssertCell(sink, "active", "Yes")
	cells := list.Table().Rows[0].Cells
	if img := cells["avatar"].Image; len(img) < 30 || img[:26] != "data:image/svg+xml;base64," {
		t.Errorf("the avatar cell's image is %q", img)
	}
	if icon := cells["priority"]; icon.Icon != "flame" || icon.Color != "danger" {
		t.Errorf("the priority cell is %+v", icon)
	}
	if meta := list.Table().Meta; meta.Total != -1 {
		t.Errorf("the kitchen sink table counts its records: %+v", meta)
	}
}

func TestFilteringKitchenSinks(t *testing.T) {
	client := tests.New(t)
	cheap := client.Create(factories.KitchenSink, func(k *models.KitchenSink) { k.Price, k.Category = 5, "tools" })
	dear := client.Create(factories.KitchenSink, func(k *models.KitchenSink) { k.Price, k.Category = 500, "garden" })
	open := client.Create(factories.KitchenSink, func(k *models.KitchenSink) { k.Price, k.EndsAt, k.Category = 50, nil, "garden" })

	admin(t, client).List("kitchen-sinks").
		Filter("category", []string{"garden"}).AssertCanSeeRecords(dear, open).AssertCanNotSeeRecords(cheap).
		Filter("ends_at", false).AssertCanSeeRecords(open).AssertCanNotSeeRecords(dear).
		ResetFilters().
		Filter("price_range", tungstentest.State{"min": "10", "max": "100"}).
		AssertCanSeeRecords(open).AssertCanNotSeeRecords(cheap, dear).
		AssertFilterIndicators("Price: $10 to $100")
}
