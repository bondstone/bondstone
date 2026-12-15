package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/export"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/views"
)

const graphName = "graph"

// runGraph runs bondstone graph: it checks the configuration as profile check does, judging its
// waivers at the date of the run, --date or today in UTC, and stops on an error; then it reads the
// documents, the files of other tools and the code tags as check does, with every diagnostic of
// them dropped, and exports the graph, or the part around the ids given. It runs no rule, view or
// history, and writes no file. Every report it gives has a graph part, so that graph is always a
// key of its machine output.
// bondstone: CMD-graph, REQ-GRA-008, REQ-GRA-009
func runGraph(e *env) *diag.Report {
	m, diags, envErr := loadVerified(e)
	if envErr != nil {
		report := diag.NewEnvReport(graphName, envErr)
		report.Graph = &diag.GraphPart{}
		return report
	}
	diags = gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: e.repo.Present})
	report := diag.NewReport(graphName, diags, nil, false)
	report.Graph = &diag.GraphPart{}
	if report.Summary.Errors > 0 {
		return report
	}
	_, _, g := documents.Check(e.repo, m)
	whole := export.Whole(e.repo, m, g)
	if len(e.opts.names) == 0 {
		report.Graph.Export = whole
		return report
	}
	depth := 1
	if e.opts.depth != nil {
		depth, _ = depthOf(*e.opts.depth)
	}
	part, missing := export.Around(whole, e.opts.names, depth)
	if len(missing) > 0 {
		report.Outcome = diag.Violations
		report.Graph.Refused = refusedIDs(missing)
		return report
	}
	report.Graph.Export = part
	return report
}

// depthOf reads --depth, a whole number from 0, or says why it is none.
// bondstone: REQ-GRA-004
func depthOf(given string) (int, string) {
	if depth, err := strconv.Atoi(given); err == nil && wholeNumber.MatchString(given) {
		return depth, ""
	}
	return 0, fmt.Sprintf("--depth takes a number of steps, and was given %q", given)
}

// misusedDepth says why the --depth of graph cannot be taken as given: it is a whole number from
// 0, and given only with ids. It gives "" when it can, and for every other command.
// bondstone: REQ-GRA-004
func misusedDepth(name string, o options) string {
	if name != graphName || o.depth == nil {
		return ""
	}
	if _, msg := depthOf(*o.depth); msg != "" {
		return msg
	}
	if len(o.names) == 0 {
		return "--depth is given only with ids"
	}
	return ""
}

// refusedIDs says that ids name no node: each one in the natural order, joined as a sentence.
// bondstone: REQ-GRA-004
func refusedIDs(ids []string) *diag.EnvError {
	verb := "names"
	if len(ids) > 1 {
		verb = "name"
	}
	list := strings.Join(ids, ", ")
	if n := len(ids); n > 1 {
		list = strings.Join(ids[:n-1], ", ") + " and " + ids[n-1]
	}
	return &diag.EnvError{Message: fmt.Sprintf("%s %s no node", list, verb),
		Hint: "Give the ids of nodes that exist; bondstone graph without ids lists every node."}
}

// writeGraphStreams writes what graph gave in text or as a flowchart. Text holds the graph and the
// problems of the configuration on standard output. A flowchart is alone on standard output, and
// the problems of the configuration go to standard error as lines of text, with the summary line
// only when the configuration is wrong. A refusal goes to standard error in both.
// bondstone: REQ-GRA-007
func writeGraphStreams(stdout, stderr io.Writer, format string, report *diag.Report) {
	switch {
	case report.Graph.Refused != nil:
		diag.WriteRefusal(stderr, report.Command, report.Graph.Refused)
	case format != "mermaid":
		diag.WriteText(stdout, report)
	default:
		diag.WriteGraphProblems(stderr, report)
		if x := report.Graph.Export; x != nil {
			diag.WriteMermaid(stdout, x, views.Less)
		}
	}
}
