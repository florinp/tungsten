package form

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/richtext"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// ToolbarSeparator separates groups of toolbar buttons.
const ToolbarSeparator = "|"

// The rich editor's toolbar buttons, in their default order.
var richToolbar = []string{
	"bold", "italic", "underline", "strike", "code", "|",
	"h2", "h3", "|",
	"bulletList", "orderedList", "blockquote", "codeBlock", "|",
	"link", "|",
	"undo", "redo",
}

// The markdown editor's toolbar buttons, in their default order.
var markdownToolbar = []string{
	"bold", "italic", "strike", "code", "|",
	"heading", "|",
	"bulletList", "orderedList", "blockquote", "codeBlock", "|",
	"link",
}

// RichEditorField edits formatted text with Tiptap, stored as HTML. The
// HTML is sanitized on the server before it is saved and before a saved
// value is shown, so a crafted request or a value written elsewhere can't
// carry scripts (richtext.Sanitize). Show it elsewhere with
// entry.Text(name).HTML() or t.Text(name).HTML().
//
// Its UI is the opt-in registry item "rich-editor" (laravel
// tungsten:install --with rich-editor); Tiptap loads only on pages that
// show the field.
type RichEditorField struct {
	FieldBase[*RichEditorField]
	placeholder lang.Text
	toolbar     []string
	minLength   int
	maxLength   int
}

// RichEditor returns a rich editor bound to the state path name.
func RichEditor(name string) *RichEditorField {
	f := &RichEditorField{toolbar: richToolbar}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Placeholder sets the text shown while the editor is empty.
func (f *RichEditorField) Placeholder(text lang.Text) *RichEditorField {
	f.placeholder = text

	return f
}

// Toolbar sets the toolbar's buttons, in order: "bold", "italic",
// "underline", "strike", "code", "h2", "h3", "bulletList", "orderedList",
// "blockquote", "codeBlock", "link", "undo" and "redo", with
// ToolbarSeparator between groups. Text pasted into the editor keeps only
// what these buttons can make.
func (f *RichEditorField) Toolbar(buttons ...string) *RichEditorField {
	f.toolbar = buttons

	return f
}

// DisableToolbarButtons removes buttons from the toolbar.
func (f *RichEditorField) DisableToolbarButtons(buttons ...string) *RichEditorField {
	f.toolbar = without(f.toolbar, buttons)

	return f
}

// MinLength requires at least n characters of text, not counting markup.
func (f *RichEditorField) MinLength(n int) *RichEditorField {
	f.minLength = n

	return f
}

// MaxLength allows at most n characters of text, not counting markup.
func (f *RichEditorField) MaxLength(n int) *RichEditorField {
	f.maxLength = n

	return f
}

// SanitizeState removes markup the editor can't make from the value.
func (f *RichEditorField) SanitizeState(value any) any {
	if html, ok := value.(string); ok {
		return richtext.Sanitize(html)
	}

	return value
}

func (f *RichEditorField) typeRules(schema.Context) []validation.Rule {
	return []validation.Rule{rule.String, textLength{min: f.minLength, max: f.maxLength, required: f.required}}
}

// Node renders the field.
func (f *RichEditorField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.rich-editor", wire.RichEditorProps{
		FieldProps:  f.props(at),
		Placeholder: string(f.placeholder),
		Toolbar:     slices.Clone(f.toolbar),
		MaxLength:   f.maxLength,
	}), nil
}

// textLength checks the length of rich text's text, after sanitizing, so
// markup neither counts nor hides an empty document. On a required field
// it also fails a document with no text, such as "<p></p>".
type textLength struct {
	min, max int
	required bool
}

func (r textLength) Implicit() bool { return r.required }

func (r textLength) Validate(_ context.Context, field validation.Field) error {
	html, _ := field.Value.(string)
	n := richtext.Length(richtext.Sanitize(html))
	switch {
	case r.required && n == 0:
		return &validation.Failure{Rule: "required"}
	case n == 0:
		return nil
	case r.min > 0 && n < r.min:
		return &validation.Failure{Rule: "min", Replace: map[string]string{"min": strconv.Itoa(r.min)}}
	case r.max > 0 && n > r.max:
		return &validation.Failure{Rule: "max", Replace: map[string]string{"max": strconv.Itoa(r.max)}}
	}

	return nil
}

// MarkdownEditorField edits Markdown in a textarea with a formatting
// toolbar and a preview tab. The value is the Markdown text; show it
// rendered and sanitized on the server with entry.Text(name).Markdown() or
// t.Text(name).Markdown().
//
// Its UI is the opt-in registry item "markdown-editor" (laravel
// tungsten:install --with markdown-editor); the preview's Markdown
// renderer loads only when the preview tab opens.
type MarkdownEditorField struct {
	FieldBase[*MarkdownEditorField]
	placeholder lang.Text
	toolbar     []string
	rows        int
	minLength   int
	maxLength   int
}

// MarkdownEditor returns a markdown editor bound to the state path name.
func MarkdownEditor(name string) *MarkdownEditorField {
	f := &MarkdownEditorField{toolbar: markdownToolbar, rows: 10}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Placeholder sets the text shown while the editor is empty.
func (f *MarkdownEditorField) Placeholder(text lang.Text) *MarkdownEditorField {
	f.placeholder = text

	return f
}

// Toolbar sets the toolbar's buttons, in order: "bold", "italic",
// "strike", "code", "heading", "bulletList", "orderedList", "blockquote",
// "codeBlock" and "link", with ToolbarSeparator between groups.
func (f *MarkdownEditorField) Toolbar(buttons ...string) *MarkdownEditorField {
	f.toolbar = buttons

	return f
}

// DisableToolbarButtons removes buttons from the toolbar.
func (f *MarkdownEditorField) DisableToolbarButtons(buttons ...string) *MarkdownEditorField {
	f.toolbar = without(f.toolbar, buttons)

	return f
}

// Rows sets the editor's height in lines.
func (f *MarkdownEditorField) Rows(n int) *MarkdownEditorField {
	f.rows = n

	return f
}

// MinLength requires at least n characters of Markdown.
func (f *MarkdownEditorField) MinLength(n int) *MarkdownEditorField {
	f.minLength = n

	return f
}

// MaxLength allows at most n characters of Markdown.
func (f *MarkdownEditorField) MaxLength(n int) *MarkdownEditorField {
	f.maxLength = n

	return f
}

func (f *MarkdownEditorField) typeRules(schema.Context) []validation.Rule {
	rules := []validation.Rule{rule.String}
	if f.minLength > 0 {
		rules = append(rules, rule.Min(f.minLength))
	}
	if f.maxLength > 0 {
		rules = append(rules, rule.Max(f.maxLength))
	}

	return rules
}

// Node renders the field.
func (f *MarkdownEditorField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.markdown-editor", wire.MarkdownEditorProps{
		FieldProps:  f.props(at),
		Placeholder: string(f.placeholder),
		Toolbar:     slices.Clone(f.toolbar),
		Rows:        f.rows,
		MaxLength:   f.maxLength,
	}), nil
}

// CodeEditorField edits code with CodeMirror, with syntax highlighting for
// its language. The value is the code as text.
//
// Its UI is the opt-in registry item "code-editor" (laravel
// tungsten:install --with code-editor); CodeMirror and the language load
// only on pages that show the field.
type CodeEditorField struct {
	FieldBase[*CodeEditorField]
	language    wire.CodeLanguage
	wrap        bool
	lineNumbers bool
	minHeight   int
	maxHeight   int
}

// CodeEditor returns a code editor bound to the state path name, for plain
// text until Language sets one.
func CodeEditor(name string) *CodeEditorField {
	f := &CodeEditorField{lineNumbers: true, minHeight: 160}
	f.FieldBase = newFieldBase(f, name)

	return f
}

// Language sets the code's language, such as wire.CodeJSON. JSON code must
// also parse as JSON.
func (f *CodeEditorField) Language(l wire.CodeLanguage) *CodeEditorField {
	f.language = l

	return f
}

// Wrap wraps long lines instead of scrolling them.
func (f *CodeEditorField) Wrap() *CodeEditorField {
	f.wrap = true

	return f
}

// LineNumbers sets whether line numbers show; they do by default.
func (f *CodeEditorField) LineNumbers(on bool) *CodeEditorField {
	f.lineNumbers = on

	return f
}

// Height bounds the editor's height in pixels; it grows with the code
// between min and max. A max of 0 lets it grow without bound.
func (f *CodeEditorField) Height(min, max int) *CodeEditorField {
	f.minHeight, f.maxHeight = min, max

	return f
}

func (f *CodeEditorField) typeRules(schema.Context) []validation.Rule {
	rules := []validation.Rule{rule.String}
	if f.language == wire.CodeJSON {
		rules = append(rules, rule.JSON)
	}

	return rules
}

// Node renders the field.
func (f *CodeEditorField) Node(_ schema.Context, at schema.Location) (wire.Node, error) {
	return f.node(at, "field.code-editor", wire.CodeEditorProps{
		FieldProps:  f.props(at),
		Language:    f.language,
		Wrap:        f.wrap,
		LineNumbers: f.lineNumbers,
		MinHeight:   f.minHeight,
		MaxHeight:   f.maxHeight,
	}), nil
}

// without returns buttons less the ones in drop, and no separator at
// either end or twice in a row.
func without(buttons, drop []string) []string {
	var out []string
	for _, b := range buttons {
		if slices.Contains(drop, b) {
			continue
		}
		if b == ToolbarSeparator && (len(out) == 0 || out[len(out)-1] == ToolbarSeparator) {
			continue
		}
		out = append(out, b)
	}
	if len(out) > 0 && out[len(out)-1] == ToolbarSeparator {
		out = out[:len(out)-1]
	}

	return out
}
