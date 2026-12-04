package tungstentest

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"testing"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/notify"
	"github.com/florinp/tungsten/wire"
)

// FormTester is a page with a form: a resource's create or edit page, or
// one of the panel's auth pages.
type FormTester struct {
	p      *PanelTester
	target string
	res    *webtest.Response
	page   wire.Page
	form   wire.FormProps
	state  State
	// errs are the validation errors of the last submit or step check.
	errs map[string]string
	// evals counts the eval requests sent since the page opened.
	evals int
	// scoped holds patches for nodes inside one repeater item, by scope and
	// ID, as the browser keeps them.
	scoped map[string]wire.Node
}

// Create visits the create page of the resource with slug.
func (p *PanelTester) Create(slug string) *FormTester {
	p.t.Helper()

	return p.form(p.path + "/" + slug + "/create")
}

// Edit visits the edit page of the record with key in the resource with slug.
func (p *PanelTester) Edit(slug string, key any) *FormTester {
	p.t.Helper()

	return p.form(fmt.Sprintf("%s/%s/%s/edit", p.path, slug, keyOf(p.t, key)))
}

func (p *PanelTester) form(target string) *FormTester {
	p.t.Helper()

	f := &FormTester{p: p, target: target}
	f.res = p.visit(http.MethodGet, target, nil, nil)
	if f.res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: GET %s answered %d, want 200:\n%s", target, f.res.Status, excerpt(f.res.Body))
	}
	f.read()

	return f
}

// read takes the page structure, the form's props and its state from the
// current response.
func (f *FormTester) read() {
	f.p.t.Helper()

	f.res.AssertInertia("tungsten/Page")
	f.page = f.res.Prop[wire.Page]("page")
	f.state = f.record()
	f.errs = f.pageErrors()
	for _, node := range f.page.Body {
		if node.Type == "form" {
			encoded, err := json.Marshal(node.Props)
			if err == nil {
				err = json.Unmarshal(encoded, &f.form)
			}
			if err != nil {
				f.p.t.Fatalf("tungstentest: the form's props don't decode: %v", err)
			}
			f.scoped = map[string]wire.Node{}
			f.applyPatches(f.form.Patches)
			return
		}
	}
	// A submit can land on a page with no form, such as the dashboard
	// after a login.
	f.form = wire.FormProps{}
}

// Response returns the last response.
func (f *FormTester) Response() *webtest.Response { return f.res }

// State returns the form's current state.
func (f *FormTester) State() State { return f.state }

// Fill sets the given fields of the form's state as a user would: in the
// order the form shows them, then keys the form does not show, sorted. Keys
// are state paths, such as "links.0.label". When a filled field is live,
// Fill sends its change to the server, as the browser does, and applies the
// response.
func (f *FormTester) Fill(state State) *FormTester {
	f.p.t.Helper()

	order := map[string]int{}
	walkNodes(f.page.Body, func(n wire.Node) {
		if _, ok := order[n.Path]; n.Path != "" && !ok {
			order[n.Path] = len(order)
		}
	})
	rank := func(path string) int {
		if i, ok := order[templateOf(path)]; ok {
			return i
		}
		return len(order)
	}
	paths := slices.Sorted(maps.Keys(state))
	slices.SortStableFunc(paths, func(a, b string) int { return rank(a) - rank(b) })
	for _, path := range paths {
		f.Set(path, state[path])
	}

	return f
}

// Submit sends the form's state as the browser does, and follows the
// redirect. After a successful submit, the tester is on the page it was
// redirected to; after a failed one, it stays on the form.
func (f *FormTester) Submit() *FormTester {
	f.p.t.Helper()

	if f.form.Action == "" {
		f.p.t.Fatalf("tungstentest: %s has no form to submit", f.target)
	}
	method := http.MethodPost
	if f.form.Method == "put" {
		method = http.MethodPut
	}
	body, err := json.Marshal(f.state)
	if err != nil {
		f.p.t.Fatalf("tungstentest: the form state doesn't encode: %v", err)
	}
	state := f.state
	f.res = f.p.visit(method, f.form.Action, body, http.Header{"Referer": {f.target}})
	if f.res.Status != http.StatusOK {
		f.p.t.Fatalf("tungstentest: submitting %s answered %d:\n%s", f.target, f.res.Status, excerpt(f.res.Body))
	}
	f.read()
	if len(f.errs) > 0 {
		// A failed submit leaves the browser's state as it was.
		f.state = state
	}

	return f
}

// record returns the page's record state, or nil on a page without one.
func (f *FormTester) record() State {
	var page struct {
		Props struct {
			Data struct {
				Record State `json:"record"`
			} `json:"data"`
		} `json:"props"`
	}
	_ = json.Unmarshal([]byte(f.res.Body), &page)

	return page.Props.Data.Record
}

// errors returns the validation errors of the last submit or step check.
func (f *FormTester) errors() map[string]string { return f.errs }

// Errors returns the validation errors of the last submit or step check,
// by field path.
func (f *FormTester) Errors() map[string]string { return f.errs }

// pageErrors reads the validation errors the page received.
func (f *FormTester) pageErrors() map[string]string {
	f.p.t.Helper()

	var page struct {
		Props struct {
			Errors map[string]string `json:"errors"`
		} `json:"props"`
	}
	if err := json.Unmarshal([]byte(f.res.Body), &page); err != nil {
		f.p.t.Fatalf("tungstentest: the response isn't an Inertia page: %v", err)
	}

	return page.Props.Errors
}

// AssertHasErrors fails the test unless each field has a validation error.
func (f *FormTester) AssertHasErrors(fields ...string) *FormTester {
	f.p.t.Helper()

	errs := f.errors()
	if len(errs) == 0 {
		f.p.t.Errorf("tungstentest: the form has no errors, want errors for %v", fields)
	}
	for _, field := range fields {
		if _, ok := errs[field]; !ok {
			f.p.t.Errorf("tungstentest: %q has no error; the errors are %v", field, errs)
		}
	}

	return f
}

// AssertHasNoErrors fails the test if the form has validation errors.
func (f *FormTester) AssertHasNoErrors() *FormTester {
	f.p.t.Helper()

	if errs := f.errors(); len(errs) > 0 {
		f.p.t.Errorf("tungstentest: the form has errors %v", errs)
	}

	return f
}

// AssertErrorMessage fails the test unless field's error is message.
func (f *FormTester) AssertErrorMessage(field, message string) *FormTester {
	f.p.t.Helper()

	if got := f.errors()[field]; got != message {
		f.p.t.Errorf("tungstentest: %q's error is %q, want %q", field, got, message)
	}

	return f
}

// AssertFormState fails the test unless the form's state holds each given
// value.
func (f *FormTester) AssertFormState(want State) *FormTester {
	f.p.t.Helper()

	for _, key := range slices.Sorted(maps.Keys(want)) {
		if !sameJSON(f.state[key], want[key]) {
			f.p.t.Errorf("tungstentest: the form's %q is %#v, want %#v", key, f.state[key], want[key])
		}
	}

	return f
}

// AssertRedirectedTo fails the test unless the last submit was redirected to
// path.
func (f *FormTester) AssertRedirectedTo(path string) *FormTester {
	f.p.t.Helper()

	if f.target != path && f.page.Route != "" {
		if len(f.res.Redirects) == 0 {
			f.p.t.Errorf("tungstentest: the form was not redirected")
			return f
		}
		if got := f.res.Redirects[len(f.res.Redirects)-1].Header.Get("Location"); got != path && relative(got) != path {
			f.p.t.Errorf("tungstentest: redirected to %q, want %q", got, path)
		}
	}

	return f
}

// relative returns an absolute URL's path and query.
func relative(location string) string {
	u, err := url.Parse(location)
	if err != nil {
		return location
	}

	return u.RequestURI()
}

// PageProps returns the current page's structure.
func (f *FormTester) PageProps() wire.Page { return f.page }

// Notifications returns the notifications the last response flashed.
func (f *FormTester) Notifications() []wire.Notification {
	f.p.t.Helper()

	return notifications(f.p.t, f.res)
}

// AssertNotified fails the test unless the last response flashed a
// notification titled title.
func (f *FormTester) AssertNotified(title string) *FormTester {
	f.p.t.Helper()

	assertNotified(f.p.t, f.res, title)

	return f
}

func assertNotified(t testing.TB, res *webtest.Response, title string) {
	t.Helper()

	var titles []string
	for _, n := range notifications(t, res) {
		if n.Title == title {
			return
		}
		titles = append(titles, n.Title)
	}
	t.Errorf("tungstentest: no notification titled %q; the notifications are %q", title, titles)
}

// notifications returns the notifications res flashed.
func notifications(t testing.TB, res *webtest.Response) []wire.Notification {
	t.Helper()

	var page struct {
		Flash map[string]wire.Flash `json:"flash"`
	}
	if err := json.Unmarshal([]byte(res.Body), &page); err != nil {
		t.Errorf("tungstentest: the response isn't an Inertia page (status %d): %v", res.Status, err)
		return nil
	}

	return page.Flash[notify.FlashKey].Notifications
}

func sameJSON(a, b any) bool {
	ja, errA := json.Marshal(a)
	jb, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return reflect.DeepEqual(a, b)
	}
	var va, vb any
	_ = json.Unmarshal(ja, &va)
	_ = json.Unmarshal(jb, &vb)

	return reflect.DeepEqual(va, vb)
}
