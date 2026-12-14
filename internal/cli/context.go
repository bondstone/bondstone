package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/athand"
	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/rules"
	"github.com/bondstone/bondstone/internal/views"
)

const contextName = "context"

// runContext runs bondstone context: it reads the repository as check does, lists what the
// files at hand concern and what each diff rule will ask of their change, and judges no
// violation.
// bondstone: CMD-context
func runContext(e *env) *diag.Report {
	paths, refused := handPaths(e)
	if refused != nil {
		report := diag.NewReport(contextName, nil, nil, false)
		report.Outcome = diag.Violations
		report.Context = &diag.ContextPart{Refused: refused}
		return report
	}
	m, diags, envErr := loadVerified(e)
	if envErr != nil {
		return diag.NewEnvReport(contextName, envErr)
	}
	report, wrong := configurationOf(e, m, diags)
	// Found before the configuration stops the run, since an environment error wins over it.
	from, envErr := contextBase(e, m, wrong)
	if envErr != nil {
		return diag.NewEnvReport(contextName, envErr)
	}
	if wrong {
		return report
	}
	// Every diagnostic of the documents and the code is dropped: context fails nothing.
	_, _, g := documents.Check(e.repo, m)
	_, tagged := code.Check(e.repo, m, g)
	in := athand.Input{Repo: e.repo, Model: m, Graph: g, Made: views.Make(m, g, tagged), Paths: paths}
	noChange := false
	if from != nil {
		report.Base = &diag.Base{Ref: from.Ref, Commit: from.Commit}
		change, before, envErr := changeSince(e, m, g, from.Commit)
		if envErr != nil {
			return diag.NewEnvReport(contextName, envErr)
		}
		defer before.Close()
		in.Change = change
		if len(paths) == 0 {
			in.Paths, noChange = changedPaths(change), len(change.Files) == 0
		}
	}
	files, envErr := athand.Files(in)
	if envErr != nil {
		return diag.NewEnvReport(contextName, envErr)
	}
	report.Context = contextPart(files, athand.Nodes(in, files))
	report.Context.Rules = askedOf(e, m, g, tagged, files, in.Change)
	report.Context.NoChange = noChange
	return report
}

// handPaths gives the paths of the files at hand: each argument joined to the folder the
// command runs in, relative to the root of the repository with /, once, in the order of the
// paths. It refuses a path outside the working tree or inside a folder .git, and a folder.
// bondstone: REQ-AGT-002
func handPaths(e *env) ([]string, *diag.EnvError) {
	root := e.repo.Root
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	var out []string
	for _, arg := range e.opts.names {
		full := filepath.FromSlash(arg)
		if !filepath.IsAbs(full) {
			full = filepath.Join(e.start, full)
		}
		full = filepath.Clean(full)
		fi, err := os.Stat(full)
		folder := err == nil && fi.IsDir()
		full = resolved(full, folder)
		rel, err := filepath.Rel(root, full)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, &diag.EnvError{Message: arg + " lies outside the working tree",
				Hint: "Name files of this repository, relative to the current folder."}
		}
		path := filepath.ToSlash(rel)
		parts := strings.Split(path, "/")
		if slices.ContainsFunc(parts[:len(parts)-1], func(p string) bool { return strings.EqualFold(p, ".git") }) {
			return nil, &diag.EnvError{Message: arg + " lies inside a folder .git, which bondstone never reads",
				Hint: "Name files of the working tree, relative to the current folder."}
		}
		if folder {
			return nil, &diag.EnvError{Message: arg + " is a folder", Hint: "Name the files in it that are at hand, one by one."}
		}
		out = append(out, path)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// resolved gives a path with the symbolic links above it resolved, as git resolves them in the
// root: those of the longest part of its folders that exists, and of the whole path when it is a
// folder. A symbolic link that is the file itself stays, since git records it as a file.
// bondstone: REQ-AGT-002
func resolved(path string, folder bool) string {
	dir, rest := filepath.Dir(path), filepath.Base(path)
	if folder {
		dir, rest = path, ""
	}
	for {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return path
		}
		dir, rest = parent, filepath.Join(filepath.Base(dir), rest)
	}
}

// configurationOf checks the configuration as profile check does, and gives the report that
// context fills, with what it found. While it has an error, the report holds those problems and
// nothing is to be listed.
// bondstone: REQ-AGT-010
func configurationOf(e *env, m *config.Model, diags []diag.Diagnostic) (report *diag.Report, wrong bool) {
	gated := gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: e.repo.Present})
	report = diag.NewReport(contextName, gated, nil, false)
	return report, report.Summary.Errors > 0
}

// contextBase finds the base as check --base does, and gives nil without --base. A wrong
// profile may lack a target, and then its errors say so.
// bondstone: REQ-AGT-007
func contextBase(e *env, m *config.Model, wrong bool) (*repo.Base, *diag.EnvError) {
	given := e.opts.base != "" || e.opts.baseTarget
	if !given || e.opts.base == "" && m.Profile.Target == "" && wrong {
		return nil, nil
	}
	found, envErr := repo.FindBase(e.repo.Root, e.opts.base, m.Profile.Target, e.opts.base != "")
	if envErr != nil {
		return nil, envErr
	}
	return &found, nil
}

// changeSince reads the base commit as check does, with the configuration of the working tree,
// and gives the change from it, with the repository of the commit, which the caller closes.
// Every diagnostic of the base is dropped.
// bondstone: REQ-AGT-007
func changeSince(e *env, m *config.Model, g *documents.Graph, commit string) (*history.Change, *repo.Repo, *diag.EnvError) {
	before, envErr := readBase(e.repo.Root, commit, m)
	if envErr != nil {
		return nil, nil, envErr
	}
	return history.Changes(m, e.repo, before.repo, g, before.graph), before.repo, nil
}

// changedPaths gives the files at hand of a change when none is given: those that it added,
// modified or deleted, in the order of their paths.
// bondstone: REQ-AGT-007
func changedPaths(change *history.Change) []string {
	var out []string
	for _, f := range change.Files {
		out = append(out, f.Path)
	}
	return out
}

// atHandChange gives the change that touches exactly the files at hand, and those among them
// that are code in the working tree. A document at hand is a changed node, with its items, since
// an item is modified whenever its document is; with a real change from a base, so are the items
// that it deleted from a document at hand.
// bondstone: REQ-AGT-006
func atHandChange(e *env, g *documents.Graph, files []athand.File, real *history.Change) (*history.Change, map[string]bool) {
	var changes []history.FileChange
	var nodes []history.NodeChange
	codeNow, atHand := map[string]bool{}, map[string]bool{}
	for _, f := range files {
		changes = append(changes, history.FileChange{Path: f.Path, Kind: f.Change})
		codeNow[f.Path] = f.Code && f.Change != history.Deleted
		atHand[f.Path] = true
		d := g.Path[f.Path]
		if f.Change == history.Deleted {
			// The document that the base had there, unless it only moved.
			if d = real.BaseGraph.Path[f.Path]; d != nil && real.Head(d.Node) != nil {
				d = nil
			}
		}
		if d == nil {
			continue
		}
		nodes = append(nodes, history.NodeChange{Node: d.Node, Kind: f.Change})
		for _, item := range d.Items {
			nodes = append(nodes, history.NodeChange{Node: item, Kind: f.Change})
		}
	}
	if real != nil {
		for _, c := range real.Nodes {
			if c.Kind != history.Deleted || !c.Node.Item {
				continue
			}
			if now := real.Head(c.Node.Document.Node); now != nil && atHand[now.Document.Path] {
				nodes = append(nodes, c)
			}
		}
	}
	return history.AtHand(e.repo, g, changes, nodes, real), codeNow
}

// askedOf judges what each diff rule asks of the change of the files at hand: each node it
// names and what it asks of the change as a whole at the effective severity of the rule,
// without what a waiver in force drops at the date of the run. A rule with nothing left to ask
// is left out; no waiver is reported, and no trailer is read.
// bondstone: REQ-AGT-006
func askedOf(e *env, m *config.Model, g *documents.Graph, tagged map[string]bool, files []athand.File, real *history.Change) []diag.ContextRule {
	change, codeNow := atHandChange(e, g, files, real)
	run := gate.Run{Date: e.opts.date, Files: e.repo.Present}
	kept := func(d diag.Diagnostic) bool { return len(gate.Apply(m, []diag.Diagnostic{d}, run)) > 0 }
	var out []diag.ContextRule
	for _, ask := range rules.Asks(e.repo, m, g, tagged, change, codeNow) {
		name := ask.Rule.FullName()
		sev, _ := m.Severity(name)
		rule := diag.ContextRule{Rule: name, Severity: string(sev), Files: ask.Files, Require: flowJSON(ask.Rule.RequireWritten)}
		for _, n := range ask.Nodes {
			if kept(n.Diagnostic) {
				rule.Nodes = append(rule.Nodes, diag.ContextRuleNode{ID: n.Node.ID, Changed: athand.Changed(real, n.Node),
					Hint: n.Diagnostic.Hint})
			}
		}
		if ask.Whole != nil && kept(*ask.Whole) {
			rule.Hint = ask.Whole.Hint
		}
		if len(rule.Nodes) > 0 || rule.Hint != "" {
			out = append(out, rule)
		}
	}
	return out
}

// contextPart turns what is listed into what is written.
func contextPart(files []athand.File, nodes []athand.Node) *diag.ContextPart {
	part := &diag.ContextPart{}
	for _, f := range files {
		cf := diag.ContextFile{Path: f.Path, Change: f.Change, Code: f.Code, Document: f.Document, View: f.View}
		for _, t := range f.Tags {
			cf.Tags = append(cf.Tags, diag.ContextTag{Line: t.Line, IDs: t.IDs})
		}
		part.Files = append(part.Files, cf)
	}
	for _, n := range nodes {
		part.Nodes = append(part.Nodes, contextNode(n))
	}
	return part
}

func contextNode(n athand.Node) diag.ContextNode {
	node := n.Node
	out := diag.ContextNode{ID: node.ID, Type: node.Type.QualifiedName(), Title: node.Title, Status: node.Status,
		File: node.Document.Path, Changed: n.Changed}
	if node.Item {
		out.Line, out.Document = node.Heading.Line, node.Document.Node.ID
	}
	for _, r := range n.Reasons {
		out.Reasons = append(out.Reasons, diag.ContextReason{Reason: r.Kind, File: r.File, Line: r.Line,
			Items: r.Items, Source: r.Source, Link: r.Link, Target: r.Target})
	}
	if im := n.Immutable; im != nil {
		out.Immutable = &diag.ContextImmutable{Status: im.Status, Fields: im.Fields, Supersede: im.Supersede}
	}
	for _, next := range n.Next {
		id := ""
		if next.HasID {
			id = next.ID
		}
		out.Next = append(out.Next, diag.ContextNext{Type: next.Type, ID: id, Pattern: next.Pattern,
			Section: next.Section, Heading: next.Heading})
	}
	return out
}
