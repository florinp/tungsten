package tungstentest

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"

	"go.laravel.com/webtest"
)

// AssertCannotReach checks that a tenant can't reach another tenant's
// records (ADR-010). It runs step against owner, the tester of the tenant
// that owns the records, where step must succeed by its own assertions.
// Then it sends every request step made to p's tenant instead, by the
// same user with the same bodies, signatures and keys, and asserts that
// each answers 404 Not Found.
//
// Begin step on a page of one of owner's records, such as its edit or
// view page, so every request it makes names a record: a list page of
// owner's tenant would answer 200 in p's tenant too.
//
//	acme := app.Tenant("acme")
//	acme.AssertCannotReach(app.Tenant("globex"), func(globex *tungstentest.PanelTester) {
//		globex.Edit("projects", globexProject).MountAction("archive").CallAction()
//	})
func (p *PanelTester) AssertCannotReach(owner *PanelTester, step func(owner *PanelTester)) {
	p.t.Helper()

	var sent []recorded
	rec := *owner
	rec.recorded = &sent
	step(&rec)
	if len(sent) == 0 {
		p.t.Fatalf("tungstentest: the step sent no request")
	}

	for _, r := range sent {
		target := r.target
		if owner.path != p.path {
			rest, ok := strings.CutPrefix(target, owner.path)
			if !ok {
				p.t.Fatalf("tungstentest: %s %s is not under %s", r.method, target, owner.path)
			}
			target = p.path + rest
		}
		send := func(version string) *webtest.Response {
			request := httptest.NewRequest(r.method, target, bytes.NewReader(r.body))
			request.Header = r.header.Clone()
			if ref, ok := strings.CutPrefix(request.Header.Get("Referer"), owner.path); ok {
				request.Header.Set("Referer", p.path+ref)
			}
			if version != "" {
				request.Header.Set("X-Inertia-Version", version)
			}
			if p.host != "" {
				request.Host = p.host
			}
			return p.client.Do(request)
		}
		res := send("")
		// A visit sent with a stale asset version is answered 409 with
		// the current one, as visit does.
		if v := res.Header.Get("X-Inertia-Version"); res.Status == http.StatusConflict && v != "" && v != r.header.Get("X-Inertia-Version") {
			res = send(v)
		}
		if res.Status != http.StatusNotFound {
			p.t.Errorf("tungstentest: %s %s answered %d in the other tenant, want 404:\n%s", r.method, target, res.Status, excerpt(res.Body))
		}
	}
}

// TenantRegistration visits the page that registers a new tenant, in a
// panel with tenancy.
func (p *PanelTester) TenantRegistration() *FormTester {
	p.t.Helper()

	return p.form(p.root + "/new")
}

// TenantProfile visits the profile page of the tester's tenant.
func (p *PanelTester) TenantProfile() *FormTester {
	p.t.Helper()

	return p.form(p.path + "/tenant-profile")
}
