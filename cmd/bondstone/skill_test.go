package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/bondstone/bondstone/internal/cli"
	"github.com/bondstone/bondstone/internal/diag"
)

// readSkill reads a copy of the skill of this repository, every line ending as LF and without a
// byte-order mark.
func readSkill(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r\n", "\n")
}

const shippedSkill = "skill/bondstone/SKILL.md"

// skillParts gives the frontmatter of the skill and its body.
func skillParts(t *testing.T) (front map[string]string, body string) {
	t.Helper()
	after, found := strings.CutPrefix(readSkill(t, shippedSkill), "---\n")
	head, body, closed := strings.Cut(after, "\n---\n")
	if !found || !closed {
		t.Fatal("the skill has no frontmatter")
	}
	if err := yaml.Unmarshal([]byte(head), &front); err != nil {
		t.Fatalf("the frontmatter does not parse: %v", err)
	}
	return front, body
}

// The steps and Only commands that exist: the skill says when to use it, names the commands in
// the order of its steps, and no command that is not in the engine's own list, none counted as
// one that comes later; bondstone baseline
// --prune is how it says that fixed known violations are removed.
// bondstone: REQ-AGT-011
func TestSkill(t *testing.T) {
	front, body := skillParts(t)
	if front["name"] != "bondstone" || strings.TrimSpace(front["description"]) == "" {
		t.Errorf("the frontmatter names the skill %q and describes it as %q", front["name"], front["description"])
	}
	last, before := -1, ""
	for _, step := range []string{"bondstone context", "bondstone new", "bondstone status", "bondstone supersede",
		"bondstone gen", "bondstone check --base", "bondstone explain"} {
		at := strings.Index(body, step)
		if at < 0 {
			t.Errorf("the skill does not name %s", step)
			continue
		}
		if at < last {
			t.Errorf("the skill names %s before %s", step, before)
		}
		last, before = at, step
	}
	// A command is named in code; in prose, the word may follow bondstone, as in "set bondstone up".
	named := regexp.MustCompile("`bondstone[ \n]+((?:profile|pack)[ \n]+[a-z-]+|[a-z][a-z-]*)")
	for _, found := range named.FindAllStringSubmatch(front["description"]+"\n\n"+body, -1) {
		command := strings.Join(strings.Fields(found[1]), " ")
		if !slices.Contains(cli.Commands, command) {
			t.Errorf("the skill names bondstone %s, which the engine does not have", command)
		}
	}
	if !strings.Contains(body, "`bondstone baseline --prune`") {
		t.Error("the skill does not name bondstone baseline --prune as the removal of fixed known violations")
	}
	t.Run("Setting a repository up", func(t *testing.T) {
		description := front["description"]
		if !strings.Contains(description, ".bondstone/profile.yaml") || !strings.Contains(description, "set bondstone up") {
			t.Errorf("the description does not name the profile and setting bondstone up: %q", description)
		}
		_, part, found := strings.Cut(body, "\n## Setting a repository up\n")
		if !found {
			t.Fatal("the skill has no part Setting a repository up")
		}
		part, _, _ = strings.Cut(part, "\n## ")
		if !strings.Contains(part, "only when the repository has no `.bondstone/profile.yaml` and the user asks") {
			t.Error("the part does not say that it applies only when the repository has no profile and the user asks for it")
		}
		last, before := -1, ""
		for _, step := range []string{"bondstone packs", "bondstone init --dry-run", "bondstone init`", "bondstone baseline`", "bondstone baseline --adopted"} {
			at := strings.Index(part, step)
			if at < 0 {
				t.Errorf("the part does not name %s", strings.TrimSuffix(step, "`"))
				continue
			}
			if first := strings.Index(body, step); first != strings.Index(body, part)+at {
				t.Errorf("the skill names %s before the part that sets a repository up", strings.TrimSuffix(step, "`"))
			}
			if at < last {
				t.Errorf("the skill names %s before %s", strings.TrimSuffix(step, "`"), strings.TrimSuffix(before, "`"))
			}
			last, before = at, step
		}
	})
}

// codeWords gives the words of every code span and code block of a text, split at characters
// other than letters, digits, -, . and /.
func codeWords(text string) []string {
	var code []string
	fenced := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			code = append(code, line)
			continue
		}
		parts := strings.Split(line, "`")
		for i := 1; i < len(parts); i += 2 {
			code = append(code, parts[i])
		}
	}
	return regexp.MustCompile(`[^\p{L}\p{N}./-]+`).Split(strings.Join(code, " "), -1)
}

// libraryNames gives the names that the components of library/ declare, short and full, read
// from their manifests as plain YAML, and the pattern of the ids of each of their types.
func libraryNames(t *testing.T) (names map[string]bool, ids []*regexp.Regexp) {
	t.Helper()
	names = map[string]bool{}
	manifests, err := filepath.Glob(filepath.Join("..", "..", "library", "*", "*", "*.yaml"))
	if err != nil || len(manifests) == 0 {
		t.Fatal("no manifests in library/", err)
	}
	type field struct {
		Type    string `yaml:"type"`
		Pattern string `yaml:"pattern"`
	}
	type declared struct {
		ID     string           `yaml:"id"`
		ItemOf string           `yaml:"item-of"`
		Fields map[string]field `yaml:"fields"`
	}
	for _, path := range manifests {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			Types map[string]declared `yaml:"types"`
			Links map[string]any      `yaml:"links"`
			Rules map[string]any      `yaml:"rules"`
		}
		if err := yaml.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		component := filepath.Base(filepath.Dir(path))
		names[component] = true
		add := func(name string) { names[name], names[component+"/"+name] = true, true }
		for name, typ := range m.Types {
			add(name)
			// The text of a placeholder of a field: its pattern, a version, or a slug.
			text := func(of declared, name string) string {
				switch f := of.Fields[name]; {
				case f.Pattern != "":
					return "(?:" + strings.Trim(f.Pattern, "^$") + ")"
				case f.Type == "version":
					return `[0-9]+\.[0-9]+\.[0-9]+`
				}
				return "[a-z0-9-]+"
			}
			expr := regexp.MustCompile(`\{[^}]*\}|[^{}]+`).ReplaceAllStringFunc(typ.ID, func(part string) string {
				name, placeholder := strings.CutPrefix(part, "{")
				if !placeholder {
					return regexp.QuoteMeta(part)
				}
				name = strings.TrimSuffix(name, "}")
				switch field, ofDocument := strings.CutPrefix(name, "document."); {
				case name == "n" || strings.HasPrefix(name, "n:"):
					return "[0-9]+"
				case ofDocument:
					return text(m.Types[typ.ItemOf], field)
				}
				return text(typ, name)
			})
			ids = append(ids, regexp.MustCompile("^"+expr+"$"))
		}
		for name := range m.Links {
			add(name)
		}
		for name := range m.Rules {
			add(name)
		}
	}
	return names, ids
}

// No name of the library: no code span or code block of the skill names a component, a type, a
// link or a rule of the library, a built-in check or an id, so that it fits every profile.
// bondstone: REQ-AGT-012
func TestSkillNamesNoMethod(t *testing.T) {
	names, ids := libraryNames(t)
	for _, c := range diag.Checks {
		names[c.ID] = true
	}
	for _, id := range []string{"CAP-habits", "REQ-HAB-001", "ADR-004", "BUG-001", "1.2.0"} {
		if !slices.ContainsFunc(ids, func(p *regexp.Regexp) bool { return p.MatchString(id) }) {
			t.Errorf("no id pattern of the library matches %s, so the test cannot tell an id", id)
		}
	}
	_, body := skillParts(t)
	words := codeWords(body)
	if !slices.Contains(words, "bondstone") {
		t.Fatal("no word of the skill's code was read")
	}
	for _, word := range words {
		switch {
		case names[word]:
			t.Errorf("the skill names %q, which the library or the engine declares", word)
		case slices.ContainsFunc(ids, func(p *regexp.Regexp) bool { return p.MatchString(word) }):
			t.Errorf("the skill names %q, which is an id", word)
		}
	}
}

// This repository: the skill that its sessions read is the skill that bondstone ships.
// bondstone: REQ-AGT-013
func TestSkillOfThisRepository(t *testing.T) {
	if readSkill(t, ".claude/skills/bondstone/SKILL.md") != readSkill(t, shippedSkill) {
		t.Errorf(".claude/skills/bondstone/SKILL.md differs from %s; copy the skill again", shippedSkill)
	}
}
