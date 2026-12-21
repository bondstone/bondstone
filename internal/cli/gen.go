package cli

import (
	"slices"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/views"
)

const genName = "gen"

// runGen runs bondstone gen: it writes the views that are missing or stale and deletes the
// generated files that no view makes.
// bondstone: CMD-gen
func runGen(e *env) *diag.Report {
	diags, part, envErr := genRepo(e.repo, e.lib, nil, e.opts.date)
	if envErr != nil {
		return diag.NewEnvReport(genName, envErr)
	}
	report := diag.NewReport(genName, diags, nil, false)
	report.Gen = part
	return report
}

// genRepo generates the views of a repository, with the source of a component under test as a
// second library when there is one. While the configuration has an error it reports only that
// and changes no file; otherwise it reads the documents as check does, whatever problems they
// have, which it does not report, and reports only the views that it did not write.
func genRepo(r *repo.Repo, lib, source *library.Library, date string) ([]diag.Diagnostic, *diag.GenPart, *diag.EnvError) {
	m, diags, envErr := loadRepo(r, lib, source)
	if envErr != nil {
		return nil, nil, envErr
	}
	run := gate.Run{Date: date, Files: r.Present}
	gated := gate.Apply(m, diags, run)
	if slices.ContainsFunc(gated, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		return gated, &diag.GenPart{}, nil
	}
	_, _, g := documents.Check(r, m)
	// A selector of a view may ask whether a node is tagged.
	_, tagged := code.Check(r, m, g)
	result, envErr := views.Gen(r, m, g, tagged)
	if envErr != nil {
		return nil, nil, envErr
	}
	// The run has no graph, so that waivers drop what they cover and none of them is checked.
	return gate.Apply(m, result.Diags, run), &diag.GenPart{Changes: result.Changes, Views: &result.Counts}, nil
}
