package history

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

// newStatus reports each new node whose status its lifecycle does not allow for new ones: one
// of those under new, or else the first. A node that had another type at the base is new here.
// A file of another tool is left alone, since its adapter cannot say how a new one starts.
// bondstone: REQ-HIS-007
func newStatus(model *config.Model, m matching) []diag.Diagnostic {
	nodes := slices.Clone(m.added)
	for _, p := range m.pairs {
		if p.head.Type != p.base.Type {
			nodes = append(nodes, p.head)
		}
	}
	var out []diag.Diagnostic
	for _, n := range nodes {
		lc := n.Type.Traits.Lifecycle
		if n.Type.Adapted() || lc == nil || !n.StatusKnown {
			continue
		}
		allowed := lc.New
		if len(allowed) == 0 {
			allowed = []string{n.Type.FirstStatus()}
		}
		if slices.Contains(allowed, n.Status) {
			continue
		}
		out = append(out, report(diag.HistoryNewStatus, n, statusPlace(n),
			fmt.Sprintf("%s is new and %s, and a new %s may only be %s", name(n), n.Status, typeName(model, n.Type), orList(allowed)),
			fmt.Sprintf("Give %s one of the statuses %s; it reaches %s through the steps of its lifecycle in a later change.",
				name(n), orList(allowed), n.Status)))
	}
	return out
}

// steps reports each node whose status moved from the one at the base in a way that no chain of
// steps of its lifecycle allows.
// bondstone: REQ-HIS-008
func steps(m matching) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, p := range m.pairs {
		n, was := p.head, p.base
		lc := n.Type.Traits.Lifecycle
		if n.Type != was.Type || n.Type.Adapted() || lc == nil || !n.StatusKnown || !was.StatusKnown ||
			n.Status == was.Status || reachable(lc, was.Status, n.Status) {
			continue
		}
		next := was.Status + " is final"
		if to := lc.Steps[was.Status]; len(to) > 0 {
			next = fmt.Sprintf("from %s it may move to %s", was.Status, orList(to))
		}
		out = append(out, report(diag.HistoryStep, n, statusPlace(n),
			fmt.Sprintf("%s was %s at the base and is %s now, which no steps of its lifecycle lead to; %s", name(n), was.Status, n.Status, next),
			fmt.Sprintf("Restore the status %s of %s, or move it only along the steps of its lifecycle.", was.Status, name(n))))
	}
	return out
}

// reachable tells whether a chain of one or more steps leads from a status to another. A
// lifecycle without steps lets every status follow every other.
// bondstone: REQ-HIS-008
func reachable(lc *config.Lifecycle, from, to string) bool {
	if len(lc.Steps) == 0 {
		return true
	}
	seen := map[string]bool{}
	for next := slices.Clone(lc.Steps[from]); len(next) > 0; next = next[1:] {
		s := next[0]
		if s == to {
			return true
		}
		if !seen[s] {
			seen[s] = true
			next = append(next, lc.Steps[s]...)
		}
	}
	return false
}

// deletions warns of each node of the base that is gone although a step of its lifecycle would
// still have retired it.
// bondstone: REQ-HIS-009
func deletions(m matching) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, n := range m.deleted {
		lc := n.Type.Traits.Lifecycle
		if lc == nil || !n.StatusKnown || len(lc.Steps[n.Status]) == 0 {
			continue
		}
		out = append(out, report(diag.HistoryDeleted, n, text.FileOnly(n.Document.Path),
			fmt.Sprintf("%s was %s at the base and is deleted, which skips the step that would retire it", name(n), n.Status),
			fmt.Sprintf("Restore %s and move it to %s instead of deleting it, or leave the warning if it should go without a trace.",
				name(n), strings.Join(lc.Steps[n.Status], " or "))))
	}
	return out
}
