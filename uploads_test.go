package tungsten_test

import (
	"encoding/json/v2"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

// newUploadClient is newClient with the local and public disks faked.
func newUploadClient(t *testing.T) *laraveltest.Client {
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
		laraveltest.FakeDisk("local", "public"),
	)
}

// staged returns the paths of the staged files on the local disk.
func staged(t *testing.T, client *laraveltest.Client) []string {
	t.Helper()

	var paths []string
	for p, err := range client.Disk("local").AllFiles(client.Context(), "tungsten-tmp") {
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}

	return paths
}

func TestAnUploadIsStagedThenMovedOnSave(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)

	f := admin.Create("articles").Fill(tungstentest.State{"title": "With a cover"})
	f.Upload("cover", tungstentest.Image("cover.png", 4, 4))
	if got := staged(t, client); len(got) != 1 {
		t.Fatalf("the staged files are %v, want one", got)
	}
	f.Submit().AssertHasNoErrors()

	article, err := model.Query[testapp.Article]().WhereEq("title", "With a cover").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if article.Cover == nil || !strings.HasPrefix(*article.Cover, "covers/") || !strings.HasSuffix(*article.Cover, ".png") {
		t.Fatalf("the cover is %v, want covers/<name>.png", article.Cover)
	}
	client.Disk("public").AssertExists(*article.Cover)
	if got := staged(t, client); len(got) != 0 {
		t.Errorf("the staged files are %v after the save, want none", got)
	}

	// The edit page shows the saved file; keeping it keeps it.
	edit := admin.Edit("articles", article)
	cover, _ := edit.State()["cover"].([]any)
	if len(cover) != 1 || cover[0].(map[string]any)["path"] != *article.Cover {
		t.Fatalf("the edit page's cover is %v", edit.State()["cover"])
	}
	edit.Set("title", "Renamed").Submit().AssertHasNoErrors()
	client.AssertDatabaseHas("articles", db.Values{"id": article.ID, "cover": *article.Cover})

	// Replacing it deletes the old file.
	old := *article.Cover
	edit = admin.Edit("articles", article).Upload("cover", tungstentest.Image("new.png", 2, 2)).Submit().AssertHasNoErrors()
	client.Disk("public").AssertMissing(old)
	client.AssertDatabaseMissing("articles", db.Values{"id": article.ID, "cover": old})
}

func TestUploadsSurviveAFailedValidation(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)

	// The title is required: the submit fails, and the staged file stays.
	f := admin.Create("articles").Upload("gallery", tungstentest.NewFile("a.txt", []byte("a")), tungstentest.NewFile("b.txt", []byte("b")))
	f.Submit().AssertHasErrors("title")
	if got := staged(t, client); len(got) != 2 {
		t.Fatalf("the staged files are %v after a failed submit, want two", got)
	}

	// The same state saves once the title is set, in the order given.
	gallery, _ := f.State()["gallery"].([]any)
	f.Set("gallery", []any{gallery[1], gallery[0]})
	f.Set("title", "Fixed").Submit().AssertHasNoErrors()
	article, err := model.Query[testapp.Article]().WhereEq("title", "Fixed").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	paths := article.Gallery.V
	if len(paths) != 2 {
		t.Fatalf("the gallery is %v", paths)
	}
	client.Disk("public").AssertContents(paths[0], "b").AssertContents(paths[1], "a")
}

func TestTheUploadsEndpointValidatesAndAuthorizes(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)
	f := admin.Create("articles")

	// The field's rules apply when the file arrives.
	res := f.UploadResponse("cover", tungstentest.NewFile("notes.txt", []byte("not an image")))
	if res.Status != http.StatusUnprocessableEntity {
		t.Errorf("a text file as the cover answered %d, want 422", res.Status)
	}
	res = f.UploadResponse("gallery", tungstentest.NewFile("big.txt", make([]byte, 65*1024)))
	if res.Status != http.StatusUnprocessableEntity {
		t.Errorf("a file over MaxSize answered %d, want 422", res.Status)
	}

	// A hidden field takes no files.
	f.Set("title", "secret")
	if res := f.UploadResponse("cover", tungstentest.Image("c.png", 1, 1)); res.Status == http.StatusOK {
		t.Errorf("uploading to a hidden field answered %d", res.Status)
	}
	f.Set("title", "")

	// A field that isn't a file upload takes no files.
	if res := f.UploadResponse("title", tungstentest.NewFile("t.txt", []byte("t"))); res.Status == http.StatusOK {
		t.Errorf("uploading to a text input answered %d", res.Status)
	}
	if got := staged(t, client); len(got) != 0 {
		t.Errorf("refused uploads staged %v", got)
	}

	// Somebody without panel access can't upload, even to a signed page.
	user := client.Create(testapp.Users)
	request, err := json.Marshal(wire.UploadRequest{PageRef: wire.PageRef{Route: f.PageProps().Route, Signature: f.PageProps().Signature}, Schema: "form", Field: f.Field("gallery").ID})
	if err != nil {
		t.Fatal(err)
	}
	res = client.NewBrowser().ActingAs(&user).Upload("/admin/-/uploads", url.Values{"request": {string(request)}}, webtest.FakeFile("file", "a.txt", 1))
	if res.Status != http.StatusForbidden {
		t.Errorf("a user without access answered %d, want 403", res.Status)
	}
	if got := staged(t, client); len(got) != 0 {
		t.Errorf("refused uploads staged %v", got)
	}
}

func TestAForgedOrForeignTokenIsRefused(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)

	f := admin.Create("articles").Upload("gallery", tungstentest.NewFile("a.txt", []byte("a")))
	gallery, _ := f.State()["gallery"].([]any)
	token := gallery[0].(map[string]any)["token"].(string)

	// A token for one field doesn't work in another.
	admin.Create("articles").Fill(tungstentest.State{"title": "Moved", "cover": []any{map[string]any{"token": token}}}).
		Submit().AssertHasErrors("cover")
	// A tampered token is refused.
	admin.Create("articles").Fill(tungstentest.State{"title": "Tampered", "gallery": []any{map[string]any{"token": token[:len(token)-2] + "xx"}}}).
		Submit().AssertErrorMessage("gallery", "One of the files is no longer available. Upload it again.")
	// A path the record doesn't have is refused, so no other file can be
	// claimed.
	admin.Create("articles").Fill(tungstentest.State{"title": "Claimed", "gallery": []any{map[string]any{"path": "covers/other.png"}}}).
		Submit().AssertHasErrors("gallery")

	// Another admin can't use the token.
	other := client.Create(testapp.Users, testapp.Admin)
	tungstentest.Panel(t, client, "admin").ActingAs(&other).Create("articles").
		Fill(tungstentest.State{"title": "Stolen", "gallery": []any{map[string]any{"token": token}}}).
		Submit().AssertHasErrors("gallery")
	client.AssertDatabaseCount("articles", 0)
}

func TestADiscardedUploadIsDeleted(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)

	f := admin.Create("articles").Upload("gallery", tungstentest.NewFile("a.txt", []byte("a")))
	f.DiscardUpload("gallery", 0)
	if got := staged(t, client); len(got) != 0 {
		t.Errorf("the staged files are %v after discarding, want none", got)
	}
}

func TestThePruneTaskDeletesOrphanedStagedFiles(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)

	// Files keep the real time they were written, so the clock travels
	// from now, to the hourly task's next run times.
	admin.Create("articles").Upload("gallery", tungstentest.NewFile("old.txt", []byte("old")))
	next := time.Now().Truncate(time.Hour).Add(time.Hour)

	client.TravelTo(next).Command("schedule:run").AssertSuccessful().AssertErrorOutputContains("tungsten:prune-uploads")
	if got := staged(t, client); len(got) != 1 {
		t.Fatalf("within the day the staged files are %v, want one", got)
	}

	client.TravelTo(next.Add(24 * time.Hour)).Command("schedule:run").AssertSuccessful()
	if got := staged(t, client); len(got) != 0 {
		t.Errorf("a day later the staged files are %v, want none", got)
	}
}

func TestMultipartRequestsCanSpoofTheirMethod(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)

	f := admin.Create("articles").Upload("gallery", tungstentest.NewFile("a.txt", []byte("a")))
	gallery, _ := f.State()["gallery"].([]any)
	token := gallery[0].(map[string]any)["token"].(string)

	// U19: a multipart POST with _method reaches the route of that method.
	res := admin.Client().Upload("/admin/-/uploads/"+token, url.Values{"_method": {"DELETE"}})
	if res.Status != http.StatusNoContent {
		t.Fatalf("a spoofed DELETE answered %d, want 204", res.Status)
	}
	if got := staged(t, client); len(got) != 0 {
		t.Errorf("the staged files are %v, want none", got)
	}
}

// articleWithCover creates an article with an uploaded cover and returns it.
func articleWithCover(t *testing.T, client *laraveltest.Client, admin *tungstentest.PanelTester, title string) testapp.Article {
	t.Helper()

	admin.Create("articles").Fill(tungstentest.State{"title": title}).
		Upload("cover", tungstentest.Image(title+".png", 2, 2)).Submit().AssertHasNoErrors()
	article, err := model.Query[testapp.Article]().WhereEq("title", title).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if article.Cover == nil {
		t.Fatalf("%s has no cover", title)
	}

	return article
}

func TestAPathCannotRideOnAValidToken(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)
	victim := articleWithCover(t, client, admin, "Victim")
	mine := articleWithCover(t, client, admin, "Mine")

	// A valid token of the user's own, with another record's path, must not
	// claim that path: an item is a token or a path, never both.
	edit := admin.Edit("articles", mine).Upload("cover", tungstentest.Image("new.png", 2, 2))
	cover, _ := edit.State()["cover"].([]any)
	item := cover[0].(map[string]any)
	item["path"] = *victim.Cover
	edit.Set("cover", []any{item}).Submit().AssertHasErrors("cover")
	client.AssertDatabaseHas("articles", db.Values{"id": mine.ID, "cover": *mine.Cover})

	// The same on create.
	f := admin.Create("articles").Fill(tungstentest.State{"title": "Thief"}).Upload("cover", tungstentest.Image("t.png", 2, 2))
	cover, _ = f.State()["cover"].([]any)
	item = cover[0].(map[string]any)
	item["path"] = *victim.Cover
	f.Set("cover", []any{item}).Submit().AssertHasErrors("cover")
	client.AssertDatabaseMissing("articles", db.Values{"title": "Thief"})

	// Removing the claimed file later can't delete the victim's file.
	admin.Edit("articles", mine).Set("cover", []any{}).Submit().AssertHasNoErrors()
	client.Disk("public").AssertExists(*victim.Cover)
}

func TestAnUploadTokenWorksOnce(t *testing.T) {
	client := newUploadClient(t)
	admin := adminPanel(t, client)

	f := admin.Create("articles").Upload("gallery", tungstentest.NewFile("a.txt", []byte("a")))
	gallery, _ := f.State()["gallery"].([]any)
	f.Set("title", "First").Submit().AssertHasNoErrors()

	// The token's file was moved by the first save: a second record can't
	// point at the same file.
	admin.Create("articles").Fill(tungstentest.State{"title": "Second", "gallery": gallery}).
		Submit().AssertHasErrors("gallery")
	client.AssertDatabaseMissing("articles", db.Values{"title": "Second"})
}

func TestAFileUploadInsideItemsFailsItsCheck(t *testing.T) {
	// Files inside repeater or builder items are never moved off the
	// staging disk nor checked against the record's saved paths, so the
	// schema refuses them.
	repeater := schema.New("form").Components(form.Repeater("items").Schema(form.FileUpload("doc")))
	if err := repeater.Check(); err == nil || !strings.Contains(err.Error(), "file upload") {
		t.Errorf("Check() = %v, want an error about a file upload inside items", err)
	}
	builder := schema.New("form").Components(form.Builder("content").Blocks(form.Block("image").Schema(form.FileUpload("src"))))
	if err := builder.Check(); err == nil || !strings.Contains(err.Error(), "file upload") {
		t.Errorf("Check() = %v, want an error about a file upload inside a block", err)
	}
}
