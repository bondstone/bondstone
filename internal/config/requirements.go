package config

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Requirement is what a rule asks: one key, its value and the settings of that key.
type Requirement struct {
	Asks     string
	Settings map[string]*yamlx.Node
	Any      []Requirement
}

// requirementKeys gives, for each kind of rule, the keys a requirement may ask and the
// settings of each.
// bondstone: REQ-CFG-022
var requirementKeys = map[string]map[string][]string{
	"node": {
		"link":     {"all", "where", "min", "max"},
		"field":    {},
		"section":  {},
		"text":     {"section"},
		"items":    {"where", "min", "max"},
		"document": {},
		"tagged":   {},
		"file":     {"key", "field", "value"},
		"any":      {},
	},
	"exists": {
		"document": {"type"},
	},
	"diff": {
		"changed": {"min", "max"},
		"traced":  {"min"},
		"exists":  {"min", "max"},
		"linked":  {},
		"any":     {},
	},
}

var ruleKinds = []string{"node", "exists", "diff"}

// asksOrder lists the keys of a kind in the order the format gives them.
var asksOrder = map[string][]string{
	"node":   {"link", "field", "section", "text", "items", "document", "tagged", "file", "any"},
	"exists": {"document"},
	"diff":   {"changed", "traced", "exists", "linked", "any"},
}

// requirements reads require: one requirement or a list of them.
func (l *loader) requirements(n *yamlx.Node, subject, kind string) []Requirement {
	items := []*yamlx.Node{n}
	if n.Kind == yamlx.Sequence {
		items = n.Items
	}
	var out []Requirement
	for i, it := range items {
		s := subject
		if n.Kind == yamlx.Sequence {
			s = fmt.Sprintf("requirement %d of %s", i+1, subject)
		}
		if r, ok := l.requirement(it, s, kind); ok {
			out = append(out, r)
		}
	}
	return out
}

// requirement reads one requirement: a map with exactly one key that says what it asks, from
// those of its rule's kind, and no settings but that key's.
// bondstone: REQ-CFG-022
func (l *loader) requirement(n *yamlx.Node, subject, kind string) (Requirement, bool) {
	m, _ := l.r.Map(n, subject, nil, nil)
	if m == nil {
		return Requirement{}, false
	}
	table := requirementKeys[kind]
	keys := m.Keys()
	var asks []string
	for _, k := range keys {
		if _, ok := table[k]; ok {
			asks = append(asks, k)
		}
	}
	primary := ""
	for _, a := range asks {
		fits := true
		for _, k := range keys {
			if k != a && !contains(table[a], k) {
				fits = false
			}
		}
		if fits {
			primary = a
			break
		}
	}
	if primary == "" {
		l.requirementMisfit(m, subject, kind, keys, asks)
		return Requirement{}, false
	}
	r := Requirement{Asks: primary, Settings: map[string]*yamlx.Node{}}
	for _, k := range keys {
		r.Settings[k] = m.Get(k)
	}
	l.requirementValues(m, &r, subject, kind)
	return r, true
}

// requirementMisfit says why a requirement does not fit: it asks nothing of its kind, asks
// two things, or has a setting that its key does not have.
// bondstone: REQ-CFG-022
func (l *loader) requirementMisfit(m *yamlx.Map, subject, kind string, keys, asks []string) {
	table := requirementKeys[kind]
	if len(keys) == 0 {
		l.sink.Invalid(m.Node.Place, diag.ProblemRequirement, "%s is empty; expected one key that says what it asks: %s",
			subject, listOr(asksOrder[kind]))
		return
	}
	if len(asks) == 0 {
		k := keys[0]
		for _, other := range ruleKinds {
			if _, ok := requirementKeys[other][k]; ok && other != kind {
				l.sink.Invalid(m.Key(k).Place, diag.ProblemRequirement, "%s asks %s, which belongs to %s rules; expected what a %s rule asks: %s",
					subject, k, other, kind, listOr(asksOrder[kind]))
				return
			}
		}
		l.sink.Invalid(m.Key(k).Place, diag.ProblemRequirement, "%s asks %q, which no rule asks; expected what a %s rule asks: %s",
			subject, k, kind, listOr(asksOrder[kind]))
		return
	}
	primary := asks[0]
	for _, k := range keys {
		if k == primary || contains(table[primary], k) {
			continue
		}
		isSetting := false
		for _, settings := range table {
			if contains(settings, k) {
				isSetting = true
			}
		}
		_, isAsks := table[k]
		switch {
		case !isSetting && isAsks:
			l.sink.Invalid(m.Key(k).Place, diag.ProblemRequirement, "%s asks two things, %s and %s; expected one key that says what it asks",
				subject, primary, k)
		default:
			l.sink.Invalid(m.Key(k).Place, diag.ProblemRequirement, "%s is no setting of %s in %s; expected %s",
				k, primary, subject, settingsWords(table[primary]))
		}
		return
	}
}

func settingsWords(settings []string) string {
	if len(settings) == 0 {
		return "no settings"
	}
	return "only the settings " + strings.Join(settings, ", ")
}

// requirementValues reads the value of what a requirement asks and of its settings.
// bondstone: REQ-CFG-022
func (l *loader) requirementValues(m *yamlx.Map, r *Requirement, subject, kind string) {
	v := m.Get(r.Asks)
	in := func(k string) string { return yamlx.In(k, subject) }
	count := func(k string) {
		if n := m.Get(k); n != nil {
			if i, ok := l.r.Int(n, in(k)); ok && i < 0 {
				l.r.Expected(n, in(k), "a decimal integer of 0 or more", true)
			}
		}
	}
	diff := kind == "diff"
	switch {
	case r.Asks == "any":
		items, _ := l.r.List(v, in("any"), "requirements")
		for i, it := range items {
			if sub, ok := l.requirement(it, fmt.Sprintf("requirement %d of %s", i+1, in("any")), kind); ok {
				r.Any = append(r.Any, sub)
			}
		}
	case kind == "node" && r.Asks == "link":
		if s, ok := l.r.NonEmptyText(v, in("link")); ok {
			l.use(useLink, v, s, in("link"), nil)
		}
		if m.Has("all") && (m.Has("where") || m.Has("min") || m.Has("max")) {
			l.sink.Invalid(m.Key("all").Place, diag.ProblemRequirement,
				"%s has all together with where, min or max; expected all, or where with min and max", subject)
		}
		if n := m.Get("all"); n != nil {
			l.selector(n, in("all"), diff)
		}
		if n := m.Get("where"); n != nil {
			l.selector(n, in("where"), diff)
		}
		count("min")
		count("max")
	case kind == "node" && r.Asks == "field":
		if s, ok := l.r.NonEmptyText(v, in("field")); ok {
			l.use(useField, v, s, in("field"), l.ruleTypes)
		}
	case kind == "node" && r.Asks == "section":
		l.r.NonEmptyText(v, in(r.Asks))
	case kind == "node" && r.Asks == "text":
		if s, ok := l.r.Text(v, in("text")); ok {
			l.regex(v, s, in("text"))
		}
		if n := m.Get("section"); n != nil {
			l.r.NonEmptyText(n, in("section"))
		}
	case kind == "node" && r.Asks == "items":
		if s, ok := l.r.NonEmptyText(v, in("items")); ok {
			l.use(useItemType, v, s, in("items"), nil)
		}
		if n := m.Get("where"); n != nil {
			l.selector(n, in("where"), diff)
		}
		count("min")
		count("max")
	case kind == "node" && r.Asks == "document":
		l.selector(v, in("document"), diff)
	case kind == "node" && r.Asks == "tagged":
		l.r.Bool(v, in("tagged"))
	case kind == "node" && r.Asks == "file":
		l.path(v, in("file"))
		if n := m.Get("key"); n != nil {
			items, _ := l.r.List(n, in("key"), "keys")
			for _, it := range items {
				l.r.NonEmptyText(it, in("key"))
			}
		}
		switch {
		case m.Has("field") && m.Has("value"):
			l.sink.Invalid(m.Key("value").Place, diag.ProblemRequirement, "%s has both field and value; expected one of them", subject)
		case !m.Has("field") && !m.Has("value"):
			l.sink.Invalid(m.Key("file").Place, diag.ProblemRequirement, "%s has neither field nor value; expected one of them", subject)
		case m.Has("field"):
			l.r.NonEmptyText(m.Get("field"), in("field"))
		default:
			l.r.Text(m.Get("value"), in("value"))
		}
	case kind == "exists" && r.Asks == "document":
		l.path(v, in("document"))
		if n := m.Get("type"); n != nil {
			if s, ok := l.r.NonEmptyText(n, in("type")); ok {
				l.use(useDocType, n, s, in("type"), nil)
			}
		}
	case kind == "diff" && r.Asks == "linked":
		lm, _ := l.r.Map(v, in("linked"), []string{"select", "link"}, []string{"select", "link"})
		if n := lm.Get("select"); n != nil {
			l.selector(n, yamlx.In("select", in("linked")), true)
		}
		if n := lm.Get("link"); n != nil {
			if s, ok := l.r.NonEmptyText(n, yamlx.In("link", in("linked"))); ok {
				l.use(useLink, n, s, yamlx.In("link", in("linked")), nil)
			}
		}
	case kind == "diff":
		l.selector(v, in(r.Asks), true)
		count("min")
		count("max")
	}
}
