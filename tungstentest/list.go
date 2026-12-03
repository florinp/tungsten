package tungstentest

import (
	"encoding/json/v2"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/wire"
)

// ListTester is a resource's list page.
type ListTester struct {
	p     *PanelTester
	slug  string
	query url.Values
	res   *webtest.Response
	page  wire.Page
}

// List visits the list page of the resource with slug, and fails the test
// unless it renders.
func (p *PanelTester) List(slug string) *ListTester {
	p.t.Helper()

	l := &ListTester{p: p, slug: slug, query: url.Values{}}
	l.load(false)

	return l
}

// Response returns the last response.
func (l *ListTester) Response() *webtest.Response { return l.res }

// SortBy sorts the table by a column, with "-" before the name for
// descending, the way a click on a column header does: a partial reload of
// the table's data with the sort in the URL.
func (l *ListTester) SortBy(sort string) *ListTester {
	l.p.t.Helper()

	l.query.Set("sort", sort)
	l.query.Del("page")
	l.load(true)

	return l
}

// Page goes to page n of the table.
func (l *ListTester) Page(n int) *ListTester {
	l.p.t.Helper()

	l.query.Set("page", strconv.Itoa(n))
	l.load(true)

	return l
}

// PerPage sets the table's page size.
func (l *ListTester) PerPage(n int) *ListTester {
	l.p.t.Helper()

	l.query.Set("per_page", strconv.Itoa(n))
	l.query.Del("page")
	l.load(true)

	return l
}

func (l *ListTester) url() string {
	target := l.p.path + "/" + l.slug
	if len(l.query) > 0 {
		target += "?" + l.query.Encode()
	}

	return target
}

func (l *ListTester) load(partial bool) {
	l.p.t.Helper()

	var header http.Header
	if partial {
		header = http.Header{
			"X-Inertia-Partial-Component": {"tungsten/Page"},
			"X-Inertia-Partial-Data":      {"data.tables.main"},
		}
	}
	l.res = l.p.visit(http.MethodGet, l.url(), nil, header)
	if l.res.Status != http.StatusOK {
		l.p.t.Fatalf("tungstentest: GET %s answered %d, want 200:\n%s", l.url(), l.res.Status, excerpt(l.res.Body))
	}
	l.res.AssertInertia("tungsten/Page")
	if !partial {
		l.page = l.res.Prop[wire.Page]("page")
	}
}

// Table returns the table's data prop.
func (l *ListTester) Table() wire.TableData {
	l.p.t.Helper()

	return l.res.Prop[wire.TableData]("data.tables.main")
}

func (l *ListTester) rowKeys() []string {
	l.p.t.Helper()

	var keys []string
	for _, row := range l.Table().Rows {
		keys = append(keys, row.Key)
	}

	return keys
}

// AssertCanSeeRecords fails the test unless every record is in the table's
// current page.
func (l *ListTester) AssertCanSeeRecords(recs ...any) *ListTester {
	l.p.t.Helper()

	keys := l.rowKeys()
	for _, rec := range recs {
		if key := keyOf(l.p.t, rec); !slices.Contains(keys, key) {
			l.p.t.Errorf("tungstentest: record %s is not in the table; its rows are %v", key, keys)
		}
	}

	return l
}

// AssertCanNotSeeRecords fails the test if any record is in the table's
// current page.
func (l *ListTester) AssertCanNotSeeRecords(recs ...any) *ListTester {
	l.p.t.Helper()

	keys := l.rowKeys()
	for _, rec := range recs {
		if key := keyOf(l.p.t, rec); slices.Contains(keys, key) {
			l.p.t.Errorf("tungstentest: record %s is in the table, but should not be", key)
		}
	}

	return l
}

// AssertRecordOrder fails the test unless the table's rows start with recs,
// in order.
func (l *ListTester) AssertRecordOrder(recs ...any) *ListTester {
	l.p.t.Helper()

	want := make([]string, len(recs))
	for i, rec := range recs {
		want[i] = keyOf(l.p.t, rec)
	}
	got := l.rowKeys()
	if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
		l.p.t.Errorf("tungstentest: the table's rows are %v, want them to start with %v", got, want)
	}

	return l
}

// AssertCount fails the test unless the table holds total records over all
// its pages.
func (l *ListTester) AssertCount(total int) *ListTester {
	l.p.t.Helper()

	if got := l.Table().Meta.Total; got != total {
		l.p.t.Errorf("tungstentest: the table holds %d records, want %d", got, total)
	}

	return l
}

// AssertCell fails the test unless the record's cell in column shows text.
func (l *ListTester) AssertCell(rec any, column, text string) *ListTester {
	l.p.t.Helper()

	key := keyOf(l.p.t, rec)
	for _, row := range l.Table().Rows {
		if row.Key == key {
			if got := row.Cells[column].Text; got != text {
				l.p.t.Errorf("tungstentest: record %s shows %q in column %q, want %q", key, got, column, text)
			}
			return l
		}
	}
	l.p.t.Errorf("tungstentest: record %s is not in the table", key)

	return l
}

// CallRecordAction runs the record action name on rec through the panel's
// action endpoint, as confirming its dialog does, and follows the redirect.
func (l *ListTester) CallRecordAction(name string, rec any) *ListTester {
	l.p.t.Helper()

	run := wire.ActionRun{
		Route:     l.page.Route,
		PageKey:   l.page.RecordKey,
		Signature: l.page.Signature,
		Action:    "table.main.record." + name,
		RecordKey: keyOf(l.p.t, rec),
		Data:      map[string]any{},
	}

	return l.RunAction(run)
}

// RunAction posts run to the panel's action endpoint as it is, for tests of
// forged or tampered requests, and keeps the response.
func (l *ListTester) RunAction(run wire.ActionRun) *ListTester {
	l.p.t.Helper()

	body, err := json.Marshal(run)
	if err != nil {
		l.p.t.Fatalf("tungstentest: %v", err)
	}
	l.res = l.p.visit(http.MethodPost, l.p.path+"/-/actions/run", body, http.Header{
		"Referer":                     {l.url()},
		"X-Inertia-Partial-Component": {"tungsten/Page"},
		"X-Inertia-Partial-Data":      {"data.tables.main"},
	})

	return l
}

// PageProps returns the list page's structure.
func (l *ListTester) PageProps() wire.Page { return l.page }

// AssertNotified fails the test unless the last response flashed a
// notification titled title.
func (l *ListTester) AssertNotified(title string) *ListTester {
	l.p.t.Helper()

	assertNotified(l.p.t, l.res, title)

	return l
}

// AssertStatus fails the test unless the last response has status.
func (l *ListTester) AssertStatus(status int) *ListTester {
	l.p.t.Helper()

	l.res.AssertStatus(status)

	return l
}
