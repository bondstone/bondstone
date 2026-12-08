package cli

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/repo"
)

const profileCheckName = "profile check"

// profileCheck runs bondstone profile check: it reads the profile and the components it
// names, and reports every problem in them.
// bondstone: CMD-profile-check
func profileCheck(r *repo.Repo) *diag.Report {
	m, diags, env := config.Load(r)
	if env != nil {
		return diag.NewEnvReport(profileCheckName, env)
	}
	return diag.NewReport(profileCheckName, diags, &m.Counts)
}
