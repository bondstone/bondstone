package cli

import (
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/fixtures"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
)

const packTestName = "pack test"

// runPackTest runs bondstone pack test: it finds the components to test, runs the fixtures of
// each as a repository of its own, and says which fixtures produce what they expect. It ends
// with exit status 2 when a fixture is wrong, else 1 when one failed, else 0.
// bondstone: CMD-pack-test
func runPackTest(e *env) *diag.Report {
	root := ""
	if e.repo != nil {
		root = e.repo.Root
	}
	components, envErr := fixtures.Find(e.start, e.opts.names, root)
	if envErr != nil {
		return diag.NewEnvReport(packTestName, envErr)
	}
	// The base of a fixture is checked against as --base=<id> does. A fixture never fetches.
	check := func(r *repo.Repo, lib, source *library.Library, date, base string) ([]diag.Diagnostic, *diag.EnvError) {
		result, env := checkRepoWith(r, lib, source, config.NeverFetched, date, baseArg{rev: base})
		return result.diags, env
	}
	// The views of a state are written as bondstone gen writes them. A repository whose
	// configuration cannot be loaded at all is left to the check, which says why.
	gen := func(dir string, lib, source *library.Library, date string) *diag.EnvError {
		r, env := repo.Open(dir)
		if env != nil {
			return env
		}
		if _, _, env := loadRepoWith(r, lib, source, config.NeverFetched); env != nil {
			return nil
		}
		_, _, env = genRepo(r, lib, source, date)
		return env
	}
	results, problems, envErr := fixtures.Run(e.start, components, e.lib, check, gen, e.opts.date)
	if envErr != nil {
		return diag.NewEnvReport(packTestName, envErr)
	}
	report := diag.NewReport(packTestName, problems, nil, false)
	part := &diag.FixturesPart{}
	for _, res := range results {
		line := diag.FixtureLine{Kind: res.Component.Kind, Name: res.Component.Name, Folder: res.Component.Folder,
			Fixture: res.Fixture, Result: res.Outcome, Reason: res.Reason, Unexpected: res.Unexpected}
		for _, m := range res.Missing {
			entry := diag.Entry{}
			for _, w := range m.Written {
				entry = append(entry, diag.EntryKey{Key: w.Key, Value: w.Value, Flow: w.Flow})
			}
			line.Missing = append(line.Missing, entry)
		}
		switch res.Outcome {
		case fixtures.Pass:
			part.Tested.Passed++
		case fixtures.Fail:
			part.Tested.Failed++
			report.Outcome = max(report.Outcome, diag.Violations)
		}
		part.Lines = append(part.Lines, line)
	}
	report.Fixtures = part
	return report
}
