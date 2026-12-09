package cli

import (
	"slices"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/rules"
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
	m, diags, envErr := config.Load(r, lib, source)
	if envErr != nil {
		return nil, nil, envErr
	}
	pinDiags, envErr := m.VerifyPins()
	if envErr != nil {
		return nil, nil, envErr
	}
	return m, append(diags, pinDiags...), nil
}

// checkRepo checks a repository as bondstone check does: the configuration, which stops the
// run when it has an error, then the documents, the code and the rules, all their diagnostics
// together through the gate. checked is nil when the documents were not read.
func checkRepo(r *repo.Repo, lib, source *library.Library, date string) ([]diag.Diagnostic, *diag.Checked, *diag.EnvError) {
	m, diags, envErr := loadRepo(r, lib, source)
	if envErr != nil {
		return nil, nil, envErr
	}
	run := gate.Run{Date: date, Files: r.Present}
	// While the configuration has an error, no document is read.
	if gated := gate.Apply(m, diags, run); slices.ContainsFunc(gated, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		return gated, nil, nil
	}
	found, checked, g := documents.Check(r, m)
	run.Nodes = g.IDs()
	coded, tagged := code.Check(r, m, g)
	found = append(found, coded...)
	found = append(found, rules.Check(r, m, g, tagged)...)
	return gate.Apply(m, append(diags, found...), run), &checked, nil
}

// runCheck runs bondstone check: it checks the configuration, then reads the documents and
// reports what the built-in checks and the rules find in them.
// bondstone: CMD-check
func runCheck(e *env) *diag.Report {
	// bondstone: REQ-DOC-001
	diags, checked, envErr := checkRepo(e.repo, e.lib, nil, e.opts.date)
	if envErr != nil {
		return diag.NewEnvReport(checkName, envErr)
	}
	report := diag.NewReport(checkName, diags, nil, e.opts.strict)
	report.Checked = checked
	return report
}
