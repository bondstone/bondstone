// Package history compares the graph of a repository with the graph of its base commit, and
// checks how it got from one to the other.
package history

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// pair is a node and its version at the base, or at the adoption commit.
type pair struct {
	head, base *documents.Node
	unreadable string     // why the base version cannot be read, or ""
	from       *repo.Repo // the adoption commit that base comes from, or nil for the base
}

// matching says which node of the base each node of the head is.
type matching struct {
	pairs   []pair
	added   []*documents.Node // of the head only
	deleted []*documents.Node // of the base only
	// skipped holds the documents of the head whose version at the base cannot be read.
	skipped map[*documents.Document]bool
}

// Version is a commit as the checks of history read it: its files, its nodes, and what reading it
// found, which is never reported itself.
type Version struct {
	Repo  *repo.Repo
	Graph *documents.Graph
	Diags []diag.Diagnostic
}

// Check gives what the checks of history find: head is the graph of the working tree, base the
// graph of the base commit, both read with the model m, and baseDiags what reading the base
// found, which is never reported itself. adoption is the adoption commit when the base is older
// than it, or nil.
func Check(m *config.Model, head, base *documents.Graph, baseDiags []diag.Diagnostic, headRepo, baseRepo *repo.Repo, adoption *Version) []diag.Diagnostic {
	matched := match(head, base)
	readDiags := baseDiags
	if adoption != nil {
		pairAdopted(&matched, adoption)
		readDiags = append(slices.Clone(baseDiags), adoption.Diags...)
	}
	// What cannot be read at the base is taken out first, so that no other check compares it.
	out := unreadable(m, &matched, base, readDiags)
	out = append(out, newStatus(m, matched)...)
	out = append(out, steps(matched)...)
	out = append(out, deletions(matched)...)
	out = append(out, immutable(m, matched, headRepo, baseRepo)...)
	return out
}

// pairAdopted pairs each node that the base does not have, and that the adoption commit has by
// its id, with its version there, so that it is not new and the checks compare it with that
// version. Nodes of the adoption commit that are gone are no deletion.
// bondstone: REQ-ADO-003
func pairAdopted(m *matching, adoption *Version) {
	taken := map[*documents.Node]bool{}
	var added []*documents.Node
	for _, n := range m.added {
		at := slices.IndexFunc(adoption.Graph.ByID[n.ID], func(a *documents.Node) bool { return a.Item == n.Item && !taken[a] })
		if n.ID == "" || at < 0 {
			added = append(added, n)
			continue
		}
		was := adoption.Graph.ByID[n.ID][at]
		taken[was] = true
		m.pairs = append(m.pairs, pair{head: n, base: was, from: adoption.Repo})
	}
	m.added = added
}

// match says which node of the base each node of the head is. Nodes with the same id are the
// same node, documents with documents and items with items; several with one id are paired in
// the order of their paths. Of the documents then left on both sides, those at the same path
// are the same document. Git's rename detection is never used.
// bondstone: REQ-HIS-006
func match(head, base *documents.Graph) matching {
	type key struct {
		id   string
		item bool
	}
	// The nodes of a graph are in the order of the paths of their documents.
	byID := map[key][]*documents.Node{}
	for _, n := range base.Nodes {
		if n.ID != "" {
			byID[key{n.ID, n.Item}] = append(byID[key{n.ID, n.Item}], n)
		}
	}
	was := map[*documents.Node]*documents.Node{} // the base version of each head node that has one
	taken := map[*documents.Node]bool{}          // the base nodes that are matched
	pairUp := func(h, b *documents.Node) { was[h], taken[b] = b, true }
	for _, n := range head.Nodes {
		k := key{n.ID, n.Item}
		if same := byID[k]; n.ID != "" && len(same) > 0 {
			pairUp(n, same[0])
			byID[k] = same[1:]
		}
	}
	for _, d := range head.Documents {
		if at := base.Path[d.Path]; was[d.Node] == nil && at != nil && !taken[at.Node] {
			pairUp(d.Node, at.Node)
		}
	}
	m := matching{skipped: map[*documents.Document]bool{}}
	for _, n := range head.Nodes {
		if b := was[n]; b != nil {
			m.pairs = append(m.pairs, pair{head: n, base: b})
		} else {
			m.added = append(m.added, n)
		}
	}
	for _, n := range base.Nodes {
		if !taken[n] {
			m.deleted = append(m.deleted, n)
		}
	}
	return m
}

// unreadable takes out of a matching what the current configuration cannot read at the base,
// and lists it: a document whose file at the base was not loaded, and a node whose status there
// is none of its type's. Such a node is neither new nor deleted, and neither its steps nor its
// immutability is checked, nor, for a document, those of its items. It is listed only when
// there was something to check: its lifecycle has steps or its type is immutable.
// bondstone: REQ-HIS-012
func unreadable(model *config.Model, m *matching, base *documents.Graph, baseDiags []diag.Diagnostic) []diag.Diagnostic {
	// Why a file of the base was not loaded: the first problem that reading it found.
	why := map[string]string{}
	for _, d := range baseDiags {
		if _, ok := why[d.Place.File]; !ok && strings.HasPrefix(d.Rule, "document.") {
			why[d.Place.File] = d.Message
		}
	}
	var bad []*documents.Node
	reasons := map[*documents.Node]string{}
	note := func(n *documents.Node, reason string) {
		bad, reasons[n] = append(bad, n), reason
		if !n.Item {
			m.skipped[n.Document] = true
		}
	}
	for _, n := range m.added {
		if reason, ok := why[n.Document.Path]; ok && !n.Item && base.Path[n.Document.Path] == nil {
			note(n, reason)
		}
	}
	for i, p := range m.pairs {
		if p.base.Type.Traits.Lifecycle != nil && !p.base.StatusKnown {
			m.pairs[i].unreadable = statusReason(model, p.base)
			note(p.head, m.pairs[i].unreadable)
		}
	}

	skippedAtBase := map[*documents.Document]bool{}
	var pairs []pair
	for _, p := range m.pairs {
		if !p.head.Item && m.skipped[p.head.Document] {
			skippedAtBase[p.base.Document] = true
		}
		if p.unreadable == "" && !m.skipped[p.head.Document] {
			pairs = append(pairs, p)
		}
	}
	m.pairs = pairs
	m.added = slices.DeleteFunc(m.added, func(n *documents.Node) bool { return reasons[n] != "" || m.skipped[n.Document] })
	m.deleted = slices.DeleteFunc(m.deleted, func(n *documents.Node) bool { return skippedAtBase[n.Document] })

	var out []diag.Diagnostic
	for _, n := range bad {
		lc := n.Type.Traits.Lifecycle
		if n.Item && m.skipped[n.Document] || (lc == nil || len(lc.Steps) == 0) && n.Type.Traits.Immutable == nil {
			continue
		}
		out = append(out, report(diag.HistoryUnreadableBase, n, text.FileOnly(n.Document.Path),
			fmt.Sprintf("%s is not compared with its base: %s", name(n), reasons[n]),
			fmt.Sprintf("Nothing to do when the change renamed a status or a type of %s on purpose; the steps and immutability of %s are checked again from the next change on.",
				typeName(model, n.Type), name(n))))
	}
	return out
}

// statusReason says why the status of a node of the base cannot be read, with the value as the
// base writes it.
func statusReason(model *config.Model, n *documents.Node) string {
	written := ""
	if n.Item {
		// The status of an item is placed at its value when it writes one, else at its heading.
		if at := n.StatusPlace; at != n.Heading {
			line := []rune(n.Document.Source.Line(at.Line))
			written = strings.Trim(strings.TrimSpace(string(line[min(at.Column-1, len(line)):])), `"'`)
		}
	} else {
		for _, p := range n.Document.Front.Pairs {
			if p.Key.Text == "status" && p.Value.Kind == yamlx.Scalar {
				written = p.Value.Text
			} else if p.Key.Text == "status" && p.Value.Kind != yamlx.Null {
				written = yamlx.Flow(p.Value)
			}
		}
	}
	if written == "" {
		return fmt.Sprintf("it has no status of %s at the base", typeName(model, n.Type))
	}
	return fmt.Sprintf("the status %s at the base is no status of %s", written, typeName(model, n.Type))
}
