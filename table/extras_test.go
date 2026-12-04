package table

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/wire"
)

type order struct {
	ID       int64   `json:"id"`
	Number   string  `json:"number"`
	Status   string  `json:"status"`
	Total    float64 `json:"total"`
	Paid     bool    `json:"paid"`
	Position int     `json:"position"`
	PlacedAt string  `json:"placed_at"`
}

func orderTable() *Table[order] {
	t := New[order]("main")
	statuses := []form.Option{{Value: "new", Label: "New"}, {Value: "shipped", Label: "Shipped"}}

	return t.
		Columns(
			t.Text("number").Searchable(),
			t.Badge("status"),
			t.Text("total").Summarize(Sum(), Average(), Range()),
			t.DateTime("placed_at").Summarize(Range()),
		).
		Filters(
			t.SelectFilter("status").Options(statuses...),
			t.QueryBuilderFilter("query").Constraints(
				TextConstraint("number").Nullable(),
				NumberConstraint("total"),
				DateConstraint("placed_at"),
				BooleanConstraint("paid"),
				SelectConstraint("status").Options(statuses...).Multiple(),
			),
		).
		Groups(t.Group("status"), t.Group("placed_at").Date()).
		Reorderable("position")
}

func orderFields(t *testing.T) *data.FieldMap {
	t.Helper()
	m, err := data.NewFieldMap[order]()
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func parseOrders(t *testing.T, query string) (data.Query, wire.TableState, error) {
	t.Helper()
	values, err := url.ParseQuery(query)
	if err != nil {
		t.Fatal(err)
	}

	return orderTable().Parse(context.Background(), values, orderFields(t))
}

func qb(t *testing.T, root wire.QueryNode) string {
	t.Helper()
	encoded, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}

	return url.Values{"filters[query]": {string(encoded)}}.Encode()
}

func rule(constraint, operator string, value any) wire.QueryNode {
	return wire.QueryNode{Constraint: constraint, Operator: operator, Value: value}
}

func TestTheOrdersTableChecksOut(t *testing.T) {
	if err := orderTable().Check(orderFields(t)); err != nil {
		t.Fatal(err)
	}
}

func TestAQueryBuilderTreeParses(t *testing.T) {
	root := wire.QueryNode{Type: "and", Rules: []wire.QueryNode{
		rule("number", "contains", "A-"),
		{Type: "or", Rules: []wire.QueryNode{
			rule("total", "greater_than", "100"),
			{Constraint: "paid", Operator: "true", Not: true},
			rule("status", "is", []string{"new"}),
		}},
		// No value yet: left out.
		rule("placed_at", "after", ""),
	}}
	q, state, err := parseOrders(t, qb(t, root))
	if err != nil {
		t.Fatal(err)
	}
	var got wire.QueryNode
	if err := json.Unmarshal([]byte(q.Filters["query"].(string)), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Rules) != 2 || len(got.Rules[1].Rules) != 3 {
		t.Fatalf("parsed tree = %+v, want the incomplete rule left out", got)
	}
	if len(state.Indicators) != 1 || !strings.Contains(state.Indicators[0].Label, `Number contains “A-” and (Total is greater than 100 or Paid is false or Status is New)`) {
		t.Errorf("indicators = %+v", state.Indicators)
	}
}

func TestAQueryBuilderRefusesWhatItsConstraintsDontAllow(t *testing.T) {
	deep := wire.QueryNode{Type: "and", Rules: []wire.QueryNode{{Type: "or", Rules: []wire.QueryNode{{Type: "and", Rules: []wire.QueryNode{rule("total", "equals", "1")}}}}}}
	many := wire.QueryNode{Type: "and"}
	for range 21 {
		many.Rules = append(many.Rules, rule("total", "equals", "1"))
	}
	cases := map[string]string{
		"unknown constraint": qb(t, wire.QueryNode{Type: "and", Rules: []wire.QueryNode{rule("password", "contains", "x")}}),
		"unknown operator":   qb(t, wire.QueryNode{Type: "and", Rules: []wire.QueryNode{rule("total", "contains", "1")}}),
		"not a number":       qb(t, wire.QueryNode{Type: "and", Rules: []wire.QueryNode{rule("total", "equals", "1; drop")}}),
		"bad date":           qb(t, wire.QueryNode{Type: "and", Rules: []wire.QueryNode{rule("placed_at", "on", "yesterday")}}),
		"unknown option":     qb(t, wire.QueryNode{Type: "and", Rules: []wire.QueryNode{rule("status", "is", []string{"lost"})}}),
		"value on true":      qb(t, wire.QueryNode{Type: "and", Rules: []wire.QueryNode{rule("paid", "true", "1")}}),
		"bad group type":     qb(t, wire.QueryNode{Type: "xor"}),
		"too deep":           qb(t, deep),
		"too many rules":     qb(t, many),
		"not json":           "filters[query]=" + url.QueryEscape("{nope"),
		"unknown member":     "filters[query]=" + url.QueryEscape(`{"type":"and","rules":[],"sql":"1=1"}`),
	}
	for name, query := range cases {
		_, _, err := parseOrders(t, query)
		var bq *ErrBadQuery
		if !errors.As(err, &bq) {
			t.Errorf("%s: Parse = %v, want *ErrBadQuery", name, err)
		}
	}
}

func TestGroupingParsesAndRefusesUnknownGroups(t *testing.T) {
	q, state, err := parseOrders(t, "group=-status")
	if err != nil {
		t.Fatal(err)
	}
	if q.Group == nil || q.Group.Column != "status" || !q.Group.Desc || state.Group != "-status" {
		t.Errorf("group = %+v, state %q", q.Group, state.Group)
	}
	for _, query := range []string{"group=total", "group=none"} {
		if _, _, err := parseOrders(t, query); err == nil {
			t.Errorf("Parse(%q) succeeded, want 400", query)
		}
	}
}

func TestReorderingRefusesASearchedFilteredSortedOrGroupedView(t *testing.T) {
	q, state, err := parseOrders(t, "reorder=1")
	if err != nil {
		t.Fatal(err)
	}
	if !state.Reordering || len(q.Sort) != 1 || q.Sort[0].Column != "position" || q.Group != nil {
		t.Errorf("reordering query = %+v, state %+v", q, state)
	}
	for _, query := range []string{"reorder=1&search=a", "reorder=1&filters[status]=new", "reorder=1&group=status", "reorder=2"} {
		if _, _, err := parseOrders(t, query); err == nil {
			t.Errorf("Parse(%q) succeeded, want 400", query)
		}
	}
}

func TestSummariesAreFormattedPerColumn(t *testing.T) {
	tb := orderTable()
	f := orderFields(t)
	aggs := tb.Aggregates(f)
	values := make([]any, len(aggs))
	for i, a := range aggs {
		switch {
		case a.Column == "total" && a.Func == data.Sum:
			values[i] = 1234.5
		case a.Column == "total" && a.Func == data.Avg:
			values[i] = 411.5
		case a.Column == "total" && a.Func == data.Min:
			values[i] = 4.0
		case a.Column == "total" && a.Func == data.Max:
			values[i] = 1000.0
		case a.Func == data.Min:
			values[i] = "2026-01-02T10:00:00Z"
		case a.Func == data.Max:
			values[i] = "2026-03-04T10:00:00Z"
		}
	}
	got := tb.FormatSummaries(context.Background(), f, aggs, values)
	want := map[string][]wire.SummaryValue{
		"total":     {{Label: "Sum", Text: "1,234.50"}, {Label: "Average", Text: "411.50"}, {Label: "Range", Text: "4 – 1,000"}},
		"placed_at": {{Label: "Range", Text: "Jan 2, 2026 10:00 – Mar 4, 2026 10:00"}},
	}
	for column, values := range want {
		for i, v := range values {
			if i >= len(got[column]) || got[column][i] != v {
				t.Errorf("%s summaries = %+v, want %+v", column, got[column], values)
				break
			}
		}
	}
}

// A table of one page sends no page totals, and says so: a partial reload
// merges the props it gets into the old ones, so a key it left out would
// keep the totals of the page before.
// A badge column of a list, such as a post's tags, shows a badge for each.
func TestABadgeColumnShowsEachItemOfAList(t *testing.T) {
	tb := New[order]("main")
	raw := map[string]any{"tags": []any{map[string]any{"name": "go"}, map[string]any{"name": "web"}}}
	cell := tb.Badge("tags.name").Cell(context.Background(), order{}, raw)
	if cell.Text != "go, web" || len(cell.Items) != 2 || cell.Items[0] != "go" || cell.Items[1] != "web" {
		t.Errorf("the cell is %+v, want the items go and web", cell)
	}
}

func TestSummariesWithoutAPageSayTheyHaveNone(t *testing.T) {
	out, err := json.Marshal(wire.TableSummaries{All: map[string][]wire.SummaryValue{"total": {{Label: "Sum", Text: "4"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"page":null`) {
		t.Errorf("summaries = %s, want page null", out)
	}
}

func TestGroupsSummariesAndReorderNeedFields(t *testing.T) {
	tb := New[order]("main")
	tb.Columns(tb.Text("shown").FormatUsing(func(order) string { return "" }).Summarize(Sum())).
		Groups(tb.Group("missing")).
		DefaultGroup("other").
		Reorderable("number")
	err := tb.Check(orderFields(t))
	for _, want := range []string{`group "missing"`, `default group "other"`, `column "shown" can't be summarized`, `order column "number" must be an integer`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Check() = %v, want it to mention %s", err, want)
		}
	}
}
