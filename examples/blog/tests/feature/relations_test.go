package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func key(id int64) string { return fmt.Sprint(id) }

// A post with an author, tags, comments and a cover round-trips through
// its edit form: what is saved is what the form shows next time.
func TestAPostWithItsRelationsRoundTrips(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local", "public"))
	panel := admin(t, client)
	ada := client.Create(factories.User, factories.Admin, func(u *models.User) { u.Name = "Ada Lovelace" })
	client.Create(factories.User, func(u *models.User) { u.Name = "Ada Writer" })
	golang := client.Create(factories.Tag, func(t *models.Tag) { t.Name = "go" })
	react := client.Create(factories.Tag, func(t *models.Tag) { t.Name = "react" })
	post := client.Create(factories.Post)

	f := panel.Edit("posts", post)
	// The author is searched on the server, among admins only.
	f.SearchOptions("author_id", "Ada").AssertOptions("Ada Lovelace")
	f.SearchOptions("tags", "re").AssertOptions("react")
	f.Fill(tungstentest.State{
		"author_id": key(ada.ID),
		"tags":      []string{key(golang.ID), key(react.ID)},
		"comments": []any{
			map[string]any{"author": "Grace", "body": "Nice post.", "approved": true},
			map[string]any{"author": "Linus", "body": "Needs benchmarks.", "approved": false},
		},
	}).Upload("cover", tungstentest.Image("cover.png", 8, 8)).Submit().AssertHasNoErrors()

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "author_id": ada.ID})
	client.AssertDatabaseHas("post_tag", db.Values{"post_id": post.ID, "tag_id": golang.ID})
	client.AssertDatabaseHas("post_tag", db.Values{"post_id": post.ID, "tag_id": react.ID})
	client.AssertDatabaseHas("comments", db.Values{"post_id": post.ID, "author": "Grace", "position": 0})
	client.AssertDatabaseHas("comments", db.Values{"post_id": post.ID, "author": "Linus", "position": 1})

	saved, err := model.Find[models.Post](client.Context(), post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Cover == nil || !strings.HasPrefix(*saved.Cover, "covers/") {
		t.Fatalf("the cover is %v", saved.Cover)
	}
	client.Disk("public").AssertExists(*saved.Cover)

	again := panel.Edit("posts", post)
	again.AssertFormState(tungstentest.State{
		"author_id": key(ada.ID),
		"tags":      []string{key(golang.ID), key(react.ID)},
	})
	comments, _ := again.State()["comments"].([]any)
	if len(comments) != 2 || comments[0].(map[string]any)["author"] != "Grace" {
		t.Errorf("the comments are %v", comments)
	}

	// The list shows the relations.
	panel.List("posts").
		AssertCell(post, "author.name", "Ada Lovelace").
		AssertCell(post, "tags.name", "go, react").
		AssertCell(post, "comments_count", "2")
}

func TestACoverSurvivesAFailedValidation(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local", "public"))
	panel := admin(t, client)

	f := panel.Create("posts").Upload("cover", tungstentest.Image("cover.png", 8, 8))
	f.Submit().AssertHasErrors("title")

	f.Fill(tungstentest.State{"title": "Covered", "slug": "covered"}).Submit().AssertHasNoErrors()
	post, err := model.Query[models.Post]().WhereEq("slug", "covered").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if post.Cover == nil {
		t.Fatal("the post has no cover")
	}
	client.Disk("public").AssertExists(*post.Cover)
}

func TestStagedUploadsAreRemovedAfterADay(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local", "public"))
	admin(t, client).Create("posts").Upload("cover", tungstentest.Image("cover.png", 8, 8))
	count := func() int {
		n := 0
		for range client.Disk("local").AllFiles(client.Context(), "tungsten-tmp") {
			n++
		}
		return n
	}

	next := time.Now().Truncate(time.Hour).Add(time.Hour)
	client.TravelTo(next).Command("schedule:run").AssertSuccessful()
	if count() != 1 {
		t.Fatalf("within a day %d staged files remain, want 1", count())
	}
	client.TravelTo(next.Add(24 * time.Hour)).Command("schedule:run").AssertSuccessful()
	if count() != 0 {
		t.Errorf("a day later %d staged files remain, want 0", count())
	}
}

func TestThePostsCommentsAndTagsAreManagedUnderItsForm(t *testing.T) {
	client := tests.New(t)
	panel := admin(t, client)
	post := client.Create(factories.Post)
	other := client.Create(factories.Post)
	mine := client.Create(factories.Comment, func(c *models.Comment) { c.PostID = &post.ID; c.Author = "Mine" })
	stray := client.Create(factories.Comment, func(c *models.Comment) { c.Author = "Stray" })
	theirs := client.Create(factories.Comment, func(c *models.Comment) { c.PostID = &other.ID; c.Author = "Theirs" })
	tag := client.Create(factories.Tag, func(t *models.Tag) { t.Name = "go" })

	f := panel.Edit("posts", post)
	comments := f.Relation("comments").AssertCanSeeRecords(mine).AssertCanNotSeeRecords(stray, theirs)

	// Associate offers the comments of no post or another post, which it
	// moves, but not this post's own.
	a := comments.MountAction("associate")
	a.SearchOptions("records", "").AssertOptions("Stray", "Theirs")
	a.SetActionData(tungstentest.State{"records": []string{key(stray.ID)}}).CallAction().AssertHasNoActionErrors()
	client.AssertDatabaseHas("comments", db.Values{"id": stray.ID, "post_id": post.ID})

	comments.Reload().CallRecordAction("dissociate", mine)
	client.AssertDatabaseHas("comments", db.Values{"id": mine.ID, "post_id": nil})

	comments.Reload().MountAction("create").
		SetActionData(tungstentest.State{"author": "New", "body": "Hello"}).CallAction().AssertHasNoActionErrors()
	client.AssertDatabaseHas("comments", db.Values{"post_id": post.ID, "author": "New"})

	tags := f.Relation("tags")
	tags.MountAction("attach").SetActionData(tungstentest.State{"records": []string{key(tag.ID)}}).CallAction().AssertHasNoActionErrors()
	client.AssertDatabaseHas("post_tag", db.Values{"post_id": post.ID, "tag_id": tag.ID})
	tags.Reload().CallRecordAction("detach", tag)
	client.AssertDatabaseMissing("post_tag", db.Values{"post_id": post.ID, "tag_id": tag.ID})
	client.AssertDatabaseHas("tags", db.Values{"id": tag.ID})
}
