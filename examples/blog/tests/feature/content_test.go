package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/tungstentest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// TestAPostBodyIsMarkdownRenderedOnTheServer is S14 in the blog: the body
// is written in a markdown editor, and shown rendered and sanitized.
func TestAPostBodyIsMarkdownRenderedOnTheServer(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post, func(p *models.Post) {
		p.Title = "Markdown"
		p.Body = "## Intro\n\nSome **bold** text.<img src=x onerror=alert(1)>\n\n<script>alert(1)</script>\n\n[bad](javascript:alert(1))"
	})

	admin(t, client).View("posts", post).
		AssertEntryHTML("body", "<h2>Intro</h2>\n<p>Some <strong>bold</strong> text.</p>\n\n<p>bad</p>\n").
		AssertEntry("body", "Intro Some bold text. bad")

	f := admin(t, client).Edit("posts", post.ID)
	if field := f.Field("body"); field.Type != "field.markdown-editor" {
		t.Errorf("the body is a %s, want a markdown editor", field.Type)
	}
}

func TestTheKitchenSinkSavesItsEditorsAndBlocks(t *testing.T) {
	client := tests.New(t)

	f := admin(t, client).Create("kitchen-sinks").
		Fill(filled).
		FillEditor("notes", `<p>Hello <em>there</em><img src=x onerror=alert(1)></p>`).
		FillEditor("config", `{"retries": 3`).
		AddBlock("content", "heading", tungstentest.State{"text": "Welcome"}).
		AddBlock("content", "paragraph", tungstentest.State{"text": "<p></p>"}).
		AddBlock("content", "callout", tungstentest.State{"tone": "warning", "message": "Mind the step"}).
		Submit().
		AssertHasErrors("config", "content.1.data.text")

	f.FillEditor("config", `{"retries": 3}`).
		Set("content.1.data.text", "<p>First paragraph</p>").
		AddBlock("content", "code", tungstentest.State{"source": "package main"}).
		MoveItem("content", 3, 1).
		Submit().
		AssertHasNoErrors()

	sink, err := model.Query[models.KitchenSink]().Where("name", "=", "Sink").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sink.Notes != "<p>Hello <em>there</em></p>" || sink.Config != `{"retries": 3}` {
		t.Errorf("the notes are %q and the config %q", sink.Notes, sink.Config)
	}
	var types []string
	for _, b := range sink.Content.V {
		types = append(types, b.Type)
	}
	if strings.Join(types, ",") != "heading,code,paragraph,callout" || sink.Content.V[1].Data["language"] != "go" {
		t.Errorf("the saved blocks are %+v", sink.Content.V)
	}

	// The builder allows one callout.
	f.AddBlock("content", "callout", tungstentest.State{"message": "Again"}).Submit().
		AssertErrorMessage("content", "There can be at most 1 Callout blocks.")
}
