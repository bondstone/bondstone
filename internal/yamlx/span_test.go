package yamlx

import (
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

// fileForms gives a text with LF, with CRLF and a byte-order mark, and without a last LF.
var fileForms = map[string]func(string) string{
	"LF":         func(s string) string { return s },
	"CRLF, BOM":  func(s string) string { return "\ufeff" + strings.ReplaceAll(s, "\n", "\r\n") },
	"no last LF": func(s string) string { return strings.TrimSuffix(s, "\n") },
}

func spanSource(t *testing.T, s string) (*text.Source, *Node) {
	t.Helper()
	src, err := text.NewSource("a.yaml", []byte(s))
	if err != nil {
		t.Fatal(err)
	}
	var sink diag.Sink
	d, ok := Parse(src, &sink)
	if !ok || sink.Len() > 0 {
		t.Fatalf("%q: %v", s, sink.Diagnostics())
	}
	return src, d.Root
}

func under(m *Node, key string) *Node {
	for _, p := range m.Pairs {
		if p.Key.Text == key {
			return p.Value
		}
	}
	return nil
}

func TestSpan(t *testing.T) {
	yaml := "plain: ADR-001 # why\n" +
		"single: 'it''s #1'\n" +
		"double: \"a \\\"b\\\" c\"\n" +
		"flow: [ADR-001, 'ADR-002']\n" +
		"block:\n  - ADR-003\n" +
		"ümlaut: täglich\n" +
		"literal: |\n  one\n" +
		"folded: one\n  two\n" +
		"quoted: \"one\n  two\"\n"
	for form, as := range fileForms {
		src, m := spanSource(t, as(yaml))
		for _, c := range []struct {
			n    *Node
			want string // "" for no span
		}{
			{under(m, "plain"), "ADR-001"},
			{under(m, "single"), "'it''s #1'"},
			{under(m, "double"), `"a \"b\" c"`},
			{under(m, "flow").Items[0], "ADR-001"},
			{under(m, "flow").Items[1], "'ADR-002'"},
			{under(m, "block").Items[0], "ADR-003"},
			{under(m, "ümlaut"), "täglich"},
			{under(m, "literal"), ""},
			{under(m, "folded"), ""},
			{under(m, "quoted"), ""},
		} {
			from, to, ok := Span(src, c.n)
			got := ""
			if ok {
				got = src.Text[from:to]
			}
			if got != c.want {
				t.Errorf("%s: span of %q is %q, want %q", form, c.n.Text, got, c.want)
			}
		}
	}
}

func TestLastLine(t *testing.T) {
	yaml := "one: 1\n" + // 1
		"\n" + // 2
		"# a comment\n" + // 3
		"list:\n" + // 4
		"- rule: a\n" + // 5
		"  node: b\n" + // 6
		"# before severities\n" + // 7
		"severities:\n" + // 8
		"  x: warn\n" + // 9
		"text: one\n" + // 10
		"  two\n" + // 11
		"\n" + // 12
		"last: |\n" + // 13
		"  # not a comment\n" // 14
	for form, as := range fileForms {
		src, m := spanSource(t, as(yaml))
		for i, want := range []int{1, 6, 9, 11, 14} {
			if got := LastLine(src, m, i); got != want {
				t.Errorf("%s: the last line of pair %d is %d, want %d", form, i, got, want)
			}
		}
	}
	// The frontmatter of a document ends at its closing line, and a nested mapping at a line
	// that is indented less.
	src, err := text.NewSource("a.md", []byte("---\nid: a\ntitle: b\n\n---\n\nBody: not YAML\n"))
	if err != nil {
		t.Fatal(err)
	}
	front, _ := text.NewSource("a.md", []byte("\nid: a\ntitle: b\n\n"))
	var sink diag.Sink
	d, _ := Parse(front, &sink)
	if got := LastLine(src, d.Root, 1); got != 3 {
		t.Errorf("the last line of the frontmatter is %d, want 3", got)
	}
	src, m := spanSource(t, "a:\n  b: 1\n  c: 2\n# end\nd: 3\n")
	if got := LastLine(src, under(m, "a"), 1); got != 3 {
		t.Errorf("the last line of a nested mapping is %d, want 3", got)
	}
}

func TestFlowEnd(t *testing.T) {
	for _, s := range []string{
		"a: []\n",
		"a: [x, y]\n",
		"a: [\"]\", ']', \"\\\"]\", it's, [nested, [x]], {k: \"}\"}] # ]\n",
		"a: [x, # ]\n  y]\n",
	} {
		for form, as := range fileForms {
			src, m := spanSource(t, as(s))
			at := FlowEnd(src, under(m, "a"))
			want := strings.LastIndex(src.Text, "]")
			if i := strings.Index(src.Text, "] # ]"); i >= 0 {
				want = i
			}
			if at != want {
				t.Errorf("%s: %q: the ] is at %d, want %d", form, s, at, want)
			}
		}
	}
}

func TestEntryIndent(t *testing.T) {
	for _, c := range []struct {
		yaml      string
		dash, key int
	}{
		{"a:\n- rule: x\n  node: y\n", 0, 2},
		{"a:\n  - rule: x\n", 2, 4},
		{"a:\n  -   rule: x\n", 2, 6},
		{"a:\n  -\n    rule: x\n", 2, 4},
	} {
		src, m := spanSource(t, c.yaml)
		dash, key := EntryIndent(src, under(m, "a"))
		if dash != c.dash || key != c.key {
			t.Errorf("%q: indented by %d and %d, want %d and %d", c.yaml, dash, key, c.dash, c.key)
		}
	}
}
