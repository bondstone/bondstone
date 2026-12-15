package export

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/testrepo"
)

// component copies a component of the library of this repository into the files of a repository,
// as the folder of a component of its own.
func component(t *testing.T, files map[string]string, kind, name string) {
	t.Helper()
	root := filepath.Join("..", "..", "library", kind+"s", name)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.Contains(path, "fixtures") {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		files[".bondstone/"+kind+"s/"+name+"/"+filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

const capDoc = `---
id: CAP-habits
type: capability
title: Habits
status: active
owner: sam
code: HAB
constrained-by: [%s]
---
## Purpose

Text.

## Requirements
### REQ-HAB-001: Create
status: planned

The app SHALL do it.
`

// exported makes a repository of decisions, a capability and code, and gives its export.
func exported(t *testing.T, files map[string]string) *diag.GraphExport {
	t.Helper()
	all := map[string]string{
		".bondstone/profile.yaml": "engine: ^1.0\ntarget: main\npacks: [adr@^1.0, capability@^1.0]\nbridges: [adr-capability@^1.0]\ncode: {include: [\"src/**\"]}\n",
	}
	component(t, all, "pack", "adr")
	component(t, all, "pack", "capability")
	component(t, all, "bridge", "adr-capability")
	for k, v := range files {
		all[k] = v
	}
	r, m := testrepo.Load(t, testrepo.New(t, all))
	_, _, g := documents.Check(r, m)
	return Whole(r, m, g)
}

func ids(x *diag.GraphExport) []string {
	var out []string
	for _, n := range x.Nodes {
		out = append(out, n.ID)
	}
	return out
}

// The nodes: the natural order of ids, a node without an id and a document that cannot be loaded
// left out, an item with its document and the line of its heading, the status, the roles sorted,
// and the fields with the owner first and a list as a list.
func TestWholeNodes(t *testing.T) {
	adr := fmtADR
	x := exported(t, map[string]string{
		"docs/adr/ADR-1000-a.md":          adr("ADR-1000", "Thousand", ""),
		"docs/adr/ADR-999-b.md":           adr("ADR-999", "Nine", ""),
		"docs/adr/ADR-002-c.md":           adr("ADR-002", "Two", "supersedes: ADR-999\n"),
		"docs/adr/ADR-003-d.md":           "## Context\n\nNo frontmatter.\n",
		"docs/capabilities/CAP-habits.md": strings.Replace(capDoc, "[%s]", "[ADR-002]", 1),
	})
	if got, want := ids(x), []string{"ADR-002", "ADR-999", "ADR-1000", "CAP-habits", "REQ-HAB-001"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("nodes %v, want %v", got, want)
	}
	byID := map[string]diag.GraphNode{}
	for _, n := range x.Nodes {
		byID[n.ID] = n
	}
	adr2 := byID["ADR-002"]
	if adr2.Type != "adr/adr" || adr2.Title != "Two" || adr2.Status == nil || *adr2.Status != "accepted" ||
		adr2.Document != nil || adr2.Line != nil || len(adr2.Roles) != 0 {
		t.Errorf("ADR-002 %+v", adr2)
	}
	if got := mustJSON(t, adr2.Fields); got != `{"owner":"sam","date":"2026-02-01"}` {
		t.Errorf("fields of ADR-002 %s", got)
	}
	c := byID["CAP-habits"]
	if !reflect.DeepEqual(c.Roles, []string{"living-spec"}) || mustJSON(t, c.Fields) != `{"owner":"sam","code":"HAB"}` {
		t.Errorf("CAP-habits %+v", c)
	}
	req := byID["REQ-HAB-001"]
	if req.Document == nil || *req.Document != "CAP-habits" || req.Line == nil || *req.Line != 15 || *req.Status != "planned" ||
		req.File != "docs/capabilities/CAP-habits.md" || mustJSON(t, req.Fields) != `{}` {
		t.Errorf("REQ-HAB-001 %+v", req)
	}
}

func fmtADR(id, title, extra string) string {
	return "---\nid: " + id + "\ntype: adr\ntitle: " + title + "\nstatus: accepted\nowner: sam\ndate: 2026-02-01\n" + extra + "---\n\n## Context\n\nText.\n"
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A status that a type does not have is nil, and an owner and a list are written as written.
func TestWholeStatusAndLists(t *testing.T) {
	files := map[string]string{
		".bondstone/profile.yaml": "engine: ^1.0\ntarget: main\npacks: [tagged@^1.0]\n",
		".bondstone/packs/tagged/pack.yaml": `version: 1.0.0
engine: ^1.0
description: The pack tagged.
types:
  tagged:
    description: A thing with tags.
    id: T-{n}
    path: docs/t/{id}.md
    fields:
      kind: {description: The kind.}
      tags: {many: true, description: The tags.}
`,
		".bondstone/packs/tagged/templates/tagged.md": "Text.\n",
		"docs/t/T-1.md": "---\nid: T-1\ntype: tagged\ntitle: One\ntags: [b, a]\nkind: x\n---\n\nText.\n",
	}
	r, m := testrepo.Load(t, testrepo.New(t, files))
	_, _, g := documents.Check(r, m)
	x := Whole(r, m, g)
	if len(x.Nodes) != 1 || x.Nodes[0].Status != nil {
		t.Fatalf("%+v", x.Nodes)
	}
	// The order of the declaration: kind, then tags; a list as a list.
	if got := mustJSON(t, x.Nodes[0].Fields); got != `{"kind":"x","tags":["b","a"]}` {
		t.Errorf("fields %s", got)
	}
}

// Links are grouped by the full name of the link, a link written short and qualified is one, each
// target once, in the natural order, and a target that names no node is broken.
func TestWholeLinks(t *testing.T) {
	x := exported(t, map[string]string{
		"docs/adr/ADR-001-a.md": fmtADR("ADR-001", "One", ""),
		"docs/adr/ADR-002-b.md": fmtADR("ADR-002", "Two", ""),
		"docs/adr/ADR-010-c.md": fmtADR("ADR-010", "Ten", "supersedes: ADR-001\n"),
		"docs/capabilities/CAP-habits.md": strings.Replace(capDoc, "constrained-by: [%s]",
			"constrained-by: [ADR-010, ADR-009, ADR-002, ADR-002]\nadr-capability/constrained-by: [ADR-001]", 1),
	})
	var got []string
	for _, l := range x.Links {
		got = append(got, strings.Join([]string{l.From, l.Link, l.Short, l.Inverse, l.To, map[bool]string{true: "broken", false: "ok"}[l.Broken]}, " "))
	}
	want := []string{
		"ADR-010 adr/supersedes supersedes superseded-by ADR-001 ok",
		"CAP-habits adr-capability/constrained-by constrained-by constrains ADR-001 ok",
		"CAP-habits adr-capability/constrained-by constrained-by constrains ADR-002 ok",
		"CAP-habits adr-capability/constrained-by constrained-by constrains ADR-009 broken",
		"CAP-habits adr-capability/constrained-by constrained-by constrains ADR-010 ok",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("links\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Regions are in the order of files and lines, each id once in the order written, and start and
// end are nil when a tag covers no code. A file that is not code has none. The code is in
// testdata, since it holds tag text.
func TestWholeRegions(t *testing.T) {
	files := map[string]string{}
	for from, to := range map[string]string{"a.py": "src/a.py", "b.py": "src/b.py", "c.py": "other/c.py"} {
		b, err := os.ReadFile(filepath.Join("testdata", from))
		if err != nil {
			t.Fatal(err)
		}
		files[to] = string(b)
	}
	x := exported(t, files)
	var got []string
	for _, r := range x.Regions {
		s, e := "none", "none"
		if r.Start != nil {
			s, e = itoa(*r.Start), itoa(*r.End)
		}
		got = append(got, r.File+" "+itoa(r.Line)+" "+s+" "+e+" "+strings.Join(r.Nodes, ","))
	}
	want := []string{"src/a.py 1 2 2 REQ-HAB-002,REQ-HAB-001", "src/a.py 4 none none REQ-HAB-001"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("regions %v, want %v", got, want)
	}
}

// A path that is not UTF-8, which only some file systems take, is exported with U+FFFD for each
// byte of it that is not, as JSON writes it, so that every format writes UTF-8 and they agree.
func TestWholePathsNotUTF8(t *testing.T) {
	if err := os.WriteFile(filepath.Join(t.TempDir(), "gr\xf6.py"), nil, 0o644); err != nil {
		t.Skipf("this file system takes no name that is not UTF-8: %v", err)
	}
	b, err := os.ReadFile(filepath.Join("testdata", "a.py"))
	if err != nil {
		t.Fatal(err)
	}
	x := exported(t, map[string]string{
		"docs/adr/ADR-001-gr\xf6\xdfe.md": fmtADR("ADR-001", "One", ""),
		"src/gr\xf6.py":                   string(b),
	})
	if len(x.Nodes) != 1 || x.Nodes[0].File != "docs/adr/ADR-001-gr��e.md" {
		t.Errorf("nodes %+v", x.Nodes)
	}
	if len(x.Regions) == 0 {
		t.Fatal("no region")
	}
	for _, r := range x.Regions {
		if r.File != "src/gr�.py" {
			t.Errorf("region in %q", r.File)
		}
	}
	data, err := json.Marshal(x.Regions[0].File)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `"src/gr`+"�"+`.py"` {
		t.Errorf("JSON writes %s", data)
	}
}

// Two nodes with one id are both exported, in the order of their files byte by byte.
func TestWholeNodesOfOneID(t *testing.T) {
	x := exported(t, map[string]string{
		"docs/adr/ADR-005-b.md": fmtADR("ADR-005", "B", ""),
		"docs/adr/ADR-005-a.md": fmtADR("ADR-005", "A", ""),
	})
	if len(x.Nodes) != 2 || x.Nodes[0].File != "docs/adr/ADR-005-a.md" || x.Nodes[1].File != "docs/adr/ADR-005-b.md" {
		t.Errorf("%+v", x.Nodes)
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }
