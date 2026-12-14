package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/editing"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/known"
	"github.com/bondstone/bondstone/internal/repo"
)

const baselineName = "baseline"

// runBaseline runs bondstone baseline: it records the violations of the repository as known,
// with --prune removes the entries of the list that match nothing, and with --adopted records
// the commit at which the repository adopted bondstone.
// bondstone: CMD-baseline
func runBaseline(e *env) *diag.Report {
	switch {
	case e.opts.adopted != "":
		return adopt(e)
	case e.opts.prune:
		return prune(e)
	}
	return record(e)
}

// record checks the repository as check does without a base, and writes the list with an entry
// for each error and warning that may be known, so that it holds exactly the violations of this
// run. It lists those that it could not record.
// bondstone: REQ-ADO-005
func record(e *env) *diag.Report {
	result, envErr := checkRepo(e.repo, e.lib, nil, e.opts.date, baseArg{})
	if envErr != nil {
		return diag.NewEnvReport(baselineName, envErr)
	}
	if result.wrong {
		return wrongBaseline(result.diags)
	}
	var entries []config.KnownEntry
	var unrecorded []diag.Diagnostic
	counts := &diag.BaselineCounts{}
	for _, d := range result.violations {
		if d.Severity != diag.Error && d.Severity != diag.Warn {
			continue
		}
		if entry, ok := known.Entry(d); ok && result.model.NeverKnown(d.Rule) == "" {
			entries = append(entries, entry)
			continue
		}
		unrecorded = append(unrecorded, d)
		if d.Severity == diag.Error {
			counts.Unrecorded.Errors++
		} else {
			counts.Unrecorded.Warnings++
		}
	}
	countRecorded(counts, result.model.Known, known.Sorted(entries))
	old, envErr := readList(e.repo)
	if envErr != nil {
		return diag.NewEnvReport(baselineName, envErr)
	}
	changes, envErr := writeList(e.repo.Root, old, known.Record(entries, old))
	if envErr != nil {
		return diag.NewEnvReport(baselineName, envErr)
	}
	report := diag.NewReport(baselineName, unrecorded, nil, false)
	report.Baseline = &diag.BaselinePart{Changes: changes, Known: counts}
	return report
}

// countRecorded counts the entries that the list holds now, those of them that it did not hold
// before, and those that it no longer holds.
// bondstone: REQ-ADO-005
func countRecorded(counts *diag.BaselineCounts, was, is []config.KnownEntry) {
	before := map[known.Key]bool{}
	for _, entry := range was {
		before[known.EntryKey(entry)] = true
	}
	counts.Written = len(is)
	for _, entry := range is {
		if !before[known.EntryKey(entry)] {
			counts.New++
		}
		delete(before, known.EntryKey(entry))
	}
	counts.Removed = len(before)
}

// prune removes from the list the entries that match nothing, adds none, and keeps every other
// byte.
// bondstone: REQ-ADO-011
func prune(e *env) *diag.Report {
	result, envErr := checkRepo(e.repo, e.lib, nil, e.opts.date, baseArg{})
	if envErr != nil {
		return diag.NewEnvReport(baselineName, envErr)
	}
	if result.wrong {
		return wrongBaseline(result.diags)
	}
	var drop []config.KnownEntry
	for _, u := range result.matched.Unmatched {
		drop = append(drop, u.Entry)
	}
	part := &diag.BaselinePart{Pruned: true,
		Known: &diag.BaselineCounts{Written: len(result.model.Known) - len(drop), Removed: len(drop)}}
	if len(drop) > 0 {
		old, envErr := readList(e.repo)
		if envErr != nil {
			return diag.NewEnvReport(baselineName, envErr)
		}
		if part.Changes, envErr = writeList(e.repo.Root, old, known.Prune(old, drop)); envErr != nil {
			return diag.NewEnvReport(baselineName, envErr)
		}
	}
	report := diag.NewReport(baselineName, nil, nil, false)
	report.Baseline = part
	return report
}

// wrongBaseline reports the problems of a configuration that has an error: nothing changes.
// bondstone: REQ-ADO-005
func wrongBaseline(diags []diag.Diagnostic) *diag.Report {
	report := diag.NewReport(baselineName, diags, nil, false)
	report.Baseline = &diag.BaselinePart{}
	return report
}

// readList gives the bytes of the list of known violations, or nil when there is none.
func readList(r *repo.Repo) ([]byte, *diag.EnvError) {
	if !r.Present(config.KnownPath) {
		return nil, nil
	}
	b, err := r.Read(config.KnownPath)
	if err != nil {
		return nil, &diag.EnvError{Message: fmt.Sprintf("the file %s cannot be read: %v", config.KnownPath, err),
			Hint: "Make sure that " + config.KnownPath + " can be read, and run the command again."}
	}
	return b, nil
}

// writeList writes the new bytes of the list over the old ones, or deletes it when there are
// none, and says what it did; unchanged bytes are not written.
// bondstone: REQ-ADO-005
func writeList(root string, old, list []byte) ([]diag.EditChange, *diag.EnvError) {
	change := func(action string) []diag.EditChange {
		return []diag.EditChange{{Action: action, File: config.KnownPath}}
	}
	switch {
	case list == nil && old == nil, list != nil && bytes.Equal(old, list):
		return nil, nil
	case list == nil:
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(config.KnownPath))); err != nil {
			return nil, &diag.EnvError{Message: fmt.Sprintf("the file %s cannot be deleted: %v", config.KnownPath, err),
				Hint: "Make sure that " + config.KnownPath + " and its folder can be written, and run the command again."}
		}
		return change("deleted"), nil
	}
	if envErr := writeFiles(root, []editing.File{{Path: config.KnownPath, Bytes: list}}); envErr != nil {
		return nil, envErr
	}
	if old == nil {
		return change("created"), nil
	}
	return change("edited"), nil
}

// adopt records the commit that --adopted names as the adoption commit, in the profile. It
// refuses one that is no commit of the target branch with a profile.
// bondstone: REQ-ADO-001
func adopt(e *env) *diag.Report {
	m, diags, envErr := loadVerified(e)
	if envErr != nil {
		return diag.NewEnvReport(baselineName, envErr)
	}
	gated := gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: e.repo.Present})
	if wrong := diag.NewReport(baselineName, gated, nil, false); wrong.Summary.Errors > 0 {
		wrong.Baseline = &diag.BaselinePart{}
		return wrong
	}
	report := diag.NewReport(baselineName, nil, nil, false)
	part := &diag.BaselinePart{}
	report.Baseline = part
	commit, refused, envErr := adoptable(e.repo.Root, e.opts.adopted, m.Profile.Target)
	if envErr != nil {
		return diag.NewEnvReport(baselineName, envErr)
	}
	if refused != nil {
		part.Refused, report.Outcome = refused, diag.Violations
		return report
	}
	old, err := e.repo.Read(config.ProfilePath)
	if err != nil {
		return diag.NewEnvReport(baselineName, &diag.EnvError{Message: fmt.Sprintf("the profile cannot be read: %v", err),
			Hint: "Make sure that " + config.ProfilePath + " can be read, and run the command again."})
	}
	if profile := editing.Adopt(old, commit); !bytes.Equal(old, profile) {
		if envErr := writeFiles(e.repo.Root, []editing.File{{Path: config.ProfilePath, Bytes: profile}}); envErr != nil {
			return diag.NewEnvReport(baselineName, envErr)
		}
		part.Changes = []diag.EditChange{{Action: "edited", File: config.ProfilePath}}
	}
	part.Adopted = commit
	return report
}

// adoptable gives the full id of the commit that a revision names, when it may be recorded as
// the adoption commit: a commit of the target branch that holds a profile.
// bondstone: REQ-ADO-001
func adoptable(root, rev, target string) (string, *diag.EnvError, *diag.EnvError) {
	commit, ok := repo.CommitOf(root, rev)
	if !ok {
		return "", &diag.EnvError{Message: rev + " names no commit of this repository",
			Hint: fmt.Sprintf("Name a commit of the target branch %s, such as --adopted=HEAD on %s.", target, target)}, nil
	}
	if !repo.OnTarget(root, target, commit) {
		return "", &diag.EnvError{Message: fmt.Sprintf("%s is no commit of the target branch %s", commit[:12], target),
			Hint: fmt.Sprintf("Record a commit that %s reaches, after the change that adopted bondstone was merged into it.", target)}, nil
	}
	at, envErr := repo.AtCommit(root, commit)
	if envErr != nil {
		return "", nil, envErr
	}
	defer at.Close()
	if _, ok := at.Lookup(config.ProfilePath); !ok {
		return "", &diag.EnvError{Message: fmt.Sprintf("%s holds no %s", commit[:12], config.ProfilePath),
			Hint: fmt.Sprintf("Record the commit that added the profile to %s, or a later one.", target)}, nil
	}
	return commit, nil, nil
}
