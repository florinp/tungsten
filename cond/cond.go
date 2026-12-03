// Package cond holds conditions: predicates over form state that the browser
// evaluates as the user types and the server evaluates again on submit
// (ADR-002).
//
// Developers build them with the form package's helpers, such as
// form.Field("status").Eq("published"), and never write the tree by hand. The
// same semantics are implemented in @tungsten-admin/core's evaluate(), and
// the cases in testdata/conditions.json run against both.
package cond

// Conditions read form state, which holds whatever JSON decoding or a
// developer's AfterStateUpdated hook put there: any slice, map or number
// type. Reflection lets the operators treat those alike, as the browser does
// with plain JSON values (listed in ADR-005's reflection table).
import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Op is a condition's operator.
type Op string

const (
	OpEq        Op = "eq"
	OpNe        Op = "ne"
	OpIn        Op = "in"
	OpNotIn     Op = "nin"
	OpGt        Op = "gt"
	OpGte       Op = "gte"
	OpLt        Op = "lt"
	OpLte       Op = "lte"
	OpFilled    Op = "filled"
	OpBlank     Op = "blank"
	OpTruthy    Op = "truthy"
	OpFalsy     Op = "falsy"
	OpMatches   Op = "matches"
	OpAnd       Op = "and"
	OpOr        Op = "or"
	OpNot       Op = "not"
	OpOperation Op = "operation"
)

// Condition is a predicate over form state, sent to the browser as JSON.
type Condition struct {
	Op Op `json:"op"`
	// Path is the state path the operator reads. It is relative to the
	// component's repeater item, if any, unless it starts with "/".
	Path string `json:"path,omitzero"`
	// Arg is the operand: a string, number, boolean, null or list.
	Arg any `json:"arg,omitzero"`
	// Args are the operands of "and", "or" and "not".
	Args []Condition `json:"args,omitzero"`
}

// Ref is a state path that conditions compare.
type Ref struct {
	path string
}

// Field returns a reference to the state at path, for building conditions:
//
//	cond.Field("status").Eq("published")
//
// Inside a repeater item, path is relative to the item; start it with "/" to
// read from the form's root.
func Field(path string) Ref {
	return Ref{path: path}
}

func (r Ref) is(op Op, arg any) Condition { return Condition{Op: op, Path: r.path, Arg: arg} }

// Eq is true when the value equals v. Strings compare exactly; when either
// side is a number, both compare as numbers.
func (r Ref) Eq(v any) Condition { return r.is(OpEq, v) }

// Ne is true when the value does not equal v.
func (r Ref) Ne(v any) Condition { return r.is(OpNe, v) }

// In is true when the value equals one of vs. For a list value, it is true
// when any item equals one of vs.
func (r Ref) In(vs ...any) Condition { return r.is(OpIn, vs) }

// NotIn is true when In is false.
func (r Ref) NotIn(vs ...any) Condition { return r.is(OpNotIn, vs) }

// Gt is true when the value is greater than v. Numbers compare numerically;
// two texts that are not numbers compare as text, which orders ISO dates.
func (r Ref) Gt(v any) Condition { return r.is(OpGt, v) }

// Gte is true when the value is greater than or equal to v.
func (r Ref) Gte(v any) Condition { return r.is(OpGte, v) }

// Lt is true when the value is less than v.
func (r Ref) Lt(v any) Condition { return r.is(OpLt, v) }

// Lte is true when the value is less than or equal to v.
func (r Ref) Lte(v any) Condition { return r.is(OpLte, v) }

// Filled is true when the value is not null, blank text, an empty list or an
// empty object. Zero and false are filled.
func (r Ref) Filled() Condition { return r.is(OpFilled, nil) }

// Blank is true when Filled is false.
func (r Ref) Blank() Condition { return r.is(OpBlank, nil) }

// Truthy is true for true, a non-zero number, text other than "", "0" and
// "false", and a non-empty list or object.
func (r Ref) Truthy() Condition { return r.is(OpTruthy, nil) }

// Falsy is true when Truthy is false.
func (r Ref) Falsy() Condition { return r.is(OpFalsy, nil) }

// Matches is true when the value, as text, matches the regular expression
// pattern. The browser runs it as a JavaScript RegExp, so keep to the syntax
// both engines share: classes, anchors, groups and quantifiers.
func (r Ref) Matches(pattern string) Condition { return r.is(OpMatches, pattern) }

// And is true when c and every one of others is true.
func (c Condition) And(others ...Condition) Condition { return join(OpAnd, c, others) }

// Or is true when c or any one of others is true.
func (c Condition) Or(others ...Condition) Condition { return join(OpOr, c, others) }

// Not is true when c is false.
func (c Condition) Not() Condition { return Condition{Op: OpNot, Args: []Condition{c}} }

// All is true when every condition is true.
func All(cs ...Condition) Condition { return Condition{Op: OpAnd, Args: cs} }

// Any is true when at least one condition is true.
func Any(cs ...Condition) Condition { return Condition{Op: OpOr, Args: cs} }

// Not is true when c is false.
func Not(c Condition) Condition { return c.Not() }

// OnOperation is true when the form's operation is one of ops, such as
// "create" or "edit".
func OnOperation(ops ...string) Condition {
	arg := make([]any, len(ops))
	for i, op := range ops {
		arg[i] = op
	}

	return Condition{Op: OpOperation, Arg: arg}
}

// join combines c and others under op, flattening a c that already uses op
// so chains stay one level deep.
func join(op Op, c Condition, others []Condition) Condition {
	args := []Condition{c}
	if c.Op == op {
		args = slices.Clone(c.Args)
	}

	return Condition{Op: op, Args: append(args, others...)}
}

// Paths returns the resolved state paths c reads, in order, without
// duplicates. scope is the concrete path of the component's repeater item,
// such as "items.2", or "".
func (c Condition) Paths(scope string) []string {
	var paths []string
	var walk func(c Condition)
	walk = func(c Condition) {
		if c.Path != "" {
			if p := Resolve(c.Path, scope); !slices.Contains(paths, p) {
				paths = append(paths, p)
			}
		}
		for _, arg := range c.Args {
			walk(arg)
		}
	}
	walk(c)

	return paths
}

// Resolve returns the state path a condition's path names: path inside scope,
// or path without its leading "/" from the root.
func Resolve(path, scope string) string {
	if rest, ok := strings.CutPrefix(path, "/"); ok {
		return rest
	}
	if scope == "" {
		return path
	}

	return scope + "." + path
}

// Env is what a condition is evaluated against besides the state.
type Env struct {
	// Scope is the concrete path of the repeater item the component sits in,
	// such as "items.2", or "" at the form's root.
	Scope string `json:"scope"`
	// Operation is the form's operation, such as "create".
	Operation string `json:"operation"`
}

// Eval reports whether c holds for state. An unknown operator is false.
func Eval(c Condition, state map[string]any, env Env) bool {
	value, ok := lookup(state, Resolve(c.Path, env.Scope))
	if !ok {
		value = nil
	}

	switch c.Op {
	case OpEq:
		return equal(value, c.Arg)
	case OpNe:
		return !equal(value, c.Arg)
	case OpIn:
		return in(value, c.Arg)
	case OpNotIn:
		return !in(value, c.Arg)
	case OpGt:
		order, ok := compare(value, c.Arg)
		return ok && order > 0
	case OpGte:
		order, ok := compare(value, c.Arg)
		return ok && order >= 0
	case OpLt:
		order, ok := compare(value, c.Arg)
		return ok && order < 0
	case OpLte:
		order, ok := compare(value, c.Arg)
		return ok && order <= 0
	case OpFilled:
		return !blank(value)
	case OpBlank:
		return blank(value)
	case OpTruthy:
		return truthy(value)
	case OpFalsy:
		return !truthy(value)
	case OpMatches:
		return matches(value, c.Arg)
	case OpAnd:
		for _, arg := range c.Args {
			if !Eval(arg, state, env) {
				return false
			}
		}
		return true
	case OpOr:
		for _, arg := range c.Args {
			if Eval(arg, state, env) {
				return true
			}
		}
		return false
	case OpNot:
		return len(c.Args) == 1 && !Eval(c.Args[0], state, env)
	case OpOperation:
		return in(env.Operation, c.Arg)
	}

	return false
}

// lookup returns the value at a dotted path of nested objects and lists.
func lookup(state map[string]any, path string) (any, bool) {
	if path == "" {
		return nil, false
	}
	var cur any = state
	for part := range strings.SplitSeq(path, ".") {
		rv := reflect.ValueOf(cur)
		switch rv.Kind() {
		case reflect.Map:
			v := rv.MapIndex(reflect.ValueOf(part))
			if !v.IsValid() {
				return nil, false
			}
			cur = v.Interface()
		case reflect.Slice, reflect.Array:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= rv.Len() {
				return nil, false
			}
			cur = rv.Index(i).Interface()
		default:
			return nil, false
		}
	}

	return cur, true
}

// numericText matches text that compares as a number. The browser uses the
// same expression, so " 12 " and "1e3" are numbers on both sides and "" is not.
var numericText = regexp.MustCompile(`^\s*-?(\d+\.?\d*|\.\d+)([eE][-+]?\d+)?\s*$`)

// number returns v as a number when it is one or is numeric text.
func number(v any) (float64, bool) {
	switch n := v.(type) {
	case string:
		if !numericText.MatchString(n) {
			return 0, false
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f, err == nil
	case bool, nil:
		return 0, false
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(rv.Uint()), true
	case reflect.Float32, reflect.Float64:
		return rv.Float(), true
	}

	return 0, false
}

func isNumber(v any) bool {
	if _, ok := v.(string); ok {
		return false
	}
	_, ok := number(v)

	return ok
}

func isList(v any) bool {
	if v == nil {
		return false
	}
	k := reflect.ValueOf(v).Kind()

	return k == reflect.Slice || k == reflect.Array
}

// equal compares a state value with a condition's operand.
func equal(value, arg any) bool {
	if value == nil || arg == nil {
		return value == nil && arg == nil
	}
	if isList(value) || isList(arg) {
		return false
	}
	if isNumber(value) || isNumber(arg) {
		a, okA := number(value)
		b, okB := number(arg)
		return okA && okB && a == b
	}
	switch a := value.(type) {
	case string:
		b, ok := arg.(string)
		return ok && a == b
	case bool:
		b, ok := arg.(bool)
		return ok && a == b
	}

	return reflect.DeepEqual(value, arg)
}

// in reports whether value, or any item of a list value, equals an item of
// the list arg.
func in(value, arg any) bool {
	if !isList(arg) {
		return false
	}
	options := reflect.ValueOf(arg)
	has := func(v any) bool {
		for i := range options.Len() {
			if equal(v, options.Index(i).Interface()) {
				return true
			}
		}
		return false
	}
	if isList(value) {
		items := reflect.ValueOf(value)
		for i := range items.Len() {
			if has(items.Index(i).Interface()) {
				return true
			}
		}
		return false
	}

	return value != nil && has(value)
}

// compare orders value against arg: as numbers when both are numbers or
// numeric text, as text when both are text, and not at all otherwise.
func compare(value, arg any) (int, bool) {
	if a, ok := number(value); ok {
		if b, ok := number(arg); ok {
			switch {
			case a < b:
				return -1, true
			case a > b:
				return 1, true
			}
			return 0, true
		}
	}
	a, okA := value.(string)
	b, okB := arg.(string)
	if okA && okB && !numericText.MatchString(a) && !numericText.MatchString(b) {
		return strings.Compare(a, b), true
	}

	return 0, false
}

func blank(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return rv.Len() == 0
	case reflect.Pointer, reflect.Interface:
		// A typed nil, such as a nil *time.Time a hook wrote, is null in JSON.
		return rv.IsNil()
	}

	return false
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != "" && x != "0" && x != "false"
	}
	if n, ok := number(v); ok {
		return n != 0 && !math.IsNaN(n)
	}

	return !blank(v)
}

func matches(value, arg any) bool {
	pattern, ok := arg.(string)
	if !ok || value == nil || isList(value) {
		return false
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	text, ok := value.(string)
	if !ok {
		if n, isNum := number(value); isNum {
			text = strconv.FormatFloat(n, 'f', -1, 64)
		} else {
			text = fmt.Sprint(value)
		}
	}

	return re.MatchString(text)
}
