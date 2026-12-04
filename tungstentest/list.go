package tungstentest

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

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
	sel   *wire.Selection
	// partial is set while res is a partial reload of the table.
	partial bool
}

// List visits the list page of the resource with slug, and fails the test
// unless it renders.
func (p *PanelTester) List(slug string) *ListTester {
	p.t.Helper()

	return p.ListAt(slug, "")
}

// ListAt visits the list page of the resource with slug at a query string,
// such as "tab=drafts&sort=-title", as opening a shared link does.
func (p *PanelTester) ListAt(slug, query string) *ListTester {
	p.t.Helper()

	values, err := url.ParseQuery(query)
	if err != nil {
		p.t.Fatalf("tungstentest: %v", err)
	}
	l := &ListTester{p: p, slug: slug, query: values}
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

// Search searches the table for term, as typing in its search box does.
func (l *ListTester) Search(term string) *ListTester {
	l.p.t.Helper()

	l.set("search", term)

	return l.reload()
}

// SearchColumn searches column for term, as typing in the column's own
// search box does.
func (l *ListTester) SearchColumn(column, term string) *ListTester {
	l.p.t.Helper()

	l.set("search_cols["+column+"]", term)

	return l.reload()
}

// Filter sets the filter name's state and applies it. value is a string
// for a select filter, a []string for a multiple one, a bool for a ternary
// filter, a State for a date range or form filter, or nil to clear it.
func (l *ListTester) Filter(name string, value any) *ListTester {
	l.p.t.Helper()

	prefix := "filters[" + name + "]"
	for key := range l.query {
		if key == prefix || strings.HasPrefix(key, prefix+"[") {
			l.query.Del(key)
		}
	}
	switch v := value.(type) {
	case nil:
	case bool:
		l.query.Set(prefix, map[bool]string{true: "1", false: "0"}[v])
	case []string:
		for _, item := range v {
			l.query.Add(prefix+"[]", item)
		}
	case State:
		for key, item := range v {
			l.query.Set(prefix+"["+key+"]", fmt.Sprint(item))
		}
	default:
		l.query.Set(prefix, fmt.Sprint(v))
	}

	return l.reload()
}

// ResetFilters clears every filter.
func (l *ListTester) ResetFilters() *ListTester {
	l.p.t.Helper()

	for key := range l.query {
		if strings.HasPrefix(key, "filters[") {
			l.query.Del(key)
		}
	}

	return l.reload()
}

// Tab opens the table's tab with id.
func (l *ListTester) Tab(id string) *ListTester {
	l.p.t.Helper()

	l.set("tab", id)

	return l.reload()
}

// HideColumn hides a toggleable column, as its column menu does.
func (l *ListTester) HideColumn(name string) *ListTester {
	l.p.t.Helper()

	return l.toggleColumn(name, false)
}

// ShowColumn shows a toggleable column, as its column menu does.
func (l *ListTester) ShowColumn(name string) *ListTester {
	l.p.t.Helper()

	return l.toggleColumn(name, true)
}

func (l *ListTester) toggleColumn(name string, shown bool) *ListTester {
	l.p.t.Helper()

	column, ok := l.column(name)
	if !ok {
		l.p.t.Fatalf("tungstentest: the table has no column %q", name)
	}
	var changes []string
	for change := range strings.SplitSeq(l.query.Get("cols"), ",") {
		if change != "" && strings.TrimPrefix(change, "-") != name {
			changes = append(changes, change)
		}
	}
	switch {
	case shown && column.HiddenByDefault:
		changes = append(changes, name)
	case !shown && !column.HiddenByDefault:
		changes = append(changes, "-"+name)
	}
	l.query.Set("cols", strings.Join(changes, ","))
	if len(changes) == 0 {
		l.query.Del("cols")
	}

	return l.reload()
}

// set sets a query parameter, or removes it when value is empty, and goes
// back to the first page.
func (l *ListTester) set(key, value string) {
	if value == "" {
		l.query.Del(key)
	} else {
		l.query.Set(key, value)
	}
	l.query.Del("page")
}

// reload reloads the table's data, as the browser does after a change, and
// clears an "all matching" selection, which belonged to the old query.
func (l *ListTester) reload() *ListTester {
	l.p.t.Helper()

	if l.sel != nil && l.sel.All {
		l.sel = nil
	}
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

// reloadURL is the URL the browser reloads the table at. A table that
// keeps its state in the session would restore it for a URL with no table
// parameters, so the browser asks for the default state with page=1.
func (l *ListTester) reloadURL() string {
	if len(l.query) == 0 && l.persists() {
		return l.p.path + "/" + l.slug + "?page=1"
	}

	return l.url()
}

func (l *ListTester) persists() bool {
	for _, node := range l.page.Body {
		if node.Type == "table" {
			props, _ := node.Props.(map[string]any)
			persist, _ := props["persist"].(bool)
			return persist
		}
	}

	return false
}

func (l *ListTester) load(partial bool) {
	l.p.t.Helper()

	var header http.Header
	target := l.url()
	if partial {
		// The browser reloads the props the table names with its rows,
		// such as the header widgets it is exposed to.
		header = http.Header{
			"X-Inertia-Partial-Component": {"tungsten/Page"},
			"X-Inertia-Partial-Data":      {strings.Join(append([]string{"data.tables.main"}, l.reloads()...), ",")},
		}
		target = l.reloadURL()
	}
	l.res = l.p.visit(http.MethodGet, target, nil, header)
	if l.res.Status != http.StatusOK {
		l.p.t.Fatalf("tungstentest: GET %s answered %d, want 200:\n%s", target, l.res.Status, excerpt(l.res.Body))
	}
	l.res.AssertInertia("tungsten/Page")
	l.partial = partial
	if !partial {
		l.page = l.res.Prop[wire.Page]("page")
	}
}

// reloads returns the props the table reloads with its rows.
func (l *ListTester) reloads() []string {
	for _, node := range l.page.Body {
		if node.Type == "table" {
			var props wire.TableProps
			DecodeProps(l.p.t, node, &props)
			return props.Reloads
		}
	}

	return nil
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

// TableNode returns the table's node from the page structure.
func (l *ListTester) TableNode() wire.Node {
	l.p.t.Helper()

	for _, node := range l.page.Body {
		if node.Type == "table" {
			return node
		}
	}
	l.p.t.Fatalf("tungstentest: the page has no table")

	return wire.Node{}
}

// column returns the shared props of the column named name.
func (l *ListTester) column(name string) (wire.ColumnProps, bool) {
	for _, node := range l.TableNode().Children {
		if props, ok := columnProps(node.Props); ok && props.Name == name {
			return props, true
		}
	}

	return wire.ColumnProps{}, false
}

func columnProps(props any) (wire.ColumnProps, bool) {
	switch p := props.(type) {
	case wire.TextColumnProps:
		return p.ColumnProps, true
	case wire.IconColumnProps:
		return p.ColumnProps, true
	case wire.ImageColumnProps:
		return p.ColumnProps, true
	case wire.ColorColumnProps:
		return p.ColumnProps, true
	}
	// Props decoded from JSON are maps.
	encoded, err := json.Marshal(props)
	if err != nil {
		return wire.ColumnProps{}, false
	}
	var out wire.ColumnProps
	err = json.Unmarshal(encoded, &out)

	return out, err == nil && out.Name != ""
}

// AssertColumnVisible fails the test unless the table shows the column
// named name.
func (l *ListTester) AssertColumnVisible(name string) *ListTester {
	l.p.t.Helper()

	if _, ok := l.column(name); !ok {
		l.p.t.Errorf("tungstentest: the table has no column %q", name)
		return l
	}
	if slices.Contains(l.Table().State.Hidden, name) {
		l.p.t.Errorf("tungstentest: the column %q is hidden", name)
	}

	return l
}

// AssertColumnHidden fails the test unless the table has the column named
// name and hides it.
func (l *ListTester) AssertColumnHidden(name string) *ListTester {
	l.p.t.Helper()

	if _, ok := l.column(name); !ok {
		l.p.t.Errorf("tungstentest: the table has no column %q", name)
		return l
	}
	if !slices.Contains(l.Table().State.Hidden, name) {
		l.p.t.Errorf("tungstentest: the column %q is shown, but should be hidden", name)
	}

	return l
}

// AssertFilterIndicators fails the test unless the active filters'
// indicators have exactly labels, in order.
func (l *ListTester) AssertFilterIndicators(labels ...string) *ListTester {
	l.p.t.Helper()

	got := []string{}
	for _, indicator := range l.Table().State.Indicators {
		got = append(got, indicator.Label)
	}
	if !slices.Equal(got, labels) {
		l.p.t.Errorf("tungstentest: the filter indicators are %q, want %q", got, labels)
	}

	return l
}

// AssertTabCount fails the test unless the tab with id shows count in its
// badge. Tab counts are deferred, so this loads them as the browser does
// after the page renders.
func (l *ListTester) AssertTabCount(id string, count int) *ListTester {
	l.p.t.Helper()

	res := l.p.visit(http.MethodGet, l.reloadURL(), nil, http.Header{
		"X-Inertia-Partial-Component": {"tungsten/Page"},
		"X-Inertia-Partial-Data":      {"data.tabs.main"},
	})
	res.AssertOK()
	counts := res.Prop[map[string]int]("data.tabs.main")
	if got, ok := counts[id]; !ok || got != count {
		l.p.t.Errorf("tungstentest: the tab %q counts %d records (shown: %t), want %d", id, got, ok, count)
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

// AssertCellHTML fails the test unless the record's cell in column shows
// html: the sanitized HTML of a column with Markdown or HTML.
func (l *ListTester) AssertCellHTML(rec any, column, html string) *ListTester {
	l.p.t.Helper()

	key := keyOf(l.p.t, rec)
	for _, row := range l.Table().Rows {
		if row.Key == key {
			if got := row.Cells[column].HTML; got != html {
				l.p.t.Errorf("tungstentest: record %s shows the HTML\n%s\nin column %q, want\n%s", key, got, column, html)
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

	return l.RunAction(l.run("table.main.record."+name, keyOf(l.p.t, rec), nil))
}

// CallHeaderAction runs the header action name through the panel's action
// endpoint, as clicking it (and confirming) does, and follows the redirect.
func (l *ListTester) CallHeaderAction(name string) *ListTester {
	l.p.t.Helper()

	return l.RunAction(l.run("table.main.header."+name, "", nil))
}

// Select selects records, as checking their rows does.
func (l *ListTester) Select(recs ...any) *ListTester {
	l.p.t.Helper()

	if l.sel == nil || l.sel.All {
		l.sel = &wire.Selection{}
	}
	for _, rec := range recs {
		l.sel.Keys = append(l.sel.Keys, keyOf(l.p.t, rec))
	}

	return l
}

// SelectAllMatching selects every record the table's query matches, on
// every page, as the selection bar's "Select all" does. Deselect then
// leaves records out.
func (l *ListTester) SelectAllMatching() *ListTester {
	l.p.t.Helper()

	l.sel = &wire.Selection{All: true}

	return l
}

// Deselect leaves records out of the selection.
func (l *ListTester) Deselect(recs ...any) *ListTester {
	l.p.t.Helper()

	if l.sel == nil {
		return l
	}
	for _, rec := range recs {
		key := keyOf(l.p.t, rec)
		if l.sel.All {
			l.sel.Except = append(l.sel.Except, key)
		} else {
			l.sel.Keys = slices.DeleteFunc(l.sel.Keys, func(k string) bool { return k == key })
		}
	}

	return l
}

// CallBulkAction runs the bulk action name on the selection through the
// panel's action endpoint, as clicking it (and confirming) does, and
// follows the redirect. The selection is cleared afterwards.
func (l *ListTester) CallBulkAction(name string) *ListTester {
	l.p.t.Helper()

	sel := wire.Selection{}
	if l.sel != nil {
		sel = *l.sel
	}
	if sel.All {
		sel.Query = l.query.Encode()
	}
	l.sel = nil

	return l.RunAction(l.run("table.main.bulk."+name, "", &sel))
}

func (l *ListTester) run(actionID, recordKey string, sel *wire.Selection) wire.ActionRun {
	return wire.ActionRun{
		PageRef:    wire.PageRef{Route: l.page.Route, PageKey: l.page.RecordKey, Signature: l.page.Signature},
		ActionCall: wire.ActionCall{Action: actionID, RecordKey: recordKey, Selection: sel},
		Data:       map[string]any{},
	}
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

// Query returns the table's query string, as the browser's address bar
// shows it.
func (l *ListTester) Query() string { return l.query.Encode() }

// Notifications returns the notifications the last response flashed.
func (l *ListTester) Notifications() []wire.Notification {
	l.p.t.Helper()

	return notifications(l.p.t, l.res)
}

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
