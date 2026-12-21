package markdown

import (
	"html"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// ShownHeading is a heading as a reader sees it.
type ShownHeading struct {
	Line int    // from 1, in the text given
	Text string // without the marks of the heading, of inline code, of emphasis and of links
}

// Headings gives every heading of a text whose line endings are LF, at any depth, in order:
// code spans as their content, emphasis and links as their text, and nothing of raw HTML.
// bondstone: REQ-VEW-006
func Headings(s string) []ShownHeading {
	src := []byte(s)
	root := goldmark.DefaultParser().Parse(text.NewReader(src))
	var out []ShownHeading
	line, counted := 1, 0
	ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !ok || !entering {
			return ast.WalkContinue, nil
		}
		line += strings.Count(s[counted:h.Pos()], "\n")
		counted = h.Pos()
		var b strings.Builder
		shown(&b, h, src)
		out = append(out, ShownHeading{Line: line, Text: strings.TrimSpace(b.String())})
		return ast.WalkSkipChildren, nil
	})
	return out
}

// shown writes the text that the children of a node show.
func shown(b *strings.Builder, n ast.Node, src []byte) {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch c := c.(type) {
		case *ast.Text:
			v := string(c.Segment.Value(src))
			if c.IsRaw() {
				// The content of a code span, where a line ending is a space.
				b.WriteString(strings.ReplaceAll(v, "\n", " "))
			} else {
				b.WriteString(unescaped(v))
			}
			if c.SoftLineBreak() || c.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(c.Value)
		case *ast.AutoLink:
			b.Write(c.Label(src))
		case *ast.RawHTML, *ast.Image:
		default:
			shown(b, c, src)
		}
	}
}

// unescaped reads the backslash escapes and the character references of a text.
func unescaped(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if i+1 < len(s) && util.IsPunct(s[i+1]) {
				i++
			}
		case '&':
			if end := strings.IndexByte(s[i:], ';'); end > 1 {
				ref := s[i : i+end+1]
				if read := html.UnescapeString(ref); read != ref && !strings.ContainsAny(ref[1:], "& ") {
					b.WriteString(read)
					i += end
					continue
				}
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
