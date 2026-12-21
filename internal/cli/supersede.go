package cli

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/editing"
)

const supersedeName = "supersede"

// runSupersede runs bondstone supersede <id> <title>: it replaces a document by a successor.
// bondstone: CMD-supersede
func runSupersede(e *env) *diag.Report {
	a := editing.SupersedeArgs{ID: e.opts.names[0], New: newArgs(e, "", e.opts.names[1])}
	return edit(e, supersedeName, func(m *config.Model, g *documents.Graph) (*editing.Plan, *editing.Refusal) {
		return editing.Supersede(e.repo, m, g, a)
	}, true)
}
