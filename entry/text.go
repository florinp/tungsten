package entry

import (
	"context"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/number"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/internal/format"
	"github.com/florinp/tungsten/richtext"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// TextEntry shows a value as text, or as a badge.
type TextEntry struct {
	EntryBase[*TextEntry]
	badge     bool
	bulleted  bool
	formatFn  func(c schema.Context, value any) string
	color     theme.Color
	colorFn   func(c schema.Context, value any) theme.Color
	icon      icon.Icon
	iconFn    func(c schema.Context, value any) icon.Icon
	limit     int
	layout    string
	since     bool
	numeric   bool
	decimals  int
	currency  string
	listLimit int
	// markup is "markdown" or "html" when the value is shown as sanitized
	// HTML.
	markup string
	// whole formats the record as a whole, as TextOf does, so a list
	// value is not split into items.
	whole bool
}

// Text returns an entry showing the value at name, such as "title" or
// "author.name", as text. A value that is a list, such as "tags.name",
// shows as a list.
func Text(name string) *TextEntry {
	e := &TextEntry{}
	e.EntryBase = newEntryBase(e, name)

	return e
}

// TextOf returns a text entry whose text fn makes from the record, typed:
//
//	entry.TextOf("byline", func(p models.Post) string { return "By " + p.Author.Name })
//
// Its name need not be a field of the record.
func TextOf[T any](name string, fn func(rec T) string) *TextEntry {
	e := Text(name)
	e.computed = true
	e.whole = true
	e.formatFn = func(c schema.Context, _ any) string {
		rec, ok := schema.RecordOf[T](c)
		if !ok {
			return ""
		}
		return fn(*rec)
	}

	return e
}

// Badge returns an entry showing the value at name as a badge, coloured
// by Color or ColorUsing. A list shows one badge per item.
func Badge(name string) *TextEntry {
	e := Text(name)
	e.badge = true

	return e
}

// FormatUsing sets the text shown for the value, or for each item of a
// list.
func (e *TextEntry) FormatUsing(fn func(c schema.Context, value any) string) *TextEntry {
	e.formatFn = fn

	return e
}

// Color sets the text's or badge's colour, such as theme.Success.
func (e *TextEntry) Color(c theme.Color) *TextEntry {
	e.color = c

	return e
}

// ColorUsing sets the colour per value, or per item of a list.
func (e *TextEntry) ColorUsing(fn func(c schema.Context, value any) theme.Color) *TextEntry {
	e.colorFn = fn

	return e
}

// Icon sets an icon shown before the text.
func (e *TextEntry) Icon(i icon.Icon) *TextEntry {
	e.icon = i

	return e
}

// IconUsing sets the icon per value, or per item of a list.
func (e *TextEntry) IconUsing(fn func(c schema.Context, value any) icon.Icon) *TextEntry {
	e.iconFn = fn

	return e
}

// Limit cuts text longer than chars characters, ending it with "…". The
// full text shows as the tooltip.
func (e *TextEntry) Limit(chars int) *TextEntry {
	e.limit = chars

	return e
}

// Markdown renders the value as Markdown, to HTML sanitized on the server
// (richtext.Markdown). With Limit, the text is cut and shown without
// formatting.
func (e *TextEntry) Markdown() *TextEntry {
	e.markup = "markdown"

	return e
}

// HTML shows the value as HTML, such as a rich editor's, sanitized on the
// server with the rich editor's allowlist (richtext.Sanitize). With Limit,
// the text is cut and shown without formatting.
func (e *TextEntry) HTML() *TextEntry {
	e.markup = "html"

	return e
}

// LimitList shows at most n items of a list.
func (e *TextEntry) LimitList(n int) *TextEntry {
	e.listLimit = n

	return e
}

// Bulleted shows a list as bullet points rather than on one line.
func (e *TextEntry) Bulleted() *TextEntry {
	e.bulleted = true

	return e
}

// DateTimeFormat formats a time value with a Go layout, such as
// "2006-01-02". Times are shown in UTC.
func (e *TextEntry) DateTimeFormat(layout string) *TextEntry {
	e.layout = layout

	return e
}

// DateTime formats a time value as a date and time, such as "Dec 3, 2026
// 14:30".
func (e *TextEntry) DateTime() *TextEntry { return e.DateTimeFormat("Jan 2, 2006 15:04") }

// Date formats a time value as a date, such as "Dec 3, 2026".
func (e *TextEntry) Date() *TextEntry { return e.DateTimeFormat("Jan 2, 2006") }

// Time formats a time value as a time of day, such as "14:30".
func (e *TextEntry) Time() *TextEntry { return e.DateTimeFormat("15:04") }

// Since shows a time value relative to now, such as "3 days ago", with the
// time itself as the tooltip.
func (e *TextEntry) Since() *TextEntry {
	if e.layout == "" {
		e.layout = "Jan 2, 2006 15:04"
	}
	e.since = true

	return e
}

// Numeric formats a number with thousands separators and decimals places,
// such as "1,204.50".
func (e *TextEntry) Numeric(decimals int) *TextEntry {
	e.numeric = true
	e.decimals = decimals

	return e
}

// Money formats a number as an amount in currency, such as "EUR".
func (e *TextEntry) Money(currency string) *TextEntry {
	e.currency = currency

	return e
}

// Node renders the entry.
func (e *TextEntry) Node(c schema.Context, at schema.Location) (wire.Node, error) {
	raw, err := e.state(c)
	if err != nil {
		return wire.Node{}, err
	}

	var value wire.EntryValue
	if list, ok := raw.([]any); ok && !e.whole {
		if e.listLimit > 0 && len(list) > e.listLimit {
			list = list[:e.listLimit]
		}
		texts := make([]string, 0, len(list))
		for _, item := range list {
			v := e.value(c, item)
			if v.Text == "" {
				continue
			}
			value.Items = append(value.Items, v)
			texts = append(texts, v.Text)
		}
		value.Text = strings.Join(texts, ", ")
		value.Copy = value.Text
	} else {
		value = e.value(c, raw)
	}
	value.URL = e.link(c)

	return e.node(at, "entry.text", wire.TextEntryProps{EntryProps: e.props(), Value: value, Badge: e.badge, Bulleted: e.bulleted}), nil
}

// value formats one value.
func (e *TextEntry) value(c schema.Context, raw any) wire.EntryValue {
	var v wire.EntryValue
	switch {
	case e.formatFn != nil:
		v.Text = e.formatFn(c, raw)
	case e.layout != "":
		v = timeValue(c, raw, e.layout, e.since)
	case e.currency != "" || e.numeric:
		v.Text = numberText(c, raw, e.numeric, e.decimals, e.currency)
	default:
		v.Text = format.Text(c, raw)
	}
	v.Copy = format.Text(context.Background(), raw)
	if e.markup != "" {
		v.HTML = markup(e.markup, v.Text)
		v.Text = richtext.Text(v.HTML)
	}
	if e.limit > 0 && utf8.RuneCountInString(v.Text) > e.limit {
		v.Tooltip = v.Text
		v.Text = strings.TrimSpace(string([]rune(v.Text)[:e.limit])) + "…"
		v.HTML = ""
	}
	v.Color = string(e.color)
	if e.colorFn != nil {
		v.Color = string(e.colorFn(c, raw))
	}
	v.Icon = string(e.icon)
	if e.iconFn != nil {
		v.Icon = string(e.iconFn(c, raw))
	}

	return v
}

// markup renders text as the sanitized HTML of kind: "markdown" or "html".
func markup(kind, text string) string {
	if kind == "markdown" {
		return richtext.Markdown(text)
	}

	return richtext.Sanitize(text)
}

func timeValue(ctx context.Context, raw any, layout string, since bool) wire.EntryValue {
	at, ok := format.ParseTime(raw)
	if !ok {
		return wire.EntryValue{Text: format.Text(ctx, raw)}
	}
	formatted := at.UTC().Format(layout)
	if since {
		return wire.EntryValue{Text: format.Since(ctx, at, date.Now(ctx)), Tooltip: formatted}
	}

	return wire.EntryValue{Text: formatted}
}

func numberText(ctx context.Context, raw any, numeric bool, decimals int, currency string) string {
	n, ok := raw.(float64)
	if !ok {
		return format.Text(ctx, raw)
	}
	if currency != "" {
		return number.Currency(n, currency)
	}
	if numeric {
		return number.Format(n, decimals)
	}

	return format.Text(ctx, raw)
}
