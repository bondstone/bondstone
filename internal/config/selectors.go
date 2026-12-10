package config

import (
	"fmt"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Selector chooses nodes. The names in it are resolved once every component is loaded.
type Selector struct {
	Type, Role, Trait, Status []string
	TypeRefs                  []*NameRef
	Finished, Tagged          *bool
	Fields                    map[string][]string
	All, Any                  []*Selector
	AnyWritten                bool // any was written, so that an empty list holds for no node
	Not, Base                 *Selector
	Written                   string // the selector as flow YAML
}

// Trigger is what sets a diff rule off.
type Trigger struct {
	Code    bool
	Paths   []PathGlob
	Nodes   *Selector
	Changes []string
}

var selectorKeys = []string{"type", "role", "trait", "status", "finished", "tagged", "fields", "all", "any", "not", "base"}
var triggerKeys = []string{"code", "paths", "nodes", "changes"}
var changeKinds = []string{"added", "modified", "deleted"}

// selector reads a selector: no keys but those of a selector, and base only in a diff rule.
// bondstone: REQ-CFG-022
func (l *loader) selector(n *yamlx.Node, subject string, diff bool) *Selector {
	if n == nil || n.Kind == yamlx.Bad {
		return nil
	}
	if n.Kind != yamlx.Mapping {
		l.r.Expected(n, subject, "a selector, which is a map", false)
		return nil
	}
	m, _ := l.r.Map(n, subject, selectorKeys, nil)
	s := &Selector{Written: yamlx.Flow(n)}
	// later holds the names that are checked against the types the selector names, which
	// may come after them.
	var later []func()
	names := func(key string, kind useKind) []string {
		items, _ := l.r.OneOrList(m.Get(key), yamlx.In(key, subject), "a name")
		var out []string
		for _, it := range items {
			if t, ok := l.r.NonEmptyText(it, yamlx.In(key, subject)); ok {
				out = append(out, t)
				it, in := it, yamlx.In(key, subject)
				switch kind {
				case useType:
					s.TypeRefs = append(s.TypeRefs, l.use(useType, it, t, in, nil))
				case useStatus:
					later = append(later, func() { l.use(useStatus, it, t, in, s.TypeRefs) })
				default:
					l.use(kind, it, t, in, nil)
				}
			}
		}
		return out
	}
	for _, k := range m.Keys() {
		v := m.Get(k)
		switch k {
		case "type":
			s.Type = names(k, useType)
		case "role":
			s.Role = names(k, useRole)
		case "trait":
			s.Trait = names(k, useTrait)
		case "status":
			s.Status = names(k, useStatus)
		case "finished", "tagged":
			if b, ok := l.r.Bool(v, yamlx.In(k, subject)); ok {
				if k == "finished" {
					s.Finished = &b
				} else {
					s.Tagged = &b
				}
			}
		case "fields":
			s.Fields = map[string][]string{}
			fm, _ := l.r.Map(v, yamlx.In("fields", subject), nil, nil)
			for _, f := range fm.Keys() {
				key, in := fm.Key(f), yamlx.In("fields", subject)
				later = append(later, func() { l.use(useField, key, f, in, s.TypeRefs) })
				items, _ := l.r.OneOrList(fm.Get(f), yamlx.In(f, "fields of "+subject), "a value")
				for _, it := range items {
					if t, ok := l.r.Text(it, yamlx.In(f, "fields of "+subject)); ok {
						s.Fields[f] = append(s.Fields[f], t)
					}
				}
			}
		case "all", "any":
			s.AnyWritten = s.AnyWritten || k == "any"
			items, _ := l.r.List(v, yamlx.In(k, subject), "selectors")
			for i, it := range items {
				if sel := l.selector(it, fmt.Sprintf("selector %d of %s", i+1, yamlx.In(k, subject)), diff); sel != nil {
					if k == "all" {
						s.All = append(s.All, sel)
					} else {
						s.Any = append(s.Any, sel)
					}
				}
			}
		case "not":
			s.Not = l.selector(v, yamlx.In("not", subject), diff)
		case "base":
			if !diff {
				l.sink.Invalid(m.Key("base").Place, diag.ProblemKeyOfKind,
					"%s is a key of selectors in diff rules only; expected no base in a node rule or a view", yamlx.In("base", subject))
				continue
			}
			if l.baseInBase(m.Key("base"), subject) {
				continue
			}
			l.underBase++
			s.Base = l.selector(v, yamlx.In("base", subject), diff)
			l.underBase--
		}
	}
	for _, f := range later {
		f()
	}
	return s
}

// baseInBase reports a base that stands inside a base, which would ask about a version that no
// check reads, and tells whether it did.
// bondstone: REQ-CFG-040
func (l *loader) baseInBase(key *yamlx.Node, subject string) bool {
	if l.underBase == 0 {
		return false
	}
	l.sink.Invalid(key.Place, diag.ProblemFit, "%s is inside a base; expected base only in a selector that is not itself under base",
		yamlx.In("base", subject))
	return true
}

// triggers reads the on of a diff rule: one trigger or a list, each {code: true},
// {paths: [...]} or {nodes: <selector>}, with an optional changes.
// bondstone: REQ-CFG-022
func (l *loader) triggers(n *yamlx.Node, subject string) []Trigger {
	items := []*yamlx.Node{n}
	if n.Kind == yamlx.Sequence {
		items = n.Items
	}
	var out []Trigger
	for _, it := range items {
		m, _ := l.r.Map(it, "a trigger of "+subject, triggerKeys, nil)
		if m == nil {
			continue
		}
		var asks []string
		for _, k := range m.Keys() {
			if k != "changes" {
				asks = append(asks, k)
			}
		}
		if len(asks) != 1 {
			l.sink.Invalid(it.Place, diag.ProblemRequirement, "a trigger of %s has %s; expected exactly one of code, paths and nodes",
				subject, keysWords(asks))
			continue
		}
		var tr Trigger
		switch asks[0] {
		case "code":
			b, ok := l.r.Bool(m.Get("code"), yamlx.In("code", subject))
			if ok && !b {
				l.r.Expected(m.Get("code"), yamlx.In("code", subject), "true", true)
			}
			tr.Code = b
		case "paths":
			tr.Paths = l.paths(m.Get("paths"), yamlx.In("paths", subject))
		case "nodes":
			tr.Nodes = l.selector(m.Get("nodes"), yamlx.In("nodes", subject), true)
		}
		if v := m.Get("changes"); v != nil {
			kinds, _ := l.r.List(v, yamlx.In("changes", subject), "kinds of change")
			for _, k := range kinds {
				if s, ok := l.oneOf(k, "a kind of change of "+subject, changeKinds); ok {
					tr.Changes = append(tr.Changes, s)
				}
			}
		}
		out = append(out, tr)
	}
	return out
}

func keysWords(keys []string) string {
	switch len(keys) {
	case 0:
		return "none of them"
	case 1:
		return keys[0]
	}
	return listOr(keys)
}
