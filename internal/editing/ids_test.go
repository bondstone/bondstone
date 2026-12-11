package editing

import (
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
)

func TestSlug(t *testing.T) {
	for title, want := range map[string]string{
		"Zählt Gewohnheiten — täglich!": "zahlt-gewohnheiten-taglich",
		"Use SQLite for storage":        "use-sqlite-for-storage",
		"日本":                            "",
		"  --a  b-- ":                   "a-b",
		"CRÈME brûlée 2":                "creme-brulee-2",
	} {
		if got := Slug(title); got != want {
			t.Errorf("Slug(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestNextID(t *testing.T) {
	number := &config.IDPattern{Parts: []config.IDPart{{Kind: config.IDLiteral, Text: "ADR-"}, {Kind: config.IDNumber, Digits: 3}}}
	graph := func(loaded []string, known ...string) *documents.Graph {
		g := &documents.Graph{ByID: map[string][]*documents.Node{}, Known: map[string]bool{}}
		for _, id := range loaded {
			g.ByID[id] = []*documents.Node{{ID: id}}
		}
		for _, id := range known {
			g.Known[id] = true
		}
		return g
	}
	for _, c := range []struct {
		g    *documents.Graph
		want string
	}{
		{graph([]string{"ADR-001", "ADR-007", "ADR-999", "NOTE-5000"}), "ADR-1000"},
		{graph(nil), "ADR-001"},
		{graph(nil, "ADR-002"), "ADR-003"},
		{graph([]string{"ADR-009"}, "ADR-002"), "ADR-010"},
		{graph([]string{"ADR-99999999999999999999", "ADR-2"}), "ADR-100000000000000000000"},
		{graph([]string{"ADR-0010", "ADR-9"}), "ADR-011"},
	} {
		if got := NextID(number, c.g, nil); got != c.want {
			t.Errorf("NextID = %s, want %s", got, c.want)
		}
	}
	version := &config.IDPattern{Parts: []config.IDPart{{Kind: config.IDField, Text: "version"}}}
	if got := NextID(version, graph(nil), map[string]string{"version": "1.1.0"}); got != "1.1.0" {
		t.Errorf("NextID from a field = %s", got)
	}
	mixed := &config.IDPattern{Parts: []config.IDPart{{Kind: config.IDField, Text: "code"}, {Kind: config.IDLiteral, Text: "-"},
		{Kind: config.IDNumber, Digits: 1}, {Kind: config.IDLiteral, Text: "-"}, {Kind: config.IDSlug}}}
	got := NextID(mixed, graph([]string{"AB-4-x", "CD-9-x", "AB-7-other"}), map[string]string{"code": "AB", "slug": "x"})
	if got != "AB-5-x" {
		t.Errorf("NextID with every part = %s, want AB-5-x", got)
	}
}
