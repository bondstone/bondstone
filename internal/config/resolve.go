package config

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

// NameRef is a name that refers to a declaration: short, or qualified as component/name.
type NameRef struct {
	Text     string
	Place    text.Place
	Resolved []*Type
	done     bool // resolved without a doubt
}

// target gives the one type a reference resolved to, or nil.
func (r *NameRef) target() *Type {
	if r == nil || !r.done || len(r.Resolved) != 1 {
		return nil
	}
	return r.Resolved[0]
}

func (r *NameRef) resolve(t *Type) {
	r.Resolved, r.done = []*Type{t}, true
}

// buildIndex lists, for each kind of declaration and each short name, the components in use
// that declare it.
func (l *loader) buildIndex() {
	idx := map[string]map[string][]string{"type": {}, "link": {}, "rule": {}, "view": {}}
	add := func(kind, short, comp string) { idx[kind][short] = append(idx[kind][short], comp) }
	for _, c := range l.components() {
		for name := range c.Types {
			add("type", name, c.Name)
		}
		for name := range c.Links {
			add("link", name, c.Name)
		}
		for name := range c.Rules {
			add("rule", name, c.Name)
		}
		for name := range c.Views {
			add("view", name, c.Name)
		}
	}
	for _, p := range l.m.Presets {
		for name := range p.Rules {
			add("rule", name, p.Name)
		}
	}
	for name := range l.m.Profile.Rules {
		add("rule", name, "profile")
	}
	for name := range l.m.Profile.Views {
		add("view", name, "profile")
	}
	for _, byName := range idx {
		for _, comps := range byName {
			sort.Strings(comps)
		}
	}
	l.m.Index = idx
}

// components lists the components in use: packs, then bridges, then adapters, each by name.
func (l *loader) components() []*Component {
	var out []*Component
	for _, name := range sortedKeys(l.m.Packs) {
		out = append(out, l.m.Packs[name])
	}
	for _, name := range sortedKeys(l.m.Bridges) {
		out = append(out, l.m.Bridges[name])
	}
	for _, name := range sortedKeys(l.m.Adapters) {
		out = append(out, l.m.Adapters[name])
	}
	return out
}

// uncertain tells whether a pack's types might hold a name without the engine knowing.
func uncertain(c *Component) bool { return c == nil || c.Unreadable || c.typesBroken }

// resolveType resolves a type name for its owner: a pack names only its own types, a bridge
// only types of the packs it requires, and the profile any type of a pack in use. A short
// name that more than one of those packs declares is ambiguous; a qualified name needs its
// component in use and declaring it.
// bondstone: REQ-CFG-021
func (l *loader) resolveType(ref *NameRef, owner *Component) {
	scope := l.scopeOf(owner)
	if i := strings.IndexByte(ref.Text, '/'); i >= 0 {
		l.resolveQualified(ref, ref.Text[:i], ref.Text[i+1:], owner, scope)
		return
	}
	var found []*Type
	doubt := false
	for _, name := range scope {
		c := l.m.declarer(name)
		if uncertain(c) {
			// bondstone: REQ-CFG-004
			doubt = true
			continue
		}
		if t := c.Types[ref.Text]; t != nil {
			found = append(found, t)
		}
	}
	switch {
	case len(found) == 1:
		ref.resolve(found[0])
	case len(found) > 1:
		var names []string
		for _, t := range found {
			names = append(names, t.QualifiedName())
		}
		who := "pack"
		for _, t := range found {
			if t.Pack.Kind == AdapterKind {
				who = "pack or adapter"
			}
		}
		l.sink.Invalid(ref.Place, diag.ProblemAmbiguous, "the type name %q is ambiguous, since more than one %s in use declares it; expected one of %s",
			ref.Text, who, strings.Join(names, ", "))
	case doubt:
	default:
		l.notInScope(ref, ref.Text, owner, scope)
	}
}

// resolveQualified resolves component/name.
// bondstone: REQ-CFG-021
func (l *loader) resolveQualified(ref *NameRef, comp, short string, owner *Component, scope []string) {
	c := l.m.declarer(comp)
	inUse := c != nil
	switch {
	case !inUse && owner != nil && owner.Kind == BridgeKind && contains(scope, comp):
		// The bridge requires a pack that is not in use: reported at its requires.
	case !inUse:
		l.sink.Invalid(ref.Place, diag.ProblemNotInUse, "%q names the component %s, which is not in use; expected a pack that the profile names",
			ref.Text, comp)
	case uncertain(c):
		// bondstone: REQ-CFG-004
	case c.Types[short] == nil:
		l.sink.Invalid(ref.Place, diag.ProblemUnknownName, "%q names no type of the pack %s; expected one of %s",
			ref.Text, comp, listOr(c.TypeOrder))
	case !contains(scope, comp):
		l.outOfScope(ref, c, owner, scope)
	default:
		ref.resolve(c.Types[short])
	}
}

// notInScope reports a short type name that the owner's scope does not declare: as a type the
// owner may not name, or as no type at all.
// bondstone: REQ-CFG-019
func (l *loader) notInScope(ref *NameRef, short string, owner *Component, scope []string) {
	if owner != nil && owner.Kind == AdapterKind {
		l.adapterNamesOwnTypes(ref, ref.Text, owner)
		return
	}
	if owner != nil {
		for _, name := range l.m.declarerNames() {
			if c := l.m.declarer(name); !uncertain(c) && !contains(scope, name) && c.Types[short] != nil {
				l.outOfScope(ref, c, owner, scope)
				return
			}
		}
	}
	for _, name := range l.m.declarerNames() {
		if uncertain(l.m.declarer(name)) {
			// bondstone: REQ-CFG-004
			return
		}
	}
	l.sink.Invalid(ref.Place, diag.ProblemUnknownName, "%q names no type of %s; expected %s",
		ref.Text, scopeWords(owner), oneOf(l.typesIn(scope), "a type"))
}

// outOfScope reports a type of a pack that the owner may not name.
// bondstone: REQ-CFG-019
func (l *loader) outOfScope(ref *NameRef, c *Component, owner *Component, scope []string) {
	if owner.Kind == AdapterKind {
		l.adapterNamesOwnTypes(ref, ref.Text, owner)
		return
	}
	why := "which " + owner.describe() + " may not name"
	if owner.Kind == BridgeKind {
		why = "which " + owner.describe() + " does not require"
	}
	l.sink.Invalid(ref.Place, diag.ProblemScope, "%q is a type of the pack %s, %s; expected a type of %s: %s",
		ref.Text, c.Name, why, scopeWords(owner), listOr(l.typesIn(scope)))
}

// scopeOf gives the components, packs and adapters, whose types an owner may name: a pack or
// an adapter its own, a bridge those of the packs it requires, and a preset and the profile
// those of every pack and adapter in use.
func (l *loader) scopeOf(owner *Component) []string {
	switch {
	case owner == nil || owner.Kind == PresetKind:
		return l.m.declarerNames()
	case owner.Kind == PackKind || owner.Kind == AdapterKind:
		return []string{owner.Name}
	}
	var out []string
	for _, r := range owner.Requires.Packs {
		out = append(out, r.Name)
	}
	sort.Strings(out)
	return out
}

// adapterNamesOwnTypes reports a type name in an adapter, such as one of its views, that names
// no type of the adapter: an adapter names only its own types.
// bondstone: REQ-CFG-021, REQ-CFG-029
func (l *loader) adapterNamesOwnTypes(ref *NameRef, name string, owner *Component) {
	if uncertain(owner) {
		return
	}
	l.sink.Invalid(ref.Place, diag.ProblemScope,
		"%q names no type of %s; an adapter names only its own types, which are %s", name, owner.describe(), listOr(owner.TypeOrder))
}

func scopeWords(owner *Component) string {
	switch {
	case owner == nil:
		return "the packs in use"
	case owner.Kind == PackKind || owner.Kind == AdapterKind:
		return owner.describe() + " itself"
	}
	return "the packs that " + owner.describe() + " requires"
}

// typesIn lists the types of some packs, qualified when more than one pack is listed.
func (l *loader) typesIn(packs []string) []string {
	var out []string
	for _, name := range packs {
		c := l.m.declarer(name)
		if uncertain(c) {
			continue
		}
		for _, t := range c.TypeOrder {
			if len(packs) > 1 {
				t = name + "/" + t
			}
			out = append(out, t)
		}
	}
	return out
}

// rolesUncertain tells whether a role could be given where the engine cannot see it.
func (l *loader) rolesUncertain() bool {
	if l.m.Profile == nil || !l.m.Profile.readable || l.m.Profile.rolesBroken {
		return true
	}
	for _, c := range l.components() {
		if c.Unreadable || c.rolesBroken {
			return true
		}
	}
	return false
}

// resolveRoles adds up the role assignments of every bridge, of every adapter and of the
// profile. A bridge gives roles only to types of the packs it requires, and an adapter only to
// its own.
// bondstone: REQ-CFG-020
func (l *loader) resolveRoles() {
	l.m.RoleHolders = map[string][]*Type{}
	l.roleGiven = map[string]bool{}
	assign := func(owner *Component, as []RoleAssignment) {
		for _, a := range as {
			l.roleGiven[a.Role] = true
			for _, ref := range a.Types {
				l.resolveType(ref, owner)
				if t := ref.target(); t != nil && !containsType(l.m.RoleHolders[a.Role], t) {
					l.m.RoleHolders[a.Role] = append(l.m.RoleHolders[a.Role], t)
				}
			}
		}
	}
	for _, name := range sortedKeys(l.m.Bridges) {
		assign(l.m.Bridges[name], l.m.Bridges[name].Roles)
	}
	l.adapterRoles(assign)
	assign(nil, l.m.Profile.Roles)
}

// adapterRoles adds the role assignments of every adapter in use to those of bridges and the
// profile, so that a bridge's required role is satisfied by an adapter's type and a rule that
// selects by the role selects a tool's files.
// bondstone: REQ-CFG-020, REQ-RUL-002
func (l *loader) adapterRoles(assign func(*Component, []RoleAssignment)) {
	for _, name := range sortedKeys(l.m.Adapters) {
		assign(l.m.Adapters[name], l.m.Adapters[name].Roles)
	}
}

// resolveLinks resolves the ends of every link: a type that the link's component may name,
// or a role that some type has.
// bondstone: REQ-CFG-019
func (l *loader) resolveLinks() {
	for _, c := range l.components() {
		for _, name := range c.LinkOrder {
			lk := c.Links[name]
			for _, e := range append(append([]*Endpoint(nil), lk.From...), lk.To...) {
				if e.Type != nil {
					l.resolveType(e.Type, c)
					continue
				}
				// A role that the bridge requires is reported once, at its requires.
				if !l.rolesUncertain() && !l.roleGiven[e.Role] && !requiresRole(c, e.Role) {
					l.sink.Invalid(e.Place, diag.ProblemRole,
						"no type has the role %s, which the link %s of %s names; expected a bridge or the profile to give it to a type under roles",
						e.Role, lk.Name, c.describe())
				}
			}
		}
	}
}

// typesAt lists the types at the ends of a link.
func (l *loader) typesAt(ends []*Endpoint) []*Type {
	var out []*Type
	for _, e := range ends {
		if e.Type != nil {
			out = append(out, e.Type.Resolved...)
		} else {
			out = append(out, l.m.RoleHolders[e.Role]...)
		}
	}
	return out
}

// clashes reports a link from a type that has the name of one of its fields, and an inverse
// of a link to a type that has the name of one of its fields or of a link from it. Two
// components may declare the same link.
// bondstone: REQ-CFG-015
func (l *loader) clashes() {
	from, to := map[*Type][]*Link{}, map[*Type][]*Link{}
	for _, c := range l.components() {
		for _, name := range c.LinkOrder {
			lk := c.Links[name]
			for _, t := range l.typesAt(lk.From) {
				from[t] = append(from[t], lk)
			}
			for _, t := range l.typesAt(lk.To) {
				to[t] = append(to[t], lk)
			}
		}
	}
	seen := map[string]bool{}
	report := func(p text.Place, format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		if key := fmt.Sprint(p, msg); !seen[key] {
			seen[key] = true
			l.sink.Invalid(p, diag.ProblemClash, "%s", msg)
		}
	}
	for _, c := range l.components() {
		for _, tn := range c.TypeOrder {
			t := c.Types[tn]
			names := map[string]bool{}
			for _, lk := range from[t] {
				names[lk.Name] = true
				if t.Fields[lk.Name] != nil {
					report(lk.Place, "the link %s of %s goes from the type %s, which has a field %s; expected names of the fields, links and inverses of a type that differ",
						lk.Name, lk.Owner.describe(), t.QualifiedName(), lk.Name)
				}
			}
			for _, lk := range to[t] {
				switch {
				case lk.Inverse == "":
				case t.Fields[lk.Inverse] != nil:
					report(lk.InversePlace, "the inverse %s of the link %s of %s comes to the type %s, which has a field %s; expected names of the fields, links and inverses of a type that differ",
						lk.Inverse, lk.Name, lk.Owner.describe(), t.QualifiedName(), lk.Inverse)
				case names[lk.Inverse]:
					report(lk.InversePlace, "the inverse %s of the link %s of %s comes to the type %s, which has a link %s; expected names of the fields, links and inverses of a type that differ",
						lk.Inverse, lk.Name, lk.Owner.describe(), t.QualifiedName(), lk.Inverse)
				}
			}
		}
	}
}

func containsType(list []*Type, t *Type) bool {
	for _, x := range list {
		if x == t {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// requiresRole tells whether a component requires a role.
func requiresRole(c *Component, role string) bool {
	for _, r := range c.Requires.Roles {
		if r.Role == role {
			return true
		}
	}
	return false
}
