package cli

import (
	"slices"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/known"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/rules"
	"github.com/bondstone/bondstone/internal/views"
)

const checkName = "check"

// loadVerified loads the configuration and verifies each component taken from the library
// against its pin. An environment error of the profile, or of a pin, ends the run and wins
// over every diagnostic.
func loadVerified(e *env) (*config.Model, []diag.Diagnostic, *diag.EnvError) {
	return loadRepo(e.repo, e.lib, nil)
}

// loadRepo loads the configuration of a repository, with the source of a component under test
// as a second library when there is one, and verifies each pin.
func loadRepo(r *repo.Repo, lib, source *library.Library) (*config.Model, []diag.Diagnostic, *diag.EnvError) {
	return loadRepoWith(r, lib, source, nil)
}

// loadRepoWith loads as loadRepo does, with the git sources read as policy says; nil reads them
// offline.
func loadRepoWith(r *repo.Repo, lib, source *library.Library, policy config.Policy) (*config.Model, []diag.Diagnostic, *diag.EnvError) {
	m, diags, envErr := config.LoadWith(r, lib, source, nil, policy)
	if envErr != nil {
		return nil, nil, envErr
	}
	pinDiags, envErr := m.VerifyPins()
	if envErr != nil {
		return nil, nil, envErr
	}
	return m, append(diags, pinDiags...), nil
}

// baseArg is the base that a check was asked to compare with.
type baseArg struct {
	rev    string // the revision of --base=<rev>
	target bool   // --base alone: the target branch
	// trailers are those that the next commit will carry; with noExemptions no trailer is read.
	trailers     []string
	noExemptions bool
}

func (b baseArg) given() bool { return b.rev != "" || b.target }

// checkResult is what a check of a repository found.
type checkResult struct {
	diags   []diag.Diagnostic
	checked *diag.Checked // nil when the documents were not read
	base    *diag.Base    // nil without a base
	// model, graph and tagged are what the check read; graph is nil, and wrong true, while the
	// configuration has an error.
	model  *config.Model
	graph  *documents.Graph
	tagged map[string]bool
	wrong  bool
	// violations are the diagnostics that severities and waivers let through, before the list of
	// known violations; waivers say how each waiver stands; matched is what matching the list
	// gave, and commits are those of the change, in the order that exemptions list them.
	violations []diag.Diagnostic
	waivers    []gate.Judged
	matched    known.Matched
	commits    []string
}

// baseRead is the base commit as read.
type baseRead struct {
	repo  *repo.Repo
	graph *documents.Graph
	diags []diag.Diagnostic // why a file of it cannot be read; never reported themselves
}

// readBase reads the documents of the base commit as those of the working tree are read, with
// the model of the working tree: nothing of the configuration that the commit holds is read, so
// that a change to the configuration applies to the change that makes it.
// bondstone: REQ-HIS-004
func readBase(root, commit string, m *config.Model) (baseRead, *diag.EnvError) {
	at, envErr := repo.AtCommit(root, commit)
	if envErr != nil {
		return baseRead{}, envErr
	}
	diags, _, graph := documents.Check(at, m)
	return baseRead{repo: at, graph: graph, diags: diags}, nil
}

// checkRepo checks a repository as bondstone check does: the configuration, which stops the
// run when it has an error, then the documents, the code, the rules and the views, and with a
// base what the checks of history find, all their diagnostics together through the gate.
func checkRepo(r *repo.Repo, lib, source *library.Library, date string, base baseArg) (checkResult, *diag.EnvError) {
	return checkRepoWith(r, lib, source, nil, date, base)
}

// checkRepoWith checks as checkRepo does, with the git sources read as policy says.
func checkRepoWith(r *repo.Repo, lib, source *library.Library, policy config.Policy, date string, base baseArg) (checkResult, *diag.EnvError) {
	m, diags, envErr := loadRepoWith(r, lib, source, policy)
	if envErr != nil {
		return checkResult{}, envErr
	}
	run := gate.Run{Date: date, Files: r.Present}
	gated := gate.Apply(m, diags, run)
	wrong := slices.ContainsFunc(gated, func(d diag.Diagnostic) bool { return d.Severity == diag.Error })
	// A base that cannot be found is an environment error, which wins over a wrong
	// configuration, so the base is found first; that reads refs only, and no document. Only a
	// wrong profile lacks a target, and then its errors say so.
	// bondstone: REQ-OUT-004
	var from *repo.Base
	if base.given() && (base.rev != "" || m.Profile.Target != "" || !wrong) {
		found, envErr := repo.FindBase(r.Root, base.rev, m.Profile.Target, base.rev != "")
		if envErr != nil {
			return checkResult{}, envErr
		}
		from = &found
	}
	// While the configuration has an error, no document is read.
	if wrong {
		return checkResult{diags: gated, violations: gated, model: m, wrong: true}, nil
	}
	found, checked, g := documents.Check(r, m)
	run.Nodes = g.IDs()
	coded, tagged := code.Check(r, m, g)
	found = append(found, coded...)
	found = append(found, rules.Check(r, m, g, tagged)...)
	viewed, envErr := views.Check(r, m, g, tagged)
	if envErr != nil {
		return checkResult{}, envErr
	}
	found = append(found, viewed...)
	result := checkResult{checked: &checked, model: m, graph: g, tagged: tagged}
	var exemptions *rules.Exemptions
	if from != nil {
		result.base = &diag.Base{Ref: from.Ref, Commit: from.Commit}
		before, envErr := readBase(r.Root, from.Commit, m)
		if envErr != nil {
			return checkResult{}, envErr
		}
		defer before.repo.Close()
		past, envErr := sinceBase(r, m, g, from.Commit, before, lib, source)
		if envErr != nil {
			return checkResult{}, envErr
		}
		found = append(found, past...)
		change := history.Changes(m, r, before.repo, g, before.graph)
		found = append(found, rules.Diff(r, m, g, tagged, change)...)
		if !base.noExemptions {
			read, malformed, envErr := rules.ReadExemptions(r, m, g, tagged, change, from.Commit, base.trailers)
			if envErr != nil {
				return checkResult{}, envErr
			}
			exemptions, found = read, append(found, malformed...)
		}
	}
	// Severities and waivers come first, then the list of known violations, so that a waived
	// violation is never known, and a trailer exempts only what is left.
	judged := gate.Judge(m, append(diags, found...), run)
	result.violations, result.waivers = judged.Kept, judged.Waivers
	result.matched = known.Apply(m, judged.Kept, judged.Dropped)
	result.diags = result.matched.Diags
	if exemptions != nil {
		result.commits = exemptions.Commits()
		if result.diags, envErr = exemptions.Apply(result.diags); envErr != nil {
			return checkResult{}, envErr
		}
	}
	return result, nil
}

// sinceBase gives what a check against a base finds in the history of the documents and in the
// list of known violations, as the adoption of bondstone lets it: neither in the change that
// adopts it, and both with the adoption commit when the base is older than that.
// bondstone: REQ-ADO-002
func sinceBase(r *repo.Repo, m *config.Model, g *documents.Graph, base string, before baseRead, lib, source *library.Library) ([]diag.Diagnostic, *diag.EnvError) {
	_, profiled := before.repo.Lookup(config.ProfilePath)
	at, adopting, found := history.Adoption(m, r.Root, base, profiled)
	if adopting {
		return found, nil
	}
	var version *history.Version
	var adopted *known.Version
	if at != "" {
		read, envErr := readBase(r.Root, at, m)
		if envErr != nil {
			return nil, envErr
		}
		defer read.repo.Close()
		version = &history.Version{Repo: read.repo, Graph: read.graph, Diags: read.diags}
		adopted = known.ReadVersion(read.repo, read.graph)
	}
	found = append(found, history.Check(m, g, before.graph, before.diags, r, before.repo, version)...)
	return append(found, known.Added(m, known.ReadVersion(before.repo, before.graph), adopted, lib, source)...), nil
}

// runCheck runs bondstone check: it checks the configuration, then reads the documents and
// reports what the built-in checks and the rules find in them.
// bondstone: CMD-check
func runCheck(e *env) *diag.Report {
	// bondstone: REQ-DOC-001
	result, envErr := checkRepo(e.repo, e.lib, nil, e.opts.date, baseArg{rev: e.opts.base, target: e.opts.baseTarget,
		trailers: e.opts.trailers, noExemptions: e.opts.noExemptions})
	if envErr != nil {
		return diag.NewEnvReport(checkName, envErr)
	}
	report := diag.NewReport(checkName, result.diags, nil, e.opts.strict)
	report.Checked = result.checked
	report.Base = result.base
	return report
}
