package diag

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/bondstone/bondstone/internal/pins"
)

// NewReport builds the report of a command that ran: its diagnostics sorted, counted, and
// the outcome they give. loaded is written only when there is no error. With strict, a
// warning raises the outcome to at least violations; an info never does.
func NewReport(command string, diags []Diagnostic, loaded *Counts, strict bool) *Report {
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
			// bondstone: REQ-OUT-006
			if strict {
				r.Outcome = max(r.Outcome, Violations)
			}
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
	if r.Graph != nil {
		writeGraph(&b, r)
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Context != nil {
		writeContextText(&b, r)
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Packs != nil {
		writePacks(&b, r.Packs)
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Update != nil && r.Outcome == OK {
		writeUpdate(&b, r.Update)
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Baseline != nil {
		writeBaseline(&b, r)
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Tally != nil {
		writeTally(&b, r)
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Gen != nil {
		writeGen(&b, r)
		_, err := io.WriteString(w, b.String())
		return err
	}
	for _, d := range r.Diagnostics {
		b.WriteString(Line(d))
	}
	if r.Rules != nil {
		writeRules(&b, r.Rules)
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Explained != nil {
		for _, l := range r.Explained.Lines {
			b.WriteString(l + "\n")
		}
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Refused != nil {
		b.WriteString("bondstone explain: " + r.Refused.Message + "\n")
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Fixtures != nil {
		writeFixtures(&b, r.Fixtures)
		if len(r.Diagnostics) > 0 {
			fmt.Fprintf(&b, "%s, %s\n", count(r.Summary.Errors, "error"), count(r.Summary.Warnings, "warning"))
		}
		_, err := io.WriteString(w, b.String())
		return err
	}
	if r.Loaded != nil {
		writeLoaded(&b, r.Loaded)
	}
	if r.Checked != nil {
		if r.Base != nil {
			writeBase(&b, r.Base)
		}
		writeChecked(&b, r.Checked)
	}
	writeSummary(&b, r.Summary)
	_, err := io.WriteString(w, b.String())
	return err
}

// writeSummary writes the last line of a report that counts its diagnostics.
// bondstone: REQ-OUT-001
func writeSummary(b *strings.Builder, s Summary) {
	fmt.Fprintf(b, "%s, %s\n", count(s.Errors, "error"), count(s.Warnings, "warning"))
}

// writeGen writes what gen did: a line for each file it wrote or deleted, then what it
// reports, the counts of the views unless the configuration is wrong, and the summary.
// bondstone: REQ-VEW-011
func writeGen(b *strings.Builder, r *Report) {
	for _, c := range r.Gen.Changes {
		verb := "wrote"
		if c.Action == "deleted" {
			verb = "deleted"
		}
		fmt.Fprintf(b, "%s %s (view %s)\n", verb, c.File, c.View)
	}
	for _, d := range r.Diagnostics {
		b.WriteString(Line(d))
	}
	if v := r.Gen.Views; v != nil {
		fmt.Fprintf(b, "Views: %d written, %d deleted, %d unchanged, %d not written.\n", v.Written, v.Deleted, v.Unchanged, v.Unwritten)
	}
	writeSummary(b, r.Summary)
}

// Line writes a diagnostic as one line for people, ending in LF: its place, severity, rule,
// message and hint, the trailers that exempt it between the message and the hint, and its fix
// after the hint when it has one.
// bondstone: REQ-OUT-001
func Line(d Diagnostic) string {
	var b strings.Builder
	b.WriteString(place(d))
	fmt.Fprintf(&b, ": %s %s: %s\n", d.Severity, d.Rule, said(d))
	return b.String()
}

// said writes what a diagnostic says after its rule: its message, how it is known or exempted,
// its hint and its fix.
// bondstone: REQ-OUT-001
func said(d Diagnostic) string {
	out := d.Message + knownAt(d) + exempted(d) + " Hint: " + d.Hint
	if len(d.Fix) > 0 {
		out += " Fix: " + QuoteFix(d.Fix)
	}
	return out
}

// knownAt writes where the entry of a known violation starts; nothing for any other diagnostic.
// bondstone: REQ-OUT-001
func knownAt(d Diagnostic) string {
	if d.Known == 0 {
		return ""
	}
	return fmt.Sprintf(" Known: .bondstone/known.yaml:%d", d.Known)
}

// exempted writes the trailers that exempt a violation, each with the first 12 digits of its
// commit, or as that of the next commit; nothing for a diagnostic that none exempts.
// bondstone: REQ-OUT-001
func exempted(d Diagnostic) string {
	if len(d.Exemptions) == 0 {
		return ""
	}
	each := make([]string, len(d.Exemptions))
	for i, e := range d.Exemptions {
		from := "next commit"
		if e.Commit != "" {
			from = "commit " + e.Commit[:min(12, len(e.Commit))]
		}
		each[i] = fmt.Sprintf("%s (%s)", e.Trailer, from)
	}
	return " Exempted: " + strings.Join(each, "; ")
}

// place writes where a diagnostic lies: its file, with the line and column when a line is
// known, or the word change for a violation of a diff rule on the change as a whole, which lies
// in no file.
// bondstone: REQ-OUT-001
func place(d Diagnostic) string {
	switch {
	case d.Place.File == "":
		return "change"
	case d.Place.HasLine():
		return fmt.Sprintf("%s:%d:%d", d.Place.File, d.Place.Line, d.Place.Column)
	}
	return d.Place.File
}

// QuoteFix writes the arguments of a fix joined by spaces, each that is empty or holds a space,
// a tab or a double quote in double quotes, with " and \ escaped by \.
// bondstone: REQ-OUT-001
func QuoteFix(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\"") {
			a = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(a) + `"`
		}
		out[i] = a
	}
	return strings.Join(out, " ")
}

// writeLoaded says that the configuration is valid and what it holds.
// bondstone: REQ-CFG-028
func writeLoaded(b *strings.Builder, c *Counts) {
	fmt.Fprintf(b, "Configuration is valid: %s, %s, %s, %s, %s, %s, %s, %s.\n",
		count(c.Presets, "preset"), count(c.Packs, "pack"), count(c.Bridges, "bridge"), count(c.Adapters, "adapter"),
		count(c.Types, "type"), count(c.Links, "link"), count(c.Rules, "rule"), count(c.Views, "view"))
}

// writeBase names the base that the repository was compared with.
// bondstone: REQ-HIS-001
func writeBase(b *strings.Builder, base *Base) {
	fmt.Fprintf(b, "Compared with %s at %s.\n", base.Ref, base.Commit)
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

// writePacks writes the library that was read, then one line for each copy of a component,
// each column but the last padded to its widest value plus two spaces.
// bondstone: CMD-packs
func writePacks(b *strings.Builder, p *PacksPart) {
	if p.Library != nil {
		fmt.Fprintf(b, "Library: %s\n", *p.Library)
	} else {
		fmt.Fprintf(b, "Library: none installed; looked in %s\n", strings.Join(p.LookedIn, ", "))
	}
	for _, s := range p.Sources {
		name := pins.SourceName(s.Git, s.Ref, s.Path)
		switch {
		case s.Commit == "":
			fmt.Fprintf(b, "Source: %s, not pinned\n", name)
		case !s.Fetched:
			fmt.Fprintf(b, "Source: %s, pinned at %s, not fetched\n", name, short(s.Commit))
		default:
			fmt.Fprintf(b, "Source: %s, pinned at %s\n", name, short(s.Commit))
		}
	}
	rows := make([][]string, len(p.Components))
	widths := make([]int, 4)
	for i, c := range p.Components {
		v := "?"
		if c.Version != nil {
			v = *c.Version
		}
		where := c.Source
		if c.Git != "" {
			where = pins.SourceName(c.Git, c.Ref, c.Path)
		}
		rows[i] = []string{c.Kind, c.Name, v, where, c.State()}
		for j := 0; j < 4; j++ {
			widths[j] = max(widths[j], utf8.RuneCountInString(rows[i][j]))
		}
	}
	for _, row := range rows {
		for j := 0; j < 4; j++ {
			b.WriteString(row[j])
			b.WriteString(strings.Repeat(" ", widths[j]-utf8.RuneCountInString(row[j])+2))
		}
		b.WriteString(row[4])
		b.WriteString("\n")
	}
}

// writeUpdate writes one line for each pin of a source that changed, one for each pin of a
// component that changed, then the counts of both; with --restore, the lines of what was fetched
// and the line that says how many components were verified.
// bondstone: REQ-CMP-008
func writeUpdate(b *strings.Builder, u *UpdatePart) {
	if u.Restored != nil {
		writeFetched(b, u.Fetched)
		fmt.Fprintf(b, "Every pinned component is installed as pinned: %s.\n", count(*u.Restored, "component"))
		return
	}
	for _, c := range u.SourceChanges {
		switch c.Action {
		case "moved":
			fmt.Fprintf(b, "moved source %s %s -> %s\n", c.Name(), short(c.Previous), short(c.Commit))
		case "unpinned":
			fmt.Fprintf(b, "unpinned source %s\n", c.Name())
		default:
			fmt.Fprintf(b, "pinned source %s at %s\n", c.Name(), short(c.Commit))
		}
	}
	for _, c := range u.Changes {
		fmt.Fprintf(b, "%s %s %s ", c.Action, c.Kind, c.Name)
		switch {
		case c.Action == "moved" && *c.Previous != c.Version:
			fmt.Fprintf(b, "%s -> %s", c.Previous, c.Version)
		case c.Action == "moved" && c.ContentOnly:
			fmt.Fprintf(b, "%s, content changed", c.Version)
		default:
			fmt.Fprintf(b, "%s", c.Version)
		}
		switch {
		case c.MovedFrom == nil:
		case c.Source == pins.Git:
			fmt.Fprintf(b, ", now from %s", pins.SourceName(c.URL, c.Ref, c.Path))
		default:
			b.WriteString(", now from the library")
		}
		b.WriteString("\n")
	}
	writeCounts(b, "Pins", u.Pins)
	if u.ShowSources {
		writeCounts(b, "Sources", u.Sources)
	}
}

// writeCounts writes the line that counts the pins of components or of sources.
// bondstone: REQ-CMP-008
func writeCounts(b *strings.Builder, what string, c PinCounts) {
	fmt.Fprintf(b, "%s: %d pinned, %d moved, %d unpinned, %d unchanged.\n", what, c.Pinned, c.Moved, c.Unpinned, c.Unchanged)
}

// writeFetched writes a line for each pinned commit that --restore fetched.
// bondstone: REQ-CMP-010
func writeFetched(b *strings.Builder, fetched []SourceLine) {
	for _, f := range fetched {
		fmt.Fprintf(b, "fetched %s %s\n", pins.SourceName(f.Git, f.Ref, f.Path), short(f.Commit))
	}
}

// short gives the first 12 digits of a commit, as output names it for people.
func short(commit string) string { return commit[:min(12, len(commit))] }

// WriteEdit writes the report of an editing command for people. On standard output: a line for
// each file it created, edited or wrote, the lines of its command, the diagnostics it lists and
// the summary. When it refused, only the diagnostics and the summary go there, and why it
// refused to standard error.
// bondstone: REQ-EDT-005
func WriteEdit(stdout, stderr io.Writer, r *Report) error {
	var b strings.Builder
	e := r.Edit
	for _, c := range e.Changes {
		b.WriteString(changeLine(c, e.DryRun))
	}
	if e.Line != "" {
		b.WriteString(e.Line + "\n")
	}
	for _, d := range r.Diagnostics {
		b.WriteString(Line(d))
	}
	writeSummary(&b, r.Summary)
	if _, err := io.WriteString(stdout, b.String()); err != nil {
		return err
	}
	if e.Refused != nil {
		return WriteRefusal(stderr, r.Command, e.Refused)
	}
	return nil
}

// changeLine writes what an editing command did, or with --dry-run would do, to one file.
// bondstone: REQ-EDT-005
func changeLine(c EditChange, dryRun bool) string {
	verb := map[string]string{"created": "created", "edited": "edited", "written": "wrote"}[c.Action]
	if dryRun {
		verb = "would " + map[string]string{"created": "create", "edited": "edit", "written": "write"}[c.Action]
	}
	switch {
	case c.View != "":
		return fmt.Sprintf("%s %s (view %s)\n", verb, c.File, c.View)
	case len(c.Nodes) == 0:
		return fmt.Sprintf("%s %s\n", verb, c.File)
	}
	return fmt.Sprintf("%s %s (%s)\n", verb, c.File, strings.Join(c.Nodes, ", "))
}

// WriteRefusal writes why an editing command changed nothing, for standard error.
// bondstone: REQ-EDT-005
func WriteRefusal(w io.Writer, command string, e *EnvError) error {
	_, err := fmt.Fprintf(w, "bondstone %s: %s\nHint: %s\n", command, e.Message, e.Hint)
	return err
}

// NewLine gives the line of new: the document it created.
// bondstone: REQ-EDT-011
func NewLine(d *NewDocument) string {
	status := ""
	if d.Status != "" {
		status = ", " + d.Status
	}
	return fmt.Sprintf("New %s (%s) in %s%s; %s to fill in.", d.ID, d.Type, d.File, status, count(d.Placeholders, "placeholder"))
}

// StatusLine gives the line of status: the step, or that the node was in that status already.
// bondstone: REQ-EDT-013
func StatusLine(s *StatusStep) string {
	if s.From == s.To {
		return fmt.Sprintf("%s is %s already.", s.Node, s.To)
	}
	from := s.From
	if from == "" {
		from = "none"
	}
	return fmt.Sprintf("%s: %s -> %s", s.Node, from, s.To)
}

// SupersedeLine gives the lines of supersede: what replaced what, and each link that it kept.
// bondstone: REQ-EDT-016
func SupersedeLine(old *StatusStep, successor *NewDocument, moved, kept []LinkEntry) string {
	lines := []string{fmt.Sprintf("Superseded %s by %s in %s; moved %s, kept %d.",
		old.Node, successor.ID, successor.File, count(len(moved), "link"), len(kept))}
	for _, k := range kept {
		lines = append(lines, fmt.Sprintf("kept %s of %s in %s: %s", k.Link, k.Node, k.File, k.Reason))
	}
	return strings.Join(lines, "\n")
}

// WaiveLine gives the line of waive: the waiver, and how many violations it drops.
// bondstone: REQ-EDT-018
func WaiveLine(w *WaiverPart) string {
	target := "everything"
	switch {
	case w.Node != "":
		target = "node " + w.Node
	case w.File != "":
		target = "file " + w.File
	}
	return fmt.Sprintf("Waived %s on %s until %s; it drops %s now.", w.Rule, target, w.Until, count(w.Drops, "violation"))
}
