package export

import (
	"reflect"
	"testing"

	"github.com/bondstone/bondstone/internal/diag"
)

func made(id string, document string) diag.GraphNode {
	n := diag.GraphNode{ID: id, Type: "t/t", File: id + ".md", Roles: []string{}, Fields: diag.Object{}}
	if document != "" {
		n.Document = &document
	}
	return n
}

func link(from, to string, broken bool) diag.GraphLink {
	return diag.GraphLink{From: from, Link: "p/l", Short: "l", Inverse: "i", To: to, Broken: broken}
}

func region(line int, ids ...string) diag.GraphRegion {
	return diag.GraphRegion{File: "src/a.py", Line: line, Nodes: ids}
}

// A chain: A-1 links to A-2, A-3 links to A-2, A-3 links to a target that does not exist, and
// D-1 is the document of the items I-1 and I-2, of which I-1 links to A-3.
func chain() *diag.GraphExport {
	return &diag.GraphExport{
		Nodes:   []diag.GraphNode{made("A-1", ""), made("A-2", ""), made("A-3", ""), made("D-1", ""), made("I-1", "D-1"), made("I-2", "D-1"), made("Z-1", "")},
		Links:   []diag.GraphLink{link("A-1", "A-2", false), link("A-3", "A-2", false), link("A-3", "A-9", true), link("I-1", "A-3", false)},
		Regions: []diag.GraphRegion{region(1, "A-1"), region(2, "A-2", "Q-1"), region(3, "I-2"), region(4, "Q-1"), region(5, "Z-1")},
	}
}

func nodeIDs(x *diag.GraphExport) []string {
	out := []string{}
	for _, n := range x.Nodes {
		out = append(out, n.ID)
	}
	return out
}

func linkKeys(x *diag.GraphExport) []string {
	out := []string{}
	for _, l := range x.Links {
		out = append(out, l.From+">"+l.To)
	}
	return out
}

func regionLines(x *diag.GraphExport) []int {
	out := []int{}
	for _, r := range x.Regions {
		out = append(out, r.Line)
	}
	return out
}

// Depth 0 keeps only the nodes named, 1 the nodes a step away, along a link either way and between
// an item and its document, 2 those two steps away; the nodes stay in their order.
func TestAroundDepths(t *testing.T) {
	for _, c := range []struct {
		ids     []string
		depth   int
		nodes   []string
		links   []string
		regions []int
	}{
		{[]string{"A-2"}, 0, []string{"A-2"}, []string{}, []int{2}},
		{[]string{"A-2"}, 1, []string{"A-1", "A-2", "A-3"}, []string{"A-1>A-2", "A-3>A-2", "A-3>A-9"}, []int{1, 2}},
		{[]string{"A-2"}, 2, []string{"A-1", "A-2", "A-3", "I-1"}, []string{"A-1>A-2", "A-3>A-2", "A-3>A-9", "I-1>A-3"}, []int{1, 2}},
		{[]string{"A-2"}, 3, []string{"A-1", "A-2", "A-3", "D-1", "I-1"}, []string{"A-1>A-2", "A-3>A-2", "A-3>A-9", "I-1>A-3"}, []int{1, 2}},
		{[]string{"A-2"}, 4, []string{"A-1", "A-2", "A-3", "D-1", "I-1", "I-2"}, []string{"A-1>A-2", "A-3>A-2", "A-3>A-9", "I-1>A-3"}, []int{1, 2, 3}},
		{[]string{"D-1"}, 1, []string{"D-1", "I-1", "I-2"}, []string{}, []int{3}},
		{[]string{"I-2"}, 1, []string{"D-1", "I-2"}, []string{}, []int{3}},
		{[]string{"A-3", "A-1"}, 0, []string{"A-1", "A-3"}, []string{"A-3>A-9"}, []int{1}},
	} {
		part, missing := Around(chain(), c.ids, c.depth)
		if len(missing) != 0 {
			t.Fatalf("%v: missing %v", c.ids, missing)
		}
		if got := nodeIDs(part); !reflect.DeepEqual(got, c.nodes) {
			t.Errorf("%v at %d: nodes %v, want %v", c.ids, c.depth, got, c.nodes)
		}
		if got := linkKeys(part); !reflect.DeepEqual(got, c.links) {
			t.Errorf("%v at %d: links %v, want %v", c.ids, c.depth, got, c.links)
		}
		if got := regionLines(part); !reflect.DeepEqual(got, c.regions) {
			t.Errorf("%v at %d: regions %v, want %v", c.ids, c.depth, got, c.regions)
		}
	}
}

// A broken link is no step, so what it names is not reached, and a node that links to it keeps it.
func TestAroundBrokenLinksAreNoStep(t *testing.T) {
	part, missing := Around(chain(), []string{"A-3"}, 1)
	if len(missing) != 0 || !reflect.DeepEqual(nodeIDs(part), []string{"A-2", "A-3", "I-1"}) {
		t.Errorf("%v %v", missing, nodeIDs(part))
	}
	if got := linkKeys(part); !reflect.DeepEqual(got, []string{"A-3>A-2", "A-3>A-9", "I-1>A-3"}) {
		t.Errorf("links %v", got)
	}
	if part, missing := Around(chain(), []string{"A-9"}, 1); part != nil || !reflect.DeepEqual(missing, []string{"A-9"}) {
		t.Errorf("a target that names no node was found: %+v %v", part, missing)
	}
}

// The select holds the ids given, each once, in the natural order, and the depth; the ids that
// name no node are given back in that order, and nothing is cut.
func TestAroundSelectAndMissing(t *testing.T) {
	part, missing := Around(chain(), []string{"A-3", "A-1", "A-3"}, 2)
	if missing != nil || !reflect.DeepEqual(part.Select, &diag.GraphSelect{IDs: []string{"A-1", "A-3"}, Depth: 2}) {
		t.Errorf("%+v %v", part.Select, missing)
	}
	part, missing = Around(chain(), []string{"Z-9", "A-1", "A-10", "A-2", "A-10"}, 1)
	if part != nil || !reflect.DeepEqual(missing, []string{"A-10", "Z-9"}) {
		t.Errorf("%+v %v", part, missing)
	}
}
