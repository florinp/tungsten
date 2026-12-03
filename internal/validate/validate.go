// Package validate runs Laravel for Go validation rules over form state that
// has no Go struct of its own (ADR-008).
//
// validation.For is generic over a compile-time struct type, so a schema
// built at run time cannot be validated through a reflect.StructOf target.
// Instead the state goes into a static wrapper with one map field, and a
// single dispatching rule under rule.Each looks up each key's real rules.
// This is the ADR-008 fallback; the spike that chose it is recorded there.
//
// The wrapper's map is keyed by concrete state paths, such as "items.0.name",
// so fields inside repeater items are validated where they sit and their
// errors come back under the paths the browser uses.
package validate

import (
	"context"
	"errors"
	"maps"
	"strconv"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/lang"
)

// Field is one value to validate: its concrete state path, the label used
// in messages, and its rules.
type Field struct {
	// Path is the field's concrete state path, such as "items.0.name".
	Path  string
	Label lang.Text
	// Required puts rule.Required before Rules.
	Required bool
	Rules    []validation.Rule
	// Messages replace the default message of a rule, by the rule's name
	// such as "required". Placeholders such as :attribute still expand.
	Messages map[string]lang.Text
	// Scope is the concrete path of the repeater item the field sits in,
	// such as "items.0". Rules that read another field resolve its path
	// inside the scope.
	Scope string
}

// Validate checks state against fields and returns the failures keyed by
// state path, in the order of fields. Keys of state that no field declares
// are ignored. An error is returned only when a rule fails with something
// other than a validation failure, such as a database error.
func Validate(ctx context.Context, fields []Field, state map[string]any) (validation.Errors, error) {
	byPath := make(map[string]Field, len(fields))
	labels := make(map[string]lang.Text, len(fields))
	for _, f := range fields {
		byPath[f.Path] = f
		labels[f.Path] = f.Label
	}

	// Every declared path is sent, so rule.Each visits fields the client
	// left out and Required sees them as blank.
	data := make(map[string]any, len(fields))
	for _, f := range fields {
		data[f.Path], _ = Lookup(state, f.Path)
	}

	target := &wrapper{Data: maps.Clone(data)}
	rules := validation.For(target, rule.Field(&target.Data, rule.Each(dispatch{fields: byPath})))

	ctx = context.WithValue(ctx, formKey{}, &form{state: state, labels: labels})
	errs, err := validation.Validator{Rules: rules}.Validate(ctx, validation.Input{
		Target: target,
		Data:   map[string]any{wrapperKey: data},
	})
	if err != nil {
		return nil, err
	}

	return reorder(errs, fields), nil
}

const wrapperKey = "data"

type wrapper struct {
	Data map[string]any `json:"data"`
}

// dispatch runs the rules declared for the field the engine is visiting.
type dispatch struct {
	fields map[string]Field
}

func (dispatch) Implicit() bool { return true }

func (d dispatch) Validate(ctx context.Context, field validation.Field) error {
	f, ok := d.fields[strings.TrimPrefix(field.Path, wrapperKey+".")]
	if !ok {
		return nil
	}

	rules := f.Rules
	if f.Required {
		rules = append([]validation.Rule{rule.Required}, rules...)
	}
	if fm, ok := ctx.Value(formKey{}).(*form); ok {
		ctx = context.WithValue(ctx, formKey{}, &form{state: fm.state, labels: fm.labels, scope: f.Scope})
	}
	for _, r := range rules {
		if field.Empty() && !isImplicit(r) {
			continue
		}
		err := r.Validate(ctx, field)
		if err == nil {
			continue
		}
		var failure *validation.Failure
		if !errors.As(err, &failure) {
			return err
		}

		return labelled(ctx, failure, f, field.Kind())
	}

	return nil
}

// labelled sets the failure's :attribute placeholders to the field's label,
// which the engine would otherwise fill with the wrapper path ("data.title"),
// and picks its message for the locale in ctx: the field's own message for
// the rule, else the rule's own, else the catalogue's (ADR-012).
func labelled(ctx context.Context, failure *validation.Failure, f Field, kind validation.Kind) *validation.Failure {
	out := *failure
	out.Replace = maps.Clone(failure.Replace)
	if out.Replace == nil {
		out.Replace = map[string]string{}
	}
	label := f.Label.Resolve(ctx)
	out.Replace["attribute"] = label
	out.Replace["Attribute"] = upperFirst(label)
	out.Replace["ATTRIBUTE"] = strings.ToUpper(label)
	if message, ok := f.Messages[failure.Rule]; ok {
		out.Message = message.Resolve(ctx)
	} else if out.Message == "" {
		out.Message = catalogued(ctx, failure.Rule, kind)
	}

	return &out
}

// catalogued returns the catalogue's message for rule, in the form for the
// kind of value, as Laravel's messages have one per kind for size rules:
// "validation.max.string". It returns "" when the catalogue has none, so
// the engine's own English message is used.
func catalogued(ctx context.Context, rule string, kind validation.Kind) string {
	if rule == "" {
		return ""
	}
	if text, ok := lang.Lookup(ctx, "validation."+rule+"."+kindKey(kind)); ok {
		return text
	}
	text, _ := lang.Lookup(ctx, "validation."+rule)

	return text
}

func kindKey(kind validation.Kind) string {
	switch kind {
	case validation.Number:
		return "numeric"
	case validation.List:
		return "array"
	case validation.Upload:
		return "file"
	}

	return "string"
}

func isImplicit(r validation.Rule) bool {
	i, ok := r.(interface{ Implicit() bool })

	return ok && i.Implicit()
}

// reorder strips the wrapper prefix from each path and lists the errors in
// the order the fields were declared.
func reorder(errs validation.Errors, fields []Field) validation.Errors {
	byPath := map[string][]string{}
	for path, messages := range errs.All() {
		byPath[strings.TrimPrefix(path, wrapperKey+".")] = messages
	}

	var out validation.Errors
	for _, f := range fields {
		for _, message := range byPath[f.Path] {
			out.Add(f.Path, message)
		}
	}

	return out
}

// Lookup returns the value at a dotted path of nested objects and lists.
func Lookup(state map[string]any, path string) (any, bool) {
	var cur any = state
	for part := range strings.SplitSeq(path, ".") {
		switch node := cur.(type) {
		case map[string]any:
			v, ok := node[part]
			if !ok {
				return nil, false
			}
			cur = v
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(node) {
				return nil, false
			}
			cur = node[i]
		default:
			return nil, false
		}
	}

	return cur, true
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}
