package diag

import (
	"fmt"
	"strings"
)

// writeTally writes what report counts, one section per kind of count, after the base that the
// change was compared with.
// bondstone: REQ-REP-005
func writeTally(b *strings.Builder, r *Report) {
	for _, d := range r.Diagnostics {
		b.WriteString(Line(d))
	}
	if r.Base != nil {
		writeBase(b, r.Base)
	}
	t := r.Tally
	writeNodeCounts(b, t.Nodes)
	writeCoverage(b, t.Coverage)
	writeWaiverCounts(b, t.Waivers)
	writeKnownCounts(b, t.Known)
	writeExemptionCounts(b, t, r.Base != nil)
}

// writeNodeCounts writes the nodes of each type, by status in the order of its lifecycle.
// bondstone: REQ-REP-001
func writeNodeCounts(b *strings.Builder, types []TypeCount) {
	if len(types) == 0 {
		b.WriteString("Nodes: none\n")
		return
	}
	b.WriteString("Nodes:\n")
	for _, t := range types {
		fmt.Fprintf(b, "  %s: %d", t.Type, t.Count)
		if len(t.Statuses) > 0 {
			each := make([]string, len(t.Statuses))
			for i, s := range t.Statuses {
				each[i] = fmt.Sprintf("%s %d", s.Status, s.Count)
			}
			b.WriteString(" (" + strings.Join(each, ", ") + ")")
		}
		b.WriteString("\n")
	}
}

// writeCoverage writes, for each code-traceable type, how many of the nodes that need code are
// tagged.
// bondstone: REQ-REP-002
func writeCoverage(b *strings.Builder, types []CoverageCount) {
	if len(types) == 0 {
		b.WriteString("Code coverage: none\n")
		return
	}
	b.WriteString("Code coverage:\n")
	for _, c := range types {
		fmt.Fprintf(b, "  %s: %d of %d that need code tagged", c.Type, c.Tagged, c.NeedsCode)
		if c.Percent != nil {
			fmt.Fprintf(b, ", %d%%", *c.Percent)
		}
		b.WriteString("\n")
	}
}

// writeWaiverCounts writes the waivers by state, and each that expires within the days.
// bondstone: REQ-REP-003
func writeWaiverCounts(b *strings.Builder, w WaiverCounts) {
	if w.Holding == 0 && w.Expired == 0 && w.Invalid == 0 {
		b.WriteString("Waivers: none\n")
		return
	}
	fmt.Fprintf(b, "Waivers: %d holding, %d of them dropping nothing, %d expiring within %s; %d expired; %d invalid\n",
		w.Holding, w.Unused, len(w.Expiring), count(w.Days, "day"), w.Expired, w.Invalid)
	for _, e := range w.Expiring {
		target := "on everything"
		switch {
		case e.Node != nil:
			target = "on node " + *e.Node
		case e.File != nil:
			target = "in file " + *e.File
		}
		fmt.Fprintf(b, "  %s %s until %s\n", e.Rule, target, e.Until)
	}
}

// writeKnownCounts writes the entries of the list of known violations, those matched by rule.
// bondstone: REQ-REP-004
func writeKnownCounts(b *strings.Builder, k KnownCounts) {
	if k.Entries == 0 {
		b.WriteString("Known violations: none\n")
		return
	}
	entries := "entries"
	if k.Entries == 1 {
		entries = "entry"
	}
	fmt.Fprintf(b, "Known violations: %d %s, %d matched, %d matching nothing\n", k.Entries, entries, k.Matched, k.Unmatched)
	for _, r := range k.Rules {
		fmt.Fprintf(b, "  %s: %d\n", r.Rule, r.Count)
	}
}

// writeExemptionCounts writes the violations that trailers exempt, by key and commit.
// bondstone: REQ-REP-004
func writeExemptionCounts(b *strings.Builder, t *TallyPart, based bool) {
	if !based {
		b.WriteString("Exemptions: none counted without --base\n")
		return
	}
	fmt.Fprintf(b, "Exemptions: %s exempted\n", count(t.Violations, "violation"))
	for _, k := range t.Exemptions {
		fmt.Fprintf(b, "  %s: %d, by ", k.Key, k.Count)
		var commits []string
		next := false
		for _, c := range k.Commits {
			if c == nil {
				next = true
				continue
			}
			commits = append(commits, (*c)[:min(12, len(*c))])
		}
		var each []string
		if len(commits) > 0 {
			each = append(each, "commits "+strings.Join(commits, ", "))
		}
		if next {
			each = append(each, "next commit")
		}
		b.WriteString(strings.Join(each, ", ") + "\n")
	}
}

// jsonTally holds the key report of report.
type jsonTally struct {
	Report *TallyPart `json:"report"`
}

// tallyJSON adds report, the counts, only while the configuration is valid.
// bondstone: REQ-REP-005
func tallyJSON(out *jsonReport, r *Report) {
	if r.Command == "report" && r.Tally != nil {
		out.jsonTally = &jsonTally{Report: r.Tally}
	}
}
