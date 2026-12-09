package cli

import (
	"slices"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/gate"
)

const checkName = "check"

// loadVerified loads the configuration and verifies each component taken from the library
// against its pin. An environment error of the profile, or of a pin, ends the run and wins
// over every diagnostic.
func loadVerified(e *env) (*config.Model, []diag.Diagnostic, *diag.EnvError) {
	m, diags, envErr := config.Load(e.repo, e.lib)
	if envErr != nil {
		return nil, nil, envErr
	}
	pinDiags, envErr := m.VerifyPins()
	if envErr != nil {
		return nil, nil, envErr
	}
	return m, append(diags, pinDiags...), nil
}

// runCheck runs bondstone check: it checks the configuration, then reads the documents and
// reports what the built-in checks find in them.
// bondstone: CMD-check
func runCheck(e *env) *diag.Report {
	m, diags, envErr := loadVerified(e)
	if envErr != nil {
		return diag.NewEnvReport(checkName, envErr)
	}
	run := gate.Run{Date: e.opts.date, Files: e.repo.Present}
	// While the configuration has an error, no document is read.
	// bondstone: REQ-DOC-001
	if gated := gate.Apply(m, diags, run); slices.ContainsFunc(gated, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		return diag.NewReport(checkName, gated, nil, e.opts.strict)
	}
	found, checked, g := documents.Check(e.repo, m)
	run.Nodes = g.IDs()
	found = append(found, code.Check(e.repo, m, g)...)
	report := diag.NewReport(checkName, gate.Apply(m, append(diags, found...), run), nil, e.opts.strict)
	report.Checked = &checked
	return report
}
