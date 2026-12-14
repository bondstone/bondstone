// Package known holds the list of known violations: which violations its entries match, which
// entries match nothing or were added since the base, and the bytes of a recorded or pruned
// list. It writes nothing.
package known

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
)

// Key is what identifies an entry of the list, and the violations that match it: the rule, the
// node or else the file, and the detail or that there is none. It holds no line or column.
type Key string

// EntryKey gives the key of an entry.
// bondstone: REQ-ADO-006
func EntryKey(e config.KnownEntry) Key {
	return key(e.Rule, e.Node, e.File, e.Detail)
}

// DiagnosticKey gives the key of a violation: it lies on its node, or, lying on no node, in its
// file.
// bondstone: REQ-ADO-006
func DiagnosticKey(d diag.Diagnostic) Key {
	node, file := targetOf(d)
	return key(d.Rule, node, file, d.Detail)
}

// targetOf gives the node that a violation lies on, or else its file.
// bondstone: REQ-ADO-006
func targetOf(d diag.Diagnostic) (node, file string) {
	if d.Node != nil && *d.Node != "" {
		return *d.Node, ""
	}
	return "", d.Place.File
}

func key(rule, node, file string, detail *string) Key {
	k := diag.Identity(rule, node, file)
	if detail == nil {
		return Key(k + "-")
	}
	return Key(k + "=" + *detail)
}

// written writes an entry as its detail names it: <rule> on <node> or <rule> in <file>, then
// its detail when it has one.
func written(e config.KnownEntry) string {
	out := e.Rule + " in " + e.File
	if e.Node != "" {
		out = e.Rule + " on " + e.Node
	}
	if e.Detail != nil {
		out += ": " + *e.Detail
	}
	return out
}
