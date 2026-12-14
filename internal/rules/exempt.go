package rules

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/trailer"
)

// Exemptions is what a check against a base reads once to exempt violations of diff rules: the
// commits of the change and their trailers, and what the check read of the working tree.
type Exemptions struct {
	r      *repo.Repo
	m      *config.Model
	g      *documents.Graph
	tagged map[string]bool
	change *history.Change
	// steps are the commits of the change, ancestors first, then the work that is not committed.
	steps []*step

	whole  *evaluator // of the whole change, made when needed
	trees  map[string]*repo.Repo
	graphs map[*repo.Repo]*documents.Graph
	none   *repo.Repo // without a file: what a commit without a parent is compared with
}

// step is a commit of the change, or the work that is not committed, with its trailers.
type step struct {
	commit   string   // its id, or "" for the work that is not committed
	parents  []string // the commits it is compared with
	trailers []trailer.Trailer

	changes []*history.Change // what it did to the files, against each parent; made when needed
	nodes   map[string]bool   // the ids of the nodes it changed; made when needed
}

// ReadExemptions reads the commits of the change from base and the trailers of their messages,
// and takes those given on the command line for the work that is not committed. It reports the
// trailers that are malformed.
func ReadExemptions(r *repo.Repo, m *config.Model, g *documents.Graph, tagged map[string]bool, change *history.Change, base string, given []string) (*Exemptions, []diag.Diagnostic, *diag.EnvError) {
	head, commits, env := repo.ChangeCommits(r.Root, base)
	if env != nil {
		return nil, nil, env
	}
	x := &Exemptions{r: r, m: m, g: g, tagged: tagged, change: change,
		trees: map[string]*repo.Repo{}, graphs: map[*repo.Repo]*documents.Graph{r: g},
		none: &repo.Repo{Root: r.Root, Files: map[string]repo.Entry{}}}
	keys, ids := m.ExemptKeys(), g.IDs()
	var malformed []diag.Diagnostic
	add := func(s *step, trailers []trailer.Trailer) {
		good, bad := wellFormed(s.commit, trailers, ids)
		s.trailers, malformed = good, append(malformed, bad...)
		x.steps = append(x.steps, s)
	}
	for _, c := range commits {
		add(&step{commit: c.ID, parents: c.Parents}, trailer.Read(c.Message, keys))
	}
	// As of a message, only the trailers whose key a rule names are read.
	var next []trailer.Trailer
	for _, s := range given {
		if t, ok := trailer.Given(s); ok && slices.ContainsFunc(keys, func(k string) bool { return strings.EqualFold(k, t.Key) }) {
			next = append(next, t)
		}
	}
	add(&step{parents: []string{head}}, next)
	return x, malformed, nil
}

// wellFormed gives the trailers of a commit, or those given on the command line when commit is
// "", that are not malformed, and for each of the others an error on the change as a whole. Only
// the former exempt anything.
// bondstone: REQ-EXM-002
func wellFormed(commit string, trailers []trailer.Trailer, ids map[string]bool) (good []trailer.Trailer, malformed []diag.Diagnostic) {
	from := "given with --trailer"
	if commit != "" {
		from = "of commit " + commit[:12]
	}
	for _, t := range trailers {
		problems := trailer.Problems(t, func(id string) bool { return ids[id] })
		if len(problems) == 0 {
			good = append(good, t)
			continue
		}
		// Each byte that is not UTF-8 is written as U+FFFD, so that every output stays UTF-8.
		written := string([]rune(t.Written))
		malformed = append(malformed, diag.Diagnostic{
			Rule:     diag.ExemptionMalformed,
			Severity: diag.Error,
			Message:  fmt.Sprintf("the trailer \"%s\" %s %s", written, from, andNames(problems)),
			Hint: fmt.Sprintf("Write the trailer as \"%[1]s: <reason>\", or as \"%[1]s: [<ids>] <reason>\" with the ids of "+
				"existing nodes, and reword the commit's message, such as with git commit --amend for the last commit.", t.Key),
			Detail: &written,
		})
	}
	return good, malformed
}

// Apply gives the diagnostics that the gate let through, with every violation that a trailer
// exempts listed as info, whatever its severity, with each trailer that exempts it. It comes
// after severities and waivers, so a violation that a waiver dropped is not listed. It closes
// what it opened to read the commits, so it runs once.
// bondstone: REQ-EXM-005, REQ-EXM-007
func (x *Exemptions) Apply(diags []diag.Diagnostic) ([]diag.Diagnostic, *diag.EnvError) {
	defer x.close()
	out := slices.Clone(diags)
	for i := range out {
		key := ExemptKey(x.m, out[i])
		if key == "" {
			continue
		}
		exempting, env := x.byCommits(key, out[i])
		if env != nil {
			return nil, env
		}
		maps.Copy(exempting, x.byName(key, out[i]))
		if list := x.listed(exempting); len(list) > 0 {
			out[i].Severity, out[i].Suppressed, out[i].Exemptions = diag.Info, "exempted", list
		}
	}
	return out, nil
}

// ExemptKey gives the trailer key that exempts a violation: the key that its diff rule names
// under exempt, the key that resets the list of known violations for an added entry, and none
// for any other.
// bondstone: REQ-ADO-014
func ExemptKey(m *config.Model, d diag.Diagnostic) string {
	if d.Rule == diag.KnownAdded {
		return config.ResetKey
	}
	if rule := m.RuleNamed(d.Rule); rule != nil && rule.Kind == "diff" {
		return rule.Exempt
	}
	return ""
}

// Commits gives the commits of the change in the order that exemptions list them.
func (x *Exemptions) Commits() []string {
	var out []string
	for _, s := range x.steps {
		if s.commit != "" {
			out = append(out, s.commit)
		}
	}
	return out
}

// listChanges gives the steps that changed the list of known violations, which cause each of its
// added entries: work not committed counts as the next commit.
// bondstone: REQ-ADO-014
func (x *Exemptions) listChanges() ([]*step, *diag.EnvError) {
	var out []*step
	for _, s := range x.steps {
		if env := x.compare(s); env != nil {
			return nil, env
		}
		if slices.ContainsFunc(s.files(), func(f history.FileChange) bool { return f.Path == config.KnownPath }) {
			out = append(out, s)
		}
	}
	return out, nil
}

// listed gives trailers as a diagnostic lists them, each once: in the order of their commits,
// those of the next commit last.
// bondstone: REQ-EXM-005
func (x *Exemptions) listed(exempting map[*trailer.Trailer]bool) []diag.Exemption {
	var out []diag.Exemption
	for _, s := range x.steps {
		seen := map[string]bool{}
		for i := range s.trailers {
			t := &s.trailers[i]
			if exempting[t] && !seen[t.Written] {
				seen[t.Written] = true
				out = append(out, diag.Exemption{Commit: s.commit, Trailer: t.Written, Nodes: t.Nodes, Reason: t.Reason})
			}
		}
	}
	return out
}

// byName gives the trailers that exempt a violation because they name its node, or the document
// of its item, whichever commit carries them. A violation on the change as a whole lies on no
// node, so no name exempts it.
// bondstone: REQ-EXM-003
func (x *Exemptions) byName(key string, d diag.Diagnostic) map[*trailer.Trailer]bool {
	out := map[*trailer.Trailer]bool{}
	if d.Node == nil {
		return out
	}
	covering := []string{*d.Node}
	for _, n := range x.g.ByID[*d.Node] {
		if n.Item {
			covering = append(covering, n.Document.Node.ID)
		}
	}
	for _, s := range x.steps {
		for i := range s.trailers {
			t := &s.trailers[i]
			if strings.EqualFold(t.Key, key) &&
				slices.ContainsFunc(t.Nodes, func(id string) bool { return slices.Contains(covering, id) }) {
				out[t] = true
			}
		}
	}
	return out
}

// unnamed gives the trailers of a step that have a key, in any case, and name no node.
// bondstone: REQ-EXM-004
func (s *step) unnamed(key string) []*trailer.Trailer {
	var out []*trailer.Trailer
	for i := range s.trailers {
		if t := &s.trailers[i]; strings.EqualFold(t.Key, key) && len(t.Nodes) == 0 {
			out = append(out, t)
		}
	}
	return out
}

// byCommits gives the trailers that exempt a violation because every commit that caused it, and
// at least one, carries a trailer of the rule's key that names no node; or none. The commits are
// compared only when one of them has such a trailer.
// bondstone: REQ-EXM-004
func (x *Exemptions) byCommits(key string, d diag.Diagnostic) (map[*trailer.Trailer]bool, *diag.EnvError) {
	out := map[*trailer.Trailer]bool{}
	if !slices.ContainsFunc(x.steps, func(s *step) bool { return len(s.unnamed(key)) > 0 }) {
		return out, nil
	}
	var causes []*step
	var env *diag.EnvError
	if d.Rule == diag.KnownAdded {
		causes, env = x.listChanges()
	} else {
		causes, env = x.causes(x.m.RuleNamed(d.Rule), d)
	}
	if env != nil {
		return nil, env
	}
	for _, s := range causes {
		carried := s.unnamed(key)
		if len(carried) == 0 {
			return map[*trailer.Trailer]bool{}, nil
		}
		for _, t := range carried {
			out[t] = true
		}
	}
	return out, nil
}

// causes gives the steps that changed what caused a violation: of one on the change as a whole,
// those that added, modified or deleted a file that set the rule off; of one on a node, those
// whose own changes trace to its document, when the rule asks for traced documents, and those
// that changed a node that names it, when the rule asks for linked ones.
// bondstone: REQ-EXM-004
func (x *Exemptions) causes(rule *config.Rule, d diag.Diagnostic) ([]*step, *diag.EnvError) {
	asks := func(what string) bool {
		return slices.ContainsFunc(rule.Require, func(r config.Requirement) bool { return r.Asks == what })
	}
	var namers map[string]bool
	if d.Node != nil && asks("linked") {
		namers = x.namers(rule, *d.Node)
	}
	var out []*step
	for _, s := range x.steps {
		if env := x.compare(s); env != nil {
			return nil, env
		}
		caused := false
		switch {
		case d.Node == nil:
			caused = slices.ContainsFunc(s.files(), func(f history.FileChange) bool { return slices.Contains(d.Files, f.Path) })
		case asks("traced") && x.tracesTo(rule, s, *d.Node):
			caused = true
		case len(namers) > 0:
			changed, env := x.changedNodes(s)
			if env != nil {
				return nil, env
			}
			for id := range namers {
				caused = caused || changed[id]
			}
		}
		if caused {
			out = append(out, s)
		}
	}
	return out, nil
}

// compare compares a step with each of its parents, once.
// bondstone: REQ-EXM-004
func (x *Exemptions) compare(s *step) *diag.EnvError {
	if s.changes != nil {
		return nil
	}
	head, parents, env := x.versions(s)
	if env != nil {
		return env
	}
	for _, p := range parents {
		s.changes = append(s.changes, history.Step(x.change, head, p))
	}
	return nil
}

// files gives the files that a compared step changed: for a merge, only those that differ from
// every parent.
// bondstone: REQ-EXM-004
func (s *step) files() []history.FileChange {
	var out []history.FileChange
	for _, f := range s.changes[0].Files {
		differs := func(c *history.Change) bool {
			return slices.ContainsFunc(c.Files, func(o history.FileChange) bool { return o.Path == f.Path })
		}
		if !slices.ContainsFunc(s.changes[1:], func(c *history.Change) bool { return !differs(c) }) {
			out = append(out, f)
		}
	}
	return out
}

// tracesTo tells whether the code that a step changed traces to a document, with the current
// configuration and the nodes of the working tree, as the diff rules trace a change: only
// through the code files of the step that set the rule off, and for a merge only through the
// lines that differ from every parent.
// bondstone: REQ-EXM-004
func (x *Exemptions) tracesTo(rule *config.Rule, s *step, document string) bool {
	first := s.changes[0]
	e := &evaluator{r: first.HeadRepo, m: x.m, g: x.g, change: first}
	setOff := x.setOff(rule, e)
	for _, f := range s.files() {
		if !setOff[f.Path] || !e.isCode(f) {
			continue
		}
		var ids []string
		if len(s.changes) == 1 {
			ids = e.touched(f)
		} else {
			var parents []*code.File
			for _, c := range s.changes {
				parents = append(parents, x.parse(c.BaseRepo, f.Path))
			}
			ids = code.MergeTouched(parents, x.parse(first.HeadRepo, f.Path))
		}
		for _, id := range ids {
			for _, n := range e.tracedNodes(id) {
				if e.tracedDocument(n).Node.ID == document {
					return true
				}
			}
		}
	}
	return false
}

// setOff gives the files that set a rule off in a compared step, as the diff rules find them:
// those that its code and path triggers take among the files that the step changed, and the
// documents of the changed nodes that its node triggers take, which are those of the whole
// change.
// bondstone: REQ-EXM-004
func (x *Exemptions) setOff(rule *config.Rule, step *evaluator) map[string]bool {
	var byFiles, byNodes config.Rule
	for _, tr := range rule.On {
		if tr.Nodes != nil {
			byNodes.On = append(byNodes.On, tr)
		} else {
			byFiles.On = append(byFiles.On, tr)
		}
	}
	out := setOf(step.setOff(&byFiles))
	if len(byNodes.On) > 0 {
		for _, f := range x.wholeChange().setOff(&byNodes) {
			out[f] = true
		}
	}
	return out
}

// parse reads a code file of a repository as a change compares it, and gives an empty one where
// the repository lacks it.
// bondstone: REQ-EXM-004
func (x *Exemptions) parse(r *repo.Repo, path string) *code.File {
	b, err := r.Content(path)
	if err != nil {
		b = nil
	}
	if len(b) > 0 && b[len(b)-1] != '\n' {
		b = append(b, '\n')
	}
	return code.Parse(b, code.Marks(x.m, path))
}

// namers gives the ids of the changed nodes that a linked requirement of a rule takes and that
// name a node under its link.
// bondstone: REQ-EXM-004
func (x *Exemptions) namers(rule *config.Rule, node string) map[string]bool {
	e := x.wholeChange()
	out := map[string]bool{}
	for i := range rule.Require {
		req := &rule.Require[i]
		if req.Asks != "linked" || req.Link == nil {
			continue
		}
		for _, c := range e.change.Nodes {
			if !e.seen(c).match(req.Select, c.Node) {
				continue
			}
			if slices.ContainsFunc(e.namedBy(c, req.Link), func(n *documents.Node) bool { return n.ID == node }) {
				out[c.Node.ID] = true
			}
		}
	}
	return out
}

// wholeChange gives the evaluator of the whole change, as the diff rules judge it, made once.
func (x *Exemptions) wholeChange() *evaluator {
	if x.whole == nil {
		x.whole = &evaluator{r: x.r, m: x.m, g: x.g, tagged: x.tagged, inv: buildInverse(x.g), change: x.change}
		x.whole.baseTagged = sync.OnceValue(func() map[string]bool { return taggedIn(x.change.BaseRepo, x.m) })
	}
	return x.whole
}

// changedNodes gives the ids of the nodes that a step added, modified or deleted: for a merge,
// those whose text differs from that in every parent.
// bondstone: REQ-EXM-004
func (x *Exemptions) changedNodes(s *step) (map[string]bool, *diag.EnvError) {
	if s.nodes != nil {
		return s.nodes, nil
	}
	head, parents, env := x.versions(s)
	if env != nil {
		return nil, env
	}
	var nodes map[string]bool
	for _, p := range parents {
		changed := map[string]bool{}
		for _, c := range history.Changes(x.m, head, p, x.graph(head), x.graph(p)).Nodes {
			if nodes == nil || nodes[c.Node.ID] {
				changed[c.Node.ID] = true
			}
		}
		nodes = changed
	}
	s.nodes = nodes
	return nodes, nil
}

// versions gives the files of a step, those of the working tree for the work that is not
// committed, and the files of each of its parents; a commit without a parent has one that holds
// nothing, so that it added every file it has.
// bondstone: REQ-EXM-004
func (x *Exemptions) versions(s *step) (head *repo.Repo, parents []*repo.Repo, env *diag.EnvError) {
	head = x.r
	if s.commit != "" {
		if head, env = x.tree(s.commit); env != nil {
			return nil, nil, env
		}
	}
	for _, id := range s.parents {
		p, env := x.tree(id)
		if env != nil {
			return nil, nil, env
		}
		parents = append(parents, p)
	}
	if len(parents) == 0 {
		parents = []*repo.Repo{x.none}
	}
	return head, parents, nil
}

// tree gives the files of a commit, listed once.
func (x *Exemptions) tree(commit string) (*repo.Repo, *diag.EnvError) {
	if r := x.trees[commit]; r != nil {
		return r, nil
	}
	r, env := repo.AtCommit(x.r.Root, commit)
	if env != nil {
		return nil, env
	}
	x.trees[commit] = r
	return r, nil
}

// graph gives the documents of a version of the repository, read once, as the current
// configuration reads them.
func (x *Exemptions) graph(r *repo.Repo) *documents.Graph {
	if g := x.graphs[r]; g != nil {
		return g
	}
	_, _, g := documents.Check(r, x.m)
	x.graphs[r] = g
	return g
}

// close ends what reading the commits started.
func (x *Exemptions) close() {
	for _, r := range x.trees {
		r.Close()
	}
}
