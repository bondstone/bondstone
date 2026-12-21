package rules

import (
	"slices"

	"github.com/bondstone/bondstone/internal/config"
)

// tri is a truth value that is not always known: a selector is judged against a type by what
// the type has, and what only a node can say stays possible.
type tri int

const (
	no tri = iota
	possible
	yes
)

func and(a, b tri) tri { return min(a, b) }

func or(a, b tri) tri { return max(a, b) }

func not(a tri) tri {
	switch a {
	case yes:
		return no
	case no:
		return yes
	}
	return possible
}

// Concerns tells whether a rule can apply to the nodes of a type, judged by the keys that a type
// settles, type, role, trait and status, every other key counting as possibly true, through
// all, any and not. A diff rule concerns a type when the selector of a nodes trigger or of one
// of its requirements does, or the link of a linked requirement leads to the type, and an
// existence rule when its requirement names the type.
// bondstone: REQ-RUL-021
func Concerns(m *config.Model, rule *config.Rule, t *config.Type) bool {
	switch rule.Kind {
	case "node":
		return rule.Select == nil || judge(m, rule.Select, t) != no
	case "diff":
		return slices.ContainsFunc(rule.On, func(tr config.Trigger) bool {
			return tr.Nodes != nil && judge(m, tr.Nodes, t) != no
		}) || slices.ContainsFunc(rule.Require, func(r config.Requirement) bool {
			return asksAbout(m, &r, t)
		})
	}
	return slices.ContainsFunc(rule.Require, func(r config.Requirement) bool {
		return r.Type != nil && slices.Contains(r.Type.Resolved, t)
	})
}

// asksAbout tells whether a requirement of a diff rule asks about nodes of a type: through its
// selector, through those of an any, or, of a linked requirement, because its link leads to the
// type, an inverse back to where its link comes from.
// bondstone: REQ-RUL-021
func asksAbout(m *config.Model, r *config.Requirement, t *config.Type) bool {
	if r.Select != nil && judge(m, r.Select, t) != no {
		return true
	}
	if r.Asks == "linked" && r.Link != nil {
		if slices.ContainsFunc(r.Link.Links, func(l *config.Link) bool { return m.Allows(l.To, t) }) ||
			slices.ContainsFunc(r.Link.Inverses, func(l *config.Link) bool { return m.Allows(l.From, t) }) {
			return true
		}
	}
	return slices.ContainsFunc(r.Any, func(sub config.Requirement) bool { return asksAbout(m, &sub, t) })
}

// judge gives the value of a selector for a type: every key of it has to hold.
func judge(m *config.Model, sel *config.Selector, t *config.Type) tri {
	v := yes
	if len(sel.TypeRefs) > 0 {
		v = and(v, holds(slices.ContainsFunc(sel.TypeRefs, func(r *config.NameRef) bool { return slices.Contains(r.Resolved, t) })))
	}
	if len(sel.Role) > 0 {
		v = and(v, holds(slices.ContainsFunc(sel.Role, func(role string) bool { return slices.Contains(m.RoleHolders[role], t) })))
	}
	if len(sel.Trait) > 0 {
		v = and(v, holds(slices.ContainsFunc(sel.Trait, t.Traits.Has)))
	}
	if len(sel.Status) > 0 {
		v = and(v, possibleIf(slices.ContainsFunc(sel.Status, func(s string) bool { return slices.Contains(t.Statuses, s) })))
	}
	if sel.Finished != nil || sel.Tagged != nil || len(sel.Fields) > 0 || sel.Base != nil {
		v = and(v, possible) // only a node, or its base, can say
	}
	for _, s := range sel.All {
		v = and(v, judge(m, s, t))
	}
	if sel.AnyWritten {
		a := no
		for _, s := range sel.Any {
			a = or(a, judge(m, s, t))
		}
		v = and(v, a)
	}
	if sel.Not != nil {
		v = and(v, not(judge(m, sel.Not, t)))
	}
	return v
}

func holds(b bool) tri {
	if b {
		return yes
	}
	return no
}

func possibleIf(b bool) tri {
	if b {
		return possible
	}
	return no
}
