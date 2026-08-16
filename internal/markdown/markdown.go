// Package markdown implements a small, dependency-free Markdown-to-HTML
// renderer covering the subset needed for static sites: headings, bold/italic,
// inline code, links, fenced code blocks, ordered/unordered lists and
// blockquotes.
package markdown

import (
	"html"
	"strings"
)

// Render converts a Markdown document to an HTML fragment (no <html> wrapper).
func Render(src string) string {
	lines := strings.Split(src, "\n")
	var out strings.Builder
	i := 0
	for i < len(lines) {
		line := lines[i]
		switch {
		case strings.TrimSpace(line) == "":
			i++
		case strings.HasPrefix(line, "```"):
			i, _ = renderCode(lines, i, &out)
		case isHeading(line):
			level := headingLevel(line)
			text := strings.TrimSpace(line[level+1:])
			out.WriteString(fmtHeading(level, inline(text)))
			i++
		case strings.HasPrefix(line, "> "):
			i = renderQuote(lines, i, &out)
		case strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* "):
			i = renderList(lines, i, &out, false)
		case isOrderedItem(line):
			i = renderList(lines, i, &out, true)
		default:
			i = renderParagraph(lines, i, &out)
		}
	}
	return out.String()
}

func renderCode(lines []string, i int, out *strings.Builder) (int, string) {
	lang := strings.TrimSpace(strings.TrimPrefix(lines[i], "```"))
	i++
	var buf strings.Builder
	for i < len(lines) && !strings.HasPrefix(lines[i], "```") {
		buf.WriteString(lines[i])
		buf.WriteString("\n")
		i++
	}
	if i < len(lines) {
		i++ // consume closing fence
	}
	out.WriteString("<pre><code")
	if lang != "" {
		out.WriteString(" class=\"language-" + html.EscapeString(lang) + "\"")
	}
	out.WriteString(">")
	out.WriteString(html.EscapeString(buf.String()))
	out.WriteString("</code></pre>\n")
	return i, buf.String()
}

func renderQuote(lines []string, i int, out *strings.Builder) int {
	var buf strings.Builder
	for i < len(lines) && strings.HasPrefix(lines[i], "> ") {
		buf.WriteString(inline(strings.TrimPrefix(lines[i], "> ")))
		buf.WriteString("\n")
		i++
	}
	out.WriteString("<blockquote>\n<p>")
	out.WriteString(buf.String())
	out.WriteString("</p>\n</blockquote>\n")
	return i
}

func renderList(lines []string, i int, out *strings.Builder, ordered bool) int {
	tag := "ul"
	if ordered {
		tag = "ol"
	}
	out.WriteString("<" + tag + ">\n")
	for i < len(lines) {
		var item string
		if ordered {
			if !isOrderedItem(lines[i]) {
				break
			}
			item = strings.TrimSpace(lines[i][strings.Index(lines[i], ".")+1:])
		} else if strings.HasPrefix(lines[i], "- ") || strings.HasPrefix(lines[i], "* ") {
			item = strings.TrimSpace(lines[i][2:])
		} else {
			break
		}
		out.WriteString("<li>" + inline(item) + "</li>\n")
		i++
	}
	out.WriteString("</" + tag + ">\n")
	return i
}

func renderParagraph(lines []string, i int, out *strings.Builder) int {
	var buf strings.Builder
	for i < len(lines) && strings.TrimSpace(lines[i]) != "" &&
		!strings.HasPrefix(lines[i], "```") && !isHeading(lines[i]) &&
		!strings.HasPrefix(lines[i], "> ") &&
		!strings.HasPrefix(lines[i], "- ") && !strings.HasPrefix(lines[i], "* ") &&
		!isOrderedItem(lines[i]) {
		if buf.Len() > 0 {
			buf.WriteString(" ")
		}
		buf.WriteString(lines[i])
		i++
	}
	out.WriteString("<p>" + inline(buf.String()) + "</p>\n")
	return i
}

// ---- inline ----

func inline(s string) string {
	// Escape raw text first, then re-introduce our own tags.
	escaped := html.EscapeString(s)
	escaped = replaceCode(escaped)
	escaped = pairDelim(escaped, "**", "<strong>", "</strong>")
	escaped = pairDelim(escaped, "*", "<em>", "</em>")
	escaped = replaceLinks(escaped)
	return escaped
}

func replaceCode(s string) string {
	var out strings.Builder
	for len(s) > 0 {
		idx := strings.Index(s, "`")
		if idx < 0 {
			out.WriteString(s)
			break
		}
		out.WriteString(s[:idx])
		rest := s[idx+1:]
		end := strings.Index(rest, "`")
		if end < 0 {
			out.WriteString(s[idx:])
			break
		}
		out.WriteString("<code>" + rest[:end] + "</code>")
		s = rest[end+1:]
	}
	return out.String()
}

// pairDelim wraps alternating occurrences of delim in open/close tags. It is
// used so that "**bold**" and "*italic*" do not collide.
func pairDelim(s, delim, open, close string) string {
	parts := strings.Split(s, delim)
	if len(parts) == 1 {
		return s
	}
	var b strings.Builder
	for i, p := range parts {
		if i > 0 {
			if (i-1)%2 == 0 {
				b.WriteString(open)
			} else {
				b.WriteString(close)
			}
		}
		b.WriteString(p)
	}
	if len(parts)%2 == 0 {
		b.WriteString(close) // odd number of delimiters: close the dangling open
	}
	return b.String()
}

func replaceLinks(s string) string {
	var b strings.Builder
	for len(s) > 0 {
		start := strings.Index(s, "[")
		if start < 0 {
			b.WriteString(s)
			break
		}
		end := strings.Index(s[start:], "]")
		if end < 0 {
			b.WriteString(s)
			break
		}
		closeBracket := start + end
		if closeBracket+1 >= len(s) || s[closeBracket+1] != '(' {
			b.WriteString(s[:closeBracket+1])
			s = s[closeBracket+1:]
			continue
		}
		rest := s[closeBracket+2:]
		parenEnd := strings.Index(rest, ")")
		if parenEnd < 0 {
			b.WriteString(s[:closeBracket+2])
			s = rest
			continue
		}
		text := s[start+1 : closeBracket]
		url := rest[:parenEnd]
		b.WriteString(s[:start])
		b.WriteString("<a href=\"" + url + "\">" + text + "</a>")
		s = rest[parenEnd+1:]
	}
	return b.String()
}

// fmtHeading and helpers --------------------------------------------------

func isHeading(line string) bool { return headingLevel(line) > 0 }

func headingLevel(line string) int {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return 0
	}
	if len(line) <= n || line[n] != ' ' {
		return 0
	}
	return n
}

func fmtHeading(level int, body string) string {
	return "<h" + itoa(level) + ">" + body + "</h" + itoa(level) + ">\n"
}

func isOrderedItem(line string) bool {
	idx := strings.Index(line, ".")
	if idx <= 0 || idx > 3 {
		return false
	}
	for _, c := range line[:idx] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(line) > idx+1 && line[idx+1] == ' '
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
