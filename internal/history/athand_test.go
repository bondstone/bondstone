package history

import (
	"reflect"
	"testing"

	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
)

// Without a base the change holds exactly the files given, its changed nodes are those given,
// and the base has no node.
func TestAtHandWithoutABase(t *testing.T) {
	doc, other := &documents.Node{ID: "A"}, &documents.Node{ID: "B"}
	files := []FileChange{{Path: "a.md", Kind: Modified}, {Path: "new.py", Kind: Added}}
	nodes := []NodeChange{{Node: doc, Kind: Modified}}
	c := AtHand(&repo.Repo{}, &documents.Graph{}, files, nodes, nil)
	if !reflect.DeepEqual(c.Files, files) || !reflect.DeepEqual(c.Nodes, nodes) {
		t.Errorf("files %v, nodes %v", c.Files, c.Nodes)
	}
	if c.KindOf(doc) != Modified || c.KindOf(other) != "" {
		t.Errorf("kinds %q and %q", c.KindOf(doc), c.KindOf(other))
	}
	if c.BaseRepo != nil || len(c.BaseGraph.ByID) != 0 || len(c.BaseGraph.Nodes) != 0 {
		t.Errorf("a base: %v, %v", c.BaseRepo, c.BaseGraph)
	}
	if c.Base(doc) != nil || c.Base(other) != nil {
		t.Error("a node has a version at the base")
	}
}

// With a real change, the base, the matching and the deleted nodes are those of that change,
// and only the nodes given count as changed besides.
func TestAtHandWithABase(t *testing.T) {
	doc, was, gone := &documents.Node{ID: "A"}, &documents.Node{ID: "A"}, &documents.Node{ID: "C"}
	edited := &documents.Node{ID: "E"}
	baseRepo, baseGraph := &repo.Repo{}, &documents.Graph{}
	real := &Change{BaseRepo: baseRepo, BaseGraph: baseGraph,
		base: map[*documents.Node]*documents.Node{doc: was, gone: gone},
		head: map[*documents.Node]*documents.Node{was: doc},
		kind: map[*documents.Node]string{edited: Modified, gone: Deleted}}
	c := AtHand(&repo.Repo{}, &documents.Graph{}, nil, []NodeChange{{Node: doc, Kind: Modified}}, real)
	if c.BaseRepo != baseRepo || c.BaseGraph != baseGraph || c.Base(doc) != was || c.Head(was) != doc {
		t.Error("the base is not that of the real change")
	}
	if c.KindOf(doc) != Modified || c.KindOf(gone) != Deleted || c.KindOf(edited) != "" {
		t.Errorf("kinds %q, %q and %q", c.KindOf(doc), c.KindOf(gone), c.KindOf(edited))
	}
}
