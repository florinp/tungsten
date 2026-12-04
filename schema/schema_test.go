package schema_test

import (
	"context"
	"encoding/json/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/layout"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

func ctx(op schema.Operation, state schema.State) schema.Context {
	return schema.Context{Context: context.Background(), Operation: op, State: state}
}

// find returns the node with id in a rendered tree.
func find(t *testing.T, nodes []wire.Node, id string) wire.Node {
	t.Helper()

	var walk func(nodes []wire.Node) (wire.Node, bool)
	walk = func(nodes []wire.Node) (wire.Node, bool) {
		for _, n := range nodes {
			if n.ID == id {
				return n, true
			}
			if found, ok := walk(n.Children); ok {
				return found, true
			}
		}
		return wire.Node{}, false
	}
	n, ok := walk(nodes)
	if !ok {
		t.Fatalf("no node %q in %s", id, ids(nodes))
	}

	return n
}

func ids(nodes []wire.Node) string {
	var out []string
	var walk func(nodes []wire.Node)
	walk = func(nodes []wire.Node) {
		for _, n := range nodes {
			out = append(out, n.ID)
			walk(n.Children)
		}
	}
	walk(nodes)

	return strings.Join(out, ", ")
}

func TestConditionsTravelOnTheNodes(t *testing.T) {
	s := schema.New("form").Components(
		layout.Section("Publishing").Schema(
			form.Select("status").Options(form.Option{Value: "draft", Label: "Draft"}),
			form.DateTimePicker("published_at").VisibleWhen(form.Field("status").Eq("published")),
			form.TextInput("reason").HiddenWhen(form.Field("status").Eq("draft")).RequiredWhen(form.Field("status").Eq("archived")),
			form.TextInput("slug").DisabledOn(schema.Edit),
		),
	)
	nodes := mustNodes(t, s, ctx(schema.Create, schema.State{}))

	if got := find(t, nodes, "form.published_at").Visible; got == nil || got.Op != cond.OpEq || got.Path != "status" {
		t.Errorf("published_at's visible condition is %+v", got)
	}
	reason := find(t, nodes, "form.reason")
	if reason.Visible == nil || reason.Visible.Op != cond.OpNot {
		t.Errorf("reason's visible condition is %+v, want a not", reason.Visible)
	}
	if reason.Required == nil || reason.Required.Op != cond.OpEq {
		t.Errorf("reason's required condition is %+v", reason.Required)
	}
	if got := find(t, nodes, "form.slug").Disabled; got == nil || got.Op != cond.OpOperation {
		t.Errorf("slug's disabled condition is %+v", got)
	}
	if got := find(t, nodes, "form.status"); got.Visible != nil || got.Disabled != nil {
		t.Errorf("status has conditions %+v %+v", got.Visible, got.Disabled)
	}
}

func TestRepeaterChildrenAreRenderedAsATemplate(t *testing.T) {
	s := schema.New("form").Components(
		form.Repeater("items").Schema(
			form.TextInput("name").Required(),
			form.TextInput("url").VisibleWhen(form.Field("kind").Eq("link")),
		),
		form.Repeater("aliases").Simple(form.TextInput("alias")),
	)
	nodes := mustNodes(t, s, ctx(schema.Create, schema.State{}))

	name := find(t, nodes, "form.items.*.name")
	if name.Path != "items.*.name" {
		t.Errorf("the item field's path is %q", name.Path)
	}
	if url := find(t, nodes, "form.items.*.url"); url.Visible == nil || url.Visible.Path != "kind" {
		t.Errorf("the item condition is %+v, want the relative path kind", url.Visible)
	}
	if alias := find(t, nodes, "form.aliases.*"); alias.Path != "aliases.*" {
		t.Errorf("the simple item's path is %q", alias.Path)
	}
}

func TestLayoutsGetStableIDsAndSpans(t *testing.T) {
	s := schema.New("form").Components(
		layout.Tabs(
			layout.Tab("Content").Schema(form.TextInput("title").ColumnSpan(2)),
			layout.Tab("SEO").Schema(layout.Grid(2).Schema(form.TextInput("meta").ColumnSpanFull())),
		),
		layout.Wizard(layout.Step("Basics").Schema(layout.Fieldset("Address").Schema(form.TextInput("city")))),
		layout.Group(form.TextInput("note")),
	)
	nodes := mustNodes(t, s, ctx(schema.Create, schema.State{}))

	for _, id := range []string{"form.tabs.0", "form.tabs.0.tab.content", "form.tabs.0.tab.seo", "form.tabs.0.tab.seo.grid.0", "form.wizard.1", "form.wizard.1.step.basics", "form.wizard.1.step.basics.fieldset.address", "form.group.2"} {
		find(t, nodes, id)
	}
	if span := find(t, nodes, "form.title").Span; span == nil || span.Cols.Default != 2 {
		t.Errorf("title's span is %+v", span)
	}
	if span := find(t, nodes, "form.meta").Span; span == nil || !span.Full {
		t.Errorf("meta's span is %+v", span)
	}
}

func TestServerHiddenComponentsAreLeftOut(t *testing.T) {
	never := func(schema.Context) bool { return false }
	s := schema.New("form").Components(
		form.TextInput("secret").VisibleUsing(never),
		form.TextInput("dependent").VisibleUsing(never).DependsOn("country"),
	)
	nodes := mustNodes(t, s, ctx(schema.Create, schema.State{}))

	if strings.Contains(ids(nodes), "form.secret") {
		t.Errorf("a server-hidden field was rendered: %s", ids(nodes))
	}
	if dep := find(t, nodes, "form.dependent"); !dep.Hidden || dep.Props != nil {
		t.Errorf("a server-hidden field with dependencies renders %+v, want a bare placeholder", dep)
	}
}

func TestFieldsOthersDependOnAreLive(t *testing.T) {
	s := schema.New("form").Components(
		form.Select("country"),
		form.Select("city").DependsOn("country"),
		form.TextInput("title").Live(form.OnBlur()),
		form.Repeater("items").Schema(form.Select("kind"), form.TextInput("url").DependsOn("kind")),
	)
	nodes := mustNodes(t, s, ctx(schema.Create, schema.State{}))

	if live := find(t, nodes, "form.country").Live; live == nil || live.On != wire.LiveOnChange {
		t.Errorf("country is live %+v, want on change", live)
	}
	if live := find(t, nodes, "form.city").Live; live != nil {
		t.Errorf("city is live %+v", live)
	}
	if live := find(t, nodes, "form.title").Live; live == nil || live.On != wire.LiveOnBlur {
		t.Errorf("title is live %+v, want on blur", live)
	}
	if live := find(t, nodes, "form.items.*.kind").Live; live == nil {
		t.Error("an item field another item field depends on is not live")
	}
}

func TestEntriesPlaceFieldsAtConcretePaths(t *testing.T) {
	s := schema.New("form").Components(
		form.TextInput("title"),
		form.Repeater("items").Schema(
			form.Select("kind"),
			form.TextInput("url").VisibleWhen(form.Field("kind").Eq("link")).RequiredWhen(form.Field("/title").Filled()),
		),
	)
	state := schema.State{"title": "x", "items": []any{
		map[string]any{"kind": "link"},
		map[string]any{"kind": "file"},
	}}

	got := map[string]string{}
	for _, e := range s.Entries(ctx(schema.Create, state)) {
		got[e.Path] = describe(e)
	}
	want := map[string]string{
		"title":        "visible",
		"items":        "visible",
		"items.0.kind": "visible scope=items.0",
		"items.0.url":  "visible required scope=items.0",
		"items.1.kind": "visible scope=items.1",
		"items.1.url":  "hidden required scope=items.1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("entries are\n%v\nwant\n%v", got, want)
	}
}

func describe(e schema.Entry) string {
	parts := []string{"hidden"}
	if e.Visible {
		parts[0] = "visible"
	}
	if e.Disabled {
		parts = append(parts, "disabled")
	}
	if e.Required {
		parts = append(parts, "required")
	}
	if e.Scope != "" {
		parts = append(parts, "scope="+e.Scope)
	}

	return strings.Join(parts, " ")
}

func TestHiddenAndDisabledLayoutsPassThatOnToTheirFields(t *testing.T) {
	s := schema.New("form").Components(
		layout.Section("Billing").VisibleWhen(form.Field("paid").Truthy()).Schema(form.TextInput("iban")),
		layout.Fieldset("Locked").Disabled().Schema(form.TextInput("code")),
	)

	for _, e := range s.Entries(ctx(schema.Create, schema.State{"paid": false})) {
		switch e.Path {
		case "iban":
			if e.Visible {
				t.Error("a field in a hidden section is visible")
			}
		case "code":
			if !e.Disabled {
				t.Error("a field in a disabled fieldset is enabled")
			}
		}
	}
}

func TestDehydrateKeepsOnlyWhatIsSaved(t *testing.T) {
	s := schema.New("form").Components(
		form.TextInput("title"),
		form.TextInput("published_at").VisibleWhen(form.Field("status").Eq("published")),
		form.Select("status"),
		form.TextInput("slug").Disabled(),
		form.TextInput("password_confirmation").Dehydrated(false),
		form.Repeater("items").Schema(
			form.Select("kind"),
			form.TextInput("url").VisibleWhen(form.Field("kind").Eq("link")),
		),
		form.Repeater("aliases").Simple(form.TextInput("alias")),
	)
	state := schema.State{
		"title": "Hello", "published_at": "2026-01-01", "status": "draft", "slug": "forged",
		"password_confirmation": "x", "is_admin": true,
		"items": []any{
			map[string]any{"kind": "link", "url": "https://a", "__key": "k1", "extra": 1},
			map[string]any{"kind": "file", "url": "https://b"},
		},
		"aliases": []any{"a", "b"},
	}
	c := ctx(schema.Create, state)

	got := schema.Dehydrate(s.Entries(c), state)
	want := schema.State{
		"title":  "Hello",
		"status": "draft",
		"items": []any{
			map[string]any{"kind": "link", "url": "https://a"},
			map[string]any{"kind": "file"},
		},
		"aliases": []any{"a", "b"},
	}
	if !sameJSON(got, want) {
		t.Errorf("Dehydrate = %v, want %v", got, want)
	}
}

func TestEvaluateRunsTheChangedFieldsHookAndRerendersItsDependents(t *testing.T) {
	cities := map[string][]form.Option{
		"fr": {{Value: "paris", Label: "Paris"}},
		"de": {{Value: "berlin", Label: "Berlin"}},
	}
	s := schema.New("form").Components(
		form.TextInput("title").Live(form.OnBlur()).AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
			set.Value("slug", strings.ToLower(strings.ReplaceAll(c.State.String("title"), " ", "-")))
			return nil
		}),
		form.TextInput("slug"),
		form.Select("country").Live(),
		form.Select("city").DependsOn("country").OptionsFrom(func(c schema.Context) ([]form.Option, error) {
			return cities[c.State.String("country")], nil
		}),
	)

	result, err := s.Evaluate(ctx(schema.Create, schema.State{"title": "Hello World"}), "title")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Set, map[string]any{"slug": "hello-world"}) || len(result.Patch) != 0 {
		t.Errorf("evaluating title gives %+v", result)
	}

	result, err = s.Evaluate(ctx(schema.Create, schema.State{"country": "de"}), "country")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Patch) != 1 || result.Patch[0].ID != "form.city" {
		t.Fatalf("evaluating country patches %s", ids(result.Patch))
	}
	props := result.Patch[0].Props.(wire.SelectProps)
	if len(props.Options) != 1 || props.Options[0].Value != "berlin" {
		t.Errorf("the patched city has options %+v", props.Options)
	}
}

func TestEvaluateInsideARepeaterItemWritesInsideTheItem(t *testing.T) {
	s := schema.New("form").Components(
		form.Repeater("items").Schema(
			form.TextInput("name").Live().AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
				name := c.State.String(c.Scope + ".name")
				set.Value("code", strings.ToUpper(name))
				set.Value("/last", name)
				return nil
			}),
			form.TextInput("code"),
		),
	)
	state := schema.State{"items": []any{map[string]any{"name": "a"}, map[string]any{"name": "b"}}}

	result, err := s.Evaluate(ctx(schema.Create, state), "items.1.name")
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"items.1.code": "B", "last": "b"}; !reflect.DeepEqual(result.Set, want) {
		t.Errorf("Set = %v, want %v", result.Set, want)
	}
}

func TestEvaluatePatchesADependentOnlyInTheChangedItem(t *testing.T) {
	cities := map[string][]form.Option{
		"fr": {{Value: "paris", Label: "Paris"}},
		"de": {{Value: "berlin", Label: "Berlin"}},
	}
	s := schema.New("form").Components(
		form.Repeater("addresses").Schema(
			form.Select("country"),
			form.Select("city").DependsOn("country").OptionsFrom(func(c schema.Context) ([]form.Option, error) {
				return cities[c.State.String(c.Scope+".country")], nil
			}),
		),
	)
	state := schema.State{"addresses": []any{
		map[string]any{"country": "fr"},
		map[string]any{"country": "de"},
	}}

	result, err := s.Evaluate(ctx(schema.Create, state), "addresses.1.country")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Patch) != 1 {
		t.Fatalf("evaluating addresses.1.country patches %s", ids(result.Patch))
	}
	city := result.Patch[0]
	if city.ID != "form.addresses.*.city" || city.Scope != "addresses.1" {
		t.Errorf("the patch is %s in scope %q, want form.addresses.*.city in addresses.1", city.ID, city.Scope)
	}
	if props := city.Props.(wire.SelectProps); len(props.Options) != 1 || props.Options[0].Value != "berlin" {
		t.Errorf("the patched city has options %+v", props.Options)
	}
}

func TestEvaluateIgnoresHiddenFields(t *testing.T) {
	ran := false
	s := schema.New("form").Components(
		form.TextInput("title").Live().VisibleWhen(form.Field("on").Truthy()).AfterStateUpdated(func(schema.Context, schema.Setter) error {
			ran = true
			return nil
		}),
	)

	if _, err := s.Evaluate(ctx(schema.Create, schema.State{"on": false}), "title"); err != nil {
		t.Fatal(err)
	}
	if ran {
		t.Error("a hidden field's hook ran")
	}
}

func TestStateSetWritesNestedPaths(t *testing.T) {
	s := schema.State{"items": []any{map[string]any{"a": 1}}}
	s.Set("items.0.b", 2)
	s.Set("seo.title", "T")
	s.Set("top", true)

	want := schema.State{"items": []any{map[string]any{"a": 1, "b": 2}}, "seo": map[string]any{"title": "T"}, "top": true}
	if !sameJSON(s, want) {
		t.Errorf("state is %v, want %v", s, want)
	}
}

func sameJSON(a, b any) bool {
	ja, _ := json.Marshal(a, json.Deterministic(true))
	jb, _ := json.Marshal(b, json.Deterministic(true))

	return string(ja) == string(jb)
}

func mustNodes(t *testing.T, s *schema.Schema, c schema.Context) []wire.Node {
	t.Helper()

	nodes, err := s.Nodes(c)
	if err != nil {
		t.Fatal(err)
	}

	return nodes
}

func TestServerHiddenFieldsKeepTheirValuesOffTheBrowser(t *testing.T) {
	never := func(schema.Context) bool { return false }
	s := schema.New("form").Components(
		form.TextInput("title").Live().AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
			set.Value("secret", "from the hook")
			set.Value("slug", "visible")
			return nil
		}),
		form.TextInput("slug"),
		form.TextInput("secret").VisibleUsing(never),
		layout.Section("Private").Schema(form.TextInput("salary")).VisibleUsing(never),
		form.Repeater("items").Schema(form.TextInput("note").VisibleUsing(never)),
	)
	c := ctx(schema.Edit, schema.State{"title": "x"})
	if got := s.HiddenOnServer(c); !reflect.DeepEqual(got, []string{"secret", "salary"}) {
		t.Errorf("HiddenOnServer() = %v, want [secret salary]", got)
	}
	result, err := s.Evaluate(c, "title")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := result.Set["secret"]; ok || result.Set["slug"] != "visible" {
		t.Errorf("the eval sets %v, want slug only", result.Set)
	}
}
