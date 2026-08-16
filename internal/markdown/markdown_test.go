package markdown

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	src := `# Title

A paragraph with **bold** and *italic* and ` + "`code`" + ` and a [link](https://x.io).

- one
- two

1. first
2. second

> a quote

` + "```go\nfmt.Println(\"hi\")\n```" + `
`
	out := Render(src)
	checks := []string{
		"<h1>Title</h1>",
		"<strong>bold</strong>",
		"<em>italic</em>",
		"<code>code</code>",
		`<a href="https://x.io">link</a>`,
		"<ul>",
		"<li>one</li>",
		"<ol>",
		"<li>first</li>",
		"<blockquote>",
		`<pre><code class="language-go">`,
	}
	for _, c := range checks {
		if !strings.Contains(out, c) {
			t.Errorf("expected output to contain %q\n--- got ---\n%s", c, out)
		}
	}
}

func TestRenderEscapesHTML(t *testing.T) {
	out := Render("a <script> alert & co")
	if strings.Contains(out, "<script>") {
		t.Errorf("raw html not escaped: %q", out)
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Errorf("expected escaped script tag, got %q", out)
	}
}

func TestRenderDoubleDigitOrderedList(t *testing.T) {
	out := Render("10. tenth\n11. eleventh\n")
	if !strings.Contains(out, "<ol>") {
		t.Fatalf("expected ordered list for 10./11., got %s", out)
	}
	if !strings.Contains(out, "<li>tenth</li>") || !strings.Contains(out, "<li>eleventh</li>") {
		t.Fatalf("missing list items: %s", out)
	}
}
