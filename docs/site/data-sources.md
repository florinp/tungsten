# Data sources

By default a resource reads and writes its model's table. A resource with a `Source` method reads and writes somewhere else: memory, a file, or another service's API.

```go
func (LinkResource) Source() data.Source[models.Link] {
	return &HTTPSource[models.Link]{
		Base: func(ctx context.Context) string {
			return cmp.Or(os.Getenv("LINKS_API_URL"), config.From(ctx).App.URL+"/api/demo/links")
		},
		KeyOf:    func(l models.Link) string { return strconv.FormatInt(l.ID, 10) },
		Supports: data.Supports{Sorts: []string{"title", "clicks"}, Searches: []string{"title"}, Filters: []string{"tag"}},
	}
}
```

The record type still needs a key field (`ID`, or a field tagged `db:",pk"`) and JSON names, which the form fields and columns bind to.

## The interface

```go
type Source[T any] interface {
	List(ctx context.Context, q Query) (Page[T], error)
	// Find returns the record with key, or an error that satisfies
	// db.IsNotFound when there is none.
	Find(ctx context.Context, key string) (T, error)
	Create(ctx context.Context, rec *T) error
	// Update writes rec, which has the new values set. changed lists the
	// changed columns.
	Update(ctx context.Context, rec *T, changed Values) error
	Delete(ctx context.Context, rec *T) error
	// Key returns rec's key as text, as it appears in URLs.
	Key(rec T) string
}
```

`List` receives a `data.Query` that the table has already validated: every sort, search and filter in it is one the table declares.

| Field | Holds |
|---|---|
| `Page`, `PerPage` | The page asked for. |
| `Simple` | True for simple pagination: skip the count and set `HasMore`. |
| `Sort` | `[]data.Sort{Column, Desc}`. |
| `Search` | The global search term. |
| `Columns` | Per-column search terms, by state key. |
| `Filters` | Each active filter's decoded state, by filter name. |
| `Scopes` | The active tab's ID. |

`List` returns a `data.Page[T]{Items, Total, Page, PerPage, HasMore}`. `Total` is `-1` for a simple page. `Find` returns an error that satisfies `db.IsNotFound`, such as `&db.NotFoundError{}`, for a missing record, so the page answers 404.

## data.Slice

`data.Slice` is a source over records in memory, for tests, small fixed lists and prototypes. It is safe for concurrent use:

```go
func bookmarks() *data.SliceSource[bookmark] {
	return data.Slice([]bookmark{
		{1, "Go blog", "https://go.dev/blog", "go"},
		{2, "Laravel", "https://laravel.com", "php"},
	}, func(b bookmark) string { return strconv.FormatInt(b.ID, 10) }).
		Sortable("title", "tag").
		Searchable("title").
		Filter("tag", func(b bookmark, state any) bool { return b.Tag == state }).
		NewKey(func(b *bookmark, items []bookmark) {
			for _, other := range items {
				b.ID = max(b.ID, other.ID)
			}
			b.ID++
		})
}
```

`Scope(id, match)` handles a table tab. `All()` returns a copy of the records. Sorts and searches use state keys, as tables do.

## A custom HTTP source

The blog's `admin/httpsource.go` is a source over a REST API, about 130 lines. Its `List` turns the query into URL parameters:

```go
func (s *HTTPSource[T]) List(ctx context.Context, q data.Query) (data.Page[T], error) {
	v := url.Values{}
	v.Set("page", strconv.Itoa(max(q.Page, 1)))
	v.Set("per_page", strconv.Itoa(max(q.PerPage, 1)))
	if len(q.Sort) > 0 {
		sort := q.Sort[0].Column
		if q.Sort[0].Desc {
			sort = "-" + sort
		}
		v.Set("sort", sort)
	}
	if q.Search != "" {
		v.Set("search", q.Search)
	}
	for name, state := range q.Filters {
		v.Set(name, fmt.Sprint(state))
	}
	var body struct {
		Data  []T `json:"data"`
		Total int `json:"total"`
	}
	if err := s.do(ctx, http.MethodGet, "?"+v.Encode(), nil, &body); err != nil {
		return data.Page[T]{}, err
	}
	per, page := max(q.PerPage, 1), max(q.Page, 1)

	return data.Page[T]{Items: body.Data, Total: body.Total, Page: page, PerPage: per, HasMore: page*per < body.Total}, nil
}
```

`Find`, `Create`, `Update` and `Delete` call `GET`, `POST`, `PUT` and `DELETE` on the API, and a 404 from it becomes `&db.NotFoundError{}`.

## data.Capabilities

A source that supports only some sorts, searches, filters and tabs says so with `data.Capabilities`:

```go
var _ data.Capabilities = (*HTTPSource[struct{}])(nil)

func (s *HTTPSource[T]) Capabilities() data.Supports { return s.Supports }
```

`data.Supports` lists `Sorts`, `Searches` (state keys), `Filters` (filter names), `Scopes` (tab IDs), `Groups` and `Summaries` (column names). At startup the panel checks the resource's table against it: a sortable column or a filter the source lacks stops the app, such as "the table declares the sort created_at, which its source does not support". A source without `Capabilities` is trusted to support whatever the table declares. `data.Slice` reports what it was given.

## Summaries and reordering

A table with summaries needs a source that implements `data.Summarizer`: `Summarize(ctx, q, keys, aggs)` returns one value per aggregate, over the records `q` matches, or only those with `keys` when keys are given. A reorderable table needs `data.Reorderer`: `Reorder(ctx, q, column, keys)` puts the records in that order, all or nothing. Without them the app stops at startup. `data.Slice` summarizes the columns named in `Summarizable(...)` and groups by those in `Groupable(...)`. Grouping works with any source that sorts by the group's column; the groups' counts stay unknown.

## What needs a model

A resource with its own source refuses, at startup:

- relation managers and relationship fields,
- `Unique` fields (check uniqueness in `Create` and `Update`),
- tab count badges,
- `Query` callbacks on tabs and filters. The source gets the tab's ID and the filter's state in `data.Query` instead.

Header widgets on its list read the table's query with `resource.TableQuery(c)` ([Widgets](./widgets.md#stats-that-follow-the-table)).
