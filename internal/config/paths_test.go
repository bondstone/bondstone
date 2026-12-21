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

func TestPathPatternMatch(t *testing.T) {
	pattern := func(text string) *PathPattern {
		parts, ph, err := splitPlaceholders(text)
		if err != nil {
			t.Fatal(err)
		}
		p := &PathPattern{Glob: PathGlob{Text: text}}
		for i, part := range parts {
			if ph[i] {
				part = "{" + part + "}"
			}
			p.Parts = append(p.Parts, part)
		}
		p.compile()
		return p
	}
	for _, c := range []struct {
		pattern, path string
		id            string
		ok            bool
	}{
		{"stories/{id}.md", "stories/ST-1.md", "ST-1", true},
		{"stories/{id}.md", "stories/.md", "", false},         // {id} is one or more characters
		{"stories/{id}.md", "stories/a/b.md", "", false},      // and never a /
		{"stories/{id}.md", "x/stories/ST-1.md", "", false},   // the whole path, with no prefix
		{"stories/{id}.md", "stories/ST-1.md.bak", "", false}, // and no suffix
		{"stories/{id}.md", "stories/ST-1.mdx", "", false},
		{"specs/{id}/spec.md", "specs/001-a/spec.md", "001-a", true},
		{"specs/{id}/spec.md", "specs/001-a/plan.md", "", false},
		{"specs/{id}/spec.md", "specs/001-a/sub/spec.md", "", false},
		{"docs/specs/{id}/spec.md", "docs/specs/001-a/spec.md", "001-a", true},
		{"docs/{slug}/{id}.md", "docs/my-slug/X-1.md", "X-1", true}, // {slug} is a slug
		{"docs/{slug}/{id}.md", "docs/My_Slug/X-1.md", "", false},
		{"docs/{slug}/{id}.md", "docs/a--b/X-1.md", "", false},
		{"a.b/{id}.md", "aXb/ST-1.md", "", false}, // literal text stands for itself
	} {
		id, ok := pattern(c.pattern).Match(c.path)
		if id != c.id || ok != c.ok {
			t.Errorf("%q matches %q: %q, %v; want %q, %v", c.pattern, c.path, id, ok, c.id, c.ok)
		}
	}
	var none *PathPattern
	if _, ok := none.Match("a.md"); ok {
		t.Error("a type without a path matches a file")
	}
}
