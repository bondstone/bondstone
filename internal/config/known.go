package config

import (
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// KnownPath is the path of the list of known violations.
var KnownPath = configPath("known.yaml")

// ResetKey is the trailer key that resets the list of known violations.
const ResetKey = knownViolationsKey

// KnownEntry is one entry of the list of known violations: a rule, the node the violation lies
// on or else its file, and its detail.
type KnownEntry struct {
	Rule       string
	Node, File string     // exactly one is not empty
	Detail     *string    // nil without one
	Place      text.Place // where the entry starts, as EntryPlace gives it
}

// ReadKnown reads the list of known violations of a repository, the working tree or a commit,
// with the reader of the rest of the configuration, and gives what it found wrong. A list that
// is not there holds no entry.
// bondstone: REQ-ADO-007
func ReadKnown(r *repo.Repo) ([]KnownEntry, []diag.Diagnostic) {
	l := &loader{repo: r}
	l.setSink(&diag.Sink{})
	entries := l.readKnown()
	return entries, l.sink.Diagnostics()
}

// ReadPins reads the pins of a repository, the working tree or a commit; those that cannot be
// read are left out.
func ReadPins(r *repo.Repo) []pins.Pin {
	l := &loader{repo: r, m: &Model{}}
	l.setSink(&diag.Sink{})
	l.readPins()
	return l.m.Pins
}

// readKnown reads the list: a map with only known, a list of entries, each with rule, exactly one
// of node and file, and optionally detail. An entry with a problem is reported and left out.
// bondstone: REQ-ADO-007
func (l *loader) readKnown() []KnownEntry {
	// A list that baseline deleted is listed until the deletion is staged.
	if !l.repo.Present(KnownPath) {
		return nil
	}
	doc, st := l.doc(KnownPath)
	if st != fileRead {
		return nil
	}
	where := "the list of known violations"
	root, _ := l.r.Map(doc.Root, where, []string{"known"}, []string{"known"})
	items, ok := l.r.List(root.Get("known"), yamlx.In("known", where), "entries with rule, node or file, and detail")
	if !ok {
		return nil
	}
	var out []KnownEntry
	for _, it := range items {
		before := l.sink.Errors()
		ew := "an entry of " + where
		m, _ := l.r.Map(it, ew, []string{"rule", "node", "file", "detail"}, []string{"rule"})
		if m == nil {
			continue
		}
		e := KnownEntry{Place: EntryPlace(doc, it)}
		if n := m.Get("rule"); n != nil {
			e.Rule, _ = l.r.NonEmptyText(n, yamlx.In("rule", ew))
		}
		if n := m.Get("node"); n != nil {
			e.Node, _ = l.r.NonEmptyText(n, yamlx.In("node", ew))
		}
		if n := m.Get("file"); n != nil {
			e.File, _ = l.r.NonEmptyText(n, yamlx.In("file", ew))
		}
		if n := m.Get("detail"); n != nil {
			if detail, ok := l.r.Text(n, yamlx.In("detail", ew)); ok {
				e.Detail = &detail
			}
		}
		// An entry with an unknown key may have meant it as its target, so only the key is said.
		unknownKey := slices.ContainsFunc(it.Pairs, func(p yamlx.Pair) bool { return !m.Has(p.Key.Text) })
		switch {
		case m.Has("node") && m.Has("file"):
			l.sink.Invalid(e.Place, diag.ProblemWrongValue, "%s has both node and file; expected exactly one of them", ew)
		case !m.Has("node") && !m.Has("file") && !unknownKey:
			l.sink.Invalid(e.Place, diag.ProblemMissingKey, "%s has neither node nor file; expected exactly one of them", ew)
		}
		if l.sink.Errors() == before {
			out = append(out, e)
		}
	}
	return out
}

// EntryPlace gives where an entry of the list starts: the - of a block list, else its first
// character.
// bondstone: REQ-ADO-010
func EntryPlace(doc *yamlx.Doc, entry *yamlx.Node) text.Place { return entryPlace(doc, entry) }

// areasNeverKnown are the areas of the built-in checks whose violations are never known.
var areasNeverKnown = []string{"config", "history", "exemption", "view", "waiver", "known"}

// NeverKnown says why the violations of a rule or a built-in check may never be known:
// "declaration" for a rule declared with known: false, "preset <name>" for one that a preset
// locks with {known: false}, and "kind" for a diff rule and for a check of the areas whose
// violations must always be seen. It gives "" when they may be known.
// bondstone: REQ-ADO-009
func (m *Model) NeverKnown(name string) string {
	rule := m.RuleNamed(name)
	if rule != nil && rule.Kind == "diff" {
		return "kind"
	}
	if _, check := diag.LookupCheck(name); check {
		if area, _, _ := strings.Cut(name, "."); slices.Contains(areasNeverKnown, area) {
			return "kind"
		}
	}
	if rule != nil && rule.Known != nil && !*rule.Known {
		return "declaration"
	}
	if m.sev != nil {
		if st := m.sev.byName[name]; st != nil && st.unknown != "" {
			return "preset " + st.unknown
		}
	}
	return ""
}
