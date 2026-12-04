package table

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Filter narrows a table's records. Filters are created through the
// table's methods, such as t.SelectFilter("status"), so their callbacks are
// typed by T. The browser sends a filter's state as filters[<name>] in the
// query string; the filter decodes it, and a state it can't decode answers
// 400 Bad Request.
type Filter[T any] interface {
	// Name is the filter's key in the table's filters state.
	Name() string
	node(c schema.Context, parent string) (wire.Node, error)
	// decode reads the filter's state from the query string, and reports
	// false for an inactive filter. It fails with errBadFilter.
	decode(ctx context.Context, raw any) (any, bool, error)
	apply(ctx context.Context, q *model.Builder[T], state any, fields *data.FieldMap) *model.Builder[T]
	indicators(ctx context.Context, state any) []wire.FilterIndicator
	check(fields *data.FieldMap) error
}

type filterCommon struct {
	name  string
	label lang.Text
	live  bool
}

func (f *filterCommon) props() wire.FilterProps {
	return wire.FilterProps{Name: f.name, Label: string(f.labelText()), Live: f.live}
}

func (f *filterCommon) labelText() lang.Text {
	if f.label != "" {
		return f.label
	}

	return lang.Text(schema.Headline(f.name))
}

// indicator returns a chip's label, such as "Status: Draft".
func (f *filterCommon) indicator(ctx context.Context, value string) string {
	return lang.T(ctx, "tables.filters.indicator", lang.Args{"label": f.labelText(), "value": value})
}

// checkColumn reports a filter on a column that is not a field of T.
func (f *filterCommon) checkColumn(fields *data.FieldMap) error {
	if _, ok := fields.Field(f.name); !ok {
		return fmt.Errorf("filter %q: %s has no field with JSON name %q", f.name, fields.Type(), f.name)
	}

	return nil
}

func (f *filterCommon) column(fields *data.FieldMap) string {
	field, _ := fields.Field(f.name)

	return field.Column
}

// errBadFilter is a filter state that can't be decoded; Parse reports it
// as an *ErrBadQuery naming the filter.
var errBadFilter = errors.New("table: invalid filter state")

// SelectFilter returns a filter that keeps the records whose field column
// holds the chosen option.
func (t *Table[T]) SelectFilter(column string) *SelectFilter[T] {
	return &SelectFilter[T]{filterCommon: filterCommon{name: column}}
}

// SelectFilter keeps the records whose column holds the chosen option, or
// one of the chosen options when Multiple is set.
type SelectFilter[T any] struct {
	filterCommon
	options     []form.Option
	multiple    bool
	placeholder lang.Text
}

// Name returns the filter's name, which is its column.
func (f *SelectFilter[T]) Name() string { return f.name }

// Label sets the filter's label. The default is the column in words.
func (f *SelectFilter[T]) Label(label lang.Text) *SelectFilter[T] {
	f.label = label

	return f
}

// Options sets the choices.
func (f *SelectFilter[T]) Options(options ...form.Option) *SelectFilter[T] {
	f.options = options

	return f
}

// Multiple lets the user choose several options; records holding any of
// them are kept.
func (f *SelectFilter[T]) Multiple() *SelectFilter[T] {
	f.multiple = true

	return f
}

// Placeholder sets the text shown when nothing is chosen.
func (f *SelectFilter[T]) Placeholder(text lang.Text) *SelectFilter[T] {
	f.placeholder = text

	return f
}

// Live applies the filter as soon as it changes.
func (f *SelectFilter[T]) Live() *SelectFilter[T] {
	f.live = true

	return f
}

func (f *SelectFilter[T]) node(_ schema.Context, parent string) (wire.Node, error) {
	options := make([]wire.Option, len(f.options))
	for i, o := range f.options {
		options[i] = wire.Option{Value: o.Value, Label: string(o.Label), Description: string(o.Description), Icon: string(o.Icon), Color: string(o.Color), Disabled: o.Disabled}
	}

	return wire.Node{
		ID:   schema.ChildID(parent, f.name),
		Type: "filter.select",
		Props: wire.SelectFilterProps{
			FilterProps: f.props(),
			Options:     options,
			Multiple:    f.multiple,
			Placeholder: string(cmp.Or(f.placeholder, lang.Key("tables.filters.all"))),
		},
	}, nil
}

func (f *SelectFilter[T]) decode(_ context.Context, raw any) (any, bool, error) {
	values, ok := stringList(raw)
	if !ok || !f.multiple && len(values) > 1 {
		return nil, false, errBadFilter
	}
	values = slices.DeleteFunc(values, func(v string) bool { return v == "" })
	for _, v := range values {
		if !slices.ContainsFunc(f.options, func(o form.Option) bool { return o.Value == v }) {
			return nil, false, errBadFilter
		}
	}
	switch {
	case len(values) == 0:
		return nil, false, nil
	case f.multiple:
		return values, true, nil
	}

	return values[0], true, nil
}

func (f *SelectFilter[T]) apply(_ context.Context, q *model.Builder[T], state any, fields *data.FieldMap) *model.Builder[T] {
	if values, ok := state.([]string); ok {
		return q.WhereIn(f.column(fields), values)
	}

	return q.WhereEq(f.column(fields), state)
}

func (f *SelectFilter[T]) indicators(ctx context.Context, state any) []wire.FilterIndicator {
	values, _ := stringList(state)
	labels := make([]string, len(values))
	for i, v := range values {
		labels[i] = v
		if j := slices.IndexFunc(f.options, func(o form.Option) bool { return o.Value == v }); j >= 0 {
			labels[i] = f.options[j].Label.Resolve(ctx)
		}
	}

	return []wire.FilterIndicator{{Filter: f.name, Label: f.indicator(ctx, strings.Join(labels, ", "))}}
}

func (f *SelectFilter[T]) check(fields *data.FieldMap) error { return f.checkColumn(fields) }

// TernaryFilter returns a filter with three choices: all records, those
// whose boolean field column is true, and those where it is false.
func (t *Table[T]) TernaryFilter(column string) *TernaryFilter[T] {
	return &TernaryFilter[T]{
		filterCommon: filterCommon{name: column},
		trueLabel:    lang.Key("tables.yes"),
		falseLabel:   lang.Key("tables.no"),
		placeholder:  lang.Key("tables.filters.all"),
	}
}

// TernaryFilter keeps the records whose column is true, or false, or all.
type TernaryFilter[T any] struct {
	filterCommon
	trueLabel   lang.Text
	falseLabel  lang.Text
	placeholder lang.Text
	nullable    bool
}

// Name returns the filter's name, which is its column.
func (f *TernaryFilter[T]) Name() string { return f.name }

// Label sets the filter's label. The default is the column in words.
func (f *TernaryFilter[T]) Label(label lang.Text) *TernaryFilter[T] {
	f.label = label

	return f
}

// TrueLabel sets the label of the choice that keeps true records.
func (f *TernaryFilter[T]) TrueLabel(label lang.Text) *TernaryFilter[T] {
	f.trueLabel = label

	return f
}

// FalseLabel sets the label of the choice that keeps false records.
func (f *TernaryFilter[T]) FalseLabel(label lang.Text) *TernaryFilter[T] {
	f.falseLabel = label

	return f
}

// Placeholder sets the label of the choice that keeps every record.
func (f *TernaryFilter[T]) Placeholder(label lang.Text) *TernaryFilter[T] {
	f.placeholder = label

	return f
}

// Nullable makes the choices "has a value" and "has none", for a nullable
// column such as published_at.
func (f *TernaryFilter[T]) Nullable() *TernaryFilter[T] {
	f.nullable = true

	return f
}

// Live applies the filter as soon as it changes.
func (f *TernaryFilter[T]) Live() *TernaryFilter[T] {
	f.live = true

	return f
}

func (f *TernaryFilter[T]) node(_ schema.Context, parent string) (wire.Node, error) {
	return wire.Node{
		ID:   schema.ChildID(parent, f.name),
		Type: "filter.ternary",
		Props: wire.TernaryFilterProps{
			FilterProps: f.props(),
			Placeholder: string(f.placeholder),
			TrueLabel:   string(f.trueLabel),
			FalseLabel:  string(f.falseLabel),
		},
	}, nil
}

func (f *TernaryFilter[T]) decode(_ context.Context, raw any) (any, bool, error) {
	s, ok := raw.(string)
	if !ok {
		return nil, false, errBadFilter
	}
	switch s {
	case "":
		return nil, false, nil
	case "1", "true":
		return "1", true, nil
	case "0", "false":
		return "0", true, nil
	}

	return nil, false, errBadFilter
}

func (f *TernaryFilter[T]) apply(_ context.Context, q *model.Builder[T], state any, fields *data.FieldMap) *model.Builder[T] {
	on := state == "1"
	column := f.column(fields)
	switch {
	case f.nullable && on:
		return q.WhereNotNull(column)
	case f.nullable:
		return q.WhereNull(column)
	}

	return q.WhereEq(column, on)
}

func (f *TernaryFilter[T]) indicators(ctx context.Context, state any) []wire.FilterIndicator {
	label := f.falseLabel
	if state == "1" {
		label = f.trueLabel
	}

	return []wire.FilterIndicator{{Filter: f.name, Label: f.indicator(ctx, label.Resolve(ctx))}}
}

func (f *TernaryFilter[T]) check(fields *data.FieldMap) error { return f.checkColumn(fields) }

// DateRangeFilter returns a filter that keeps the records whose time field
// column falls between two dates, either of which may be left open.
func (t *Table[T]) DateRangeFilter(column string) *DateRangeFilter[T] {
	return &DateRangeFilter[T]{filterCommon: filterCommon{name: column}}
}

// DateRangeFilter keeps the records whose column's date is from "from" to
// "until", both included. Its state is {from, until}, each a date such as
// "2026-12-03".
type DateRangeFilter[T any] struct {
	filterCommon
}

// Name returns the filter's name, which is its column.
func (f *DateRangeFilter[T]) Name() string { return f.name }

// Label sets the filter's label. The default is the column in words.
func (f *DateRangeFilter[T]) Label(label lang.Text) *DateRangeFilter[T] {
	f.label = label

	return f
}

// Live applies the filter as soon as it changes.
func (f *DateRangeFilter[T]) Live() *DateRangeFilter[T] {
	f.live = true

	return f
}

func (f *DateRangeFilter[T]) node(_ schema.Context, parent string) (wire.Node, error) {
	return wire.Node{
		ID:    schema.ChildID(parent, f.name),
		Type:  "filter.date-range",
		Props: wire.DateRangeFilterProps{FilterProps: f.props()},
	}, nil
}

func (f *DateRangeFilter[T]) decode(_ context.Context, raw any) (any, bool, error) {
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, false, errBadFilter
	}
	state := map[string]any{}
	for key, value := range m {
		s, ok := value.(string)
		if !ok || key != "from" && key != "until" {
			return nil, false, errBadFilter
		}
		if s == "" {
			continue
		}
		if _, err := time.Parse(time.DateOnly, s); err != nil {
			return nil, false, errBadFilter
		}
		state[key] = s
	}

	return state, len(state) > 0, nil
}

func (f *DateRangeFilter[T]) apply(_ context.Context, q *model.Builder[T], state any, fields *data.FieldMap) *model.Builder[T] {
	m := state.(map[string]any)
	if from, ok := m["from"]; ok {
		q = q.WhereDate(f.column(fields), ">=", from)
	}
	if until, ok := m["until"]; ok {
		q = q.WhereDate(f.column(fields), "<=", until)
	}

	return q
}

func (f *DateRangeFilter[T]) indicators(ctx context.Context, state any) []wire.FilterIndicator {
	m := state.(map[string]any)
	var out []wire.FilterIndicator
	for _, key := range []string{"from", "until"} {
		if s, ok := m[key].(string); ok {
			at, _ := time.Parse(time.DateOnly, s)
			label := lang.T(ctx, "tables.filters.indicator."+key, lang.Args{"label": f.labelText(), "date": at.Format(dayLayout)})
			out = append(out, wire.FilterIndicator{Filter: f.name, Field: key, Label: label})
		}
	}

	return out
}

func (f *DateRangeFilter[T]) check(fields *data.FieldMap) error { return f.checkColumn(fields) }

// Filter returns a custom filter named name: a small form, set with
// Schema, whose state Query turns into conditions.
func (t *Table[T]) Filter(name string) *CustomFilter[T] {
	return &CustomFilter[T]{filterCommon: filterCommon{name: name}}
}

// CustomFilter is a filter with a form of its own. Its state is an object
// of its fields' values, by field name.
type CustomFilter[T any] struct {
	filterCommon
	components []schema.Component
	query      func(q *model.Builder[T], s schema.State) *model.Builder[T]
	indicate   func(s schema.State) []string
}

// Name returns the filter's name.
func (f *CustomFilter[T]) Name() string { return f.name }

// Label sets the filter's label. The default is the name in words.
func (f *CustomFilter[T]) Label(label lang.Text) *CustomFilter[T] {
	f.label = label

	return f
}

// Schema sets the filter's form fields.
func (f *CustomFilter[T]) Schema(cs ...schema.Component) *CustomFilter[T] {
	f.components = cs

	return f
}

// Query sets how the filter's state narrows the records. s holds the
// filter's own fields by name, such as s.Time("from"). Values the browser
// sends are not validated by the fields' rules, so read them with State's
// methods, which report values they can't read.
func (f *CustomFilter[T]) Query(fn func(q *model.Builder[T], s schema.State) *model.Builder[T]) *CustomFilter[T] {
	f.query = fn

	return f
}

// Indicate sets the labels of the chips that show the filter is active.
// Removing one clears the whole filter. The default is one chip per field
// with a value.
func (f *CustomFilter[T]) Indicate(fn func(s schema.State) []string) *CustomFilter[T] {
	f.indicate = fn

	return f
}

// Live applies the filter as soon as one of its fields changes.
func (f *CustomFilter[T]) Live() *CustomFilter[T] {
	f.live = true

	return f
}

func (f *CustomFilter[T]) location(parent string) schema.Location {
	return schema.Location{Schema: parent, Parent: schema.ChildID(parent, f.name), Prefix: f.name}
}

func (f *CustomFilter[T]) node(c schema.Context, parent string) (wire.Node, error) {
	at := f.location(parent)
	children, err := schema.RenderAll(c, at, f.components)
	if err != nil {
		return wire.Node{}, err
	}

	return wire.Node{
		ID:       at.Parent,
		Type:     "filter.form",
		Props:    wire.FormFilterProps{FilterProps: f.props()},
		Children: children,
	}, nil
}

// fields returns the filter's fields by name, with their labels.
func (f *CustomFilter[T]) fields() map[string]lang.Text {
	fields := map[string]lang.Text{}
	for _, field := range schema.New(f.name).Components(f.components...).Fields() {
		info := field.FieldInfo(schema.Context{Context: context.Background()})
		fields[info.Name] = info.Label
	}

	return fields
}

func (f *CustomFilter[T]) decode(_ context.Context, raw any) (any, bool, error) {
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, false, errBadFilter
	}
	fields := f.fields()
	state := schema.State{}
	for key, value := range m {
		if _, ok := fields[key]; !ok {
			return nil, false, errBadFilter
		}
		if s, ok := value.(string); ok && s == "" {
			continue
		}
		state[key] = value
	}

	return state, len(state) > 0, nil
}

func (f *CustomFilter[T]) apply(_ context.Context, q *model.Builder[T], state any, _ *data.FieldMap) *model.Builder[T] {
	if f.query == nil {
		return q
	}

	return f.query(q, state.(schema.State))
}

func (f *CustomFilter[T]) indicators(ctx context.Context, state any) []wire.FilterIndicator {
	s := state.(schema.State)
	if f.indicate != nil {
		var out []wire.FilterIndicator
		for _, label := range f.indicate(s) {
			out = append(out, wire.FilterIndicator{Filter: f.name, Label: label})
		}
		return out
	}

	fields := f.fields()
	var out []wire.FilterIndicator
	for _, field := range schema.New(f.name).Components(f.components...).Fields() {
		name := field.FieldInfo(schema.Context{Context: context.Background()}).Name
		if value, ok := s[name]; ok {
			label := lang.T(ctx, "tables.filters.indicator", lang.Args{"label": cmp.Or(fields[name], lang.Text(schema.Headline(name))), "value": indicatorText(ctx, value)})
			out = append(out, wire.FilterIndicator{Filter: f.name, Field: name, Label: label})
		}
	}

	return out
}

// indicatorText shows a date picker's value as the date range filter does.
func indicatorText(ctx context.Context, value any) string {
	if s, ok := value.(string); ok {
		if day, err := time.Parse(time.DateOnly, s); err == nil {
			return day.Format(dayLayout)
		}
	}

	return text(ctx, value)
}

func (f *CustomFilter[T]) check(*data.FieldMap) error {
	if f.query == nil {
		return fmt.Errorf("filter %q has no Query", f.name)
	}
	if len(f.components) == 0 {
		return fmt.Errorf("filter %q has no Schema", f.name)
	}
	var errs []error
	for _, field := range schema.New(f.name).Components(f.components...).Fields() {
		if strings.Contains(field.FieldInfo(schema.Context{Context: context.Background()}).Name, ".") {
			errs = append(errs, fmt.Errorf("filter %q: field names can't contain dots", f.name))
		}
	}

	return errors.Join(errs...)
}

// stringList reads a query-string value as a list of strings: one string,
// or a list of them.
func stringList(raw any) ([]string, bool) {
	switch v := raw.(type) {
	case string:
		return []string{v}, true
	case []string:
		return v, true
	case []any:
		out := make([]string, len(v))
		for i, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			out[i] = s
		}
		return out, true
	}

	return nil, false
}
