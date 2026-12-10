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

	// The parts as written, in flow YAML, for explain.
	SelectWritten, FilesWritten, OnWritten, RequireWritten string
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

// knownViolationsKey is the trailer key kept for resetting known violations, so that no
// trailer that exempts a change ever resets them.
const knownViolationsKey = "Known-Violations-Reset"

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
	var hintNode, fixNode *yamlx.Node
	if v := m.Get("hint"); v != nil {
		if s, ok := l.r.Text(v, yamlx.In("hint", where)); ok {
			r.Hint = s
			l.placeholders(v, s, yamlx.In("hint", where))
			hintNode = v
		}
	}
	if v := m.Get("fix"); v != nil {
		if s, ok := l.r.Text(v, yamlx.In("fix", where)); ok {
			r.Fix = s
			if words := strings.Fields(s); fixRe.MatchString(s) && len(words) > 1 && (words[1] == "waive" || words[1] == "update" || words[1] == "baseline") {
				l.sink.Invalid(v.Place, diag.ProblemFix, "%s is %q, which is a command that no fix runs; expected a fix that never adds a waiver, moves a pin or records known violations, since agents run a fix without asking",
					yamlx.In("fix", where), s)
			} else if CommandOf(s) == "" {
				l.sink.Invalid(v.Place, diag.ProblemFixCommand, "fix of the rule %s is %q, which names no command of bondstone; expected one of %s",
					r.FullName(), s, strings.Join(CommandNames(), ", "))
			} else {
				l.placeholders(v, s, yamlx.In("fix", where))
				fixNode = v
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
			r.SelectWritten = yamlx.Flow(v)
		}
		if r.Select != nil {
			l.ruleTypes = r.Select.TypeRefs
		}
	case "exists":
		if v := m.Get("files"); v != nil {
			r.Files = l.pathOrPaths(v, yamlx.In("files", where))
			r.FilesWritten = yamlx.Flow(v)
		}
	case "diff":
		if v := m.Get("on"); v != nil {
			r.On = l.triggers(v, yamlx.In("on", where))
			r.OnWritten = yamlx.Flow(v)
		}
		if v := m.Get("exempt"); v != nil {
			if s, ok := l.r.Text(v, yamlx.In("exempt", where)); ok {
				switch {
				case strings.EqualFold(s, knownViolationsKey):
					l.sink.Invalid(v.Place, diag.ProblemWrongValue, "%s is kept for resetting known violations, so no diff rule may name it under exempt", s)
				case trailerRe.MatchString(s):
					r.Exempt = s
				default:
					l.r.Expected(v, yamlx.In("exempt", where), "a trailer key of letters, digits and -, starting with a letter", true)
				}
			}
		}
	}
	if v := m.Get("require"); v != nil {
		r.Require = l.requirements(v, yamlx.In("require", where), r.Kind)
		r.RequireWritten = yamlx.Flow(v)
		l.givenPlaceholders(r, hintNode, fixNode)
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

// gives lists the placeholders that a requirement gives to the hint and the fix of its rule,
// which is of a kind. Of a diff rule, only the requirements whose violations always lie on a
// node give any: traced without min, and linked.
// bondstone: REQ-CFG-039
func (r *Requirement) gives(kind string) []string {
	if kind == "exists" {
		return []string{"file"}
	}
	out := []string{"node", "document", "file", "status"}
	if kind == "diff" {
		switch {
		case r.Asks == "traced" && !r.HasMin:
			return out
		case r.Asks == "linked":
			return append(out, "link")
		}
		return nil
	}
	switch r.Asks {
	case "link":
		out = append(out, "link")
		if r.All != nil {
			out = append(out, "target")
		}
	case "field":
		out = append(out, "field")
	case "file":
		if r.Field != "" {
			out = append(out, "field")
		}
	case "section":
		out = append(out, "section")
	case "text":
		if r.Section != "" {
			out = append(out, "section")
		}
	}
	return out
}

// whoGives says which requirements give a placeholder, for the message.
var whoGives = map[string]string{
	"target":  "a link requirement with all",
	"link":    "a link requirement",
	"field":   "a field requirement, or a file requirement with field,",
	"section": "a section requirement, or a text requirement with section,",
}

// givenPlaceholders checks that the hint and the fix of a rule use only the placeholders that
// every one of its requirements gives, once for each that is not.
// bondstone: REQ-CFG-039
func (l *loader) givenPlaceholders(r *Rule, hint, fix *yamlx.Node) {
	if len(r.Require) == 0 {
		return
	}
	exists := r.Kind == "exists"
	var common []string
	for i, req := range r.Require {
		g := req.gives(r.Kind)
		if i == 0 {
			common = g
			continue
		}
		var keep []string
		for _, p := range common {
			if contains(g, p) {
				keep = append(keep, p)
			}
		}
		common = keep
	}
	var allowed []string
	for _, p := range []string{"node", "document", "file", "status", "link", "target", "field", "section"} {
		if contains(common, p) {
			allowed = append(allowed, "{"+p+"}")
		}
	}
	for _, t := range []struct {
		word string
		n    *yamlx.Node
		text string
	}{{"hint", hint, r.Hint}, {"fix", fix, r.Fix}} {
		if t.n == nil {
			continue
		}
		var reported []string
		for _, m := range placeholderRe.FindAllStringSubmatch(t.text, -1) {
			p := m[1]
			if !contains(hintPlaceholders, p) || contains(common, p) || contains(reported, p) {
				continue
			}
			reported = append(reported, p)
			if r.Kind == "diff" {
				l.diffPlaceholder(r, t.n, t.word, p, allowed)
				continue
			}
			why := "only " + whoGives[p] + " gives"
			switch {
			case exists:
				why = "an existence rule does not give"
			case len(r.Require) > 1:
				for _, req := range r.Require {
					if !contains(req.gives(r.Kind), p) {
						why = "the requirement " + req.Asks + " does not give"
						break
					}
				}
			}
			l.sink.Invalid(t.n.Place, diag.ProblemPlaceholderGiven, "the %s of %s uses {%s}, which %s; expected no placeholders but %s",
				t.word, r.FullName(), p, why, andList(allowed))
		}
	}
}

// diffPlaceholder reports a placeholder that the hint or the fix of a diff rule uses and that
// not every requirement gives: one whose violation can lie on the change as a whole gives none.
// bondstone: REQ-CFG-039
func (l *loader) diffPlaceholder(r *Rule, n *yamlx.Node, word, p string, allowed []string) {
	var req *Requirement
	for i := range r.Require {
		if !contains(r.Require[i].gives(r.Kind), p) {
			req = &r.Require[i]
			break
		}
	}
	asks := req.Asks
	if asks == "traced" && req.HasMin {
		asks = "traced with min"
	}
	expected := "no placeholders"
	if len(allowed) > 0 {
		expected += " but " + andList(allowed)
	}
	switch {
	case len(r.Require) > 1:
		l.sink.Invalid(n.Place, diag.ProblemPlaceholderGiven, "the %s of %s uses {%s}, which the requirement %s does not give; expected %s",
			word, r.FullName(), p, asks, expected)
	case len(req.gives(r.Kind)) == 0:
		l.sink.Invalid(n.Place, diag.ProblemPlaceholderGiven,
			"the %s of %s uses {%s}, and a violation of %s can lie on the change as a whole, which gives no placeholder; expected %s",
			word, r.FullName(), p, asks, expected)
	default:
		l.sink.Invalid(n.Place, diag.ProblemPlaceholderGiven, "the %s of %s uses {%s}, which %s does not give; expected %s",
			word, r.FullName(), p, asks, expected)
	}
}

// andList joins names as a sentence does: a, b and c.
func andList(names []string) string {
	switch len(names) {
	case 0:
		return "none"
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func kindWord(kind string) string {
	if kind == "exists" {
		return "existence"
	}
	return kind
}
