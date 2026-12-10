// Package rules runs the rules of the components in use and of the profile: node rules and
// existence rules on the graph of documents and the files of the repository, and diff rules on
// the change from a base.
package rules

import (
	"fmt"
	"sort"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// violation is one thing that a rule finds wrong.
type violation struct {
	rule    *config.Rule
	node    *documents.Node
	file    string
	at      text.Place
	detail  *string
	values  map[string]string
	message string
	files   []string // what caused a violation of a diff rule
}

// Check runs every node rule and existence rule in use at its declared severity; diff rules
// need a base, and Diff runs them. It only calls the node rules and the existence rules in turn.
func Check(r *repo.Repo, m *config.Model, g *documents.Graph, tagged map[string]bool) []diag.Diagnostic {
	e := &evaluator{r: r, m: m, g: g, tagged: tagged, inv: buildInverse(g)}
	var out []diag.Diagnostic
	out = append(out, e.nodeRules(r)...)
	out = append(out, e.existenceRules()...)
	return out
}

// nodeRules runs every node rule of the model, in the order of RuleNames, on each node that its
// selector matches, and gives one diagnostic for each violation of each requirement.
// bondstone: REQ-RUL-001
func (e *evaluator) nodeRules(r *repo.Repo) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, name := range e.m.RuleNames() {
		rule := e.m.RuleNamed(name)
		if rule == nil || rule.Kind != "node" {
			continue
		}
		for _, n := range e.g.Nodes {
			if !e.match(rule.Select, n) {
				continue
			}
			for i := range rule.Require {
				for _, v := range e.require(rule, &rule.Require[i], n) {
					out = append(out, diagnostic(rule, v))
				}
			}
		}
	}
	return out
}

// existenceRules runs every existence rule: each file of the repository that a glob of the rule
// matches needs a document at the path that its requirement fills in.
// bondstone: REQ-RUL-017
func (e *evaluator) existenceRules() []diag.Diagnostic {
	var out []diag.Diagnostic
	var files []string
	for p, f := range e.r.Files {
		if !f.Gitlink && !e.r.InOther(p) {
			files = append(files, p)
		}
	}
	sort.Strings(files)
	for _, name := range e.m.RuleNames() {
		rule := e.m.RuleNamed(name)
		if rule == nil || rule.Kind != "exists" || len(rule.Require) == 0 {
			continue
		}
		for _, file := range files {
			if !e.r.Present(file) || !matchesAny(rule.Files, file) {
				continue
			}
			for i := range rule.Require {
				for _, v := range e.needs(rule, &rule.Require[i], file) {
					out = append(out, diagnostic(rule, v))
				}
			}
		}
	}
	return out
}

func matchesAny(globs []config.PathGlob, file string) bool {
	for i := range globs {
		if globs[i].Match(file) {
			return true
		}
	}
	return false
}

// needs checks the document that an existence rule asks for beside a file.
func (e *evaluator) needs(rule *config.Rule, req *config.Requirement, file string) []violation {
	if req.Asks != "document" {
		return nil
	}
	want := fillPath(req.Path, file)
	broken := func(message string) []violation {
		return []violation{{rule: rule, file: file, at: text.FileOnly(file), detail: &want,
			values: map[string]string{"file": file}, message: message}}
	}
	if !e.r.Present(want) {
		return broken(fmt.Sprintf("%s needs %s, which the repository does not have", file, want))
	}
	if req.Type == nil || len(req.Type.Resolved) != 1 {
		return nil
	}
	doc := e.g.Path[want]
	switch {
	case doc != nil && doc.Type == req.Type.Resolved[0]:
		return nil
	case doc != nil:
		return broken(fmt.Sprintf("%s needs a document of the type %s at %s, and it is a document of the type %s", file, req.Type.Text, want, doc.Type.Name))
	}
	return broken(fmt.Sprintf("%s needs a document of the type %s at %s, and it is no document that bondstone read", file, req.Type.Text, want))
}

// diagnostic turns a violation into the diagnostic that a check reports.
func diagnostic(rule *config.Rule, v violation) diag.Diagnostic {
	d := diag.Diagnostic{
		Rule:     rule.FullName(),
		Severity: diag.Severity(rule.Severity),
		Place:    v.at,
		Message:  v.message,
		Hint:     hintOf(rule, &v),
		Fix:      fixOf(rule, &v),
		Detail:   v.detail,
		Files:    v.files,
	}
	if v.node != nil && v.node.ID != "" {
		id := v.node.ID
		d.Node = &id
	}
	return d
}
