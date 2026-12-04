// Package richtext makes user-written HTML and Markdown safe to show. Rich
// editor HTML is sanitized on the server before it is saved and before it
// is rendered, and Markdown is rendered to HTML and sanitized on the server,
// so the browser never parses unchecked markup (S14).
//
// Sanitizing uses bluemonday with allowlists: anything not listed, such as
// scripts, event handlers, styles and javascript: links, is removed.
package richtext

import (
	"bytes"
	"html"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	xhtml "golang.org/x/net/html"
)

var (
	editorOnce   sync.Once
	editorPolicy *bluemonday.Policy

	markdownOnce   sync.Once
	markdownPolicy *bluemonday.Policy
	markdown       goldmark.Markdown
)

var codeLanguage = regexp.MustCompile(`^language-[A-Za-z0-9_+-]+$`)

// editor returns the policy for rich editor HTML: the elements its toolbar
// can produce, links with safe URLs, and nothing else.
func editor() *bluemonday.Policy {
	editorOnce.Do(func() {
		p := bluemonday.NewPolicy()
		p.AllowElements("p", "br", "strong", "b", "em", "i", "u", "s", "del", "strike", "code", "pre",
			"blockquote", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "li", "hr")
		p.AllowAttrs("start").Matching(bluemonday.Integer).OnElements("ol")
		p.AllowAttrs("class").Matching(codeLanguage).OnElements("code")
		p.AllowAttrs("href").OnElements("a")
		p.AllowAttrs("target").Matching(regexp.MustCompile(`^_blank$`)).OnElements("a")
		p.AllowURLSchemes("http", "https", "mailto")
		p.AllowRelativeURLs(true)
		p.RequireParseableURLs(true)
		p.RequireNoFollowOnLinks(true)
		p.RequireNoReferrerOnLinks(true)
		editorPolicy = p
	})

	return editorPolicy
}

// Sanitize returns rich editor HTML with everything outside the editor's
// allowlist removed. A document with no text, such as the editor's empty
// "<p></p>", becomes "".
func Sanitize(input string) string {
	out := editor().Sanitize(input)
	if strings.TrimSpace(Text(out)) == "" {
		return ""
	}

	return out
}

// Markdown renders Markdown (CommonMark with GitHub's tables, strikethrough,
// task lists and autolinks) to sanitized HTML. Raw HTML in the source is
// dropped, not passed through.
func Markdown(source string) string {
	markdownOnce.Do(func() {
		markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))
		p := bluemonday.UGCPolicy()
		p.AllowAttrs("class").Matching(codeLanguage).OnElements("code")
		p.RequireNoReferrerOnLinks(true)
		markdownPolicy = p
	})
	var buf bytes.Buffer
	if err := markdown.Convert([]byte(source), &buf); err != nil {
		// goldmark's renderer only fails when the writer does; a
		// bytes.Buffer doesn't. Show the source as text if it ever does.
		return "<p>" + html.EscapeString(source) + "</p>"
	}

	return markdownPolicy.Sanitize(buf.String())
}

// blocks are the elements that separate words: text on either side of
// them is joined with a space.
var blocks = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true, "br": true, "dd": true, "div": true, "dl": true,
	"dt": true, "figcaption": true, "figure": true, "footer": true, "h1": true, "h2": true, "h3": true, "h4": true,
	"h5": true, "h6": true, "header": true, "hr": true, "li": true, "main": true, "nav": true, "ol": true, "p": true,
	"pre": true, "section": true, "table": true, "td": true, "th": true, "tr": true, "ul": true,
}

// Text returns the text of an HTML fragment, without tags, with entities
// decoded and runs of white space collapsed. The content of script and
// style elements is not text.
func Text(fragment string) string {
	var b strings.Builder
	z := xhtml.NewTokenizer(strings.NewReader(fragment))
	skip := 0
	for {
		switch kind := z.Next(); kind {
		case xhtml.ErrorToken:
			return strings.Join(strings.Fields(b.String()), " ")
		case xhtml.TextToken:
			if skip == 0 {
				b.Write(z.Text())
			}
		case xhtml.StartTagToken, xhtml.EndTagToken, xhtml.SelfClosingTagToken:
			name, _ := z.TagName()
			tag := string(name)
			switch {
			case tag == "script" || tag == "style":
				if kind == xhtml.StartTagToken {
					skip++
				} else if skip > 0 {
					skip--
				}
			case blocks[tag]:
				b.WriteByte(' ')
			}
		}
	}
}

// Length returns the number of characters in the text of an HTML fragment,
// as Text returns it.
func Length(fragment string) int {
	return utf8.RuneCountInString(Text(fragment))
}
