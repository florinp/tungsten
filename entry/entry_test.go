package entry_test

import (
	"context"
	"encoding/json/v2"
	"testing"

	"github.com/florinp/tungsten/entry"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

type post struct {
	Title string
}

var record = schema.State{
	"title":        "Hello",
	"status":       "published",
	"price":        1204.5,
	"published_at": "2026-12-03T14:30:00Z",
	"featured":     true,
	"color":        "#3b82f6",
	"cover":        "https://example.com/a.png",
	"metadata":     map[string]any{"b": "2", "a": "1"},
	"author":       map[string]any{"name": "Ada"},
	"tags":         []any{map[string]any{"name": "go"}, map[string]any{"name": "web"}},
	"comments": []any{
		map[string]any{"author": "Bob", "approved": true},
		map[string]any{"author": "Eve", "approved": false},
	},
}

func render(t *testing.T, cs ...schema.Component) []wire.Node {
	t.Helper()

	c := schema.Context{Context: context.Background(), Operation: schema.View, State: record, Record: &post{Title: "Typed"}, Static: true}
	nodes, err := schema.New("infolist").Components(cs...).Nodes(c)
	if err != nil {
		t.Fatal(err)
	}

	return lang.Localize(context.Background(), nodes)
}

func props[P any](t *testing.T, n wire.Node) P {
	t.Helper()

	var p P
	encoded, err := json.Marshal(n.Props)
	if err == nil {
		err = json.Unmarshal(encoded, &p)
	}
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func TestTextEntriesFormatOnTheServer(t *testing.T) {
	nodes := render(t,
		entry.Text("title"),
		entry.Text("author.name").Label("Author"),
		entry.Badge("tags.name").Color(theme.Info),
		entry.Text("published_at").DateTime(),
		entry.Text("price").Money("EUR"),
		entry.Text("missing").Placeholder("Never"),
		entry.TextOf("byline", func(p post) string { return "By " + p.Title }),
		entry.Badge("status").ColorUsing(func(_ schema.Context, v any) theme.Color {
			if v == "published" {
				return theme.Success
			}
			return theme.Gray
		}),
	)
	want := []string{"Hello", "Ada", "go, web", "Dec 3, 2026 14:30", "€1,204.50", "", "By Typed", "published"}
	for i, n := range nodes {
		p := props[wire.TextEntryProps](t, n)
		if p.Value.Text != want[i] {
			t.Errorf("%s shows %q, want %q", n.ID, p.Value.Text, want[i])
		}
	}
	if p := props[wire.TextEntryProps](t, nodes[2]); !p.Badge || len(p.Value.Items) != 2 || p.Value.Items[1].Color != "info" {
		t.Errorf("the tags are %+v, want two info badges", p)
	}
	if p := props[wire.TextEntryProps](t, nodes[4]); p.Value.Copy != "1204.5" {
		t.Errorf("the price is %+v", p.Value)
	}
	if p := props[wire.TextEntryProps](t, nodes[5]); p.Placeholder != "Never" || p.Label != "Missing" {
		t.Errorf("the placeholder entry is %+v", p.EntryProps)
	}
	if p := props[wire.TextEntryProps](t, nodes[7]); p.Value.Color != "success" {
		t.Errorf("the status colour is %q", p.Value.Color)
	}
}

// A false boolean is a plain "no", not an error: it is gray, not red.
func TestAFalseBooleanIsMuted(t *testing.T) {
	nodes := render(t, entry.Boolean("archived"))
	if p := props[wire.IconEntryProps](t, nodes[0]); p.Value.Icon != "circle-x" || p.Value.Color != "gray" || p.Value.Text != "No" {
		t.Errorf("the boolean is %+v", p.Value)
	}
}

func TestIconImageColorAndKeyValueEntries(t *testing.T) {
	nodes := render(t,
		entry.Boolean("featured"),
		entry.Image("cover").Circular(),
		entry.Color("color"),
		entry.KeyValue("metadata"),
	)
	if p := props[wire.IconEntryProps](t, nodes[0]); p.Value.Icon != "circle-check" || p.Value.Color != "success" || p.Value.Text != "Yes" {
		t.Errorf("the boolean is %+v", p.Value)
	}
	if p := props[wire.ImageEntryProps](t, nodes[1]); len(p.Images) != 1 || p.Images[0].Src != "https://example.com/a.png" || !p.Circular {
		t.Errorf("the image is %+v", p)
	}
	if p := props[wire.ColorEntryProps](t, nodes[2]); p.Value.Text != "#3b82f6" || nodes[2].Type != "entry.color" {
		t.Errorf("the colour is %+v", p.Value)
	}
	p := props[wire.KeyValueEntryProps](t, nodes[3])
	if len(p.Rows) != 2 || p.Rows[0] != (wire.KeyValueRow{Key: "a", Value: "1"}) || p.KeyLabel != "Key" {
		t.Errorf("the key-value rows are %+v", p)
	}
}

func TestRepeatableEntriesRenderEachItem(t *testing.T) {
	nodes := render(t, entry.Repeatable("comments").Schema(
		entry.Text("author"),
		// Settled on the server per item: only approved comments show it.
		entry.Boolean("approved").VisibleWhen(form.Field("approved").Truthy()),
	))
	p := props[wire.RepeatableEntryProps](t, nodes[0])
	if len(p.Items) != 2 {
		t.Fatalf("the repeatable has %d items, want 2", len(p.Items))
	}
	if got := props[wire.TextEntryProps](t, p.Items[1][0]).Value.Text; got != "Eve" {
		t.Errorf("the second item's author is %q", got)
	}
	if len(p.Items[0]) != 2 || len(p.Items[1]) != 1 {
		t.Errorf("the items have %d and %d entries, want 2 and 1", len(p.Items[0]), len(p.Items[1]))
	}
	if p.Items[0][0].ID != "infolist.comments.*.author" || p.Items[0][0].Visible != nil {
		t.Errorf("an item entry is %+v", p.Items[0][0])
	}
}

func TestStaticSchemasSettleConditionsOnTheServer(t *testing.T) {
	nodes := render(t, layout.Section("Post").Schema(
		entry.Text("title").VisibleWhen(form.Field("status").Eq("draft")),
		entry.Text("status").HiddenOn(schema.Create),
	))
	children := nodes[0].Children
	if len(children) != 1 || children[0].ID != "infolist.status" || children[0].Visible != nil {
		t.Errorf("the section shows %+v, want only the status, with no condition", children)
	}
}

func TestComputedEntriesReadTheirCallback(t *testing.T) {
	nodes := render(t, entry.Text("total").StateFrom(func(c schema.Context) (any, error) {
		return c.State.Float("price") * 2, nil
	}).Numeric(1))
	if got := props[wire.TextEntryProps](t, nodes[0]).Value.Text; got != "2,409.0" {
		t.Errorf("the total is %q", got)
	}
	if info := entry.Text("total").StateFrom(nil).EntryInfo(); !info.Computed {
		t.Error("StateFrom doesn't mark the entry computed")
	}
}
