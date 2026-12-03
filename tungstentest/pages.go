package tungstentest

import (
	"net/http"
	"strings"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/hook"
	"github.com/florinp/tungsten/wire"
)

// PageTester is a custom page (panel.Page) that is not a form.
type PageTester struct {
	p    *PanelTester
	res  *webtest.Response
	page wire.Page
}

// Page visits the custom page with slug. It does not check the status, so
// AssertForbidden works; the other assertions expect a page.
func (p *PanelTester) Page(slug string) *PageTester {
	p.t.Helper()

	pt := &PageTester{p: p, res: p.visit(http.MethodGet, p.path+"/pages/"+slug, nil, nil)}
	if pt.res.Status == http.StatusOK {
		pt.page = pt.res.Prop[wire.Page]("page")
	}

	return pt
}

// PageForm visits the custom page with slug whose body is a form, to fill
// and submit it.
func (p *PanelTester) PageForm(slug string) *FormTester {
	p.t.Helper()

	return p.form(p.path + "/pages/" + slug)
}

// Response returns the page's response.
func (pt *PageTester) Response() *webtest.Response { return pt.res }

// PageProps returns the page's structure.
func (pt *PageTester) PageProps() wire.Page { return pt.page }

// Prop returns the prop at path, such as "totals" on a page a Handle
// function rendered, decoded as JSON values.
func (pt *PageTester) Prop(path string) any {
	pt.p.t.Helper()

	return pt.res.Prop[any](path)
}

// AssertOK checks the page answered 200 with component, the Inertia page
// component: "tungsten/Page" for every kind but a Handle page.
func (pt *PageTester) AssertOK(component string) *PageTester {
	pt.p.t.Helper()

	pt.res.AssertOK().AssertInertia(component)

	return pt
}

// AssertForbidden checks the page answered 403.
func (pt *PageTester) AssertForbidden() *PageTester {
	pt.p.t.Helper()

	pt.res.AssertForbidden()

	return pt
}

// AssertKind checks the page's kind, such as "custom" or "dashboard".
func (pt *PageTester) AssertKind(kind string) *PageTester {
	pt.p.t.Helper()

	if pt.page.Kind != kind {
		pt.p.t.Errorf("tungstentest: the page's kind is %q, want %q", pt.page.Kind, kind)
	}

	return pt
}

// AssertTitle checks the page's title.
func (pt *PageTester) AssertTitle(title string) *PageTester {
	pt.p.t.Helper()

	if pt.page.Title != title {
		pt.p.t.Errorf("tungstentest: the page's title is %q, want %q", pt.page.Title, title)
	}

	return pt
}

// AssertEntry checks that a Content page's entry at path shows text.
func (pt *PageTester) AssertEntry(path, text string) *PageTester {
	pt.p.t.Helper()

	assertEntry(pt.p.t, pt.page.Body, path, text)

	return pt
}

// Custom returns the props of a Component page's body.
func (pt *PageTester) Custom() wire.CustomPageProps {
	pt.p.t.Helper()

	var props wire.CustomPageProps
	if len(pt.page.Body) != 1 || pt.page.Body[0].Type != "custom" {
		pt.p.t.Fatalf("tungstentest: the page's body is not a custom component: %+v", pt.page.Body)
	}
	DecodeProps(pt.p.t, pt.page.Body[0], &props)

	return props
}

// Widgets returns the widgets of a dashboard page.
func (pt *PageTester) Widgets() *WidgetsTester {
	pt.p.t.Helper()

	return newWidgets(pt.p, pt.res)
}

// Hooks returns the render hooks' nodes on the page at path, relative to
// the panel, by slot.
func (p *PanelTester) Hooks(path string) map[string][]wire.Node {
	p.t.Helper()

	res := p.Visit(path)
	if res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: GET %s%s answered %d:\n%s", p.path, path, res.Status, excerpt(res.Body))
	}

	return res.Prop[wire.Shared]("tungsten").Hooks
}

// AssertRenderHook checks that the dashboard's slot name holds a node
// whose ID or custom component key is id.
func (p *PanelTester) AssertRenderHook(name hook.Name, id string) *PanelTester {
	p.t.Helper()

	return p.AssertRenderHookOn("", name, id)
}

// AssertRenderHookOn checks that the slot name on the page at path holds a
// node whose ID or custom component key is id.
func (p *PanelTester) AssertRenderHookOn(path string, name hook.Name, id string) *PanelTester {
	p.t.Helper()

	nodes := p.Hooks(path)[string(name)]
	if !hasNode(nodes, id) {
		p.t.Errorf("tungstentest: the %s slot on %s%s has no %q; it has %s", name, p.path, path, id, nodeIDs(nodes))
	}

	return p
}

// AssertRenderHookMissing checks that the slot name on the page at path
// has no node whose ID or custom component key is id.
func (p *PanelTester) AssertRenderHookMissing(path string, name hook.Name, id string) *PanelTester {
	p.t.Helper()

	if hasNode(p.Hooks(path)[string(name)], id) {
		p.t.Errorf("tungstentest: the %s slot on %s%s has %q", name, p.path, path, id)
	}

	return p
}

func hasNode(nodes []wire.Node, id string) bool {
	found := false
	walkNodes(nodes, func(n wire.Node) {
		if n.ID == id || n.Component == id {
			found = true
		}
	})

	return found
}

func nodeIDs(nodes []wire.Node) string {
	var ids []string
	walkNodes(nodes, func(n wire.Node) { ids = append(ids, n.ID) })
	if len(ids) == 0 {
		return "nothing"
	}

	return strings.Join(ids, ", ")
}
