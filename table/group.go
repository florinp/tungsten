package table

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// noGroup is the "group" parameter that turns the default group off.
const noGroup = "none"

// Group returns a way to group the table's rows: by the field column, such
// as "status", or by a belongs_to relationship's column, such as
// "author.name". Pass it to Groups.
func (t *Table[T]) Group(column string) *Group[T] {
	return &Group[T]{name: column}
}

// Group groups a table's rows by a column: rows with the same value come
// together under a header that names the value and counts its records.
// Groups render with the table-grouping registry item.
type Group[T any] struct {
	name        string
	label       lang.Text
	date        bool
	title       func(rec T) string
	description func(rec T) string
}

// Label sets the group's name in the group menu. The default is the column
// in words.
func (g *Group[T]) Label(label lang.Text) *Group[T] {
	g.label = label

	return g
}

// Date groups a time column by its day, such as "Dec 3, 2026", in UTC.
func (g *Group[T]) Date() *Group[T] {
	g.date = true

	return g
}

// TitleUsing sets each group's title from one of its records. The default
// is the text of the table's column of the same name, or else the value.
func (g *Group[T]) TitleUsing(fn func(rec T) string) *Group[T] {
	g.title = fn

	return g
}

// DescriptionUsing sets a line of smaller text under each group's title,
// from one of its records.
func (g *Group[T]) DescriptionUsing(fn func(rec T) string) *Group[T] {
	g.description = fn

	return g
}

func (g *Group[T]) labelText() lang.Text {
	if g.label != "" {
		return g.label
	}

	return lang.Text(schema.Headline(g.name))
}

// Groups sets the ways the user may group the table's rows, picked in a
// menu above the table and kept in the "group" parameter. The rows are
// ordered by the group first, so a group's rows come together and run on
// across pages.
func (t *Table[T]) Groups(gs ...*Group[T]) *Table[T] {
	t.groups = gs

	return t
}

// DefaultGroup groups the rows by the group named name unless the user
// picks another, or none.
func (t *Table[T]) DefaultGroup(name string) *Table[T] {
	t.defaultGroup = name

	return t
}

func (t *Table[T]) group(name string) (*Group[T], bool) {
	i := slices.IndexFunc(t.groups, func(g *Group[T]) bool { return g.name == name })
	if i < 0 {
		return nil, false
	}

	return t.groups[i], true
}

// checkGroups reports groups on columns T lacks, and a default group the
// table doesn't declare.
func (t *Table[T]) checkGroups(fields *data.FieldMap) []error {
	var errs []error
	seen := map[string]bool{}
	for _, g := range t.groups {
		if seen[g.name] || g.name == noGroup {
			errs = append(errs, fmt.Errorf("table %q: group names must be unique and not %q; %q is not", t.id, noGroup, g.name))
		}
		seen[g.name] = true
		col, err := fields.Resolve(g.name)
		if err != nil {
			errs = append(errs, fmt.Errorf("table %q: group %q: %w", t.id, g.name, err))
			continue
		}
		if len(col.Relations) > 0 {
			if _, err := sortRelation(col); err != nil {
				errs = append(errs, fmt.Errorf("table %q: group %q: %w", t.id, g.name, err))
			}
		}
	}
	if t.defaultGroup != "" {
		if _, ok := t.group(t.defaultGroup); !ok {
			errs = append(errs, fmt.Errorf("table %q: the default group %q is not one of its groups", t.id, t.defaultGroup))
		}
	}

	return errs
}

// parseGroup reads the "group" parameter: a group name, with "-" before it
// for descending groups, "none", or "" for the default group.
func (t *Table[T]) parseGroup(ctx context.Context, raw string, fields *data.FieldMap, state *wire.TableState, q *data.Query) error {
	if raw != "" && len(t.groups) == 0 || raw == noGroup && t.defaultGroup == "" {
		return bad(ctx, "no-group", lang.Args{"group": raw})
	}
	state.Group = raw
	name, desc := strings.TrimPrefix(raw, "-"), strings.HasPrefix(raw, "-")
	switch {
	case raw == noGroup:
		return nil
	case raw == "":
		name = t.defaultGroup
	}
	if name == "" {
		return nil
	}
	g, ok := t.group(name)
	if !ok {
		return bad(ctx, "no-group", lang.Args{"group": name})
	}
	col, err := fields.Resolve(g.name)
	if err != nil {
		return bad(ctx, "no-group", lang.Args{"group": name})
	}
	q.Group = &data.Group{Column: col.Field.Column, Desc: desc}
	if len(col.Relations) > 0 {
		q.Group.Relation = col.Relations[0].Name
	}

	return nil
}

// activeGroup returns the group a parsed state groups by.
func (t *Table[T]) activeGroup(state wire.TableState) (*Group[T], bool) {
	switch state.Group {
	case noGroup:
		return nil, false
	case "":
		return t.group(t.defaultGroup)
	}

	return t.group(strings.TrimPrefix(state.Group, "-"))
}

// PageGroup is a group of rows on a page: its key, the value its records
// share, and whether that value is null.
type PageGroup struct {
	Key   string
	Value any
	Null  bool
}

// groupOf returns the group of a record encoded as raw: the column's
// value, or its day for a date group.
func (g *Group[T]) groupOf(raw map[string]any) PageGroup {
	value := pluck(raw, g.name)
	if value == nil {
		return PageGroup{Null: true}
	}
	if g.date {
		if at, ok := parseTime(value); ok {
			day := at.UTC().Format(time.DateOnly)
			return PageGroup{Key: day, Value: day}
		}
	}
	switch v := value.(type) {
	case string:
		return PageGroup{Key: v, Value: v}
	case bool:
		return PageGroup{Key: strconv.FormatBool(v), Value: v}
	case float64:
		return PageGroup{Key: strconv.FormatFloat(v, 'f', -1, 64), Value: v}
	}

	return PageGroup{Key: fmt.Sprint(value), Value: value}
}

// groupTitle returns the title of a group whose first record on the page
// is rec.
func (t *Table[T]) groupTitle(ctx context.Context, g *Group[T], rec T, raw map[string]any, pg PageGroup) string {
	switch {
	case g.title != nil:
		return g.title(rec)
	case pg.Null:
		return lang.T(ctx, "tables.groups.none")
	case g.date:
		if day, err := time.Parse(time.DateOnly, pg.Key); err == nil {
			return day.Format(dayLayout)
		}
	}
	if col, ok := t.column(g.name); ok {
		if cell := col.Cell(ctx, rec, raw); cell.Text != "" {
			return cell.Text
		}
	}

	return text(ctx, pg.Value)
}

// PageGroups returns the groups of a page's records, in order, when the
// state groups the rows.
func (t *Table[T]) PageGroups(state wire.TableState, items []T) ([]PageGroup, error) {
	g, ok := t.activeGroup(state)
	if !ok {
		return nil, nil
	}
	var out []PageGroup
	for _, rec := range items {
		raw, err := encode(rec)
		if err != nil {
			return nil, err
		}
		pg := g.groupOf(raw)
		if !slices.ContainsFunc(out, func(o PageGroup) bool { return o.Key == pg.Key && o.Null == pg.Null }) {
			out = append(out, pg)
		}
	}

	return out, nil
}

// GroupScope narrows b to the records of the group pg, for the group's
// count and summaries.
func (t *Table[T]) GroupScope(state wire.TableState, fields *data.FieldMap, b *model.Builder[T], pg PageGroup) *model.Builder[T] {
	g, ok := t.activeGroup(state)
	if !ok {
		return b
	}
	col, err := fields.Resolve(g.name)
	if err != nil {
		return b
	}
	if path := col.RelationPath(); path != "" {
		if pg.Null {
			return b.DoesntHave(path)
		}
		return b.WhereRelation(path, col.Field.Column, "=", pg.Value)
	}
	switch {
	case pg.Null:
		return b.WhereNull(col.Field.Column)
	case g.date:
		return b.WhereDate(col.Field.Column, "=", pg.Value)
	}

	return b.WhereEq(col.Field.Column, pg.Value)
}

func (t *Table[T]) groupOptions() []wire.TableGroupOption {
	options := make([]wire.TableGroupOption, len(t.groups))
	for i, g := range t.groups {
		options[i] = wire.TableGroupOption{Name: g.name, Label: string(g.labelText())}
	}

	return options
}
