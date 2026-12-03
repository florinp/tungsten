package tungstentest

import (
	"encoding/json/v2"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/webtest"

	"github.com/florinp/tungsten/wire"
)

// WidgetsTester is the widgets of a page: the dashboard's, or a resource
// page's header and footer widgets. Their data loads after the page, as
// the browser loads it: call LoadWidgets before asserting on it.
type WidgetsTester struct {
	p    *PanelTester
	page wire.Page
	// first is the page's response, data is the last response that
	// loaded widget data.
	first, data *webtest.Response
}

// Dashboard opens the panel's dashboard.
func (p *PanelTester) Dashboard() *WidgetsTester {
	p.t.Helper()

	res := p.visit(http.MethodGet, p.path, nil, nil)
	if res.Status != http.StatusOK {
		p.t.Fatalf("tungstentest: GET %s answered %d, want 200:\n%s", p.path, res.Status, excerpt(res.Body))
	}

	return newWidgets(p, res)
}

// Widgets returns the list page's header and footer widgets. After a
// change to the table it opens the page again with the table's state.
func (l *ListTester) Widgets() *WidgetsTester {
	l.p.t.Helper()

	if l.partial {
		l.load(false)
	}

	return newWidgets(l.p, l.res)
}

// Widgets returns the edit page's header and footer widgets.
func (f *FormTester) Widgets() *WidgetsTester {
	f.p.t.Helper()

	return newWidgets(f.p, f.res)
}

func newWidgets(p *PanelTester, res *webtest.Response) *WidgetsTester {
	p.t.Helper()

	res.AssertInertia("tungsten/Page")

	return &WidgetsTester{p: p, page: res.Prop[wire.Page]("page"), first: res, data: res}
}

// Response returns the last response.
func (w *WidgetsTester) Response() *webtest.Response { return w.data }

// Widget returns the node of the widget with ID id, and false when the
// page doesn't show it.
func (w *WidgetsTester) Widget(id string) (wire.Node, bool) {
	var found wire.Node
	ok := false
	walkNodes(slices.Concat(w.page.Header, w.page.Body, w.page.Footer), func(n wire.Node) {
		if n.ID == "widget."+id {
			found, ok = n, true
		}
	})

	return found, ok
}

func (w *WidgetsTester) mustWidget(id string) wire.Node {
	w.p.t.Helper()

	n, ok := w.Widget(id)
	if !ok {
		w.p.t.Fatalf("tungstentest: the page shows no widget %q", id)
	}

	return n
}

// dataProp is the prop that holds the widget's data.
func (w *WidgetsTester) dataProp(id string) string {
	if w.mustWidget(id).Type == "widget.table" {
		return "data.tables." + id
	}

	return "data.widgets." + id
}

// AssertWidgetVisible fails the test unless the page shows the widget
// with ID id.
func (w *WidgetsTester) AssertWidgetVisible(id string) *WidgetsTester {
	w.p.t.Helper()

	if _, ok := w.Widget(id); !ok {
		w.p.t.Errorf("tungstentest: the page shows no widget %q", id)
	}

	return w
}

// AssertWidgetHidden fails the test if the page shows the widget with ID
// id, or sends its data.
func (w *WidgetsTester) AssertWidgetHidden(id string) *WidgetsTester {
	w.p.t.Helper()

	if _, ok := w.Widget(id); ok {
		w.p.t.Errorf("tungstentest: the page shows the widget %q", id)
	}
	for group := range w.deferred() {
		if group == "widget:"+id {
			w.p.t.Errorf("tungstentest: the page defers the hidden widget %q's data", id)
		}
	}

	return w
}

// AssertWidgetDeferred fails the test unless the widget's data is left
// out of the page, to load after it in the deferred group "widget:<id>".
func (w *WidgetsTester) AssertWidgetDeferred(id string) *WidgetsTester {
	w.p.t.Helper()

	prop := w.dataProp(id)
	w.first.AssertDeferredIn("widget:"+id, prop).AssertPropMissing(prop)

	return w
}

// deferred returns the page's deferred groups and their props.
func (w *WidgetsTester) deferred() map[string][]string {
	var page struct {
		DeferredProps map[string][]string `json:"deferredProps"`
	}
	_ = json.Unmarshal([]byte(w.first.Body), &page)

	return page.DeferredProps
}

// LoadWidgets loads every widget's deferred data, as the browser does
// after the page shows.
func (w *WidgetsTester) LoadWidgets() *WidgetsTester {
	w.p.t.Helper()

	var groups []string
	for group := range w.deferred() {
		if strings.HasPrefix(group, "widget:") {
			groups = append(groups, group)
		}
	}
	if len(groups) == 0 {
		return w
	}
	slices.Sort(groups)
	w.data = w.check(w.first.LoadDeferredGroups(groups...))

	return w
}

// FilterChart picks value in a chart's filter, as its select does: it
// reopens the page with widgets[<id>][filter] in the query and loads the
// widgets.
func (w *WidgetsTester) FilterChart(id, value string) *WidgetsTester {
	w.p.t.Helper()

	w.mustWidget(id)
	u := *w.first.Request.URL
	q := u.Query()
	q.Set("widgets["+id+"][filter]", value)
	u.RawQuery = q.Encode()
	res := w.p.visit(http.MethodGet, u.RequestURI(), nil, nil)
	if res.Status != http.StatusOK {
		w.p.t.Fatalf("tungstentest: GET %s answered %d, want 200:\n%s", u.RequestURI(), res.Status, excerpt(res.Body))
	}
	next := newWidgets(w.p, res)
	*w = *next

	return w.LoadWidgets()
}

// AssertChartFilter asserts the value a chart's filter shows.
func (w *WidgetsTester) AssertChartFilter(id, value string) *WidgetsTester {
	w.p.t.Helper()

	var props wire.ChartWidgetProps
	DecodeProps(w.p.t, w.mustWidget(id), &props)
	if props.Filter != value {
		w.p.t.Errorf("tungstentest: the chart %q filters by %q, want %q", id, props.Filter, value)
	}

	return w
}

// ReloadWidget reloads one widget's data, as its poll does: a partial
// reload that asks for its data prop only.
func (w *WidgetsTester) ReloadWidget(id string) *WidgetsTester {
	w.p.t.Helper()

	w.data = w.check(w.first.ReloadOnly(w.dataProp(id)))

	return w
}

func (w *WidgetsTester) check(res *webtest.Response) *webtest.Response {
	w.p.t.Helper()

	if res.Status != http.StatusOK {
		w.p.t.Fatalf("tungstentest: loading widgets answered %d, want 200:\n%s", res.Status, excerpt(res.Body))
	}

	return res
}

// AssertWidgetFailed fails the test unless the widget's data failed to
// load: the error was reported and the widget shows its error state.
func (w *WidgetsTester) AssertWidgetFailed(id string) *WidgetsTester {
	w.p.t.Helper()

	var page struct {
		RescuedProps []string `json:"rescuedProps"`
	}
	_ = json.Unmarshal([]byte(w.data.Body), &page)
	if prop := w.dataProp(id); !slices.Contains(page.RescuedProps, prop) {
		w.p.t.Errorf("tungstentest: the widget %q's data didn't fail; the failed props are %v", id, page.RescuedProps)
	}

	return w
}

// Stats returns a stats widget's cards, once loaded.
func (w *WidgetsTester) Stats(id string) []wire.Stat {
	w.p.t.Helper()

	return w.data.Prop[wire.StatsData](w.dataProp(id)).Stats
}

// AssertStat fails the test unless the stats widget with ID id shows a
// card labelled label with the value value.
func (w *WidgetsTester) AssertStat(id, label, value string) *WidgetsTester {
	w.p.t.Helper()

	var labels []string
	for _, s := range w.Stats(id) {
		if s.Label == label {
			if s.Value != value {
				w.p.t.Errorf("tungstentest: the stat %q of widget %q is %q, want %q", label, id, s.Value, value)
			}
			return w
		}
		labels = append(labels, s.Label)
	}
	w.p.t.Errorf("tungstentest: widget %q has no stat %q; it has %v", id, label, labels)

	return w
}

// Chart returns a chart widget's data, once loaded.
func (w *WidgetsTester) Chart(id string) wire.ChartData {
	w.p.t.Helper()

	return w.data.Prop[wire.ChartData](w.dataProp(id))
}

// AssertChartSeries fails the test unless the chart widget with ID id has
// a series with key key holding data.
func (w *WidgetsTester) AssertChartSeries(id, key string, data []float64) *WidgetsTester {
	w.p.t.Helper()

	for _, ds := range w.Chart(id).Datasets {
		if ds.Key == key {
			if !slices.Equal(ds.Data, data) {
				w.p.t.Errorf("tungstentest: the series %q of chart %q is %v, want %v", key, id, ds.Data, data)
			}
			return w
		}
	}
	w.p.t.Errorf("tungstentest: chart %q has no series %q", id, key)

	return w
}

// AssertChartLabels fails the test unless the chart widget with ID id has
// the labels labels.
func (w *WidgetsTester) AssertChartLabels(id string, labels ...string) *WidgetsTester {
	w.p.t.Helper()

	if got := w.Chart(id).Labels; !slices.Equal(got, labels) {
		w.p.t.Errorf("tungstentest: chart %q's labels are %v, want %v", id, got, labels)
	}

	return w
}

// Table returns a table widget's rows, once loaded.
func (w *WidgetsTester) Table(id string) wire.TableData {
	w.p.t.Helper()

	return w.data.Prop[wire.TableData](w.dataProp(id))
}

// AssertTableRecords fails the test unless the table widget with ID id
// shows exactly recs, in order.
func (w *WidgetsTester) AssertTableRecords(id string, recs ...any) *WidgetsTester {
	w.p.t.Helper()

	want := make([]string, len(recs))
	for i, rec := range recs {
		want[i] = keyOf(w.p.t, rec)
	}
	var got []string
	for _, row := range w.Table(id).Rows {
		got = append(got, row.Key)
	}
	if !slices.Equal(got, want) {
		w.p.t.Errorf("tungstentest: the table widget %q shows %v, want %v", id, got, want)
	}

	return w
}
