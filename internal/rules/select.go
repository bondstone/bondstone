package rules

import (
	"slices"
	"strconv"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// evaluator holds what a rule reads besides the node: the model, the ids that code is tagged
// for, and the inverse of every link. A diff rule reads the change too, and, through a second
// evaluator, the base commit.
type evaluator struct {
	r      *repo.Repo
	m      *config.Model
	g      *documents.Graph
	tagged map[string]bool // of the working tree
	inv    inverse

	change            *history.Change        // nil but for diff rules
	baseTagged        func() map[string]bool // the ids tagged at the base, read when first asked
	ofBase            bool                   // this evaluator reads the base commit
	before            *evaluator             // the evaluator of the base, made when first needed
	codeNow, codeThen map[string]bool        // the code files of the working tree and of the base
	// whole says that each modified code file counts as changed throughout, as context judges
	// the files at hand before they are edited.
	whole bool
}

// Match tells whether a selector holds for a node: every key of it, and an empty selector for
// every node.
func Match(m *config.Model, tagged map[string]bool, sel *config.Selector, n *documents.Node) bool {
	return (&evaluator{m: m, tagged: tagged}).match(sel, n)
}

// match tells whether every key of a selector holds for a node.
// bondstone: REQ-RUL-006
func (e *evaluator) match(sel *config.Selector, n *documents.Node) bool {
	if sel == nil {
		return true
	}
	for _, ok := range []bool{
		matchType(sel, n),
		e.matchRole(sel, n),
		matchTrait(sel, n),
		matchStatus(sel, n),
		matchFinished(sel, n),
		e.matchTagged(sel, n),
		matchFields(sel, n),
		e.matchBase(sel, n),
	} {
		if !ok {
			return false
		}
	}
	return e.matchCombined(sel, n)
}

// matchBase holds when the node has a version at the base that can be read, and that version
// matches the selector under base: by what it was there, tagged by the code of the base. Only a
// selector of a diff rule has base.
// bondstone: REQ-RUL-027
func (e *evaluator) matchBase(sel *config.Selector, n *documents.Node) bool {
	if sel.Base == nil {
		return true
	}
	if e.change == nil {
		return false
	}
	was := e.change.Base(n)
	return was != nil && e.atBase().match(sel.Base, was)
}

// matchCombined holds when all, any and not of a selector do, nested to any depth: all holds
// for an empty list, any never does.
// bondstone: REQ-RUL-006
func (e *evaluator) matchCombined(sel *config.Selector, n *documents.Node) bool {
	for _, s := range sel.All {
		if !e.match(s, n) {
			return false
		}
	}
	if sel.AnyWritten && !slices.ContainsFunc(sel.Any, func(s *config.Selector) bool { return e.match(s, n) }) {
		return false
	}
	if sel.Not != nil && e.match(sel.Not, n) {
		return false
	}
	return true
}

// matchType holds when the node's type is one that the names of type resolved to.
// bondstone: REQ-RUL-002
func matchType(sel *config.Selector, n *documents.Node) bool {
	if len(sel.TypeRefs) == 0 {
		return true
	}
	return slices.ContainsFunc(sel.TypeRefs, func(r *config.NameRef) bool { return slices.Contains(r.Resolved, n.Type) })
}

// matchRole holds when the node's type has one of the roles.
// bondstone: REQ-RUL-002
func (e *evaluator) matchRole(sel *config.Selector, n *documents.Node) bool {
	if len(sel.Role) == 0 {
		return true
	}
	return slices.ContainsFunc(sel.Role, func(role string) bool { return slices.Contains(e.m.RoleHolders[role], n.Type) })
}

// matchTrait holds when the node's type has one of the traits.
// bondstone: REQ-RUL-002
func matchTrait(sel *config.Selector, n *documents.Node) bool {
	if len(sel.Trait) == 0 {
		return true
	}
	return slices.ContainsFunc(sel.Trait, n.Type.Traits.Has)
}

// matchStatus holds when the node's status is one of the names; a node without a status has none.
// bondstone: REQ-RUL-003
func matchStatus(sel *config.Selector, n *documents.Node) bool {
	if len(sel.Status) == 0 {
		return true
	}
	return n.Status != "" && slices.Contains(sel.Status, n.Status)
}

// matchFinished holds when whether the node's status is under the finished of its type is what
// the selector says; a type without the trait has no finished status.
// bondstone: REQ-RUL-003
func matchFinished(sel *config.Selector, n *documents.Node) bool {
	if sel.Finished == nil {
		return true
	}
	finished := n.Status != "" && slices.Contains(n.Type.Traits.Finished, n.Status)
	return finished == *sel.Finished
}

// matchTagged holds when whether the node is named by a tag that covers code is what the
// selector says.
// bondstone: REQ-RUL-004
func (e *evaluator) matchTagged(sel *config.Selector, n *documents.Node) bool {
	if sel.Tagged == nil {
		return true
	}
	tagged := e.tagged
	if e.ofBase {
		tagged = e.baseTagged()
	}
	return (n.ID != "" && tagged[n.ID]) == *sel.Tagged
}

// matchFields holds when, for each field the selector names, the node sets it and one of its
// values equals one of the selector's, compared as the field's type reads them.
// bondstone: REQ-RUL-005
func matchFields(sel *config.Selector, n *documents.Node) bool {
	for name, want := range sel.Fields {
		have := valuesOf(n, name)
		kind := fieldType(n, name)
		if !slices.ContainsFunc(have, func(h string) bool {
			return slices.ContainsFunc(want, func(w string) bool { return sameValue(kind, h, w) })
		}) {
			return false
		}
	}
	return true
}

// fieldType gives the type of a field of a node's type, text for the built-in ones.
func fieldType(n *documents.Node, name string) string {
	if f := n.Type.Fields[name]; f != nil {
		return f.Type
	}
	return "text"
}

// valuesOf gives the values a node writes under a field, as text: none when it does not set it.
func valuesOf(n *documents.Node, name string) []string {
	switch name {
	case "id":
		return nonEmpty(n.ID)
	case "type":
		return []string{n.Type.Name, n.Type.QualifiedName()}
	case "title":
		return nonEmpty(n.Title)
	case "status":
		return nonEmpty(n.Status)
	case "owner":
		return nonEmpty(n.Owner)
	}
	v := n.Fields[name]
	if v == nil {
		return nil
	}
	switch v.Kind {
	case yamlx.Scalar:
		return []string{v.Text}
	case yamlx.Sequence:
		var out []string
		for _, it := range v.Items {
			if it.Kind == yamlx.Scalar {
				out = append(out, it.Text)
			}
		}
		return out
	}
	return nil
}

func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

// sameValue compares two values as a field's type reads them: a boolean by its truth, an
// integer by its value, and a date, a version and text by their text.
func sameValue(kind, a, b string) bool {
	switch kind {
	case "boolean":
		return strings.EqualFold(a, b)
	case "integer":
		x, errX := strconv.Atoi(a)
		y, errY := strconv.Atoi(b)
		if errX == nil && errY == nil {
			return x == y
		}
	}
	return a == b
}
