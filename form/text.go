package form

import (
	"fmt"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// TextComponent shows a label and read-only text, such as a computed
// summary (Filament's Placeholder). It holds no state and is never saved.
type TextComponent struct {
	schema.ComponentBase[*TextComponent]
	name       string
	label      lang.Text
	content    lang.Text
	contentFn  func(c schema.Context) (string, error)
	helperText lang.Text
}

// Text returns read-only text named name, labelled with the name in words.
func Text(name string) *TextComponent {
	t := &TextComponent{name: name}
	t.ComponentBase = schema.NewComponentBase(t)

	return t
}

// Label sets the label shown above the text.
func (t *TextComponent) Label(label lang.Text) *TextComponent {
	t.label = label

	return t
}

// Content sets the text.
func (t *TextComponent) Content(text lang.Text) *TextComponent {
	t.content = text

	return t
}

// ContentUsing computes the text on the server. Pair it with DependsOn to
// recompute it when the fields it reads change.
func (t *TextComponent) ContentUsing(fn func(c schema.Context) (string, error)) *TextComponent {
	t.contentFn = fn

	return t
}

// HelperText sets the text shown below the content.
func (t *TextComponent) HelperText(text lang.Text) *TextComponent {
	t.helperText = text

	return t
}

// ID returns the component's node ID.
func (t *TextComponent) ID(at schema.Location) string { return at.LayoutID("text", t.name) }

// Node renders the component.
func (t *TextComponent) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	content := t.content
	if t.contentFn != nil {
		text, err := t.contentFn(c)
		if err != nil {
			return wire.Node{}, fmt.Errorf("form: computing text %s: %w", t.name, err)
		}
		content = lang.Text(text)
	}
	label := t.label
	if label == "" {
		label = lang.Text(schema.Headline(t.name))
	}

	return wire.Node{
		ID:   t.ID(at),
		Type: "field.text",
		Props: wire.TextProps{
			Label:      string(label),
			Content:    string(content),
			HelperText: string(t.helperText),
		},
	}, nil
}
