package history

import (
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
)

// AtHand gives the change that touches exactly the files at hand: these files with their
// kinds, and these nodes as the changed ones. With the real change from a base, it keeps its
// base, the matching of each node with its version there, and, for a tag to trace them, the
// nodes that the real change deleted; without one, the base has no node.
// bondstone: REQ-AGT-006
func AtHand(head *repo.Repo, headGraph *documents.Graph, files []FileChange, nodes []NodeChange, real *Change) *Change {
	c := &Change{HeadRepo: head, HeadGraph: headGraph, Files: files, Nodes: nodes,
		BaseGraph: &documents.Graph{ByID: map[string][]*documents.Node{}, Known: map[string]bool{}, Path: map[string]*documents.Document{}},
		base:      map[*documents.Node]*documents.Node{}, head: map[*documents.Node]*documents.Node{},
		kind: map[*documents.Node]string{}}
	if real != nil {
		c.BaseRepo, c.BaseGraph, c.base, c.head = real.BaseRepo, real.BaseGraph, real.base, real.head
		for n, kind := range real.kind {
			if kind == Deleted {
				c.kind[n] = Deleted
			}
		}
	}
	for _, n := range nodes {
		c.kind[n.Node] = n.Kind
	}
	return c
}
