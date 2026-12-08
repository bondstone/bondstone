package diag

import (
	"encoding/json"
	"io"
)

// JSONVersion is the version of the shape of the machine output.
const JSONVersion = 1

type jsonReport struct {
	Version     int              `json:"version"`
	Command     string           `json:"command"`
	Outcome     string           `json:"outcome"`
	Diagnostics []jsonDiagnostic `json:"diagnostics"`
	Summary     Summary          `json:"summary"`
	Loaded      *Counts          `json:"loaded,omitempty"`
	Checked     *Checked         `json:"checked,omitempty"`
	Error       *jsonError       `json:"error,omitempty"`
}

type jsonDiagnostic struct {
	Rule     string  `json:"rule"`
	Severity string  `json:"severity"`
	File     string  `json:"file"`
	Line     *int    `json:"line"`
	Column   *int    `json:"column"`
	Message  string  `json:"message"`
	Hint     string  `json:"hint"`
	Fix      *string `json:"fix"`
	Node     *string `json:"node"`
	Detail   *string `json:"detail"`
}

type jsonError struct {
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

// WriteJSON writes a report for programs: one JSON object with its keys in a fixed order,
// indented by two spaces, without HTML escaping, ending in LF.
// bondstone: REQ-OUT-002
func WriteJSON(w io.Writer, r *Report) error {
	out := jsonReport{
		Version:     JSONVersion,
		Command:     r.Command,
		Outcome:     r.Outcome.String(),
		Diagnostics: []jsonDiagnostic{},
		Summary:     r.Summary,
	}
	// bondstone: REQ-CFG-028
	out.Loaded = r.Loaded
	// bondstone: REQ-DOC-001
	out.Checked = r.Checked
	for _, d := range r.Diagnostics {
		jd := jsonDiagnostic{
			Rule:     d.Rule,
			Severity: string(d.Severity),
			File:     d.Place.File,
			Message:  d.Message,
			Hint:     d.Hint,
			Fix:      d.Fix,
			Node:     d.Node,
			Detail:   d.Detail,
		}
		if d.Place.HasLine() {
			line, column := d.Place.Line, d.Place.Column
			jd.Line, jd.Column = &line, &column
		}
		out.Diagnostics = append(out.Diagnostics, jd)
	}
	if r.Error != nil {
		out.Error = &jsonError{Message: r.Error.Message, Hint: r.Error.Hint}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
