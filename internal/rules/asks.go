package rules

import (
	"slices"
	"strings"
	"sync"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/repo"
)

// Ask is what one diff rule that a change sets off asks of it.
type Ask struct {
	Rule  *config.Rule
	Files []string // those that set it off
	Nodes []AskedNode
	Whole *diag.Diagnostic // what it asks of the change as a whole, or nil
}

// AskedNode is a node that a rule asks to change, with the diagnostic that a violation on it
// would give.
type AskedNode struct {
	Node       *documents.Node
	Diagnostic diag.Diagnostic
}

// Asks gives, for each diff rule in use that is not ignored and that the change sets off, what
// it asks: every node that it names, whether it changed already or not, and, for a requirement
// that names none, what it asks of the change as a whole. It judges through the evaluator of
// the check, with every tag of a modified code file tracing, and with codeNow as the code files
// of the working tree, so that a file that is not written yet can be one. No trailer is read,
// and nothing is found broken.
// bondstone: REQ-AGT-006
func Asks(r *repo.Repo, m *config.Model, g *documents.Graph, tagged map[string]bool, c *history.Change, codeNow map[string]bool) []Ask {
	e := &evaluator{r: r, m: m, g: g, tagged: tagged, inv: buildInverse(g), change: c, whole: true,
		codeNow: map[string]bool{}, codeThen: map[string]bool{}}
	for path := range codeNow {
		e.codeNow[path] = codeNow[path]
	}
	if c.BaseRepo != nil {
		e.codeThen = setOf(code.Files(c.BaseRepo, m))
	}
	e.baseTagged = sync.OnceValue(func() map[string]bool { return taggedIn(c.BaseRepo, m) })
	var out []Ask
	for _, name := range m.RuleNames() {
		rule := m.RuleNamed(name)
		if rule == nil || rule.Kind != "diff" {
			continue
		}
		if sev, _ := m.Severity(name); sev == diag.Ignore {
			continue
		}
		files := e.setOff(rule)
		if len(files) == 0 {
			continue
		}
		ask := Ask{Rule: rule, Files: files}
		for i := range rule.Require {
			e.ask(&ask, &rule.Require[i])
		}
		out = append(out, ask)
	}
	return out
}

// ask adds what one requirement of a rule names. The switch only sends a requirement to what
// adds its nodes; one that names no node, any too, since it asks only one of several things,
// asks of the change as a whole.
// bondstone: REQ-AGT-006
func (e *evaluator) ask(a *Ask, req *config.Requirement) {
	switch req.Asks {
	case "traced":
		e.askTraced(a, req)
	case "linked":
		e.askLinked(a, req)
	case "changed", "exists", "any":
		a.wholeChange()
	}
}

// wholeChange notes that a rule asks something of the change as a whole, with the hint that a
// violation on it would give.
// bondstone: REQ-AGT-006
func (a *Ask) wholeChange() {
	d := diagnostic(a.Rule, onChange(a.Rule, a.Files, ""))
	a.Whole = &d
}

// name lists a node that a rule asks to change, once.
func (a *Ask) name(v violation) {
	if v.node.ID == "" || slices.ContainsFunc(a.Nodes, func(n AskedNode) bool { return n.Node == v.node }) {
		return
	}
	a.Nodes = append(a.Nodes, AskedNode{Node: v.node, Diagnostic: diagnostic(a.Rule, v)})
}

// askTraced names each traced document that the selector matches, in the order of their paths.
// When there are fewer than min, the rule asks of the change as a whole too.
// bondstone: REQ-AGT-006
func (e *evaluator) askTraced(a *Ask, req *config.Requirement) {
	var docs []*documents.Document
	for d := range e.traced(a.Files) {
		if e.seen(history.NodeChange{Node: d.Node, Kind: e.change.KindOf(d.Node)}).match(req.Select, d.Node) {
			docs = append(docs, d)
		}
	}
	slices.SortFunc(docs, func(x, y *documents.Document) int { return strings.Compare(x.Path, y.Path) })
	for _, d := range docs {
		a.name(ofNode(a.Rule, d.Node, "", nil))
	}
	if req.HasMin && len(docs) < req.Min {
		a.wholeChange()
	}
}

// askLinked names each node that a changed node which the selector matches names under the
// link, or that names it under an inverse, in the order of first naming.
// bondstone: REQ-AGT-006
func (e *evaluator) askLinked(a *Ask, req *config.Requirement) {
	if req.Link == nil {
		return
	}
	for _, c := range e.change.Nodes {
		if !e.seen(c).match(req.Select, c.Node) {
			continue
		}
		for _, n := range e.namedBy(c, req.Link) {
			v := ofNode(a.Rule, n, "", nil)
			v.values = linkValues(n, req.Link.Text)
			a.name(v)
		}
	}
}
