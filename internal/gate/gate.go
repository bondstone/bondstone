// Package gate turns what the checks found into what a command reports, in the order the
// requirements give: each diagnostic at the effective severity of its rule, then without what
// a valid waiver drops, then, for check, with the checks on the waivers themselves.
package gate

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
)

// Run is what a run knows besides the model.
type Run struct {
	Date  string          // the day of the run, YYYY-MM-DD
	Nodes map[string]bool // the ids of the graph's nodes; nil for profile check, which has no graph
	Files func(string) bool
}

// Result is what the gate made of the diagnostics of a run.
type Result struct {
	Kept    []diag.Diagnostic // what a command reports
	Dropped []diag.Diagnostic // what a valid waiver dropped, in the order found
	Waivers []Judged          // every waiver of the profile, in its order
}

// Judged is a waiver once judged.
type Judged struct {
	Waiver  config.Waiver
	State   State
	Dropped int // how many diagnostics it dropped
}

// Apply gives the diagnostics that a command reports.
func Apply(m *config.Model, diags []diag.Diagnostic, run Run) []diag.Diagnostic {
	return Judge(m, diags, run).Kept
}

// Judge gives what Apply gives, and what the waivers dropped and how each of them stands.
func Judge(m *config.Model, diags []diag.Diagnostic, run Run) Result {
	if m == nil {
		return Result{Kept: diags}
	}
	return applyWaivers(m, applySeverities(m, diags), run)
}

// applySeverities gives each diagnostic but config.invalid the effective severity of its
// rule or check, and drops what is ignored.
// bondstone: REQ-CFG-033
func applySeverities(m *config.Model, diags []diag.Diagnostic) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, d := range diags {
		if d.Rule != diag.ConfigInvalid {
			if sev, set := m.Severity(d.Rule); set {
				d.Severity = sev
			}
		}
		if d.Severity == diag.Ignore {
			continue
		}
		out = append(out, d)
	}
	return out
}

// State is how a waiver stands on the date of a run.
type State int

const (
	Invalid State = iota
	Expired
	InForce
)

type judged struct {
	w       config.Waiver
	state   State
	reasons []string
	dropped int
}

// applyWaivers judges each waiver, drops the diagnostics of each valid one that is in force,
// and, when the run knows the graph, reports the waivers that are invalid, expired or unused.
func applyWaivers(m *config.Model, diags []diag.Diagnostic, run Run) Result {
	ws := m.Profile.Waivers
	if len(ws) == 0 {
		return Result{Kept: diags}
	}
	var js []*judged
	seen := map[string]bool{}
	for _, w := range ws {
		j := &judged{w: w}
		j.reasons = judge(m, w, run, seen)
		switch {
		case len(j.reasons) > 0 || w.Broken:
			j.state = Invalid
		case w.Until < run.Date:
			j.state = Expired
		default:
			j.state = InForce
		}
		js = append(js, j)
	}
	// bondstone: REQ-CFG-036
	var out, gone []diag.Diagnostic
	for _, d := range diags {
		dropped := false
		for _, j := range js {
			if j.state != InForce || j.w.Rule != d.Rule || !covers(j.w, d) {
				continue
			}
			j.dropped++
			dropped = true
		}
		if dropped {
			gone = append(gone, d)
		} else {
			out = append(out, d)
		}
	}
	result := Result{Dropped: gone}
	for _, j := range js {
		result.Waivers = append(result.Waivers, Judged{Waiver: j.w, State: j.state, Dropped: j.dropped})
	}
	if run.Nodes == nil {
		result.Kept = out
		return result
	}
	// bondstone: REQ-CFG-037
	for _, j := range js {
		if j.w.Broken && len(j.reasons) == 0 {
			continue // reported as a configuration error already
		}
		switch {
		case j.state == Invalid:
			out = report(m, out, diag.WaiverInvalid, j, "the waiver is invalid: "+strings.Join(j.reasons, "; "))
		case j.state == Expired:
			out = report(m, out, diag.WaiverExpired, j, fmt.Sprintf("the waiver of %s %s expired on %s", j.w.Rule, targetWords(j.w), j.w.Until))
		// A diff rule is not set off by most changes, and a check of history runs only
		// against a base, so a waiver of either may rightly drop nothing.
		case j.dropped == 0 && !m.IsDiffRule(j.w.Rule) && !strings.HasPrefix(j.w.Rule, "history."):
			out = report(m, out, diag.WaiverUnused, j, fmt.Sprintf("the waiver of %s %s drops no violation", j.w.Rule, targetWords(j.w)))
		}
	}
	result.Kept = out
	return result
}

// covers tells whether a waiver's target holds the diagnostic.
func covers(w config.Waiver, d diag.Diagnostic) bool {
	switch {
	case w.All != nil && *w.All:
		return true
	case w.Node != "":
		return d.Node != nil && *d.Node == w.Node
	case w.File != "":
		return d.Place.File == w.File
	}
	return false
}

// judge says why a waiver is invalid, or gives nothing when it is valid.
// bondstone: REQ-CFG-035
func judge(m *config.Model, w config.Waiver, run Run, seen map[string]bool) []string {
	var why []string
	if w.Rule == "" {
		why = append(why, "it has no rule")
	}
	if w.Until == "" && !w.Broken {
		why = append(why, "it has no until date")
	}
	if strings.TrimSpace(w.Reason) == "" && !w.Broken {
		why = append(why, "it has no reason")
	}
	targets := 0
	if w.Node != "" {
		targets++
	}
	if w.File != "" {
		targets++
	}
	if w.All != nil && *w.All {
		targets++
	}
	if targets != 1 {
		why = append(why, "it names "+map[bool]string{true: "none", false: "more than one"}[targets == 0]+" of a node, a file and all: true; expected exactly one")
	}
	if w.Rule != "" {
		_, isCheck := diag.LookupCheck(w.Rule)
		switch {
		case knownCheck(w.Rule) != "":
			why = append(why, knownCheck(w.Rule))
		case w.Rule == diag.ConfigInvalid || strings.HasPrefix(w.Rule, "waiver."):
			why = append(why, fmt.Sprintf("%s is a check that no waiver covers", w.Rule))
		case w.Rule == diag.ExemptionMalformed:
			why = append(why, w.Rule+" is a check that no waiver covers, since a waiver would let a typo exempt a change")
		case !isCheck && !m.RuleInUse(w.Rule):
			if full := shortOf(m, w.Rule); full != "" {
				why = append(why, fmt.Sprintf("%s needs its full name %s", w.Rule, full))
			} else {
				why = append(why, fmt.Sprintf("%s is no rule in use and no built-in check", w.Rule))
			}
		default:
			if sev, locked := m.Locked(w.Rule); locked {
				why = append(why, fmt.Sprintf("%s is locked at %s, which no waiver covers", w.Rule, sev))
			}
		}
	}
	if run.Nodes != nil && w.Node != "" && !run.Nodes[w.Node] {
		why = append(why, fmt.Sprintf("%s is no node of the graph", w.Node))
	}
	if run.Files != nil && w.File != "" && !run.Files(w.File) {
		why = append(why, fmt.Sprintf("%s is no file of the repository", w.File))
	}
	if len(why) == 0 && w.Rule != "" {
		k := w.Rule + "\x00" + w.Node + "\x00" + w.File + "\x00" + fmt.Sprint(w.All != nil && *w.All)
		if seen[k] {
			why = append(why, "it repeats an earlier waiver of "+w.Rule+" "+targetWords(w))
		}
		seen[k] = true
	}
	return why
}

// knownCheck says why no waiver covers a check on known violations, or gives "" for every
// other rule.
// bondstone: REQ-CFG-035
func knownCheck(rule string) string {
	if rule != diag.KnownUnmatched && rule != diag.KnownAdded {
		return ""
	}
	return rule + " is a check on known violations, which no waiver covers, since a waiver would let the list grow or keep entries that match nothing"
}

// shortOf gives the full name of the rule in use that a short name stands for, or "".
func shortOf(m *config.Model, short string) string {
	if strings.Contains(short, "/") {
		return ""
	}
	names := m.RuleNames()
	var found []string
	for _, full := range names {
		if i := strings.LastIndex(full, "/"); i >= 0 && full[i+1:] == short {
			found = append(found, full)
		}
	}
	return strings.Join(found, " or ")
}

func targetWords(w config.Waiver) string {
	switch {
	case w.Node != "":
		return "on " + w.Node
	case w.File != "":
		return "in " + w.File
	}
	return "everywhere"
}

// report adds a check on a waiver, at the waiver's entry, on no node, with its rule as the
// detail, at its effective severity.
func report(m *config.Model, out []diag.Diagnostic, id string, j *judged, msg string) []diag.Diagnostic {
	c, _ := diag.LookupCheck(id)
	sev := c.Default
	if s, set := m.Severity(id); set {
		sev = s
	}
	if sev == diag.Ignore {
		return out
	}
	d := diag.Diagnostic{Rule: id, Severity: sev, Place: j.w.Place, Message: msg, Hint: c.Fix}
	if j.w.Rule != "" {
		rule := j.w.Rule
		d.Detail = &rule
	}
	return append(out, d)
}
