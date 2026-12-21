package diag

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// InitPart is what bondstone init did or would do, or why it refused.
type InitPart struct {
	DryRun     bool
	Target     *InitTarget     // nil when refused
	Components []InitComponent // in the order of the profile
	Profile    *InitProfile    // nil when refused
	Changes    []EditChange    // the profile, the pins, then the views; empty when refused
	Update     *UpdatePart     // the pins, as update gives them
	Gen        *GenPart        // the views, as gen gives them
	Check      *CheckCounts    // what the check after setup reports; nil when refused
	Refused    *EnvError       // why init refused, or nil
}

// InitTarget is the target branch that init writes, and where it came from: option, origin or
// current.
type InitTarget struct {
	Branch string `json:"branch"`
	From   string `json:"from"`
}

// InitComponent is a preset or an adapter that init takes: the range it writes, and the copy.
type InitComponent struct {
	Kind    string `json:"kind"` // preset or adapter
	Name    string `json:"name"`
	Range   string `json:"range"`
	Version string `json:"version"`
	Source  string `json:"source"` // repository or library
}

// InitProfile is the profile that init writes.
type InitProfile struct {
	File string `json:"file"`
	Text string `json:"text"`
}

// CheckCounts counts the errors and warnings of the check after setup.
type CheckCounts struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
}

// WriteInit writes the report of init, for programs with the format json and for people
// otherwise. For people, a refusal and why the command could not run go to standard error.
func WriteInit(stdout, stderr io.Writer, format string, r *Report) error {
	if format == "json" {
		return writeInitJSON(stdout, r)
	}
	if r.Error != nil {
		return WriteRefusal(stderr, r.Command, r.Error)
	}
	var b strings.Builder
	writeInitText(&b, r)
	if _, err := io.WriteString(stdout, b.String()); err != nil {
		return err
	}
	if r.Init.Refused != nil {
		return WriteRefusal(stderr, r.Command, r.Init.Refused)
	}
	return nil
}

// writeInitText writes what init did, or would do, for standard output: each file it wrote, with
// the lines of the pins and of the views where update and gen write theirs, what it set up, the
// count of the check, and the summary. When it refused, only the problems and the summary.
func writeInitText(b *strings.Builder, r *Report) {
	p := r.Init
	if p.Refused != nil {
		for _, d := range r.Diagnostics {
			b.WriteString(Line(d))
		}
		writeSummary(b, r.Summary)
		return
	}
	b.WriteString(changeLine(p.Changes[0], p.DryRun))
	if p.DryRun {
		writeProfileText(b, p.Profile)
	}
	writeUpdate(b, p.Update)
	views := p.Changes[1:]
	if len(views) > 0 && views[0].View == "" {
		b.WriteString(initChangeLine(views[0], p.DryRun))
		views = views[1:]
	}
	for _, c := range views {
		b.WriteString(initChangeLine(c, p.DryRun))
	}
	v := p.Gen.Views
	fmt.Fprintf(b, "Views: %d written, %d deleted, %d unchanged, %d not written.\n", v.Written, v.Deleted, v.Unchanged, v.Unwritten)
	writeSetUp(b, p)
	writeSummary(b, r.Summary)
}

// initChangeLine writes what init did to one file, or would do: as the editing commands write
// it, and a deletion as gen writes it.
func initChangeLine(c EditChange, dryRun bool) string {
	if c.Action != "deleted" {
		return changeLine(c, dryRun)
	}
	verb := "deleted"
	if dryRun {
		verb = "would delete"
	}
	if c.View == "" {
		return fmt.Sprintf("%s %s\n", verb, c.File)
	}
	return fmt.Sprintf("%s %s (view %s)\n", verb, c.File, c.View)
}

// writeSetUp says the target and the components that init took, and how many errors and
// warnings the check reports, with the two commands for them when there are any.
// bondstone: REQ-SET-012
func writeSetUp(b *strings.Builder, p *InitPart) {
	fmt.Fprintf(b, "Set up bondstone for the target branch %s", p.Target.Branch)
	if len(p.Components) > 0 {
		b.WriteString(", with " + asSentence(p.Components))
	}
	b.WriteString(".\n")
	fmt.Fprintf(b, "bondstone check reports %s and %s", count(p.Check.Errors, "error"), count(p.Check.Warnings, "warning"))
	if p.Check.Errors == 0 && p.Check.Warnings == 0 {
		b.WriteString(".\n")
		return
	}
	b.WriteString(": bondstone check lists them, and bondstone baseline records them as known violations when you decide to.\n")
}

// asSentence names the components one after the other, the last one after "and".
func asSentence(components []InitComponent) string {
	names := make([]string, len(components))
	for i, c := range components {
		names[i] = fmt.Sprintf("the %s %s %s", c.Kind, c.Name, c.Version)
	}
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// writeProfileText writes the text of the profile that init would write, after the line that
// names its file, each line indented by two spaces.
// bondstone: REQ-SET-013
func writeProfileText(b *strings.Builder, p *InitProfile) {
	for _, line := range strings.SplitAfter(p.Text, "\n") {
		if line != "" {
			b.WriteString("  " + line)
		}
	}
}

// jsonInit is the object of init, with its keys in the order of the reference of the command.
type jsonInit struct {
	Version     int              `json:"version"`
	Command     string           `json:"command"`
	Outcome     string           `json:"outcome"`
	DryRun      bool             `json:"dry-run"`
	Diagnostics []jsonDiagnostic `json:"diagnostics"`
	Summary     Summary          `json:"summary"`
	Target      *InitTarget      `json:"target"`
	Components  []InitComponent  `json:"components"`
	Profile     *InitProfile     `json:"profile"`
	Changes     json.RawMessage  `json:"changes"`
	PinChanges  json.RawMessage  `json:"pin-changes"`
	Pins        PinCounts        `json:"pins"`
	Views       *ViewCounts      `json:"views"`
	Check       *CheckCounts     `json:"check"`
	Refused     *jsonError       `json:"refused,omitempty"`
	Error       *jsonError       `json:"error,omitempty"`
}

// writeInitJSON writes what init did, or why it did not, for programs: one JSON object. The
// files are written as those of an editing command, and the pins and the views as update and gen
// write theirs.
// bondstone: REQ-SET-014
func writeInitJSON(w io.Writer, r *Report) error {
	p := r.Init
	out := jsonInit{Version: JSONVersion, Command: r.Command, Outcome: r.Outcome.String(), DryRun: p.DryRun,
		Diagnostics: []jsonDiagnostic{}, Summary: r.Summary, Target: p.Target, Components: p.Components,
		Profile: p.Profile, Check: p.Check}
	for _, d := range r.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, toJSON(d))
	}
	if out.Components == nil {
		out.Components = []InitComponent{}
	}
	var err error
	if out.Changes, err = keyOf(&Report{Edit: &EditPart{Changes: p.Changes}}, "changes"); err != nil {
		return err
	}
	update := p.Update
	if update == nil {
		update = &UpdatePart{}
	}
	if out.PinChanges, err = keyOf(&Report{Update: update}, "changes"); err != nil {
		return err
	}
	out.Pins = update.Pins
	if p.Gen != nil {
		_, gen := genJSON(p.Gen)
		out.Views = gen.Views
	}
	if p.Refused != nil {
		out.Refused = &jsonError{Message: p.Refused.Message, Hint: p.Refused.Hint}
	}
	if r.Error != nil {
		out.Error = &jsonError{Message: r.Error.Message, Hint: r.Error.Hint}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// keyOf gives the value of one key of a report as WriteJSON writes it.
func keyOf(r *Report, key string) (json.RawMessage, error) {
	var b bytes.Buffer
	if err := WriteJSON(&b, r); err != nil {
		return nil, err
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b.Bytes(), &keys); err != nil {
		return nil, err
	}
	return keys[key], nil
}
