package config

import (
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Traits are the mechanical behaviour a type takes from the engine.
type Traits struct {
	Lifecycle     *Lifecycle
	DerivedStatus []Derived
	Finished      []string
	Owned         bool
	Immutable     *Immutable
	Supersedable  *Supersedable
	CodeTraceable *CodeTraceable
	Indexed       bool
}

// Immutable says which fields may still change in which statuses.
type Immutable struct {
	Statuses []string
	Fields   []string
}

// Supersedable names the link to the document a node replaces, and the status of a replaced
// one.
type Supersedable struct {
	Link   *NameRef
	Status string
}

// CodeTraceable says in which statuses a node needs a code tag.
type CodeTraceable struct {
	NeedsCode []string
	Retired   []string
	Severity  string
}

// Has tells whether a type has a trait, by the trait's name.
func (t Traits) Has(name string) bool {
	switch name {
	case "lifecycle":
		return t.Lifecycle != nil
	case "derived-status":
		return len(t.DerivedStatus) > 0
	case "finished":
		return t.Finished != nil
	case "owned":
		return t.Owned
	case "immutable":
		return t.Immutable != nil
	case "supersedable":
		return t.Supersedable != nil
	case "code-traceable":
		return t.CodeTraceable != nil
	case "indexed":
		return t.Indexed
	}
	return false
}

// traitNames is the fixed table of traits that this engine knows.
var traitNames = []string{"lifecycle", "derived-status", "finished", "owned", "immutable", "supersedable", "code-traceable", "indexed"}

var severities = []string{"error", "warn", "info", "ignore"}

// readTraits reads the traits of a type, statuses first, since the other traits name them.
// bondstone: REQ-CFG-018
func (l *loader) readTraits(t *Type, n *yamlx.Node) {
	where := yamlx.In("traits", t.describe())
	m, _ := l.r.Map(n, where, nil, nil)
	if m == nil {
		t.hasStatuses, t.statusesKnown = true, false
		return
	}
	var keys []string
	for _, k := range m.Keys() {
		switch {
		case !contains(traitNames, k):
			l.sink.Invalid(m.Key(k).Place, diag.ProblemUnknownKey, "unknown trait %q of %s; expected one of %s",
				k, t.describe(), listOr(traitNames))
		case t.Kind == ItemType && !contains(itemTraits, k):
			l.sink.Invalid(m.Key(k).Place, diag.ProblemItemTrait, "an item type has no trait %q, and %s is an item type; expected one of %s",
				k, t.Name, listOr(itemTraits))
		default:
			keys = append(keys, k)
		}
	}
	has := func(k string) bool { return contains(keys, k) }
	if has("lifecycle") {
		l.lifecycle(t, m.Get("lifecycle"))
	}
	if has("derived-status") {
		l.derivedStatus(t, m.Key("derived-status"), m.Get("derived-status"))
	}
	if has("owned") {
		t.Traits.Owned = l.trueOnly(m.Get("owned"), yamlx.In("owned", where))
	}
	if has("indexed") {
		t.Traits.Indexed = l.trueOnly(m.Get("indexed"), yamlx.In("indexed", where))
	}
	if has("finished") {
		if !t.hasStatuses {
			l.sink.Invalid(m.Key("finished").Place, diag.ProblemFinished,
				"%s needs statuses, and %s has neither a lifecycle nor a derived status", yamlx.In("finished", where), t.describe())
		} else {
			t.Traits.Finished = l.statusesOf(t, m.Get("finished"), yamlx.In("finished", where))
		}
	}
	if has("immutable") {
		l.immutable(t, m.Get("immutable"))
	}
	if has("supersedable") {
		l.supersedable(t, m.Get("supersedable"))
	}
	if has("code-traceable") {
		l.codeTraceable(t, m.Get("code-traceable"))
	}
}

// trueOnly reads a trait whose only value is true.
// bondstone: REQ-CFG-018
func (l *loader) trueOnly(n *yamlx.Node, subject string) bool {
	b, ok := l.r.Bool(n, subject)
	if ok && !b {
		l.r.Expected(n, subject, "true", true)
	}
	return ok && b
}

// immutable reads statuses of the type and fields that the type has.
// bondstone: REQ-CFG-018
func (l *loader) immutable(t *Type, n *yamlx.Node) {
	where := "immutable of " + t.describe()
	m, _ := l.r.Map(n, where, []string{"statuses", "fields"}, nil)
	if m == nil {
		return
	}
	im := &Immutable{}
	if v := m.Get("statuses"); v != nil {
		im.Statuses = l.statusesOf(t, v, yamlx.In("statuses", where))
	}
	if v := m.Get("fields"); v != nil {
		items, _ := l.r.List(v, yamlx.In("fields", where), "fields")
		has := fieldsOf(t)
		for _, it := range items {
			s, ok := l.r.NonEmptyText(it, "a field of "+where)
			if !ok {
				continue
			}
			if !contains(has, s) {
				l.sink.Invalid(it.Place, diag.ProblemUnknownName, "%s names %q, which is no field of %s; expected one of %s",
					yamlx.In("fields", where), s, t.describe(), listOr(has))
				continue
			}
			im.Fields = append(im.Fields, s)
		}
	}
	t.Traits.Immutable = im
}

// supersedable reads the link to the replaced document and the status of a replaced one.
// The link is checked once the links of the pack are read.
// bondstone: REQ-CFG-018
func (l *loader) supersedable(t *Type, n *yamlx.Node) {
	where := "supersedable of " + t.describe()
	m, _ := l.r.Map(n, where, []string{"link", "status"}, []string{"link", "status"})
	if m == nil {
		return
	}
	s := &Supersedable{}
	if v := m.Get("link"); v != nil {
		if txt, ok := l.r.NonEmptyText(v, yamlx.In("link", where)); ok {
			s.Link = &NameRef{Text: txt, Place: v.Place}
		}
	}
	if v := m.Get("status"); v != nil {
		s.Status, _ = l.statusOf(t, v, yamlx.In("status", where))
	}
	t.Traits.Supersedable = s
}

// codeTraceable reads the statuses that need code and those that are retired, which do not
// overlap, and the severity of a missing tag.
// bondstone: REQ-CFG-018
func (l *loader) codeTraceable(t *Type, n *yamlx.Node) {
	where := "code-traceable of " + t.describe()
	m, _ := l.r.Map(n, where, []string{"needs-code", "retired", "severity"}, nil)
	if m == nil {
		return
	}
	ct := &CodeTraceable{}
	if v := m.Get("needs-code"); v != nil {
		ct.NeedsCode = l.statusesOf(t, v, yamlx.In("needs-code", where))
	}
	if v := m.Get("retired"); v != nil {
		items, _ := l.r.List(v, yamlx.In("retired", where), "statuses")
		for _, it := range items {
			s, ok := l.statusOf(t, it, "a status of "+yamlx.In("retired", where))
			if !ok {
				continue
			}
			if contains(ct.NeedsCode, s) {
				l.sink.Invalid(it.Place, diag.ProblemDuplicate, "the status %q is both in needs-code and in retired of %s; expected statuses that do not overlap",
					s, where)
				continue
			}
			ct.Retired = append(ct.Retired, s)
		}
	}
	if v := m.Get("severity"); v != nil {
		ct.Severity, _ = l.oneOf(v, yamlx.In("severity", where), severities)
	}
	t.Traits.CodeTraceable = ct
}

// Needs tells whether a node in a status needs code, as code.uncovered judges it: one listed
// under needs-code or, when the trait lists none, one not under retired.
// bondstone: REQ-REP-002
func (c *CodeTraceable) Needs(status string) bool {
	if len(c.NeedsCode) > 0 {
		return contains(c.NeedsCode, status)
	}
	return !contains(c.Retired, status)
}

// oneOf reads text that must be one of some values.
func (l *loader) oneOf(n *yamlx.Node, subject string, values []string) (string, bool) {
	s, ok := l.r.Text(n, subject)
	if !ok {
		return "", false
	}
	if !contains(values, s) {
		l.sink.Invalid(n.Place, diag.ProblemNotAllowed, "%s is %q; expected one of %s", subject, s, listOr(values))
		return "", false
	}
	return s, true
}
