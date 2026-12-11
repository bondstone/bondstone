package cli

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/editing"
)

const newName = "new"

// runNew runs bondstone new <type> <title>: it scaffolds a document.
// bondstone: CMD-new
func runNew(e *env) *diag.Report {
	a := newArgs(e, e.opts.names[0], e.opts.names[1])
	return edit(e, newName, func(m *config.Model, g *documents.Graph) (*editing.Plan, *editing.Refusal) {
		return editing.New(e.repo, m, g, a)
	}, true)
}

// newArgs gives what a command line says of a new document, of a type and a title.
func newArgs(e *env, typ, title string) editing.NewArgs {
	return editing.NewArgs{Type: typ, Title: title, Status: e.opts.status, Owner: e.opts.owner, Set: e.opts.set, Date: e.opts.date}
}
