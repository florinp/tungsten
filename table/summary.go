package table

import (
	"context"
	"fmt"
	"math"
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/number"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/wire"
)

// Summarizer summarizes a column's values under the table: for the page's
// rows, for every matching record, and for each group. Summaries are
// computed in SQL through the table's source and render with the
// table-summaries registry item.
type Summarizer struct {
	kind     string
	label    lang.Text
	decimals int
	money    string
}

// Sum adds up the column's values.
func Sum() *Summarizer { return &Summarizer{kind: "sum", decimals: -1} }

// Average averages the column's values, to two decimals unless Decimals
// says otherwise.
func Average() *Summarizer { return &Summarizer{kind: "average", decimals: -1} }

// Count counts the records whose column has a value.
func Count() *Summarizer { return &Summarizer{kind: "count", decimals: 0} }

// Range shows the column's lowest and highest values. A date column's are
// shown in its format.
func Range() *Summarizer { return &Summarizer{kind: "range", decimals: -1} }

// Label sets the summary's label. The default names the summary, such as
// "Sum".
func (s *Summarizer) Label(label lang.Text) *Summarizer {
	s.label = label

	return s
}

// Decimals shows numbers with n decimal places.
func (s *Summarizer) Decimals(n int) *Summarizer {
	s.decimals = n

	return s
}

// Money shows numbers as amounts of currency, such as "USD".
func (s *Summarizer) Money(currency string) *Summarizer {
	s.money = currency

	return s
}

// Summarize shows summaries of the column's values under the table, such
// as table.Sum() and table.Range(). The column must be a field of T.
func (b *ColumnBase[T, S]) Summarize(ss ...*Summarizer) S {
	b.c.summaries = ss

	return b.self
}

// aggregates returns the aggregates a summarizer of the column needs.
func (s *Summarizer) aggregates(column string) []data.Aggregate {
	switch s.kind {
	case "sum":
		return []data.Aggregate{{Func: data.Sum, Column: column}}
	case "average":
		return []data.Aggregate{{Func: data.Avg, Column: column}}
	case "count":
		return []data.Aggregate{{Func: data.Count, Column: column}}
	}

	return []data.Aggregate{{Func: data.Min, Column: column}, {Func: data.Max, Column: column}}
}

// HasSummaries reports whether any column summarizes its values.
func (t *Table[T]) HasSummaries() bool {
	return slices.ContainsFunc(t.columns, func(c Column[T]) bool { return len(c.common().summaries) > 0 })
}

// Aggregates lists the aggregates the table's summaries need, each once,
// over its columns' database columns.
func (t *Table[T]) Aggregates(fields *data.FieldMap) []data.Aggregate {
	var out []data.Aggregate
	for _, col := range t.columns {
		c := col.common()
		field, ok := fields.Field(c.name)
		if !ok {
			continue
		}
		for _, s := range c.summaries {
			for _, a := range s.aggregates(field.Column) {
				if !slices.Contains(out, a) {
					out = append(out, a)
				}
			}
		}
	}

	return out
}

// FormatSummaries formats the values of the aggregates Aggregates listed,
// in the locale of ctx, by column name.
func (t *Table[T]) FormatSummaries(ctx context.Context, fields *data.FieldMap, aggs []data.Aggregate, values []any) map[string][]wire.SummaryValue {
	out := map[string][]wire.SummaryValue{}
	value := func(a data.Aggregate) any {
		if i := slices.Index(aggs, a); i >= 0 && i < len(values) {
			return values[i]
		}
		return nil
	}
	for _, col := range t.columns {
		c := col.common()
		field, ok := fields.Field(c.name)
		if !ok || len(c.summaries) == 0 {
			continue
		}
		layout := ""
		if tc, ok := col.(*TextColumn[T]); ok {
			layout = tc.layout
		}
		for _, s := range c.summaries {
			label := s.label
			if label == "" {
				label = lang.Key("tables.summaries." + s.kind)
			}
			as := s.aggregates(field.Column)
			var text string
			if s.kind == "range" {
				low, high := s.format(ctx, value(as[0]), layout), s.format(ctx, value(as[1]), layout)
				if low != "" || high != "" {
					text = low + " – " + high
				}
			} else {
				text = s.format(ctx, value(as[0]), layout)
			}
			out[c.name] = append(out[c.name], wire.SummaryValue{Label: label.Resolve(ctx), Text: text})
		}
	}

	return out
}

// format shows one aggregate's value.
func (s *Summarizer) format(ctx context.Context, v any, layout string) string {
	f, ok := v.(float64)
	if !ok {
		if v == nil {
			return ""
		}
		if layout != "" {
			if at, ok := parseTime(v); ok {
				return at.UTC().Format(layout)
			}
		}
		return text(ctx, v)
	}
	if s.money != "" {
		return number.Currency(f, s.money)
	}
	decimals := s.decimals
	if decimals < 0 {
		decimals = 0
		if s.kind == "average" || f != math.Trunc(f) {
			decimals = 2
		}
	}

	return number.Format(f, decimals)
}

// checkSummaries reports summaries of columns that aren't fields of T.
func (t *Table[T]) checkSummaries(fields *data.FieldMap) []error {
	var errs []error
	for _, col := range t.columns {
		c := col.common()
		if len(c.summaries) == 0 {
			continue
		}
		if _, ok := fields.Field(c.name); !ok || c.count != "" {
			errs = append(errs, fmt.Errorf("table %q: column %q can't be summarized: only a column of a field of %s can", t.id, c.name, fields.Type()))
		}
	}

	return errs
}

// AddModelExtras adds to d, a page of rows Rows formatted, the counts and
// summaries of its groups and the table's summaries, computed in SQL on a
// model source. matching returns the query of every record the table
// matches, without paging.
func (t *Table[T]) AddModelExtras(ctx context.Context, src *data.Models[T], matching func() *model.Builder[T], page data.Page[T], d *wire.TableData) error {
	if d.State.Reordering {
		return nil
	}
	fields := src.Fields()
	aggs := t.Aggregates(fields)
	if len(aggs) > 0 {
		all, err := src.Summarize(ctx, matching(), aggs)
		if err != nil {
			return err
		}
		d.Summaries = &wire.TableSummaries{All: t.FormatSummaries(ctx, fields, aggs, all)}
		if paged(page) {
			keys := make([]string, len(page.Items))
			for i, rec := range page.Items {
				keys[i] = src.Key(rec)
			}
			values, err := src.Summarize(ctx, src.WhereKeys(matching(), keys), aggs)
			if err != nil {
				return err
			}
			pageValues := t.FormatSummaries(ctx, fields, aggs, values)
			d.Summaries.Page = &pageValues
		}
	}
	if len(d.Groups) == 0 {
		return nil
	}
	groups, err := t.PageGroups(d.State, page.Items)
	if err != nil {
		return err
	}
	for _, pg := range groups {
		i := slices.IndexFunc(d.Groups, func(g wire.RowGroup) bool { return g.Key == groupKey(pg) })
		if i < 0 {
			continue
		}
		scoped := func() *model.Builder[T] { return t.GroupScope(d.State, fields, matching(), pg) }
		if d.Groups[i].Count, err = scoped().Count(ctx); err != nil {
			return err
		}
		if len(aggs) > 0 {
			values, err := src.Summarize(ctx, scoped(), aggs)
			if err != nil {
				return err
			}
			d.Groups[i].Summaries = t.FormatSummaries(ctx, fields, aggs, values)
		}
	}

	return nil
}

// AddSourceExtras adds the table's summaries to d, a page of rows Rows
// formatted, computed by a custom source. Its groups' counts stay unknown.
func (t *Table[T]) AddSourceExtras(ctx context.Context, src data.Source[T], fields *data.FieldMap, q data.Query, page data.Page[T], d *wire.TableData) error {
	aggs := t.Aggregates(fields)
	s, ok := src.(data.Summarizer)
	if d.State.Reordering || len(aggs) == 0 || !ok {
		return nil
	}
	all, err := s.Summarize(ctx, q, nil, aggs)
	if err != nil {
		return err
	}
	d.Summaries = &wire.TableSummaries{All: t.FormatSummaries(ctx, fields, aggs, all)}
	if paged(page) {
		keys := make([]string, len(page.Items))
		for i, rec := range page.Items {
			keys[i] = src.Key(rec)
		}
		values, err := s.Summarize(ctx, q, keys, aggs)
		if err != nil {
			return err
		}
		pageValues := t.FormatSummaries(ctx, fields, aggs, values)
		d.Summaries.Page = &pageValues
	}

	return nil
}

// paged reports whether the records run over more than one page, so the
// page's summaries differ from the summaries of them all.
func paged[T any](page data.Page[T]) bool {
	return page.Page > 1 || page.HasMore || page.Total > len(page.Items)
}
