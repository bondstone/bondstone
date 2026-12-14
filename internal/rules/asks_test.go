package rules

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
)

const asksPack = `version: 1.0.0
engine: ^1.0
description: Specs and notes.
types:
  spec:
    description: A spec.
    id: SPEC-{n:3}
    path: docs/{id}.md
  item:
    description: An item of a spec.
    item-of: spec
    section: Items
    heading: "### {id}: {title}"
    id: I-{n:3}
    traits:
      code-traceable: {}
links:
  needs:
    description: What it needs.
    from: spec
    to: spec
    inverse: needed-by
`

const asksProfile = `engine: ^1.0
target: main
packs: [specs@^1.0]
code:
  include: ["src/**"]
rules:
  a-traced:
    kind: diff
    description: Traced specs change.
    on: { code: true }
    require:
      - { traced: { type: spec } }
      - { traced: { type: spec } }
    hint: Update {node}.
  b-linked:
    kind: diff
    description: What a changed spec needs changes.
    on: { nodes: { type: spec } }
    require: { linked: { select: { type: spec }, link: needs } }
    hint: Update {node}, which is under {link}.
  c-changed:
    kind: diff
    description: A spec changes.
    on: { code: true }
    require:
      any:
        - { changed: { type: spec } }
        - { traced: { type: spec } }
    hint: Change a spec.
  d-unset:
    kind: diff
    description: Nothing sets it off.
    on: { paths: ["db/**"] }
    require: { exists: { type: spec } }
  e-ignored:
    kind: diff
    description: Ignored.
    severity: ignore
    on: { code: true }
    require: { changed: { type: spec } }
`

func spec(n, extra string, items ...string) string {
	s := "---\nid: SPEC-" + n + "\ntype: spec\ntitle: Spec\n" + extra + "---\n\n## Items\n\n"
	for _, id := range items {
		s += "### " + id + ": Item\n\nText.\n\n"
	}
	return strings.TrimSuffix(s, "\n")
}

// asked gives what Asks gives for a change of the files at hand, without a base, one line for
// each node a rule names and one for what it asks of the whole change.
func asked(t *testing.T, atHand ...string) []string {
	t.Helper()
	files := map[string]string{
		".bondstone/profile.yaml":                  asksProfile,
		".bondstone/packs/specs/pack.yaml":         asksPack,
		".bondstone/packs/specs/templates/spec.md": "## Items\n",
		"docs/SPEC-001.md":                         spec("001", "needs: [SPEC-003, SPEC-002]\n", "I-001"),
		"docs/SPEC-002.md":                         spec("002", "", "I-002"),
		"docs/SPEC-003.md":                         spec("003", "needs: [SPEC-002]\n"),
		"src/a.py":                                 "# bondstone: I-002\ndef a():\n    pass\n\n\n# bondstone: I-001\ndef b():\n    pass\n",
	}
	dir := t.TempDir()
	for path, content := range files {
		full := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	r, env := repo.Open(dir)
	if env != nil {
		t.Fatal(env)
	}
	m, diags, env := config.Load(r, &library.Library{}, nil)
	if env != nil || len(diags) > 0 {
		t.Fatal(env, diags)
	}
	_, _, g := documents.Check(r, m)
	_, tagged := code.Check(r, m, g)
	var changes []history.FileChange
	var nodes []history.NodeChange
	codeSet := map[string]bool{}
	for _, path := range atHand {
		kind := history.Modified
		if _, ok := files[path]; !ok {
			kind = history.Added
		}
		changes = append(changes, history.FileChange{Path: path, Kind: kind})
		if d := g.Path[path]; d != nil {
			nodes = append(nodes, history.NodeChange{Node: d.Node, Kind: kind})
		}
		if strings.HasPrefix(path, "src/") {
			codeSet[path] = true
		}
	}
	var out []string
	for _, ask := range Asks(r, m, g, tagged, history.AtHand(r, g, changes, nodes, nil), codeSet) {
		head := fmt.Sprintf("%s %v", ask.Rule.FullName(), ask.Files)
		if len(ask.Nodes) == 0 && ask.Whole == nil {
			out = append(out, head)
		}
		for _, n := range ask.Nodes {
			out = append(out, fmt.Sprintf("%s: %s: %s", head, n.Node.ID, n.Diagnostic.Hint))
		}
		if ask.Whole != nil {
			out = append(out, fmt.Sprintf("%s: change: %s", head, ask.Whole.Hint))
		}
	}
	return out
}

func TestAsks(t *testing.T) {
	for _, c := range []struct {
		name   string
		atHand []string
		want   []string
	}{
		{"a whole code file traces every tag, the documents in the order of their paths, each once",
			[]string{"src/a.py"},
			[]string{
				"profile/a-traced [src/a.py]: SPEC-001: Update SPEC-001.",
				"profile/a-traced [src/a.py]: SPEC-002: Update SPEC-002.",
				"profile/c-changed [src/a.py]: change: Change a spec.",
			}},
		{"linked lists every node named, in the order of first naming, changed or not",
			[]string{"docs/SPEC-001.md", "docs/SPEC-003.md"},
			[]string{
				"profile/b-linked [docs/SPEC-001.md docs/SPEC-003.md]: SPEC-003: Update SPEC-003, which is under needs.",
				"profile/b-linked [docs/SPEC-001.md docs/SPEC-003.md]: SPEC-002: Update SPEC-002, which is under needs.",
			}},
		{"a code file that does not exist yet is code when the set says so",
			[]string{"src/new.py"},
			[]string{
				"profile/a-traced [src/new.py]",
				"profile/c-changed [src/new.py]: change: Change a spec.",
			}},
		{"nothing sets a rule off", []string{"notes.md"}, nil},
	} {
		if got := asked(t, c.atHand...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n%s\nwant\n%s", c.name, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
	}
}
