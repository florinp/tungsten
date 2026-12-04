package tungsten_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/tungstentest"
)

func ordersPanel(t *testing.T) (*laraveltest.Client, *tungstentest.PanelTester) {
	t.Helper()

	client := laraveltest.New(t, testapp.OptionsWith(testapp.OrdersPanel()), testEnv, laraveltest.RefreshDatabase)
	admin := client.Create(testapp.Users, testapp.Admin)

	return client, tungstentest.Panel(t, client, "admin").ActingAs(&admin)
}

func order(number, status string, total float64, more ...func(*testapp.Order)) func(*testapp.Order) {
	return func(o *testapp.Order) {
		o.Number, o.Status, o.Total = number, status, total
		for _, f := range more {
			f(o)
		}
	}
}

func TestTheOrdersPanelChecksOut(t *testing.T) {
	if err := testapp.OrdersPanel().Check(); err != nil {
		t.Fatal(err)
	}
}

func TestQueryBuilderFiltersByNestedGroups(t *testing.T) {
	client, admin := ordersPanel(t)
	owner := client.Create(testapp.Users, func(u *testapp.User) { u.Name = "Grace Hopper" })
	big := client.Create(testapp.Orders, order("A-1", "new", 250))
	unpaid := client.Create(testapp.Orders, order("B-2", "shipped", 20))
	paid := client.Create(testapp.Orders, order("B-3", "shipped", 20, func(o *testapp.Order) { o.Paid = true }))
	owned := client.Create(testapp.Orders, order("C-4", "cancelled", 5, func(o *testapp.Order) { o.OwnerID = &owner.ID }))
	lined := client.Create(testapp.Orders, order("D-5", "new", 1))
	for _, product := range []string{"Widget", "Gadget"} {
		if err := model.Create(client.Context(), &testapp.OrderLine{OrderID: lined.ID, Product: product}); err != nil {
			t.Fatal(err)
		}
	}

	list := admin.List("orders")
	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("total", "greater_than", "10"), tungstentest.Any(tungstentest.Rule("number", "starts_with", "A"), tungstentest.Not(tungstentest.Rule("paid", "true", nil))))).
		AssertCanSeeRecords(big, unpaid).
		AssertCanNotSeeRecords(paid, owned, lined).
		AssertFilterIndicators(`Query: Total is greater than 10 and (Number starts with “A” or Paid is false)`)
	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("owner.name", "contains", "hopper"))).
		AssertCanSeeRecords(owned).AssertCount(1)
	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("lines", "has_min", "2"))).
		AssertCanSeeRecords(lined).AssertCount(1)
	list.QueryBuilder("query", tungstentest.All(tungstentest.Not(tungstentest.Rule("lines", "related_to", "Widget")), tungstentest.Rule("status", "is", []string{"new", "shipped"}))).
		AssertCanSeeRecords(big, unpaid, paid).AssertCanNotSeeRecords(lined, owned)
	list.QueryBuilder("query", tungstentest.All(tungstentest.Not(tungstentest.Rule("placed_at", "in_month", time.Now().UTC().Format("2006-01"))))).
		AssertCount(0)
	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("placed_at", "in_year", time.Now().UTC().Format("2006")), tungstentest.Rule("total", "at_most", "1"))).
		AssertCanSeeRecords(lined).AssertCount(1)
	// A rule with no value yet is left out.
	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("number", "contains", ""))).
		AssertCount(5)
}

func TestQueryBuilderAnswers400ForWhatItsConstraintsDontAllow(t *testing.T) {
	_, admin := ordersPanel(t)

	for _, tree := range []string{
		`{"type":"and","rules":[{"constraint":"password","operator":"contains","value":"x"}]}`,
		`{"type":"and","rules":[{"constraint":"lines","operator":"related_to","value":"Sprocket"}]}`,
		`{"type":"and","rules":[{"constraint":"total","operator":"greater_than","value":"1 or 1=1"}]}`,
		`{"type":"and","rules":[{"type":"or","rules":[{"type":"and","rules":[]}]}]}`,
	} {
		res := admin.Client().Get("/admin/orders?filters[query]=" + strings.ReplaceAll(tree, " ", "%20"))
		if res.Status != http.StatusBadRequest {
			t.Errorf("%s answered %d, want 400", tree, res.Status)
		}
	}
}

func TestGroupingOrdersPaginatesAndCountsGroups(t *testing.T) {
	client, admin := ordersPanel(t)
	for i, status := range []string{"shipped", "new", "shipped", "cancelled", "new", "shipped"} {
		client.Create(testapp.Orders, order("N-"+string(rune('a'+i)), status, float64(10*(i+1))))
	}

	// The page of five holds two of the three shipped orders; the group
	// still counts all of them.
	list := admin.List("orders").GroupBy("status").
		AssertGroups("cancelled", "new", "shipped").
		AssertGroupCount("shipped", 3).
		AssertGroupSummary("new", "total", "Sum", "70")
	if d := list.Table().Groups[0].Description; d != "Orders that are cancelled" {
		t.Errorf("the group's description is %q", d)
	}
	list.GroupBy("-status").AssertGroups("shipped", "new").Page(2).AssertGroups("cancelled").AssertGroupCount("cancelled", 1)
	list.GroupBy("paid").AssertGroups("No")

	admin.Client().Get("/admin/orders?group=total").AssertStatus(http.StatusBadRequest)
}

func TestSummariesCoverThePageAndEveryMatchingRecord(t *testing.T) {
	client, admin := ordersPanel(t)
	for i, total := range []float64{10, 20, 30, 1000.5} {
		client.Create(testapp.Orders, order("S-"+string(rune('a'+i)), "new", total))
	}

	list := admin.List("orders").
		AssertSummary("total", "Sum", "1,060.50").
		AssertSummary("total", "Average", "265.13").
		AssertSummary("total", "Range", "10 – 1,000.50").
		AssertSummary("total", "Count", "4")
	if s := list.Table().Summaries; s.Page != nil {
		t.Errorf("a table on one page has page summaries: %+v", s.Page)
	}
	// The filter narrows every summary.
	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("total", "less_than", "100"))).AssertSummary("total", "Sum", "60")
}

func TestSummariesSplitByPage(t *testing.T) {
	client, admin := ordersPanel(t)
	for i := range 6 {
		client.Create(testapp.Orders, order("P-"+string(rune('a'+i)), "new", float64(i+1)))
	}

	admin.ListAt("orders", "sort=number&per_page=5").
		AssertSummary("total", "Sum", "21").
		AssertPageSummary("total", "Sum", "15").
		Page(2).
		AssertPageSummary("total", "Sum", "6")
}

func TestReorderSavesTheNewOrderAtomically(t *testing.T) {
	client, admin := ordersPanel(t)
	a := client.Create(testapp.Orders, order("R-a", "new", 1, func(o *testapp.Order) { o.Position = 1 }))
	b := client.Create(testapp.Orders, order("R-b", "new", 1, func(o *testapp.Order) { o.Position = 2 }))
	c := client.Create(testapp.Orders, order("R-c", "new", 1, func(o *testapp.Order) { o.Position = 3 }))

	list := admin.List("orders")
	if !list.TableProps().Reorderable {
		t.Fatal("the table isn't reorderable for an admin")
	}
	list.StartReordering().AssertRecordOrder(a, b, c).
		Reorder(c, a, b).
		AssertRecordOrder(c, a, b)
	positions := func() map[string]int {
		orders, err := model.Query[testapp.Order]().Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]int{}
		for _, o := range orders {
			out[o.Number] = o.Position
		}
		return out
	}
	if got := positions(); got["R-c"] != 1 || got["R-a"] != 2 || got["R-b"] != 3 {
		t.Errorf("positions = %v", got)
	}

	// A record that doesn't exist, or that the tab leaves out, changes
	// nothing.
	cancelled := client.Create(testapp.Orders, order("R-x", "cancelled", 1, func(o *testapp.Order) { o.Position = 4 }))
	admin.ListAt("orders", "tab=open").StartReordering().Reorder(cancelled, a).AssertStatus(http.StatusNotFound)
	list.ReorderKeys("999999", "1").AssertStatus(http.StatusNotFound)
	list.ReorderKeys("1", "1").AssertStatus(http.StatusBadRequest)
	if got := positions(); got["R-c"] != 1 || got["R-a"] != 2 || got["R-x"] != 4 {
		t.Errorf("a refused reorder changed positions: %v", got)
	}
}

func TestReorderIsRefusedForASearchedViewOrWithoutTheAbility(t *testing.T) {
	client, admin := ordersPanel(t)
	a := client.Create(testapp.Orders, order("R-a", "new", 1))
	b := client.Create(testapp.Orders, order("R-b", "new", 1))

	for _, query := range []string{"reorder=1&search=R", "reorder=1&sort=number", "reorder=1&group=status", "reorder=1&filters[query]=" + `{"type":"and","rules":[{"constraint":"number","operator":"contains","value":"R"}]}`} {
		if res := admin.Client().Get("/admin/orders?" + query); res.Status != http.StatusBadRequest {
			t.Errorf("%s answered %d, want 400", query, res.Status)
		}
	}
	admin.ListAt("orders", "search=R").Reorder(b, a).AssertStatus(http.StatusBadRequest)

	viewer := client.Create(testapp.Users, testapp.Admin, func(u *testapp.User) { u.Email = testapp.NoReorderEmail })
	other := tungstentest.Panel(t, client, "admin").ActingAs(&viewer)
	list := other.List("orders")
	if list.TableProps().Reorderable {
		t.Error("the table is reorderable without the Reorder ability")
	}
	list.Reorder(b, a).AssertStatus(http.StatusForbidden)
	other.Client().Get("/admin/orders?reorder=1").AssertStatus(http.StatusForbidden)
}

func TestGlobalSearchFindsRecordsOfListableResources(t *testing.T) {
	client, admin := ordersPanel(t)
	owner := client.Create(testapp.Users, func(u *testapp.User) { u.Name = "Ada Lovelace" })
	client.Create(testapp.Orders, order("Z-100", "new", 12.5, func(o *testapp.Order) { o.Customer = "Initech" }))
	client.Create(testapp.Orders, order("Z-200", "new", 1, func(o *testapp.Order) { o.OwnerID = &owner.ID }))
	for i := range 4 {
		client.Create(testapp.Orders, order("Y-"+string(rune('a'+i)), "new", 1, func(o *testapp.Order) { o.Customer = "Many Corp" }))
	}
	client.Create(testapp.Categories, func(c *testapp.Category) { c.Name = "Initech secrets" })

	search := admin.GlobalSearch("initech").
		AssertSees("Z-100").
		AssertDoesNotSee("Z-200", "Initech secrets").
		AssertGroups("orders").
		AssertResultURL("Z-100", "/edit")
	if d := search.Results().Groups[0].Results[0].Details; len(d) != 2 || d[0].Value != "Initech" || d[1].Value != "12.50" {
		t.Errorf("details = %+v", d)
	}
	admin.GlobalSearch("lovelace").AssertSees("Z-200")
	// Every word must match.
	admin.GlobalSearch("initech Z-200").AssertDoesNotSee("Z-100", "Z-200")
	if n := len(admin.GlobalSearch("many").Results().Groups[0].Results); n != 3 {
		t.Errorf("the search found %d orders, want the limit, 3", n)
	}
	if g := admin.GlobalSearch("  ").Results().Groups; len(g) != 0 {
		t.Errorf("an empty search found %+v", g)
	}
	admin.Fetch(http.MethodGet, "/admin/-/search?q="+strings.Repeat("a", 201)).AssertStatus(http.StatusBadRequest)

	// The shell knows the search is on.
	page := admin.Client().Get("/admin/orders")
	if !strings.Contains(page.Body, `"search":{"keys":["mod+k"],"url":"/admin/-/search"}`) {
		t.Errorf("the shell has no search config:\n%s", page.Body[:min(len(page.Body), 400)])
	}
}

func TestGlobalSearchNeedsSignInAndASearchableResource(t *testing.T) {
	client := laraveltest.New(t, testapp.OptionsWith(testapp.OrdersPanel()), testEnv, laraveltest.RefreshDatabase)
	// A guest is sent to the login page.
	if res := client.Get("/admin/-/search?q=a"); res.Body != "login" {
		t.Errorf("a guest's search answered %d: %s", res.Status, res.Body)
	}

	err := panel.New[testapp.User]("admin").GlobalSearch().Resources(resource.New[testapp.Category](testapp.CategoryResource{})).Check()
	if err == nil || !strings.Contains(err.Error(), "GlobalSearch needs a resource") {
		t.Errorf("Check() = %v", err)
	}
	err = panel.New[testapp.User]("admin").Resources(resource.New[testapp.Order](badSearch{})).Check()
	if err == nil || !strings.Contains(err.Error(), `global search attribute "missing"`) || !strings.Contains(err.Error(), "needs RecordTitle") {
		t.Errorf("Check() = %v", err)
	}
}

type badSearch struct{ testapp.OrderResource }

func (badSearch) Configure(c *resource.Config) { c.GlobalSearch = []string{"missing"} }

// TestLikeWildcardsInSearchesMatchThemselves searches for "%", "_" and the
// escape character: each matches only values that hold it.
func TestLikeWildcardsInSearchesMatchThemselves(t *testing.T) {
	client, admin := ordersPanel(t)
	owner := client.Create(testapp.Users, func(u *testapp.User) { u.Name = "100% Hopper" })
	pct := client.Create(testapp.Orders, order("50%-OFF", "new", 1, func(o *testapp.Order) { o.OwnerID = &owner.ID }))
	under := client.Create(testapp.Orders, order("A_1", "new", 1))
	bang := client.Create(testapp.Orders, order("B!2", "new", 1))
	plain := client.Create(testapp.Orders, order("500-OFF", "new", 1))
	other := client.Create(testapp.Orders, order("AB1", "new", 1))

	list := admin.List("orders")
	list.Search("%").AssertCanSeeRecords(pct).AssertCount(1)
	list.Search("50%").AssertCanSeeRecords(pct).AssertCanNotSeeRecords(plain).AssertCount(1)
	list.Search("_").AssertCanSeeRecords(under).AssertCount(1)
	list.Search("A_1").AssertCanNotSeeRecords(other).AssertCount(1)
	list.Search("!").AssertCanSeeRecords(bang).AssertCount(1)
	list.Search("")

	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("number", "contains", "_"))).
		AssertCanSeeRecords(under).AssertCount(1)
	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("number", "starts_with", "50%"))).
		AssertCanSeeRecords(pct).AssertCount(1)
	list.QueryBuilder("query", tungstentest.All(tungstentest.Not(tungstentest.Rule("number", "contains", "%")))).
		AssertCanSeeRecords(under, bang, plain, other).AssertCount(4)
	list.QueryBuilder("query", tungstentest.All(tungstentest.Rule("owner.name", "contains", "%"))).
		AssertCanSeeRecords(pct).AssertCount(1)

	admin.GlobalSearch("%").AssertSees("50%-OFF").AssertDoesNotSee("A_1", "500-OFF")
	admin.GlobalSearch("_").AssertSees("A_1").AssertDoesNotSee("50%-OFF", "500-OFF")
}
