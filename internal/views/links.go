package views

import (
	"fmt"
	"path"
	"strings"
	"unicode"

	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/markdown"
)

// link writes the id of a node as a link from a view to the node's file, which for a node of
// an adapter's type is the tool's file that it reads, and for an item to its heading.
// bondstone: REQ-VEW-006
func (mk *maker) link(view string, n *documents.Node) string {
	to := encode(relative(view, n.Document.Path))
	if n.Item {
		to += "#" + encode(mk.anchorOf(n))
	}
	return "[" + written(n.ID) + "](" + to + ")"
}

// ref writes an id as a link to the first node that has it, by path, or as plain text when it
// names no node.
// bondstone: REQ-VEW-006
func (mk *maker) ref(view, id string) string {
	if n := mk.node(id); n != nil {
		return mk.link(view, n)
	}
	return written(id)
}

// relative gives the path that leads from the folder of a view to a file, both as git records
// them: ../ for each folder to leave, and no ./.
// bondstone: REQ-VEW-006
func relative(view, file string) string {
	var from []string
	if dir := path.Dir(view); dir != "." {
		from = strings.Split(dir, "/")
	}
	to := strings.Split(file, "/")
	same := 0
	for same < len(from) && same < len(to)-1 && from[same] == to[same] {
		same++
	}
	return strings.Repeat("../", len(from)-same) + strings.Join(to[same:], "/")
}

// encode writes every byte but ASCII letters, digits, -, ., _, ~ and / as % and two upper-case
// hexadecimal digits.
// bondstone: REQ-VEW-006
func encode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || isDigit(c) || strings.IndexByte("-._~/", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// anchorOf gives the anchor of the heading of an item. The headings of a document are read
// once, from its body, since a host shows frontmatter as no heading.
// bondstone: REQ-VEW-006
func (mk *maker) anchorOf(n *documents.Node) string {
	d := n.Document
	byLine, read := mk.anchors[d]
	if !read {
		before, _ := d.Source.Pos(d.BodyStart)
		headings := markdown.Headings(d.Source.Text[d.BodyStart:])
		for i := range headings {
			headings[i].Line += before - 1
		}
		byLine = anchors(headings)
		mk.anchors[d] = byLine
	}
	return byLine[n.Heading.Line]
}

// anchors gives the anchor of each heading of a document, by its line, by GitHub's rule: its
// text in lower case, only its letters, digits, spaces, - and _, each space written as -, and
// -1, -2 and so on added for the earlier headings that give the same anchor.
// bondstone: REQ-VEW-006
func anchors(headings []markdown.ShownHeading) map[int]string {
	byLine, earlier := map[int]string{}, map[string]int{}
	for _, h := range headings {
		a := strings.Map(func(r rune) rune {
			switch {
			case r == ' ':
				return '-'
			case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
				return r
			}
			return -1
		}, strings.ToLower(h.Text))
		byLine[h.Line] = a
		if n := earlier[a]; n > 0 {
			byLine[h.Line] = fmt.Sprintf("%s-%d", a, n)
		}
		earlier[a]++
	}
	return byLine
}
