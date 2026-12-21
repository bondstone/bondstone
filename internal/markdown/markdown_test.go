package markdown

import (
	"fmt"
	"strings"
	"testing"
)

// headings lists the top-level headings as level:text.
func headings(d Doc) string {
	var out []string
	for _, b := range d.Blocks {
		if b.Kind == Heading {
			out = append(out, fmt.Sprintf("%d:%s", b.Level, b.Text))
		}
	}
	return strings.Join(out, "|")
}

func code(s string, d Doc) string {
	var out []string
	for _, r := range d.Code {
		out = append(out, s[r.Start:r.End])
	}
	return strings.Join(out, "|")
}

func TestHeadings(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"# One\n## Two ##\n### Three\n", "1:One|2:Two|3:Three"},
		{"One\n===\n\nTwo\nlines\n---\n", "1:One|2:Two\nlines"},
		{"###\n## REQ-1: A `x`\n", "3:|2:REQ-1: A `x`"},
		{"```\n## no\n```\n\n    ## no\n\n> ## no\n\n- ## no\n", ""},
		{"<!--\n## no\n-->\n", ""},
	} {
		if got := headings(Parse(c.in)); got != c.want {
			t.Errorf("%q: headings %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBlockRanges(t *testing.T) {
	s := "## A\ntext\n\nSetext\n---\nmore\n"
	var got []string
	for _, b := range Parse(s).Blocks {
		got = append(got, s[b.Start:b.End])
	}
	want := []string{"## A\n", "text\n", "Setext\n---\n", "more\n"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("blocks %q, want %q", got, want)
	}
}

func TestParagraphLines(t *testing.T) {
	s := "## A\n\n  status: planned\n  owner Sam  \nlast"
	d := Parse(s)
	if len(d.Blocks) != 2 || d.Blocks[1].Kind != Paragraph {
		t.Fatalf("blocks %+v", d.Blocks)
	}
	var got []string
	for _, l := range d.Blocks[1].Lines {
		got = append(got, fmt.Sprintf("%d:%s", l.Start, l.Text))
	}
	want := fmt.Sprintf("%d:status: planned|%d:owner Sam|%d:last",
		strings.Index(s, "status"), strings.Index(s, "owner"), strings.Index(s, "last"))
	if strings.Join(got, "|") != want {
		t.Errorf("lines %q, want %q", strings.Join(got, "|"), want)
	}
}

func TestCode(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"a `{{ y }}` b\n", "`{{ y }}`"},
		{"a `` x ` y `` b\n", "`` x ` y ``"},
		{"- item `z`\n\n> `q`\n", "`z`|`q`"},
		{"## head `h`\n", "`h`"},
		{"a `over\ntwo` lines\n", "`over\ntwo`"},
		{"```go\nx {{\n```\nafter\n", "```go\nx {{\n"},
		{"~~~\n~~~\n", "~~~\n"},
		{"text\n\n    one\n    two\n\nafter\n", "one\n    two\n"},
		{"```\nnot closed\n\nstill code\n", "```\nnot closed\n\nstill code\n"},
		{"- list\n\n  ```\n  in\n  ```\n", "```\n  in\n"},
	} {
		if got := code(c.in, Parse(c.in)); got != c.want {
			t.Errorf("%q: code %q, want %q", c.in, got, c.want)
		}
	}
}

func TestTasks(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"- [x] a\n* [X] b\n", "1:true|2:true"},
		{"  - [x] c\n\t- [ ] d\n", "1:true|2:false"},
		{"- [ ]\n- [x]", "1:false|2:true"},
		{"- [x] a\n\n```\n- [ ] b\n```\n", "1:true"},
		{"text\n\n    - [ ] indented code\n", ""},
		{"-[x] a\n- [x]a\n+ [x] a\n1. [x] a\n- [y] a\n", ""},
	} {
		var got []string
		for _, task := range Tasks(c.in) {
			got = append(got, fmt.Sprintf("%d:%v", task.Line, task.Done))
		}
		if strings.Join(got, "|") != c.want {
			t.Errorf("%q: tasks %q, want %q", c.in, strings.Join(got, "|"), c.want)
		}
	}
}
