package cli

import (
	"slices"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
)

const checkName = "check"

// runCheck runs bondstone check: it checks the configuration, then reads the documents and
// reports what the built-in checks find in them.
// bondstone: CMD-check
func runCheck(r *repo.Repo) *diag.Report {
	m, diags, env := config.Load(r)
	if env != nil {
		return diag.NewEnvReport(checkName, env)
	}
	// While the configuration has an error, no document is read.
	// bondstone: REQ-DOC-001
	if slices.ContainsFunc(diags, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		return diag.NewReport(checkName, diags, nil)
	}
	found, checked := documents.Check(r, m)
	report := diag.NewReport(checkName, append(diags, found...), nil)
	report.Checked = &checked
	return report
}
