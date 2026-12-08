package diag

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// NewReport builds the report of a command that ran: its diagnostics sorted, counted, and
// the outcome they give. loaded is written only when there is no error.
func NewReport(command string, diags []Diagnostic, loaded *Counts) *Report {
	r := &Report{Command: command, Diagnostics: append([]Diagnostic(nil), diags...)}
	Sort(r.Diagnostics)
	r.Outcome = OK
	for _, d := range r.Diagnostics {
		switch d.Severity {
		case Error:
			r.Summary.Errors++
			r.Outcome = max(r.Outcome, outcomeOf(d))
		case Warn:
			r.Summary.Warnings++
		case Info:
			r.Summary.Infos++
		}
	}
	if r.Summary.Errors == 0 {
		r.Loaded = loaded
	}
	return r
}

// NewEnvReport builds the report of a command that could not run.
func NewEnvReport(command string, e *EnvError) *Report {
	return &Report{Command: command, Outcome: Environment, Error: e}
}

// outcomeOf gives the outcome that an error gives: a wrong configuration, or a violation.
// bondstone: REQ-OUT-004
func outcomeOf(d Diagnostic) Outcome {
	if strings.HasPrefix(d.Rule, "config.") {
		return Configuration
	}
	return Violations
}

// Sort orders diagnostics by file, line, column, rule and message, comparing bytes, with a
// place without a line before the lines of its file, so that the output does not depend on
// the order in which they were found.
// bondstone: REQ-OUT-001
func Sort(diags []Diagnostic) {
	sort.SliceStable(diags, func(i, j int) bool {
		a, b := diags[i], diags[j]
		if a.Place.File != b.Place.File {
			return a.Place.File < b.Place.File
		}
		if a.Place.Line != b.Place.Line {
			return a.Place.Line < b.Place.Line
		}
		if a.Place.Column != b.Place.Column {
			return a.Place.Column < b.Place.Column
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})
}

// WriteText writes a report for people: one line per diagnostic, what was loaded when there
// is no error, then the summary. Every line ends in LF.
// bondstone: REQ-OUT-001
func WriteText(w io.Writer, r *Report) error {
	var b strings.Builder
	for _, d := range r.Diagnostics {
		b.WriteString(d.Place.File)
		if d.Place.HasLine() {
			fmt.Fprintf(&b, ":%d:%d", d.Place.Line, d.Place.Column)
		}
		fmt.Fprintf(&b, ": %s %s: %s Hint: %s\n", d.Severity, d.Rule, d.Message, d.Hint)
	}
	if r.Loaded != nil {
		writeLoaded(&b, r.Loaded)
	}
	if r.Checked != nil {
		writeChecked(&b, r.Checked)
	}
	fmt.Fprintf(&b, "%s, %s\n", count(r.Summary.Errors, "error"), count(r.Summary.Warnings, "warning"))
	_, err := io.WriteString(w, b.String())
	return err
}

// writeLoaded says that the configuration is valid and what it holds.
// bondstone: REQ-CFG-028
func writeLoaded(b *strings.Builder, c *Counts) {
	fmt.Fprintf(b, "Configuration is valid: %s, %s, %s, %s, %s, %s.\n",
		count(c.Packs, "pack"), count(c.Bridges, "bridge"), count(c.Types, "type"),
		count(c.Links, "link"), count(c.Rules, "rule"), count(c.Views, "view"))
}

// writeChecked says how many documents and items were checked.
// bondstone: REQ-DOC-001
func writeChecked(b *strings.Builder, c *Checked) {
	fmt.Fprintf(b, "Checked %s and %s.\n", count(c.Documents, "document"), count(c.Items, "item"))
}

// WriteEnvText writes why a command could not run, for standard error.
// bondstone: REQ-OUT-003
func WriteEnvText(w io.Writer, e *EnvError) error {
	_, err := fmt.Fprintf(w, "bondstone: %s\nHint: %s\n", e.Message, e.Hint)
	return err
}

// count writes a number with its noun, singular for 1 and plural otherwise.
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
