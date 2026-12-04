package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func admin(t *testing.T, client *laraveltest.Client) *tungstentest.PanelTester {
	t.Helper()

	user := client.Create(factories.User, factories.Admin)

	return tungstentest.Panel(t, client, "admin").ActingAs(&user)
}

func TestAdminsSeeThePostsTable(t *testing.T) {
	client := tests.New(t)
	posts := client.CreateMany(3, factories.Post)

	list := admin(t, client).List("posts").AssertCanSeeRecords(posts[0], posts[1], posts[2]).AssertCount(3)

	nav := list.Response().Prop[[]map[string]any]("tungsten.navigation")
	if len(nav) != 3 || nav[1]["label"] != "Content" || nav[2]["label"] != "Examples" {
		t.Errorf("the navigation is %v", nav)
	}
}

func TestSortingPostsByTitle(t *testing.T) {
	client := tests.New(t)
	b := client.Create(factories.Post, func(p *models.Post) { p.Title = "Banana" })
	a := client.Create(factories.Post, func(p *models.Post) { p.Title = "Apple" })
	c := client.Create(factories.Post, func(p *models.Post) { p.Title = "Cherry" })

	admin(t, client).List("posts").
		SortBy("title").AssertRecordOrder(a, b, c).
		SortBy("-title").AssertRecordOrder(c, b, a)
}

func TestPagingThroughPosts(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(12, factories.Post)

	list := admin(t, client).List("posts").Page(2)
	if meta := list.Table().Meta; meta.Page != 2 || meta.From != 11 || meta.To != 12 {
		t.Errorf("page 2's meta is %+v", meta)
	}
}

func TestCreatingAPostWithoutATitle(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Create("posts").
		Fill(tungstentest.State{"title": "", "body": "Text"}).
		Submit().
		AssertHasErrors("title").
		AssertErrorMessage("title", "The Title field is required.")

	client.AssertDatabaseCount("posts", 0)
}

func TestCreatingAPost(t *testing.T) {
	client := tests.New(t)

	form := admin(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Hello", "body": "World", "status": "published", "published_at": "2026-12-01T09:30:00Z", "featured": true}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Created")

	if page := form.PageProps(); page.Kind != "resource.edit" {
		t.Errorf("after creating, the page is %q, want the edit page", page.Kind)
	}
	client.AssertDatabaseHas("posts", db.Values{"title": "Hello", "slug": "hello", "status": "published", "featured": true})
}

func TestTheSlugFollowsTheTitleWithOneRequestPerBlur(t *testing.T) {
	client := tests.New(t)

	form := admin(t, client).Create("posts").
		Set("title", "My First Post").
		AssertFormState(tungstentest.State{"slug": "my-first-post"})
	if form.EvalCount() != 1 {
		t.Errorf("leaving the title sent %d requests, want 1", form.EvalCount())
	}
	if live := form.Field("title").Live; live == nil || live.On != "blur" {
		t.Errorf("the title's live trigger is %+v, want on blur", live)
	}
}

func TestThePublishDateIsAskedForOnlyForPublishedPosts(t *testing.T) {
	client := tests.New(t)

	admin(t, client).Create("posts").
		AssertFieldDisabled("published_at").
		Fill(tungstentest.State{"title": "Draft", "slug": "draft", "published_at": "2026-12-01T09:30:00Z"}).
		Submit().
		AssertHasNoErrors()
	client.AssertDatabaseHas("posts", db.Values{"slug": "draft", "published_at": nil})

	admin(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Live", "slug": "live", "status": "published"}).
		AssertFieldEnabled("published_at").
		AssertFieldRequired("published_at").
		Submit().
		AssertErrorMessage("published_at", "The Published at field is required.")
}

func TestTwoPostsCannotShareASlug(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post, func(p *models.Post) { p.Slug = "taken" })

	admin(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Other", "slug": "taken"}).
		Submit().
		AssertHasErrors("slug")
}

func TestEditingAPost(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(p *models.Post) { p.Title = "Old" })

	admin(t, client).Edit("posts", post.ID).
		AssertFormState(tungstentest.State{"title": "Old"}).
		Fill(tungstentest.State{"title": "New"}).
		Submit().
		AssertHasNoErrors().
		AssertNotified("Saved")

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "title": "New"})
}

func TestDeletingAPost(t *testing.T) {
	client := tests.New(t)
	posts := client.CreateMany(2, factories.Post)

	admin(t, client).List("posts").
		CallRecordAction("delete", posts[0]).
		AssertNotified("Deleted").
		AssertCanNotSeeRecords(posts[0]).
		AssertCanSeeRecords(posts[1])

	client.AssertModelMissing(&posts[0])
}

func TestNonAdminsAreForbidden(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	member := client.ActingAs(&user)

	member.Get("/admin/posts").AssertForbidden()
	member.PostJSON("/admin/-/actions/run", map[string]any{}).AssertStatus(http.StatusForbidden)
}

func TestGuestsAreSentToEachPanelsLoginPage(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/admin/posts").AssertRedirect("/admin/login")
	client.WithoutRedirects().Get("/app/posts").AssertRedirect("/login")
	client.Get("/admin/login").AssertOK().AssertSee("Sign in to Blog Admin")
}

func TestAdminsCanSignIn(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, factories.Admin, func(u *models.User) { u.Email = "admin@example.com" })
	panel := tungstentest.Panel(t, client, "admin")

	// The panel returns users to the page they asked for.
	panel.Visit("/posts")
	panel.Login("admin@example.com", "password").AssertHasNoErrors().AssertRedirectedTo("/admin/posts")
	client.Get("/admin/posts").AssertOK()
}

// A featured post can't be deleted. Delete stays in its place, disabled,
// and says why, so the user isn't left wondering where it went.
func TestDeletingAFeaturedPostIsRefusedWithAReason(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(p *models.Post) { p.Featured = true })
	reason := "Unfeature the post before deleting it."

	list := admin(t, client).List("posts").AssertActionDisabled("delete", reason, post)
	admin(t, client).Edit("posts", post).AssertActionDisabled("delete", reason)
	list.CallRecordAction("delete", post).AssertStatus(http.StatusForbidden)
	client.AssertModelExists(&post)
}
