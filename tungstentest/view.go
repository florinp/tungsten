package tungstentest

import (
	"encoding/json/v2"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/wire"
)

// ViewTester is a record's view page: its infolist, header actions and
// read-only relation managers.
type ViewTester struct {
	f *FormTester
}

// View opens the view page of the resource with slug slug for the record
// with key key, or for key's primary key when it is a record. The test
// fails unless the page answers 200.
func (p *PanelTester) View(slug string, key any) *ViewTester {
	p.t.Helper()

	return &ViewTester{f: p.form(p.path + "/" + slug + "/" + keyOf(p.t, key))}
}

// Response returns the page's response.
func (v *ViewTester) Response() *webtest.Response { return v.f.res }

// PageProps returns the page's structure.
func (v *ViewTester) PageProps() wire.Page { return v.f.page }

// Entry returns the entry at path, such as "author.name", or
// "comments.1.body" for an entry of a repeatable entry's second item. The
// test fails when the page shows no such entry.
func (v *ViewTester) Entry(path string) wire.Node {
	v.f.p.t.Helper()

	return mustEntry(v.f.p.t, v.f.page.Body, path)
}

// AssertEntry fails the test unless the entry at path shows text: the
// formatted value, as the browser shows it. A list shows its items joined
// with ", ", an image entry its images' URLs, and a key-value entry its
// rows as "key: value".
func (v *ViewTester) AssertEntry(path, text string) *ViewTester {
	v.f.p.t.Helper()

	assertEntry(v.f.p.t, v.f.page.Body, path, text)

	return v
}

// AssertEntryHTML fails the test unless the entry at path shows html: the
// sanitized HTML of an entry with Markdown or HTML.
func (v *ViewTester) AssertEntryHTML(path, html string) *ViewTester {
	v.f.p.t.Helper()

	if got := entryPropsOf(mustEntry(v.f.p.t, v.f.page.Body, path)).Value.HTML; got != html {
		v.f.p.t.Errorf("tungstentest: the entry %q shows the HTML\n%s\nwant\n%s", path, got, html)
	}

	return v
}

// AssertEntryVisible fails the test unless the page shows the entry at
// path.
func (v *ViewTester) AssertEntryVisible(path string) *ViewTester {
	v.f.p.t.Helper()

	if _, ok := findEntry(v.f.page.Body, path); !ok {
		v.f.p.t.Errorf("tungstentest: the page shows no entry %q", path)
	}

	return v
}

// AssertEntryHidden fails the test if the page shows the entry at path,
// such as one hidden by a condition, which the server leaves out.
func (v *ViewTester) AssertEntryHidden(path string) *ViewTester {
	v.f.p.t.Helper()

	if _, ok := findEntry(v.f.page.Body, path); ok {
		v.f.p.t.Errorf("tungstentest: the page shows the entry %q", path)
	}

	return v
}

// AssertEntryColor fails the test unless the entry at path, or the item of
// its list at index, when given, has the colour color, such as "success".
func (v *ViewTester) AssertEntryColor(path, color string, index ...int) *ViewTester {
	v.f.p.t.Helper()

	p := entryPropsOf(v.Entry(path))
	value := p.Value
	if len(index) > 0 {
		if index[0] >= len(value.Items) {
			v.f.p.t.Fatalf("tungstentest: the entry %q has %d items", path, len(value.Items))
		}
		value = value.Items[index[0]]
	}
	if value.Color != color {
		v.f.p.t.Errorf("tungstentest: the entry %q is coloured %q, want %q", path, value.Color, color)
	}

	return v
}

// AssertRepeatableCount fails the test unless the repeatable entry at path
// shows n items.
func (v *ViewTester) AssertRepeatableCount(path string, n int) *ViewTester {
	v.f.p.t.Helper()

	if got := len(entryPropsOf(v.Entry(path)).Items); got != n {
		v.f.p.t.Errorf("tungstentest: the repeatable entry %q shows %d items, want %d", path, got, n)
	}

	return v
}

// AssertRecordStateHidden fails the test if the page sends the record's
// state as a prop: a view page sends only formatted entries.
func (v *ViewTester) AssertRecordStateHidden() *ViewTester {
	v.f.p.t.Helper()

	v.f.res.AssertPropMissing("data.record")

	return v
}

// Relation opens the read-only relation manager named name.
func (v *ViewTester) Relation(name string) *RelationTester {
	v.f.p.t.Helper()

	return v.f.Relation(name)
}

// AssertRelationHidden fails the test if the page shows the relation
// manager named name.
func (v *ViewTester) AssertRelationHidden(name string) *ViewTester {
	v.f.p.t.Helper()

	v.f.AssertRelationHidden(name)

	return v
}

// MountAction opens the page's header action, or an action in the
// infolist, named name.
func (v *ViewTester) MountAction(name string) *ActionTester {
	v.f.p.t.Helper()

	return v.f.MountAction(name)
}

// AssertActionVisible fails the test unless the user can see the action
// named name in the page.
func (v *ViewTester) AssertActionVisible(name string) *ViewTester {
	v.f.p.t.Helper()

	v.f.AssertActionVisible(name)

	return v
}

// AssertActionHidden fails the test unless the user can't see the action
// named name in the page.
func (v *ViewTester) AssertActionHidden(name string) *ViewTester {
	v.f.p.t.Helper()

	v.f.AssertActionHidden(name)

	return v
}

// Widgets returns the page's header and footer widgets.
func (v *ViewTester) Widgets() *WidgetsTester {
	v.f.p.t.Helper()

	return newWidgets(v.f.p, v.f.res)
}

// AssertEntry fails the test unless the top modal, a View action's
// infolist, shows text in the entry at path, as ViewTester.AssertEntry
// does.
func (a *ActionTester) AssertEntry(path, text string) *ActionTester {
	t := a.page.tester().t
	t.Helper()

	assertEntry(t, a.top().mount.Form, path, text)

	return a
}

// entryProps holds the props of every kind of entry.
type entryProps struct {
	Name   string             `json:"name"`
	Value  wire.EntryValue    `json:"value"`
	Images []wire.EntryImage  `json:"images"`
	Rows   []wire.KeyValueRow `json:"rows"`
	Items  [][]wire.Node      `json:"items"`
	State  any                `json:"state"`
}

func entryPropsOf(n wire.Node) entryProps {
	var p entryProps
	encoded, err := json.Marshal(n.Props)
	if err == nil {
		_ = json.Unmarshal(encoded, &p)
	}

	return p
}

func isEntry(n wire.Node) bool {
	return strings.HasPrefix(n.Type, "entry.") || n.Type == "custom" && propString(n, "name") != ""
}

// findEntry finds the entry at a state path among nodes, descending into
// layouts and into repeatable entries' items.
func findEntry(nodes []wire.Node, path string) (wire.Node, bool) {
	for _, n := range nodes {
		if isEntry(n) {
			p := entryPropsOf(n)
			if p.Name == path {
				return n, true
			}
			if rest, ok := strings.CutPrefix(path, p.Name+"."); ok && n.Type == "entry.repeatable" {
				index, inner, _ := strings.Cut(rest, ".")
				for i, item := range p.Items {
					if fmt.Sprint(i) == index {
						return findEntry(item, inner)
					}
				}
			}
			continue
		}
		if found, ok := findEntry(n.Children, path); ok {
			return found, true
		}
	}

	return wire.Node{}, false
}

func mustEntry(t testing.TB, nodes []wire.Node, path string) wire.Node {
	t.Helper()

	n, ok := findEntry(nodes, path)
	if !ok {
		t.Fatalf("tungstentest: there is no entry %q", path)
	}

	return n
}

// entryText is what an entry shows, as text.
func entryText(n wire.Node) string {
	p := entryPropsOf(n)
	switch n.Type {
	case "entry.image":
		srcs := make([]string, len(p.Images))
		for i, image := range p.Images {
			srcs[i] = image.Src
		}
		return strings.Join(srcs, ", ")
	case "entry.key-value":
		rows := make([]string, len(p.Rows))
		for i, row := range p.Rows {
			rows[i] = row.Key + ": " + row.Value
		}
		return strings.Join(rows, ", ")
	case "custom":
		return fmt.Sprint(p.State)
	}

	return p.Value.Text
}

func assertEntry(t testing.TB, nodes []wire.Node, path, text string) {
	t.Helper()

	if got := entryText(mustEntry(t, nodes, path)); got != text {
		t.Errorf("tungstentest: the entry %q shows %q, want %q", path, got, text)
	}
}
