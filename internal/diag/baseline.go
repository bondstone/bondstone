package diag

import (
	"fmt"
	"strings"
)

// writeBaseline writes what baseline did: what it could not record, the file it changed, one
// sentence, and the summary of the diagnostics listed. While the configuration is wrong, it
// writes its problems and the summary alone.
// bondstone: REQ-ADO-005
func writeBaseline(b *strings.Builder, r *Report) {
	p := r.Baseline
	for _, d := range r.Diagnostics {
		b.WriteString(Line(d))
	}
	for _, c := range p.Changes {
		fmt.Fprintf(b, "%s %s\n", c.Action, c.File)
	}
	switch {
	case p.Known != nil && p.Pruned:
		b.WriteString(prunedLine(p.Known))
	case p.Known != nil:
		b.WriteString(recordedLine(p.Known))
	case p.Adopted != "":
		b.WriteString(adoptedLine(p.Adopted))
	}
	writeSummary(b, r.Summary)
}

// recordedLine says how many entries the list holds now, how many of them are new, and what
// could not be recorded.
// bondstone: REQ-ADO-005
func recordedLine(c *BaselineCounts) string {
	left := fmt.Sprintf("%s and %s could not be recorded.\n", count(c.Unrecorded.Errors, "error"), count(c.Unrecorded.Warnings, "warning"))
	if c.Written == 0 {
		return "Recorded no known violation; " + left
	}
	return fmt.Sprintf("Recorded %s, %d of them new; %s", count(c.Written, "known violation"), c.New, left)
}

// prunedLine says how many entries were removed and how many are left.
// bondstone: REQ-ADO-011
func prunedLine(c *BaselineCounts) string {
	left := fmt.Sprintf("%d are left.\n", c.Written)
	if c.Written == 1 {
		left = "1 is left.\n"
	}
	switch c.Removed {
	case 0:
		return "Removed no known violation; " + left
	case 1:
		return "Removed 1 known violation that matches nothing; " + left
	}
	return fmt.Sprintf("Removed %d known violations that match nothing; %s", c.Removed, left)
}

// adoptedLine names the adoption commit that was recorded.
// bondstone: REQ-ADO-001
func adoptedLine(commit string) string {
	return "Recorded the adoption commit " + commit + " in .bondstone/profile.yaml.\n"
}

// jsonBaseline holds the keys of baseline after changes.
type jsonBaseline struct {
	Known   *BaselineCounts `json:"known"`
	Adopted *jsonAdopted    `json:"adopted"`
}

type jsonAdopted struct {
	Commit string `json:"commit"`
}

// baselineJSON adds the keys of baseline: changes, known, adopted and refused.
// bondstone: REQ-ADO-005
func baselineJSON(out *jsonReport, p *BaselinePart) {
	changes := []jsonEditChange{}
	for _, c := range p.Changes {
		changes = append(changes, jsonEditChange{Action: c.Action, File: c.File, Nodes: []string{}})
	}
	out.jsonChanges = &jsonChanges{Changes: changes}
	out.jsonBaseline = &jsonBaseline{Known: p.Known}
	adoptedJSON(out.jsonBaseline, p)
	var refused *jsonError
	if p.Refused != nil {
		refused = &jsonError{Message: p.Refused.Message, Hint: p.Refused.Hint}
	}
	out.Refusal = refused
}

// adoptedJSON gives adopted, the recorded adoption commit, or null.
// bondstone: REQ-ADO-001
func adoptedJSON(j *jsonBaseline, p *BaselinePart) {
	if p.Adopted != "" {
		j.Adopted = &jsonAdopted{Commit: p.Adopted}
	}
}
