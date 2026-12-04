package tungstentest

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/wire"
)

// Rule is one rule of a query builder filter: constraint, operator and
// value as the rule editor sends them. Value is a string, or a []string
// for a multiselect; leave it nil for operators that take none.
func Rule(constraint, operator string, value any) wire.QueryNode {
	return wire.QueryNode{Constraint: constraint, Operator: operator, Value: value}
}

// Not turns a rule around, as the rule editor's "not" switch does.
func Not(rule wire.QueryNode) wire.QueryNode {
	rule.Not = true

	return rule
}

// All is a group of rules that must all match.
func All(rules ...wire.QueryNode) wire.QueryNode {
	return wire.QueryNode{Type: "and", Rules: rules}
}

// Any is a group of rules of which one must match.
func Any(rules ...wire.QueryNode) wire.QueryNode {
	return wire.QueryNode{Type: "or", Rules: rules}
}

// QueryBuilder applies the query builder filter name with the tree root,
// such as All(Rule("title", "contains", "go"), Any(...)), as applying the
// rule editor does.
func (l *ListTester) QueryBuilder(name string, root wire.QueryNode) *ListTester {
	l.p.t.Helper()

	encoded, err := json.Marshal(root)
	if err != nil {
		l.p.t.Fatalf("tungstentest: %v", err)
	}
	l.set("filters["+name+"]", string(encoded))

	return l.reload()
}

// TableProps returns the table's props, such as whether it is
// Reorderable for the user.
func (l *ListTester) TableProps() wire.TableProps {
	l.p.t.Helper()

	var props wire.TableProps
	DecodeProps(l.p.t, l.TableNode(), &props)

	return props
}

// GroupBy groups the rows by the group name, with "-" before it for
// descending groups, as the group selector does; "" goes back to the
// default and "none" turns a default group off.
func (l *ListTester) GroupBy(name string) *ListTester {
	l.p.t.Helper()

	l.set("group", name)

	return l.reload()
}

// AssertGroups fails the test unless the page's rows fall in groups with
// these titles, in this order.
func (l *ListTester) AssertGroups(titles ...string) *ListTester {
	l.p.t.Helper()

	var got []string
	for _, g := range l.Table().Groups {
		got = append(got, g.Title)
	}
	if !slices.Equal(got, titles) {
		l.p.t.Errorf("tungstentest: the groups are %q, want %q", got, titles)
	}

	return l
}

// AssertGroupCount fails the test unless the group titled title counts
// count records, on every page.
func (l *ListTester) AssertGroupCount(title string, count int) *ListTester {
	l.p.t.Helper()

	g, ok := l.group(title)
	if ok && g.Count != count {
		l.p.t.Errorf("tungstentest: the group %q counts %d records, want %d", title, g.Count, count)
	}

	return l
}

// AssertGroupSummary fails the test unless the group titled title shows
// the summary labelled label of column as text.
func (l *ListTester) AssertGroupSummary(title, column, label, text string) *ListTester {
	l.p.t.Helper()

	if g, ok := l.group(title); ok {
		assertSummary(l, "group "+title, g.Summaries, column, label, text)
	}

	return l
}

func (l *ListTester) group(title string) (wire.RowGroup, bool) {
	l.p.t.Helper()

	groups := l.Table().Groups
	i := slices.IndexFunc(groups, func(g wire.RowGroup) bool { return g.Title == title })
	if i < 0 {
		l.p.t.Errorf("tungstentest: no group is titled %q", title)
		return wire.RowGroup{}, false
	}

	return groups[i], true
}

// AssertSummary fails the test unless the summary labelled label of
// column, over every matching record, shows text, such as "1,234".
func (l *ListTester) AssertSummary(column, label, text string) *ListTester {
	l.p.t.Helper()

	s := l.Table().Summaries
	if s == nil {
		l.p.t.Errorf("tungstentest: the table has no summaries")
		return l
	}
	assertSummary(l, "all records", s.All, column, label, text)

	return l
}

// AssertPageSummary fails the test unless the summary labelled label of
// column, over the page's rows, shows text. A table that fits on one
// page has no page summaries.
func (l *ListTester) AssertPageSummary(column, label, text string) *ListTester {
	l.p.t.Helper()

	s := l.Table().Summaries
	if s == nil || s.Page == nil {
		l.p.t.Errorf("tungstentest: the table has no page summaries")
		return l
	}
	assertSummary(l, "the page", *s.Page, column, label, text)

	return l
}

func assertSummary(l *ListTester, of string, summaries map[string][]wire.SummaryValue, column, label, text string) {
	l.p.t.Helper()

	for _, v := range summaries[column] {
		if v.Label == label {
			if v.Text != text {
				l.p.t.Errorf("tungstentest: the %s of %s over %s is %q, want %q", label, column, of, v.Text, text)
			}
			return
		}
	}
	l.p.t.Errorf("tungstentest: %s has no %s summary of %s; it has %+v", of, label, column, summaries[column])
}

// StartReordering switches the table to reordering, as its Reorder button
// does.
func (l *ListTester) StartReordering() *ListTester {
	l.p.t.Helper()

	l.set("reorder", "1")

	return l.reload()
}

// Reorder posts recs, in their new order, to the panel's reorder endpoint,
// as dropping a dragged row does. When the order is saved (204), the table
// is reloaded; otherwise the response is kept for AssertStatus.
func (l *ListTester) Reorder(recs ...any) *ListTester {
	l.p.t.Helper()

	keys := make([]string, len(recs))
	for i, rec := range recs {
		keys[i] = keyOf(l.p.t, rec)
	}

	return l.ReorderKeys(keys...)
}

// ReorderKeys is Reorder with the records' keys, for tests of forged
// requests.
func (l *ListTester) ReorderKeys(keys ...string) *ListTester {
	l.p.t.Helper()

	query := url.Values{}
	for k, v := range l.query {
		if k != "reorder" && k != "page" {
			query[k] = v
		}
	}
	body, err := json.Marshal(wire.ReorderRequest{
		PageRef: wire.PageRef{Route: l.page.Route, PageKey: l.page.RecordKey, Signature: l.page.Signature},
		Table:   "main",
		Query:   query.Encode(),
		Keys:    keys,
	})
	if err != nil {
		l.p.t.Fatalf("tungstentest: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, l.p.path+"/-/reorder", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Requested-With", "XMLHttpRequest")
	res := l.p.do(request)
	if res.Status == http.StatusNoContent {
		l.reload()
	} else {
		l.res = res
	}

	return l
}

// GlobalSearchTester is the global search's answer for one term.
type GlobalSearchTester struct {
	p       *PanelTester
	term    string
	res     *webtest.Response
	results wire.SearchResults
}

// GlobalSearch asks the panel's global search for term, as typing in its
// box does, and fails the test unless it answers.
func (p *PanelTester) GlobalSearch(term string) *GlobalSearchTester {
	p.t.Helper()

	target := p.path + "/-/search?" + url.Values{"q": {term}}.Encode()
	res := p.Fetch(http.MethodGet, target)
	g := &GlobalSearchTester{p: p, term: term, res: res}
	if res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: GET %s answered %d, want 200:\n%s", target, res.Status, excerpt(res.Body))
	}
	if err := json.Unmarshal([]byte(res.Body), &g.results); err != nil {
		p.t.Fatalf("tungstentest: the global search answered %v", err)
	}

	return g
}

// Results returns the answer's groups.
func (g *GlobalSearchTester) Results() wire.SearchResults { return g.results }

// AssertSees fails the test unless a result is titled each of titles.
func (g *GlobalSearchTester) AssertSees(titles ...string) *GlobalSearchTester {
	g.p.t.Helper()

	for _, title := range titles {
		if _, ok := g.find(title); !ok {
			g.p.t.Errorf("tungstentest: searching %q found no %q; it found %v", g.term, title, g.titles())
		}
	}

	return g
}

// AssertDoesNotSee fails the test if a result is titled one of titles.
func (g *GlobalSearchTester) AssertDoesNotSee(titles ...string) *GlobalSearchTester {
	g.p.t.Helper()

	for _, title := range titles {
		if _, ok := g.find(title); ok {
			g.p.t.Errorf("tungstentest: searching %q found %q", g.term, title)
		}
	}

	return g
}

// AssertGroups fails the test unless the results come from the resources
// with these slugs, in this order.
func (g *GlobalSearchTester) AssertGroups(slugs ...string) *GlobalSearchTester {
	g.p.t.Helper()

	var got []string
	for _, group := range g.results.Groups {
		got = append(got, group.Resource)
	}
	if !slices.Equal(got, slugs) {
		g.p.t.Errorf("tungstentest: searching %q found results of %q, want %q", g.term, got, slugs)
	}

	return g
}

// AssertResultURL fails the test unless the result titled title links to
// a URL ending in suffix, such as "/posts/3/edit".
func (g *GlobalSearchTester) AssertResultURL(title, suffix string) *GlobalSearchTester {
	g.p.t.Helper()

	r, ok := g.find(title)
	if !ok {
		g.p.t.Errorf("tungstentest: searching %q found no %q", g.term, title)
	} else if !strings.HasSuffix(r.URL, suffix) {
		g.p.t.Errorf("tungstentest: the result %q links to %s, want …%s", title, r.URL, suffix)
	}

	return g
}

func (g *GlobalSearchTester) find(title string) (wire.SearchResult, bool) {
	for _, group := range g.results.Groups {
		for _, r := range group.Results {
			if r.Title == title {
				return r, true
			}
		}
	}

	return wire.SearchResult{}, false
}

func (g *GlobalSearchTester) titles() []string {
	var out []string
	for _, group := range g.results.Groups {
		for _, r := range group.Results {
			out = append(out, r.Title)
		}
	}

	return out
}
