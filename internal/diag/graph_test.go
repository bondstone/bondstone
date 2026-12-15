package diag

import (
	"bytes"
	"strings"
	"testing"
)

func str(s string) *string { return &s }
func num(n int) *int       { return &n }

// naturally is a stand-in for the natural order of ids, which lies in a package that diag cannot
// import: here a run of digits is a number only when ids are as long as these.
func naturally(a, b string) bool {
	if len(a) != len(b) && strings.HasPrefix(a, "ADR-") && strings.HasPrefix(b, "ADR-") {
		return len(a) < len(b)
	}
	return a < b
}

func habits() *GraphExport {
	return &GraphExport{
		Nodes: []GraphNode{
			{ID: "ADR-001", Type: "adr/adr", Title: "Use Firebase", Status: str("superseded"), File: "docs/adr/ADR-001.md", Roles: []string{}, Fields: Object{}},
			{ID: "CAP-habits", Type: "capability/capability", Title: "Habit\ntracking", Status: str("active"), File: "docs/CAP-habits.md",
				Roles: []string{"living-spec"}, Fields: Object{{"owner", "sam"}, {"tags", []string{"a", "b"}}}},
			{ID: "REQ-HAB-001", Type: "capability/requirement", Title: "Create", Status: str("active"), File: "docs/CAP-habits.md",
				Document: str("CAP-habits"), Line: num(15), Roles: []string{}, Fields: Object{}},
			{ID: "NOTE-1", Type: "note/note", Title: "", File: "docs/NOTE-1.md", Roles: []string{}, Fields: Object{}},
		},
		Links: []GraphLink{
			{From: "CAP-habits", Link: "adr-capability/constrained-by", Short: "constrained-by", Inverse: "constrains", To: "ADR-001"},
			{From: "CAP-habits", Link: "adr-capability/constrained-by", Short: "constrained-by", Inverse: "constrains", To: "ADR-009", Broken: true},
		},
		Regions: []GraphRegion{
			{File: "src/a.py", Line: 1, Start: num(2), End: num(5), Nodes: []string{"REQ-HAB-001"}},
			{File: "src/a.py", Line: 7, Start: num(8), End: num(8), Nodes: []string{"REQ-HAB-001", "ADR-001"}},
			{File: "src/a.py", Line: 9, Nodes: []string{"CAP-habits"}},
		},
	}
}

func written(t *testing.T, r *Report) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteText(&b, r); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// The text: a line for each node, its roles, links by their short names with a broken target
// said, the regions that cover code and name it, a title on one line, no status in parentheses
// when there is none, then the counts.
func TestWriteGraphText(t *testing.T) {
	got := written(t, &Report{Command: "graph", Graph: &GraphPart{Export: habits()}})
	want := `ADR-001 Use Firebase (adr/adr, superseded) in docs/adr/ADR-001.md
  tagged in src/a.py:8
CAP-habits Habit tracking (capability/capability, active) in docs/CAP-habits.md
  role living-spec
  constrained-by ADR-001
  constrained-by ADR-009 (no such node)
REQ-HAB-001 Create (capability/requirement, active) in docs/CAP-habits.md:15
  tagged in src/a.py:2-5
  tagged in src/a.py:8
NOTE-1  (note/note) in docs/NOTE-1.md
Nodes: 4, links: 2, code tags: 3.
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// With a wrong configuration nothing is exported: its problems and the summary line stand alone.
// With warnings only, they come before the counts and no summary line is written.
func TestWriteGraphProblems(t *testing.T) {
	wrong := &Report{Command: "graph", Graph: &GraphPart{},
		Diagnostics: []Diagnostic{{Rule: ConfigInvalid, Severity: Error, Message: "bad", Hint: "Fix it."}}, Summary: Summary{Errors: 1}}
	if got, want := written(t, wrong), "error config.invalid: bad Hint: Fix it.\n1 error, 0 warnings\n"; !strings.HasSuffix(got, want) || strings.Contains(got, "Nodes:") {
		t.Errorf("got %q", got)
	}
	warned := &Report{Command: "graph", Graph: &GraphPart{Export: &GraphExport{}},
		Diagnostics: []Diagnostic{{Rule: ConfigInvalid, Severity: Warn, Message: "odd", Hint: "Mind it."}}, Summary: Summary{Warnings: 1}}
	got := written(t, warned)
	if !strings.Contains(got, "warn config.invalid: odd Hint: Mind it.\nNodes: 0, links: 0, code tags: 0.\n") || strings.Contains(got, "warning") {
		t.Errorf("got %q", got)
	}
}

func jsonOf(t *testing.T, r *Report) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteJSON(&b, r); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// The keys of the machine output in order; graph is null when nothing was exported and refused
// and error come last; a node, a region and every list write null or [] as the shape says.
func TestWriteGraphJSON(t *testing.T) {
	got := jsonOf(t, &Report{Command: "graph", Graph: &GraphPart{Export: habits()}})
	for _, want := range []string{
		"{\n  \"version\": 1,\n  \"command\": \"graph\",\n  \"outcome\": \"ok\",\n  \"diagnostics\": [],\n  \"summary\": {\n    \"errors\": 0,\n    \"warnings\": 0,\n    \"infos\": 0\n  },\n  \"graph\": {\n    \"select\": null,\n    \"nodes\": [\n",
		"        \"id\": \"ADR-001\",\n        \"type\": \"adr/adr\",\n        \"title\": \"Use Firebase\",\n        \"status\": \"superseded\",\n        \"file\": \"docs/adr/ADR-001.md\",\n        \"document\": null,\n        \"line\": null,\n        \"roles\": [],\n        \"fields\": {}\n",
		"\"title\": \"Habit\\ntracking\"",
		"\"fields\": {\n          \"owner\": \"sam\",\n          \"tags\": [\n            \"a\",\n            \"b\"\n          ]\n        }",
		"\"status\": null",
		"\"document\": \"CAP-habits\",\n        \"line\": 15,",
		"\"from\": \"CAP-habits\",\n        \"link\": \"adr-capability/constrained-by\",\n        \"inverse\": \"constrains\",\n        \"to\": \"ADR-009\",\n        \"broken\": true\n",
		"\"line\": 9,\n        \"start\": null,\n        \"end\": null,\n        \"nodes\": [\n          \"CAP-habits\"\n        ]",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the output lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "short") || strings.Contains(got, "refused") || strings.Contains(got, "\"error\"") {
		t.Errorf("a key that is not written: %s", got)
	}
}

func TestWriteGraphJSONSelectAndEmpty(t *testing.T) {
	x := &GraphExport{Select: &GraphSelect{IDs: []string{"A-1", "B-2"}, Depth: 0}}
	got := jsonOf(t, &Report{Command: "graph", Graph: &GraphPart{Export: x}})
	for _, want := range []string{"\"select\": {\n      \"ids\": [\n        \"A-1\",\n        \"B-2\"\n      ],\n      \"depth\": 0\n    }",
		"\"nodes\": []", "\"links\": []", "\"regions\": []"} {
		if !strings.Contains(got, want) {
			t.Errorf("the output lacks %q:\n%s", want, got)
		}
	}
}

func TestWriteGraphJSONWithoutAGraph(t *testing.T) {
	refused := &Report{Command: "graph", Outcome: Violations, Graph: &GraphPart{Refused: &EnvError{Message: "CAP-x names no node", Hint: "Give ids."}}}
	got := jsonOf(t, refused)
	if want := "  \"graph\": null,\n  \"refused\": {\n    \"message\": \"CAP-x names no node\",\n    \"hint\": \"Give ids.\"\n  }\n}\n"; !strings.HasSuffix(got, want) {
		t.Errorf("got %s", got)
	}
	env := NewEnvReport("graph", &EnvError{Message: "no tree", Hint: "Go there."})
	env.Graph = &GraphPart{}
	got = jsonOf(t, env)
	if want := "  \"graph\": null,\n  \"error\": {\n    \"message\": \"no tree\",\n    \"hint\": \"Go there.\"\n  }\n}\n"; !strings.HasSuffix(got, want) || !strings.Contains(got, "\"outcome\": \"environment\"") {
		t.Errorf("got %s", got)
	}
}

func mermaid(t *testing.T, x *GraphExport) string {
	t.Helper()
	var b bytes.Buffer
	if err := WriteMermaid(&b, x, naturally); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Keys follow the order of the nodes, the broken targets and the files; the characters of
// Mermaid in a label are written in one pass; a node without a status has its type alone; items
// hang from their documents and files from nothing but the nodes their regions name.
func TestWriteMermaid(t *testing.T) {
	x := habits()
	x.Nodes[1].Title = `Habits "#1" <core> & #quot;`
	x.Links = append(x.Links, GraphLink{From: "CAP-habits", Link: "adr-capability/constrained-by", Short: "constrained-by", To: "ADR-1000", Broken: true},
		GraphLink{From: "CAP-habits", Link: "adr-capability/constrained-by", Short: "constrained-by", To: "ADR-9", Broken: true},
		GraphLink{From: "CAP-habits", Link: "x/y", Short: "y", To: "ADR-9", Broken: true})
	got := mermaid(t, x)
	want := `flowchart LR
    n1["ADR-001: Use Firebase<br/>adr/adr, superseded"]
    n2["CAP-habits: Habits #quot;#35;1#quot; #lt;core#gt; & #35;quot;<br/>capability/capability, active"]
    n3["REQ-HAB-001: Create<br/>capability/requirement, active"]
    n4["NOTE-1: <br/>note/note"]
    m1["ADR-9"]:::missing
    m2["ADR-009"]:::missing
    m3["ADR-1000"]:::missing
    f1[["src/a.py"]]
    n2 -->|constrained-by| n1
    n2 -->|constrained-by| m2
    n2 -->|constrained-by| m3
    n2 -->|constrained-by| m1
    n2 -->|y| m1
    n2 -.- n3
    f1 -.-> n1
    f1 -.-> n3
    classDef missing stroke-dasharray: 4 4
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Without a broken link there is no class, a link to an id that two nodes carry is drawn to the
// first, an item whose document is not exported hangs from nothing, and a region that covers no
// code or names no exported node draws no file.
func TestWriteMermaidEdges(t *testing.T) {
	x := &GraphExport{
		Nodes: []GraphNode{
			{ID: "A-1", Type: "t/a", File: "a.md"}, {ID: "A-1", Type: "t/a", File: "b.md"},
			{ID: "I-1", Type: "t/i", File: "a.md", Document: str("D-9")},
			{ID: "I-2", Type: "t/i", File: "a.md", Document: str("A-1")},
		},
		Links:   []GraphLink{{From: "I-1", Short: "see", To: "A-1"}},
		Regions: []GraphRegion{{File: "z.py", Line: 1, Nodes: []string{"A-1"}}, {File: "y.py", Line: 1, Start: num(2), End: num(2), Nodes: []string{"Q-1"}}},
	}
	got := mermaid(t, x)
	want := "flowchart LR\n    n1[\"A-1: <br/>t/a\"]\n    n2[\"A-1: <br/>t/a\"]\n    n3[\"I-1: <br/>t/i\"]\n    n4[\"I-2: <br/>t/i\"]\n    n3 -->|see| n1\n    n1 -.- n4\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
