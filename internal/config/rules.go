package config

import (
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Rule is a rule of a pack, a bridge or the profile. Its keys and shape are read, and the
// names in it resolved; what it asks of nodes is not checked in this build.
type Rule struct {
	Owner       string // the component's name, or profile
	Name        string
	Place       text.Place
	Kind        string
	Severity    string
	Lock, Known *bool
	Description string
	Select      *Selector
	Files       []PathGlob
	On          []Trigger
	Require     []Requirement
	Exempt      string
	Hint, Fix   string
}

// FullName gives owner/name.
func (r *Rule) FullName() string { return r.Owner + "/" + r.Name }

var commonRuleKeys = []string{"kind", "description", "severity", "lock", "known", "require", "hint", "fix"}

// kindRuleKeys gives the keys that only rules of one kind have.
var kindRuleKeys = map[string][]string{
	"node":   {"select"},
	"exists": {"files"},
	"diff":   {"on", "exempt"},
}

var ruleKeyKind = map[string]string{"select": "node", "files": "exists", "on": "diff", "exempt": "diff"}

var hintPlaceholders = []string{"node", "document", "file", "target", "link", "field", "section", "status"}
var placeholderRe = regexp.MustCompile(`\{([^{}]*)\}`)
var trailerRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]*$`)
var fixRe = regexp.MustCompile(`^bondstone [a-z]`)

// rules reads the rules of a component, or of the profile when c is nil; the profile's rules
// are named profile/<name>.
// bondstone: REQ-CFG-006
func (l *loader) rules(n *yamlx.Node, c *Component, owner string) map[string]*Rule {
	out := map[string]*Rule{}
	l.cur = c
	where := "the profile"
	if c != nil {
		where = c.describe()
	}
	m, _ := l.r.Map(n, yamlx.In("rules", where), nil, nil)
	for _, k := range m.Keys() {
		name, _ := l.name(m.Key(k), "rule")
		if name == "" {
			continue
		}
		out[name] = l.rule(owner, name, m.Key(k).Place, m.Get(k))
	}
	return out
}

// rule reads one rule: a description, and only the keys of its kind, each written as that
// kind allows.
// bondstone: REQ-CFG-022
func (l *loader) rule(owner, name string, at text.Place, n *yamlx.Node) *Rule {
	r := &Rule{Owner: owner, Name: name, Place: at, Kind: "node", Severity: "error"}
	where := "the rule " + r.FullName()
	m, _ := l.r.Map(n, where, nil, []string{"description"})
	if m == nil {
		return r
	}
	kindKnown := true
	if v := m.Get("kind"); v != nil {
		r.Kind, kindKnown = l.oneOf(v, yamlx.In("kind", where), ruleKinds)
	}
	for _, k := range m.Keys() {
		owned, ofKind := ruleKeyKind[k]
		switch {
		case contains(commonRuleKeys, k) || !kindKnown:
		case ofKind && owned != r.Kind:
			l.sink.Invalid(m.Key(k).Place, diag.ProblemKeyOfKind, "%s is a key of %s rules, and %s is a %s rule; expected keys of %s rules",
				yamlx.In(k, where), owned, r.FullName(), kindWord(r.Kind), kindWord(r.Kind))
		case ofKind:
		default:
			l.sink.Invalid(m.Key(k).Place, diag.ProblemUnknownKey, "unknown key %q in %s; expected one of %s",
				k, where, listOr(append(append([]string(nil), commonRuleKeys...), kindRuleKeys[r.Kind]...)))
		}
	}
	if v := m.Get("description"); v != nil {
		r.Description, _ = l.r.NonEmptyText(v, yamlx.In("description", where))
	}
	if v := m.Get("severity"); v != nil {
		r.Severity, _ = l.oneOf(v, yamlx.In("severity", where), severities)
	}
	for _, k := range []string{"lock", "known"} {
		if v := m.Get(k); v != nil {
			if b, ok := l.r.Bool(v, yamlx.In(k, where)); ok {
				if k == "lock" {
					r.Lock = &b
				} else {
					r.Known = &b
				}
			}
		}
	}
	if v := m.Get("hint"); v != nil {
		if s, ok := l.r.Text(v, yamlx.In("hint", where)); ok {
			r.Hint = s
			l.placeholders(v, s, yamlx.In("hint", where))
		}
	}
	if v := m.Get("fix"); v != nil {
		if s, ok := l.r.Text(v, yamlx.In("fix", where)); ok {
			r.Fix = s
			if !fixRe.MatchString(s) {
				l.sink.Invalid(v.Place, diag.ProblemFix, "%s is %q, which is no bondstone command; expected a fix written as bondstone <command> <arguments>",
					yamlx.In("fix", where), s)
			} else if cmd := strings.Fields(s)[1]; cmd == "waive" || cmd == "update" || cmd == "baseline" {
				l.sink.Invalid(v.Place, diag.ProblemFix, "%s is %q, which is a command that no fix runs; expected a fix that never adds a waiver, moves a pin or records known violations, since agents run a fix without asking",
					yamlx.In("fix", where), s)
			} else {
				l.placeholders(v, s, yamlx.In("fix", where))
			}
		}
	}
	if !kindKnown {
		return r
	}
	need := append([]string{"require"}, kindRuleKeys[r.Kind][0])
	for _, k := range need {
		if !m.Has(k) {
			l.sink.Invalid(m.Node.Place, diag.ProblemMissingKey, "missing required key %q in %s, a %s rule", k, where, kindWord(r.Kind))
		}
	}
	diff := r.Kind == "diff"
	switch r.Kind {
	case "node":
		if v := m.Get("select"); v != nil {
			r.Select = l.selector(v, yamlx.In("select", where), diff)
		}
		if r.Select != nil {
			l.ruleTypes = r.Select.TypeRefs
		}
	case "exists":
		if v := m.Get("files"); v != nil {
			r.Files = l.pathOrPaths(v, yamlx.In("files", where))
		}
	case "diff":
		if v := m.Get("on"); v != nil {
			r.On = l.triggers(v, yamlx.In("on", where))
		}
		if v := m.Get("exempt"); v != nil {
			if s, ok := l.r.Text(v, yamlx.In("exempt", where)); ok {
				if trailerRe.MatchString(s) {
					r.Exempt = s
				} else {
					l.r.Expected(v, yamlx.In("exempt", where), "a trailer key of letters, digits and -, starting with a letter", true)
				}
			}
		}
	}
	if v := m.Get("require"); v != nil {
		r.Require = l.requirements(v, yamlx.In("require", where), r.Kind)
	}
	l.ruleTypes = nil
	return r
}

// placeholders checks that a hint or a fix holds no placeholders but those a rule may use.
// bondstone: REQ-CFG-022
func (l *loader) placeholders(n *yamlx.Node, s, subject string) {
	var unknown []string
	for _, m := range placeholderRe.FindAllStringSubmatch(s, -1) {
		if !contains(hintPlaceholders, m[1]) && !contains(unknown, m[0]) {
			unknown = append(unknown, m[0])
		}
	}
	if len(unknown) > 0 {
		var allowed []string
		for _, p := range hintPlaceholders {
			allowed = append(allowed, "{"+p+"}")
		}
		l.sink.Invalid(n.Place, diag.ProblemPlaceholder, "%s holds the unknown placeholder %s; expected no placeholders but %s",
			subject, strings.Join(unknown, ", "), listOr(allowed))
	}
}

func kindWord(kind string) string {
	if kind == "exists" {
		return "existence"
	}
	return kind
}
