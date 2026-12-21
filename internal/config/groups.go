package config

import (
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
)

// groups warns once, at the profile's packs, when the packs in use form more than one group.
// A bridge joins the packs it requires, the packs of the types it gives a role to, and the
// packs of the types that have a role it requires or names in a link. Nothing is said while
// a component in use cannot be read.
// bondstone: REQ-CFG-027
func (l *loader) groups() {
	for _, c := range append(l.components(), l.m.Presets...) {
		if c.Unreadable {
			return
		}
	}
	parent := map[string]string{}
	for name := range l.m.Packs {
		parent[name] = name
	}
	// An adapter joins the packs of the bridges that need its roles, but is no group of its own.
	for name := range l.m.Adapters {
		if _, ok := parent[name]; !ok {
			parent[name] = name
		}
	}
	var find func(string) string
	find = func(x string) string {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	union := func(a, b string) {
		ra, rb := find(a), find(b)
		if ra == rb {
			return
		}
		if ra < rb {
			parent[rb] = ra
		} else {
			parent[ra] = rb
		}
	}
	for _, name := range sortedKeys(l.m.Bridges) {
		b := l.m.Bridges[name]
		var joined []string
		for _, r := range b.Requires.Packs {
			if _, ok := l.m.Packs[r.Name]; ok {
				joined = append(joined, r.Name)
			}
		}
		for _, a := range b.Roles {
			for _, ref := range a.Types {
				for _, t := range ref.Resolved {
					joined = append(joined, t.Pack.Name)
				}
			}
		}
		roles := map[string]bool{}
		for _, r := range b.Requires.Roles {
			roles[r.Role] = true
		}
		for _, lk := range b.Links {
			for _, e := range append(append([]*Endpoint(nil), lk.From...), lk.To...) {
				if e.Type == nil {
					roles[e.Role] = true
				}
			}
		}
		for role := range roles {
			for _, t := range l.m.RoleHolders[role] {
				joined = append(joined, t.Pack.Name)
			}
		}
		for i := 1; i < len(joined); i++ {
			union(joined[0], joined[i])
		}
	}
	byRoot := map[string][]string{}
	for name := range l.m.Packs {
		r := find(name)
		byRoot[r] = append(byRoot[r], name)
	}
	if len(byRoot) < 2 {
		return
	}
	var groups [][]string
	for _, g := range byRoot {
		sort.Strings(g)
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i][0] < groups[j][0] })
	var words []string
	for _, g := range groups {
		words = append(words, "["+strings.Join(g, ", ")+"]")
	}
	place := l.m.Profile.PacksPlace
	if place.File == "" {
		place = l.m.Profile.ExtendsPlace
	}
	l.sink.Add(diag.Diagnostic{
		Rule:     diag.ConfigUnconnected,
		Severity: diag.Warn,
		Place:    place,
		Message:  "the packs form groups that no bridge connects: " + strings.Join(words, ", "),
		Hint:     diag.HintFor(diag.ProblemUnconnected),
	})
}
