// Package form holds the form fields.
//
// Each field is a pointer builder created by a constructor named after its
// Filament counterpart, such as TextInput("title"). Methods shared by every
// field live on the embedded FieldBase and schema.ComponentBase, and return
// the concrete field type, so chains such as
// form.TextInput("title").Label("Title").MaxLength(255) keep their type
// (ADR-005).
package form

import (
	"time"

	"go.laravel.com/validation"

	"github.com/florinp/tungsten/cond"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// Field returns a reference to the state at path, for conditions such as
// form.Field("status").Eq("published"). Inside a repeater item, path is
// relative to the item; start it with "/" to read from the form's root.
func Field(path string) cond.Ref { return cond.Field(path) }

// OnOperation is a condition that holds for the given operations, such as
// form.OnOperation(schema.Edit).
func OnOperation(ops ...schema.Operation) cond.Condition {
	names := make([]string, len(ops))
	for i, op := range ops {
		names[i] = string(op)
	}

	return cond.OnOperation(names...)
}

// LiveOption sets when a live field asks the server to re-evaluate.
type LiveOption func(l *wire.Live)

// OnBlur evaluates when the field loses focus with a changed value, rather
// than on every change.
func OnBlur() LiveOption {
	return func(l *wire.Live) { l.On = wire.LiveOnBlur }
}

// Debounce evaluates once the value has stopped changing for d.
func Debounce(d time.Duration) LiveOption {
	return func(l *wire.Live) {
		l.On = wire.LiveOnDebounce
		l.Debounce = int(d.Milliseconds())
	}
}

// FieldBase holds what every field shares. S is the concrete field type.
type FieldBase[S any] struct {
	schema.ComponentBase[S]
	self         S
	name         string
	label        lang.Text
	hiddenLabel  bool
	helperText   lang.Text
	hint         lang.Text
	required     bool
	requiredWhen *cond.Condition
	readOnly     bool
	autofocus    bool
	defaultVal   any
	rules        []validation.Rule
	messages     map[string]lang.Text
	virtual      bool
	unique       bool
	live         *wire.Live
	afterUpdated func(c schema.Context, set schema.Setter) error
}

func newFieldBase[S any](self S, name string) FieldBase[S] {
	return FieldBase[S]{ComponentBase: schema.NewComponentBase(self), self: self, name: name}
}

// Name returns the field's state path.
func (b *FieldBase[S]) Name() string { return b.name }

// ID returns the field's node ID at at.
func (b *FieldBase[S]) ID(at schema.Location) string { return at.FieldID(b.name) }

// Label sets the field's label. The default is the name in words, such as
// "Published at" for "published_at".
func (b *FieldBase[S]) Label(label lang.Text) S {
	b.label = label

	return b.self
}

// HiddenLabel keeps the label for screen readers and messages, but does not
// show it.
func (b *FieldBase[S]) HiddenLabel() S {
	b.hiddenLabel = true

	return b.self
}

// HelperText sets the text shown below the field.
func (b *FieldBase[S]) HelperText(text lang.Text) S {
	b.helperText = text

	return b.self
}

// Hint sets short text shown beside the label.
func (b *FieldBase[S]) Hint(text lang.Text) S {
	b.hint = text

	return b.self
}

// Required marks the field required, on the server and in the browser.
func (b *FieldBase[S]) Required() S {
	b.required = true

	return b.self
}

// RequiredWhen makes the field required while c holds. The browser shows
// the field as required as the user types; the server checks c again on
// submit.
func (b *FieldBase[S]) RequiredWhen(c cond.Condition) S {
	b.requiredWhen = &c

	return b.self
}

// ReadOnly shows the field's value without letting the user change it. The
// value is still submitted; use Disabled to also leave it out.
func (b *FieldBase[S]) ReadOnly() S {
	b.readOnly = true

	return b.self
}

// Autofocus focuses the field when the page opens.
func (b *FieldBase[S]) Autofocus() S {
	b.autofocus = true

	return b.self
}

// Default sets the field's value on create forms, and in new repeater items.
func (b *FieldBase[S]) Default(value any) S {
	b.defaultVal = value

	return b.self
}

// Rules adds Laravel for Go validation rules to the field, run after the
// rules its builder methods declare.
func (b *FieldBase[S]) Rules(rules ...validation.Rule) S {
	b.rules = append(b.rules, rules...)

	return b.self
}

// ValidationMessage replaces the message of the rule named rule, such as
// "required" or "max", for this field. Placeholders such as :attribute
// still expand.
func (b *FieldBase[S]) ValidationMessage(rule string, message lang.Text) S {
	if b.messages == nil {
		b.messages = map[string]lang.Text{}
	}
	b.messages[rule] = message

	return b.self
}

// Dehydrated(false) validates the field but never saves it, such as a
// password confirmation. Such a field need not be a column of the model.
func (b *FieldBase[S]) Dehydrated(saved bool) S {
	b.virtual = !saved

	return b.self
}

// Unique checks that no other record has the field's value in its column.
// On edit, the record being edited is ignored.
func (b *FieldBase[S]) Unique() S {
	b.unique = true

	return b.self
}

// Live sends the field's changes to the server, which runs its
// AfterStateUpdated hook and re-renders the components that depend on it.
// By default every change is sent; pass OnBlur() or Debounce(d) to send
// fewer (ADR-002).
func (b *FieldBase[S]) Live(opts ...LiveOption) S {
	b.live = &wire.Live{On: wire.LiveOnChange}
	for _, opt := range opts {
		opt(b.live)
	}

	return b.self
}

// AfterStateUpdated runs fn on the server when the field changes, so it can
// write other fields through set. It makes the field live, on change unless
// Live says otherwise.
func (b *FieldBase[S]) AfterStateUpdated(fn func(c schema.Context, set schema.Setter) error) S {
	b.afterUpdated = fn
	if b.live == nil {
		b.live = &wire.Live{On: wire.LiveOnChange}
	}

	return b.self
}

// FieldInfo describes the field for filling, validating and saving.
func (b *FieldBase[S]) FieldInfo(c schema.Context) schema.FieldInfo {
	var specific []validation.Rule
	if typed, ok := any(b.self).(interface {
		typeRules(c schema.Context) []validation.Rule
	}); ok {
		specific = typed.typeRules(c)
	}

	return schema.FieldInfo{
		Name:              b.name,
		Label:             b.labelText(),
		Required:          b.required,
		RequiredWhen:      b.requiredWhen,
		Rules:             append(specific, b.rules...),
		Messages:          b.messages,
		Default:           b.defaultVal,
		Virtual:           b.virtual,
		Unique:            b.unique,
		AfterStateUpdated: b.afterUpdated,
	}
}

func (b *FieldBase[S]) labelText() lang.Text {
	if b.label != "" {
		return b.label
	}
	if b.name == "" {
		return lang.Key("forms.value")
	}

	return lang.Text(schema.Headline(b.name))
}

// props returns the props every field shares. Fields in a repeater item
// template carry their default, which new items start with.
func (b *FieldBase[S]) props(at schema.Location) wire.FieldProps {
	p := wire.FieldProps{
		Label:       string(b.labelText()),
		HiddenLabel: b.hiddenLabel,
		HelperText:  string(b.helperText),
		Hint:        string(b.hint),
		Required:    b.required,
		ReadOnly:    b.readOnly,
		Autofocus:   b.autofocus,
	}
	if at.Prefix != "" {
		p.Default = b.defaultVal
	}

	return p
}

func (b *FieldBase[S]) node(at schema.Location, typ string, props any) wire.Node {
	return wire.Node{
		ID:       at.FieldID(b.name),
		Type:     typ,
		Path:     at.Path(b.name),
		Props:    props,
		Required: b.requiredWhen,
		Live:     b.live,
	}
}
