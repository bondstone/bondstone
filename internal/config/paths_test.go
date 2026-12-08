package config

import "testing"

func TestPathGlobMatch(t *testing.T) {
	for _, c := range []struct {
		glob, path string
		want       bool
	}{
		{"docs/*.md", "docs/a.md", true},
		{"docs/*.md", "docs/.md", true},
		{"docs/*.md", "docs/sub/a.md", false},
		{"docs/**", "docs/a.md", true},
		{"docs/**", "docs/sub/deeper/a.md", true},
		{"docs/**", "docsx/a.md", false},
		{"**", "a/b.md", true},
		{"**/a.md", "a.md", true},
		{"**/a.md", "x/y/a.md", true},
		{"**/a.md", "xa.md", false},
		{"docs/**/a.md", "docs/a.md", true},
		{"docs/**/a.md", "docs/x/y/a.md", true},
		{"docs/**/a.md", "docs/xa.md", false},
		{"**/fixtures/**", "fixtures/x", true},
		{"a/?.md", "a/é.md", true},
		{"a/?.md", "a/ab.md", false},
		{"a?b", "a/b", false},
		{"a.md", "axmd", false},
		{"a+(1)[2]{3}.md", "a+(1)[2]{3}.md", true},
		{"a[bc].md", "ab.md", false},
		{"docs/A.md", "docs/a.md", false},
		{"docs/é.md", "docs/é.md", false},
		{"docs", "docs/a.md", false},
	} {
		g := PathGlob{Text: c.glob}
		if got := g.Match(c.path); got != c.want {
			t.Errorf("%q matches %q: %v, want %v", c.glob, c.path, got, c.want)
		}
	}
}
