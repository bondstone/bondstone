package rules

import (
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/testrepo"
	"github.com/bondstone/bondstone/internal/text"
)

// The exemption of known.added: its key is Known-Violations-Reset and no other; a trailer with
// nodes exempts the entries on those nodes for the whole change; one without nodes only when
// every commit that changed the list carries one, work not committed counting as the next.
func TestExemptKnownAdded(t *testing.T) {
	files := testrepo.NotesRepo("rules:\n  dated:\n    kind: diff\n    description: D.\n    on: {code: true}\n    require: {changed: {type: note}}\n    exempt: Spec-Impact\n")
	files["docs/notes/NOTE-1.md"] = testrepo.Note("1", "open")
	node := "NOTE-1"
	added := diag.Diagnostic{Rule: diag.KnownAdded, Severity: diag.Error, Node: &node, Place: text.FileOnly(config.KnownPath)}
	list := func(n string) map[string]string {
		return map[string]string{".bondstone/known.yaml": "known:\n  - {rule: section.missing, node: NOTE-1, detail: " + n + "}\n"}
	}
	for _, c := range []struct {
		name     string
		commits  []string // each changes the list
		other    string   // the message of a commit that leaves the list
		dirty    bool     // the list has work that is not committed
		given    []string
		exempted bool
	}{
		{name: "every commit carries the key", commits: []string{"a\n\nKnown-Violations-Reset: x", "b\n\nknown-violations-reset: y"}, exempted: true},
		{name: "one commit lacks it", commits: []string{"a\n\nKnown-Violations-Reset: x", "b"}},
		{name: "a commit that leaves the list needs none", commits: []string{"a\n\nKnown-Violations-Reset: x"}, other: "c", exempted: true},
		{name: "another key", commits: []string{"a\n\nSpec-Impact: x"}},
		{name: "work not committed lacks it", commits: []string{"a\n\nKnown-Violations-Reset: x"}, dirty: true},
		{name: "work not committed carries it", dirty: true, given: []string{"Known-Violations-Reset: x"}, exempted: true},
		{name: "the node named", commits: []string{"a"}, other: "c\n\nKnown-Violations-Reset: [NOTE-1] x", exempted: true},
	} {
		dir := testrepo.New(t, files)
		base := testrepo.Commit(t, dir, "base")
		for i, message := range c.commits {
			testrepo.Write(t, dir, list(string(rune('a'+i))))
			testrepo.Commit(t, dir, message)
		}
		if c.other != "" {
			testrepo.Write(t, dir, map[string]string{"other.txt": "x\n"})
			testrepo.Commit(t, dir, c.other)
		}
		if c.dirty {
			testrepo.Write(t, dir, list("z"))
		}
		r, m := testrepo.Load(t, dir)
		_, _, g := documents.Check(r, m)
		before, env := repo.AtCommit(dir, base)
		if env != nil {
			t.Fatal(env)
		}
		_, _, was := documents.Check(before, m)
		x, _, env := ReadExemptions(r, m, g, nil, history.Changes(m, r, before, g, was), base, c.given)
		if env != nil {
			t.Fatal(env)
		}
		got, env := x.Apply([]diag.Diagnostic{added})
		if env != nil {
			t.Fatal(env)
		}
		before.Close()
		if exempted := got[0].Suppressed == "exempted"; exempted != c.exempted {
			t.Errorf("%s: exempted %v, want %v", c.name, exempted, c.exempted)
		}
		if ExemptKey(m, added) != "Known-Violations-Reset" || ExemptKey(m, diag.Diagnostic{Rule: "profile/dated"}) != "Spec-Impact" ||
			ExemptKey(m, diag.Diagnostic{Rule: diag.KnownUnmatched}) != "" {
			t.Fatal("the keys")
		}
	}
}
