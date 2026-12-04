package tungstentest

import (
	"bytes"
	"compress/gzip"
	"encoding/json/v2"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/richtext"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Set sets the field at path, such as "links.0.label", as a user would.
// When the field is live, Set sends the change to the server, as the
// browser does when the field's trigger fires, and applies the response:
// values the server sets and components it re-renders.
func (f *FormTester) Set(path string, value any) *FormTester {
	f.p.t.Helper()

	schema.State(f.state).Set(path, value)
	if p, ok := f.place(path); ok && p.node.Live != nil {
		f.Eval(path)
	}

	return f
}

// Eval sends a change of the field at path to the server's eval endpoint,
// whether or not the field is live, and applies the response.
func (f *FormTester) Eval(path string) *FormTester {
	f.p.t.Helper()

	body, err := json.Marshal(wire.EvalRequest{PageRef: f.pageRef(), Schema: "form", Changed: path, State: f.state})
	if err != nil {
		f.p.t.Fatalf("tungstentest: the eval request doesn't encode: %v", err)
	}
	res := f.p.sendJSON(f.p.path+"/-/eval", body)
	f.evals++
	if res.Status != http.StatusOK {
		f.p.t.Fatalf("tungstentest: evaluating %q answered %d:\n%s", path, res.Status, excerpt(res.Body))
	}
	var result wire.EvalResult
	if err := json.Unmarshal([]byte(res.Body), &result); err != nil {
		f.p.t.Fatalf("tungstentest: the eval response doesn't decode: %v", err)
	}
	for key, v := range result.Set {
		schema.State(f.state).Set(key, v)
	}
	f.applyPatches(result.Patch)

	return f
}

// EvalCount returns the number of eval requests sent since the page opened.
func (f *FormTester) EvalCount() int { return f.evals }

// AddItem appends item to the repeater at path.
func (f *FormTester) AddItem(path string, item any) *FormTester {
	f.p.t.Helper()

	current, _ := schema.State(f.state).Path(path)
	list, _ := current.([]any)

	return f.Set(path, append(list, item))
}

// RemoveItem removes the item at index from the repeater at path.
func (f *FormTester) RemoveItem(path string, index int) *FormTester {
	f.p.t.Helper()

	current, _ := schema.State(f.state).Path(path)
	list, _ := current.([]any)
	if index < 0 || index >= len(list) {
		f.p.t.Fatalf("tungstentest: %s has no item %d", path, index)
	}

	return f.Set(path, append(list[:index:index], list[index+1:]...))
}

// MoveItem moves the item at from to the index to in the repeater or
// builder at path, as the move buttons do.
func (f *FormTester) MoveItem(path string, from, to int) *FormTester {
	f.p.t.Helper()

	current, _ := schema.State(f.state).Path(path)
	list, _ := current.([]any)
	if from < 0 || from >= len(list) || to < 0 || to >= len(list) {
		f.p.t.Fatalf("tungstentest: %s has %d items; can't move %d to %d", path, len(list), from, to)
	}
	moved := slices.Clone(list)
	item := moved[from]
	moved = slices.Delete(moved, from, from+1)
	moved = slices.Insert(moved, to, item)

	return f.Set(path, moved)
}

// AddBlock appends a block of the kind named block to the builder at path,
// as picking it in the builder's menu does: its data starts with the
// block's fields' defaults, then data is filled in over them, with keys
// that are paths inside the block's data, such as "title". Filled fields
// that are live send their changes to the server.
func (f *FormTester) AddBlock(path, block string, data State) *FormTester {
	f.p.t.Helper()

	p, ok := f.place(path)
	if !ok || p.node.Type != "field.builder" {
		f.p.t.Fatalf("tungstentest: the form has no builder %q", path)
	}
	var template *wire.Node
	for i, child := range p.node.Children {
		if propString(child, "name") == block {
			template = &p.node.Children[i]
		}
	}
	if template == nil {
		f.p.t.Fatalf("tungstentest: the builder %q has no block %q", path, block)
	}
	item := map[string]any{}
	prefix := p.node.Path + ".*.data."
	walkNodes(template.Children, func(n wire.Node) {
		rest, ok := strings.CutPrefix(n.Path, prefix)
		if !ok || strings.Contains(rest, "*") {
			return
		}
		var props struct {
			Default any `json:"default"`
		}
		DecodeProps(f.p.t, n, &props)
		value := props.Default
		if value == nil && (n.Type == "field.repeater" || n.Type == "field.builder") {
			value = []any{}
		}
		schema.State(item).Set(rest, value)
	})

	current, _ := schema.State(f.state).Path(path)
	list, _ := current.([]any)
	schema.State(f.state).Set(path, append(slices.Clip(list), map[string]any{"type": block, "data": item}))
	index := len(list)
	for _, key := range slices.Sorted(maps.Keys(data)) {
		f.Set(path+"."+strconv.Itoa(index)+".data."+key, data[key])
	}

	return f
}

// FillEditor sets the content of the rich, markdown or code editor at
// path, as typing into it does. An empty rich editor document, such as
// "<p></p>", is sent as "", as the browser sends it.
func (f *FormTester) FillEditor(path, content string) *FormTester {
	f.p.t.Helper()

	p, ok := f.place(path)
	if !ok {
		f.p.t.Fatalf("tungstentest: the form has no field %q", path)
	}
	switch p.node.Type {
	case "field.rich-editor":
		if richtext.Text(content) == "" {
			content = ""
		}
	case "field.markdown-editor", "field.code-editor":
	default:
		f.p.t.Fatalf("tungstentest: the field %q is a %s, not an editor", path, p.node.Type)
	}

	return f.Set(path, content)
}

// ValidateStep checks the wizard step labelled step, or with that node ID,
// as the browser does before leaving it. Assert on the result with
// AssertHasErrors and AssertHasNoErrors.
func (f *FormTester) ValidateStep(step string) *FormTester {
	f.p.t.Helper()

	id := ""
	walkNodes(f.page.Body, func(n wire.Node) {
		if n.Type == "layout.step" && (n.ID == step || propString(n, "label") == step) {
			id = n.ID
		}
	})
	if id == "" {
		f.p.t.Fatalf("tungstentest: the form has no step %q", step)
	}
	body, err := json.Marshal(wire.StepRequest{PageRef: f.pageRef(), Schema: "form", Step: id, State: f.state})
	if err != nil {
		f.p.t.Fatalf("tungstentest: the step request doesn't encode: %v", err)
	}
	res := f.p.sendJSON(f.p.path+"/-/validate-step", body)
	switch res.Status {
	case http.StatusNoContent:
		f.errs = map[string]string{}
	case http.StatusUnprocessableEntity:
		var failed struct {
			Errors map[string][]string `json:"errors"`
		}
		if err := json.Unmarshal([]byte(res.Body), &failed); err != nil {
			f.p.t.Fatalf("tungstentest: the step's errors don't decode: %v\n%s", err, excerpt(res.Body))
		}
		f.errs = map[string]string{}
		for field, messages := range failed.Errors {
			if len(messages) > 0 {
				f.errs[field] = messages[0]
			}
		}
	default:
		f.p.t.Fatalf("tungstentest: validating step %q answered %d:\n%s", step, res.Status, excerpt(res.Body))
	}

	return f
}

// AssertFieldExists fails the test unless the page has a field at path.
func (f *FormTester) AssertFieldExists(path string) *FormTester {
	f.p.t.Helper()

	if _, ok := f.place(path); !ok {
		f.p.t.Errorf("tungstentest: the form has no field %q", path)
	}

	return f
}

// AssertFieldMissing fails the test if the page has a field at path, such
// as one the server hides.
func (f *FormTester) AssertFieldMissing(path string) *FormTester {
	f.p.t.Helper()

	if p, ok := f.place(path); ok && !p.node.Hidden {
		f.p.t.Errorf("tungstentest: the form has a field %q", path)
	}

	return f
}

// AssertFieldVisible fails the test unless the field at path shows for the
// current state, as the browser would evaluate its conditions.
func (f *FormTester) AssertFieldVisible(path string) *FormTester {
	f.p.t.Helper()

	if !f.check(path, f.visible) {
		f.p.t.Errorf("tungstentest: %q is hidden, want visible", path)
	}

	return f
}

// AssertFieldHidden fails the test unless the field at path is hidden for
// the current state.
func (f *FormTester) AssertFieldHidden(path string) *FormTester {
	f.p.t.Helper()

	if f.check(path, f.visible) {
		f.p.t.Errorf("tungstentest: %q is visible, want hidden", path)
	}

	return f
}

// AssertFieldDisabled fails the test unless the field at path is disabled
// for the current state.
func (f *FormTester) AssertFieldDisabled(path string) *FormTester {
	f.p.t.Helper()

	if !f.check(path, f.disabled) {
		f.p.t.Errorf("tungstentest: %q is enabled, want disabled", path)
	}

	return f
}

// AssertFieldEnabled fails the test unless the field at path is enabled
// for the current state.
func (f *FormTester) AssertFieldEnabled(path string) *FormTester {
	f.p.t.Helper()

	if f.check(path, f.disabled) {
		f.p.t.Errorf("tungstentest: %q is disabled, want enabled", path)
	}

	return f
}

// AssertFieldRequired fails the test unless the field at path is marked
// required for the current state.
func (f *FormTester) AssertFieldRequired(path string) *FormTester {
	f.p.t.Helper()

	if !f.check(path, f.required) {
		f.p.t.Errorf("tungstentest: %q is optional, want required", path)
	}

	return f
}

// AssertFieldOptional fails the test if the field at path is marked
// required for the current state.
func (f *FormTester) AssertFieldOptional(path string) *FormTester {
	f.p.t.Helper()

	if f.check(path, f.required) {
		f.p.t.Errorf("tungstentest: %q is required, want optional", path)
	}

	return f
}

// Field returns the node of the field at path, as the page renders it now.
func (f *FormTester) Field(path string) wire.Node {
	f.p.t.Helper()

	p, ok := f.place(path)
	if !ok {
		f.p.t.Fatalf("tungstentest: the form has no field %q", path)
	}

	return p.node
}

// PayloadSize returns the size of the last response's body, as sent and
// gzipped.
func (f *FormTester) PayloadSize() (raw, gzipped int) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	_, _ = w.Write([]byte(f.res.Body))
	_ = w.Close()

	return len(f.res.Body), buf.Len()
}

func (f *FormTester) check(path string, test func(placed) bool) bool {
	f.p.t.Helper()

	p, ok := f.place(path)
	if !ok {
		f.p.t.Fatalf("tungstentest: the form has no field %q", path)
	}

	return test(p)
}

func (f *FormTester) env(scope string) cond.Env {
	return cond.Env{Scope: scope, Operation: f.page.Operation}
}

func (f *FormTester) visible(p placed) bool {
	for _, n := range p.chain {
		if n.node.Hidden || n.node.Visible != nil && !cond.Eval(*n.node.Visible, f.state, f.env(n.scope)) {
			return false
		}
	}

	return true
}

func (f *FormTester) disabled(p placed) bool {
	for _, n := range p.chain {
		if n.node.Disabled != nil && cond.Eval(*n.node.Disabled, f.state, f.env(n.scope)) {
			return true
		}
	}

	return false
}

func (f *FormTester) required(p placed) bool {
	if p.node.Required != nil && cond.Eval(*p.node.Required, f.state, f.env(p.scope)) {
		return true
	}
	var props struct {
		Required bool `json:"required"`
	}
	encoded, _ := json.Marshal(p.node.Props)
	_ = json.Unmarshal(encoded, &props)

	return props.Required
}

func (f *FormTester) pageRef() wire.PageRef {
	return wire.PageRef{Route: f.page.Route, PageKey: f.page.RecordKey, Signature: f.page.Signature}
}

// placed is a node with the concrete repeater item scope it sits in.
type placed struct {
	node  wire.Node
	scope string
	// chain is the node and its ancestors, outermost first.
	chain []placed
}

// place finds the field node at the concrete path, such as "links.0.url",
// whose template path is "links.*.url".
func (f *FormTester) place(path string) (placed, bool) {
	segments := strings.Split(path, ".")
	want := templateOf(path)

	var found placed
	ok := false
	var visit func(nodes []wire.Node, scope string, chain []placed)
	visit = func(nodes []wire.Node, scope string, chain []placed) {
		for _, n := range nodes {
			if ok {
				return
			}
			if scope != "" {
				if patched, has := f.scoped[scope+"|"+n.ID]; has {
					n = patched
				}
			}
			here := placed{node: n, scope: scope}
			inner := append(chain[:len(chain):len(chain)], here)
			if n.Path != "" && n.Path == want {
				here.chain = inner
				found, ok = here, true
				return
			}
			childScope := scope
			if n.Type == "field.repeater" && n.Path != "" {
				depth := strings.Count(n.Path, ".") + 2
				if depth <= len(segments) {
					childScope = strings.Join(segments[:depth], ".")
				}
			}
			if n.Type == "field.builder" && n.Path != "" {
				// Only the block of the item's type holds the path.
				depth := strings.Count(n.Path, ".") + 2
				if depth >= len(segments) {
					continue
				}
				item := strings.Join(segments[:depth], ".")
				kind := schema.State(f.state).String(item + ".type")
				for _, block := range n.Children {
					if propString(block, "name") == kind {
						visit(block.Children, item+".data", append(inner[:len(inner):len(inner)], placed{node: block, scope: scope}))
					}
				}
				continue
			}
			visit(n.Children, childScope, inner)
		}
	}
	visit(f.page.Body, "", nil)

	return found, ok
}

// applyPatches replaces nodes as the browser does: a patch with a scope
// replaces its node in that repeater item only.
func (f *FormTester) applyPatches(nodes []wire.Node) {
	for _, node := range nodes {
		if node.Scope != "" {
			f.scoped[node.Scope+"|"+node.ID] = node
			continue
		}
		f.page.Body = patch(f.page.Body, node)
	}
}

// patch replaces the node with node's ID in nodes, at any depth.
func patch(nodes []wire.Node, node wire.Node) []wire.Node {
	for i := range nodes {
		if nodes[i].ID == node.ID {
			nodes[i] = node
			continue
		}
		nodes[i].Children = patch(nodes[i].Children, node)
	}

	return nodes
}

func walkNodes(nodes []wire.Node, visit func(wire.Node)) {
	for _, n := range nodes {
		visit(n)
		walkNodes(n.Children, visit)
	}
}

func propString(n wire.Node, key string) string {
	encoded, _ := json.Marshal(n.Props)
	var props map[string]any
	_ = json.Unmarshal(encoded, &props)
	s, _ := props[key].(string)

	return s
}

// sendJSON posts body to target as the browser's fetch client does.
func (p *PanelTester) sendJSON(target string, body []byte) *webtest.Response {
	p.t.Helper()

	request := httptest.NewRequest(http.MethodPost, target, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Requested-With", "XMLHttpRequest")

	return p.do(request)
}

// DecodeProps decodes a node's props into out, such as a struct with the
// fields of the node type's props.
func DecodeProps(t testing.TB, node wire.Node, out any) {
	t.Helper()

	encoded, err := json.Marshal(node.Props)
	if err == nil {
		err = json.Unmarshal(encoded, out)
	}
	if err != nil {
		t.Fatalf("tungstentest: the props of %s don't decode: %v", node.ID, err)
	}
}

// templateOf replaces the list indexes of a concrete path with "*".
func templateOf(path string) string {
	segments := strings.Split(path, ".")
	for i, s := range segments {
		if _, err := strconv.Atoi(s); err == nil {
			segments[i] = "*"
		}
	}

	return strings.Join(segments, ".")
}
