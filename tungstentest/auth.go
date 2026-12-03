package tungstentest

import (
	"encoding/json/v2"
	"maps"
	"net/http"
	"net/url"
	"slices"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/wire"
)

// LoginPage visits the panel's login page, as a guest.
func (p *PanelTester) LoginPage() *FormTester {
	p.t.Helper()

	return p.form(p.path + "/login")
}

// Login signs in through the panel's login page with the identifier, such
// as an email address, and password, and follows the redirect. The client
// stays signed in for later requests.
//
//	admin.Login("ada@example.com", "password").AssertHasNoErrors().AssertRedirectedTo("/admin")
func (p *PanelTester) Login(identifier, password string) *FormTester {
	p.t.Helper()

	f := p.LoginPage()
	field := "email"
	for _, n := range f.page.Body {
		if n.Type == "form" && len(n.Children) > 0 {
			field = n.Children[0].Path
		}
	}

	return f.Fill(State{field: identifier, "password": password}).Submit()
}

// Logout signs out through the panel's logout route, and follows the
// redirect to the login page.
func (p *PanelTester) Logout() *webtest.Response {
	p.t.Helper()

	return p.visit(http.MethodPost, p.path+"/logout", []byte("{}"), nil)
}

// PasswordRequest visits the "Forgot your password?" page.
func (p *PanelTester) PasswordRequest() *FormTester {
	p.t.Helper()

	return p.form(p.path + "/password/forgot")
}

// PasswordReset visits the page that a reset link with token and email
// opens.
func (p *PanelTester) PasswordReset(token, email string) *FormTester {
	p.t.Helper()

	return p.form(p.path + "/password/reset/" + url.PathEscape(token) + "?email=" + url.QueryEscape(email))
}

// PasswordResetLink visits a reset link from an email, which may point
// to the app's "password.reset" route or to the panel's reset page.
func (p *PanelTester) PasswordResetLink(link string) *FormTester {
	p.t.Helper()

	u, err := url.Parse(link)
	if err != nil {
		p.t.Fatalf("tungstentest: %q is not a link: %v", link, err)
	}

	return p.form(u.RequestURI())
}

// Profile visits the panel's profile page.
func (p *PanelTester) Profile() *FormTester {
	p.t.Helper()

	return p.form(p.path + "/profile")
}

// WithLocale sends Accept-Language: locale with every later request, as a
// browser set to that language does.
func (p *PanelTester) WithLocale(locale string) *PanelTester {
	p.client = p.client.WithHeader("Accept-Language", locale)

	return p
}

// SwitchLocale picks locale with the shell's language switcher.
func (p *PanelTester) SwitchLocale(locale string) *PanelTester {
	p.t.Helper()

	body, _ := json.Marshal(map[string]string{"locale": locale})
	res := p.visit(http.MethodPost, p.path+"/-/locale", body, http.Header{"Referer": {p.path}})
	if res.Status >= 400 {
		p.t.Fatalf("tungstentest: switching to %s answered %d:\n%s", locale, res.Status, excerpt(res.Body))
	}

	return p
}

// Visit visits a panel page by its path under the panel, such as "/" for
// the dashboard, and returns the response.
func (p *PanelTester) Visit(path string) *webtest.Response {
	p.t.Helper()

	return p.visit(http.MethodGet, p.path+path, nil, nil)
}

// Shared returns the shell props of the dashboard: the panel, navigation,
// user, locale, theme and messages.
func (p *PanelTester) Shared() wire.Shared {
	p.t.Helper()

	res := p.Visit("")
	if res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: GET %s answered %d:\n%s", p.path, res.Status, excerpt(res.Body))
	}

	return res.Prop[wire.Shared]("tungsten")
}

// Badges loads the navigation badges of the dashboard, as the browser
// does after the page shows, by item ID.
func (p *PanelTester) Badges() map[string]wire.Badge {
	p.t.Helper()

	res := p.visit(http.MethodGet, p.path, nil, http.Header{
		"X-Inertia-Partial-Component": {"tungsten/Page"},
		"X-Inertia-Partial-Data":      {"tungsten.badges"},
	})
	if res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: loading the badges answered %d:\n%s", res.Status, excerpt(res.Body))
	}

	return res.Prop[map[string]wire.Badge]("tungsten.badges")
}

// navigation returns the labels of the navigation's items, by group.
func navigation(s wire.Shared) map[string][]string {
	out := map[string][]string{}
	for _, g := range s.Navigation {
		for _, it := range g.Items {
			out[g.Label] = append(out[g.Label], it.Label)
		}
	}

	return out
}

// AssertNavigationHas fails the test unless the navigation has an item
// labelled with each of labels.
func (p *PanelTester) AssertNavigationHas(labels ...string) *PanelTester {
	p.t.Helper()

	nav := navigation(p.Shared())
	for _, label := range labels {
		if !slices.ContainsFunc(slices.Collect(maps.Values(nav)), func(items []string) bool { return slices.Contains(items, label) }) {
			p.t.Errorf("tungstentest: the navigation has no item %q; it has %v", label, nav)
		}
	}

	return p
}

// AssertNavigationMissing fails the test if the navigation has an item
// labelled with any of labels.
func (p *PanelTester) AssertNavigationMissing(labels ...string) *PanelTester {
	p.t.Helper()

	nav := navigation(p.Shared())
	for _, items := range nav {
		for _, label := range labels {
			if slices.Contains(items, label) {
				p.t.Errorf("tungstentest: the navigation has the item %q", label)
			}
		}
	}

	return p
}

// AssertNavigationGroup fails the test unless the group labelled group
// lists exactly items, in order.
func (p *PanelTester) AssertNavigationGroup(group string, items ...string) *PanelTester {
	p.t.Helper()

	nav := navigation(p.Shared())
	if got := nav[group]; !slices.Equal(got, items) {
		p.t.Errorf("tungstentest: the group %q lists %q, want %q", group, got, items)
	}

	return p
}
