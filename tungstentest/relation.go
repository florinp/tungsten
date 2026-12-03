package tungstentest

import (
	"net/http"
	"net/url"
	"slices"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/wire"
)

// RelationTester is a relation manager on a record's edit page: the table
// of the records of one of its relationships, in a tab under the form.
type RelationTester struct {
	f     *FormTester
	name  string
	query url.Values
	res   *webtest.Response
	sel   *wire.Selection
}

// Relation opens the relation manager named name, as clicking its tab
// does: the table's deferred rows are loaded. The test fails unless the
// page shows it.
func (f *FormTester) Relation(name string) *RelationTester {
	f.p.t.Helper()

	if _, ok := f.relationTab(name); !ok {
		f.p.t.Fatalf("tungstentest: the page shows no relation manager %q", name)
	}
	r := &RelationTester{f: f, name: name, query: url.Values{}}
	r.load()

	return r
}

// AssertRelationHidden fails the test if the page shows the relation
// manager named name.
func (f *FormTester) AssertRelationHidden(name string) *FormTester {
	f.p.t.Helper()

	if _, ok := f.relationTab(name); ok {
		f.p.t.Errorf("tungstentest: the page shows the relation manager %q", name)
	}

	return f
}

func (f *FormTester) relationTab(name string) (wire.RelationTab, bool) {
	for _, tab := range f.page.Relations {
		if tab.Name == name {
			return tab, true
		}
	}

	return wire.RelationTab{}, false
}

// url is the edit page's URL with the table's prefixed parameters.
func (r *RelationTester) url() string {
	values := url.Values{}
	for key, v := range r.query {
		values[r.name+"_"+key] = v
	}
	if len(values) == 0 {
		return r.f.target
	}

	return r.f.target + "?" + values.Encode()
}

func (r *RelationTester) load() {
	r.f.p.t.Helper()

	target := r.url()
	r.res = r.f.p.visit(http.MethodGet, target, nil, http.Header{
		"X-Inertia-Partial-Component": {"tungsten/Page"},
		"X-Inertia-Partial-Data":      {"data.tables." + r.name},
	})
	if r.res.Status != http.StatusOK {
		r.f.p.t.Fatalf("tungstentest: GET %s answered %d, want 200:\n%s", target, r.res.Status, excerpt(r.res.Body))
	}
}

// Response returns the last response.
func (r *RelationTester) Response() *webtest.Response { return r.res }

// Table returns the table's rows.
func (r *RelationTester) Table() wire.TableData {
	r.f.p.t.Helper()

	return r.res.Prop[wire.TableData]("data.tables." + r.name)
}

// Search searches the table, as typing in its search box does.
func (r *RelationTester) Search(term string) *RelationTester {
	r.f.p.t.Helper()

	return r.set("search", term)
}

// SortBy sorts the table by a column, with "-" for descending.
func (r *RelationTester) SortBy(sort string) *RelationTester {
	r.f.p.t.Helper()

	return r.set("sort", sort)
}

func (r *RelationTester) set(key, value string) *RelationTester {
	r.f.p.t.Helper()

	if value == "" {
		r.query.Del(key)
	} else {
		r.query.Set(key, value)
	}
	r.query.Del("page")
	r.load()

	return r
}

func (r *RelationTester) keys() []string {
	r.f.p.t.Helper()

	var keys []string
	for _, row := range r.Table().Rows {
		keys = append(keys, row.Key)
	}

	return keys
}

// AssertCanSeeRecords fails the test unless every record is in the table.
func (r *RelationTester) AssertCanSeeRecords(recs ...any) *RelationTester {
	r.f.p.t.Helper()

	keys := r.keys()
	for _, rec := range recs {
		if key := keyOf(r.f.p.t, rec); !slices.Contains(keys, key) {
			r.f.p.t.Errorf("tungstentest: record %s is not in the %s table; it shows %v", key, r.name, keys)
		}
	}

	return r
}

// AssertCanNotSeeRecords fails the test if any record is in the table.
func (r *RelationTester) AssertCanNotSeeRecords(recs ...any) *RelationTester {
	r.f.p.t.Helper()

	keys := r.keys()
	for _, rec := range recs {
		if key := keyOf(r.f.p.t, rec); slices.Contains(keys, key) {
			r.f.p.t.Errorf("tungstentest: record %s is in the %s table", key, r.name)
		}
	}

	return r
}

// AssertRecordOrder fails the test unless the table shows exactly recs, in
// order.
func (r *RelationTester) AssertRecordOrder(recs ...any) *RelationTester {
	r.f.p.t.Helper()

	want := make([]string, len(recs))
	for i, rec := range recs {
		want[i] = keyOf(r.f.p.t, rec)
	}
	if got := r.keys(); !slices.Equal(got, want) {
		r.f.p.t.Errorf("tungstentest: the %s table shows %v, want %v", r.name, got, want)
	}

	return r
}

// MountAction opens the relation manager's action named name: the record
// action on rec when rec is given, else the table's header or bulk action.
func (r *RelationTester) MountAction(name string, rec ...any) *ActionTester {
	r.f.p.t.Helper()

	return mountOn(r, name, rec)
}

// AssertActionHidden fails the test if the user can see the action.
func (r *RelationTester) AssertActionHidden(name string, rec ...any) *RelationTester {
	r.f.p.t.Helper()

	assertHidden(r, name, rec)

	return r
}

// AssertActionVisible fails the test unless the user can see the action.
func (r *RelationTester) AssertActionVisible(name string, rec ...any) *RelationTester {
	r.f.p.t.Helper()

	if _, _, ok := findOn(r, name, rec); !ok {
		r.f.p.t.Errorf("tungstentest: the %s table shows no action %q", r.name, name)
	}

	return r
}

// CallRecordAction runs the record action name on rec, as confirming it
// does.
func (r *RelationTester) CallRecordAction(name string, rec any) *RelationTester {
	r.f.p.t.Helper()

	r.MountAction(name, rec).CallAction()

	return r
}

// Select selects records for a bulk action.
func (r *RelationTester) Select(recs ...any) *RelationTester {
	r.f.p.t.Helper()

	r.sel = &wire.Selection{}
	for _, rec := range recs {
		r.sel.Keys = append(r.sel.Keys, keyOf(r.f.p.t, rec))
	}

	return r
}

// CallBulkAction runs the bulk action name on the selection.
func (r *RelationTester) CallBulkAction(name string) *RelationTester {
	r.f.p.t.Helper()

	r.MountAction(name).CallAction()
	r.sel = nil

	return r
}

// Reload loads the table's rows again.
func (r *RelationTester) Reload() *RelationTester {
	r.f.p.t.Helper()

	r.load()

	return r
}

func (r *RelationTester) tester() *PanelTester { return r.f.p }

// wirePage is the edit page with the relation manager's table as its body,
// so its actions are found and their calls signed by the edit page.
func (r *RelationTester) wirePage() wire.Page {
	page := r.f.page
	tab, _ := r.f.relationTab(r.name)
	page.Actions = nil
	page.Body = []wire.Node{tab.Table}

	return page
}

func (r *RelationTester) referer() string { return r.url() }

func (r *RelationTester) rows() []wire.Row { return r.Table().Rows }

func (r *RelationTester) selection() *wire.Selection { return r.sel }

func (r *RelationTester) ran(res *webtest.Response) { r.res = res }

func (r *RelationTester) tableID() string { return r.name }
