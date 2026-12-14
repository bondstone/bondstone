package diag

// The writers of what bondstone context lists, and of how explain says a node is written.

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// writeContextText writes what context lists for people: the base, a line for each file at hand
// and for each node with its reasons, with what is to be known of the node on indented lines,
// each diff rule with what it will ask, the problems of the configuration and the summary.
// bondstone: REQ-AGT-008
func writeContextText(b *strings.Builder, r *Report) {
	c := r.Context
	if r.Base != nil {
		writeBase(b, r.Base)
	}
	if c.NoChange {
		for _, d := range r.Diagnostics {
			b.WriteString(Line(d))
		}
		b.WriteString("The change touches no file since the base.\n")
		return
	}
	for _, f := range c.Files {
		b.WriteString(contextFileLine(f))
	}
	for _, n := range c.Nodes {
		writeContextNode(b, n)
	}
	asked := map[string]bool{}
	for _, rule := range c.Rules {
		fmt.Fprintf(b, "%s (%s): set off by %s\n", rule.Rule, rule.Severity, strings.Join(rule.Files, ", "))
		for _, n := range rule.Nodes {
			asked[n.ID] = true
			already := ""
			if n.Changed != nil && *n.Changed {
				already = ", changed already"
			}
			fmt.Fprintf(b, "  %s must change%s. Hint: %s\n", n.ID, already, n.Hint)
		}
		if rule.Hint != "" {
			fmt.Fprintf(b, "  Hint: %s\n", rule.Hint)
		}
	}
	for _, d := range r.Diagnostics {
		b.WriteString(Line(d))
	}
	verb := "ask"
	if len(c.Rules) == 1 {
		verb = "asks"
	}
	fmt.Fprintf(b, "%s for %s; %s %s about %s.\n", count(len(c.Nodes), "node"), count(len(c.Files), "file"),
		count(len(c.Rules), "diff rule"), verb, count(len(asked), "node"))
}

// contextFileLine writes what is known of one file at hand.
// bondstone: REQ-AGT-008
func contextFileLine(f ContextFile) string {
	line := f.Path + ": " + f.Change
	if f.Code {
		line += ", code"
	}
	if f.Document != "" {
		line += ", document " + f.Document
	}
	if f.View != "" {
		line += ", view " + f.View
	}
	var tags []string
	for _, t := range f.Tags {
		for _, id := range t.IDs {
			tags = append(tags, fmt.Sprintf("%s at line %d", id, t.Line))
		}
	}
	if len(tags) > 0 {
		line += ", tags " + strings.Join(tags, ", ")
	}
	return line + "\n"
}

// writeContextNode writes one listed node with its reasons, then whether it may still be
// edited, the next item of each of its item types and whether it changed.
// bondstone: REQ-AGT-008
func writeContextNode(b *strings.Builder, n ContextNode) {
	title, status, at := n.Title, n.Status, n.File
	if title != "" {
		title = " " + title
	}
	if status == "" {
		status = "none"
	}
	if n.Line > 0 {
		at = fmt.Sprintf("%s:%d", n.File, n.Line)
	}
	reasons := make([]string, len(n.Reasons))
	for i, r := range n.Reasons {
		switch r.Reason {
		case "file":
			reasons[i] = "among the files"
		case "tagged":
			reasons[i] = fmt.Sprintf("tagged in %s:%d", r.File, r.Line)
		case "document":
			reasons[i] = "holds " + strings.Join(r.Items, ", ")
		case "link":
			reasons[i] = r.Source + " " + r.Link + " " + r.Target
		}
	}
	fmt.Fprintf(b, "%s%s (%s, %s) in %s: %s\n", n.ID, title, n.Type, status, at, strings.Join(reasons, "; "))
	if im := n.Immutable; im != nil {
		then := "it may no longer be edited"
		if im.Supersede {
			then = "replace it with bondstone supersede " + n.ID + " <title>"
		}
		fmt.Fprintf(b, "  immutable while %s: only %s may change; %s\n", im.Status, andNames(im.Fields), then)
	}
	for _, next := range n.Next {
		id := next.ID
		if id == "" {
			id = "an id of the pattern " + next.Pattern
		}
		fmt.Fprintf(b, "  next %s: %s as \"%s\" in the section %s\n", next.Type, id, next.Heading, next.Section)
	}
	if n.Changed != nil && *n.Changed {
		b.WriteString("  changed since the base\n")
	}
}

// andNames joins names as a sentence does: a, b and c.
func andNames(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// jsonContext is the report of context: the keys that every report starts with, then those of
// context, which are left out when it listed nothing, or why it refused.
type jsonContext struct {
	Version     int              `json:"version"`
	Command     string           `json:"command"`
	Outcome     string           `json:"outcome"`
	Diagnostics []jsonDiagnostic `json:"diagnostics"`
	Summary     Summary          `json:"summary"`
	*jsonContextLists
	Refused *jsonError `json:"refused,omitempty"`
}

type jsonContextLists struct {
	Base  *jsonContextBase  `json:"base"`
	Files []jsonContextFile `json:"files"`
	Nodes []jsonContextNode `json:"nodes"`
	Rules []jsonContextRule `json:"rules"`
}

type jsonContextBase struct {
	Commit string `json:"commit"`
}

type jsonContextFile struct {
	File     string       `json:"file"`
	Change   string       `json:"change"`
	Code     bool         `json:"code"`
	Document *string      `json:"document"`
	View     *string      `json:"view"`
	Tags     []ContextTag `json:"tags"`
}

type jsonContextNode struct {
	ID        string              `json:"id"`
	Type      string              `json:"type"`
	Title     string              `json:"title"`
	Status    *string             `json:"status"`
	File      string              `json:"file"`
	Line      *int                `json:"line"`
	Document  *string             `json:"document"`
	Reasons   []jsonContextReason `json:"reasons"`
	Immutable *ContextImmutable   `json:"immutable"`
	Changed   *bool               `json:"changed"`
	Next      []jsonContextNext   `json:"next"`
}

type jsonContextReason struct {
	Reason string   `json:"reason"`
	File   *string  `json:"file"`
	Line   *int     `json:"line"`
	Items  []string `json:"items"`
	Source *string  `json:"source"`
	Link   *string  `json:"link"`
	Target *string  `json:"target"`
}

type jsonContextNext struct {
	Type    string  `json:"type"`
	ID      *string `json:"id"`
	Pattern string  `json:"pattern"`
	Section string  `json:"section"`
	Heading string  `json:"heading"`
}

type jsonContextRule struct {
	Rule     string                `json:"rule"`
	Severity string                `json:"severity"`
	Files    []string              `json:"files"`
	Require  any                   `json:"require"`
	Hint     *string               `json:"hint"`
	Nodes    []jsonContextRuleNode `json:"nodes"`
}

type jsonContextRuleNode struct {
	ID      string `json:"id"`
	Changed *bool  `json:"changed"`
	Hint    string `json:"hint"`
}

// writeContextJSON writes what context lists, after the keys that every report has: base,
// files, nodes and rules, each list present when there is nothing in it, and a key that does
// not apply null.
// bondstone: REQ-AGT-009
func writeContextJSON(w io.Writer, r *Report, head jsonReport) error {
	for _, d := range r.Diagnostics {
		head.Diagnostics = append(head.Diagnostics, toJSON(d))
	}
	out := jsonContext{Version: head.Version, Command: head.Command, Outcome: head.Outcome,
		Diagnostics: head.Diagnostics, Summary: head.Summary}
	c := r.Context
	if c.Refused != nil {
		out.Refused = &jsonError{Message: c.Refused.Message, Hint: c.Refused.Hint}
		return encode(w, out)
	}
	lists := &jsonContextLists{Files: []jsonContextFile{}, Nodes: []jsonContextNode{}, Rules: []jsonContextRule{}}
	if r.Base != nil {
		lists.Base = &jsonContextBase{Commit: r.Base.Commit}
	}
	for _, f := range c.Files {
		tags := f.Tags
		if tags == nil {
			tags = []ContextTag{}
		}
		lists.Files = append(lists.Files, jsonContextFile{File: f.Path, Change: f.Change, Code: f.Code,
			Document: orNull(f.Document), View: orNull(f.View), Tags: tags})
	}
	for _, n := range c.Nodes {
		jn := jsonContextNode{ID: n.ID, Type: n.Type, Title: n.Title, Status: orNull(n.Status), File: n.File,
			Line: lineOrNull(n.Line), Document: orNull(n.Document), Reasons: []jsonContextReason{},
			Immutable: n.Immutable, Changed: n.Changed, Next: []jsonContextNext{}}
		for _, reason := range n.Reasons {
			jn.Reasons = append(jn.Reasons, jsonContextReason{Reason: reason.Reason, File: orNull(reason.File),
				Line: lineOrNull(reason.Line), Items: reason.Items, Source: orNull(reason.Source),
				Link: orNull(reason.Link), Target: orNull(reason.Target)})
		}
		for _, next := range n.Next {
			jn.Next = append(jn.Next, jsonContextNext{Type: next.Type, ID: orNull(next.ID), Pattern: next.Pattern,
				Section: next.Section, Heading: next.Heading})
		}
		lists.Nodes = append(lists.Nodes, jn)
	}
	for _, rule := range c.Rules {
		jr := jsonContextRule{Rule: rule.Rule, Severity: rule.Severity, Files: rule.Files, Require: rule.Require,
			Hint: orNull(rule.Hint), Nodes: []jsonContextRuleNode{}}
		for _, n := range rule.Nodes {
			jr.Nodes = append(jr.Nodes, jsonContextRuleNode{ID: n.ID, Changed: n.Changed, Hint: n.Hint})
		}
		lists.Rules = append(lists.Rules, jr)
	}
	out.jsonContextLists = lists
	return encode(w, out)
}

// lineOrNull writes a line that is not there, which is 0, as null.
func lineOrNull(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}

// encode writes a value as the machine output does: indented by two spaces, without HTML
// escaping, ending in LF.
// bondstone: REQ-AGT-009
func encode(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// WrittenJSON gives how a node of a type is written as the machine output of explain writes it.
// bondstone: REQ-RUL-035
func WrittenJSON(w Written) Object {
	var set, keys, tool any
	if w.Set != nil {
		set = w.Set
	}
	if w.Keys != nil {
		keys = w.Keys
	}
	if w.Tool != "" {
		tool = w.Tool
	}
	return Object{{"by", w.By}, {"set", set}, {"keys", keys}, {"tool", tool}}
}
