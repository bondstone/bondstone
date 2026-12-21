package config

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Requirement is what a rule asks: one key, its value and the settings of that key, kept as
// typed fields; no raw YAML outlives loading.
type Requirement struct {
	Asks    string
	Place   text.Place
	Written string // the requirement as flow YAML
	Subject string // the requirement as messages name it
	// Places of the keys, for messages about parts that do not fit.
	Places map[string]text.Place

	Link     *LinkRef  // link and linked
	All      *Selector // link: every target must match
	Where    *Selector // link and items: only those that match count
	Select   *Selector // changed, traced and exists: what they count; linked: which changed nodes
	Min, Max int       // link, items, changed, traced and exists: 1 unless given, and -1 unless given
	HasMin   bool
	HasMax   bool

	Field    string         // field, and file with field
	Section  string         // section, and text with section
	Text     *regexp.Regexp // text, compiled with (?m)
	TextSrc  string         // text as written
	Items    *NameRef       // items
	Document *Selector      // document
	Tagged   bool           // tagged
	File     string         // file
	Key      []string       // file
	Value    *string        // file with value
	Any      []Requirement  // any

	Path string   // existence rule: the path of the document
	Type *NameRef // existence rule: its type, when given

	hasKey, keyBroken bool // file: key was written, and could not be read
}

// LinkRef is a link or an inverse that a requirement names, and what the name resolved to.
type LinkRef struct {
	Text     string
	Place    text.Place
	Links    []*Link // the links of that name
	Inverses []*Link // the links whose inverse has that name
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
	r := Requirement{Asks: primary, Place: n.Place, Written: yamlx.Flow(n), Subject: subject,
		Min: 1, Max: -1, Places: map[string]text.Place{}}
	for _, k := range keys {
		r.Places[k] = m.Key(k).Place
	}
	l.requirementValues(m, &r, subject, kind)
	l.fits(&r, kind)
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

// requirementValues reads the value of what a requirement asks and of its settings, and keeps
// them as the typed fields of the requirement.
// bondstone: REQ-CFG-022
func (l *loader) requirementValues(m *yamlx.Map, r *Requirement, subject, kind string) {
	v := m.Get(r.Asks)
	in := func(k string) string { return yamlx.In(k, subject) }
	count := func(k string) (int, bool) {
		n := m.Get(k)
		if n == nil {
			return 0, false
		}
		i, ok := l.r.Int(n, in(k))
		if ok && i < 0 {
			l.r.Expected(n, in(k), "a decimal integer of 0 or more", true)
			return 0, false
		}
		return i, ok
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
			r.Link = l.useLink(v, s, in("link"))
		}
		if m.Has("all") && (m.Has("where") || m.Has("min") || m.Has("max")) {
			l.sink.Invalid(m.Key("all").Place, diag.ProblemRequirement,
				"%s has all together with where, min or max; expected all, or where with min and max", subject)
		}
		if n := m.Get("all"); n != nil {
			r.All = l.selector(n, in("all"), diff)
		}
		if n := m.Get("where"); n != nil {
			r.Where = l.selector(n, in("where"), diff)
		}
		r.minMax(count)
	case kind == "node" && r.Asks == "field":
		if s, ok := l.r.NonEmptyText(v, in("field")); ok {
			r.Field = s
			l.use(useField, v, s, in("field"), l.ruleTypes)
		}
	case kind == "node" && r.Asks == "section":
		r.Section, _ = l.r.NonEmptyText(v, in(r.Asks))
	case kind == "node" && r.Asks == "text":
		if s, ok := l.r.Text(v, in("text")); ok {
			r.TextSrc = s
			if l.regex(v, s, in("text")) {
				r.Text, _ = regexp.Compile("(?m)" + s)
			}
		}
		if n := m.Get("section"); n != nil {
			r.Section, _ = l.r.NonEmptyText(n, in("section"))
		}
	case kind == "node" && r.Asks == "items":
		if s, ok := l.r.NonEmptyText(v, in("items")); ok {
			r.Items = l.use(useItemType, v, s, in("items"), nil)
		}
		if n := m.Get("where"); n != nil {
			r.Where = l.selector(n, in("where"), diff)
		}
		r.minMax(count)
	case kind == "node" && r.Asks == "document":
		r.Document = l.selector(v, in("document"), diff)
	case kind == "node" && r.Asks == "tagged":
		r.Tagged, _ = l.r.Bool(v, in("tagged"))
	case kind == "node" && r.Asks == "file":
		if p, ok := l.path(v, in("file")); ok {
			r.File = p.Text
		}
		if n := m.Get("key"); n != nil {
			r.hasKey = true
			items, ok := l.r.List(n, in("key"), "keys")
			r.keyBroken = !ok
			for _, it := range items {
				if k, ok := l.r.NonEmptyText(it, in("key")); ok {
					r.Key = append(r.Key, k)
				}
			}
		}
		switch {
		case m.Has("field") && m.Has("value"):
			l.sink.Invalid(m.Key("value").Place, diag.ProblemRequirement, "%s has both field and value; expected one of them", subject)
		case !m.Has("field") && !m.Has("value"):
			l.sink.Invalid(m.Key("file").Place, diag.ProblemRequirement, "%s has neither field nor value; expected one of them", subject)
		case m.Has("field"):
			r.Field, _ = l.r.NonEmptyText(m.Get("field"), in("field"))
		default:
			if s, ok := l.r.Text(m.Get("value"), in("value")); ok {
				r.Value = &s
			}
		}
	case kind == "exists" && r.Asks == "document":
		if p, ok := l.path(v, in("document")); ok {
			r.Path = p.Text
		}
		if n := m.Get("type"); n != nil {
			if s, ok := l.r.NonEmptyText(n, in("type")); ok {
				r.Type = l.use(useDocType, n, s, in("type"), nil)
			}
		}
	case kind == "diff" && r.Asks == "linked":
		lm, _ := l.r.Map(v, in("linked"), []string{"select", "link"}, []string{"select", "link"})
		if n := lm.Get("select"); n != nil {
			r.Select = l.selector(n, yamlx.In("select", in("linked")), true)
		}
		if n := lm.Get("link"); n != nil {
			if s, ok := l.r.NonEmptyText(n, yamlx.In("link", in("linked"))); ok {
				r.Link = l.useLink(n, s, yamlx.In("link", in("linked")))
			}
		}
	case kind == "diff":
		r.Select = l.selector(v, in(r.Asks), true)
		r.minMax(count)
	}
}

// minMax reads min and max, which default to 1 and to none.
func (r *Requirement) minMax(count func(string) (int, bool)) {
	if i, ok := count("min"); ok {
		r.Min, r.HasMin = i, true
	}
	if i, ok := count("max"); ok {
		r.Max, r.HasMax = i, true
	}
}

// useLink records a link or an inverse that a requirement names, resolved with the other names.
func (l *loader) useLink(n *yamlx.Node, name, subject string) *LinkRef {
	ref := &LinkRef{Text: name, Place: n.Place}
	owner := l.cur
	if owner != nil && owner.Kind == PresetKind {
		owner = nil
	}
	l.uses = append(l.uses, nameUse{kind: useLink, ref: &NameRef{Text: name, Place: n.Place}, subject: subject, owner: owner, link: ref})
	return ref
}

// fits reports each part of a requirement that no node or file could satisfy, as it was
// written: a min above a max, a file without a key or with an extension that is none of a
// structured file's, a path with a placeholder or a brace that is none of {dir} and {stem}, and
// a document with a type at a path that is no Markdown.
// bondstone: REQ-CFG-040
func (l *loader) fits(r *Requirement, kind string) {
	switch {
	case r.Asks == "link" && r.All == nil, r.Asks == "items", kind == "diff" && (r.Asks == "changed" || r.Asks == "exists"):
		switch {
		case r.HasMax && !r.HasMin && r.Max < r.Min:
			l.sink.Invalid(r.Places["max"], diag.ProblemFit,
				"%s has max %d and no min, which is 1 unless given; expected max at least 1, or min: 0, which allows none", r.Subject, r.Max)
		case r.HasMax && r.HasMin && r.Min > r.Max:
			l.sink.Invalid(r.Places["min"], diag.ProblemFit,
				"%s has min %d above max %d; expected min at most max", r.Subject, r.Min, r.Max)
		}
	case kind == "node" && r.Asks == "file":
		l.fitsFile(r)
	case kind == "exists" && r.Asks == "document":
		l.fitsPath(r, "document", r.Path)
		if r.Type != nil && r.Path != "" && !strings.HasSuffix(r.Path, ".md") {
			l.sink.Invalid(r.Places["document"], diag.ProblemFit,
				"%q in %s is %q, which does not end in .md; expected the path of a document, since it has a type", "document", r.Subject, r.Path)
		}
	}
}

// fitsFile checks the key and the path of a file requirement.
func (l *loader) fitsFile(r *Requirement) {
	if _, ok := r.Places["file"]; !ok {
		return
	}
	switch {
	case !r.hasKey:
		l.sink.Invalid(r.Places["file"], diag.ProblemFit, "%s has no key; expected key, the list of map keys to follow in the file", r.Subject)
	case r.keyBroken:
	case len(r.Key) == 0:
		l.sink.Invalid(r.Places["key"], diag.ProblemFit, "%q in %s is empty; expected at least one map key", "key", r.Subject)
	}
	if r.File == "" {
		return
	}
	if p := strings.ToLower(r.File); !strings.HasSuffix(p, ".json") && !strings.HasSuffix(p, ".yaml") && !strings.HasSuffix(p, ".yml") && !strings.HasSuffix(p, ".toml") {
		l.sink.Invalid(r.Places["file"], diag.ProblemFit,
			"%q in %s is %q, which ends in none of .json, .yaml, .yml and .toml; expected a path that ends in one of them", "file", r.Subject, r.File)
	}
	l.fitsPath(r, "file", r.File)
}

var braceRe = regexp.MustCompile(`\{[^{}]*\}`)

// fitsPath checks that a path holds no placeholder but {dir} and {stem}, and no brace that
// closes or opens none.
func (l *loader) fitsPath(r *Requirement, what, p string) {
	at := r.Places[what]
	for _, m := range braceRe.FindAllString(p, -1) {
		if m != "{dir}" && m != "{stem}" {
			l.sink.Invalid(at, diag.ProblemFit, "%q in %s holds the placeholder %s; expected no placeholders but {dir} and {stem}", what, r.Subject, m)
			return
		}
	}
	rest := braceRe.ReplaceAllString(p, "")
	for _, b := range []struct{ c, which, other string }{{"{", "opening", "closes"}, {"}", "closing", "opens"}} {
		if strings.Contains(rest, b.c) {
			l.sink.Invalid(at, diag.ProblemFit, "%q in %s is %q, whose %s brace %s none; expected braces only around {dir} and {stem}",
				what, r.Subject, p, b.which, b.other)
			return
		}
	}
}

// fitsNames checks, once the names in a rule are resolved, that a requirement asks what the
// nodes that the rule selects can give: the document of an item, and items that a type holds.
// A requirement in an any is judged against the same select.
// bondstone: REQ-CFG-040
func (l *loader) fitsNames(r *Rule) {
	if r.Kind == "diff" {
		for i := range r.Require {
			l.fitsTraced(&r.Require[i])
		}
		return
	}
	if r.Kind != "node" || r.Select == nil {
		return
	}
	var types []*Type
	for _, ref := range r.Select.TypeRefs {
		t := ref.target()
		if t == nil {
			return // a name that did not resolve is reported, and nothing follows from it
		}
		types = append(types, t)
	}
	var judge func(req *Requirement)
	judge = func(req *Requirement) {
		switch req.Asks {
		case "document":
			var bad bool
			for _, t := range types {
				bad = bad || t.Kind != ItemType
			}
			if len(types) == 0 || bad {
				what := "nodes of any type"
				if len(types) > 0 {
					what = "the types " + typeNames(types)
				}
				l.sink.Invalid(req.Places["document"], diag.ProblemFit,
					"%s asks for the document of the node, and the rule %s selects %s; expected a select whose type names only item types, since only an item has a document",
					req.Subject, r.FullName(), what)
			}
		case "items":
			it := req.Items.target()
			if it == nil || it.ItemOf == nil || it.ItemOf.target() == nil || len(types) == 0 {
				return
			}
			holder := it.ItemOf.target()
			for _, t := range types {
				if t == holder {
					return
				}
			}
			l.sink.Invalid(req.Places["items"], diag.ProblemFit,
				"%s asks for items of %s, which are items of %s, and the rule %s selects only %s; expected items that one of those types holds",
				req.Subject, req.Items.Text, holder.Name, r.FullName(), typeNames(types))
		case "any":
			for i := range req.Any {
				judge(&req.Any[i])
			}
		}
	}
	for i := range r.Require {
		judge(&r.Require[i])
	}
}

// fitsTraced reports a traced requirement whose selector names only item types, in an any too:
// a traced item stands for its document, so no item is ever traced.
// bondstone: REQ-CFG-040
func (l *loader) fitsTraced(req *Requirement) {
	for i := range req.Any {
		l.fitsTraced(&req.Any[i])
	}
	if req.Asks != "traced" || req.Select == nil || len(req.Select.TypeRefs) == 0 {
		return
	}
	var types []*Type
	for _, ref := range req.Select.TypeRefs {
		t := ref.target()
		if t == nil || t.Kind != ItemType {
			return
		}
		types = append(types, t)
	}
	l.sink.Invalid(req.Places["traced"], diag.ProblemFit,
		"%s traces %s, which are item types; expected a document type, since a traced item stands for its document",
		req.Subject, typeNames(types))
}

func typeNames(types []*Type) string {
	var names []string
	for _, t := range types {
		names = append(names, t.Name)
	}
	return strings.Join(names, ", ")
}
