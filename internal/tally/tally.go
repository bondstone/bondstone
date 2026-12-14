// Package tally counts what bondstone report shows, from what a check gives.
package tally

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/known"
	"github.com/bondstone/bondstone/internal/rules"
)

// Checked is what a check of the repository gives that report counts.
type Checked struct {
	Model   *config.Model
	Graph   *documents.Graph
	Tagged  map[string]bool // the ids that a tag that covers code names
	Waivers []gate.Judged
	Known   known.Matched
	Diags   []diag.Diagnostic
	Based   bool     // the check compared with a base
	Commits []string // the commits of the change, in the order that exemptions list them
}

// Count counts what report shows, on the date of the run, listing the waivers that expire within
// days of it.
func Count(c Checked, date string, days int) diag.TallyPart {
	out := diag.TallyPart{
		Nodes:    nodes(c.Graph),
		Coverage: coverage(c.Model, c.Graph, c.Tagged),
		Waivers:  waivers(c.Waivers, date, days),
		Known:    knownEntries(c.Known),
	}
	if c.Based {
		out.Exemptions, out.Violations = exemptions(c.Model, c.Diags, c.Commits)
	}
	return out
}

// nodes counts the nodes of each type that has any, by the type's full name, and, for a type
// with a lifecycle, in each of its statuses, in their order.
// bondstone: REQ-REP-001
func nodes(g *documents.Graph) []diag.TypeCount {
	byType := map[*config.Type][]*documents.Node{}
	var types []*config.Type
	for _, n := range g.Nodes {
		if byType[n.Type] == nil {
			types = append(types, n.Type)
		}
		byType[n.Type] = append(byType[n.Type], n)
	}
	slices.SortFunc(types, byName)
	out := []diag.TypeCount{}
	for _, t := range types {
		count := diag.TypeCount{Type: t.QualifiedName(), Count: len(byType[t])}
		if lc := t.Traits.Lifecycle; lc != nil {
			count.Statuses = []diag.StatusCount{}
			for _, status := range lc.Statuses {
				each := diag.StatusCount{Status: status}
				for _, n := range byType[t] {
					if n.Status == status {
						each.Count++
					}
				}
				count.Statuses = append(count.Statuses, each)
			}
		}
		out = append(out, count)
	}
	return out
}

func byName(a, b *config.Type) int { return strings.Compare(a.QualifiedName(), b.QualifiedName()) }

// coverage counts, for each code-traceable type in use, the nodes that need code, those of them
// that a tag names, and that number in percent, rounded down.
// bondstone: REQ-REP-002
func coverage(m *config.Model, g *documents.Graph, tagged map[string]bool) []diag.CoverageCount {
	types := slices.DeleteFunc(m.Types(), func(t *config.Type) bool { return t.Traits.CodeTraceable == nil })
	slices.SortFunc(types, byName)
	out := []diag.CoverageCount{}
	for _, t := range types {
		each := diag.CoverageCount{Type: t.QualifiedName()}
		for _, n := range g.Nodes {
			if n.Type != t || n.ID == "" || !t.Traits.CodeTraceable.Needs(n.Status) {
				continue
			}
			each.NeedsCode++
			if tagged[n.ID] {
				each.Tagged++
			}
		}
		if each.NeedsCode > 0 {
			percent := each.Tagged * 100 / each.NeedsCode
			each.Percent = &percent
		}
		out = append(out, each)
	}
	return out
}

// waivers counts the waivers by state, and lists those in force that expire within days of the
// date, in the order of their until and then of the profile.
// bondstone: REQ-REP-003
func waivers(judged []gate.Judged, date string, days int) diag.WaiverCounts {
	out := diag.WaiverCounts{Days: days, Expiring: []diag.ExpiringWaiver{}}
	for _, j := range judged {
		switch j.State {
		case gate.Invalid:
			out.Invalid++
			continue
		case gate.Expired:
			out.Expired++
			continue
		}
		out.Holding++
		if j.Dropped == 0 {
			out.Unused++
		}
		if within(date, j.Waiver.Until, days) {
			w := j.Waiver
			e := diag.ExpiringWaiver{Rule: w.Rule, Until: w.Until}
			switch {
			case w.Node != "":
				e.Node = &w.Node
			case w.File != "":
				e.File = &w.File
			default:
				e.All = w.All
			}
			out.Expiring = append(out.Expiring, e)
		}
	}
	slices.SortStableFunc(out.Expiring, func(a, b diag.ExpiringWaiver) int { return cmp.Compare(a.Until, b.Until) })
	return out
}

// within tells whether until is no more than days after date.
// bondstone: REQ-REP-003
func within(date, until string, days int) bool {
	from, errFrom := time.Parse("2006-01-02", date)
	to, errTo := time.Parse("2006-01-02", until)
	return errFrom == nil && errTo == nil && int(to.Sub(from)/(24*time.Hour)) <= days
}

// knownEntries counts the entries of the list of known violations, and the matched ones by rule.
// bondstone: REQ-REP-004
func knownEntries(matched known.Matched) diag.KnownCounts {
	out := diag.KnownCounts{Matched: len(matched.Matched), Unmatched: len(matched.Unmatched), Rules: []diag.RuleCount{}}
	out.Entries = out.Matched + out.Unmatched
	by := map[string]int{}
	for _, e := range matched.Matched {
		by[e.Rule]++
	}
	for rule, n := range by {
		out.Rules = append(out.Rules, diag.RuleCount{Rule: rule, Count: n})
	}
	slices.SortFunc(out.Rules, func(a, b diag.RuleCount) int { return cmp.Compare(a.Rule, b.Rule) })
	return out
}

// exemptions counts the exempted violations by the key of their trailers, each key with the
// commits that carry one, in the order of the change, the next commit last, and gives how many
// violations are exempted.
// bondstone: REQ-REP-004
func exemptions(m *config.Model, diags []diag.Diagnostic, order []string) ([]diag.KeyCount, int) {
	count := map[string]int{}
	carried := map[string]map[string]bool{} // key → commit, "" for the next one
	total := 0
	for _, d := range diags {
		if d.Suppressed != "exempted" {
			continue
		}
		key := rules.ExemptKey(m, d)
		if carried[key] == nil {
			carried[key] = map[string]bool{}
		}
		total++
		count[key]++
		for _, e := range d.Exemptions {
			carried[key][e.Commit] = true
		}
	}
	out := []diag.KeyCount{}
	for key, n := range count {
		each := diag.KeyCount{Key: key, Count: n, Commits: []*string{}}
		for _, commit := range order {
			if carried[key][commit] {
				each.Commits = append(each.Commits, &commit)
			}
		}
		if carried[key][""] {
			each.Commits = append(each.Commits, nil)
		}
		out = append(out, each)
	}
	slices.SortFunc(out, func(a, b diag.KeyCount) int { return cmp.Compare(a.Key, b.Key) })
	return out, total
}
