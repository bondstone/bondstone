package known

import (
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/testrepo"
)

// read gives the entries of the bytes of a list.
func read(t *testing.T, list []byte) []config.KnownEntry {
	t.Helper()
	r, env := repo.Open(testrepo.New(t, map[string]string{".bondstone/known.yaml": string(list)}))
	if env != nil {
		t.Fatal(env)
	}
	entries, diags := config.ReadKnown(r)
	if len(diags) > 0 {
		t.Fatalf("%q: %v", list, diags)
	}
	return entries
}

func TestRecord(t *testing.T) {
	entries := []config.KnownEntry{
		{Rule: "b", File: "src/a.go", Detail: str("12")},
		{Rule: "a", Node: "N-2"},
		{Rule: "a", Node: "N-1", Detail: str("a: b")},
		{Rule: "a", Node: "N-1"},
		{Rule: "a", Node: "N-1", Detail: str("a: b")},
		{Rule: "b", File: "src/a.go", Detail: str("")},
		{Rule: "b", File: "src/a.go", Detail: str("two\nlines\t")},
	}
	want := "# Written by bondstone baseline. Do not edit: run bondstone baseline.\nknown:\n" +
		"  - rule: a\n    node: N-1\n" +
		"  - rule: a\n    node: N-1\n    detail: \"a: b\"\n" +
		"  - rule: a\n    node: N-2\n" +
		"  - rule: b\n    file: src/a.go\n    detail: \"\"\n" +
		"  - rule: b\n    file: src/a.go\n    detail: 12\n" +
		"  - rule: b\n    file: src/a.go\n    detail: \"two\\nlines\\t\"\n"
	got := Record(entries, nil)
	if string(got) != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	back := read(t, got)
	sorted := Sorted(entries)
	for i, e := range back {
		if EntryKey(e) != EntryKey(sorted[i]) {
			t.Errorf("entry %d reads back as %q, want %q", i, EntryKey(e), EntryKey(sorted[i]))
		}
	}
	crlf := Record(entries, []byte("\ufeffknown: []\r\n"))
	if string(crlf) != "\ufeff"+strings.ReplaceAll(want, "\n", "\r\n") {
		t.Errorf("over CRLF with a mark: %q", crlf)
	}
	if lf := Record(entries, []byte("known: []\n# x\r\n")); string(lf) != want {
		t.Errorf("over a first line in LF: %q", lf)
	}
	if Record(nil, []byte("known: []\n")) != nil {
		t.Error("a list without an entry")
	}
}

func TestPrune(t *testing.T) {
	block := "# top\nknown:\n  - rule: a\n    node: N-1\n  # kept\n  - rule: b\n    node: N-2\n    detail: x\n\n  - rule: c\n    node: N-3\n# end\n"
	flow := "known: [{rule: a, node: N-1}, {rule: b, node: N-2, detail: x}, {rule: c, node: N-3}] # flow\n"
	dash := "known:\n-\n  rule: a\n  node: N-1\n- {rule: b, node: N-2, detail: x}\n- rule: c\n  node: N-3\n"
	cases := []struct {
		name, list string
		drop       []int
		want       string
	}{
		{"block, first", block, []int{0}, "# top\nknown:\n  # kept\n  - rule: b\n    node: N-2\n    detail: x\n\n  - rule: c\n    node: N-3\n# end\n"},
		{"block, middle", block, []int{1}, "# top\nknown:\n  - rule: a\n    node: N-1\n  # kept\n\n  - rule: c\n    node: N-3\n# end\n"},
		{"block, last", block, []int{2}, "# top\nknown:\n  - rule: a\n    node: N-1\n  # kept\n  - rule: b\n    node: N-2\n    detail: x\n\n# end\n"},
		{"flow, first", flow, []int{0}, "known: [{rule: b, node: N-2, detail: x}, {rule: c, node: N-3}] # flow\n"},
		{"flow, middle", flow, []int{1}, "known: [{rule: a, node: N-1}, {rule: c, node: N-3}] # flow\n"},
		{"flow, last", flow, []int{2}, "known: [{rule: a, node: N-1}, {rule: b, node: N-2, detail: x}] # flow\n"},
		{"flow, the last two", flow, []int{1, 2}, "known: [{rule: a, node: N-1}] # flow\n"},
		{"a dash of its own and a flow entry", dash, []int{0, 1}, "known:\n- rule: c\n  node: N-3\n"},
		{"CRLF and a mark", "\ufeff" + strings.ReplaceAll(block, "\n", "\r\n"), []int{1},
			"\ufeff" + strings.ReplaceAll("# top\nknown:\n  - rule: a\n    node: N-1\n  # kept\n\n  - rule: c\n    node: N-3\n# end\n", "\n", "\r\n")},
	}
	for _, c := range cases {
		entries := read(t, []byte(c.list))
		var drop []config.KnownEntry
		for _, i := range c.drop {
			drop = append(drop, entries[i])
		}
		got := Prune([]byte(c.list), drop)
		if string(got) != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
			continue
		}
		if left := read(t, got); len(left) != len(entries)-len(drop) {
			t.Errorf("%s: %d entries left", c.name, len(left))
		}
	}
	if got := Prune([]byte(flow), read(t, []byte(flow))); got != nil {
		t.Errorf("no entry left: %q", got)
	}
}
