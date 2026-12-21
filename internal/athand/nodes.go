package athand

import (
	"slices"

	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/views"
)

// listing gathers the listed nodes, each once, in the order they are first listed, with every
// reason.
type listing struct {
	nodes []Node
	at    map[*documents.Node]int // the place of each in nodes
}

// add lists a node for a reason. A node without an id cannot be named, and is not listed; a
// reason that the node has already is kept once.
func (l *listing) add(n *documents.Node, r Reason) {
	if n.ID == "" {
		return
	}
	i, ok := l.at[n]
	if !ok {
		i = len(l.nodes)
		l.at[n] = i
		l.nodes = append(l.nodes, Node{Node: n})
	}
	if !slices.ContainsFunc(l.nodes[i].Reasons, func(had Reason) bool { return sameReason(had, r) }) {
		l.nodes[i].Reasons = append(l.nodes[i].Reasons, r)
	}
}

func sameReason(a, b Reason) bool {
	return a.Kind == b.Kind && a.File == b.File && a.Line == b.Line && a.Source == b.Source && a.Link == b.Link &&
		a.Target == b.Target && slices.Equal(a.Items, b.Items)
}

// Nodes gives the nodes that the files at hand concern, each once with every reason it is
// listed: the documents among the files in the order of their paths, the nodes that their tags
// name in the order of the files and lines of the tags, the documents of those items in the
// order of their first item, and the nodes one link away from any of these, in either
// direction, in the natural order of their ids.
// bondstone: REQ-AGT-001
func Nodes(in Input, files []File) []Node {
	l := &listing{at: map[*documents.Node]int{}}
	for _, f := range files {
		if n := documentAt(in, f); n != nil {
			l.add(n, Reason{Kind: ReasonFile})
		}
	}
	for _, f := range files {
		for _, t := range f.Tags {
			for _, id := range t.IDs {
				for _, n := range in.Graph.ByID[id] {
					l.add(n, Reason{Kind: ReasonTagged, File: f.Path, Line: t.Line})
				}
			}
		}
	}
	addDocuments(l)
	addLinked(in.Graph, l)
	for i := range l.nodes {
		n := &l.nodes[i]
		n.Immutable = immutableOf(in, n.Node)
		n.Changed = Changed(in.Change, n.Node)
		// A document that the change deleted holds no next item.
		if !n.Node.Item && (in.Change == nil || in.Change.KindOf(n.Node) != history.Deleted) {
			n.Next = NextIDs(in.Model, n.Node, in.Graph, baseGraph(in))
		}
	}
	return l.nodes
}

// Changed tells whether a node changed since the base, and nil without a base: a node of the
// working tree when the change added or modified it, and a node of the base that the change
// deleted.
// bondstone: REQ-AGT-007
func Changed(change *history.Change, n *documents.Node) *bool {
	if change == nil {
		return nil
	}
	changed := change.KindOf(n) != ""
	return &changed
}

// baseGraph gives the graph of the base, or nil without one.
func baseGraph(in Input) *documents.Graph {
	if in.Change == nil {
		return nil
	}
	return in.Change.BaseGraph
}

// documentAt gives the document that a file at hand is, or nil. A deleted file's document is
// that of the base: the node that it is now when it only moved, and else the one of the base.
func documentAt(in Input, f File) *documents.Node {
	if f.Change == history.Deleted {
		was := in.Change.BaseGraph.Path[f.Path]
		if was == nil {
			return nil
		}
		if now := in.Change.Head(was.Node); now != nil {
			return now
		}
		return was.Node
	}
	if d := in.Graph.Path[f.Path]; d != nil {
		return d.Node
	}
	return nil
}

// addDocuments lists the document of each item listed so far, with those items.
// bondstone: REQ-AGT-001
func addDocuments(l *listing) {
	var holders []*documents.Node
	items := map[*documents.Node][]string{}
	for _, n := range l.nodes {
		if !n.Node.Item {
			continue
		}
		d := n.Node.Document.Node
		if items[d] == nil {
			holders = append(holders, d)
		}
		items[d] = append(items[d], n.Node.ID)
	}
	for _, d := range holders {
		l.add(d, Reason{Kind: ReasonDocument, Items: items[d]})
	}
}

// addLinked lists each node one link away, in either direction, from a node listed so far: a
// link from or to such a node is a reason of the node at its other end. A node listed only for
// a link gives none. A deleted document, which the graph does not hold, keeps the links it
// wrote at the base, and is named by the links that still name its id.
// bondstone: REQ-AGT-001
func addLinked(g *documents.Graph, l *listing) {
	first := make(map[*documents.Node]bool, len(l.nodes))
	sources := g.Nodes
	gone := map[string][]*documents.Node{} // the listed nodes that the graph does not hold
	for _, n := range l.nodes {
		first[n.Node] = true
		if !slices.Contains(g.ByID[n.Node.ID], n.Node) {
			gone[n.Node.ID] = append(gone[n.Node.ID], n.Node)
			sources = append(slices.Clip(sources), n.Node)
		}
	}
	away := &listing{at: map[*documents.Node]int{}}
	reach := func(n *documents.Node, r Reason) {
		if first[n] {
			l.add(n, r)
		} else {
			away.add(n, r)
		}
	}
	for _, source := range sources {
		for _, use := range source.Links {
			for _, t := range use.Targets {
				reason := Reason{Kind: ReasonLink, Source: source.ID, Link: use.Name, Target: t.ID}
				for _, target := range append(slices.Clip(g.ByID[t.ID]), gone[t.ID]...) {
					if first[source] {
						reach(target, reason)
					}
					if first[target] && source.ID != "" {
						reach(source, reason)
					}
				}
			}
		}
	}
	slices.SortStableFunc(away.nodes, func(a, b Node) int {
		switch {
		case views.Less(a.Node.ID, b.Node.ID):
			return -1
		case views.Less(b.Node.ID, a.Node.ID):
			return 1
		}
		return 0
	})
	for _, n := range away.nodes {
		l.at[n.Node] = len(l.nodes)
		l.nodes = append(l.nodes, n)
	}
}
