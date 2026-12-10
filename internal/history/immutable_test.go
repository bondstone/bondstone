package history

import (
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// front reads a frontmatter mapping.
func front(t *testing.T, yaml string) *yamlx.Node {
	t.Helper()
	src, err := text.NewSource("doc.md", []byte(yaml))
	if err != nil {
		t.Fatal(err)
	}
	var sink diag.Sink
	doc, ok := yamlx.Parse(src, &sink)
	if !ok || sink.Len() > 0 {
		t.Fatalf("%q does not parse: %v", yaml, sink.Diagnostics())
	}
	return doc.Root
}

// Frontmatter is compared by what each key reads as, never by how it is written.
func TestFrontmatterDifference(t *testing.T) {
	// tags is a field that takes many values, and relates a link.
	list := func(key string) bool { return key == "tags" || key == "relates" }
	for _, c := range []struct {
		name       string
		base, head string
		want       string // the first difference as "<how> <key>", or "" when there is none
	}{
		{"a quoted and a plain scalar", "date: 2026-11-02", `date: "2026-11-02"`, ""},
		{"comments and the order of keys", "a: 1\nb: 2", "# new\nb: 2 # two\na: 1", ""},
		{"one value of a list written alone", "tags: [x]", "tags: x", ""},
		{"one target of a link written alone", "relates: A-1", "relates: [A-1]", ""},
		{"no targets", "relates: []", "relates:", ""},
		{"targets in another order", "relates: [A-1, A-2]", "relates: [A-2, A-1]", "changed relates"},
		{"a list item by item", "tags: [x, y]", "tags: [x, z]", "changed tags"},
		{"a map whatever the order of its keys", "m: {a: 1, b: 2}", "m: {b: 2, a: 1}", ""},
		{"a map with another value", "m: {a: 1}", "m: {a: 2}", "changed m"},
		{"a scalar that became a list", "title: x", "title: [x]", "changed title"},
		{"a value that changed", "title: x", "title: y", "changed title"},
		{"a key that was added", "title: x", "title: x\ndate: 1", "added date"},
		{"a key that was removed", "title: x\ndate: 1", "title: x", "removed date"},
		{"the first in the order of the head", "a: 1\nb: 1", "b: 2\na: 2", "changed b"},
		{"an addition before a removal", "a: 1", "b: 1", "added b"},
		{"a key that may change", "status: x\nowner: a", "status: y\nowner: b", ""},
		{"a key that may change, removed", "status: x\ntitle: t", "title: t", ""},
	} {
		got := ""
		if d := frontDifference(front(t, c.head), front(t, c.base), []string{"status", "owner"}, list); d != nil {
			got = d.how + " " + d.key
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// The first line that differs, with line endings read already and the LF at the end never counting.
func TestFirstDifferentLine(t *testing.T) {
	for _, c := range []struct {
		name       string
		base, head string
		line       int // from 0, or -1 when they are equal
	}{
		{"equal", "a\nb\n", "a\nb\n", -1},
		{"no LF at the end", "a\nb\n", "a\nb", -1},
		{"both empty", "", "", -1},
		{"a line changed", "a\nb\n", "a\nc\n", 1},
		{"a line added", "a\n", "a\nb\n", 1},
		{"a line removed", "a\nb\n", "a\n", 1},
		{"a blank line added", "", "\n", 0},
	} {
		line, same := firstDifferentLine(c.head, c.base)
		if same != (c.line < 0) || !same && line != c.line {
			t.Errorf("%s: line %d, same %v; want %d", c.name, line, same, c.line)
		}
	}
}

// A key that was removed has no line, so a line of the body that differs is pointed at first.
func TestDocumentChangeOrder(t *testing.T) {
	read := func(content string) *documents.Document {
		src, err := text.NewSource("doc.md", []byte(content))
		if err != nil {
			t.Fatal(err)
		}
		body := strings.Index(src.Text, "\n---\n") + len("\n---\n")
		return &documents.Document{Path: "doc.md", Source: src, BodyStart: body, Type: &config.Type{},
			Front: front(t, src.Text[len("---\n"):body-len("---\n")])}
	}
	base := read("---\ntitle: T\nnote: x\n---\nOne.\n")
	for _, c := range []struct {
		name, head, what string
		line             int
	}{
		{"a removed key alone", "---\ntitle: T\n---\nOne.\n", "its note was removed", 0},
		{"a removed key and a changed body", "---\ntitle: T\n---\nTwo.\n", "its body changed", 4},
		{"a changed key and a changed body", "---\ntitle: U\nnote: x\n---\nTwo.\n", "its title changed", 1},
	} {
		got := documentChange(&config.Model{}, read(c.head), base, []string{"status"})
		if got == nil || got.what != c.what || (got.at.Line > 0) != (c.line > 0) {
			t.Errorf("%s: got %+v, want %q", c.name, got, c.what)
		}
	}
}
