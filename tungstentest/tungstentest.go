// Package tungstentest tests panels over HTTP, the way the browser uses
// them, and asserts on the props the React side would receive (ADR-016).
//
//	admin := tungstentest.Panel(t, client, "admin").ActingAs(&user)
//	admin.List("posts").AssertCanSeeRecords(posts...)
//	admin.Create("posts").Fill(tungstentest.State{"title": ""}).Submit().AssertHasErrors("title")
package tungstentest

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"
)

// State is form state to fill.
type State map[string]any

// PanelTester sends requests to one panel.
type PanelTester struct {
	t      testing.TB
	client *laraveltest.Client
	id     string
	// root is the panel's path, where its sign-in pages are; path is
	// where its other pages are, with the tenant in route mode.
	root    string
	path    string
	host    string
	version string
	// recorded collects the requests sent while AssertCannotReach runs
	// a step.
	recorded *[]recorded
}

// recorded is a request a tester sent.
type recorded struct {
	method, target string
	body           []byte
	header         http.Header
}

// Panel returns a tester for the panel with ID id, served at "/" + id.
func Panel(t testing.TB, client *laraveltest.Client, id string) *PanelTester {
	return &PanelTester{t: t, client: client, id: id, root: "/" + id, path: "/" + id}
}

// Path sets the panel's URL path when it is not "/" + id.
func (p *PanelTester) Path(path string) *PanelTester {
	p.root = "/" + strings.Trim(path, "/")
	p.path = p.root

	return p
}

// Tenant returns a tester that acts in the tenant with route key key, in
// a panel with tenancy by route: its pages are under /{panel}/{key}. The
// receiver is unchanged, so one test can act in several tenants.
//
//	acme := tungstentest.Panel(t, client, "app").ActingAs(&ada).Tenant("acme")
func (p *PanelTester) Tenant(key string) *PanelTester {
	q := *p
	q.path = p.root + "/" + url.PathEscape(key)

	return &q
}

// Host returns a tester that sends every request to host, such as
// "acme.example.com" for a panel with tenancy by domain.
func (p *PanelTester) Host(host string) *PanelTester {
	q := *p
	q.host = host

	return &q
}

// ActingAs signs in u for every later request.
func (p *PanelTester) ActingAs[U auth.Authenticatable](u *U) *PanelTester {
	p.client = p.client.ActingAs(u)

	return p
}

// visit sends an Inertia visit, as the browser's router does. When the
// asset version differs, the server answers 409 with its version, and the
// visit is sent again with it.
func (p *PanelTester) visit(method, target string, body []byte, header http.Header) *webtest.Response {
	p.t.Helper()

	res := p.send(method, target, body, header)
	if res.Status == http.StatusConflict && res.Header.Get("X-Inertia-Version") != p.version {
		p.version = res.Header.Get("X-Inertia-Version")
		res = p.send(method, target, body, header)
	}

	return res
}

func (p *PanelTester) send(method, target string, body []byte, header http.Header) *webtest.Response {
	p.t.Helper()

	var request *http.Request
	if body != nil {
		request = httptest.NewRequest(method, target, strings.NewReader(string(body)))
		request.Header.Set("Content-Type", "application/json")
	} else {
		request = httptest.NewRequest(method, target, nil)
	}
	request.Header.Set("X-Inertia", "true")
	request.Header.Set("X-Requested-With", "XMLHttpRequest")
	request.Header.Set("Accept", "text/html, application/xhtml+xml")
	request.Header.Set("X-Inertia-Version", p.version)
	for key, values := range header {
		request.Header[key] = values
	}

	return p.do(request)
}

// do sends request to the tester's host, if it has one, and records it
// while AssertCannotReach runs a step.
func (p *PanelTester) do(request *http.Request) *webtest.Response {
	if p.host != "" {
		request.Host = p.host
	}
	if p.recorded != nil {
		var body []byte
		if request.Body != nil {
			body, _ = io.ReadAll(request.Body)
			request.Body = io.NopCloser(bytes.NewReader(body))
		}
		*p.recorded = append(*p.recorded, recorded{method: request.Method, target: request.URL.RequestURI(), body: body, header: request.Header.Clone()})
	}

	return p.client.Do(request)
}

// keyOf returns a record's primary key as text.
func keyOf(t testing.TB, rec any) string {
	t.Helper()

	v := reflect.ValueOf(rec)
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return fmt.Sprint(rec)
	}
	key, err := model.KeyField(v.Type())
	if err != nil {
		t.Fatalf("tungstentest: %s has no primary key: %v", v.Type(), err)
	}

	return fmt.Sprint(v.FieldByIndex(key.Index).Interface())
}

// excerpt shortens a response body for a failure message: an HTML error
// page is reduced to its title.
func excerpt(body string) string {
	if start := strings.Index(body, "<title>"); start >= 0 {
		if end := strings.Index(body[start:], "</title>"); end >= 0 {
			return body[start+len("<title>") : start+end]
		}
	}
	if len(body) > 500 {
		return body[:500] + "…"
	}

	return body
}

// Client returns the client the panel's requests use, signed in as the
// ActingAs user.
func (p *PanelTester) Client() *laraveltest.Client { return p.client }
