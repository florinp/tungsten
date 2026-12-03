package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEditingAPostInASlideOverWithAPreview(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(p *models.Post) { p.Title = "Old" })

	edit := admin(t, client).List("posts").MountAction("edit", post).
		AssertActionData(tungstentest.State{"title": "Old"}).
		SetActionData(tungstentest.State{"title": "New", "body": "Fresh text"})

	// The preview reads the slide-over's unsaved state.
	preview := edit.MountAction("preview").AssertMounted(2)
	if got := tungstentest.PropString(preview.Form().Form[0], "content"); got != "New" {
		t.Errorf("the preview's title is %q", got)
	}
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "Old"})

	// Closing the preview is the browser's business; the slide-over saves.
	edit = admin(t, client).List("posts").MountAction("edit", post).
		SetActionData(tungstentest.State{"title": "New", "slug": ""}).
		CallAction().
		AssertHasActionErrors("slug")
	edit.SetActionData(tungstentest.State{"slug": "new"}).
		CallAction().
		AssertHasNoActionErrors().
		AssertNotified("Saved").
		AssertMounted(0)
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "New", "slug": "new"})
}

func TestChangingAPostsStatusAsksForAPublishDate(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	modal := admin(t, client).List("posts").MountAction("change_status", post).
		AssertActionData(tungstentest.State{"status": "draft"}).
		SetActionData(tungstentest.State{"status": "published"}).
		CallAction().
		AssertHasActionErrors("published_at").
		AssertPageErrors()
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "status": "draft"})

	modal.SetActionData(tungstentest.State{"published_at": "2026-12-01T09:30:00Z"}).
		CallAction().
		AssertOutcome(wire.OutcomeSuccess).
		AssertNotified("Status changed")
	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "status": "published"})
}

func TestCategoriesAreManagedInModals(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.Category, func(c *models.Category) { c.Name, c.Slug = "Go", "go" })
	panel := admin(t, client)
	list := panel.List("categories")

	list.MountAction("create").
		SetActionData(tungstentest.State{"name": "Laravel News"}).
		AssertActionData(tungstentest.State{"slug": "laravel-news"}).
		CallAction().
		AssertNotified("Created").
		AssertMounted(0)
	client.AssertDatabaseHas("categories", db.Values{"name": "Laravel News", "slug": "laravel-news"})

	list.MountAction("create").
		SetActionData(tungstentest.State{"name": "Golang", "slug": "go"}).
		CallAction().
		AssertHasActionErrors("slug")

	list.MountAction("edit", existing).
		SetActionData(tungstentest.State{"description": "Gophers"}).
		CallAction().
		AssertNotified("Saved")
	client.AssertDatabaseHas("categories", db.Values{"id": existing.ID, "description": "Gophers"})

	// The View modal shows the category's infolist.
	list.MountAction("view", existing).AssertEntry("name", "Go").AssertEntry("slug", "go")
	panel.Client().Get("/admin/categories/create").AssertNotFound()
}
