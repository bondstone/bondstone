package tally

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/known"
	"github.com/bondstone/bondstone/internal/testrepo"
)

func TestCountNodesAndCoverage(t *testing.T) {
	files := testrepo.NotesRepo("code: {include: [\"src/**\"]}\n")
	files[".bondstone/packs/plain/pack.yaml"] = "version: 1.0.0\nengine: ^1.0\ndescription: P.\ntypes:\n  plain:\n    description: P.\n    id: PL-{n}\n    path: docs/plain/{id}.md\n"
	files[".bondstone/packs/plain/templates/plain.md"] = "Text.\n"
	files[".bondstone/profile.yaml"] = "engine: ^1.0\ntarget: main\npacks: [notes@^1.0, plain@^1.0]\ncode: {include: [\"src/**\"]}\n"
	files["docs/notes/NOTE-1.md"] = testrepo.Note("1", "done")
	files["docs/notes/NOTE-2.md"] = testrepo.Note("2", "done")
	files["docs/notes/NOTE-3.md"] = testrepo.Note("3", "done")
	files["docs/plain/PL-1.md"] = "---\nid: PL-1\ntype: plain\ntitle: P\n---\n\nText.\n"
	// The code that tags two of the three notes is a fixture, since it holds tag text.
	tags, err := os.ReadFile(filepath.Join("testdata", "a.go"))
	if err != nil {
		t.Fatal(err)
	}
	files["src/a.go"] = string(tags)
	r, m := testrepo.Load(t, testrepo.New(t, files))
	_, _, g := documents.Check(r, m)
	_, tagged := code.Check(r, m, g)
	got := Count(Checked{Model: m, Graph: g, Tagged: tagged}, "2027-01-01", 30)
	nodes := []diag.TypeCount{
		{Type: "notes/note", Count: 3, Statuses: []diag.StatusCount{{Status: "open"}, {Status: "done", Count: 3}, {Status: "gone"}}},
		{Type: "plain/plain", Count: 1},
	}
	if !reflect.DeepEqual(got.Nodes, nodes) {
		t.Errorf("nodes %+v", got.Nodes)
	}
	// 2 of 3 is 66%, rounded down.
	if c := got.Coverage; len(c) != 1 || c[0].NeedsCode != 3 || c[0].Tagged != 2 || *c[0].Percent != 66 {
		t.Errorf("coverage %+v", c)
	}
	if got.Exemptions != nil {
		t.Error("exemptions counted without a base")
	}
}

// Needs answers as code.uncovered does, for every status of every code-traceable type of the
// library.
func TestNeedsAsCodeUncovered(t *testing.T) {
	manifests, err := filepath.Glob(filepath.Join("..", "..", "library", "packs", "*", "pack.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	// A repository without code, so that no node is tagged.
	r, empty := testrepo.Load(t, testrepo.New(t, map[string]string{".bondstone/profile.yaml": "engine: ^1.0\ntarget: main\n"}))
	for _, path := range manifests {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(filepath.Dir(path))
		files := map[string]string{
			".bondstone/profile.yaml":                 "engine: ^1.0\ntarget: main\npacks: [" + name + "@^1.0]\n",
			".bondstone/packs/" + name + "/pack.yaml": string(b),
		}
		templates, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "templates", "*"))
		for _, template := range templates {
			text, err := os.ReadFile(template)
			if err != nil {
				t.Fatal(err)
			}
			files[".bondstone/packs/"+name+"/templates/"+filepath.Base(template)] = string(text)
		}
		_, m := testrepo.Load(t, testrepo.New(t, files))
		for _, typ := range m.Types() {
			ct := typ.Traits.CodeTraceable
			if ct == nil {
				continue
			}
			for _, status := range typ.Statuses {
				seen++
				g := &documents.Graph{Nodes: []*documents.Node{{ID: "X", Type: typ, Status: status,
					Document: &documents.Document{Path: "x.md"}}}}
				diags, _ := code.Check(r, empty, g)
				uncovered := slices.ContainsFunc(diags, func(d diag.Diagnostic) bool { return d.Rule == diag.CodeUncovered })
				if got := ct.Needs(status); got != uncovered {
					t.Errorf("%s %s: Needs %v, code.uncovered %v", typ.Name, status, got, uncovered)
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("no status of a code-traceable type")
	}
}

func TestCountWaiversKnownAndExemptions(t *testing.T) {
	_, m := testrepo.Load(t, testrepo.New(t, testrepo.NotesRepo("rules:\n  dated:\n    kind: diff\n    description: D.\n    on: {code: true}\n    require: {changed: {type: note}}\n    exempt: Spec-Impact\n")))
	yes := true
	waiver := func(rule, node, until string, state gate.State, dropped int) gate.Judged {
		w := config.Waiver{Rule: rule, Node: node, Until: until}
		if node == "" {
			w.All = &yes
		}
		return gate.Judged{Waiver: w, State: state, Dropped: dropped}
	}
	abc, def := "abc", "def"
	exempted := func(rule string, commits ...string) diag.Diagnostic {
		d := diag.Diagnostic{Rule: rule, Suppressed: "exempted"}
		for _, c := range commits {
			d.Exemptions = append(d.Exemptions, diag.Exemption{Commit: c})
		}
		return d
	}
	got := Count(Checked{Model: m, Graph: &documents.Graph{},
		Waivers: []gate.Judged{
			waiver("b", "N-1", "2027-01-31", gate.InForce, 1),
			waiver("a", "", "2027-01-01", gate.InForce, 0),
			waiver("c", "N-1", "2027-01-31", gate.InForce, 1),
			waiver("d", "N-1", "2027-02-01", gate.InForce, 1),
			waiver("e", "N-1", "2026-01-01", gate.Expired, 0),
			waiver("f", "N-1", "2028-01-01", gate.Invalid, 0),
		},
		Known: known.Matched{Matched: []config.KnownEntry{{Rule: "z"}, {Rule: "a"}, {Rule: "z"}}, Unmatched: []known.Unmatched{{}}},
		Based: true, Commits: []string{abc, def},
		Diags: []diag.Diagnostic{exempted("profile/dated", def, ""), exempted(diag.KnownAdded, abc), exempted("profile/dated", abc), {Rule: "other"}},
	}, "2027-01-01", 30)
	w := got.Waivers
	var listed []string
	for _, e := range w.Expiring {
		listed = append(listed, e.Rule)
	}
	// until equal to the date plus the days counts; by until, then place.
	if w.Holding != 4 || w.Unused != 1 || w.Expired != 1 || w.Invalid != 1 || !slices.Equal(listed, []string{"a", "b", "c"}) {
		t.Errorf("waivers %+v, listed %v", w, listed)
	}
	if k := got.Known; k.Entries != 4 || k.Matched != 3 || k.Unmatched != 1 || !reflect.DeepEqual(k.Rules, []diag.RuleCount{{Rule: "a", Count: 1}, {Rule: "z", Count: 2}}) {
		t.Errorf("known %+v", k)
	}
	want := []diag.KeyCount{
		{Key: config.ResetKey, Count: 1, Commits: []*string{&abc}},
		{Key: "Spec-Impact", Count: 2, Commits: []*string{&abc, &def, nil}},
	}
	if got.Violations != 3 || !reflect.DeepEqual(got.Exemptions, want) {
		t.Errorf("%d exempted, %+v", got.Violations, got.Exemptions)
	}
}
