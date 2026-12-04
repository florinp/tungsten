package resource

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// defaultGlobalSearchLimit is the most results a resource adds to the
// global search unless its Config says otherwise.
const defaultGlobalSearchLimit = 5

// Detail is a line under a global search result, such as "Author: Ada".
type Detail struct {
	Label lang.Text
	Value string
}

// WithGlobalSearchDetails adds lines under the resource's global search
// results. The records come with the relationships the resource's table
// columns read, such as the author of an "author.name" column.
type WithGlobalSearchDetails[T any] interface {
	GlobalSearchDetails(c Context, rec T) []Detail
}

// GloballySearchable reports whether the resource takes part in the
// panel's global search.
func (r *Resource[T]) GloballySearchable() bool {
	return len(r.config.GlobalSearch) > 0 && r.relation == nil
}

// checkGlobalSearch reports global search attributes that aren't fields
// of T or of its belongs_to relationships.
func (r *Resource[T]) checkGlobalSearch() []error {
	if len(r.config.GlobalSearch) == 0 {
		return nil
	}
	var errs []error
	if r.config.RecordTitle == "" {
		errs = append(errs, fmt.Errorf("resource %s: GlobalSearch needs RecordTitle, to title the results", r.config.Slug))
	}
	if r.custom != nil {
		return errs
	}
	fields := r.source.Fields()
	for _, name := range r.config.GlobalSearch {
		col, err := fields.Resolve(name)
		if err != nil {
			errs = append(errs, fmt.Errorf("resource %s: global search attribute %q: %w", r.config.Slug, name, err))
			continue
		}
		if len(col.Relations) > 0 && (len(col.Relations) != 1 || col.Relations[0].Count != "") {
			errs = append(errs, fmt.Errorf("resource %s: global search attribute %q must be a field or a belongs_to relationship's field", r.config.Slug, name))
		}
	}

	return errs
}

// GlobalSearch returns the resource's records that match term, at most
// GlobalSearchLimit of them, within its scope and the request's tenant.
// Every word of term must match one of the GlobalSearch attributes. ok is
// false when the user may not list the resource.
func (r *Resource[T]) GlobalSearch(ctx context.Context, term string) (wire.SearchGroup, bool, error) {
	c := Context{Context: ctx, Panel: r.host.ID(), Page: ListPage}
	if !r.GloballySearchable() || r.can(c, ViewAny, nil) != nil {
		return wire.SearchGroup{}, false, nil
	}
	limit := r.config.GlobalSearchLimit
	if limit <= 0 {
		limit = defaultGlobalSearchLimit
	}
	var records []T
	var err error
	if r.custom != nil {
		var page data.Page[T]
		page, err = r.custom.List(ctx, data.Query{Page: 1, PerPage: limit, Simple: true, Search: term})
		records = page.Items
	} else {
		records, err = r.searchQuery(ctx, term).Limit(limit).Get(ctx)
	}
	if err != nil {
		return wire.SearchGroup{}, false, err
	}
	group := wire.SearchGroup{
		Resource: r.config.Slug,
		Label:    r.config.PluralLabel.Resolve(ctx),
		Results:  make([]wire.SearchResult, 0, len(records)),
	}
	details, _ := r.def.(WithGlobalSearchDetails[T])
	for _, rec := range records {
		result := wire.SearchResult{Title: r.recordTitle(rec, nil), URL: r.searchURL(c, rec)}
		if details != nil {
			for _, d := range details.GlobalSearchDetails(c, rec) {
				result.Details = append(result.Details, wire.SearchDetail{Label: d.Label.Resolve(ctx), Value: d.Value})
			}
		}
		group.Results = append(group.Results, result)
	}

	return group, true, nil
}

// searchQuery returns the query of the records whose GlobalSearch
// attributes match every word of term, ordered by their title.
func (r *Resource[T]) searchQuery(ctx context.Context, term string) *model.Builder[T] {
	fields := r.source.Fields()
	var cols []data.Column
	for _, name := range r.config.GlobalSearch {
		if col, err := fields.Resolve(name); err == nil {
			cols = append(cols, col)
		}
	}
	b := r.source.Builder(ctx)
	for _, word := range strings.Fields(term) {
		pattern := data.LikePattern(word, data.Contains)
		b = b.WhereGroup(func(g *model.Builder[T]) *model.Builder[T] {
			for _, col := range cols {
				if path := col.RelationPath(); path != "" {
					g = g.OrWhereRelation(path, col.Field.Column, "like", data.LikeValue(pattern))
					continue
				}
				g = data.WhereLike(ctx, g, fields, col.Field.Column, pattern, true, false)
			}
			return g
		})
	}
	if field, ok := fields.Field(r.config.RecordTitle); ok {
		b = b.OrderBy(field.Column)
	}
	// The details may read the relationships the list's columns show.
	b = r.table().EagerLoad(b)

	return b.OrderBy(fields.Key().Column)
}

// searchURL links a result to the record's view page if the user may see
// it, else its edit page if they may edit it, else the list.
func (r *Resource[T]) searchURL(c Context, rec T) string {
	key := r.keyOf(rec)
	if r.hasViewPage() && r.can(Context{Context: c, Panel: c.Panel, Page: ViewPage}, View, &rec) == nil {
		return r.viewURL(c, key)
	}
	if !r.config.Simple && r.can(Context{Context: c, Panel: c.Panel, Page: EditPage}, Update, &rec) == nil {
		return r.editURL(c, key)
	}

	return r.indexURL(c)
}
