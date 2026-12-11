package text

import (
	"errors"
	"strings"
	"testing"
)

// doc is a document with a frontmatter value, a link, a field block and a block list.
const doc = `---
id: ADR-001
status: proposed
cites: ADR-002
managed:
  - docs
---

### REQ-A-001: One

status: planned

#### Scenario: x

### REQ-A-002: Two

Text.
`

// forms gives a text as the three files every kind of edit is made on: with LF, with CRLF and a
// byte-order mark, and with a last line without a line ending.
var forms = map[string]func(string) string{
	"LF":         func(s string) string { return s },
	"CRLF, BOM":  func(s string) string { return "\ufeff" + strings.ReplaceAll(s, "\n", "\r\n") },
	"no last LF": func(s string) string { return strings.TrimSuffix(s, "\n") },
}

func editor(t *testing.T, s string) *Editor {
	t.Helper()
	e, err := NewEditor("a.md", []byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// replace replaces the first old in the text as read.
func replace(e *Editor, old, new string) {
	i := strings.Index(e.Source.Text, old)
	e.Replace(i, i+len(old), new)
}

// before gives the number of the first line that holds s.
func before(e *Editor, s string) int {
	line, _ := e.Source.Pos(strings.Index(e.Source.Text, s))
	return line
}

func TestEditorKeepsEveryOtherByte(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(e *Editor)
		old  string // in the LF text
		new  string
	}{
		{"a frontmatter value", func(e *Editor) { replace(e, "proposed", "accepted") }, "status: proposed", "status: accepted"},
		{"a link target", func(e *Editor) { replace(e, "ADR-002", "ADR-003") }, "cites: ADR-002", "cites: ADR-003"},
		{"a field-block value", func(e *Editor) { replace(e, "planned", "removed") }, "status: planned", "status: removed"},
		{"a frontmatter line", func(e *Editor) { e.Insert(before(e, "status:"), []string{"title: A"}) }, "id: ADR-001\n", "id: ADR-001\ntitle: A\n"},
		{"a field-block line", func(e *Editor) { e.Insert(before(e, "status: planned"), []string{"owner: sam"}) }, "status: planned", "owner: sam\nstatus: planned"},
		{"a new field block", func(e *Editor) { e.Insert(before(e, "Text."), []string{"status: removed", ""}) }, "Text.", "status: removed\n\nText."},
		{"a block-list entry", func(e *Editor) { e.Insert(before(e, "  - docs")+1, []string{"  - more"}) }, "  - docs\n", "  - docs\n  - more\n"},
		{"two edits", func(e *Editor) { replace(e, "ADR-002", "ADR-003"); replace(e, "proposed", "accepted") }, "status: proposed\ncites: ADR-002", "status: accepted\ncites: ADR-003"},
	} {
		for form, as := range forms {
			e := editor(t, as(doc))
			c.edit(e)
			want := as(strings.Replace(doc, c.old, c.new, 1))
			if got := string(e.Bytes()); got != want {
				t.Errorf("%s, %s:\ngot  %q\nwant %q", c.name, form, got, want)
			}
		}
	}
}

func TestEditorAppends(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"LF", "a: 1\nb: 2\n", "a: 1\nb: 2\nc: 3\nd: 4\n"},
		{"CRLF, BOM", "\ufeffa: 1\r\nb: 2\r\n", "\ufeffa: 1\r\nb: 2\r\nc: 3\r\nd: 4\r\n"},
		{"no last ending", "a: 1\r\nb: 2", "a: 1\r\nb: 2\r\nc: 3\r\nd: 4"},
		{"one line without ending", "b: 2", "b: 2\nc: 3\nd: 4"},
		{"empty", "", "c: 3\nd: 4\n"},
	} {
		e := editor(t, c.in)
		last := len(e.Source.LineStarts) + 1
		if e.Source.Text == "" || strings.HasSuffix(e.Source.Text, "\n") {
			last--
		}
		e.Insert(last, []string{"c: 3", "d: 4"})
		if got := string(e.Bytes()); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestEditorEndsALineAsTheOneItFollows(t *testing.T) {
	for _, c := range []struct {
		name, in string
		line     int
		want     string
	}{
		{"after a CRLF line of a mixed file", "a\nb\r\nc\n", 3, "a\nb\r\nx\r\nc\n"},
		{"after an LF line of a mixed file", "a\nb\r\nc\n", 2, "a\nx\nb\r\nc\n"},
		{"after a lone CR", "a\rb\r", 2, "a\rx\rb\r"},
		{"at the top", "a\r\nb\n", 1, "x\r\na\r\nb\n"},
		{"at the top, after the byte-order mark", "\ufeffa\r\n", 1, "\ufeffx\r\na\r\n"},
		{"at the top of one line without ending", "a", 1, "x\na"},
	} {
		e := editor(t, c.in)
		e.Insert(c.line, []string{"x"})
		if got := string(e.Bytes()); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestEditorWithoutEdits(t *testing.T) {
	in := "\ufeffa\r\nb\nc\r"
	e := editor(t, in)
	if e.Changed() || string(e.Bytes()) != in {
		t.Errorf("Changed %v, Bytes %q", e.Changed(), e.Bytes())
	}
	if _, err := NewEditor("a", []byte{0xff}); !errors.Is(err, ErrNotUTF8) {
		t.Errorf("bytes that are not UTF-8: %v", err)
	}
}
