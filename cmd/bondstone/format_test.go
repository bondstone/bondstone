package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/fixtures"
)

// section gives the text of the format reference under a heading, up to the next heading of that
// level or a higher one.
func section(t *testing.T, text, heading string) string {
	t.Helper()
	_, rest, found := strings.Cut(text, "\n"+heading+"\n")
	if !found {
		t.Fatalf("docs/format.md has no heading %q", heading)
	}
	level := len(heading) - len(strings.TrimLeft(heading, "#"))
	var out []string
	for _, line := range strings.Split(rest, "\n") {
		hashes := len(line) - len(strings.TrimLeft(line, "#"))
		if hashes > 0 && hashes <= level && strings.HasPrefix(line[hashes:], " ") {
			break
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

var inBackticks = regexp.MustCompile("`([^`]+)`")

// firstColumn gives the names in code in the first column of the nth table of a text whose first
// header is the one given, counted from 0. A cell such as `link: <link or inverse>` names link.
func firstColumn(t *testing.T, text, header string, nth int) []string {
	t.Helper()
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "| "+header+" |") {
			continue
		}
		if nth > 0 {
			nth--
			continue
		}
		var out []string
		for _, row := range lines[i+2:] {
			if !strings.HasPrefix(row, "|") {
				break
			}
			cell := strings.SplitN(strings.ReplaceAll(row, `\|`, "/"), "|", 3)[1]
			for _, m := range inBackticks.FindAllStringSubmatch(cell, -1) {
				name, _, _ := strings.Cut(m[1], ":")
				out = append(out, strings.Trim(name, "{}"))
			}
		}
		return out
	}
	t.Fatalf("no table with the header %s in\n%s", header, text)
	return nil
}

// The scenario The tables and the engine agree of REQ-CFG-042: what docs/format.md lists is
// exactly what the engine reads and writes.
// bondstone: REQ-CFG-042
func TestFormatReference(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "format.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.ReplaceAll(string(b), "\r\n", "\n")
	engine := config.Vocabulary()
	for part, keys := range fixtures.Keys() {
		engine[part] = keys
	}
	same := func(what string, listed []string, part string) {
		t.Helper()
		want, ok := engine[part]
		if !ok || len(want) == 0 {
			t.Fatalf("the engine gives nothing for %s", part)
		}
		got := slices.Clone(listed)
		want = slices.Clone(want)
		slices.Sort(got)
		got = slices.Compact(got)
		slices.Sort(want)
		want = slices.Compact(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: docs/format.md lists\n  %s\nand the engine has\n  %s", what, strings.Join(got, ", "), strings.Join(want, ", "))
		}
	}
	keys := func(heading string, nth int, part string) {
		t.Helper()
		same("the keys of "+part, firstColumn(t, section(t, doc, heading), "Key", nth), part)
	}

	keys("## 3. Packs", 0, "pack")
	keys("### 3.1 Types", 0, "type")
	keys("### 3.1 Types", 1, "field")
	keys("### 3.2 Items", 0, "item")
	keys("### 3.4 Links", 0, "link")
	keys("## 4. Bridges", 0, "bridge")
	keys("## 5. Adapters", 0, "adapter")
	keys("## 5. Adapters", 1, "adapter type")
	keys("## 6. Presets", 0, "preset")
	keys("## 7. Rules", 0, "rule")
	keys("## 8. Views", 0, "view")
	keys("## 9. The profile, pins and known violations", 0, "profile")
	keys("## 13. Fixtures", 0, "fixture")

	expect := regexp.MustCompile("as a list of `\\{([^}]+)\\}`").FindStringSubmatch(section(t, doc, "## 13. Fixtures"))
	if expect == nil {
		t.Fatal("section 13 does not give the keys of an entry of expect")
	}
	same("the keys of an entry of expect", strings.FieldsFunc(expect[1], func(r rune) bool { return r == ',' || r == '|' || r == ' ' || r == '\\' }), "expect")

	same("the traits", firstColumn(t, section(t, doc, "### 3.3 Traits"), "Trait", 0), "traits")
	same("the keys of a selector", firstColumn(t, section(t, doc, "### 7.1 Selectors"), "Key", 0), "selector")

	requirements := section(t, doc, "### 7.2 Requirements")
	same("the requirements of node rules", firstColumn(t, requirements, "Requirement", 0), "node requirements")
	same("the requirements of diff rules", firstColumn(t, requirements, "Requirement", 1), "diff requirements")
	exists := regexp.MustCompile("(?m)^\\*\\*Existence rules:\\*\\* `require: \\{([a-z-]+):").FindStringSubmatch(requirements)
	if exists == nil {
		t.Fatal("section 7.2 does not give the requirement of existence rules")
	}
	same("the requirements of existence rules", exists[1:], "exists requirements")

	rules := section(t, doc, "## 7. Rules")
	same("the placeholders of hints and fixes", firstColumn(t, rules, "Placeholder", 0), "placeholders")
	named := regexp.MustCompile("names one of the commands ([^;]+);").FindStringSubmatch(rules)
	if named == nil {
		t.Fatal("section 7 does not list the commands that a fix may name")
	}
	var commands []string
	for _, m := range inBackticks.FindAllStringSubmatch(named[1], -1) {
		commands = append(commands, m[1])
	}
	same("the commands that a fix may name", commands, "commands")

	builtInChecks(t, section(t, doc, "## 14. Built-in checks"))
}

// builtInChecks compares the table of built-in checks with the engine's own list: each check, in
// the area that its name says, with its default severity.
func builtInChecks(t *testing.T, text string) {
	t.Helper()
	areas := map[string][]string{
		"Configuration": {"config"}, "Documents": {"document"}, "Ids": {"id"}, "Fields and sections": {"field", "section"},
		"Links": {"link"}, "Supersession": {"supersession"}, "Code": {"code"}, "Views": {"view"}, "History": {"history"},
		"Exemptions": {"exemption"}, "Waivers": {"waiver"}, "Known violations": {"known"},
	}
	check := regexp.MustCompile("`([a-z]+\\.[a-z-]+)`(?: \\(([^)]*)\\))?")
	type listed struct {
		severity diag.Severity
		varies   bool
	}
	found := map[string]listed{}
	for _, row := range strings.Split(text, "\n") {
		cells := strings.Split(row, "|")
		if len(cells) < 4 || !strings.HasPrefix(row, "|") {
			continue
		}
		area := strings.TrimSpace(cells[1])
		prefixes, ok := areas[area]
		if !ok {
			if area != "Area" && area != "---" {
				t.Errorf("the table of built-in checks has the area %q, which the test does not know", area)
			}
			continue
		}
		for _, m := range check.FindAllStringSubmatch(cells[2], -1) {
			id, says := m[1], m[2]
			prefix, _, _ := strings.Cut(id, ".")
			if !slices.Contains(prefixes, prefix) {
				t.Errorf("%s is listed in the area %s", id, area)
			}
			if _, twice := found[id]; twice {
				t.Errorf("%s is listed twice", id)
			}
			l := listed{severity: diag.Error}
			switch {
			case strings.HasPrefix(says, "warn in the first status"), strings.HasPrefix(says, "at the severity of"):
				l.varies = true
			case strings.HasPrefix(says, "warn"):
				l.severity = diag.Warn
			case strings.HasPrefix(says, "info"):
				l.severity = diag.Info
			}
			found[id] = l
		}
	}
	for _, c := range diag.Checks {
		l, ok := found[c.ID]
		switch {
		case !ok:
			t.Errorf("the table of built-in checks lacks %s", c.ID)
		case l.varies != c.Varies:
			t.Errorf("%s: the table says that its severity varies: %v; the engine: %v", c.ID, l.varies, c.Varies)
		case !l.varies && l.severity != c.Default:
			t.Errorf("%s: the table gives it the severity %s, and the engine %s", c.ID, l.severity, c.Default)
		}
		delete(found, c.ID)
	}
	for id := range found {
		t.Errorf("the table of built-in checks lists %s, which the engine does not have", id)
	}
}
