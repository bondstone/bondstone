package rules

import (
	"fmt"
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

// Diff runs every diff rule in use, but those that are ignored, on the change from the base to
// the working tree: a rule that something of the change sets off gives each violation of each
// of its requirements.
// bondstone: REQ-RUL-024, REQ-RUL-034
func Diff(r *repo.Repo, m *config.Model, g *documents.Graph, tagged map[string]bool, c *history.Change) []diag.Diagnostic {
	e := &evaluator{r: r, m: m, g: g, tagged: tagged, inv: buildInverse(g), change: c}
	e.baseTagged = sync.OnceValue(func() map[string]bool { return taggedIn(c.BaseRepo, m) })
	var out []diag.Diagnostic
	for _, name := range m.RuleNames() {
		rule := m.RuleNamed(name)
		if rule == nil || rule.Kind != "diff" {
			continue
		}
		if sev, set := m.Severity(name); set && sev == diag.Ignore {
			continue
		}
		files := e.setOff(rule)
		if len(files) == 0 {
			continue
		}
		for i := range rule.Require {
			for _, v := range e.diffRequire(rule, &rule.Require[i], files) {
				out = append(out, diagnostic(rule, v))
			}
		}
	}
	return out
}

// setOff gives the files that set a rule off, sorted: those of each change that a trigger of
// the rule matches, of the kinds it names, or of any kind when it names none. Without any the
// rule is not set off.
// bondstone: REQ-RUL-026
func (e *evaluator) setOff(rule *config.Rule) []string {
	files := map[string]bool{}
	for _, tr := range rule.On {
		wanted := func(kind string) bool { return len(tr.Changes) == 0 || slices.Contains(tr.Changes, kind) }
		switch {
		case tr.Code:
			for _, f := range e.change.Files {
				if wanted(f.Kind) && e.isCode(f) {
					files[f.Path] = true
				}
			}
		case tr.Nodes != nil:
			for _, c := range e.change.Nodes {
				if wanted(c.Kind) && e.seen(c).match(tr.Nodes, c.Node) {
					files[c.Node.Document.Path] = true
				}
			}
		default:
			for _, f := range e.change.Files {
				if wanted(f.Kind) && matchesAny(tr.Paths, f.Path) {
					files[f.Path] = true
				}
			}
		}
	}
	return sortedKeys(files)
}

// isCode tells whether the profile reads a changed file as code, in the working tree, or at the
// base when it was deleted.
// bondstone: REQ-RUL-026
func (e *evaluator) isCode(f history.FileChange) bool {
	if e.codeNow == nil {
		e.codeNow, e.codeThen = setOf(code.Files(e.r, e.m)), setOf(code.Files(e.change.BaseRepo, e.m))
	}
	if f.Kind == history.Deleted {
		return e.codeThen[f.Path]
	}
	return e.codeNow[f.Path]
}

// seen gives the evaluator that judges a changed node: a deleted node is seen as the base has
// it, every other as the change leaves it.
// bondstone: REQ-RUL-026
func (e *evaluator) seen(c history.NodeChange) *evaluator {
	if c.Kind == history.Deleted {
		return e.atBase()
	}
	return e
}

// atBase gives an evaluator over the base commit, whose tags are those of its code.
func (e *evaluator) atBase() *evaluator {
	if e.before == nil {
		e.before = &evaluator{r: e.change.BaseRepo, m: e.m, g: e.change.BaseGraph,
			inv: buildInverse(e.change.BaseGraph), change: e.change, baseTagged: e.baseTagged, ofBase: true}
	}
	return e.before
}

// diffRequire checks one requirement of a diff rule that these files set off. The switch only
// sends a requirement to the function that does what it asks.
func (e *evaluator) diffRequire(rule *config.Rule, req *config.Requirement, files []string) []violation {
	switch req.Asks {
	case "changed":
		return e.changedReq(rule, req, files)
	case "traced":
		return e.tracedReq(rule, req, files)
	case "exists":
		return e.existsReq(rule, req, files)
	case "linked":
		return e.linkedReq(rule, req)
	case "any":
		return e.anyReq(rule, req, files)
	}
	return nil
}

// changedReq counts the nodes that the change added or modified and that match, and breaks once,
// on the change as a whole, when there are too few or too many.
// bondstone: REQ-RUL-028
func (e *evaluator) changedReq(rule *config.Rule, req *config.Requirement, files []string) []violation {
	count := 0
	for _, c := range e.change.Nodes {
		if c.Kind != history.Deleted && e.match(req.Select, c.Node) {
			count++
		}
	}
	var message string
	switch {
	case count < req.Min && count == 0:
		message = fmt.Sprintf("no node that matches %s changed, where at least %d must", req.Select.Written, req.Min)
	case count < req.Min:
		message = fmt.Sprintf("%s %s changed, where at least %d must", nodesThat(count), req.Select.Written, req.Min)
	case req.Max >= 0 && count > req.Max:
		message = fmt.Sprintf("%s %s changed, where at most %d may", nodesThat(count), req.Select.Written, req.Max)
	default:
		return nil
	}
	return []violation{onChange(rule, files, message)}
}

// traced gives the documents traced from the code files among those that set a rule off, each
// with the code files that trace to it, sorted.
// bondstone: REQ-RUL-029
func (e *evaluator) traced(files []string) map[*documents.Document][]string {
	setOff := setOf(files)
	out := map[*documents.Document][]string{}
	for _, f := range e.change.Files {
		if !setOff[f.Path] || !e.isCode(f) {
			continue
		}
		for _, id := range e.touched(f) {
			for _, n := range e.tracedNodes(id) {
				d := e.tracedDocument(n)
				if from := out[d]; len(from) == 0 || from[len(from)-1] != f.Path {
					out[d] = append(from, f.Path)
				}
			}
		}
	}
	return out
}

// tracedNodes gives the nodes that a touched tag traces through one of its ids: those of the
// working tree with the id, or, when it names none there, those with the id that the change
// deleted, as the base has them; but a node whose type lists its status as retired.
// bondstone: REQ-RUL-029
func (e *evaluator) tracedNodes(id string) []*documents.Node {
	nodes := e.g.ByID[id]
	if len(nodes) == 0 {
		for _, n := range e.change.BaseGraph.ByID[id] {
			if e.change.KindOf(n) == history.Deleted {
				nodes = append(nodes, n)
			}
		}
	}
	var out []*documents.Node
	for _, n := range nodes {
		if ct := n.Type.Traits.CodeTraceable; ct == nil || !slices.Contains(ct.Retired, n.Status) {
			out = append(out, n)
		}
	}
	return out
}

// tracedDocument gives the document that a traced node stands for: its own, and for an item that
// the change deleted, its document as the change leaves it, or the deleted one when the change
// deleted that too.
// bondstone: REQ-RUL-029
func (e *evaluator) tracedDocument(n *documents.Node) *documents.Document {
	if n.Item && e.change.KindOf(n) == history.Deleted {
		if now := e.change.Head(n.Document.Node); now != nil {
			return now.Document
		}
	}
	return n.Document
}

// touched gives the ids that the change of one code file touches: the lines that differ of a
// modified file, and every tag of a file that was added or deleted. Both versions are read as a
// change compares them, with the tags and regions that the current profile gives.
// bondstone: REQ-RUL-029
func (e *evaluator) touched(f history.FileChange) []string {
	parse := func(read func(string) ([]byte, error)) *code.File {
		b, err := read(f.Path)
		if err != nil {
			b = nil
		}
		if len(b) > 0 && b[len(b)-1] != '\n' {
			b = append(b, '\n') // so that a CR at the very end is part of a line ending
		}
		return code.Parse(b, code.Marks(e.m, f.Path))
	}
	switch f.Kind {
	case history.Added:
		return code.AllCovering(parse(e.r.Content))
	case history.Deleted:
		return code.AllCovering(parse(e.change.BaseRepo.Read))
	}
	if e.whole {
		return throughout(parse(e.r.Content))
	}
	return code.Touched(parse(e.change.BaseRepo.Read), parse(e.r.Content))
}

// throughout gives the ids that a modified file touches when it counts as changed throughout:
// those of every tag, as for a file that is added.
// bondstone: REQ-AGT-006
func throughout(f *code.File) []string { return code.AllCovering(f) }

// tracedReq breaks on each traced document that matches and that the change did not touch, and,
// with min, once on the change as a whole when fewer than that many traced documents that match
// changed. A deleted document is seen as the base has it, and counts as changed.
// bondstone: REQ-RUL-030
func (e *evaluator) tracedReq(rule *config.Rule, req *config.Requirement, files []string) []violation {
	traced := e.traced(files)
	docs := make([]*documents.Document, 0, len(traced))
	for d := range traced {
		docs = append(docs, d)
	}
	slices.SortFunc(docs, func(a, b *documents.Document) int { return strings.Compare(a.Path, b.Path) })
	var out []violation
	changed := 0
	for _, d := range docs {
		kind := e.change.KindOf(d.Node)
		switch {
		case !e.seen(history.NodeChange{Node: d.Node, Kind: kind}).match(req.Select, d.Node):
		case kind != "":
			changed++
		default:
			v := ofNode(rule, d.Node, fmt.Sprintf("%s is traced from code that changed in %s, and did not change",
				d.Node.ID, someFiles(traced[d])), nil)
			v.files = traced[d]
			out = append(out, v)
		}
	}
	if req.HasMin && changed < req.Min {
		var how string
		switch changed {
		case 0:
			how = "no document that is traced from the changed code and matches"
		case 1:
			how = "1 document that is traced from the changed code and matches"
		default:
			how = fmt.Sprintf("%d documents that are traced from the changed code and match", changed)
		}
		out = append(out, onChange(rule, files, fmt.Sprintf("%s %s changed, where at least %d must", how, req.Select.Written, req.Min)))
	}
	return out
}

// nodesThat starts a count of the nodes that match a selector.
func nodesThat(count int) string {
	if count == 1 {
		return "1 node that matches"
	}
	return fmt.Sprintf("%d nodes that match", count)
}

// existsReq counts the nodes of the working tree that match, changed or not, and breaks once,
// on the change as a whole, when there are too few or too many.
// bondstone: REQ-RUL-031
func (e *evaluator) existsReq(rule *config.Rule, req *config.Requirement, files []string) []violation {
	count := 0
	for _, n := range e.g.Nodes {
		if e.match(req.Select, n) {
			count++
		}
	}
	found := fmt.Sprintf("%s %s exist", nodesThat(count), req.Select.Written)
	if count == 1 {
		found += "s"
	}
	var message string
	switch {
	case count < req.Min && count == 0:
		message = fmt.Sprintf("no node that matches %s exists, where at least %d must", req.Select.Written, req.Min)
	case count < req.Min:
		message = fmt.Sprintf("%s, where at least %d must", found, req.Min)
	case req.Max >= 0 && count > req.Max:
		message = fmt.Sprintf("%s, where at most %d may", found, req.Max)
	default:
		return nil
	}
	return []violation{onChange(rule, files, message)}
}

// linkedReq takes each node that the change added, modified or deleted and that matches, and
// breaks once on each node that one of them names under the link, or that names one of them
// when the link is an inverse, and that the change neither added nor modified.
// bondstone: REQ-RUL-032
func (e *evaluator) linkedReq(rule *config.Rule, req *config.Requirement) []violation {
	if req.Link == nil {
		return nil
	}
	namers := map[*documents.Node][]*documents.Node{} // each named node, and who names it
	var named []*documents.Node
	for _, c := range e.change.Nodes {
		if !e.seen(c).match(req.Select, c.Node) {
			continue
		}
		for _, n := range e.namedBy(c, req.Link) {
			if e.change.KindOf(n) != "" {
				continue
			}
			if namers[n] == nil {
				named = append(named, n)
			}
			namers[n] = append(namers[n], c.Node)
		}
	}
	var out []violation
	for _, n := range named {
		ids, files := map[string]bool{}, map[string]bool{}
		for _, by := range namers[n] {
			ids[by.ID], files[by.Document.Path] = true, true
		}
		v := ofNode(rule, n, fmt.Sprintf("%s is named under %s by %s, which changed, and did not change",
			n.ID, req.Link.Text, andNames(sortedKeys(ids))), nil)
		v.values = linkValues(n, req.Link.Text)
		v.files = sortedKeys(files)
		out = append(out, v)
	}
	return out
}

// namedBy gives the nodes of the working tree that a changed node names under a link, and,
// under an inverse, those that name it, each once. A deleted node has the links it had at the
// base, and is named by those that named it there; an id that names no node names nothing.
// bondstone: REQ-RUL-032
func (e *evaluator) namedBy(c history.NodeChange, ref *config.LinkRef) []*documents.Node {
	var out []*documents.Node
	seen := map[*documents.Node]bool{}
	add := func(nodes ...*documents.Node) {
		for _, n := range nodes {
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	if c.Kind != history.Deleted {
		for _, l := range e.linkedTo(c.Node, ref) {
			add(l.node)
		}
		return out
	}
	for _, use := range c.Node.Links {
		if containsLink(ref.Links, use.Link) {
			for _, t := range use.Targets {
				add(e.g.ByID[t.ID]...)
			}
		}
	}
	for _, lk := range ref.Inverses {
		for _, src := range e.atBase().inv[c.Node][lk] {
			add(e.g.ByID[src.ID]...)
		}
	}
	return out
}

// anyReq holds when one of its requirements gives no violation, and otherwise breaks once, on
// the change as a whole; what each of them found is not reported.
// bondstone: REQ-RUL-033
func (e *evaluator) anyReq(rule *config.Rule, req *config.Requirement, files []string) []violation {
	for i := range req.Any {
		if len(e.diffRequire(rule, &req.Any[i], files)) == 0 {
			return nil
		}
	}
	return []violation{onChange(rule, files, fmt.Sprintf("none of the %d requirements under any holds", len(req.Any)))}
}

// onChange gives a violation on the change as a whole: at no file, on no node and with no
// detail, its message naming the files that set the rule off.
// bondstone: REQ-RUL-024
func onChange(rule *config.Rule, files []string, message string) violation {
	return violation{rule: rule, message: someFiles(files) + " set the rule off, and " + message, files: files}
}

// someFiles names the first three of some files, sorted, and says how many more there are.
// bondstone: REQ-OUT-001
func someFiles(files []string) string {
	switch more := len(files) - 3; {
	case more <= 0:
		return andNames(files)
	case more == 1:
		return strings.Join(files[:3], ", ") + " and 1 more file"
	default:
		return fmt.Sprintf("%s and %d more files", strings.Join(files[:3], ", "), more)
	}
}

// andNames joins names as a sentence does: a, b and c.
func andNames(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func setOf(list []string) map[string]bool {
	out := make(map[string]bool, len(list))
	for _, s := range list {
		out[s] = true
	}
	return out
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

// taggedIn gives the ids that a tag covering code names in the code of a repository, read with
// the current profile.
// bondstone: REQ-RUL-027
func taggedIn(r *repo.Repo, m *config.Model) map[string]bool {
	out := map[string]bool{}
	for _, path := range code.Files(r, m) {
		b, err := r.Read(path)
		if err != nil {
			continue
		}
		for _, id := range code.AllCovering(code.Parse(b, code.Marks(m, path))) {
			out[id] = true
		}
	}
	return out
}
