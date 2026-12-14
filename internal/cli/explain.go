package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/rules"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

const explainName = "explain"

// runExplain runs bondstone explain <name>: it checks the configuration as rules does, and says
// what a rule, a built-in check or a type asks, or refuses a name that names nothing or more
// than one thing.
// bondstone: CMD-explain
func runExplain(e *env) *diag.Report {
	m, diags, envErr := loadVerified(e)
	if envErr != nil {
		return diag.NewEnvReport(explainName, envErr)
	}
	diags = gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: e.repo.Present})
	report := diag.NewReport(explainName, diags, nil, false)
	if report.Summary.Errors > 0 {
		return report
	}
	name := e.opts.names[0]
	found := lookUp(m, name)
	switch len(found) {
	case 1:
		report.Explained = found[0].explain(m)
	case 0:
		report.Refused = refuseUnknown(m, name)
		report.Outcome = diag.Violations
	default:
		report.Refused = refuseAmbiguous(name, found)
		report.Outcome = diag.Violations
	}
	return report
}

// thing is what a name names: a rule, a built-in check or a type.
type thing struct {
	what  string // rule, check or type
	name  string // the full name
	rule  *config.Rule
	check diag.Check
	typ   *config.Type
}

func (t thing) explain(m *config.Model) *diag.ExplainPart {
	switch t.what {
	case "rule":
		return explainRule(m, t)
	case "check":
		return explainCheck(m, t)
	}
	return explainType(m, t)
}

// lookUp finds what a name names: a built-in check by its id, a type by its name or as
// pack/name, and a rule by its full name, or by its short name where no type has that name.
// bondstone: REQ-RUL-023
func lookUp(m *config.Model, name string) []thing {
	var found []thing
	if c, ok := diag.LookupCheck(name); ok {
		found = append(found, thing{what: "check", name: c.ID, check: c})
	}
	types := typesNamed(m, name)
	for _, t := range types {
		found = append(found, thing{what: "type", name: typeName(m, t), typ: t})
	}
	for _, full := range m.RuleNames() {
		short := full[strings.LastIndex(full, "/")+1:]
		if full == name || (len(types) == 0 && short == name && !strings.Contains(name, "/")) {
			found = append(found, thing{what: "rule", name: full, rule: m.RuleNamed(full)})
		}
	}
	return found
}

// typesNamed gives the types of the packs in use that a name names, short or as pack/name.
func typesNamed(m *config.Model, name string) []*config.Type {
	var out []*config.Type
	for _, t := range m.Types() {
		if t.Name == name || t.QualifiedName() == name {
			out = append(out, t)
		}
	}
	return out
}

// typeName names a type as the documents of the repository do: short, unless more than one pack
// declares it.
func typeName(m *config.Model, t *config.Type) string {
	if len(m.Index["type"][t.Name]) > 1 {
		return t.QualifiedName()
	}
	return t.Name
}

// refuseAmbiguous says that a name names more than one thing, each by its full name.
// bondstone: REQ-RUL-023
func refuseAmbiguous(name string, found []thing) *diag.Refusal {
	var names []string
	for _, f := range found {
		if f.what == "type" {
			names = append(names, f.typ.QualifiedName())
		} else {
			names = append(names, f.name)
		}
	}
	sort.Strings(names)
	return &diag.Refusal{Message: fmt.Sprintf("%q names more than one thing: %s", name, andWords(names)), Names: names}
}

// refuseUnknown says that a name names nothing, and which names are closest: the full names of
// rules and checks, and the names of types, whose edit distance to the name, or to their short
// name, is at most 3 and at most a third of the longer name; the nearest five.
// bondstone: REQ-RUL-023
func refuseUnknown(m *config.Model, name string) *diag.Refusal {
	type near struct {
		name string
		dist int
	}
	var all []string
	all = append(all, m.RuleNames()...)
	for _, c := range diag.Checks {
		all = append(all, c.ID)
	}
	for _, t := range m.Types() {
		all = append(all, typeName(m, t))
	}
	var close []near
	seen := map[string]bool{}
	for _, cand := range all {
		if seen[cand] {
			continue
		}
		seen[cand] = true
		best := -1
		for _, form := range []string{cand, cand[strings.LastIndex(cand, "/")+1:]} {
			d := levenshtein(name, form)
			if d <= 3 && d*3 <= max(len(name), len(form)) && (best < 0 || d < best) {
				best = d
			}
		}
		if best >= 0 {
			close = append(close, near{cand, best})
		}
	}
	sort.Slice(close, func(i, j int) bool {
		if close[i].dist != close[j].dist {
			return close[i].dist < close[j].dist
		}
		return close[i].name < close[j].name
	})
	var names []string
	for i := 0; i < len(close) && i < 5; i++ {
		names = append(names, close[i].name)
	}
	msg := fmt.Sprintf("no rule, built-in check or type is named %q; ", name)
	switch len(names) {
	case 0:
		msg += "nothing is close"
	case 1:
		msg += "the closest is " + names[0]
	default:
		msg += "the closest are " + andWords(names)
	}
	return &diag.Refusal{Message: msg, Names: names}
}

// levenshtein gives the edit distance of two names, by bytes.
func levenshtein(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// andWords joins names as a sentence does: a, b and c.
func andWords(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// orWords joins names with or: a, b or c.
func orWords(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// severityWords says a rule's or check's effective severity, the layer that set it and its lock.
func severityWords(line diag.RuleLine) string {
	s := "varies"
	if line.Severity != nil {
		s = string(*line.Severity)
	}
	out := fmt.Sprintf("Severity: %s, by %s", s, line.SetBy.Words())
	if line.Locked != nil {
		out += ", " + line.Locked.Words()
	}
	return out
}

// areaWords names the areas of the checks whose violations are never known.
var areaWords = map[string]string{"config": "the configuration", "history": "history", "exemption": "exemptions",
	"view": "views", "waiver": "waivers", "known": "the list of known violations"}

// knownWords says whether the violations of a rule or a check may be recorded as known, and
// when not, what says so.
// bondstone: REQ-RUL-020, REQ-RUL-022
func knownWords(m *config.Model, name string) string {
	why := m.NeverKnown(name)
	switch {
	case why == "":
		return "Known violations: may be recorded by bondstone baseline"
	case why == "declaration":
		return "Known violations: never, since its declaration says known: false"
	case strings.HasPrefix(why, "preset "):
		return "Known violations: never, since the " + why + " locks it so"
	case m.IsDiffRule(name):
		return "Known violations: never, since a diff rule concerns a change"
	}
	area, _, _ := strings.Cut(name, ".")
	return "Known violations: never, since a check on " + areaWords[area] + " must always be seen"
}

// knownValue is the key known of explain.
// bondstone: REQ-RUL-020, REQ-RUL-022
func knownValue(m *config.Model, name string) diag.JSONField {
	return diag.JSONField{Key: "known", Value: m.NeverKnown(name) == ""}
}

// kindOf names the kind of component that declares a rule.
func kindOf(m *config.Model, owner string) string {
	switch {
	case owner == "profile":
		return "profile"
	case m.Packs[owner] != nil:
		return "pack"
	case m.Bridges[owner] != nil:
		return "bridge"
	case m.Adapters[owner] != nil:
		return "adapter"
	}
	return "preset"
}

// explainRule says what a rule asks, for this configuration and this engine.
// bondstone: REQ-RUL-020
func explainRule(m *config.Model, t thing) *diag.ExplainPart {
	r := t.rule
	line := diag.RuleLine{Name: t.name}
	sev, _ := m.Severity(t.name)
	def := diag.Severity(r.Severity)
	line.Severity, line.Default = &sev, &def
	fillLayer(m, &line)
	kind := kindOf(m, r.Owner)
	of := "the profile"
	if kind != "profile" {
		of = "the " + kind + " " + r.Owner
	}
	article := "a"
	word := r.Kind
	if r.Kind == "exists" {
		article, word = "an", "existence"
	}
	lines := []string{fmt.Sprintf("%s: %s %s rule of %s", t.name, article, word, of), r.Description}
	fields := diag.Object{{Key: "what", Value: "rule"}, {Key: "name", Value: t.name}, {Key: "kind", Value: r.Kind},
		{Key: "component", Value: r.Owner}, {Key: "description", Value: r.Description}}
	switch r.Kind {
	case "node":
		lines = append(lines, "Selects: "+r.SelectWritten)
		fields = append(fields, diag.JSONField{Key: "select", Value: flowJSON(r.SelectWritten)})
	case "exists":
		lines = append(lines, "Files: "+r.FilesWritten)
		fields = append(fields, diag.JSONField{Key: "files", Value: flowJSON(r.FilesWritten)})
	case "diff":
		lines = append(lines, "Set off by: "+r.OnWritten)
		fields = append(fields, diag.JSONField{Key: "on", Value: flowJSON(r.OnWritten)})
	}
	lines = append(lines, "Requires: "+r.RequireWritten)
	// The trailer that exempts a change from a diff rule; no other rule has one.
	var exempt any
	switch {
	case r.Exempt != "":
		lines = append(lines, "Exempted by the trailer: "+r.Exempt)
		exempt = r.Exempt
	case r.Kind == "diff":
		lines = append(lines, "Exempted by no trailer")
	}
	lines = append(lines, severityWords(line), knownWords(m, t.name))
	fields = append(fields, diag.JSONField{Key: "require", Value: flowJSON(r.RequireWritten)},
		diag.JSONField{Key: "severity", Value: line.Severity}, diag.JSONField{Key: "default", Value: line.Default},
		diag.JSONField{Key: "set-by", Value: diag.SetByJSON(line.SetBy)}, diag.JSONField{Key: "locked", Value: diag.LockJSON(line.Locked)},
		knownValue(m, t.name))
	var hint, fix any
	if r.Hint != "" {
		lines = append(lines, "Hint: "+r.Hint)
		hint = r.Hint
	}
	offered := false
	if r.Fix != "" {
		fixLine := "Fix: " + r.Fix
		offered = config.HasCommand(r.Fix)
		if !offered {
			fixLine += fmt.Sprintf(" (not offered: this engine has no command %s)", config.CommandOf(r.Fix))
		}
		lines = append(lines, fixLine)
		fix = r.Fix
	}
	fields = append(fields, diag.JSONField{Key: "hint", Value: hint}, diag.JSONField{Key: "fix", Value: fix},
		diag.JSONField{Key: "fix-offered", Value: offered}, diag.JSONField{Key: "exempt", Value: exempt})
	return &diag.ExplainPart{Lines: lines, Fields: fields}
}

// flowJSON gives a part of a rule as written, as the machine output writes it: maps and lists
// in the order written, every scalar a string.
func flowJSON(written string) any {
	src, err := text.NewSource("", []byte(written))
	if err != nil {
		return written
	}
	doc, ok := yamlx.Parse(src, &diag.Sink{})
	if !ok {
		return written
	}
	return nodeJSON(doc.Root)
}

func nodeJSON(n *yamlx.Node) any {
	switch n.Kind {
	case yamlx.Mapping:
		o := diag.Object{}
		for _, p := range n.Pairs {
			o = append(o, diag.JSONField{Key: p.Key.Text, Value: nodeJSON(p.Value)})
		}
		return o
	case yamlx.Sequence:
		out := []any{}
		for _, it := range n.Items {
			out = append(out, nodeJSON(it))
		}
		return out
	case yamlx.Scalar:
		return n.Text
	}
	return nil
}

// explainCheck says when a built-in check fires, why it exists and how to fix it.
// bondstone: REQ-RUL-022
func explainCheck(m *config.Model, t thing) *diag.ExplainPart {
	c := t.check
	line := diag.RuleLine{Name: c.ID}
	if sev, set := m.Severity(c.ID); set {
		line.Severity = &sev
	} else if !c.Varies {
		def := c.Default
		line.Severity = &def
	}
	if !c.Varies {
		def := c.Default
		line.Default = &def
	}
	fillLayer(m, &line)
	lines := []string{c.ID + ": a built-in check", "Fires: " + c.Fires, "Why: " + c.Why, "Fix it: " + c.Fix}
	if c.ID == diag.ConfigInvalid {
		lines = append(lines, "Severity: error; it cannot be changed or waived")
	} else {
		def := "varies"
		if line.Default != nil {
			def = string(*line.Default)
		}
		sev := "varies"
		if line.Severity != nil {
			sev = string(*line.Severity)
		}
		s := fmt.Sprintf("Severity: %s, by %s; default %s", sev, line.SetBy.Words(), def)
		if line.Locked != nil {
			s += ", " + line.Locked.Words()
		}
		lines = append(lines, s)
	}
	lines = append(lines, knownWords(m, c.ID))
	fields := diag.Object{{Key: "what", Value: "check"}, {Key: "name", Value: c.ID}, {Key: "fires", Value: c.Fires},
		{Key: "why", Value: c.Why}, {Key: "how", Value: c.Fix}, {Key: "severity", Value: line.Severity},
		{Key: "default", Value: line.Default}, {Key: "set-by", Value: diag.SetByJSON(line.SetBy)},
		{Key: "locked", Value: diag.LockJSON(line.Locked)}, knownValue(m, c.ID)}
	return &diag.ExplainPart{Lines: lines, Fields: fields}
}

// explainType says what a type of a pack asks, from the model: its id and place, fields,
// sections, statuses and traits, roles, links and the rules that concern it.
// bondstone: REQ-RUL-021
func explainType(m *config.Model, t thing) *diag.ExplainPart {
	ty := t.typ
	kind := "a document type"
	if ty.Kind == config.ItemType {
		kind = "an item type"
	}
	lines := []string{fmt.Sprintf("%s: %s of the pack %s", t.name, kind, ty.Pack.Name), ty.Description}
	if ty.Adapted() {
		lines[0] = fmt.Sprintf("%s: a document type of the adapter %s, for the tool %s, tested with %s",
			t.name, ty.Pack.Name, toolName(ty), strings.Join(testedTexts(ty), ", "))
	}
	fields := diag.Object{{Key: "what", Value: "type"}, {Key: "name", Value: t.name}, {Key: "component", Value: ty.Pack.Name},
		{Key: "description", Value: ty.Description}}
	idText := ""
	if ty.ID != nil {
		idText = ty.ID.Text
		lines = append(lines, "Id: "+idText)
	}
	fields = append(fields, diag.JSONField{Key: "id", Value: idText})
	if ty.Kind == config.ItemType && ty.ItemOf != nil && ty.Heading != nil {
		lines = append(lines, fmt.Sprintf("Item of: %s, in the section %s, under headings %s", ty.ItemOf.Text, ty.Section, ty.Heading.Text))
		fields = append(fields, diag.JSONField{Key: "item-of", Value: ty.ItemOf.Text}, diag.JSONField{Key: "section", Value: ty.Section},
			diag.JSONField{Key: "heading", Value: ty.Heading.Text})
	} else if ty.Path != nil {
		place := "Place: " + ty.Path.Glob.Text
		if ty.Adapted() {
			place += ", recognised by its place alone"
		}
		lines = append(lines, place)
		fields = append(fields, diag.JSONField{Key: "path", Value: ty.Path.Glob.Text})
	}
	how, written := writtenOf(m, t)
	lines = append(lines, how)
	fields = append(fields, diag.JSONField{Key: "written", Value: diag.WrittenJSON(written)})
	if ty.Adapted() {
		lines = append(lines, adapterReading(ty)...)
	}
	var fieldWords []string
	jsonFields := []any{}
	for _, name := range ty.FieldOrder {
		f := ty.Fields[name]
		parts := []string{f.Type}
		if f.Many {
			parts = append(parts, "many")
		}
		if f.Required {
			parts = append(parts, "required")
		}
		if len(f.Default) > 0 {
			parts = append(parts, "default "+strings.Join(f.Default, ", "))
		}
		if len(f.Values) > 0 {
			parts = append(parts, "one of "+strings.Join(f.Values, ", "))
		}
		fieldWords = append(fieldWords, fmt.Sprintf("%s (%s): %s", name, strings.Join(parts, ", "), f.Description))
		jsonFields = append(jsonFields, diag.Object{{Key: "name", Value: name}, {Key: "type", Value: f.Type}, {Key: "many", Value: f.Many},
			{Key: "required", Value: f.Required}, {Key: "default", Value: nilList(f.Default)}, {Key: "values", Value: nilList(f.Values)},
			{Key: "pattern", Value: nilText(f.Pattern)}, {Key: "description", Value: f.Description}})
	}
	lines = append(lines, listed("Fields:", fieldWords)...)
	fields = append(fields, diag.JSONField{Key: "fields", Value: jsonFields})
	if len(ty.Sections) > 0 {
		lines = append(lines, "Sections: "+strings.Join(ty.Sections, ", "))
	}
	fields = append(fields, diag.JSONField{Key: "sections", Value: nonNil(ty.Sections)})
	tl, tj := explainTraits(ty)
	if ty.Adapted() {
		// The statuses of a tool's file are the tool's: said with where they are read.
		tl = adapterTraitSentences(ty)
	}
	lines = append(lines, tl...)
	fields = append(fields, diag.JSONField{Key: "traits", Value: tj})
	roles := rolesOf(m, ty)
	if len(roles) > 0 {
		lines = append(lines, "Roles: "+strings.Join(roles, ", "))
	}
	fields = append(fields, diag.JSONField{Key: "roles", Value: nonNil(roles)})
	for _, side := range []struct {
		title, key string
		links      []*config.Link
		from       bool
	}{
		{"Links from it:", "links-from", m.LinksFrom(ty), false}, {"Links to it:", "links-to", m.LinksTo(ty), true},
	} {
		var words []string
		js := []any{}
		for _, lk := range side.links {
			ends := lk.To
			end := "to "
			if side.from {
				ends, end = lk.From, "from "
			}
			var names []string
			for _, e := range ends {
				if e.Type != nil {
					names = append(names, e.Type.Text)
				} else {
					names = append(names, "role "+e.Role)
				}
			}
			name := lk.Name
			if len(m.Index["link"][lk.Name]) > 1 {
				name = lk.QualifiedName()
			}
			count := countWords(lk)
			inv := "inverse " + lk.Inverse
			if count != "" {
				inv += ", " + count
			}
			words = append(words, fmt.Sprintf("%s, %s%s (%s): %s", name, end, strings.Join(names, " or "), inv, lk.Description))
			js = append(js, diag.Object{{Key: "name", Value: name}, {Key: "ends", Value: names}, {Key: "inverse", Value: lk.Inverse},
				{Key: "min", Value: lk.Min}, {Key: "max", Value: lk.Max}, {Key: "description", Value: lk.Description}})
		}
		lines = append(lines, listed(side.title, words)...)
		fields = append(fields, diag.JSONField{Key: side.key, Value: js})
	}
	var ruleWords []string
	ruleNames := []string{}
	for _, full := range byComponent(m, m.RuleNames()) {
		if rules.Concerns(m, m.RuleNamed(full), ty) {
			sev, _ := m.Severity(full)
			ruleWords = append(ruleWords, fmt.Sprintf("%s (%s)", full, sev))
			ruleNames = append(ruleNames, full)
		}
	}
	if len(ruleWords) > 0 {
		lines = append(lines, "Rules: "+strings.Join(ruleWords, ", "))
	}
	fields = append(fields, diag.JSONField{Key: "rules", Value: ruleNames})
	if ty.Adapted() {
		fields = append(fields, adapterFields(ty)...)
	}
	return &diag.ExplainPart{Lines: lines, Fields: fields}
}

// writtenOf says how a node of a type comes to be written, as a line and as data: by new, with
// the keys it must be given, by hand, as a heading with a field block, or by another tool.
// bondstone: REQ-RUL-035
func writtenOf(m *config.Model, t thing) (string, diag.Written) {
	ty := t.typ
	switch {
	case ty.Adapted():
		tool := toolName(ty)
		return fmt.Sprintf("Written: by %s; bondstone reads its files and changes none of them.", tool),
			diag.Written{By: "tool", Tool: tool}
	case ty.Kind == config.ItemType:
		return byHand(m, ty)
	}
	set := []string{}
	for _, name := range ty.FieldOrder {
		if f := ty.Fields[name]; f.Required && len(f.Default) == 0 {
			set = append(set, name)
		}
	}
	for _, lk := range m.LinksFrom(ty) {
		if lk.Min != nil && *lk.Min >= 1 {
			set = append(set, linkName(m, lk))
		}
	}
	command := "bondstone new " + t.name + " <title>"
	for _, key := range set {
		command += " --set " + key + "=<value>"
	}
	return fmt.Sprintf("Written: with %s; its fields and links are top-level keys of its frontmatter.", command),
		diag.Written{By: "new", Set: set}
}

// byHand says how an item is added by hand, and what the paragraph directly below its heading
// holds: its status, when its type has a lifecycle, then its fields and the links from it.
// bondstone: REQ-RUL-035
func byHand(m *config.Model, ty *config.Type) (string, diag.Written) {
	keys := append([]string(nil), ty.FieldOrder...)
	for _, lk := range m.LinksFrom(ty) {
		keys = append(keys, linkName(m, lk))
	}
	line := fmt.Sprintf("Written: by hand, as a heading %q in the section %s of a %s, with the id that bondstone context gives",
		ty.Heading.Text, ty.Section, ty.ItemOf.Text)
	named := "the keys " + andWords(keys) + ` as "key: value" lines`
	if lc := ty.Traits.Lifecycle; lc != nil {
		// A new one has one of the statuses under new, or else the first.
		allowed := lc.New
		if len(allowed) == 0 {
			allowed = []string{ty.FirstStatus()}
		}
		var statuses []string
		for _, s := range allowed {
			statuses = append(statuses, `"status: `+s+`"`)
		}
		line += "; the paragraph directly below it holds " + orWords(statuses)
		if len(keys) > 0 {
			line += ", and may hold " + named
		}
		if lc.Default != "" {
			line += ", and without it the status is " + lc.Default
		} else {
			line += "; an item without status is reported"
		}
		keys = append([]string{"status"}, keys...)
	} else if len(keys) > 0 {
		line += "; the paragraph directly below it may hold " + named
	}
	if keys == nil {
		keys = []string{}
	}
	return line + ".", diag.Written{By: "hand", Keys: keys}
}

// linkName names a link as explain lists it: short, unless more than one component declares it.
func linkName(m *config.Model, lk *config.Link) string {
	if len(m.Index["link"][lk.Name]) > 1 {
		return lk.QualifiedName()
	}
	return lk.Name
}

// toolName gives the name of the tool whose files a type of an adapter reads.
func toolName(ty *config.Type) string {
	if ty.Pack.Tool == nil {
		return ""
	}
	return ty.Pack.Tool.Name
}

// testedTexts gives the ranges of the tool's versions that its adapter was tried with, as
// written.
func testedTexts(ty *config.Type) []string {
	out := []string{}
	if ty.Pack.Tool != nil {
		for _, r := range ty.Pack.Tool.Tested {
			out = append(out, r.Text)
		}
	}
	return out
}

// adapterReading says where a type of an adapter reads the title, the status and the links of a
// tool's file: what its adapter says, and none where it says nothing.
// bondstone: REQ-RUL-021
func adapterReading(ty *config.Type) []string {
	r := ty.Reading
	title, status := "none", "none"
	switch {
	case r.TitleKey != "":
		title = "the frontmatter key " + r.TitleKey
	case r.TitlePattern != nil:
		title = fmt.Sprintf("the first group of %s in the first level-%d heading it matches", r.TitleText, r.TitleLevel)
	}
	switch {
	case len(ty.Traits.DerivedStatus) > 0:
		var parts []string
		for _, d := range ty.Traits.DerivedStatus {
			switch {
			case d.Exists != nil:
				parts = append(parts, fmt.Sprintf("%s when %s exists", d.Status, d.Exists.Text))
			case d.TasksDone != nil:
				parts = append(parts, fmt.Sprintf("%s when every task of %s is ticked", d.Status, d.TasksDone.Text))
			}
		}
		status = "derived: " + strings.Join(parts, "; ")
	case r.StatusKey != "":
		status = fmt.Sprintf("the frontmatter key %s, one of %s", r.StatusKey, strings.Join(ty.Statuses, ", "))
	}
	return []string{"Title: " + title, "Status: " + status}
}

// adapterLinks says where a type of an adapter reads the links of a tool's file.
// bondstone: REQ-RUL-021
func adapterLinks(ty *config.Type) string {
	switch r := ty.Reading; {
	case r.LinksInFront:
		return "Links: top-level keys of the frontmatter"
	case r.LinksKey != "":
		return "Links: the keys of the map under the frontmatter key " + r.LinksKey
	}
	return "Links: none"
}

// adapterTraitSentences says what a type of an adapter is besides where its status is read:
// when it is finished, and that it is indexed, and then where its links are read.
// bondstone: REQ-RUL-021
func adapterTraitSentences(ty *config.Type) []string {
	var sentences []string
	if ty.Traits.Finished != nil {
		sentences = append(sentences, "Finished when "+orWords(ty.Traits.Finished)+".")
	}
	if ty.Traits.Indexed {
		sentences = append(sentences, "Indexed.")
	}
	var lines []string
	if len(sentences) > 0 {
		lines = append(lines, strings.Join(sentences, " "))
	}
	return append(lines, adapterLinks(ty))
}

// adapterFields gives what the machine output adds for a type of an adapter: the tool, and
// the title, the status and the links as the adapter writes them, or null.
// bondstone: REQ-RUL-021
func adapterFields(ty *config.Type) []diag.JSONField {
	r := ty.Reading
	var title, status, links any
	switch {
	case r.TitleKey != "":
		title = diag.Object{{Key: "key", Value: r.TitleKey}}
	case r.TitlePattern != nil:
		title = diag.Object{{Key: "heading", Value: r.TitleLevel}, {Key: "pattern", Value: r.TitleText}}
	}
	if r.StatusKey != "" {
		status = diag.Object{{Key: "key", Value: r.StatusKey}}
	}
	switch {
	case r.LinksInFront:
		links = "frontmatter"
	case r.LinksKey != "":
		links = diag.Object{{Key: "key", Value: r.LinksKey}}
	}
	return []diag.JSONField{
		{Key: "tool", Value: diag.Object{{Key: "name", Value: toolName(ty)}, {Key: "tested", Value: testedTexts(ty)}}},
		{Key: "title", Value: title}, {Key: "status", Value: status}, {Key: "links", Value: links},
	}
}

func nilList(l []string) any {
	if len(l) == 0 {
		return nil
	}
	return l
}

func nilText(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nonNil(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// countWords says how many targets a link allows, or nothing when it is unbounded.
func countWords(lk *config.Link) string {
	switch {
	case lk.Min != nil && lk.Max != nil:
		return fmt.Sprintf("from %d to %d", *lk.Min, *lk.Max)
	case lk.Min != nil:
		return fmt.Sprintf("at least %d", *lk.Min)
	case lk.Max != nil:
		return fmt.Sprintf("at most %d", *lk.Max)
	}
	return ""
}

// rolesOf gives the roles that a type has, sorted.
func rolesOf(m *config.Model, t *config.Type) []string {
	var out []string
	for role, holders := range m.RoleHolders {
		for _, h := range holders {
			if h == t {
				out = append(out, role)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

// explainTraits says the statuses, steps and traits of a type, one line for the statuses, one
// for the steps, the default and one sentence for each of the other traits.
func explainTraits(t *config.Type) ([]string, diag.Object) {
	var lines, sentences []string
	traits := diag.Object{}
	tr := t.Traits
	if lc := tr.Lifecycle; lc != nil {
		s := "Statuses: " + strings.Join(lc.Statuses, ", ")
		if len(lc.New) > 0 {
			s += "; new ones " + orWords(lc.New)
		}
		lines = append(lines, s)
		var steps []string
		stepsJSON := diag.Object{}
		for _, from := range lc.Statuses {
			if to := lc.Steps[from]; len(to) > 0 {
				steps = append(steps, from+" to "+orWords(to))
				stepsJSON = append(stepsJSON, diag.JSONField{Key: from, Value: to})
			}
		}
		if len(steps) > 0 {
			lines = append(lines, "Steps: "+strings.Join(steps, "; "))
		}
		if lc.Default != "" {
			lines = append(lines, "Default status: "+lc.Default)
		}
		traits = append(traits, diag.JSONField{Key: "lifecycle", Value: diag.Object{{Key: "statuses", Value: lc.Statuses},
			{Key: "new", Value: nonNil(lc.New)}, {Key: "steps", Value: stepsJSON}, {Key: "default", Value: nilText(lc.Default)}}})
	}
	if len(tr.DerivedStatus) > 0 {
		var parts []string
		js := []any{}
		for _, d := range tr.DerivedStatus {
			switch {
			case d.Exists != nil:
				parts = append(parts, fmt.Sprintf("%s when %s exists", d.Status, d.Exists.Text))
				js = append(js, diag.Object{{Key: "status", Value: d.Status}, {Key: "exists", Value: d.Exists.Text}})
			case d.TasksDone != nil:
				parts = append(parts, fmt.Sprintf("%s when every task of %s is ticked", d.Status, d.TasksDone.Text))
				js = append(js, diag.Object{{Key: "status", Value: d.Status}, {Key: "tasks-done", Value: d.TasksDone.Text}})
			}
		}
		sentences = append(sentences, "Status derived: "+strings.Join(parts, "; ")+".")
		traits = append(traits, diag.JSONField{Key: "derived-status", Value: js})
	}
	if tr.Owned {
		sentences = append(sentences, "Owned.")
		traits = append(traits, diag.JSONField{Key: "owned", Value: true})
	}
	if im := tr.Immutable; im != nil {
		sentences = append(sentences, fmt.Sprintf("Immutable when %s, except %s.", orWords(im.Statuses), andWords(im.Fields)))
		traits = append(traits, diag.JSONField{Key: "immutable", Value: diag.Object{{Key: "statuses", Value: nonNil(im.Statuses)}, {Key: "fields", Value: nonNil(im.Fields)}}})
	}
	if sp := tr.Supersedable; sp != nil && sp.Link != nil {
		sentences = append(sentences, "Superseded through "+sp.Link.Text+".")
		traits = append(traits, diag.JSONField{Key: "supersedable", Value: diag.Object{{Key: "link", Value: sp.Link.Text}, {Key: "status", Value: sp.Status}}})
	}
	if ct := tr.CodeTraceable; ct != nil {
		var parts []string
		if len(ct.NeedsCode) > 0 {
			parts = append(parts, "Code needed while "+orWords(ct.NeedsCode))
		}
		if len(ct.Retired) > 0 {
			parts = append(parts, "retired when "+orWords(ct.Retired))
		}
		if len(parts) == 0 {
			parts = append(parts, "Code is traced")
		}
		sentences = append(sentences, strings.Join(parts, "; ")+".")
		traits = append(traits, diag.JSONField{Key: "code-traceable", Value: diag.Object{{Key: "needs-code", Value: nonNil(ct.NeedsCode)},
			{Key: "retired", Value: nonNil(ct.Retired)}, {Key: "severity", Value: nilText(ct.Severity)}}})
	}
	if tr.Finished != nil {
		sentences = append(sentences, "Finished when "+orWords(tr.Finished)+".")
		traits = append(traits, diag.JSONField{Key: "finished", Value: nonNil(tr.Finished)})
	}
	if tr.Indexed {
		sentences = append(sentences, "Indexed.")
		traits = append(traits, diag.JSONField{Key: "indexed", Value: true})
	}
	if len(sentences) > 0 {
		lines = append(lines, strings.Join(sentences, " "))
	}
	return lines, traits
}

// byComponent orders full names of rules as the reference lists them: those of packs, then of
// bridges, of adapters, of presets and of the profile, each by name.
func byComponent(m *config.Model, names []string) []string {
	rank := map[string]int{"pack": 0, "bridge": 1, "adapter": 2, "preset": 3, "profile": 4}
	out := append([]string(nil), names...)
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := rank[kindOf(m, m.RuleNamed(out[i]).Owner)], rank[kindOf(m, m.RuleNamed(out[j]).Owner)]
		if ri != rj {
			return ri < rj
		}
		return out[i] < out[j]
	})
	return out
}

// listed writes a heading and, below it, each entry on a line of its own indented by two
// spaces, since an entry's description may hold full stops and semicolons of its own; nothing
// when there is no entry.
func listed(heading string, entries []string) []string {
	if len(entries) == 0 {
		return nil
	}
	out := []string{heading}
	for _, e := range entries {
		out = append(out, "  "+e)
	}
	return out
}
