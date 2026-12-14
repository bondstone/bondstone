package cli

import (
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/tally"
)

const reportName = "report"

// runReport runs bondstone report: it counts how the repository stands.
// bondstone: CMD-report
func runReport(e *env) *diag.Report {
	return counted(e)
}

// counted checks the repository as check does, with the base when one is given, and counts what
// report shows, listing no violation and failing nothing. While the configuration is wrong, it
// reports that instead. It writes no file.
// bondstone: REQ-REP-005
func counted(e *env) *diag.Report {
	result, envErr := checkRepo(e.repo, e.lib, nil, e.opts.date, baseArg{rev: e.opts.base, target: e.opts.baseTarget,
		trailers: e.opts.trailers, noExemptions: e.opts.noExemptions})
	if envErr != nil {
		return diag.NewEnvReport(reportName, envErr)
	}
	if result.wrong {
		return diag.NewReport(reportName, result.diags, nil, false)
	}
	report := diag.NewReport(reportName, nil, nil, false)
	report.Base = result.base
	counts := tally.Count(tally.Checked{Model: result.model, Graph: result.graph, Tagged: result.tagged,
		Waivers: result.waivers, Known: result.matched, Diags: result.diags, Based: result.base != nil,
		Commits: result.commits}, e.opts.date, e.opts.days)
	report.Tally = &counts
	return report
}
