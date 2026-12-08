// Package markdown reads the body of a document as CommonMark and says where its blocks and
// its code are. It is the only code that imports goldmark.
package markdown

import (
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Kind is the kind of a block.
type Kind int

const (
	Other Kind = iota
	Heading
	Paragraph
)

// Doc is a body, read. Offsets are into the text that was parsed.
type Doc struct {
	Blocks []Block // the top-level blocks, in order
	Code   []Range // every code block and code span, at any depth, in order
}

// Block is one top-level block.
type Block struct {
	Kind       Kind
	Start, End int    // End is past the block; for another block it is where the next one starts
	Level      int    // of a heading
	Text       string // of a heading: its content as written
	Lines      []Line // of a paragraph
}

// Line is one line of a paragraph, without its indentation and its line ending.
type Line struct {
	Start int
	Text  string
}

// Range is a part of the text.
type Range struct{ Start, End int }

var atxRe = regexp.MustCompile(`^#{1,6}([ \t\n]|$)`)

// Parse reads a text whose line endings are LF.
func Parse(s string) Doc {
	src := []byte(s)
	root := goldmark.DefaultParser().Parse(text.NewReader(src))
	var d Doc
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		b := Block{Kind: Other, Start: n.Pos()}
		switch n := n.(type) {
		case *ast.Heading:
			b.Kind, b.Level = Heading, n.Level
			var parts []string
			last := b.Start
			for i := 0; i < n.Lines().Len(); i++ {
				seg := n.Lines().At(i)
				parts = append(parts, strings.Trim(s[seg.Start:seg.Stop], " \t\n"))
				last = seg.Stop - 1
			}
			b.Text = strings.Join(parts, "\n")
			b.End = lineEnd(s, b.Start)
			if !atxRe.MatchString(s[b.Start:]) {
				// A setext heading ends with its underline, the line after its content.
				b.End = lineEnd(s, lineEnd(s, last))
			}
		case *ast.Paragraph:
			b.Kind = Paragraph
			for i := 0; i < n.Lines().Len(); i++ {
				seg := n.Lines().At(i)
				b.Lines = append(b.Lines, Line{Start: seg.Start, Text: strings.TrimRight(s[seg.Start:seg.Stop], " \t\n")})
				b.End = lineEnd(s, seg.Start)
			}
		}
		if len(d.Blocks) > 0 {
			if prev := &d.Blocks[len(d.Blocks)-1]; prev.Kind == Other {
				prev.End = b.Start
			}
		}
		d.Blocks = append(d.Blocks, b)
	}
	if len(d.Blocks) > 0 {
		if last := &d.Blocks[len(d.Blocks)-1]; last.Kind == Other {
			last.End = len(s)
		}
	}
	ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.FencedCodeBlock, *ast.CodeBlock:
			d.Code = append(d.Code, codeBlock(s, n))
		case *ast.CodeSpan:
			d.Code = append(d.Code, codeSpan(s, n))
		}
		return ast.WalkContinue, nil
	})
	return d
}

// codeBlock gives the range of a code block: from its first line, a fence included, to the
// end of its last line of content. A closing fence holds nothing that a reader looks for.
func codeBlock(s string, n ast.Node) Range {
	start := n.Pos()
	r := Range{Start: start, End: lineEnd(s, start)}
	if l := n.Lines(); l.Len() > 0 {
		r.End = max(r.End, l.At(l.Len()-1).Stop)
	}
	return r
}

// codeSpan gives the range of a code span, its backticks included.
func codeSpan(s string, n *ast.CodeSpan) Range {
	start := n.Pos()
	ticks := 0
	for start+ticks < len(s) && s[start+ticks] == '`' {
		ticks++
	}
	from := start + ticks
	if t, ok := n.LastChild().(*ast.Text); ok {
		from = max(from, t.Segment.Stop)
	}
	for i := from; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] == '`' {
			j++
		}
		if j-i == ticks {
			return Range{Start: start, End: j}
		}
		i = j
	}
	return Range{Start: start, End: len(s)}
}

// lineEnd gives the offset past the line that holds an offset, its LF included.
func lineEnd(s string, offset int) int {
	if offset >= len(s) {
		return len(s)
	}
	if i := strings.IndexByte(s[offset:], '\n'); i >= 0 {
		return offset + i + 1
	}
	return len(s)
}

// Task is a task of a task list.
type Task struct {
	Line int // from 1
	Done bool
}

var taskRe = regexp.MustCompile(`^[ \t]*[-*] \[( |x|X)\]( |$)`)

// Tasks lists the tasks of a text: the lines outside code blocks that start, after spaces or
// tabs, with "- " or "* " and then [ ], [x] or [X]. A task is done unless it holds [ ].
// bondstone: REQ-DOC-013
func Tasks(s string) []Task {
	code := Parse(s).Code
	var out []Task
	for line, offset := 1, 0; offset < len(s); line, offset = line+1, lineEnd(s, offset) {
		m := taskRe.FindStringSubmatchIndex(strings.TrimSuffix(s[offset:lineEnd(s, offset)], "\n"))
		if m == nil {
			continue
		}
		// m[2] is the mark between the brackets.
		mark := offset + m[2]
		if slices.ContainsFunc(code, func(r Range) bool { return r.Start <= mark && mark < r.End }) {
			continue
		}
		out = append(out, Task{Line: line, Done: s[mark] != ' '})
	}
	return out
}
