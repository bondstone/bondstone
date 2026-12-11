package editing

import (
	"cmp"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
)

// SupersedeArgs is what supersede is given.
type SupersedeArgs struct {
	ID  string  // the document to replace
	New NewArgs // of its successor, whose type is that of the document
}

// Supersede replaces a document by a successor: it creates the successor as New does, which
// names the document under the link of its type's trait, gives the document the status of a
// replaced one, and moves the links that say what holds today.
// bondstone: REQ-EDT-014
func Supersede(r *repo.Repo, m *config.Model, g *documents.Graph, a SupersedeArgs) (*Plan, *Refusal) {
	old, link, status, no := replaceable(m, g, a.ID)
	if no != nil {
		return nil, no
	}
	name := linkName(m, old.Type, link)
	for _, arg := range a.New.Set {
		if key, _, _ := strings.Cut(arg, "="); key == link.Name || key == link.QualifiedName() {
			return nil, refuse("Leave out --set "+key+".", "%s names the replaced document, and bondstone supersede writes it", key)
		}
	}
	args := a.New
	args.Type = old.Type.QualifiedName()
	args.Set = append(slices.Clone(args.Set), name+"="+old.ID)
	args.replaces = true
	plan, no := New(r, m, g, args)
	if no != nil {
		return nil, no
	}
	successor := plan.Part.Document
	eds := newEditors(r)
	step := &diag.StatusStep{Node: old.ID, File: old.Document.Path, From: old.Status, To: status}
	if no := writeStatus(eds, old, status); no != nil {
		return nil, no
	}
	moved, kept, no := moveLinks(eds, g, old, successor.ID)
	if no != nil {
		return nil, no
	}
	plan.Edited = eds.files()
	plan.Hint = ""
	plan.Part = diag.EditPart{Document: successor, Superseded: step, Moved: moved, Kept: kept,
		Line: diag.SupersedeLine(step, successor, moved, kept)}
	return plan, nil
}

// replaceable gives the document with an id that may be replaced, with the link that its
// successor names it under and the status that it gets.
// bondstone: REQ-EDT-014
func replaceable(m *config.Model, g *documents.Graph, id string) (*documents.Node, *config.Link, string, *Refusal) {
	n, no := nodeNamed(g, id)
	if no != nil {
		return nil, nil, "", no
	}
	switch {
	case n.Item:
		return nil, nil, "", refuse("Change the item in place, or remove it with bondstone status.", "%s is an item; only documents are replaced", id)
	case n.Type.Adapted():
		return nil, nil, "", refuse("Replace it with that tool.", "%s is a file of %s, which bondstone does not write", id, toolOf(n.Type))
	}
	typ := typeName(m, n.Type)
	s := n.Type.Traits.Supersedable
	if s == nil || s.Link == nil {
		return nil, nil, "", refuse("Edit "+id+" in place, or change its status with bondstone status.", "%s is not supersedable", typ)
	}
	link := replacementLink(n.Type)
	if successor := successorOf(g, n, link); successor != "" {
		return nil, nil, "", refuse("Replace "+successor+" instead.", "%s is replaced by %s already", id, successor)
	}
	lc := n.Type.Traits.Lifecycle
	if lc != nil && (!n.StatusKnown || n.Status == s.Status || !lc.Allows(n.Status, s.Status)) {
		from := n.Status
		if from == "" {
			from = "without a status"
		}
		next := lc.Steps[n.Status]
		if len(next) == 0 {
			return nil, nil, "", refuse("Scaffold another with bondstone new "+typ+".",
				"%s is %s, and its lifecycle allows no step from there to %s", id, from, s.Status)
		}
		return nil, nil, "", refuse("Move it with bondstone status "+id+" "+next[0]+", or scaffold another with bondstone new "+typ+".",
			"%s is %s, and its lifecycle allows no step from there to %s; the steps from there are %s", id, from, s.Status, and(next))
	}
	if no := immutable(n); no != nil {
		return nil, nil, "", no
	}
	return n, link, s.Status, nil
}

// replacementLink gives the link under which a successor names the document it replaces, as the
// trait supersedable of a type names it; nil for a type without one.
func replacementLink(t *config.Type) *config.Link {
	s := t.Traits.Supersedable
	if s == nil || s.Link == nil {
		return nil
	}
	return t.Pack.Links[strings.TrimPrefix(s.Link.Text, t.Pack.Name+"/")]
}

// successorOf gives the id of a document that names another under the link of a replacement, or
// "".
// bondstone: REQ-EDT-014
func successorOf(g *documents.Graph, old *documents.Node, link *config.Link) string {
	var found []string
	for _, n := range g.Nodes {
		if n == old || n.Type != old.Type {
			continue
		}
		for _, use := range n.Links {
			if use.Link == link && slices.ContainsFunc(use.Targets, func(t documents.Target) bool { return t.ID == old.ID }) {
				found = append(found, n.ID)
			}
		}
	}
	slices.Sort(found)
	if len(found) == 0 {
		return ""
	}
	return found[0]
}

// moveLinks replaces the id of a replaced document by that of its successor in every link that
// names it, in place, except where the link is history: in a node that is finished, in a
// document that is immutable and its items, and in the files of other tools. It gives the links
// it moved and those it kept, each in the order of the nodes' ids. The links of the replaced
// document itself stay.
// bondstone: REQ-EDT-015, REQ-EDT-019, REQ-EDT-021
func moveLinks(eds *editors, g *documents.Graph, old *documents.Node, successor string) (moved, kept []diag.LinkEntry, no *Refusal) {
	nodes := slices.Clone(g.Nodes)
	slices.SortStableFunc(nodes, func(a, b *documents.Node) int { return cmp.Compare(a.ID, b.ID) })
	for _, n := range nodes {
		if n == old {
			continue
		}
		for _, use := range n.Links {
			i := slices.IndexFunc(use.Targets, func(t documents.Target) bool { return t.ID == old.ID })
			if i < 0 {
				continue
			}
			entry := diag.LinkEntry{Node: n.ID, File: n.Document.Path, Link: use.Name}
			if entry.Reason = history(n); entry.Reason != "" {
				kept = append(kept, entry)
				continue
			}
			ed, no := eds.of(entry.File)
			if no != nil {
				return nil, nil, no
			}
			at := use.Targets[i].Place
			if no := replaceValue(ed, scalarAt(ed.Source, at, old.ID), successor, true, "the link "+use.Name+" of "+n.ID); no != nil {
				return nil, nil, no
			}
			eds.changed(entry.File, n.ID)
			moved = append(moved, entry)
		}
	}
	return moved, kept, nil
}

// history says why a link of a node is history, which keeps naming what it named: "finished",
// "immutable" or "other tool", the first that holds; "" for a link that says what holds today.
// bondstone: REQ-EDT-015
func history(n *documents.Node) string {
	doc := n.Document.Node
	switch im := doc.Type.Traits.Immutable; {
	case n.StatusKnown && slices.Contains(n.Type.Traits.Finished, n.Status):
		return "finished"
	case im != nil && doc.StatusKnown && slices.Contains(im.Statuses, doc.Status):
		return "immutable"
	case n.Type.Adapted():
		return "other tool"
	}
	return ""
}
