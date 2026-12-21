package diag

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// SetBy says which layer set a severity: default, a preset or the profile.
type SetBy struct {
	Layer  string // default, preset or profile
	Preset string // the preset, for the layer preset
}

// Words writes the layer as people read it: default, preset <name> or profile.
func (s SetBy) Words() string {
	if s.Layer == "preset" {
		return "preset " + s.Preset
	}
	return s.Layer
}

// Lock says who locked a severity, and at which one.
type Lock struct {
	By       string // a preset, declaration for a rule locked where it is declared, or engine
	Severity Severity
}

// Words writes the lock as people read it.
func (l Lock) Words() string {
	switch l.By {
	case "engine":
		return "locked by the engine"
	case "declaration":
		return "locked where declared at " + string(l.Severity)
	}
	return fmt.Sprintf("locked by %s at %s", l.By, l.Severity)
}

// RuleLine is one rule or built-in check that rules lists.
type RuleLine struct {
	Name        string
	Kind        string  // node, exists, diff or built-in
	Component   *string // the component that declares it, profile, or nil for a built-in check
	Description string
	Severity    *Severity // the effective one, nil for varies
	Default     *Severity // nil for a check whose default depends on the node
	SetBy       SetBy
	Locked      *Lock
	Known       bool // its violations may be recorded as known violations
}

// RulesPart is what bondstone rules lists.
type RulesPart struct {
	Lines []RuleLine
}

// JSONField is one key of an object that is written in the order given.
type JSONField struct {
	Key   string
	Value any
}

// Object is a JSON object whose keys keep the order they were given in.
type Object []JSONField

// MarshalJSON writes the keys in order.
func (o Object) MarshalJSON() ([]byte, error) {
	var b strings.Builder
	b.WriteString("{")
	for i, f := range o {
		if i > 0 {
			b.WriteString(",")
		}
		k, _ := json.Marshal(f.Key)
		v, err := marshal(f.Value)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteString(":")
		b.Write(v)
	}
	b.WriteString("}")
	return []byte(b.String()), nil
}

// marshal writes a value without HTML escaping.
func marshal(v any) ([]byte, error) {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return []byte(strings.TrimSuffix(b.String(), "\n")), nil
}

// ExplainPart is what bondstone explain says about a name: its lines for people, and its fields
// for programs.
type ExplainPart struct {
	Lines  []string
	Fields Object // the fields of explained after what and name
}

// Written says who writes a node of a type, and with which keys.
type Written struct {
	By   string   // new, hand or tool
	Set  []string // the keys that new must be given; nil unless by new
	Keys []string // the keys of an item's field block; nil unless by hand
	Tool string   // the tool's name; "" unless by tool
}

// Refusal is a name that names nothing or more than one thing.
type Refusal struct {
	Message string
	Names   []string
}

// Tested counts the fixtures of a run.
type Tested struct {
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

// Entry is an entry of expect as written: its keys in order, each with its value and the value
// as flow YAML.
type Entry []EntryKey

// EntryKey is one key of an entry.
type EntryKey struct {
	Key, Value, Flow string
}

// Flow writes the entry as flow YAML.
func (e Entry) Flow() string {
	parts := make([]string, len(e))
	for i, k := range e {
		parts[i] = k.Key + ": " + k.Flow
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// MarshalJSON writes the entry as an object of its keys in order, every value a string.
func (e Entry) MarshalJSON() ([]byte, error) {
	o := make(Object, len(e))
	for i, k := range e {
		o[i] = JSONField{k.Key, k.Value}
	}
	return o.MarshalJSON()
}

// FixtureLine is one fixture that pack test ran or skipped, or a component without fixtures.
type FixtureLine struct {
	Kind, Name, Folder string
	Fixture            string // empty for a component without fixtures
	Result             string // pass, fail, skip, or none for a component without fixtures
	Reason             *string
	Missing            []Entry
	Unexpected         []Diagnostic
}

// FixturesPart is what bondstone pack test reports.
type FixturesPart struct {
	Lines  []FixtureLine
	Tested Tested
}

// writeRules writes one line per rule and check, each column but the last of a line padded to
// its widest entry plus two spaces, and the count.
// bondstone: REQ-RUL-019
func writeRules(b *strings.Builder, p *RulesPart) {
	rows := make([][]string, len(p.Lines))
	widths := make([]int, 5)
	rules := 0
	for i, l := range p.Lines {
		sev := "varies"
		if l.Severity != nil {
			sev = string(*l.Severity)
		}
		rows[i] = []string{l.Name, l.Kind, sev, l.SetBy.Words()}
		if l.Locked != nil {
			rows[i] = append(rows[i], l.Locked.Words())
		}
		rows[i] = neverKnown(rows[i], l)
		if l.Kind != "built-in" {
			rules++
		}
		for j := range rows[i][:min(len(rows[i]), len(widths))] {
			widths[j] = max(widths[j], utf8.RuneCountInString(rows[i][j]))
		}
	}
	for _, row := range rows {
		for j, cell := range row {
			b.WriteString(cell)
			if j < len(row)-1 {
				b.WriteString(strings.Repeat(" ", widths[j]-utf8.RuneCountInString(cell)+2))
			}
		}
		b.WriteString("\n")
	}
	checks := len(p.Lines) - rules
	fmt.Fprintf(b, "%s: %d of components and the profile, %s\n", count(len(p.Lines), "rule"), rules, count(checks, "built-in check"))
}

// neverKnown adds the column never known, after that of the lock, which is then empty for a line
// without one.
// bondstone: REQ-RUL-019
func neverKnown(row []string, l RuleLine) []string {
	if l.Known {
		return row
	}
	if l.Locked == nil {
		row = append(row, "")
	}
	return append(row, "never known")
}

// writeFixtures writes one line per fixture, and under a failed one what differed, then the
// counts.
func writeFixtures(b *strings.Builder, p *FixturesPart) {
	for _, l := range p.Lines {
		if l.Result == "none" {
			fmt.Fprintf(b, "none  %s %s: it has no fixtures\n", l.Kind, l.Name)
			continue
		}
		fmt.Fprintf(b, "%s  %s %s  %s", l.Result, l.Kind, l.Name, l.Fixture)
		if l.Reason != nil {
			b.WriteString(": " + *l.Reason)
		}
		b.WriteString("\n")
		for _, m := range l.Missing {
			fmt.Fprintf(b, "  expected, not reported: %s\n", m.Flow())
		}
		for _, d := range l.Unexpected {
			fmt.Fprintf(b, "  reported, not expected: %s", Line(d))
		}
	}
	total := p.Tested.Passed + p.Tested.Failed + p.Tested.Skipped
	fmt.Fprintf(b, "%s: %d passed, %d failed, %d skipped\n", count(total, "fixture"), p.Tested.Passed, p.Tested.Failed, p.Tested.Skipped)
}

// rulesJSON gives the rules as the machine output writes them.
func rulesJSON(p *RulesPart) []Object {
	out := []Object{}
	for _, l := range p.Lines {
		out = append(out, Object{
			{"name", l.Name}, {"kind", l.Kind}, {"component", l.Component}, {"description", l.Description},
			{"severity", l.Severity}, {"default", l.Default}, {"set-by", SetByJSON(l.SetBy)}, {"locked", LockJSON(l.Locked)},
			knownField(l.Known),
		})
	}
	return out
}

// knownField is the key known of rules: whether violations may be recorded as known.
// bondstone: REQ-RUL-019
func knownField(known bool) JSONField { return JSONField{"known", known} }

// SetByJSON gives the layer as the machine output writes it.
func SetByJSON(s SetBy) Object {
	if s.Layer == "preset" {
		return Object{{"layer", "preset"}, {"preset", s.Preset}}
	}
	return Object{{"layer", s.Layer}}
}

// LockJSON gives the lock as the machine output writes it: null when there is none.
func LockJSON(l *Lock) any {
	if l == nil {
		return nil
	}
	return Object{{"by", l.By}, {"severity", l.Severity}}
}
