package data_test

import (
	"context"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"github.com/florinp/tungsten/data"
)

type link struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Tag    string `json:"tag"`
	Clicks int    `json:"clicks"`
}

func links() *data.SliceSource[link] {
	return data.Slice([]link{
		{1, "Go blog", "go", 30},
		{2, "Laravel docs", "php", 10},
		{3, "Go spec", "go", 20},
	}, func(l link) string { return strconv.Itoa(l.ID) }).
		Sortable("title", "clicks").
		Searchable("title").
		Filter("tag", func(l link, state any) bool { return l.Tag == state }).
		Scope("popular", func(l link) bool { return l.Clicks >= 20 }).
		NewKey(func(l *link, items []link) { l.ID = len(items) + 1 })
}

func titles(p data.Page[link]) []string {
	var out []string
	for _, l := range p.Items {
		out = append(out, l.Title)
	}
	return out
}

func TestASliceSourceSortsSearchesFiltersAndPages(t *testing.T) {
	ctx := context.Background()
	s := links()

	cases := []struct {
		q    data.Query
		want []string
	}{
		{data.Query{Sort: []data.Sort{{Column: "clicks", Desc: true}}}, []string{"Go blog", "Go spec", "Laravel docs"}},
		{data.Query{Search: "go SPEC"}, []string{"Go spec"}},
		{data.Query{Filters: map[string]any{"tag": "go"}, Sort: []data.Sort{{Column: "title"}}}, []string{"Go blog", "Go spec"}},
		{data.Query{Scopes: []string{"popular"}, Columns: map[string]string{"title": "blog"}}, []string{"Go blog"}},
		{data.Query{Sort: []data.Sort{{Column: "title"}}, Page: 2, PerPage: 2}, []string{"Laravel docs"}},
	}
	for _, c := range cases {
		page, err := s.List(ctx, c.q)
		if err != nil {
			t.Fatal(err)
		}
		if got := titles(page); len(got) != len(c.want) || (len(got) > 0 && got[0] != c.want[0]) || (len(got) > 1 && got[1] != c.want[1]) {
			t.Errorf("List(%+v) = %v, want %v", c.q, got, c.want)
		}
	}
	page, _ := s.List(ctx, data.Query{Page: 1, PerPage: 2})
	if page.Total != 3 || !page.HasMore {
		t.Errorf("the first page is %+v", page)
	}
	if _, err := s.List(ctx, data.Query{Sort: []data.Sort{{Column: "tag"}}}); err == nil {
		t.Error("an unsupported sort was accepted")
	}
}

func TestASliceSourceWrites(t *testing.T) {
	ctx := context.Background()
	s := links()

	l := link{Title: "New"}
	if err := s.Create(ctx, &l); err != nil || l.ID != 4 {
		t.Fatalf("Create gave %+v, %v", l, err)
	}
	l.Title = "Renamed"
	if err := s.Update(ctx, &l, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Find(ctx, "4"); got.Title != "Renamed" {
		t.Errorf("Find(4) = %+v", got)
	}
	if err := s.Delete(ctx, &l); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Find(ctx, "4"); !db.IsNotFound(err) {
		t.Errorf("Find after Delete = %v", err)
	}
}

func TestSupportsNamesWhatIsMissing(t *testing.T) {
	missing := links().Capabilities().Missing(data.Supports{Sorts: []string{"title", "tag"}, Filters: []string{"tag", "kind"}, Scopes: []string{"popular"}})
	if len(missing) != 2 || missing[0] != "sort tag" || missing[1] != "filter kind" {
		t.Errorf("Missing = %v", missing)
	}
}
