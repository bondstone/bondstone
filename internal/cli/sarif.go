package cli

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
)

// checkForHosts runs bondstone check and, when its result is written as SARIF, adds what a log
// says of each rule that has a result.
func checkForHosts(e *env) *diag.Report {
	report := runCheck(e)
	if e.opts.format != "sarif" || report.Error != nil {
		return report
	}
	m, _, envErr := loadVerified(e)
	if envErr != nil {
		return diag.NewEnvReport(checkName, envErr)
	}
	report.SARIF = describe(m, report.Diagnostics)
	return report
}

// describe gives, for each rule or check that has a result, what SARIF says of it: its
// description, for a check when it fires, and its effective severity, warn for a check whose
// default varies and that no layer sets.
func describe(m *config.Model, diags []diag.Diagnostic) *diag.SARIFPart {
	part := &diag.SARIFPart{Rules: map[string]diag.SARIFRule{}}
	for _, d := range diags {
		severity, set := m.Severity(d.Rule)
		rule := diag.SARIFRule{Severity: severity}
		if c, ok := diag.LookupCheck(d.Rule); ok {
			rule.Description = c.Fires
			switch {
			case set:
			case c.Varies:
				rule.Severity = diag.Warn
			default:
				rule.Severity = c.Default
			}
		} else if declared := m.RuleNamed(d.Rule); declared != nil {
			rule.Description = declared.Description
		}
		part.Rules[d.Rule] = rule
	}
	return part
}
