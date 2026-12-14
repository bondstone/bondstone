package known

import (
	"fmt"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
)

// Version is a commit as read: its files, its nodes and its list of known violations.
type Version struct {
	Repo  *repo.Repo
	Graph *documents.Graph
	Known []config.KnownEntry
}

// ReadVersion gives a commit with its list of known violations. What of the list cannot be read
// holds no entry.
func ReadVersion(r *repo.Repo, g *documents.Graph) *Version {
	entries, _ := config.ReadKnown(r)
	return &Version{Repo: r, Graph: g, Known: entries}
}

// Added reports each entry of the list that the list at the base does not hold, unless the
// change newly adopts its rule on a node or a file that the base has. base is the commit that
// the check compares with, and adoption the adoption commit when the base is older than it, or
// nil. lib is the installed library, or nil, and source that of a component under test, or nil.
// bondstone: REQ-ADO-012, REQ-ADO-015
func Added(m *config.Model, base, adoption *Version, lib, source *library.Library) []diag.Diagnostic {
	return added(m, base, adoption, func() *config.Model { return baseModel(m, base.Repo, lib, source) })
}

// added is Added with the configuration of the base given by load, which it calls only when an
// added entry is left.
// bondstone: REQ-ADO-012
func added(m *config.Model, base, adoption *Version, load func() *config.Model) []diag.Diagnostic {
	held := map[Key]bool{}
	for _, e := range base.Known {
		held[EntryKey(e)] = true
	}
	heldAtAdoption(held, adoption)
	var out []diag.Diagnostic
	var then *config.Model
	loaded := false
	for _, e := range m.Known {
		if held[EntryKey(e)] {
			continue
		}
		if atBase(base, e) {
			if !loaded {
				then, loaded = load(), true
			}
			if adopts(m, then, base.Graph, e) {
				continue
			}
		}
		out = append(out, grown(e))
	}
	return out
}

// heldAtAdoption counts the entries of the list at the adoption commit as held at the base.
// bondstone: REQ-ADO-003
func heldAtAdoption(held map[Key]bool, adoption *Version) {
	if adoption == nil {
		return
	}
	for _, e := range adoption.Known {
		held[EntryKey(e)] = true
	}
}

// atBase tells whether the node of an entry, or else its file, is at the base.
// bondstone: REQ-ADO-012
func atBase(base *Version, e config.KnownEntry) bool {
	if e.Node != "" {
		return len(base.Graph.ByID[e.Node]) > 0
	}
	_, ok := base.Repo.Lookup(e.File)
	return ok
}

// grown reports an entry that the list did not hold at the base, on its node or on no node.
// bondstone: REQ-ADO-012
func grown(e config.KnownEntry) diag.Diagnostic {
	entry := written(e)
	d := diag.Diagnostic{
		Rule: diag.KnownAdded, Severity: diag.Error, Place: e.Place, Detail: &entry,
		Message: fmt.Sprintf("the list of known violations holds %s, which it did not hold at the base", entry),
		Hint: "Fix the violation that the entry records and run bondstone baseline --prune. If the list must grow, " +
			"ask the user whether the commit may carry the trailer \"Known-Violations-Reset: <reason>\".",
	}
	if e.Node != "" {
		d.Node = &e.Node
	}
	return d
}
