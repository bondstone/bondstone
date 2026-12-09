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
	*jsonPacks
	*jsonUpdate
	Error *jsonError `json:"error,omitempty"`
}

type jsonPacks struct {
	Library    *string         `json:"library"`
	LookedIn   []string        `json:"looked-in"`
	Components []jsonComponent `json:"components"`
}

type jsonComponent struct {
	Kind        string   `json:"kind"`
	Name        string   `json:"name"`
	Version     *string  `json:"version"`
	Source      string   `json:"source"`
	Description *string  `json:"description"`
	Used        bool     `json:"used"`
	Pin         *string  `json:"pin"`
	NamedBy     []string `json:"named-by"`
}

type jsonUpdate struct {
	Changes []jsonChange `json:"changes"`
	Pins    PinCounts    `json:"pins"`
	Refused *jsonError   `json:"refused,omitempty"`
}

type jsonChange struct {
	Action      string  `json:"action"`
	Kind        string  `json:"kind"`
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	Previous    *string `json:"previous"`
	Fingerprint *string `json:"fingerprint"`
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
	if p := r.Packs; p != nil {
		jp := &jsonPacks{Library: p.Library, LookedIn: p.LookedIn, Components: []jsonComponent{}}
		if jp.LookedIn == nil {
			jp.LookedIn = []string{}
		}
		for _, c := range p.Components {
			named := c.NamedBy
			if named == nil {
				named = []string{}
			}
			jp.Components = append(jp.Components, jsonComponent{
				Kind: c.Kind, Name: c.Name, Version: c.Version, Source: c.Source,
				Description: c.Description, Used: c.Used, Pin: c.Pin, NamedBy: named,
			})
		}
		out.jsonPacks = jp
	}
	if u := r.Update; u != nil {
		ju := &jsonUpdate{Changes: []jsonChange{}, Pins: u.Pins}
		for _, c := range u.Changes {
			jc := jsonChange{Action: c.Action, Kind: c.Kind, Name: c.Name, Version: c.Version.String(), Fingerprint: c.Fingerprint}
			if c.Previous != nil {
				prev := c.Previous.String()
				jc.Previous = &prev
			}
			ju.Changes = append(ju.Changes, jc)
		}
		if u.Refused != nil {
			ju.Refused = &jsonError{Message: u.Refused.Message, Hint: u.Refused.Hint}
		}
		out.jsonUpdate = ju
	}
	if r.Error != nil {
		out.Error = &jsonError{Message: r.Error.Message, Hint: r.Error.Hint}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
