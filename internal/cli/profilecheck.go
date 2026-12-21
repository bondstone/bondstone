package cli

import (
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/gate"
)

const profileCheckName = "profile check"

// profileCheck runs bondstone profile check: it reads the profile, the presets it extends and
// the components they name, and reports every problem in them.
// bondstone: CMD-profile-check
func profileCheck(e *env) *diag.Report {
	m, diags, envErr := loadVerified(e)
	if envErr != nil {
		return diag.NewEnvReport(profileCheckName, envErr)
	}
	diags = gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: e.repo.Present})
	return diag.NewReport(profileCheckName, diags, &m.Counts, e.opts.strict)
}
