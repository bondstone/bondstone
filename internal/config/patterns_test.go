package config

import "testing"

func idPatternOf(parts ...IDPart) *IDPattern { return &IDPattern{Parts: parts} }

func TestIDPatternMatch(t *testing.T) {
	lit := func(s string) IDPart { return IDPart{Kind: IDLiteral, Text: s} }
	adr := idPatternOf(lit("ADR-"), IDPart{Kind: IDNumber, Digits: 3})
	capability := idPatternOf(lit("CAP-"), IDPart{Kind: IDSlug})
	release := idPatternOf(IDPart{Kind: IDField, Text: "version"})
	requirement := idPatternOf(lit("REQ-"), IDPart{Kind: IDDocField, Text: "code"}, lit("-"), IDPart{Kind: IDNumber, Digits: 3})
	values := map[string]string{"version": "1.2.0", "document.code": "HAB"}
	value := func(name string) (string, bool) { v, ok := values[name]; return v, ok }
	none := func(string) (string, bool) { return "", false }
	for _, c := range []struct {
		p           *IDPattern
		id          string
		value       func(string) (string, bool)
		ok, checked bool
	}{
		{adr, "ADR-001", none, true, true},
		{adr, "ADR-1000", none, true, true},
		{adr, "ADR-01", none, false, true},
		{adr, "adr-001", none, false, true},
		{adr, "ADR-001x", none, false, true},
		{capability, "CAP-habit-tracking2", none, true, true},
		{capability, "CAP-Habits", none, false, true},
		{capability, "CAP-a--b", none, false, true},
		{release, "1.2.0", value, true, true},
		{release, "1x2x0", value, false, true},
		{release, "1.2.0", none, false, false},
		{requirement, "REQ-HAB-001", value, true, true},
		{requirement, "REQ-REM-001", value, false, true},
		{requirement, "REQ-HAB-001", none, false, false},
	} {
		if ok, checked := c.p.Match(c.id, c.value); ok != c.ok || checked != c.checked {
			t.Errorf("%q: %v, %v; want %v, %v", c.id, ok, checked, c.ok, c.checked)
		}
	}
}

func TestPathPattern(t *testing.T) {
	adr := &Type{ID: idPatternOf(IDPart{Kind: IDLiteral, Text: "ADR-"}, IDPart{Kind: IDNumber, Digits: 3})}
	release := &Type{ID: idPatternOf(IDPart{Kind: IDField, Text: "version"})}
	p := &PathPattern{Glob: PathGlob{Text: "docs/adr/{id}-{slug}.md"}}
	memo := &PathPattern{Glob: PathGlob{Text: "docs/{id}/memo.md"}}
	releases := &PathPattern{Glob: PathGlob{Text: "releases/{id}.md"}}

	for path, want := range map[string]bool{
		"docs/adr/anything.md": true, "docs/adr/sub/a.md": false, "docs/ADR/a.md": false, "docs/a.md": false,
	} {
		if got := p.InPlace(path); got != want {
			t.Errorf("InPlace(%q): %v, want %v", path, got, want)
		}
	}
	if !memo.InPlace("docs/M-1/tasks.md") || memo.InPlace("docs/memo.md") {
		t.Error("InPlace with {id} in a folder")
	}
	for path, want := range map[string]bool{
		"docs/adr/ADR-001-use-sqlite.md": true, "docs/adr/ADR-002-x.md": false,
		"docs/adr/ADR-001.md": false, "docs/adr/ADR-001-Not.md": false,
	} {
		if got := p.Fits(path, "ADR-001"); got != want {
			t.Errorf("Fits(%q): %v, want %v", path, got, want)
		}
	}
	for _, c := range []struct {
		p    *PathPattern
		t    *Type
		path string
		want string
	}{
		{p, adr, "docs/adr/ADR-003-x.md", "ADR-003"},
		{p, adr, "docs/adr/notes.md", ""},
		{memo, adr, "docs/ADR-004/memo.md", "ADR-004"},
		{releases, release, "releases/1.2.0.md", "1.2.0"},
	} {
		got, ok := c.p.IDFrom(c.path, c.t)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("IDFrom(%q): %q, %v; want %q", c.path, got, ok, c.want)
		}
	}
}
