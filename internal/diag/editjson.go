package diag

// The keys that the machine output of an editing command adds to that of every command.

// jsonEdit holds the keys of an editing command after changes: dry-run, and what the command
// adds. Each embedded struct is set for the commands that have its keys, with null in them when
// the command refused or the configuration is wrong.
type jsonEdit struct {
	DryRun bool `json:"dry-run"`
	*jsonDocumentKey
	*jsonStatusKey
	*jsonSupersededKeys
	*jsonWaiverKey
}

type jsonDocumentKey struct {
	Document *jsonNewDocument `json:"document"`
}

type jsonStatusKey struct {
	Status *jsonStep `json:"status"`
}

type jsonSupersededKeys struct {
	Superseded *jsonStep  `json:"superseded"`
	Moved      []jsonLink `json:"moved"`
	Kept       []jsonLink `json:"kept"`
}

type jsonWaiverKey struct {
	Waiver *jsonWaiver `json:"waiver"`
}

type jsonEditChange struct {
	Action string   `json:"action"`
	File   string   `json:"file"`
	Nodes  []string `json:"nodes"`
	View   *string  `json:"view"`
}

type jsonNewDocument struct {
	ID           string  `json:"id"`
	Type         string  `json:"type"`
	Title        string  `json:"title"`
	Status       *string `json:"status"`
	Owner        *string `json:"owner"`
	File         string  `json:"file"`
	Placeholders int     `json:"placeholders"`
}

type jsonStep struct {
	Node string  `json:"node"`
	File string  `json:"file"`
	From *string `json:"from"`
	To   string  `json:"to"`
}

type jsonLink struct {
	Node   string `json:"node"`
	File   string `json:"file"`
	Link   string `json:"link"`
	Reason string `json:"reason,omitempty"` // only in kept
}

type jsonWaiver struct {
	Rule   string  `json:"rule"`
	Node   *string `json:"node"`
	File   *string `json:"file"`
	All    *bool   `json:"all"`
	Until  string  `json:"until"`
	Reason string  `json:"reason"`
	Drops  int     `json:"drops"`
}

// orNull gives a text, or null for none.
func orNull(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// editJSON adds the keys of an editing command: changes, one entry per file in the order of the
// text output, dry-run, what its command adds, and refused, null unless it refused.
// bondstone: REQ-EDT-005
func editJSON(out *jsonReport, r *Report) {
	e := r.Edit
	changes := []jsonEditChange{}
	for _, c := range e.Changes {
		nodes := c.Nodes
		if nodes == nil {
			nodes = []string{}
		}
		changes = append(changes, jsonEditChange{Action: c.Action, File: c.File, Nodes: nodes, View: orNull(c.View)})
	}
	out.jsonChanges = &jsonChanges{Changes: changes}
	out.jsonEdit = &jsonEdit{DryRun: e.DryRun}
	switch r.Command {
	case "new":
		out.jsonDocumentKey = documentJSON(e.Document)
	case "status":
		out.jsonStatusKey = &jsonStatusKey{Status: stepJSON(e.Status)}
	case "supersede":
		out.jsonDocumentKey = documentJSON(e.Document)
		out.jsonSupersededKeys = supersededJSON(e)
	case "waive":
		out.jsonWaiverKey = waiverJSON(e.Waiver)
	}
	var refused *jsonError
	if e.Refused != nil {
		refused = &jsonError{Message: e.Refused.Message, Hint: e.Refused.Hint}
	}
	out.Refusal = refused
}

// documentJSON gives document, the new document.
// bondstone: REQ-EDT-011
func documentJSON(d *NewDocument) *jsonDocumentKey {
	if d == nil {
		return &jsonDocumentKey{}
	}
	return &jsonDocumentKey{Document: &jsonNewDocument{ID: d.ID, Type: d.Type, Title: d.Title,
		Status: orNull(d.Status), Owner: orNull(d.Owner), File: d.File, Placeholders: d.Placeholders}}
}

// stepJSON gives a step that a node took, as status gives it.
// bondstone: REQ-EDT-013
func stepJSON(s *StatusStep) *jsonStep {
	if s == nil {
		return nil
	}
	return &jsonStep{Node: s.Node, File: s.File, From: orNull(s.From), To: s.To}
}

// supersededJSON gives superseded, moved and kept.
// bondstone: REQ-EDT-016
func supersededJSON(e *EditPart) *jsonSupersededKeys {
	if e.Superseded == nil {
		return &jsonSupersededKeys{}
	}
	links := func(entries []LinkEntry) []jsonLink {
		out := []jsonLink{}
		for _, l := range entries {
			out = append(out, jsonLink{Node: l.Node, File: l.File, Link: l.Link, Reason: l.Reason})
		}
		return out
	}
	return &jsonSupersededKeys{Superseded: stepJSON(e.Superseded), Moved: links(e.Moved), Kept: links(e.Kept)}
}

// waiverJSON gives waiver, with null for each target but the one given.
// bondstone: REQ-EDT-018
func waiverJSON(w *WaiverPart) *jsonWaiverKey {
	if w == nil {
		return &jsonWaiverKey{}
	}
	j := &jsonWaiver{Rule: w.Rule, Node: orNull(w.Node), File: orNull(w.File), Until: w.Until, Reason: w.Reason, Drops: w.Drops}
	if w.All {
		j.All = &w.All
	}
	return &jsonWaiverKey{Waiver: j}
}
