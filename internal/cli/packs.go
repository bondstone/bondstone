package cli

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
)

const packsName = "packs"

// runPacks runs bondstone packs: it says which library it read, and lists every copy of
// every pack, bridge, adapter and preset, whether it is in use, and whether its pin holds. It
// reports no problem of the configuration and a pin that does not hold is listed, not an error.
// bondstone: CMD-packs
func runPacks(e *env) *diag.Report {
	m, _, envErr := config.Load(e.repo, e.lib, nil)
	if envErr != nil {
		return diag.NewEnvReport(packsName, envErr)
	}
	part := &diag.PacksPart{LookedIn: e.lib.LookedIn}
	if e.lib.Installed() {
		dir := e.lib.Dir
		part.Library = &dir
	}
	part.Sources = m.SourceLines()
	part.Components = config.Catalogue(e.repo, e.lib, m)
	report := diag.NewReport(packsName, nil, nil, false)
	report.Packs = part
	return report
}
