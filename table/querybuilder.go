package table

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/model"

	"github.com/florinp/tungsten/data"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// The limits of a query builder filter's state.
const (
	defaultQueryDepth = 1
	defaultQueryRules = 20
	maxQueryState     = 8 << 10
)

// QueryBuilderFilter returns a filter whose state is a tree of rules, such
// as "title contains go, and views is greater than 100 or status is
// published", built in the browser from Constraints. It renders with the
// query-builder registry item. Every constraint, operator and value the
// browser sends is checked against the constraints; anything else answers
// 400.
func (t *Table[T]) QueryBuilderFilter(name string) *QueryBuilderFilter[T] {
	return &QueryBuilderFilter[T]{filterCommon: filterCommon{name: name}, depth: defaultQueryDepth, rules: defaultQueryRules}
}

// QueryBuilderFilter is a filter of nested "and" and "or" groups of rules.
// Its state travels as JSON text in filters[<name>].
type QueryBuilderFilter[T any] struct {
	filterCommon
	constraints []*Constraint
	depth       int
	rules       int
}

// Name returns the filter's name.
func (f *QueryBuilderFilter[T]) Name() string { return f.name }

// Label sets the filter's label. The default is the name in words.
func (f *QueryBuilderFilter[T]) Label(label lang.Text) *QueryBuilderFilter[T] {
	f.label = label

	return f
}

// Constraints sets the columns rules can test.
func (f *QueryBuilderFilter[T]) Constraints(cs ...*Constraint) *QueryBuilderFilter[T] {
	f.constraints = cs

	return f
}

// MaxDepth sets how many groups deep rules may be nested inside the outer
// group. The default is 1: the outer group's rules and groups of rules.
func (f *QueryBuilderFilter[T]) MaxDepth(n int) *QueryBuilderFilter[T] {
	f.depth = max(n, 0)

	return f
}

// MaxRules sets the most rules the filter takes in all; the default is 20.
func (f *QueryBuilderFilter[T]) MaxRules(n int) *QueryBuilderFilter[T] {
	f.rules = max(n, 1)

	return f
}

// Constraint is a column a query builder's rules can test, with the
// operators its kind offers. Create one with TextConstraint,
// NumberConstraint, DateConstraint, BooleanConstraint, SelectConstraint or
// RelationshipConstraint.
type Constraint struct {
	kind         string
	name         string
	label        lang.Text
	nullable     bool
	integer      bool
	multiple     bool
	options      []form.Option
	optionsUsing func(ctx context.Context) ([]form.Option, error)
	relatedBy    string
}

// TextConstraint tests a text field, or a belongs_to relationship's field
// such as "author.name": contains, starts with, ends with, equals.
func TextConstraint(name string) *Constraint { return &Constraint{kind: "text", name: name} }

// NumberConstraint tests a number field: equals, greater than, less than,
// at least, at most.
func NumberConstraint(name string) *Constraint { return &Constraint{kind: "number", name: name} }

// DateConstraint tests a time field by its date: after, before, on, in a
// month, in a year.
func DateConstraint(name string) *Constraint { return &Constraint{kind: "date", name: name} }

// BooleanConstraint tests a boolean field: true, or turned around, false.
func BooleanConstraint(name string) *Constraint { return &Constraint{kind: "boolean", name: name} }

// SelectConstraint tests a field against Options: is one of them.
func SelectConstraint(name string) *Constraint { return &Constraint{kind: "select", name: name} }

// RelationshipConstraint tests a relationship, such as "comments", by its
// number of records: has at least, at most, exactly. With RelatedBy and
// options, it also tests which records it holds.
func RelationshipConstraint(relation string) *Constraint {
	return &Constraint{kind: "relationship", name: relation, integer: true}
}

// Label sets the constraint's name in the rule editor. The default is the
// name in words.
func (c *Constraint) Label(label lang.Text) *Constraint {
	c.label = label

	return c
}

// Nullable adds the "is filled" operator, turned around "is blank". A text
// field counts "" as blank.
func (c *Constraint) Nullable() *Constraint {
	c.nullable = true

	return c
}

// Integer takes whole numbers only, for a number constraint.
func (c *Constraint) Integer() *Constraint {
	c.integer = true

	return c
}

// Multiple lets a select or relationship rule pick several options; a
// record matches any of them.
func (c *Constraint) Multiple() *Constraint {
	c.multiple = true

	return c
}

// Options sets the choices of a select constraint, or of a relationship
// constraint's "is related to".
func (c *Constraint) Options(options ...form.Option) *Constraint {
	c.options = options

	return c
}

// OptionsUsing sets the choices from the request, such as the records of
// a related table. It runs when the filter renders and when it is applied.
func (c *Constraint) OptionsUsing(fn func(ctx context.Context) ([]form.Option, error)) *Constraint {
	c.optionsUsing = fn

	return c
}

// RelatedBy adds "is related to" to a relationship constraint: its options'
// values are values of the related records' column, such as "id".
func (c *Constraint) RelatedBy(column string) *Constraint {
	c.relatedBy = column

	return c
}

func (c *Constraint) labelText() lang.Text {
	if c.label != "" {
		return c.label
	}

	return lang.Text(schema.Headline(c.name))
}

func (c *Constraint) choices(ctx context.Context) ([]form.Option, error) {
	if c.optionsUsing != nil {
		return c.optionsUsing(ctx)
	}

	return c.options, nil
}

// operator is one test a constraint offers.
type operator struct {
	name  string
	input wire.QueryInput
}

func (c *Constraint) operators() []operator {
	var ops []operator
	switch c.kind {
	case "text":
		in := wire.QueryInputText
		ops = []operator{{"contains", in}, {"starts_with", in}, {"ends_with", in}, {"equals", in}}
	case "number":
		in := wire.QueryInputNumber
		ops = []operator{{"equals", in}, {"greater_than", in}, {"less_than", in}, {"at_least", in}, {"at_most", in}}
	case "date":
		in := wire.QueryInputDate
		ops = []operator{{"after", in}, {"before", in}, {"on", in}, {"in_month", wire.QueryInputMonth}, {"in_year", wire.QueryInputYear}}
	case "boolean":
		ops = []operator{{"true", wire.QueryInputNone}}
	case "select":
		ops = []operator{{"is", c.selectInput()}}
	case "relationship":
		in := wire.QueryInputNumber
		ops = []operator{{"has_min", in}, {"has_max", in}, {"has", in}}
		if c.relatedBy != "" {
			ops = append(ops, operator{"related_to", c.selectInput()})
		}
	}
	if c.nullable {
		ops = append(ops, operator{"filled", wire.QueryInputNone})
	}

	return ops
}

func (c *Constraint) selectInput() wire.QueryInput {
	if c.multiple {
		return wire.QueryInputMultiselect
	}

	return wire.QueryInputSelect
}

func (c *Constraint) operator(name string) (operator, bool) {
	ops := c.operators()
	i := slices.IndexFunc(ops, func(o operator) bool { return o.name == name })
	if i < 0 {
		return operator{}, false
	}

	return ops[i], true
}

func (f *QueryBuilderFilter[T]) constraint(name string) (*Constraint, bool) {
	i := slices.IndexFunc(f.constraints, func(c *Constraint) bool { return c.name == name })
	if i < 0 {
		return nil, false
	}

	return f.constraints[i], true
}

func (f *QueryBuilderFilter[T]) node(c schema.Context, parent string) (wire.Node, error) {
	constraints := make([]wire.QueryConstraint, len(f.constraints))
	for i, con := range f.constraints {
		var options []wire.Option
		if con.kind == "select" || con.relatedBy != "" {
			choices, err := con.choices(c)
			if err != nil {
				return wire.Node{}, err
			}
			options = make([]wire.Option, len(choices))
			for j, o := range choices {
				options[j] = wire.Option{Value: o.Value, Label: string(o.Label)}
			}
		}
		ops := con.operators()
		wc := wire.QueryConstraint{Name: con.name, Label: string(con.labelText()), Operators: make([]wire.QueryOperator, len(ops))}
		for j, op := range ops {
			wo := wire.QueryOperator{
				Name:     op.name,
				Label:    string(lang.Key("tables.query." + op.name)),
				NotLabel: string(lang.Key("tables.query." + op.name + ".not")),
				Input:    op.input,
			}
			if op.input == wire.QueryInputSelect || op.input == wire.QueryInputMultiselect {
				wo.Options = options
			}
			wc.Operators[j] = wo
		}
		constraints[i] = wc
	}

	return wire.Node{
		ID:   schema.ChildID(parent, f.name),
		Type: "filter.query-builder",
		Props: wire.QueryBuilderFilterProps{
			FilterProps: f.props(),
			Constraints: constraints,
			MaxDepth:    f.depth,
			MaxRules:    f.rules,
		},
	}, nil
}

// decode reads the filter's JSON state, checks every rule against the
// constraints and drops rules that have no value yet. Its state is the
// checked tree as JSON text.
func (f *QueryBuilderFilter[T]) decode(ctx context.Context, raw any) (any, bool, error) {
	s, ok := raw.(string)
	if !ok || len(s) > maxQueryState {
		return nil, false, errBadFilter
	}
	if strings.TrimSpace(s) == "" {
		return nil, false, nil
	}
	var root wire.QueryNode
	if err := json.Unmarshal([]byte(s), &root, json.RejectUnknownMembers(true)); err != nil {
		return nil, false, errBadFilter
	}
	rules := 0
	checked, err := f.checkTree(ctx, root, 0, &rules)
	if err != nil {
		return nil, false, err
	}
	if len(checked.Rules) == 0 {
		return nil, false, nil
	}
	encoded, err := json.Marshal(checked)
	if err != nil {
		return nil, false, err
	}

	return string(encoded), true, nil
}

// checkTree returns the group g with its rules checked, and its incomplete
// rules and empty groups left out.
func (f *QueryBuilderFilter[T]) checkTree(ctx context.Context, g wire.QueryNode, depth int, rules *int) (wire.QueryNode, error) {
	if g.Type != "and" && g.Type != "or" || g.Constraint != "" || g.Operator != "" || g.Not || g.Value != nil {
		return wire.QueryNode{}, errBadFilter
	}
	out := wire.QueryNode{Type: g.Type}
	for _, n := range g.Rules {
		if n.Type != "" {
			if depth >= f.depth {
				return wire.QueryNode{}, errBadFilter
			}
			sub, err := f.checkTree(ctx, n, depth+1, rules)
			if err != nil {
				return wire.QueryNode{}, err
			}
			if len(sub.Rules) > 0 {
				out.Rules = append(out.Rules, sub)
			}
			continue
		}
		if *rules++; *rules > f.rules || len(n.Rules) > 0 {
			return wire.QueryNode{}, errBadFilter
		}
		rule, complete, err := f.checkRule(ctx, n)
		if err != nil {
			return wire.QueryNode{}, err
		}
		if complete {
			out.Rules = append(out.Rules, rule)
		}
	}

	return out, nil
}

// checkRule checks a rule's constraint, operator and value. A rule whose
// value is missing is valid but incomplete.
func (f *QueryBuilderFilter[T]) checkRule(ctx context.Context, n wire.QueryNode) (wire.QueryNode, bool, error) {
	c, ok := f.constraint(n.Constraint)
	if !ok {
		return n, false, errBadFilter
	}
	op, ok := c.operator(n.Operator)
	if !ok {
		return n, false, errBadFilter
	}
	if op.input == wire.QueryInputNone {
		if n.Value != nil {
			return n, false, errBadFilter
		}
		return n, true, nil
	}
	if op.input == wire.QueryInputMultiselect {
		values, ok := stringList(n.Value)
		if n.Value == nil || len(values) == 0 {
			return n, false, nil
		}
		if !ok || len(values) > 100 {
			return n, false, errBadFilter
		}
		choices, err := c.choices(ctx)
		if err != nil {
			return n, false, err
		}
		for _, v := range values {
			if !slices.ContainsFunc(choices, func(o form.Option) bool { return o.Value == v }) {
				return n, false, errBadFilter
			}
		}
		n.Value = values
		return n, true, nil
	}
	s, ok := n.Value.(string)
	if n.Value == nil || ok && strings.TrimSpace(s) == "" {
		return n, false, nil
	}
	if !ok {
		return n, false, errBadFilter
	}
	s = strings.TrimSpace(s)
	valid := true
	switch op.input {
	case wire.QueryInputText:
		valid = utf8.RuneCountInString(s) <= maxSearch
	case wire.QueryInputNumber:
		if c.integer {
			i, err := strconv.ParseInt(s, 10, 64)
			valid = err == nil && (c.kind != "relationship" || i >= 0)
		} else {
			_, err := strconv.ParseFloat(s, 64)
			valid = err == nil
		}
	case wire.QueryInputDate:
		_, err := time.Parse(time.DateOnly, s)
		valid = err == nil
	case wire.QueryInputMonth:
		_, err := time.Parse("2006-01", s)
		valid = err == nil
	case wire.QueryInputYear:
		y, err := strconv.Atoi(s)
		valid = err == nil && len(s) == 4 && y > 0
	case wire.QueryInputSelect:
		choices, err := c.choices(ctx)
		if err != nil {
			return n, false, err
		}
		valid = slices.ContainsFunc(choices, func(o form.Option) bool { return o.Value == s })
	}
	if !valid {
		return n, false, errBadFilter
	}
	n.Value = s

	return n, true, nil
}

func (f *QueryBuilderFilter[T]) apply(ctx context.Context, q *model.Builder[T], state any, fields *data.FieldMap) *model.Builder[T] {
	var root wire.QueryNode
	if s, ok := state.(string); !ok || json.Unmarshal([]byte(s), &root) != nil {
		return q
	}

	return q.WhereGroup(func(g *model.Builder[T]) *model.Builder[T] {
		return f.applyGroup(ctx, g, root, fields)
	})
}

// applyGroup adds a group's rules to q, each in a group of its own,
// joined by the group's "and" or "or".
func (f *QueryBuilderFilter[T]) applyGroup(ctx context.Context, q *model.Builder[T], g wire.QueryNode, fields *data.FieldMap) *model.Builder[T] {
	for _, n := range g.Rules {
		add := func(b *model.Builder[T]) *model.Builder[T] {
			if n.Type != "" {
				return f.applyGroup(ctx, b, n, fields)
			}
			return f.applyRule(ctx, b, n, fields)
		}
		if g.Type == "or" {
			q = q.OrWhereGroup(add)
		} else {
			q = q.WhereGroup(add)
		}
	}

	return q
}

// applyRule adds one checked rule's condition to q.
func (f *QueryBuilderFilter[T]) applyRule(ctx context.Context, q *model.Builder[T], n wire.QueryNode, fields *data.FieldMap) *model.Builder[T] {
	c, ok := f.constraint(n.Constraint)
	if !ok {
		return q
	}
	s, _ := n.Value.(string)
	not := n.Not
	if c.kind == "relationship" {
		return applyRelationship(q, c, n, s, fields)
	}
	col, err := fields.Resolve(c.name)
	if err != nil {
		return q
	}
	column := col.Field.Column
	if path := col.RelationPath(); path != "" {
		pattern, operator := likePattern(n.Operator, s)
		var value any = pattern
		if operator == "like" {
			value = data.LikeValue(pattern)
		}
		if not {
			return q.WhereDoesntHaveRelation(path, column, operator, value)
		}
		return q.WhereRelation(path, column, operator, value)
	}
	switch n.Operator {
	case "contains", "starts_with", "ends_with", "equals":
		if c.kind == "text" {
			pattern, operator := likePattern(n.Operator, s)
			switch {
			case operator == "=" && not:
				return q.Where(column, "!=", pattern)
			case operator == "=":
				return q.Where(column, "=", pattern)
			}
			return data.WhereLike(ctx, q, fields, column, pattern, false, not)
		}
		return q.Where(column, compare("=", not), numeric(s))
	case "greater_than":
		return q.Where(column, compare(">", not), numeric(s))
	case "less_than":
		return q.Where(column, compare("<", not), numeric(s))
	case "at_least":
		return q.Where(column, compare(">=", not), numeric(s))
	case "at_most":
		return q.Where(column, compare("<=", not), numeric(s))
	case "after":
		return q.WhereDate(column, compare(">", not), s)
	case "before":
		return q.WhereDate(column, compare("<", not), s)
	case "on":
		return q.WhereDate(column, compare("=", not), s)
	case "in_month":
		month, _ := time.Parse("2006-01", s)
		start, end := month.Format(time.DateOnly), month.AddDate(0, 1, 0).Format(time.DateOnly)
		if not {
			return q.WhereDate(column, "<", start).OrWhereGroup(func(b *model.Builder[T]) *model.Builder[T] {
				return b.WhereDate(column, ">=", end)
			})
		}
		return q.WhereDate(column, ">=", start).WhereDate(column, "<", end)
	case "in_year":
		year, _ := strconv.Atoi(s)
		return q.WhereYear(column, compare("=", not), year)
	case "true":
		return q.Where(column, "=", !not)
	case "is":
		if values, ok := n.Value.([]any); ok {
			list, _ := stringList(values)
			if not {
				return q.WhereNotIn(column, list)
			}
			return q.WhereIn(column, list)
		}
		return q.Where(column, compare("=", not), s)
	case "filled":
		text := c.kind == "text"
		if not {
			if text {
				return q.WhereNull(column).OrWhere(column, "=", "")
			}
			return q.WhereNull(column)
		}
		if text {
			return q.WhereNotNull(column).Where(column, "!=", "")
		}
		return q.WhereNotNull(column)
	}

	return q
}

func applyRelationship[T any](q *model.Builder[T], c *Constraint, n wire.QueryNode, s string, _ *data.FieldMap) *model.Builder[T] {
	count, _ := strconv.Atoi(s)
	switch n.Operator {
	case "has_min":
		return q.HasCount(c.name, compare(">=", n.Not), count)
	case "has_max":
		return q.HasCount(c.name, compare("<=", n.Not), count)
	case "has":
		return q.HasCount(c.name, compare("=", n.Not), count)
	case "related_to":
		values := []string{s}
		if list, ok := stringList(n.Value); ok && s == "" {
			values = list
		}
		if n.Not {
			for _, v := range values {
				q = q.WhereDoesntHaveRelation(c.name, c.relatedBy, "=", v)
			}
			return q
		}
		return q.WhereGroup(func(b *model.Builder[T]) *model.Builder[T] {
			for _, v := range values {
				b = b.OrWhereRelation(c.name, c.relatedBy, "=", v)
			}
			return b
		})
	case "filled":
		if n.Not {
			return q.DoesntHave(c.name)
		}
		return q.Has(c.name)
	}

	return q
}

// likePattern returns the pattern and operator of a text test. As in the
// table's search, "%" and "_" in the value match themselves.
func likePattern(op, s string) (string, string) {
	switch op {
	case "contains":
		return data.LikePattern(s, data.Contains), "like"
	case "starts_with":
		return data.LikePattern(s, data.StartsWith), "like"
	case "ends_with":
		return data.LikePattern(s, data.EndsWith), "like"
	}

	return s, "="
}

// compare returns operator, or its opposite when not is set.
func compare(operator string, not bool) string {
	if !not {
		return operator
	}

	return map[string]string{"=": "!=", ">": "<=", "<": ">=", ">=": "<", "<=": ">"}[operator]
}

func numeric(s string) any {
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}
	f, _ := strconv.ParseFloat(s, 64)

	return f
}

// indicators describe the whole tree in one chip, such as "Advanced: Title
// contains “go” and (Views is greater than 100 or Status is Published)".
func (f *QueryBuilderFilter[T]) indicators(ctx context.Context, state any) []wire.FilterIndicator {
	var root wire.QueryNode
	if s, ok := state.(string); !ok || json.Unmarshal([]byte(s), &root) != nil {
		return nil
	}

	return []wire.FilterIndicator{{Filter: f.name, Label: f.indicator(ctx, f.describe(ctx, root, false))}}
}

func (f *QueryBuilderFilter[T]) describe(ctx context.Context, g wire.QueryNode, nested bool) string {
	parts := make([]string, 0, len(g.Rules))
	for _, n := range g.Rules {
		if n.Type != "" {
			parts = append(parts, f.describe(ctx, n, true))
			continue
		}
		parts = append(parts, f.describeRule(ctx, n))
	}
	joined := strings.Join(parts, " "+lang.T(ctx, "tables.query."+g.Type)+" ")
	if nested && len(parts) > 1 {
		return "(" + joined + ")"
	}

	return joined
}

func (f *QueryBuilderFilter[T]) describeRule(ctx context.Context, n wire.QueryNode) string {
	c, ok := f.constraint(n.Constraint)
	if !ok {
		return ""
	}
	key := "tables.query." + n.Operator
	if n.Not {
		key += ".not"
	}
	text := c.labelText().Resolve(ctx) + " " + lang.T(ctx, key)
	op, _ := c.operator(n.Operator)
	switch op.input {
	case wire.QueryInputNone:
		return text
	case wire.QueryInputSelect, wire.QueryInputMultiselect:
		values, _ := stringList(n.Value)
		choices, _ := c.choices(ctx)
		labels := make([]string, len(values))
		for i, v := range values {
			labels[i] = v
			if j := slices.IndexFunc(choices, func(o form.Option) bool { return o.Value == v }); j >= 0 {
				labels[i] = choices[j].Label.Resolve(ctx)
			}
		}
		return text + " " + strings.Join(labels, ", ")
	case wire.QueryInputDate:
		s, _ := n.Value.(string)
		return text + " " + indicatorText(ctx, s)
	case wire.QueryInputText:
		s, _ := n.Value.(string)
		return text + " “" + s + "”"
	}
	s, _ := n.Value.(string)

	return text + " " + s
}

// check reports constraints on fields and relationships T lacks, and
// settings a constraint's kind doesn't take.
func (f *QueryBuilderFilter[T]) check(fields *data.FieldMap) error {
	if len(f.constraints) == 0 {
		return fmt.Errorf("filter %q has no Constraints", f.name)
	}
	var errs []error
	seen := map[string]bool{}
	for _, c := range f.constraints {
		if seen[c.name] {
			errs = append(errs, fmt.Errorf("filter %q has two constraints named %q", f.name, c.name))
		}
		seen[c.name] = true
		fail := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("filter %q: constraint %q: "+format, append([]any{f.name, c.name}, args...)...))
		}
		if c.kind == "relationship" {
			r, ok := fields.Relation(c.name)
			if !ok {
				fail("%s has no relationship %q", fields.Type(), c.name)
				continue
			}
			if c.relatedBy != "" {
				related, err := r.RelatedFields()
				if err != nil {
					fail("%v", err)
				} else if _, ok := related.ColumnField(c.relatedBy); !ok {
					fail("the related records have no column %q", c.relatedBy)
				}
				if c.options == nil && c.optionsUsing == nil {
					fail("RelatedBy needs Options or OptionsUsing")
				}
			}
			continue
		}
		col, err := fields.Resolve(c.name)
		if err != nil {
			fail("%v", err)
			continue
		}
		if len(col.Relations) > 0 && (c.kind != "text" || c.nullable || len(col.Relations) != 1 || col.Relations[0].Count != "") {
			fail("only a text constraint without Nullable can test a relationship's field")
		}
		if c.kind == "select" && c.options == nil && c.optionsUsing == nil {
			fail("a select constraint needs Options or OptionsUsing")
		}
		if c.relatedBy != "" {
			fail("RelatedBy is for relationship constraints")
		}
	}

	return errors.Join(errs...)
}
