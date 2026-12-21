package config

import "strings"

// The lookups that readers of documents need. They only resolve names against what Load
// already read; the checks that use them say what is wrong.

// QualifiedName gives component/link.
func (lk *Link) QualifiedName() string { return lk.Owner.Name + "/" + lk.Name }

// declarer finds the component in use that declares types under a name: a pack, or else an
// adapter. It gives nil when none is in use.
func (m *Model) declarer(name string) *Component {
	if c := m.Packs[name]; c != nil {
		return c
	}
	return m.Adapters[name]
}

// declarerNames lists the names of the packs in use, then of the adapters in use, each by name.
func (m *Model) declarerNames() []string {
	out := sortedKeys(m.Packs)
	for _, name := range sortedKeys(m.Adapters) {
		if m.Packs[name] == nil {
			out = append(out, name)
		}
	}
	return out
}

// DocumentType finds a type by short or qualified name. t is set when the name names exactly
// one type and that is a document type; all lists every type the name names.
func (m *Model) DocumentType(name string) (t *Type, all []*Type) {
	if comp, short, ok := strings.Cut(name, "/"); ok {
		if c := m.declarer(comp); c != nil && c.Types[short] != nil {
			all = []*Type{c.Types[short]}
		}
	} else {
		for _, comp := range m.Index["type"][name] {
			all = append(all, m.declarer(comp).Types[name])
		}
	}
	if len(all) == 1 && all[0].Kind == DocumentType {
		t = all[0]
	}
	return t, all
}

// Types lists the types of the packs in use, then of the adapters in use, each by component
// and then as declared.
func (m *Model) Types() []*Type {
	var out []*Type
	for _, name := range sortedKeys(m.Packs) {
		c := m.Packs[name]
		for _, tn := range c.TypeOrder {
			out = append(out, c.Types[tn])
		}
	}
	for _, name := range sortedKeys(m.Adapters) {
		c := m.Adapters[name]
		for _, tn := range c.TypeOrder {
			out = append(out, c.Types[tn])
		}
	}
	return out
}

// ItemTypesOf lists the item types of a document type, as declared.
func (m *Model) ItemTypesOf(t *Type) []*Type {
	var out []*Type
	for _, tn := range t.Pack.TypeOrder {
		if it := t.Pack.Types[tn]; it.Kind == ItemType && it.ItemOf.target() == t {
			out = append(out, it)
		}
	}
	return out
}

// LinksFrom lists the links whose from holds the type, directly or through a role it has.
func (m *Model) LinksFrom(t *Type) []*Link { return m.linksFrom[t] }

// LinksTo lists the links whose to holds the type, directly or through a role it has.
func (m *Model) LinksTo(t *Type) []*Link { return m.linksTo[t] }

// Allows tells whether a type, or a role it has, is among the ends of a link.
func (m *Model) Allows(ends []*Endpoint, t *Type) bool {
	for _, e := range ends {
		if e.Type == nil {
			if containsType(m.RoleHolders[e.Role], t) {
				return true
			}
		} else if containsType(e.Type.Resolved, t) {
			return true
		}
	}
	return false
}

// indexLinks lists, for each type, the links from it and to it, by component and then as
// declared.
func (l *loader) indexLinks() {
	m := l.m
	m.linksFrom, m.linksTo = map[*Type][]*Link{}, map[*Type][]*Link{}
	types := m.Types()
	for _, c := range l.components() {
		for _, name := range c.LinkOrder {
			lk := c.Links[name]
			for _, t := range types {
				if m.Allows(lk.From, t) {
					m.linksFrom[t] = append(m.linksFrom[t], lk)
				}
				if m.Allows(lk.To, t) {
					m.linksTo[t] = append(m.linksTo[t], lk)
				}
			}
		}
	}
}
