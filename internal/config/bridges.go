package config

import (
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// requires reads what a bridge requires: packs and bridges as references, and roles.
func (l *loader) requires(c *Component, n *yamlx.Node) {
	where := yamlx.In("requires", c.describe())
	m, _ := l.r.Map(n, where, []string{"packs", "bridges", "roles"}, nil)
	if m == nil {
		return
	}
	if v := m.Get("packs"); v != nil {
		c.Requires.Packs = l.refs(v, yamlx.In("packs", where), "pack")
	}
	if v := m.Get("bridges"); v != nil {
		c.Requires.Bridges = l.refs(v, yamlx.In("bridges", where), "bridge")
	}
	if v := m.Get("roles"); v != nil {
		items, _ := l.r.List(v, yamlx.In("roles", where), "roles")
		for _, it := range items {
			if role, ok := l.name(it, "role"); ok {
				c.Requires.Roles = append(c.Requires.Roles, RoleRef{Role: role, Place: it.Place})
			}
		}
	}
}

// checkRequires checks that a bridge is used together with the packs and bridges it requires,
// in versions their ranges accept, and only where some type has each role it requires.
// bondstone: REQ-CFG-020
func (l *loader) checkRequires(c *Component) {
	for _, list := range [][]usedRef{used(c.Requires.Packs, l.m.Packs, "pack"), used(c.Requires.Bridges, l.m.Bridges, "bridge")} {
		for _, u := range list {
			switch {
			case u.comp == nil:
				l.sink.Invalid(u.ref.Place, diag.ProblemNotInUse,
					"%s requires %s@%s, but the profile does not use the %s %s; expected %s among the profile's %ss",
					c.describe(), u.ref.Name, u.ref.Range.Text, u.kind, u.ref.Name, u.ref.Name, u.kind)
			case u.comp.HasVersion && !u.ref.Range.Accepts(u.comp.Version):
				l.sink.Invalid(u.ref.Place, diag.ProblemVersionNotAccepted,
					"%s requires %s@%s, but the %s %s is at version %s, which %s does not accept",
					c.describe(), u.ref.Name, u.ref.Range.Text, u.kind, u.ref.Name, u.comp.Version, u.ref.Range.Text)
			}
		}
	}
	if l.rolesUncertain() {
		return
	}
	for _, r := range c.Requires.Roles {
		if !l.roleGiven[r.Role] {
			l.sink.Invalid(r.Place, diag.ProblemRole,
				"no type has the role %s, which %s requires; expected a bridge or the profile to give it to a type under roles",
				r.Role, c.describe())
		}
	}
}

type usedRef struct {
	ref  semver.Ref
	comp *Component
	kind string
}

// used pairs references with the components in use that they name.
func used(refs []semver.Ref, in map[string]*Component, kind string) []usedRef {
	var out []usedRef
	for _, r := range refs {
		out = append(out, usedRef{ref: r, comp: in[r.Name], kind: kind})
	}
	return out
}
