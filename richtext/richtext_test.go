package richtext

import (
	"strings"
	"testing"
)

func TestSanitizeKeepsWhatTheEditorMakes(t *testing.T) {
	in := `<h2>Title</h2><p>Some <strong>bold</strong>, <em>italic</em>, <u>underlined</u> and <s>struck</s> text with <code>code</code>.</p>` +
		`<ul><li><p>one</p></li></ul><ol start="3"><li><p>three</p></li></ol><blockquote><p>quoted</p></blockquote>` +
		`<pre><code class="language-go">fmt.Println("hi")</code></pre><hr>`
	got := Sanitize(in)
	for _, want := range []string{"<h2>Title</h2>", "<strong>bold</strong>", "<em>italic</em>", "<u>underlined</u>", "<s>struck</s>",
		"<code>code</code>", `<ol start="3">`, "<blockquote>", `<code class="language-go">`, "<hr>"} {
		if !strings.Contains(got, want) {
			t.Errorf("Sanitize dropped %s:\n%s", want, got)
		}
	}
}

func TestSanitizeRemovesWhatIsUnsafe(t *testing.T) {
	cases := map[string]string{
		`<p>hi<script>alert(1)</script></p>`:                        "<script",
		`<p onclick="alert(1)">hi</p>`:                              "onclick",
		`<p><a href="javascript:alert(1)">x</a></p>`:                "javascript:",
		`<p><a href="JaVaScRiPt:alert(1)">x</a></p>`:                "alert",
		`<p><a href="data:text/html;base64,PHNjcmlwdD4=">x</a></p>`: "data:",
		`<p><img src=x onerror=alert(1)>hi</p>`:                     "<img",
		`<p style="background:url(javascript:alert(1))">hi</p>`:     "style",
		`<iframe src="https://evil.example"></iframe><p>hi</p>`:     "<iframe",
		`<p><code class="x onmouseover=alert(1)">hi</code></p>`:     "onmouseover",
		`<svg><g onload="alert(1)"></g></svg><p>hi</p>`:             "<svg",
	}
	for in, bad := range cases {
		if got := Sanitize(in); strings.Contains(strings.ToLower(got), strings.ToLower(bad)) {
			t.Errorf("Sanitize(%q) = %q, still has %q", in, got, bad)
		}
	}
}

func TestSanitizeMakesLinksSafe(t *testing.T) {
	got := Sanitize(`<p><a href="https://example.com" target="_blank">x</a> <a href="/posts/1" target="_top">y</a></p>`)
	if !strings.Contains(got, `href="https://example.com"`) || !strings.Contains(got, `target="_blank"`) {
		t.Errorf("Sanitize dropped a safe link: %s", got)
	}
	if !strings.Contains(got, `rel="nofollow noreferrer"`) {
		t.Errorf("Sanitize didn't mark links nofollow noreferrer: %s", got)
	}
	if strings.Contains(got, "_top") {
		t.Errorf("Sanitize kept a target other than _blank: %s", got)
	}
}

func TestSanitizeEmptiesADocumentWithoutText(t *testing.T) {
	for _, in := range []string{"", "<p></p>", "<p> </p><p><br></p>", "<script>x</script>"} {
		if got := Sanitize(in); got != "" {
			t.Errorf("Sanitize(%q) = %q, want empty", in, got)
		}
	}
}

func TestMarkdownRendersAndSanitizes(t *testing.T) {
	got := Markdown("# Title\n\nSome **bold** and ~~struck~~ text, a [link](https://example.com) and <script>alert(1)</script>.\n\n" +
		"| a | b |\n|---|---|\n| 1 | 2 |\n\n```go\nfmt.Println()\n```\n\n[bad](javascript:alert(1))")
	for _, want := range []string{"<h1", "Title</h1>", "<strong>bold</strong>", "<del>struck</del>", `href="https://example.com"`, "<table>", `<code class="language-go">`} {
		if !strings.Contains(got, want) {
			t.Errorf("Markdown output lacks %s:\n%s", want, got)
		}
	}
	for _, bad := range []string{"<script", "javascript:"} {
		if strings.Contains(got, bad) {
			t.Errorf("Markdown output has %s:\n%s", bad, got)
		}
	}
}

func TestTextAndLength(t *testing.T) {
	if got := Text("<p>Hello <strong>wörld</strong></p><p>&amp; more</p>"); got != "Hello wörld & more" {
		t.Errorf("Text = %q", got)
	}
	if got := Length("<p>wörld</p>"); got != 5 {
		t.Errorf("Length = %d, want 5", got)
	}
}

func TestTextLeavesOutScripts(t *testing.T) {
	if got := Text("<p>a<script>var x = 1</script>b</p><style>p{}</style><p>c</p>"); got != "ab c" {
		t.Errorf("Text = %q, want %q", got, "ab c")
	}
}
