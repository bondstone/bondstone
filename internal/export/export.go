// Package export turns the graph that a check reads, with the code tags of the repository, into
// plain data in fixed orders, and cuts the part of it that lies around given nodes.
package export

import (
	"slices"
	"sort"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/views"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Whole gives every node of the graph that has an id, with its links, and every code tag of the
// repository, in the orders that the requirements give: nodes by the natural order of their ids,
// then of their files byte by byte, then of their lines; the links of each node by the full names
// of the links and the natural order of their targets; the tags by the order of their files and
// lines. Every path and text comes from readers that drop CRs and byte-order marks, and every path
// is one of the file set, written with /, so that the same bytes are written on every platform. A
// path need not be UTF-8, which every format writes: each byte of it that is not UTF-8 is exported
// as U+FFFD, as JSON writes it, so that the text and the flowchart are UTF-8 too and agree with it.
// bondstone: REQ-GRA-001, REQ-GRA-009
func Whole(r *repo.Repo, m *config.Model, g *documents.Graph) *diag.GraphExport {
	nodes := make([]*documents.Node, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		// A node without an id cannot be named, and a document that cannot be loaded is no node.
		if n.ID != "" {
			nodes = append(nodes, n)
		}
	}
	sort.SliceStable(nodes, func(i, j int) bool { return before(nodes[i], nodes[j]) })
	out := &diag.GraphExport{Nodes: []diag.GraphNode{}, Links: []diag.GraphLink{}, Regions: []diag.GraphRegion{}}
	for _, n := range nodes {
		out.Nodes = append(out.Nodes, node(m, n))
	}
	out.Links = links(g, nodes)
	out.Regions = regions(r, m)
	// Converting to runes gives U+FFFD for each byte that is not UTF-8, as the JSON writer does.
	for i := range out.Nodes {
		out.Nodes[i].File = string([]rune(out.Nodes[i].File))
	}
	for i := range out.Regions {
		out.Regions[i].File = string([]rune(out.Regions[i].File))
	}
	return out
}

// before orders nodes: by the natural order of their ids, then by file byte by byte, then by line.
func before(a, b *documents.Node) bool {
	if a.ID != b.ID {
		return views.Less(a.ID, b.ID)
	}
	if a.Document.Path != b.Document.Path {
		return a.Document.Path < b.Document.Path
	}
	return a.Heading.Line < b.Heading.Line
}

// node gives one node as data.
func node(m *config.Model, n *documents.Node) diag.GraphNode {
	out := diag.GraphNode{ID: n.ID, Type: n.Type.QualifiedName(), Title: n.Title, File: n.Document.Path,
		Roles: rolesOf(m, n.Type), Fields: fieldsOf(n)}
	if n.Status != "" {
		status := n.Status
		out.Status = &status
	}
	if n.Item {
		line := n.Heading.Line
		out.Line = &line
		if id := n.Document.Node.ID; id != "" {
			out.Document = &id
		}
	}
	return out
}

// rolesOf gives the names of the roles that a type holds, in the order of their names.
func rolesOf(m *config.Model, t *config.Type) []string {
	roles := []string{}
	for role, holders := range m.RoleHolders {
		if slices.Contains(holders, t) {
			roles = append(roles, role)
		}
	}
	sort.Strings(roles)
	return roles
}

// fieldsOf gives the owner of a node when it writes one, then each field of its type that it
// writes, in the order that the type declares them, each as its text or, for a list, a list of
// texts.
func fieldsOf(n *documents.Node) diag.Object {
	out := diag.Object{}
	if v := n.Fields["owner"]; v != nil {
		out = append(out, diag.JSONField{Key: "owner", Value: v.Text})
	}
	for _, name := range n.Type.FieldOrder {
		v := n.Fields[name]
		if v == nil {
			continue
		}
		out = append(out, diag.JSONField{Key: name, Value: textOf(v)})
	}
	return out
}

// textOf gives a value as its text, or as the texts of its items when it is a list.
func textOf(v *yamlx.Node) any {
	if v.Kind != yamlx.Sequence {
		return v.Text
	}
	items := []string{}
	for _, item := range v.Items {
		items = append(items, item.Text)
	}
	return items
}

// links gives the links that each node writes, in the order of the nodes.
// bondstone: REQ-GRA-002
func links(g *documents.Graph, nodes []*documents.Node) []diag.GraphLink {
	out := []diag.GraphLink{}
	for _, n := range nodes {
		// A link written once short and once qualified is one link, and a target is taken once.
		byLink := map[string]*config.Link{}
		targets := map[string]map[string]bool{}
		for _, use := range n.Links {
			full := use.Link.QualifiedName()
			byLink[full] = use.Link
			if targets[full] == nil {
				targets[full] = map[string]bool{}
			}
			for _, t := range use.Targets {
				targets[full][t.ID] = true
			}
		}
		names := make([]string, 0, len(byLink))
		for full := range byLink {
			names = append(names, full)
		}
		sort.Strings(names)
		for _, full := range names {
			ids := make([]string, 0, len(targets[full]))
			for id := range targets[full] {
				ids = append(ids, id)
			}
			sort.Slice(ids, func(i, j int) bool { return views.Less(ids[i], ids[j]) })
			for _, to := range ids {
				lk := byLink[full]
				out = append(out, diag.GraphLink{From: n.ID, Link: full, Inverse: lk.Inverse, To: to, Short: lk.Name,
					Broken: len(g.ByID[to]) == 0})
			}
		}
	}
	return out
}

// regions gives each code tag of the files that the profile calls code, as the check reads
// them, in the order of the files and of the lines.
// bondstone: REQ-GRA-003
func regions(r *repo.Repo, m *config.Model) []diag.GraphRegion {
	out := []diag.GraphRegion{}
	for _, path := range code.Files(r, m) {
		b, err := r.Read(path)
		if err != nil {
			continue // not read, as the check does not read it
		}
		for _, t := range code.Parse(b, code.Marks(m, path)).Tags {
			region := diag.GraphRegion{File: path, Line: t.Line, Nodes: []string{}}
			if t.Covers() {
				first, last := t.First, t.Last
				region.Start, region.End = &first, &last
			}
			for _, id := range t.IDs {
				if !slices.Contains(region.Nodes, id.Text) {
					region.Nodes = append(region.Nodes, id.Text)
				}
			}
			out = append(out, region)
		}
	}
	return out
}

// sortedIDs gives ids in the natural order, each once.
func sortedIDs(given []string) []string {
	out := slices.Clone(given)
	sort.Slice(out, func(i, j int) bool { return views.Less(out[i], out[j]) })
	return slices.Compact(out)
}
