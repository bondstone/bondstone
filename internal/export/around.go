package export

import (
	"slices"

	"github.com/bondstone/bondstone/internal/diag"
)

// Around cuts the part of an export that lies around the nodes that ids name: those nodes and
// every node within depth steps of them, where a step follows a link that is not broken, either
// way, or goes from an item to its document or from a document to its items. It keeps the nodes in
// their order, a link when both its ends are kept and a broken link when its start is, and a
// region when one of its ids names a kept node. Its select is the ids, each once in the natural
// order, and the depth. An id that names no node of the export is returned in missing, in the
// natural order, and the part is then nil.
// bondstone: REQ-GRA-004
func Around(x *diag.GraphExport, ids []string, depth int) (part *diag.GraphExport, missing []string) {
	chosen := sortedIDs(ids)
	have := map[string]bool{}
	for _, n := range x.Nodes {
		have[n.ID] = true
	}
	for _, id := range chosen {
		if !have[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		return nil, missing
	}
	next := steps(x)
	reach := map[string]bool{}
	frontier := chosen
	for _, id := range chosen {
		reach[id] = true
	}
	for step := 0; step < depth && len(frontier) > 0; step++ {
		var after []string
		for _, id := range frontier {
			for _, to := range next[id] {
				if !reach[to] {
					reach[to] = true
					after = append(after, to)
				}
			}
		}
		frontier = after
	}
	part = &diag.GraphExport{Select: &diag.GraphSelect{IDs: chosen, Depth: depth},
		Nodes: []diag.GraphNode{}, Links: []diag.GraphLink{}, Regions: []diag.GraphRegion{}}
	for _, n := range x.Nodes {
		if reach[n.ID] {
			part.Nodes = append(part.Nodes, n)
		}
	}
	for _, l := range x.Links {
		if reach[l.From] && (l.Broken || reach[l.To]) {
			part.Links = append(part.Links, l)
		}
	}
	for _, r := range x.Regions {
		if slices.ContainsFunc(r.Nodes, func(id string) bool { return reach[id] }) {
			part.Regions = append(part.Regions, r)
		}
	}
	return part, nil
}

// steps gives, for each id of a node, the ids that one step reaches: along a link that is not
// broken, either way, and between an item and its document.
func steps(x *diag.GraphExport) map[string][]string {
	next := map[string][]string{}
	join := func(a, b string) {
		next[a] = append(next[a], b)
		next[b] = append(next[b], a)
	}
	for _, l := range x.Links {
		if !l.Broken {
			join(l.From, l.To)
		}
	}
	for _, n := range x.Nodes {
		if n.Document != nil {
			join(n.ID, *n.Document)
		}
	}
	return next
}
