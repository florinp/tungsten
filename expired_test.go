package tungsten_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/florinp/tungsten/internal/testapp"
)

// A cross-site request carries no CSRF token, as a form left open past the
// session's end does on plain HTTP: go.laravel.com v0.3.0 answers it with
// 403 middleware.ErrCSRFTokenMismatch.
func TestAFormPostedWithAStaleTokenGoesBackSayingThePageExpired(t *testing.T) {
	client := newClient(t)
	admin := client.Create(testapp.Users, testapp.Admin)
	user := client.ActingAs(&admin)
	user.Get("/admin/posts/create").AssertOK()

	stale := user.WithoutRedirects().
		WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("X-Inertia", "true").
		From("/admin/posts/create")
	res := stale.Post("/admin/posts", url.Values{"title": {"Hello"}})
	if res.Status != http.StatusSeeOther || res.Header.Get("Location") != "/admin/posts/create" {
		t.Fatalf("a stale Inertia visit answered %d to %q, want 303 to /admin/posts/create:\n%s", res.Status, res.Header.Get("Location"), res.Body)
	}
	if page := user.Get("/admin/posts/create"); !strings.Contains(page.Body, "The page expired. Try again.") {
		t.Errorf("the page after the redirect doesn't say it expired:\n%s", page.Body)
	}

	// A JSON request keeps the framework's answer, which the browser can
	// tell from other 403s by its header.
	res = user.WithHeader("Sec-Fetch-Site", "cross-site").PostJSON("/admin/-/actions/mount", map[string]any{})
	if res.Status != http.StatusForbidden || res.Header.Get("X-Csrf-Error") != "token-mismatch" {
		t.Errorf("a stale JSON request answered %d with X-CSRF-Error %q, want 403 and token-mismatch", res.Status, res.Header.Get("X-Csrf-Error"))
	}
}
