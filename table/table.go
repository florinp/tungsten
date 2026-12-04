// Package table holds server-driven tables: the browser shows rows the
// server has already searched, filtered, sorted, paginated and formatted
// (ADR-006, subsystems/tables.md).
package table

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Context is what table callbacks that need the request receive.
type Context struct {
	context.Context
	// Panel is the ID of the panel the table is on.
	Panel string
}

// Pagination modes.
const (
	// LengthAware counts the records, to show page numbers and a total.
	LengthAware = wire.PaginationLengthAware
	// Simple only asks whether another page follows, which saves a count
	// query on large tables.
	Simple = wire.PaginationSimple
)

// maxSearch is the longest search term accepted, in characters.
const maxSearch = 200

// Table is a table over records of type T. Columns, filters and actions
// are created through its methods, such as t.Text("title") and
// t.DeleteAction(), so their callbacks are typed by T.
type Table[T any] struct {
	action.Factory[T]
	id             string
	columns        []Column[T]
	filters        []Filter[T]
	tabs           []*Tab[T]
	exposed        bool
	defaultSort    string
	perPageOptions []int
	defaultPerPage int
	pagination     wire.Pagination
	paramPrefix    string
	poll           time.Duration
	persist        bool
	persistSearch  bool
	empty          wire.TableEmptyState
	recordActions  []*action.RecordAction[T]
	headerActions  []*action.Action
	bulkActions    []*action.BulkAction[T]
	groups         []*Group[T]
	defaultGroup   string
	reorder        string
}

// New returns an empty table whose data travels as data.tables.<id>. The
// framework calls it before passing the table to a definition.
func New[T any](id string) *Table[T] {
	return &Table[T]{
		id:             id,
		perPageOptions: []int{10, 25, 50},
		defaultPerPage: 10,
		pagination:     LengthAware,
		empty:          wire.TableEmptyState{Heading: string(lang.Key("tables.empty.heading")), Icon: string(icon.Inbox)},
	}
}

// Columns sets the table's columns.
func (t *Table[T]) Columns(cs ...Column[T]) *Table[T] {
	t.columns = cs

	return t
}

// Filters sets the table's filters.
func (t *Table[T]) Filters(fs ...Filter[T]) *Table[T] {
	t.filters = fs

	return t
}

// Tabs sets the tabs shown above the table. The first is the default.
func (t *Table[T]) Tabs(ts ...*Tab[T]) *Table[T] {
	t.tabs = ts

	return t
}

// DefaultSort sets the sort used when the URL names none, such as
// "-created_at" for newest first. The column need not be sortable.
func (t *Table[T]) DefaultSort(sort string) *Table[T] {
	t.defaultSort = sort

	return t
}

// PerPageOptions sets the page sizes the user may pick. The first is the
// default.
func (t *Table[T]) PerPageOptions(sizes ...int) *Table[T] {
	if len(sizes) > 0 {
		t.perPageOptions = sizes
		t.defaultPerPage = sizes[0]
	}

	return t
}

// Pagination sets how the table pages: table.LengthAware (the default) or
// table.Simple.
func (t *Table[T]) Pagination(mode wire.Pagination) *Table[T] {
	t.pagination = mode

	return t
}

// Poll reloads the table's rows every d while the page is open.
func (t *Table[T]) Poll(d time.Duration) *Table[T] {
	t.poll = d

	return t
}

// PersistInSession keeps the table's state, such as its filters, sort
// and tab, in the session, and restores it when the user comes back to the
// page with no table parameters in the URL. The search isn't kept: coming
// back opens the whole list, not one an old search left nearly empty.
// PersistSearchInSession keeps it too.
func (t *Table[T]) PersistInSession() *Table[T] {
	t.persist = true

	return t
}

// PersistSearchInSession keeps the table's searches in the session with
// the rest of its state; it implies PersistInSession.
func (t *Table[T]) PersistSearchInSession() *Table[T] {
	t.persist, t.persistSearch = true, true

	return t
}

// EmptyState sets what the table shows when it has no rows. icon may be
// empty.
func (t *Table[T]) EmptyState(heading, description lang.Text, i icon.Icon) *Table[T] {
	t.empty = wire.TableEmptyState{Heading: string(heading), Description: string(description), Icon: string(i)}

	return t
}

// RecordActions sets the actions shown on each row.
func (t *Table[T]) RecordActions(as ...*action.RecordAction[T]) *Table[T] {
	t.recordActions = as

	return t
}

// HeaderActions sets the actions shown above the table.
func (t *Table[T]) HeaderActions(as ...*action.Action) *Table[T] {
	t.headerActions = as

	return t
}

// BulkActions sets the actions the user can run on selected rows. A table
// with bulk actions shows a checkbox on each row.
func (t *Table[T]) BulkActions(as ...*action.BulkAction[T]) *Table[T] {
	t.bulkActions = as

	return t
}

// ReadOnly drops the table's header and bulk actions, and the record
// actions that change records, keeping those that only show one, such as
// View. Relation managers are read-only on view pages.
func (t *Table[T]) ReadOnly() {
	t.headerActions = nil
	t.bulkActions = nil
	t.recordActions = slices.DeleteFunc(t.recordActions, func(a *action.RecordAction[T]) bool {
		return !action.ViewOnly(a)
	})
}

// ID returns the table's ID.
func (t *Table[T]) ID() string { return t.id }

// NodeID returns the ID of the table's node, such as "table.main".
func (t *Table[T]) NodeID() string { return "table." + t.id }

// SetParamPrefix prefixes the table's query-string parameters, such as
// "comments_" for a relation manager's table, so it keeps its state apart
// from the page's other tables. Parse reads the parameters without it:
// pass it values from Unprefixed.
func (t *Table[T]) SetParamPrefix(prefix string) { t.paramPrefix = prefix }

// DeclaredActions reports whether the definition gave the table record,
// header and bulk actions.
func (t *Table[T]) DeclaredActions() (record, header, bulk bool) {
	return len(t.recordActions) > 0, len(t.headerActions) > 0, len(t.bulkActions) > 0
}

// Persists reports whether the table keeps its state in the session.
func (t *Table[T]) Persists() bool { return t.persist }

// Persisted returns the table's parameters in values as the session keeps
// them: without the searches, unless PersistSearchInSession is set.
func (t *Table[T]) Persisted(values url.Values) url.Values {
	out := Params(values)
	if t.persistSearch {
		return out
	}
	for key := range out {
		if key == "search" || strings.HasPrefix(key, "search_cols[") {
			delete(out, key)
		}
	}

	return out
}

// HasTabBadges reports whether any tab shows a count.
func (t *Table[T]) HasTabBadges() bool {
	return slices.ContainsFunc(t.tabs, func(tb *Tab[T]) bool { return tb.badge })
}

// Check reports mistakes in the table: columns and filters that the record
// type does not have, sorting or searching on computed columns, and
// duplicate names.
func (t *Table[T]) Check(fields *data.FieldMap) error {
	var errs []error
	seen := map[string]bool{}
	for _, col := range t.columns {
		c := col.common()
		if seen[c.name] {
			errs = append(errs, fmt.Errorf("table %q has two columns named %q", t.id, c.name))
		}
		seen[c.name] = true
		_, isField := fields.Field(c.name)
		switch {
		case c.count != "":
			if c.search != (searchMode{}) {
				errs = append(errs, fmt.Errorf("table %q: the count column %q can't be searched", t.id, c.name))
			}
			if r, ok := fields.Relation(c.count); !ok || r.Count == "" {
				errs = append(errs, fmt.Errorf("table %q: Count(%q) needs a relationship %q on %s and a field for its count, such as %sCount *int `json:\"%s_count,omitzero\" model:\"count\"`", t.id, c.count, c.count, fields.Type(), fieldName(c.count), c.count))
			}
		case strings.Contains(c.name, "."):
			col, err := fields.Resolve(c.name)
			if err != nil {
				errs = append(errs, fmt.Errorf("table %q: column %q: %w", t.id, c.name, err))
				break
			}
			if c.sortable {
				if _, err := sortRelation(col); err != nil {
					errs = append(errs, fmt.Errorf("table %q: column %q can't be sortable: %w", t.id, c.name, err))
				}
			}
		case !isField && !c.computed:
			errs = append(errs, fmt.Errorf("table %q: %s has no field with JSON name %q; a computed column needs FormatUsing, IconUsing or ImageUsing", t.id, fields.Type(), c.name))
		case !isField && (c.sortable || c.search != searchMode{}):
			errs = append(errs, fmt.Errorf("table %q: column %q is not a field of %s, so it can't be sorted or searched", t.id, c.name, fields.Type()))
		}
	}
	if sort := strings.TrimPrefix(t.defaultSort, "-"); sort != "" {
		if _, ok := fields.Field(sort); !ok {
			errs = append(errs, fmt.Errorf("table %q: default sort %q is not a field of %s", t.id, sort, fields.Type()))
		}
	}
	filters := map[string]bool{}
	for _, f := range t.filters {
		if filters[f.Name()] {
			errs = append(errs, fmt.Errorf("table %q has two filters named %q", t.id, f.Name()))
		}
		filters[f.Name()] = true
		if err := f.check(fields); err != nil {
			errs = append(errs, fmt.Errorf("table %q: %w", t.id, err))
		}
	}
	tabs := map[string]bool{}
	for _, tb := range t.tabs {
		if tb.id == "" || tabs[tb.id] {
			errs = append(errs, fmt.Errorf("table %q: tab IDs must be unique and not empty; %q is not", t.id, tb.id))
		}
		tabs[tb.id] = true
	}
	errs = append(errs, t.checkGroups(fields)...)
	errs = append(errs, t.checkSummaries(fields)...)
	if err := t.checkReorder(fields); err != nil {
		errs = append(errs, err)
	}
	if t.pagination != LengthAware && t.pagination != Simple {
		errs = append(errs, fmt.Errorf("table %q: unknown pagination %q", t.id, t.pagination))
	}
	names := map[string]bool{}
	check := func(place string, a action.Any) {
		if names[place+a.Name()] {
			errs = append(errs, fmt.Errorf("table %q has two %s actions named %q", t.id, place, a.Name()))
		}
		names[place+a.Name()] = true
		if err := action.Check(a); err != nil {
			errs = append(errs, fmt.Errorf("table %q: %s %w", t.id, place, err))
		}
		if job, ok := action.QueuedJob(a); ok {
			if e, ok := ExporterOf[T](job); ok {
				if err := e.check(a.Name()); err != nil {
					errs = append(errs, fmt.Errorf("table %q: %s %w", t.id, place, err))
				}
			}
		}
	}
	for _, a := range t.recordActions {
		check("record", a)
	}
	for _, a := range t.headerActions {
		check("header", a)
	}
	for _, a := range t.bulkActions {
		check("bulk", a)
	}

	return errors.Join(errs...)
}

// ErrBadQuery is returned for a table query that names a column, filter or
// tab the table does not allow, which answers 400 Bad Request.
type ErrBadQuery struct{ Message string }

func (e *ErrBadQuery) Error() string   { return e.Message }
func (e *ErrBadQuery) StatusCode() int { return http.StatusBadRequest }

// bad returns an *ErrBadQuery with the message key, in the locale of ctx.
func bad(ctx context.Context, key string, args ...lang.Args) error {
	return &ErrBadQuery{Message: lang.T(ctx, "tables.errors."+key, args...)}
}

// Parse reads the table's state from a URL query (subsystems/tables.md,
// "URL state"). Every column, filter and tab it names must be declared on
// the table, with the matching capability, so no other name ever reaches
// the database; anything else is an *ErrBadQuery. Messages and filter
// indicators are in the locale of ctx.
func (t *Table[T]) Parse(ctx context.Context, values url.Values, fields *data.FieldMap) (data.Query, wire.TableState, error) {
	state := wire.TableState{
		Page:          1,
		PerPage:       t.defaultPerPage,
		SearchColumns: map[string]string{},
		Filters:       map[string]any{},
		Columns:       []string{},
		Hidden:        []string{},
		Indicators:    []wire.FilterIndicator{},
	}
	if page, err := strconv.Atoi(values.Get("page")); err == nil && page > 0 {
		state.Page = page
	}
	if perPage, err := strconv.Atoi(values.Get("per_page")); err == nil && slices.Contains(t.perPageOptions, perPage) {
		state.PerPage = perPage
	}
	q := data.Query{Page: state.Page, PerPage: state.PerPage, Simple: t.pagination == Simple, Columns: map[string]string{}, Filters: map[string]any{}}

	// Sort.
	sort, fromURL := values.Get("sort"), true
	if sort == "" {
		sort, fromURL = t.defaultSort, false
	}
	if sort != "" {
		name, desc := strings.TrimPrefix(sort, "-"), strings.HasPrefix(sort, "-")
		col, ok := t.column(name)
		if fromURL && (!ok || !col.common().sortable) {
			return q, state, bad(ctx, "sort", lang.Args{"column": name})
		}
		order, err := sortOf(col, ok, name, fields)
		if err != nil {
			return q, state, bad(ctx, "sort", lang.Args{"column": name})
		}
		order.Desc = desc
		q.Sort = []data.Sort{order}
		if fromURL {
			state.Sort = sort
		}
	}

	// Search.
	search := strings.TrimSpace(values.Get("search"))
	if utf8.RuneCountInString(search) > maxSearch {
		return q, state, bad(ctx, "search-too-long", lang.Args{"max": maxSearch})
	}
	if search != "" && !t.searchable() {
		return q, state, bad(ctx, "not-searchable")
	}
	state.Search, q.Search = search, search
	columns, ok := nested(values, "search_cols")
	if !ok {
		return q, state, bad(ctx, "column-search-malformed")
	}
	for name, raw := range columns {
		term, ok := raw.(string)
		col, found := t.column(name)
		if !ok || !found || !col.common().search.individual {
			return q, state, bad(ctx, "column-not-searchable", lang.Args{"column": name})
		}
		if term = strings.TrimSpace(term); term == "" {
			continue
		}
		if utf8.RuneCountInString(term) > maxSearch {
			return q, state, bad(ctx, "search-too-long", lang.Args{"max": maxSearch})
		}
		state.SearchColumns[name], q.Columns[name] = term, term
	}

	// Filters.
	filters, ok := nested(values, "filters")
	if !ok {
		return q, state, bad(ctx, "filters-malformed")
	}
	for name, raw := range filters {
		f, found := t.filter(name)
		if !found {
			return q, state, bad(ctx, "no-filter", lang.Args{"filter": name})
		}
		value, active, err := f.decode(ctx, raw)
		if err != nil {
			return q, state, bad(ctx, "filter-invalid", lang.Args{"filter": name})
		}
		if active {
			q.Filters[name], state.Filters[name] = value, value
		}
	}
	for _, f := range t.filters {
		if value, ok := q.Filters[f.Name()]; ok {
			state.Indicators = append(state.Indicators, f.indicators(ctx, value)...)
		}
	}

	// Tab.
	if len(t.tabs) > 0 {
		tab := values.Get("tab")
		if tab == "" {
			tab = t.tabs[0].id
		}
		if _, ok := t.tab(tab); !ok {
			return q, state, bad(ctx, "no-tab", lang.Args{"tab": tab})
		}
		state.Tab, q.Scopes = tab, []string{tab}
	}

	// Group, then reordering, which needs the rest of the state.
	if err := t.parseGroup(ctx, values.Get("group"), fields, &state, &q); err != nil {
		return q, state, err
	}
	if err := t.parseReorder(ctx, values.Get("reorder"), fields, &state, &q); err != nil {
		return q, state, err
	}

	// Column visibility.
	changes := map[string]bool{}
	if cols := values.Get("cols"); cols != "" {
		for change := range strings.SplitSeq(cols, ",") {
			name := strings.TrimPrefix(change, "-")
			col, ok := t.column(name)
			if !ok || !col.common().toggleable {
				return q, state, bad(ctx, "column-not-toggleable", lang.Args{"column": name})
			}
			changes[name] = !strings.HasPrefix(change, "-")
			state.Columns = append(state.Columns, change)
		}
	}
	for _, col := range t.columns {
		c := col.common()
		shown, changed := changes[c.name]
		if !changed {
			shown = !c.hiddenByDefault
		}
		if !shown {
			state.Hidden = append(state.Hidden, c.name)
		}
	}

	return q, state, nil
}

// Apply narrows b to the records q asks for: the active tab, the filters and
// the search. Sorting and paging are the source's (data.Models.ListFrom).
// Each tab's and filter's conditions go through Scope, in parentheses, so
// an OrWhere in one can't widen the resource's or the tenant's scope.
func (t *Table[T]) Apply(c Context, fields *data.FieldMap, q data.Query, b *model.Builder[T]) *model.Builder[T] {
	for _, id := range q.Scopes {
		if tb, ok := t.tab(id); ok && tb.query != nil {
			b = b.Scope(func(b *model.Builder[T]) *model.Builder[T] { return tb.query(c, b) })
		}
	}
	for _, f := range t.filters {
		if state, ok := q.Filters[f.Name()]; ok {
			b = b.Scope(func(b *model.Builder[T]) *model.Builder[T] { return f.apply(c, b, state, fields) })
		}
	}
	if terms := strings.Fields(q.Search); len(terms) > 0 {
		var cols []data.Column
		for _, col := range t.columns {
			if c := col.common(); c.search.global {
				if resolved, err := fields.Resolve(c.name); err == nil {
					cols = append(cols, resolved)
				}
			}
		}
		// Every term must match some searchable column.
		for _, term := range terms {
			pattern := data.LikePattern(term, data.Contains)
			b = b.WhereGroup(func(g *model.Builder[T]) *model.Builder[T] {
				for _, col := range cols {
					if path := col.RelationPath(); path != "" {
						g = g.OrWhereRelation(path, col.Field.Column, "like", data.LikeValue(pattern))
						continue
					}
					g = data.WhereLike(c, g, fields, col.Field.Column, pattern, true, false)
				}
				return g
			})
		}
	}
	for _, col := range t.columns {
		name := col.common().name
		term, ok := q.Columns[name]
		if !ok {
			continue
		}
		resolved, err := fields.Resolve(name)
		if err != nil {
			continue
		}
		pattern := data.LikePattern(term, data.Contains)
		if path := resolved.RelationPath(); path != "" {
			b = b.WhereRelation(path, resolved.Field.Column, "like", data.LikeValue(pattern))
			continue
		}
		b = data.WhereLike(c, b, fields, resolved.Field.Column, pattern, false, false)
	}

	return t.EagerLoad(b)
}

// EagerLoad adds to b the relationships the table's columns read, so each
// is loaded with one query for the whole page, and the counts its Count
// columns show (ADR-006).
func (t *Table[T]) EagerLoad(b *model.Builder[T]) *model.Builder[T] {
	var with, counts []string
	for _, col := range t.columns {
		c := col.common()
		switch {
		case c.count != "":
			if !slices.Contains(counts, c.count) {
				counts = append(counts, c.count)
			}
		case strings.Contains(c.name, "."):
			path := c.name[:strings.LastIndexByte(c.name, '.')]
			if !slices.Contains(with, path) {
				with = append(with, path)
			}
		}
	}
	if len(with) > 0 {
		b = b.With(with...)
	}
	if len(counts) > 0 {
		b = b.WithCount(counts...)
	}

	return b
}

// sortOf returns the order of the column named name: its own column, a
// belongs_to related model's column, or a relationship's count.
func sortOf[T any](col Column[T], declared bool, name string, fields *data.FieldMap) (data.Sort, error) {
	if declared && col.common().count != "" {
		return data.Sort{Relation: col.common().count, Count: true}, nil
	}
	resolved, err := fields.Resolve(name)
	if err != nil {
		return data.Sort{}, err
	}
	if len(resolved.Relations) == 0 {
		return data.Sort{Column: resolved.Field.Column}, nil
	}
	r, err := sortRelation(resolved)
	if err != nil {
		return data.Sort{}, err
	}

	return data.Sort{Column: resolved.Field.Column, Relation: r.Name}, nil
}

// sortRelation returns the relationship a relation column sorts through:
// one unscoped belongs_to relationship.
func sortRelation(col data.Column) (*data.Relation, error) {
	if len(col.Relations) != 1 {
		return nil, fmt.Errorf("only a column of a belongs_to relationship, such as \"author.name\", can be sorted")
	}
	r := col.Relations[0]
	if _, err := r.SortSubquery(col.Field.Column); err != nil {
		return nil, err
	}

	return r, nil
}

// fieldName returns a relationship's field name, such as "Comments" for
// "comments", for messages.
func fieldName(relation string) string {
	var b strings.Builder
	for word := range strings.SplitSeq(relation, "_") {
		if word != "" {
			b.WriteString(strings.ToUpper(word[:1]) + word[1:])
		}
	}

	return b.String()
}

// TabCounts counts the records of each tab that shows a count badge. Only
// the tabs' queries apply, not the filters or the search.
func (t *Table[T]) TabCounts(c Context, base func() *model.Builder[T]) (map[string]int, error) {
	counts := map[string]int{}
	for _, tb := range t.tabs {
		if !tb.badge {
			continue
		}
		b := base()
		if tb.query != nil {
			b = b.Scope(func(b *model.Builder[T]) *model.Builder[T] { return tb.query(c, b) })
		}
		n, err := b.Count(c)
		if err != nil {
			return nil, err
		}
		counts[tb.id] = n
	}

	return counts, nil
}

// Node renders the table's structure: its columns, its filters and the
// actions the user may see.
func (t *Table[T]) Node(c Context, env action.Env[T]) (wire.Node, error) {
	id := t.NodeID()
	columns := make([]wire.Node, len(t.columns))
	for i, col := range t.columns {
		columns[i] = col.Node(id + ".column")
	}
	filters := make([]wire.Node, 0, len(t.filters))
	sc := schema.Context{Context: c}
	for _, f := range t.filters {
		node, err := f.node(sc, id+".filter")
		if err != nil {
			return wire.Node{}, err
		}
		filters = append(filters, node)
	}
	records := make([]wire.Node, len(t.recordActions))
	for i, a := range t.recordActions {
		records[i] = a.Node(schema.ChildID(id+".record", a.Name()), env)
	}
	ac := action.NewContext(c, nil)
	header := []wire.Node{}
	for _, a := range t.headerActions {
		if node, ok := a.Node(ac, schema.ChildID(id+".header", a.Name()), env); ok {
			header = append(header, node)
		}
	}
	bulk := []wire.Node{}
	for _, a := range t.bulkActions {
		if node, ok := a.Node(ac, schema.ChildID(id+".bulk", a.Name()), env); ok {
			bulk = append(bulk, node)
		}
	}
	tabs := make([]wire.TableTab, len(t.tabs))
	for i, tb := range t.tabs {
		tabs[i] = tb.wire()
	}

	return wire.Node{
		ID:   id,
		Type: "table",
		Props: wire.TableProps{
			TableID:        t.id,
			PerPageOptions: t.perPageOptions,
			Pagination:     t.pagination,
			Searchable:     t.searchable(),
			Selectable:     len(bulk) > 0,
			PollMS:         int(t.poll.Milliseconds()),
			Persist:        t.persist,
			EmptyState:     t.empty,
			Tabs:           tabs,
			ParamPrefix:    t.paramPrefix,
			Groups:         t.groupOptions(),
			DefaultGroup:   t.defaultGroup,
			Summaries:      t.HasSummaries(),
		},
		Children: columns,
		Slots: map[string][]wire.Node{
			"filters":       filters,
			"recordActions": records,
			"headerActions": header,
			"bulkActions":   bulk,
		},
	}, nil
}

// Rows formats a page of records as the table's data prop. Hidden columns
// get no cells.
func (t *Table[T]) Rows(ctx context.Context, env action.Env[T], key func(T) string, page data.Page[T], state wire.TableState) (wire.TableData, error) {
	rows := make([]wire.Row, 0, len(page.Items))
	group, grouped := t.activeGroup(state)
	groups := []wire.RowGroup{}
	for _, rec := range page.Items {
		raw, err := encode(rec)
		if err != nil {
			return wire.TableData{}, err
		}
		row := wire.Row{Key: key(rec), Cells: map[string]wire.Cell{}, Actions: map[string]wire.RowAction{}}
		if env != nil {
			row.Title = env.RecordTitle(rec)
		}
		if grouped && !state.Reordering {
			pg := group.groupOf(raw)
			row.Group = groupKey(pg)
			if !slices.ContainsFunc(groups, func(g wire.RowGroup) bool { return g.Key == row.Group }) {
				rg := wire.RowGroup{Key: row.Group, Title: t.groupTitle(ctx, group, rec, raw, pg), Count: -1}
				if group.description != nil {
					rg.Description = group.description(rec)
				}
				groups = append(groups, rg)
			}
		}
		for _, c := range t.columns {
			if !slices.Contains(state.Hidden, c.Name()) {
				row.Cells[c.Name()] = c.Cell(ctx, rec, raw)
			}
		}
		for _, a := range t.recordActions {
			if state, ok := a.Row(ctx, env, rec); ok {
				row.Actions[a.Name()] = state
			}
		}
		rows = append(rows, row)
	}

	meta := wire.TableMeta{Page: page.Page, PerPage: page.PerPage, Total: page.Total, LastPage: -1, HasMore: page.HasMore}
	if page.Total >= 0 && page.PerPage > 0 {
		meta.LastPage = max(1, (page.Total+page.PerPage-1)/page.PerPage)
	}
	if len(rows) > 0 {
		meta.From = (page.Page-1)*page.PerPage + 1
		meta.To = meta.From + len(rows) - 1
	}

	return wire.TableData{Rows: rows, Meta: meta, State: state, Groups: groups}, nil
}

// groupKey is a group's key as rows name it; the null group's is "\x00".
func groupKey(pg PageGroup) string {
	if pg.Null {
		return "\x00"
	}

	return pg.Key
}

// GroupKey returns the key rows name the group pg by in TableData.
func GroupKey(pg PageGroup) string { return groupKey(pg) }

// FindRecordAction returns the record action whose node ID is id, such as
// "table.main.record.delete".
func (t *Table[T]) FindRecordAction(id string) (*action.RecordAction[T], bool) {
	return find(t.recordActions, t.NodeID()+".record.", id)
}

// FindHeaderAction returns the header action whose node ID is id, such as
// "table.main.header.export".
func (t *Table[T]) FindHeaderAction(id string) (*action.Action, bool) {
	return find(t.headerActions, t.NodeID()+".header.", id)
}

// FindBulkAction returns the bulk action whose node ID is id, such as
// "table.main.bulk.delete".
func (t *Table[T]) FindBulkAction(id string) (*action.BulkAction[T], bool) {
	return find(t.bulkActions, t.NodeID()+".bulk.", id)
}

func find[A interface{ Name() string }](as []A, prefix, id string) (A, bool) {
	var zero A
	name, ok := strings.CutPrefix(id, prefix)
	if !ok {
		return zero, false
	}
	for _, a := range as {
		if a.Name() == name {
			return a, true
		}
	}

	return zero, false
}

func (t *Table[T]) column(name string) (Column[T], bool) {
	i := slices.IndexFunc(t.columns, func(c Column[T]) bool { return c.Name() == name })
	if i < 0 {
		return nil, false
	}

	return t.columns[i], true
}

func (t *Table[T]) filter(name string) (Filter[T], bool) {
	i := slices.IndexFunc(t.filters, func(f Filter[T]) bool { return f.Name() == name })
	if i < 0 {
		return nil, false
	}

	return t.filters[i], true
}

func (t *Table[T]) tab(id string) (*Tab[T], bool) {
	i := slices.IndexFunc(t.tabs, func(tb *Tab[T]) bool { return tb.id == id })
	if i < 0 {
		return nil, false
	}

	return t.tabs[i], true
}

func (t *Table[T]) searchable() bool {
	return slices.ContainsFunc(t.columns, func(c Column[T]) bool { return c.common().search.global })
}

func encode(rec any) (map[string]any, error) {
	encoded, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	err = json.Unmarshal(encoded, &raw)

	return raw, err
}

// Requires lists what the table asks of its source: the columns it sorts
// by (with the default sort) and searches in, its filters and its tabs. A
// custom source that implements data.Capabilities is checked against it at
// startup.
func (t *Table[T]) Requires() data.Supports {
	var s data.Supports
	add := func(list *[]string, name string) {
		if !slices.Contains(*list, name) {
			*list = append(*list, name)
		}
	}
	for _, col := range t.columns {
		c := col.common()
		if c.sortable {
			add(&s.Sorts, c.name)
		}
		if c.search != (searchMode{}) {
			add(&s.Searches, c.name)
		}
	}
	if sort := strings.TrimPrefix(t.defaultSort, "-"); sort != "" {
		add(&s.Sorts, sort)
	}
	for _, f := range t.filters {
		add(&s.Filters, f.Name())
	}
	for _, tb := range t.tabs {
		add(&s.Scopes, tb.id)
	}
	for _, g := range t.groups {
		add(&s.Groups, g.name)
	}
	for _, col := range t.columns {
		if c := col.common(); len(c.summaries) > 0 {
			add(&s.Summaries, c.name)
		}
	}
	if t.reorder != "" {
		add(&s.Sorts, t.reorder)
	}

	return s
}

// HasQuery reports whether a tab or a custom filter narrows the records
// with a model query, which only a model source runs.
func (t *Table[T]) HasQuery() bool {
	for _, tb := range t.tabs {
		if tb.query != nil {
			return true
		}
	}
	for _, f := range t.filters {
		if cf, ok := f.(*CustomFilter[T]); ok && cf.query != nil {
			return true
		}
	}

	return false
}

// ExposeToWidgets passes the list's current query to the list page's
// header widgets, which read it with resource.QueryFor or
// resource.TableQuery, and reloads them whenever the table changes, so
// their figures follow the search, filters and tab.
func (t *Table[T]) ExposeToWidgets() *Table[T] {
	t.exposed = true

	return t
}

// ExposesToWidgets reports whether ExposeToWidgets was called.
func (t *Table[T]) ExposesToWidgets() bool { return t.exposed }

// ColumnNodes renders the table's column headers alone, without a
// request, for tungsten:doctor's inventory of node types. Nodes of the
// types "filter.query-builder", "table.groups", "table.summaries" and
// "table.reorder" stand for the features opt-in registry items render.
func (t *Table[T]) ColumnNodes() []wire.Node {
	nodes := make([]wire.Node, len(t.columns))
	for i, col := range t.columns {
		nodes[i] = col.Node(t.NodeID() + ".column")
	}
	for _, f := range t.filters {
		if _, ok := f.(*QueryBuilderFilter[T]); ok {
			nodes = append(nodes, wire.Node{Type: "filter.query-builder"})
			break
		}
	}
	if len(t.groups) > 0 {
		nodes = append(nodes, wire.Node{Type: "table.groups"})
	}
	if t.HasSummaries() {
		nodes = append(nodes, wire.Node{Type: "table.summaries"})
	}
	if t.reorder != "" {
		nodes = append(nodes, wire.Node{Type: "table.reorder"})
	}

	return nodes
}
