package known

import (
	"fmt"
	"slices"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
)

// Matched is what matching the list with the violations of a run gives.
type Matched struct {
	// Diags are the diagnostics, each known one marked, with a known.unmatched for each entry
	// that matches nothing.
	Diags     []diag.Diagnostic
	Matched   []config.KnownEntry // the entries that a violation matches, in the order of the file
	Unmatched []Unmatched         // the others
}

// Unmatched is an entry that matches nothing, and why.
type Unmatched struct {
	Entry config.KnownEntry
	Why   string
}

// Apply marks each diagnostic that an entry of the list matches as known: info, whatever its
// severity, with the line of the entry. kept are the diagnostics that severities and waivers let
// through, and dropped those that waivers dropped.
// bondstone: REQ-ADO-008
func Apply(m *config.Model, kept, dropped []diag.Diagnostic) Matched {
	// The first entry of each key is the one that a violation matches.
	first := map[Key]int{}
	for i, e := range m.Known {
		if _, ok := first[EntryKey(e)]; !ok {
			first[EntryKey(e)] = i
		}
	}
	out := Matched{Diags: slices.Clone(kept)}
	used := map[int]bool{}
	for i := range out.Diags {
		d := &out.Diags[i]
		at, ok := first[DiagnosticKey(*d)]
		if !ok || m.NeverKnown(d.Rule) != "" {
			continue
		}
		used[at] = true
		d.Severity, d.Suppressed, d.Known = diag.Info, "known", m.Known[at].Place.Line
	}
	out.unmatched(m, first, used, dropped)
	return out
}

// unmatched sorts the entries into those that a violation matches and those that match nothing,
// and reports each of the latter, at its effective severity, with why it matches nothing.
// bondstone: REQ-ADO-010
func (out *Matched) unmatched(m *config.Model, first map[Key]int, used map[int]bool, dropped []diag.Diagnostic) {
	waived := map[Key]bool{}
	for _, d := range dropped {
		waived[DiagnosticKey(d)] = true
	}
	check, _ := diag.LookupCheck(diag.KnownUnmatched)
	severity := check.Default
	if s, set := m.Severity(diag.KnownUnmatched); set {
		severity = s
	}
	for i, e := range m.Known {
		if used[i] {
			out.Matched = append(out.Matched, e)
			continue
		}
		why := whyUnmatched(m, e, i, first, waived)
		out.Unmatched = append(out.Unmatched, Unmatched{Entry: e, Why: why})
		if severity == diag.Ignore {
			continue
		}
		entry := written(e)
		out.Diags = append(out.Diags, diag.Diagnostic{
			Rule: diag.KnownUnmatched, Severity: severity, Place: e.Place, Detail: &entry,
			Message: fmt.Sprintf("the known violation %s matches nothing, since %s", entry, why),
			Hint:    "Run bondstone baseline --prune, which removes the entries that match nothing.",
			Fix:     []string{"bondstone", "baseline", "--prune"},
		})
	}
}

// whyUnmatched gives the first reason that holds for an entry that matches nothing.
// bondstone: REQ-ADO-010
func whyUnmatched(m *config.Model, e config.KnownEntry, i int, first map[Key]int, waived map[Key]bool) string {
	_, check := diag.LookupCheck(e.Rule)
	at := first[EntryKey(e)]
	switch {
	case !check && !m.RuleInUse(e.Rule):
		return e.Rule + " is no rule in use and no built-in check"
	case m.NeverKnown(e.Rule) != "":
		return e.Rule + " may never be known"
	case at != i:
		return fmt.Sprintf("it repeats the entry on line %d", m.Known[at].Place.Line)
	case waived[EntryKey(e)]:
		return "a waiver drops the violation"
	}
	return "no such violation is reported any more"
}
