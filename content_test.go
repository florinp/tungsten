package tungsten_test

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/tungstentest"
	"github.com/florinp/tungsten/wire"
)

func contentPanel(t *testing.T) (*laraveltest.Client, *tungstentest.PanelTester) {
	t.Helper()

	client := laraveltest.New(t, testapp.OptionsWith(testapp.ContentPanel()), testEnv, laraveltest.RefreshDatabase)
	admin := client.Create(testapp.Users, testapp.Admin)

	return client, tungstentest.Panel(t, client, "admin").ActingAs(&admin)
}

func savedPage(t *testing.T, client *laraveltest.Client, title string) testapp.Page {
	t.Helper()

	page, err := model.Query[testapp.Page]().Where("title", "=", title).First(client.Context())
	if err != nil {
		t.Fatalf("no page %q was saved: %v", title, err)
	}

	return page
}

func TestRichEditorHTMLIsSanitizedBeforeSaving(t *testing.T) {
	client, admin := contentPanel(t)

	admin.Create("pages").
		Fill(tungstentest.State{"title": "Unsafe"}).
		FillEditor("body", `<p onclick="steal()">Hi <a href="javascript:alert(1)">there</a><script>alert(1)</script></p>`).
		Submit().
		AssertHasNoErrors()

	body := savedPage(t, client, "Unsafe").Body
	for _, bad := range []string{"onclick", "javascript:", "<script"} {
		if strings.Contains(body, bad) {
			t.Errorf("the saved body still has %s: %s", bad, body)
		}
	}
	if !strings.Contains(body, "<p>Hi ") {
		t.Errorf("the saved body lost its text: %s", body)
	}
}

func TestRichEditorHTMLIsSanitizedBeforeRendering(t *testing.T) {
	client, admin := contentPanel(t)
	page := client.Create(testapp.Pages, func(p *testapp.Page) {
		p.Title = "Seeded"
		p.Body = `<p>Hello <img src=x onerror=alert(1)><strong>world</strong></p>`
		p.Summary = "# Notes\n\nRead **this**.<img src=x onerror=alert(1)>"
		p.Content = db.NewJSON([]testapp.ContentBlock{{Type: "paragraph", Data: map[string]any{"text": `<p>Inside<script>x()</script></p>`}}})
	})

	admin.Edit("pages", page.ID).AssertFormState(tungstentest.State{
		"body":    "<p>Hello <strong>world</strong></p>",
		"content": []any{map[string]any{"type": "paragraph", "data": map[string]any{"text": "<p>Inside</p>"}}},
	})
	admin.View("pages", page.ID).
		AssertEntryHTML("body", "<p>Hello <strong>world</strong></p>").
		AssertEntry("body", "Hello world").
		AssertEntryHTML("summary", "<h1>Notes</h1>\n<p>Read <strong>this</strong>.</p>\n")
	admin.List("pages").
		AssertCellHTML(page, "body", "<p>Hello <strong>world</strong></p>").
		AssertCellHTML(page, "summary", "<h1>Notes</h1>\n<p>Read <strong>this</strong>.</p>\n").
		AssertCell(page, "summary", "Notes Read this.")
}

func TestRichEditorLengthsCountTextNotMarkup(t *testing.T) {
	_, admin := contentPanel(t)

	f := admin.Create("pages").Fill(tungstentest.State{"title": "Lengths", "body": "<p></p>"}).Submit().
		AssertErrorMessage("body", "The Body field is required.")
	f.Fill(tungstentest.State{"body": "<p>" + strings.Repeat("x", 51) + "</p>"}).Submit().
		AssertErrorMessage("body", "The Body field must not be greater than 50 characters.")
	// Forty characters in a lot of markup fit.
	f.Fill(tungstentest.State{"body": "<p><strong><em><u>" + strings.Repeat("y", 40) + "</u></em></strong></p>"}).Submit().
		AssertHasNoErrors()
}

func TestCodeEditorJSONMustParse(t *testing.T) {
	_, admin := contentPanel(t)

	f := admin.Create("pages").
		Fill(tungstentest.State{"title": "Config", "body": "<p>x</p>"}).
		FillEditor("config", `{"a": 1,`).
		Submit().
		AssertErrorMessage("config", "The Config field must be a valid JSON string.")
	f.FillEditor("config", `{"a": 1}`).Submit().AssertHasNoErrors()
}

// TestBuilderBlocksAreValidatedWhereTheySitAndSaved is the builder's main
// test: each block's fields are validated at their concrete paths, its data
// keeps only declared keys, and rich text inside a block is sanitized.
func TestBuilderBlocksAreValidatedWhereTheySitAndSaved(t *testing.T) {
	client, admin := contentPanel(t)

	f := admin.Create("pages").
		Fill(tungstentest.State{"title": "Blocks", "body": "<p>Body</p>"}).
		AddBlock("content", "heading", tungstentest.State{"text": ""}).
		AddBlock("content", "paragraph", tungstentest.State{"text": `<p>Para<script>x()</script></p>`}).
		AddBlock("content", "links", tungstentest.State{"items": []any{map[string]any{"url": ""}}}).
		AssertFieldVisible("content.0.data.anchor").
		Submit().
		AssertHasErrors("content.0.data.text", "content.2.data.items.0.url")

	f.Fill(tungstentest.State{
		"content.0.data.text":         "Intro",
		"content.0.data.extra":        "dropped",
		"content.2.data.items.0.url":  "https://example.com",
		"content.2.data.items.0.junk": "dropped",
	}).Submit().AssertHasNoErrors()

	got, _ := json.Marshal(savedPage(t, client, "Blocks").Content.V, json.Deterministic(true))
	want := `[{"type":"heading","data":{"anchor":null,"level":"h2","slug":null,"text":"Intro","title":null}},` +
		`{"type":"paragraph","data":{"text":"<p>Para</p>"}},` +
		`{"type":"links","data":{"items":[{"url":"https://example.com"}]}}]`
	if string(got) != want {
		t.Errorf("the saved content is\n%s\nwant\n%s", got, want)
	}
}

func TestBuilderRejectsUnknownBlocksAndTooManyOfAKind(t *testing.T) {
	_, admin := contentPanel(t)

	f := admin.Create("pages").
		Fill(tungstentest.State{"title": "Bad", "body": "<p>Body</p>"}).
		Set("content", []any{map[string]any{"type": "script", "data": map[string]any{}}}).
		Submit().
		AssertErrorMessage("content", "The selected Content is invalid.")

	f.Set("content", []any{}).
		AddBlock("content", "links", nil).
		AddBlock("content", "links", nil).
		Submit().
		AssertErrorMessage("content", "There can be at most 1 Links blocks.")
}

func TestBuilderConditionsAndLiveFieldsReadTheirOwnBlock(t *testing.T) {
	_, admin := contentPanel(t)

	f := admin.Create("pages").
		AddBlock("content", "heading", tungstentest.State{"text": "One"}).
		AddBlock("content", "heading", tungstentest.State{"text": "Two", "level": "h3"}).
		AssertFieldVisible("content.0.data.anchor").
		AssertFieldHidden("content.1.data.anchor")

	f.Set("content.1.data.title", "Second Heading").
		AssertFormState(tungstentest.State{"content": []any{
			map[string]any{"type": "heading", "data": map[string]any{"text": "One", "level": "h2", "anchor": nil, "title": nil, "slug": nil}},
			map[string]any{"type": "heading", "data": map[string]any{"text": "Two", "level": "h3", "anchor": nil, "title": "Second Heading", "slug": "second-heading"}},
		}})

	// Moving the blocks moves their state.
	f.MoveItem("content", 1, 0).AssertFieldVisible("content.1.data.anchor").AssertFieldHidden("content.0.data.anchor")
}

func TestBuilderBlocksHaveTheirOwnFieldIDs(t *testing.T) {
	_, admin := contentPanel(t)

	f := admin.Create("pages")
	builder := f.Field("content")
	ids := map[string]string{}
	for _, block := range builder.Children {
		var props wire.BuilderBlockProps
		tungstentest.DecodeProps(t, block, &props)
		for _, field := range block.Children {
			if field.Path == "content.*.data.text" {
				ids[props.Name] = field.ID
			}
		}
	}
	if ids["heading"] == "" || ids["heading"] == ids["paragraph"] {
		t.Errorf("the heading's and paragraph's text fields have the IDs %q and %q; want two different IDs", ids["heading"], ids["paragraph"])
	}
	if err := testapp.ContentPanel().Check(); err != nil {
		t.Errorf("the content panel fails its check: %v", err)
	}
}

func TestABuilderWithDuplicateBlockNamesFailsItsCheck(t *testing.T) {
	s := schema.New("form").Components(builderWithBlocks("a", "a"))
	if err := s.Check(); err == nil || !strings.Contains(err.Error(), `two blocks are named "a"`) {
		t.Errorf("Check() = %v, want an error about two blocks named a", err)
	}
	if err := schema.New("form").Components(builderWithBlocks()).Check(); err == nil || !strings.Contains(err.Error(), "at least one block") {
		t.Errorf("Check() = %v, want an error about a builder with no blocks", err)
	}
}

func builderWithBlocks(names ...string) *form.BuilderField {
	blocks := make([]*form.BuilderBlock, len(names))
	for i, name := range names {
		blocks[i] = form.Block(name).Schema(form.TextInput("text"))
	}

	return form.Builder("content").Blocks(blocks...)
}
