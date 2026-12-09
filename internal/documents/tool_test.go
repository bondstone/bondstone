package documents

import (
	"regexp"
	"testing"

	"github.com/bondstone/bondstone/internal/markdown"
)

func TestTitleFromHeading(t *testing.T) {
	re := regexp.MustCompile(`^Feature Specification: (.+)$`)
	for _, c := range []struct {
		name, body string
		level      int
		want       string
	}{
		{"the first top-level heading of the level", "# Feature Specification: One\n\n# Feature Specification: Two\n", 1, "One"},
		{"a heading that does not match is passed over", "# Overview\n\n# Feature Specification: One\n", 1, "One"},
		{"a heading in a fenced code block", "```\n# Feature Specification: Example\n```\n\n# Feature Specification: One\n", 1, "One"},
		{"a heading in a block quote", "> # Feature Specification: Quoted\n\n# Feature Specification: One\n", 1, "One"},
		{"a heading in a list", "- # Feature Specification: Listed\n\n# Feature Specification: One\n", 1, "One"},
		{"only those of a block quote and a list", "> # Feature Specification: Quoted\n\n- # Feature Specification: Listed\n", 1, ""},
		{"a setext heading", "Feature Specification: One\n==========================\n", 1, "One"},
		{"a setext heading of level 2", "Feature Specification: One\n--------------------------\n", 2, "One"},
		{"closing marks are no part of it", "# Feature Specification: One #\n", 1, "One"},
		{"nor are many closing marks and spaces", "#   Feature Specification: One   ###   \n", 1, "One"},
		{"a heading of another level", "## Feature Specification: One\n", 1, ""},
		{"the level asked for", "# Feature Specification: One\n\n## Feature Specification: Two\n", 2, "Two"},
		{"no heading that matches", "# Overview\n\nText.\n", 1, ""},
		{"no heading at all", "Text.\n", 1, ""},
		{"an empty body", "", 1, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := titleFromHeading(markdown.Parse(c.body), c.level, re); got != c.want {
				t.Errorf("title = %q, want %q", got, c.want)
			}
		})
	}
}
