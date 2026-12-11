package cli

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/editing"
)

const statusName = "status"

// runStatus runs bondstone status <id> <status>: it moves a document or an item one step along
// its lifecycle.
// bondstone: CMD-status
func runStatus(e *env) *diag.Report {
	id, to := e.opts.names[0], e.opts.names[1]
	return edit(e, statusName, func(m *config.Model, g *documents.Graph) (*editing.Plan, *editing.Refusal) {
		return editing.Status(e.repo, m, g, id, to)
	}, true)
}
