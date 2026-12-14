package config

import (
	"slices"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// SeverityEntry is one entry of the severities of a preset or the profile.
type SeverityEntry struct {
	Name     string
	Severity diag.Severity // empty when the value was reported
	KeyPlace text.Place
	Place    text.Place // of the value
}

// LockEntry is one entry of the locks of a preset.
type LockEntry struct {
	Name     string
	Known    *bool
	KeyPlace text.Place
	Place    text.Place // of the value
	bad      bool       // the value was reported
}

// severityEntries reads severities: a map from a name to error, warn, info or ignore. The
// names are checked once every component is read.
// bondstone: REQ-CFG-033
func (l *loader) severityEntries(n *yamlx.Node, subject string) []SeverityEntry {
	m, _ := l.r.Map(n, subject, nil, nil)
	var out []SeverityEntry
	for _, k := range m.Keys() {
		e := SeverityEntry{Name: k, KeyPlace: m.Key(k).Place, Place: m.Get(k).Place}
		v := m.Get(k)
		if s, ok := l.oneOfSeverity(v, yamlx.In(k, subject)); ok {
			e.Severity = diag.Severity(s)
		}
		out = append(out, e)
	}
	return out
}

func (l *loader) oneOfSeverity(n *yamlx.Node, subject string) (string, bool) {
	s, ok := l.r.Text(n, subject)
	if !ok {
		return "", false
	}
	if !contains(severities, s) {
		l.sink.Invalid(n.Place, diag.ProblemSeverityValue, "%s is %q, which is no severity; expected one of %s", subject, s, listOr(severities))
		return "", false
	}
	return s, true
}

// lockEntries reads locks: a map from a name to {} or {known: false}.
// bondstone: REQ-CFG-034
func (l *loader) lockEntries(n *yamlx.Node, subject string) []LockEntry {
	m, _ := l.r.Map(n, subject, nil, nil)
	var out []LockEntry
	for _, k := range m.Keys() {
		v := m.Get(k)
		e := LockEntry{Name: k, KeyPlace: m.Key(k).Place, Place: v.Place}
		where := yamlx.In(k, subject)
		switch {
		case v.Kind == yamlx.Bad:
			e.bad = true
		case v.Kind != yamlx.Mapping:
			e.bad = true
			l.sink.Invalid(v.Place, diag.ProblemLockValue, "%s is %s; expected {} or {known: false}", where, describeNode(v))
		default:
			lm, _ := l.r.Map(v, where, []string{"known"}, nil)
			if kn := lm.Get("known"); kn != nil {
				if b, ok := l.r.Bool(kn, yamlx.In("known", where)); !ok {
					e.bad = true
				} else if b {
					e.bad = true
					l.sink.Invalid(kn.Place, diag.ProblemLockValue, "%s is true; expected {known: false}, since a lock only refuses known violations", yamlx.In("known", where))
				} else {
					f := false
					e.Known = &f
				}
			}
		}
		out = append(out, e)
	}
	return out
}

func describeNode(n *yamlx.Node) string {
	switch n.Kind {
	case yamlx.Null:
		return "empty"
	case yamlx.Sequence:
		return "a list"
	}
	return `"` + n.Text + `"`
}

// severityRank orders severities from the lowest to the highest.
func severityRank(s diag.Severity) int {
	switch s {
	case diag.Ignore:
		return 0
	case diag.Info:
		return 1
	case diag.Warn:
		return 2
	}
	return 3
}

// state is the severity of a rule or a check in the layers, and what locks it.
type state struct {
	sev      diag.Severity
	set      bool // a layer set it
	locked   bool
	lockedAt diag.Severity
	lockedBy string // a preset, or "" where the rule is declared
	setBy    string // "preset <name>" or "profile" once a layer set it
	unknown  string // the first preset that locks it with {known: false}, or ""
}

// severityLayers holds the effective severity of every rule and check.
type severityLayers struct {
	byName map[string]*state
	rules  map[string]*Rule
}

// Severity gives the effective severity of a rule, by its full name, or of a built-in check,
// and whether a layer set it. A check that no layer sets keeps the severity that its
// diagnostic was reported with.
func (m *Model) Severity(name string) (diag.Severity, bool) {
	if m.sev == nil {
		return "", false
	}
	if st := m.sev.byName[name]; st != nil {
		return st.sev, st.set
	}
	return "", false
}

// Locked tells whether a rule or a check is locked, and at which severity.
func (m *Model) Locked(name string) (diag.Severity, bool) {
	if m.sev == nil {
		return "", false
	}
	if st := m.sev.byName[name]; st != nil && st.locked {
		return st.lockedAt, true
	}
	return "", false
}

// SetBy says which layer set the severity of a rule or a check: "" when none did, "preset
// <name>" or "profile".
func (m *Model) SetBy(name string) string {
	if m.sev == nil {
		return ""
	}
	if st := m.sev.byName[name]; st != nil && st.set {
		return st.setBy
	}
	return ""
}

// LockedBy says who locked a rule or a check, and at which severity: "declaration" for a rule
// locked where it is declared, the name of a preset, or "engine" for config.invalid, whose
// severity never changes.
func (m *Model) LockedBy(name string) (by string, sev diag.Severity, locked bool) {
	if name == diag.ConfigInvalid {
		return "engine", diag.Error, true
	}
	if m.sev == nil {
		return "", "", false
	}
	st := m.sev.byName[name]
	if st == nil || !st.locked {
		return "", "", false
	}
	if st.lockedBy == "" {
		return "declaration", st.lockedAt, true
	}
	return st.lockedBy, st.lockedAt, true
}

// RuleInUse tells whether a full name is that of a rule of a component in use, a preset
// that is applied, or the profile.
func (m *Model) RuleInUse(name string) bool {
	if m.sev == nil {
		return false
	}
	_, ok := m.sev.rules[name]
	return ok
}

// IsDiffRule tells whether a full name is that of a diff rule.
func (m *Model) IsDiffRule(name string) bool {
	if m.sev == nil {
		return false
	}
	r := m.sev.rules[name]
	return r != nil && r.Kind == "diff"
}

// ExemptKeys gives the trailer keys that the diff rules in use at a severity other than ignore
// name under exempt, and the key that resets the list of known violations while known.added is
// not at ignore, sorted, each once.
// bondstone: REQ-EXM-001, REQ-FXT-005
func (m *Model) ExemptKeys() []string {
	if m == nil || m.sev == nil {
		return nil
	}
	var keys []string
	for name, r := range m.sev.rules {
		if r.Kind == "diff" && r.Exempt != "" && m.sev.byName[name].sev != diag.Ignore {
			keys = append(keys, r.Exempt)
		}
	}
	if st := m.sev.byName[diag.KnownAdded]; st != nil && st.sev != diag.Ignore {
		keys = append(keys, ResetKey)
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

// RuleNamed gives the rule with a full name, or nil.
func (m *Model) RuleNamed(name string) *Rule {
	if m.sev == nil {
		return nil
	}
	return m.sev.rules[name]
}

// applySeverities settles the effective severity of every rule and check, in layers: each
// rule at its declared severity, locked there when it says so, and each check at its default;
// then each preset in the order it is applied sets its severities and locks its names; then
// the profile sets its own. A severity below a lock is reported and not applied.
// bondstone: REQ-CFG-033, REQ-CFG-034
func (l *loader) applySeverities() {
	sl := &severityLayers{byName: map[string]*state{}, rules: map[string]*Rule{}}
	l.m.sev = sl
	add := func(owner []*Rule) {
		for _, r := range owner {
			sl.rules[r.FullName()] = r
			st := &state{sev: diag.Severity(r.Severity)}
			if r.Lock != nil && *r.Lock {
				st.locked, st.lockedAt = true, st.sev
			}
			sl.byName[r.FullName()] = st
		}
	}
	for _, c := range append(append([]*Component(nil), l.m.Presets...), l.components()...) {
		add(sortedRules(c.Rules))
	}
	add(sortedRules(l.m.Profile.Rules))
	for _, c := range diag.Checks {
		sl.byName[c.ID] = &state{sev: c.Default}
	}

	valid := func(e SeverityEntry, key text.Place, name string) bool {
		_, isCheck := diag.LookupCheck(name)
		switch {
		case name == diag.ConfigInvalid:
			l.sink.Invalid(key, diag.ProblemSeverityName, "%q cannot be set: the severity of config.invalid never changes", name)
		case isCheck || sl.rules[name] != nil:
			return true
		case l.shortRule(name) != nil:
			l.sink.Invalid(key, diag.ProblemSeverityName, "%q is a short name; expected the full name %s", name, listOr(l.shortRule(name)))
		default:
			l.sink.Invalid(key, diag.ProblemSeverityName, "%q is no rule in use and no built-in check", name)
		}
		return false
	}
	apply := func(e SeverityEntry, by string) {
		st := sl.byName[e.Name]
		if st == nil {
			return
		}
		if st.locked && severityRank(e.Severity) < severityRank(st.lockedAt) {
			if st.lockedBy == "" {
				l.sink.Invalid(e.Place, diag.ProblemLockLowered, "the rule %s is locked at %s where it is declared, so it cannot be set to %s",
					e.Name, st.lockedAt, e.Severity)
			} else {
				l.sink.Invalid(e.Place, diag.ProblemLockLowered, "the preset %s locks %s at %s, so it cannot be set to %s",
					st.lockedBy, e.Name, st.lockedAt, e.Severity)
			}
			return
		}
		st.sev, st.set, st.setBy = e.Severity, true, by
	}
	for _, p := range l.m.Presets {
		for _, e := range p.Severities {
			if valid(e, e.KeyPlace, e.Name) && e.Severity != "" {
				apply(e, "preset "+p.Name)
			}
		}
		for _, e := range p.Locks {
			if !valid(SeverityEntry{Name: e.Name}, e.KeyPlace, e.Name) {
				continue
			}
			if e.bad {
				continue
			}
			st := sl.byName[e.Name]
			refuseKnown(st, e, p.Name)
			if !st.locked || severityRank(st.sev) > severityRank(st.lockedAt) {
				st.locked, st.lockedAt, st.lockedBy = true, st.sev, p.Name
			}
		}
	}
	for _, e := range l.m.Profile.Severities {
		if valid(e, e.KeyPlace, e.Name) && e.Severity != "" {
			apply(e, "profile")
		}
	}
}

// refuseKnown notes that a preset locks a rule or a check with {known: false}, so that its
// violations are never known.
// bondstone: REQ-ADO-009
func refuseKnown(st *state, e LockEntry, preset string) {
	if e.Known != nil && !*e.Known && st.unknown == "" {
		st.unknown = preset
	}
}

// shortRule lists the full names of the rules in use that have a short name, or nil.
func (l *loader) shortRule(short string) []string {
	if strings.Contains(short, "/") {
		return nil
	}
	var out []string
	for full := range l.m.sev.rules {
		if strings.HasSuffix(full, "/"+short) && full[:len(full)-len(short)-1] != "" && !strings.Contains(full[:len(full)-len(short)-1], "/") {
			out = append(out, full)
		}
	}
	sort.Strings(out)
	return out
}

func sortedRules(m map[string]*Rule) []*Rule {
	out := make([]*Rule, 0, len(m))
	for _, name := range sortedKeys(m) {
		out = append(out, m[name])
	}
	return out
}

// RuleNames lists the full names of the rules in use, sorted.
func (m *Model) RuleNames() []string {
	if m.sev == nil {
		return nil
	}
	out := make([]string, 0, len(m.sev.rules))
	for name := range m.sev.rules {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
