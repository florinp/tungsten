package tungsten_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/testapp"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
	"github.com/florinp/tungsten/tungstentest"
)

// bookmark has no table: its records live in a data.Slice.
type bookmark struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

type bookmarkResource struct {
	src    data.Source[bookmark]
	unique bool
	sortBy string
}

func (b bookmarkResource) Source() data.Source[bookmark] { return b.src }

func (b bookmarkResource) Form(s *schema.Schema) *schema.Schema {
	title := form.TextInput("title").Required()
	if b.unique {
		title = title.Unique()
	}

	return s.Components(title, form.TextInput("url").Required().URL(), form.TextInput("tag"))
}

func (b bookmarkResource) Table(t *table.Table[bookmark]) *table.Table[bookmark] {
	return t.Columns(
		t.Text("title").Searchable().Sortable(),
		t.Text("url"),
		t.Text(b.sortBy).Sortable(),
	).Filters(
		t.SelectFilter("tag").Options(form.Option{Value: "go", Label: "Go"}, form.Option{Value: "php", Label: "PHP"}),
	).RecordActions(t.EditAction(), t.DeleteAction()).
		BulkActions(t.DeleteBulkAction())
}

func bookmarks() *data.SliceSource[bookmark] {
	return data.Slice([]bookmark{
		{1, "Go blog", "https://go.dev/blog", "go"},
		{2, "Laravel", "https://laravel.com", "php"},
		{3, "Go spec", "https://go.dev/ref/spec", "go"},
	}, func(b bookmark) string { return strconv.FormatInt(b.ID, 10) }).
		Sortable("title", "tag").Searchable("title").
		Filter("tag", func(b bookmark, state any) bool { return b.Tag == state }).
		NewKey(func(b *bookmark, items []bookmark) {
			for _, other := range items {
				b.ID = max(b.ID, other.ID)
			}
			b.ID++
		})
}

func sourcePanel(src data.Source[bookmark]) *panel.Panel[testapp.User] {
	return panel.New[testapp.User]("admin").UseAppLogin("login").
		Resources(resource.New[bookmark](bookmarkResource{src: src, sortBy: "tag"}))
}

func TestAResourceListsAndWritesThroughItsOwnSource(t *testing.T) {
	src := bookmarks()
	client := newPluginClient(t, sourcePanel(src))
	admin := adminPanel(t, client)
	b1, b2, b3 := bookmark{ID: 1}, bookmark{ID: 2}, bookmark{ID: 3}

	admin.List("bookmarks").AssertCount(3).
		SortBy("-title").AssertRecordOrder(b2, b3, b1).
		Search("go").AssertCanSeeRecords(b1, b3).AssertCanNotSeeRecords(b2).
		Search("").Filter("tag", "php").AssertCanSeeRecords(b2).AssertCount(1)

	admin.Create("bookmarks").Fill(tungstentest.State{"title": "Docs", "url": "not a url"}).Submit().AssertHasErrors("url").
		Fill(tungstentest.State{"url": "https://go.dev/doc"}).Submit().AssertHasNoErrors().AssertRedirectedTo("/admin/bookmarks/4/edit")
	admin.Edit("bookmarks", bookmark{ID: 4}).AssertFormState(tungstentest.State{"title": "Docs", "url": "https://go.dev/doc", "tag": ""}).
		Fill(tungstentest.State{"tag": "go"}).Submit().AssertHasNoErrors()
	if got, _ := src.Find(t.Context(), "4"); got.Tag != "go" {
		t.Errorf("the edited bookmark is %+v", got)
	}

	admin.List("bookmarks").CallRecordAction("delete", b2).AssertCanNotSeeRecords(b2)
	admin.List("bookmarks").Filter("tag", "go").SelectAllMatching().Deselect(b1).CallBulkAction("delete")
	if left := src.All(); len(left) != 1 || left[0].ID != 1 {
		t.Errorf("after the deletes the bookmarks are %+v", left)
	}
	admin.Visit("/bookmarks/99/edit").AssertNotFound()
}

func TestASourceMustSupportWhatItsTableDeclares(t *testing.T) {
	cases := map[string]struct {
		def  bookmarkResource
		want string
	}{
		"sort":   {bookmarkResource{src: bookmarks(), sortBy: "url"}, "declares the sort url, which its source does not support"},
		"unique": {bookmarkResource{src: bookmarks(), sortBy: "tag", unique: true}, `field "title" is Unique, which needs a model`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := panel.New[testapp.User]("admin").Resources(resource.New[bookmark](c.def)).Check()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Check() = %v, want %q", err, c.want)
			}
		})
	}
}
