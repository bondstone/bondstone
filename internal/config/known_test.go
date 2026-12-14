package config_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/testrepo"
)

func readList(t *testing.T, content string) ([]config.KnownEntry, []string) {
	t.Helper()
	files := map[string]string{}
	if content != "" {
		files[".bondstone/known.yaml"] = content
	}
	r, env := repo.Open(testrepo.New(t, files))
	if env != nil {
		t.Fatal(env)
	}
	entries, diags := config.ReadKnown(r)
	var problems []string
	for _, d := range diags {
		if d.Rule != "config.invalid" {
			t.Errorf("a problem of the rule %s", d.Rule)
		}
		problems = append(problems, d.Message)
	}
	return entries, problems
}

// A block list and a flow list read alike, each entry at its start; a missing file holds none.
func TestReadKnown(t *testing.T) {
	block := "known:\n  - rule: a\n    node: N-1\n    detail: ''\n  - rule: b\n    file: src/a.go\n"
	flow := "known: [{rule: a, node: N-1, detail: ''}, {rule: b, file: src/a.go}]\n"
	for name, content := range map[string]string{"block": block, "flow": flow,
		"CRLF and a mark": "\ufeff" + strings.ReplaceAll(block, "\n", "\r\n")} {
		entries, problems := readList(t, content)
		if len(problems) > 0 || len(entries) != 2 {
			t.Fatalf("%s: %v %v", name, entries, problems)
		}
		if e := entries[0]; e.Rule != "a" || e.Node != "N-1" || e.File != "" || e.Detail == nil || *e.Detail != "" {
			t.Errorf("%s: %+v", name, e)
		}
		if e := entries[1]; e.Rule != "b" || e.File != "src/a.go" || e.Detail != nil {
			t.Errorf("%s: %+v", name, e)
		}
	}
	entries, _ := readList(t, block)
	if p := entries[1].Place; p.Line != 5 || p.Column != 3 {
		t.Errorf("the second entry starts at %d:%d, want 5:3", p.Line, p.Column)
	}
	if entries, problems := readList(t, ""); len(entries) != 0 || len(problems) != 0 {
		t.Errorf("without a file: %v %v", entries, problems)
	}
}

// Each wrong entry is one problem; an unknown rule and a repeated entry are none.
func TestReadKnownProblems(t *testing.T) {
	for name, content := range map[string]string{
		"both":             "known:\n  - {rule: a, node: N-1, file: f}\n",
		"neither":          "known:\n  - {rule: a}\n",
		"no rule":          "known:\n  - {node: N-1}\n",
		"an unknown key":   "known:\n  - {rule: a, node: N-1, line: 3}\n",
		"a detail list":    "known:\n  - {rule: a, node: N-1, detail: [x]}\n",
		"an empty rule":    "known:\n  - {rule: '', node: N-1}\n",
		"a key at the top": "known: []\nother: 1\n",
	} {
		if _, problems := readList(t, content); len(problems) != 1 {
			t.Errorf("%s: %v", name, problems)
		}
	}
	if _, problems := readList(t, "\xff\xfek\x00"); len(problems) != 1 || !strings.Contains(problems[0], "not UTF-8") {
		t.Errorf("UTF-16: %v", problems)
	}
	if entries, problems := readList(t, "known:\n  - {rule: no.such, node: N-1}\n  - {rule: no.such, node: N-1}\n"); len(problems) != 0 || len(entries) != 2 {
		t.Errorf("an unknown rule and a repeat: %v %v", entries, problems)
	}
}

func TestNeverKnown(t *testing.T) {
	files := testrepo.NotesRepo("extends: [team@^1.0]\nrules:\n  dated:\n    kind: diff\n    description: D.\n    on: {code: true}\n    require: {changed: {type: note}}\n")
	files[".bondstone/presets/team/preset.yaml"] = "version: 1.0.0\nengine: ^1.0\ndescription: T.\n" +
		"locks: {link.broken: {known: false}, section.missing: {}}\n"
	_, m := testrepo.Load(t, testrepo.New(t, files))
	for name, want := range map[string]string{
		"notes/signed": "declaration", "link.broken": "preset team", "section.missing": "",
		"profile/dated": "kind", "config.invalid": "kind", "history.step": "kind", "exemption.malformed": "kind",
		"view.stale": "kind", "waiver.unused": "kind", "known.added": "kind", "code.uncovered": "", "no.such": "",
	} {
		if got := m.NeverKnown(name); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	if keys := m.ExemptKeys(); !slices.Equal(keys, []string{config.ResetKey}) {
		t.Errorf("the keys of trailers: %v", keys)
	}
}
