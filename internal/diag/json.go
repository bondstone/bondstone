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
	*jsonBase
	*jsonPacks
	*jsonChanges
	*jsonUpdate
	*jsonSources
	*jsonComponents
	*jsonRestored
	*jsonGen
	*jsonRules
	*jsonExplain
	*jsonFixtures
	*jsonEdit
	*jsonBaseline
	*jsonTally
	// Refusal is a *jsonRefused of explain, which leaves the key out when it did not refuse, or
	// a *jsonError of an editing command, which writes null then; update has its own, one level
	// down.
	Refusal any        `json:"refused,omitempty"`
	Error   *jsonError `json:"error,omitempty"`
}

type jsonBase struct {
	Base *Base `json:"base"`
}

type jsonRules struct {
	Rules []Object `json:"rules"`
}

type jsonExplain struct {
	Explained Object `json:"explained,omitempty"`
}

type jsonRefused struct {
	Message string   `json:"message"`
	Names   []string `json:"names"`
}

type jsonFixtures struct {
	Fixtures []jsonFixture `json:"fixtures"`
	Tested   Tested        `json:"tested"`
}

type jsonFixture struct {
	Component  Object           `json:"component"`
	Fixture    string           `json:"fixture"`
	Result     string           `json:"result"`
	Reason     *string          `json:"reason"`
	Missing    []Entry          `json:"missing"`
	Unexpected []jsonDiagnostic `json:"unexpected"`
}

type jsonPacks struct {
	Library  *string  `json:"library"`
	LookedIn []string `json:"looked-in"`
}

// jsonSources is the key sources of packs and of update, which each fill with their own, and
// stands between their other keys: two fields of one name at one depth would both be left out.
type jsonSources struct {
	Sources any `json:"sources"` // []jsonSource for packs, PinCounts for update
}

type jsonComponents struct {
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
	Git         *string  `json:"git"`
	Ref         *string  `json:"ref"`
	Path        *string  `json:"path"`
}

type jsonSource struct {
	Git     string  `json:"git"`
	Ref     string  `json:"ref"`
	Path    *string `json:"path"`
	Commit  *string `json:"commit"`
	Fetched bool    `json:"fetched"`
}

// jsonChanges is the key changes of update and of gen, which each fill with changes of their
// own: two fields of one name at one depth would both be left out.
type jsonChanges struct {
	Changes any `json:"changes"` // []jsonChange for update, []GenChange for gen, []jsonEditChange
}

type jsonUpdate struct {
	Pins          PinCounts          `json:"pins"`
	SourceChanges []jsonSourceChange `json:"source-changes"`
}

type jsonRestored struct {
	Fetched []jsonFetched `json:"fetched"`
}

type jsonSourceChange struct {
	Action   string  `json:"action"`
	Git      string  `json:"git"`
	Ref      string  `json:"ref"`
	Path     *string `json:"path"`
	Commit   *string `json:"commit"`
	Previous *string `json:"previous"`
}

type jsonFetched struct {
	Git    string  `json:"git"`
	Ref    string  `json:"ref"`
	Path   *string `json:"path"`
	Commit string  `json:"commit"`
}

type jsonGen struct {
	Views *ViewCounts `json:"views"`
}

type jsonChange struct {
	Action      string  `json:"action"`
	Kind        string  `json:"kind"`
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	Previous    *string `json:"previous"`
	Fingerprint *string `json:"fingerprint"`
	Source      string  `json:"source"`
	Git         *string `json:"git"`
	Ref         *string `json:"ref"`
	Path        *string `json:"path"`
	MovedFrom   *string `json:"moved-from"`
}

type jsonDiagnostic struct {
	Rule     string   `json:"rule"`
	Severity string   `json:"severity"`
	File     *string  `json:"file"`
	Line     *int     `json:"line"`
	Column   *int     `json:"column"`
	Message  string   `json:"message"`
	Hint     string   `json:"hint"`
	Fix      []string `json:"fix"`
	Node     *string  `json:"node"`
	Detail   *string  `json:"detail"`
	Files    []string `json:"files"`
	// null unless a trailer exempts the violation or it is known
	Suppressed *string         `json:"suppressed"`
	Known      *int            `json:"known"`
	Exemptions []jsonExemption `json:"exemptions"`
}

type jsonExemption struct {
	Commit  *string  `json:"commit"` // null for a trailer given with --trailer
	Trailer string   `json:"trailer"`
	Nodes   []string `json:"nodes"`
	Reason  string   `json:"reason"`
}

type jsonError struct {
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

// toJSON gives a diagnostic as the machine output writes it: one on the change as a whole has
// no file, only a violation of a diff rule has files, and only one that is exempted says so,
// with every trailer that exempts it.
// bondstone: REQ-OUT-002
func toJSON(d Diagnostic) jsonDiagnostic {
	jd := jsonDiagnostic{
		Rule:     d.Rule,
		Severity: string(d.Severity),
		Message:  d.Message,
		Hint:     d.Hint,
		Fix:      d.Fix,
		Node:     d.Node,
		Detail:   d.Detail,
		Files:    d.Files,
	}
	if d.Place.File != "" {
		jd.File = &d.Place.File
	}
	if d.Place.HasLine() {
		line, column := d.Place.Line, d.Place.Column
		jd.Line, jd.Column = &line, &column
	}
	knownJSON(&jd, d)
	for _, e := range d.Exemptions {
		je := jsonExemption{Trailer: e.Trailer, Nodes: e.Nodes, Reason: e.Reason}
		if e.Commit != "" {
			je.Commit = &e.Commit
		}
		if je.Nodes == nil {
			je.Nodes = []string{}
		}
		jd.Exemptions = append(jd.Exemptions, je)
	}
	return jd
}

// knownJSON writes what suppresses a diagnostic, and for a known violation the line where its
// entry starts.
// bondstone: REQ-OUT-002
func knownJSON(jd *jsonDiagnostic, d Diagnostic) {
	if d.Suppressed != "" {
		jd.Suppressed = &d.Suppressed
	}
	if d.Known != 0 {
		jd.Known = &d.Known
	}
}

// baseJSON gives the base of a run of check as the machine output writes it: base, null in a
// run without one, whenever the documents were checked, and no key for another command.
// bondstone: REQ-HIS-001
func baseJSON(r *Report) *jsonBase {
	if (r.Command != "check" || r.Checked == nil) && (r.Command != "report" || r.Tally == nil) {
		return nil
	}
	return &jsonBase{Base: r.Base}
}

// genJSON gives what gen did as the machine output writes it: changes, a list of the files it
// wrote and deleted in the order of the text output, and views, their counts, or null while the
// configuration is wrong.
// bondstone: REQ-VEW-012
func genJSON(g *GenPart) (*jsonChanges, *jsonGen) {
	changes := g.Changes
	if changes == nil {
		changes = []GenChange{}
	}
	return &jsonChanges{Changes: changes}, &jsonGen{Views: g.Views}
}

// WriteJSON writes a report for programs: one JSON object with its keys in a fixed order,
// indented by two spaces, without HTML escaping, ending in LF.
// bondstone: REQ-OUT-002
func WriteJSON(w io.Writer, r *Report) error {
	if r.Graph != nil {
		return writeGraphJSON(w, r)
	}
	out := jsonReport{
		Version:     JSONVersion,
		Command:     r.Command,
		Outcome:     r.Outcome.String(),
		Diagnostics: []jsonDiagnostic{},
		Summary:     r.Summary,
	}
	if r.Edit != nil {
		editJSON(&out, r)
	}
	if r.Baseline != nil {
		baselineJSON(&out, r.Baseline)
	}
	if r.Context != nil {
		return writeContextJSON(w, r, out)
	}
	// bondstone: REQ-CFG-028
	out.Loaded = r.Loaded
	// bondstone: REQ-DOC-001
	out.Checked = r.Checked
	out.jsonBase = baseJSON(r)
	for _, d := range r.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, toJSON(d))
	}
	if r.Rules != nil {
		out.jsonRules = &jsonRules{Rules: rulesJSON(r.Rules)}
	}
	if r.Explained != nil {
		out.jsonExplain = &jsonExplain{Explained: r.Explained.Fields}
	}
	if r.Refused != nil {
		names := r.Refused.Names
		if names == nil {
			names = []string{}
		}
		out.Refusal = &jsonRefused{Message: r.Refused.Message, Names: names}
	}
	// bondstone: REQ-FXT-007
	if f := r.Fixtures; f != nil {
		jf := &jsonFixtures{Fixtures: []jsonFixture{}, Tested: f.Tested}
		for _, l := range f.Lines {
			if l.Result == "none" {
				continue
			}
			missing := l.Missing
			if missing == nil {
				missing = []Entry{}
			}
			unexpected := []jsonDiagnostic{}
			for _, d := range l.Unexpected {
				unexpected = append(unexpected, toJSON(d))
			}
			jf.Fixtures = append(jf.Fixtures, jsonFixture{
				Component: Object{{"kind", l.Kind}, {"name", l.Name}, {"folder", l.Folder}},
				Fixture:   l.Fixture, Result: l.Result, Reason: l.Reason, Missing: missing, Unexpected: unexpected,
			})
		}
		out.jsonFixtures = jf
	}
	if p := r.Packs; p != nil {
		jp := &jsonPacks{Library: p.Library, LookedIn: p.LookedIn}
		components := []jsonComponent{}
		if jp.LookedIn == nil {
			jp.LookedIn = []string{}
		}
		listed := []jsonSource{}
		for _, s := range p.Sources {
			listed = append(listed, jsonSource{Git: s.Git, Ref: s.Ref, Path: orNull(s.Path), Commit: orNull(s.Commit), Fetched: s.Fetched})
		}
		for _, c := range p.Components {
			named := c.NamedBy
			if named == nil {
				named = []string{}
			}
			components = append(components, jsonComponent{
				Kind: c.Kind, Name: c.Name, Version: c.Version, Source: c.Source,
				Description: c.Description, Used: c.Used, Pin: c.Pin, NamedBy: named,
				Git: orNull(c.Git), Ref: orNull(c.Ref), Path: orNull(c.Path),
			})
		}
		out.jsonPacks, out.jsonSources, out.jsonComponents = jp, &jsonSources{listed}, &jsonComponents{components}
	}
	if u := r.Update; u != nil {
		ju := &jsonUpdate{Pins: u.Pins, SourceChanges: []jsonSourceChange{}}
		jr := &jsonRestored{Fetched: []jsonFetched{}}
		for _, c := range u.SourceChanges {
			ju.SourceChanges = append(ju.SourceChanges, jsonSourceChange{Action: c.Action, Git: c.URL, Ref: c.Ref, Path: orNull(c.Path), Commit: orNull(c.Commit), Previous: orNull(c.Previous)})
		}
		for _, f := range u.Fetched {
			jr.Fetched = append(jr.Fetched, jsonFetched{Git: f.Git, Ref: f.Ref, Path: orNull(f.Path), Commit: f.Commit})
		}
		changes := []jsonChange{}
		for _, c := range u.Changes {
			jc := jsonChange{Action: c.Action, Kind: c.Kind, Name: c.Name, Version: c.Version.String(), Fingerprint: c.Fingerprint,
				Source: c.Source, Git: orNull(c.URL), Ref: orNull(c.Ref), Path: orNull(c.Path), MovedFrom: c.MovedFrom}
			if c.Previous != nil {
				prev := c.Previous.String()
				jc.Previous = &prev
			}
			changes = append(changes, jc)
		}
		out.jsonChanges = &jsonChanges{Changes: changes}
		if u.Refused != nil {
			// The key refused of the report hides one that lies deeper.
			out.Refusal = &jsonError{Message: u.Refused.Message, Hint: u.Refused.Hint}
		}
		out.jsonUpdate, out.jsonSources, out.jsonRestored = ju, &jsonSources{u.Sources}, jr
	}
	if r.Gen != nil {
		out.jsonChanges, out.jsonGen = genJSON(r.Gen)
	}
	tallyJSON(&out, r)
	if r.Error != nil {
		out.Error = &jsonError{Message: r.Error.Message, Hint: r.Error.Hint}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
