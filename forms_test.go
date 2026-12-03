package tungsten_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

func TestAHiddenFieldIsNeitherValidatedNorSaved(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).Create("posts").
		AssertFieldHidden("published_at").
		Fill(tungstentest.State{"title": "Draft", "status": "draft", "published_at": "not a date"}).
		Submit().
		AssertHasNoErrors()

	client.AssertDatabaseHas("posts", db.Values{"title": "Draft", "published_at": nil})
}

func TestAFieldShownByAConditionIsValidatedAndRequired(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Live", "status": "published"}).
		AssertFieldVisible("published_at").
		AssertFieldRequired("published_at").
		Submit().
		AssertHasErrors("published_at").
		AssertErrorMessage("published_at", "The Published at field is required.")

	client.AssertDatabaseCount("posts", 0)
}

func TestALiveFieldSetsAnotherFieldOnTheServer(t *testing.T) {
	client := newClient(t)

	f := adminPanel(t, client).Create("posts").
		Set("title", "Hello Big World").
		AssertFormState(tungstentest.State{"slug": "hello-big-world"})
	if f.EvalCount() != 1 {
		t.Errorf("setting the title sent %d eval requests, want 1", f.EvalCount())
	}

	// A slug the user typed is kept.
	f.Set("slug", "custom").Set("title", "Other").AssertFormState(tungstentest.State{"slug": "custom"})
}

func TestAFieldDisabledOnEditIsNotSaved(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, func(p *testapp.Post) { p.Title = "Old"; p.Slug = "old" })

	adminPanel(t, client).Edit("posts", post.ID).
		AssertFieldDisabled("slug").
		Fill(tungstentest.State{"slug": "hijacked"}).
		Submit().
		AssertHasNoErrors()

	client.AssertDatabaseHas("posts", db.Values{"id": post.ID, "slug": "old"})
}

func TestUniqueIgnoresTheRecordBeingEdited(t *testing.T) {
	client := newClient(t)
	client.Create(testapp.Posts, func(p *testapp.Post) { p.Slug = "taken" })

	adminPanel(t, client).Create("posts").
		Fill(tungstentest.State{"title": "New", "slug": "taken"}).
		Submit().
		AssertHasErrors("slug")
}

func TestRepeaterItemsAreValidatedWhereTheySitAndSaved(t *testing.T) {
	client := newClient(t)

	f := adminPanel(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Links", "slug": "links"}).
		AddItem("links", map[string]any{"kind": "web", "label": "Site", "url": "nope"}).
		AddItem("links", map[string]any{"kind": "note", "label": "", "url": "ignored", "extra": "dropped"}).
		AssertFieldVisible("links.0.url").
		AssertFieldHidden("links.1.url").
		Submit().
		AssertHasErrors("links.0.url", "links.1.label")

	f.Fill(tungstentest.State{"links.0.url": "https://example.com", "links.1.label": "Remember"}).
		Submit().
		AssertHasNoErrors()

	post, err := model.Query[testapp.Post]().Where("slug", "=", "links").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []testapp.Link{{Kind: "web", Label: "Site", URL: "https://example.com"}, {Kind: "note", Label: "Remember"}}
	if fmt.Sprint(post.Links.V) != fmt.Sprint(want) {
		t.Errorf("the saved links are %+v, want %+v", post.Links.V, want)
	}
}

func TestADependentFieldInARepeaterItemFollowsItsOwnItem(t *testing.T) {
	client := newClient(t)
	post := client.Create(testapp.Posts, func(p *testapp.Post) {
		p.Links = db.NewJSON([]testapp.Link{{Kind: "web", Label: "Site", URL: "https://example.com"}, {Kind: "note", Label: "Memo"}})
	})
	icons := func(f *tungstentest.FormTester, path string) []any {
		var props struct {
			Options []wire.Option `json:"options"`
		}
		tungstentest.DecodeProps(t, f.Field(path), &props)
		values := []any{}
		for _, o := range props.Options {
			values = append(values, o.Value)
		}
		return values
	}

	f := adminPanel(t, client).Edit("posts", post.ID)
	if got := fmt.Sprint(icons(f, "links.0.icon"), icons(f, "links.1.icon")); got != "[globe] [pencil]" {
		t.Errorf("on open, the links' icons are %s, want [globe] [pencil]", got)
	}

	f.Set("links.1.kind", "web")
	if got := fmt.Sprint(icons(f, "links.0.icon"), icons(f, "links.1.icon")); got != "[globe] [globe]" {
		t.Errorf("after the second link becomes web, the icons are %s, want [globe] [globe]", got)
	}
	f.Set("links.0.kind", "note")
	if got := fmt.Sprint(icons(f, "links.0.icon"), icons(f, "links.1.icon")); got != "[pencil] [globe]" {
		t.Errorf("after the first link becomes a note, the icons are %s, want [pencil] [globe]", got)
	}
}

func TestASimpleRepeaterSavesAListOfValues(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Aliases", "slug": "aliases", "aliases": []any{"one", ""}}).
		Submit().
		AssertHasErrors("aliases.1").
		Fill(tungstentest.State{"aliases": []any{"one", "two"}, "tags": []any{"go", "admin"}}).
		Submit().
		AssertHasNoErrors().
		AssertFormState(tungstentest.State{"aliases": []any{"one", "two"}, "tags": []any{"go", "admin"}})
}

func TestARepeaterRejectsMoreItemsThanItsMaximum(t *testing.T) {
	client := newClient(t)
	link := map[string]any{"kind": "note", "label": "x"}

	adminPanel(t, client).Create("posts").
		Fill(tungstentest.State{"title": "Many", "slug": "many", "links": []any{link, link, link, link}}).
		Submit().
		AssertHasErrors("links")
}

func TestAWizardValidatesOneStepAtATime(t *testing.T) {
	client := newClient(t)

	adminPanel(t, client).Create("events").
		ValidateStep("Details").
		AssertHasErrors("name").
		Fill(tungstentest.State{"name": "Launch"}).
		ValidateStep("Details").
		AssertHasNoErrors().
		Fill(tungstentest.State{"starts_at": "2026-12-10T10:00:00Z", "ends_at": "2026-12-10T09:00:00Z"}).
		ValidateStep("Schedule").
		AssertErrorMessage("ends_at", "The Ends at field must be a date after Starts at.").
		Fill(tungstentest.State{"ends_at": "2026-12-10T12:00:00Z"}).
		Submit().
		AssertHasNoErrors()

	client.AssertDatabaseHas("events", db.Values{"name": "Launch"})
}

func TestEvalRefusesAForgedPage(t *testing.T) {
	admin := adminPanel(t, newClient(t))

	res := admin.Client().PostJSON("/admin/-/eval", wire.EvalRequest{
		PageRef: wire.PageRef{Route: "admin.posts.create", Signature: "forged"},
		Schema:  "form", Changed: "title", State: map[string]any{"title": "x"},
	})
	if res.Status != http.StatusForbidden {
		t.Errorf("a forged eval answered %d, want 403", res.Status)
	}
}

// TestAFortyFieldFormIsSmall checks the roadmap's payload budget: a 40-field
// form renders under 60 KB gzipped.
func TestAFortyFieldFormIsSmall(t *testing.T) {
	options := make([]form.Option, 30)
	for i := range options {
		options[i] = form.Option{Value: fmt.Sprintf("option-%d", i), Label: lang.Text(fmt.Sprintf("Option number %d", i))}
	}
	var fields []schema.Component
	for i := range 10 {
		fields = append(fields,
			form.TextInput(fmt.Sprintf("text_%d", i)).Required().MaxLength(255).HelperText("Some helpful text about this field."),
			form.Select(fmt.Sprintf("select_%d", i)).Options(options...).VisibleWhen(form.Field("text_0").Filled()),
			form.CheckboxList(fmt.Sprintf("list_%d", i)).Options(options[:10]...).Columns(2),
			form.DateTimePicker(fmt.Sprintf("date_%d", i)).RequiredWhen(form.Field("select_0").Eq("option-1")),
		)
	}
	s := schema.New("form").Components(layout.Section("All").Columns(2).Schema(fields...))
	nodes, err := s.Nodes(schema.Context{Context: t.Context(), Operation: schema.Create, State: schema.State{}})
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := json.Marshal(nodes)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	_, _ = w.Write(encoded)
	_ = w.Close()
	if buf.Len() >= 60_000 {
		t.Errorf("a 40-field form is %d bytes gzipped (%d raw), want under 60 KB", buf.Len(), len(encoded))
	}
}
