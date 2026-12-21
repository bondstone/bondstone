package athand

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// listed writes each node with its reasons, one line a node.
func listed(nodes []Node) []string {
	var out []string
	for _, n := range nodes {
		var reasons []string
		for _, r := range n.Reasons {
			switch r.Kind {
			case ReasonTagged:
				reasons = append(reasons, fmt.Sprintf("tagged %s:%d", r.File, r.Line))
			case ReasonDocument:
				reasons = append(reasons, "holds "+strings.Join(r.Items, " "))
			case ReasonLink:
				reasons = append(reasons, r.Source+" "+r.Link+" "+r.Target)
			default:
				reasons = append(reasons, r.Kind)
			}
		}
		out = append(out, n.Node.ID+": "+strings.Join(reasons, "; "))
	}
	return out
}

func nodesOf(t *testing.T, in Input) []string {
	t.Helper()
	files, env := Files(in)
	if env != nil {
		t.Fatal(env)
	}
	return listed(Nodes(in, files))
}

// Documents among the files by path, then tagged nodes by file and line, then the documents of
// items by their first item, then the nodes one link away in the natural order of ids; a node
// once with every reason.
func TestOrderOfNodesAndReasons(t *testing.T) {
	in := input(t, base(map[string]string{
		"docs/PLAN-002.md":  plan("002", "", "T-003"),
		"docs/PLAN-003.md":  plan("003", "needs: [PLAN-001, PLAN-002]\n"),
		"docs/PLAN-1000.md": plan("1000", "needs: [PLAN-001]\n"),
		"docs/PLAN-009.md":  plan("009", "needs: [PLAN-001, PLAN-404]\n"),
		"docs/PLAN-010.md":  plan("010", "needs: [PLAN-009]\n"),
		"src/a.py":          "# bondstone: T-003\ndef a():\n    pass\n\n\n# bondstone: T-001 T-002 T-404\ndef b():\n    pass\n",
		"src/b.py":          "# bondstone: T-003\ndef a():\n    pass\n",
	}), "docs/PLAN-003.md", "src/a.py", "src/b.py")
	want := []string{
		"PLAN-003: file; PLAN-003 needs PLAN-001; PLAN-003 needs PLAN-002",
		"T-003: tagged src/a.py:1; tagged src/b.py:1",
		"T-001: tagged src/a.py:6",
		"T-002: tagged src/a.py:6",
		"PLAN-002: holds T-003; PLAN-003 needs PLAN-002",
		"PLAN-001: holds T-001 T-002; PLAN-003 needs PLAN-001",
		"PLAN-009: PLAN-009 needs PLAN-001",
		"PLAN-1000: PLAN-1000 needs PLAN-001",
	}
	// PLAN-003 is among the files and links to both documents of items, so each of the three
	// is one link from another; PLAN-010 is two links away.
	if got := nodesOf(t, in); !reflect.DeepEqual(got, want) {
		t.Errorf("nodes:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A link gives a reason to the node one link away only from a node listed for another reason,
// never from one listed for a link, in either direction; a repeated reason is kept once.
func TestLinksOneAway(t *testing.T) {
	in := input(t, base(map[string]string{
		"docs/PLAN-002.md": plan("002", "needs: [PLAN-001, PLAN-001]\n"),
		"docs/PLAN-003.md": plan("003", "needs: [PLAN-002]\n"),
	}), "docs/PLAN-001.md")
	want := []string{
		"PLAN-001: file",
		"PLAN-002: PLAN-002 needs PLAN-001",
	}
	if got := nodesOf(t, in); !reflect.DeepEqual(got, want) {
		t.Errorf("nodes:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
