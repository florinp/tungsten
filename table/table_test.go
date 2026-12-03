package table

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/schema"
)

type post struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	Status      string     `json:"status"`
	Featured    bool       `json:"featured"`
	PublishedAt *time.Time `json:"published_at"`
}

func postTable() *Table[post] {
	t := New[post]("main")

	return t.
		Columns(
			t.Text("title").Sortable().Searchable(),
			t.Badge("status"),
			t.Text("body").Searchable(Individually(), NotGlobal()).Toggleable(true),
			t.Boolean("featured").Toggleable(false),
			t.Text("excerpt").FormatUsing(func(p post) string { return p.Body }),
		).
		Filters(
			t.SelectFilter("status").Multiple().Options(form.Option{Value: "draft", Label: "Draft"}, form.Option{Value: "published", Label: "Published"}),
			t.TernaryFilter("featured"),
			t.DateRangeFilter("published_at").Label("Published"),
			t.Filter("words").Schema(form.TextInput("min")).Query(func(q *model.Builder[post], s schema.State) *model.Builder[post] { return q }),
		).
		Tabs(t.Tab("all", "All"), t.Tab("drafts", "Drafts"))
}

func fields(t *testing.T) *data.FieldMap {
	t.Helper()
	m, err := data.NewFieldMap[post]()
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func parse(t *testing.T, query string) (data.Query, error) {
	t.Helper()
	values, err := url.ParseQuery(query)
	if err != nil {
		t.Fatal(err)
	}
	q, _, err := postTable().Parse(context.Background(), values, fields(t))

	return q, err
}

func TestTheDefinitionChecksOut(t *testing.T) {
	if err := postTable().Check(fields(t)); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRejectsColumnsTheRecordDoesNotHave(t *testing.T) {
	tb := New[post]("main")
	tb.Columns(
		tb.Text("missing"),
		tb.Text("virtual").FormatUsing(func(post) string { return "" }).Sortable(),
	)
	if err := tb.Check(fields(t)); err == nil {
		t.Fatal("Check passed")
	}
}

func TestCheckRejectsActionsWithNothingToRun(t *testing.T) {
	tb := New[post]("main")
	tb.Columns(tb.Text("title")).
		BulkActions(tb.BulkAction("publish")).
		HeaderActions(action.New("export"))
	err := tb.Check(fields(t))
	if err == nil || !strings.Contains(err.Error(), `bulk action "publish" has no Handle`) || !strings.Contains(err.Error(), `header action "export"`) {
		t.Fatalf("Check = %v", err)
	}
}

func TestParseReadsTheTableState(t *testing.T) {
	values, _ := url.ParseQuery("search=go+fast&search_cols[body]=x&filters[status][]=draft&filters[status][]=published&filters[featured]=1&filters[published_at][from]=2026-01-01&filters[words][min]=3&tab=drafts&cols=body,-featured&sort=-title")
	q, state, err := postTable().Parse(context.Background(), values, fields(t))
	if err != nil {
		t.Fatal(err)
	}
	if q.Search != "go fast" || q.Columns["body"] != "x" || !reflect.DeepEqual(q.Scopes, []string{"drafts"}) {
		t.Errorf("the query is %+v", q)
	}
	want := map[string]any{
		"status":       []string{"draft", "published"},
		"featured":     "1",
		"published_at": map[string]any{"from": "2026-01-01"},
		"words":        schema.State{"min": "3"},
	}
	if !reflect.DeepEqual(q.Filters, want) {
		t.Errorf("the filters are %#v, want %#v", q.Filters, want)
	}
	if !reflect.DeepEqual(state.Hidden, []string{"featured"}) {
		t.Errorf("the hidden columns are %v, want [featured]", state.Hidden)
	}
	labels := []string{}
	for _, i := range state.Indicators {
		labels = append(labels, i.Label)
	}
	if want := []string{"Status: Draft, Published", "Featured: Yes", "Published from Jan 1, 2026", "Min: 3"}; !reflect.DeepEqual(labels, want) {
		t.Errorf("the indicators are %q, want %q", labels, want)
	}
	if len(q.Sort) != 1 || q.Sort[0].Column != "title" || !q.Sort[0].Desc {
		t.Errorf("the sort is %+v", q.Sort)
	}
}

func TestParseDefaults(t *testing.T) {
	values := url.Values{}
	q, state, err := postTable().Parse(context.Background(), values, fields(t))
	if err != nil {
		t.Fatal(err)
	}
	if state.Tab != "all" || !reflect.DeepEqual(state.Hidden, []string{"body"}) || len(q.Filters) != 0 {
		t.Errorf("the default state is %+v", state)
	}
}

func TestParseRejectsWhatTheTableDoesNotAllow(t *testing.T) {
	for _, query := range []string{
		"sort=body",
		"sort=excerpt",
		"search_cols[title]=x",
		"search_cols[nope]=x",
		"filters[nope]=x",
		"filters[status][]=archived",
		"filters[featured]=maybe",
		"filters[published_at][from]=yesterday",
		"filters[published_at][since]=2026-01-01",
		"filters[words][other]=1",
		"filters[status]][=x",
		"tab=archived",
		"cols=-title",
		"search=" + string(make([]byte, 201)),
	} {
		_, err := parse(t, query)
		var bad *ErrBadQuery
		if !errors.As(err, &bad) {
			t.Errorf("%s: the error is %v, want a bad query", query, err)
		}
	}
}

func TestParseIgnoresEmptyFilters(t *testing.T) {
	q, err := parse(t, "filters[featured]=&filters[status][]=&filters[published_at][from]=")
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Filters) != 0 {
		t.Errorf("the filters are %v, want none", q.Filters)
	}
}

func TestNestedReadsBothArrayFormats(t *testing.T) {
	values, _ := url.ParseQuery("filters[a][1]=y&filters[a][0]=x&filters[b][]=z&filters[c][from]=f&other=1")
	got, ok := nested(values, "filters")
	want := map[string]any{"a": []any{"x", "y"}, "b": []any{"z"}, "c": map[string]any{"from": "f"}}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("nested = %v, %t; want %v", got, ok, want)
	}
}

func TestSince(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	for at, want := range map[time.Time]string{
		now.Add(-30 * time.Second):     "just now",
		now.Add(-1 * time.Minute):      "1 minute ago",
		now.Add(-3 * time.Hour):        "3 hours ago",
		now.Add(-49 * time.Hour):       "2 days ago",
		now.Add(-60 * 24 * time.Hour):  "2 months ago",
		now.Add(-800 * 24 * time.Hour): "2 years ago",
		now.Add(2 * time.Hour):         "in 2 hours",
	} {
		if got := since(context.Background(), at, now); got != want {
			t.Errorf("since(%v) = %q, want %q", now.Sub(at), got, want)
		}
	}
}

func TestHasParams(t *testing.T) {
	values, _ := url.ParseQuery("filters[a]=1&x=2")
	if !HasParams(values) || HasParams(url.Values{"x": {"2"}}) {
		t.Error("HasParams is wrong")
	}
	if got := Params(values).Encode(); got != "filters%5Ba%5D=1" {
		t.Errorf("Params = %s", got)
	}
}
