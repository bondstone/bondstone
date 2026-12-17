// Package diag holds what a command reports: diagnostics, the built-in checks they come from,
// how a run ended, and how all of it is written.
package diag

import (
	"fmt"

	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/text"
)

// Severity is how severe a diagnostic is.
type Severity string

const (
	Error  Severity = "error"
	Warn   Severity = "warn"
	Info   Severity = "info"
	Ignore Severity = "ignore"
)

// Diagnostic is one problem that a command reports.
type Diagnostic struct {
	Rule     string // a built-in check such as config.invalid, or a rule's full name
	Severity Severity
	Place    text.Place
	Message  string   // ends without a full stop
	Hint     string   // never empty; ends with a full stop
	Fix      []string // one bondstone command that resolves it, as its arguments, or nil
	Node     *string  // the id of the node the problem lies on, or nil
	Detail   *string  // what tells it apart from others of its rule on the same node, or nil
	Files    []string // every file that caused a violation of a diff rule, sorted, or nil
	// Suppressed says why a violation that is listed fails nothing: "exempted", "known", or "".
	Suppressed string
	Known      int         // the line where the entry of a known violation starts; else 0
	Exemptions []Exemption // every trailer that exempts it; nil unless it is exempted
}

// Identity gives the text that says which violation one is: its rule, then the node it lies on,
// or its file when it lies on no node, or the change as a whole, each apart by NUL bytes. A
// detail, when there is one, follows.
func Identity(rule, node, file string) string {
	switch {
	case node != "":
		return rule + "\x00node:" + node + "\x00"
	case file != "":
		return rule + "\x00file:" + file + "\x00"
	}
	return rule + "\x00change\x00"
}

// Exemption is one trailer that exempts a violation.
type Exemption struct {
	Commit  string   // the full id of its commit, or "" for a trailer given with --trailer
	Trailer string   // as written
	Nodes   []string // the ids it names in brackets; never nil
	Reason  string
}

// Sink collects diagnostics. Readers report into it and carry on.
type Sink struct {
	diags []Diagnostic
}

// Add adds a diagnostic.
func (s *Sink) Add(d Diagnostic) { s.diags = append(s.diags, d) }

// Invalid adds a config.invalid error at a place, with the hint for its kind of problem.
func (s *Sink) Invalid(p text.Place, kind Problem, format string, args ...any) {
	s.Add(Diagnostic{
		Rule:     ConfigInvalid,
		Severity: Error,
		Place:    p,
		Message:  fmt.Sprintf(format, args...),
		Hint:     HintFor(kind),
	})
}

// Diagnostics gives what was collected, in the order it was added.
func (s *Sink) Diagnostics() []Diagnostic { return s.diags }

// Len gives the number of diagnostics collected.
func (s *Sink) Len() int { return len(s.diags) }

// Errors gives the number of errors collected.
func (s *Sink) Errors() int {
	n := 0
	for _, d := range s.diags {
		if d.Severity == Error {
			n++
		}
	}
	return n
}

// Merge adds what another sink collected.
func (s *Sink) Merge(o *Sink) { s.diags = append(s.diags, o.diags...) }

// EnvError says why a command cannot run. It ends the run with the outcome environment.
type EnvError struct {
	Message string // ends without a full stop
	Hint    string // ends with a full stop
}

func (e *EnvError) Error() string { return e.Message }

// Outcome is how a run ended. A higher outcome wins over a lower one.
type Outcome int

const (
	OK            Outcome = 0
	Violations    Outcome = 1
	Configuration Outcome = 2
	Environment   Outcome = 3
)

// String gives the name of the outcome as the machine output writes it.
func (o Outcome) String() string {
	switch o {
	case OK:
		return "ok"
	case Violations:
		return "violations"
	case Configuration:
		return "configuration"
	default:
		return "environment"
	}
}

// ExitStatus gives the exit status of the outcome.
func (o Outcome) ExitStatus() int { return int(o) }

// Counts says how much of each kind the configuration holds.
type Counts struct {
	Presets  int `json:"presets"`
	Packs    int `json:"packs"`
	Bridges  int `json:"bridges"`
	Adapters int `json:"adapters"`
	Types    int `json:"types"`
	Links    int `json:"links"`
	Rules    int `json:"rules"`
	Views    int `json:"views"`
}

// Checked says how many documents and items a check loaded.
type Checked struct {
	Documents int `json:"documents"`
	Items     int `json:"items"`
}

// Base is the commit that a check compared the repository with.
type Base struct {
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
}

// Summary counts the diagnostics of a report by severity.
type Summary struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Infos    int `json:"infos"`
}

// Report is the result of a command, ready to be written.
type Report struct {
	Command     string
	Outcome     Outcome
	Diagnostics []Diagnostic
	Summary     Summary
	Loaded      *Counts     // only when there is no error
	Checked     *Checked    // only when the documents were checked
	Base        *Base       // only for check with a base
	Packs       *PacksPart  // only for packs
	Update      *UpdatePart // only for update
	Rules       *RulesPart  // only for rules, and only when the configuration is valid
	Explained   *ExplainPart
	Refused     *Refusal
	Context     *ContextPart  // only for context, when it listed something or nothing
	Fixtures    *FixturesPart // only for pack test
	Gen         *GenPart      // only for gen
	Edit        *EditPart     // only for new, status, supersede and waive
	Baseline    *BaselinePart // only for baseline
	Tally       *TallyPart    // only for report, and only when the configuration is valid
	Graph       *GraphPart    // only for graph
	SARIF       *SARIFPart    // only for check --format sarif
	Init        *InitPart     // only for init
	Error       *EnvError
}

// BaselinePart is what bondstone baseline did.
type BaselinePart struct {
	Changes []EditChange
	Known   *BaselineCounts // nil with --adopted, and while the configuration is wrong
	Pruned  bool            // Known says what --prune did
	Adopted string          // the recorded adoption commit, or ""
	Refused *EnvError       // why --adopted was refused, or nil
}

// BaselineCounts counts the entries of the list once baseline has run, and what it could not
// record.
type BaselineCounts struct {
	Written    int `json:"written"`
	New        int `json:"new"`
	Removed    int `json:"removed"`
	Unrecorded struct {
		Errors   int `json:"errors"`
		Warnings int `json:"warnings"`
	} `json:"unrecorded"`
}

// TallyPart is what bondstone report counts.
type TallyPart struct {
	Nodes      []TypeCount     `json:"nodes"`
	Coverage   []CoverageCount `json:"coverage"`
	Waivers    WaiverCounts    `json:"waivers"`
	Known      KnownCounts     `json:"known"`
	Exemptions []KeyCount      `json:"exemptions"` // nil without a base
	Violations int             `json:"-"`          // how many violations are exempted
}

// TypeCount counts the nodes of one type.
type TypeCount struct {
	Type     string        `json:"type"`
	Count    int           `json:"count"`
	Statuses []StatusCount `json:"statuses"` // nil for a type without a lifecycle
}

// StatusCount counts the nodes of one type in one status.
type StatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

// CoverageCount counts the nodes of one code-traceable type that need code, and those tagged.
type CoverageCount struct {
	Type      string `json:"type"`
	NeedsCode int    `json:"needs-code"`
	Tagged    int    `json:"tagged"`
	Percent   *int   `json:"percent"` // nil when no node needs code
}

// WaiverCounts counts the waivers of the profile by state.
type WaiverCounts struct {
	Holding  int              `json:"holding"`
	Unused   int              `json:"unused"`
	Expiring []ExpiringWaiver `json:"expiring"`
	Days     int              `json:"days"`
	Expired  int              `json:"expired"`
	Invalid  int              `json:"invalid"`
}

// ExpiringWaiver is a waiver that expires within the days of the run.
type ExpiringWaiver struct {
	Rule  string  `json:"rule"`
	Node  *string `json:"node"`
	File  *string `json:"file"`
	All   *bool   `json:"all"`
	Until string  `json:"until"`
}

// KnownCounts counts the entries of the list of known violations.
type KnownCounts struct {
	Entries   int         `json:"entries"`
	Matched   int         `json:"matched"`
	Unmatched int         `json:"unmatched"`
	Rules     []RuleCount `json:"rules"`
}

// RuleCount counts the matched entries of one rule.
type RuleCount struct {
	Rule  string `json:"rule"`
	Count int    `json:"count"`
}

// KeyCount counts the violations that the trailers of one key exempt, and names the commits that
// carry them: nil for the next commit.
type KeyCount struct {
	Key     string    `json:"key"`
	Count   int       `json:"count"`
	Commits []*string `json:"commits"`
}

// SARIFPart is what a SARIF log says of each rule or check that has a result.
type SARIFPart struct {
	Rules map[string]SARIFRule
}

// SARIFRule is the description and the effective severity of a rule or a check.
type SARIFRule struct {
	Description string
	Severity    Severity
}

// ContextPart is what bondstone context lists, every value as text.
type ContextPart struct {
	Files    []ContextFile
	Nodes    []ContextNode
	Rules    []ContextRule
	NoChange bool // with a base and no file given: the change touches no file
	// Refused says why a path given was refused; nothing is listed then.
	Refused *EnvError
}

// ContextFile is one file at hand.
type ContextFile struct {
	Path     string
	Change   string // added, modified or deleted
	Code     bool
	Document string // its id, or ""
	View     string // the view that generates it, or ""
	Tags     []ContextTag
}

// ContextTag is one tag of a code file at hand.
type ContextTag struct {
	Line int      `json:"line"`
	IDs  []string `json:"ids"`
}

// ContextNode is one listed node.
type ContextNode struct {
	ID        string
	Type      string // its full name
	Title     string
	Status    string // "" for none
	File      string
	Line      int    // of an item's heading; 0 for a document
	Document  string // the id of an item's document; "" for a document
	Reasons   []ContextReason
	Immutable *ContextImmutable
	Changed   *bool // nil without a base
	Next      []ContextNext
}

// ContextReason is why a node is listed. Only the fields of its kind are set.
type ContextReason struct {
	Reason string // file, tagged, document or link
	File   string
	Line   int
	Items  []string
	Source string
	Link   string
	Target string
}

// ContextImmutable says that a document may no longer be edited.
type ContextImmutable struct {
	Status    string   `json:"status"`
	Fields    []string `json:"fields"`
	Supersede bool     `json:"supersede"`
}

// ContextNext is the next item of one item type of a document.
type ContextNext struct {
	Type    string
	ID      string // "" when it needs the item's title or fields
	Pattern string
	Section string
	Heading string
}

// ContextRule is a diff rule that a change of the files at hand sets off.
type ContextRule struct {
	Rule     string
	Severity string
	Files    []string
	Require  any    // as written
	Hint     string // the hint on the change as a whole, or ""
	Nodes    []ContextRuleNode
}

// ContextRuleNode is a node that a diff rule will ask to change.
type ContextRuleNode struct {
	ID      string
	Changed *bool // nil without a base
	Hint    string
}

// EditPart is what an editing command did, or why it refused.
type EditPart struct {
	Changes []EditChange // in the order of the text output
	DryRun  bool
	Refused *EnvError // why the command refused, or nil
	Line    string    // the lines of text of the command, each ending in LF but the last
	// What the command adds, nil when it refused or the configuration is wrong.
	Document   *NewDocument // new and supersede
	Status     *StatusStep  // status
	Superseded *StatusStep  // supersede
	Moved      []LinkEntry  // supersede
	Kept       []LinkEntry  // supersede
	Waiver     *WaiverPart  // waive
}

// EditChange is one file that an editing command created, edited or wrote.
type EditChange struct {
	Action string   // created, edited or written
	File   string   // relative to the root, with /
	Nodes  []string // the ids created or changed in the file; empty for a view and the profile
	View   string   // the qualified name of a view, or ""
}

// NewDocument is the document that new or supersede created.
type NewDocument struct {
	ID           string
	Type         string // its full name
	Title        string
	Status       string // "" for a type without a lifecycle
	Owner        string // "" for a type that is not owned
	File         string
	Placeholders int
}

// StatusStep is a step that a node took.
type StatusStep struct {
	Node string
	File string // that of the node's document
	From string // "" for a status that was not written and has no default
	To   string
}

// LinkEntry is one link to a replaced document that supersede moved or kept.
type LinkEntry struct {
	Node   string // that holds the link
	File   string
	Link   string // the link's name as written
	Reason string // only of a kept link: finished, immutable or other tool
}

// WaiverPart is the waiver that waive added.
type WaiverPart struct {
	Rule   string // its full name
	Node   string
	File   string
	All    bool
	Until  string
	Reason string
	Drops  int // how many violations it drops on the date of the run
}

// GenChange is one file that bondstone gen wrote or deleted.
type GenChange struct {
	Action string `json:"action"` // written or deleted
	File   string `json:"file"`
	View   string `json:"view"` // the qualified name of the view
}

// ViewCounts counts the views that gen wrote, the files it deleted, the views that were
// current, and those that it did not write.
type ViewCounts struct {
	Written   int `json:"written"`
	Deleted   int `json:"deleted"`
	Unchanged int `json:"unchanged"`
	Unwritten int `json:"unwritten"`
}

// GenPart is what bondstone gen did.
type GenPart struct {
	Changes []GenChange
	Views   *ViewCounts // nil while the configuration is wrong
}

// PacksPart is what bondstone packs lists.
type PacksPart struct {
	Library    *string // the library read, or nil when none is installed
	LookedIn   []string
	Sources    []SourceLine
	Components []ComponentLine
}

// SourceLine is one git source, as packs lists it or update fetched it.
type SourceLine struct {
	Git, Ref, Path string // the URL without user info; path is "" for the root
	Commit         string // the commit that pins it, or "" without a pin
	Fetched        bool   // the folder of fetched sources holds that commit
}

// ComponentLine is one copy of a component that packs lists.
type ComponentLine struct {
	Kind        string
	Name        string
	Version     *string
	Source      string // repository, git or library
	Description *string
	Used        bool
	Pin         *string // pinned, not pinned, differs or not installed
	NamedBy     []string
	// Git, Ref and Path name the git source of a copy from one; else "".
	Git, Ref, Path string
}

// State says, for people, whether the copy is in use and how its pin stands.
func (c ComponentLine) State() string {
	switch {
	case c.Pin != nil && *c.Pin == "not installed":
		return "pinned, not installed"
	case !c.Used:
		return "available"
	case c.Pin == nil:
		return "in use"
	case *c.Pin == "differs":
		return "in use, differs from its pin"
	}
	return "in use, " + *c.Pin
}

// PinCounts counts the pins that an update changed and left alone.
type PinCounts struct {
	Pinned    int `json:"pinned"`
	Moved     int `json:"moved"`
	Unpinned  int `json:"unpinned"`
	Unchanged int `json:"unchanged"`
}

// UpdatePart is what bondstone update did.
type UpdatePart struct {
	Changes []pins.Change
	Pins    PinCounts
	// SourceChanges and Sources are those of the pins of git sources, and Fetched the commits
	// that --restore fetched.
	SourceChanges []pins.SourceChange
	Sources       PinCounts
	Fetched       []SourceLine
	ShowSources   bool      // the configuration lists a source, or the file pinned one
	Refused       *EnvError // a name that nothing has
	Restored      *int      // with --restore: how many components were verified
}
