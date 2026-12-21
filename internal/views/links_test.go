package views

import (
	"slices"
	"testing"

	"github.com/bondstone/bondstone/internal/markdown"
)

func TestRelative(t *testing.T) {
	for _, c := range []struct{ view, file, want string }{
		{"docs/adr/README.md", "docs/adr/ADR-001.md", "ADR-001.md"},
		{"docs/cli/capabilities.md", "docs/capabilities/CAP-habits.md", "../capabilities/CAP-habits.md"},
		{"CHANGELOG.md", "docs/releases/1.0.0.md", "docs/releases/1.0.0.md"},
		{"specs/README.md", "specs/001-create-habit/spec.md", "001-create-habit/spec.md"},
		{"docs/a/b/view.md", "README.md", "../../../README.md"},
		{"docs/adr/README.md", "docs/adr-old/x.md", "../adr-old/x.md"},
		{"docs/a/view.md", "docs/a", "../a"},
	} {
		if got := relative(c.view, c.file); got != c.want {
			t.Errorf("relative(%q, %q) = %q, want %q", c.view, c.file, got, c.want)
		}
	}
}

func TestEncode(t *testing.T) {
	in := "../notes (old)/a-b_c.d~e/%#?&[ä].md"
	want := "../notes%20%28old%29/a-b_c.d~e/%25%23%3F%26%5B%C3%A4%5D.md"
	if got := encode(in); got != want {
		t.Errorf("encode(%q) = %q, want %q", in, got, want)
	}
}

func TestAnchors(t *testing.T) {
	headings := []markdown.ShownHeading{
		{Line: 1, Text: "REQ-HAB-001: Create a habit"},
		{Line: 2, Text: "REQ-HAB-001: Create a habit"},
		{Line: 3, Text: "REQ-HAB-002: Log a completion — fast"},
		{Line: 4, Text: "REQ-HAB-003: Run check twice"},
		{Line: 5, Text: "REQ-HAB-004: Zählen"},
		{Line: 6, Text: "REQ-HAB-001: Create a habit"},
		{Line: 7, Text: "snake_case and 2 spaces  here"},
	}
	want := []string{
		"req-hab-001-create-a-habit",
		"req-hab-001-create-a-habit-1",
		"req-hab-002-log-a-completion--fast",
		"req-hab-003-run-check-twice",
		"req-hab-004-zählen",
		"req-hab-001-create-a-habit-2",
		"snake_case-and-2-spaces--here",
	}
	byLine := anchors(headings)
	var got []string
	for _, h := range headings {
		got = append(got, byLine[h.Line])
	}
	if !slices.Equal(got, want) {
		t.Errorf("anchors =\n%q\nwant\n%q", got, want)
	}
}
