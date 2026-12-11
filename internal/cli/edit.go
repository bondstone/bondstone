package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/editing"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/views"
)

// planner decides what a command changes, from the configuration and the graph of the
// repository as it is.
type planner func(m *config.Model, g *documents.Graph) (*editing.Plan, *editing.Refusal)

// edit runs an editing command: it checks the repository, plans the edit, checks the repository
// as it would be after it, with the views that the edit made stale when withViews says that the
// command writes them, and then refuses or writes. Nothing is written before that is decided.
func edit(e *env, name string, plan planner, withViews bool) *diag.Report {
	before, envErr := checkRepo(e.repo, e.lib, nil, e.opts.date, baseArg{})
	if envErr != nil {
		return diag.NewEnvReport(name, envErr)
	}
	if before.wrong {
		return stopOnConfiguration(name, before.diags, e.opts.dryRun)
	}
	p, no := plan(before.model, before.graph)
	if no != nil {
		return editReport(name, nil, diag.EditPart{DryRun: e.opts.dryRun, Refused: &diag.EnvError{Message: no.Message, Hint: no.Hint}})
	}
	part := p.Part
	part.DryRun = e.opts.dryRun
	if p.Unchanged {
		return editReport(name, nil, part)
	}
	overlay := e.repo.With(p.Files())
	after, envErr := checkRepo(overlay, e.lib, nil, e.opts.date, baseArg{})
	if envErr != nil {
		return diag.NewEnvReport(name, envErr)
	}
	var stale []views.Made
	if withViews && !after.wrong {
		if stale, envErr = madeStale(e.repo, before, overlay, after); envErr != nil {
			return diag.NewEnvReport(name, envErr)
		}
		if len(stale) > 0 {
			files := map[string][]byte{}
			for _, v := range stale {
				files[v.File] = []byte(v.Text)
			}
			overlay = overlay.With(files)
			if after, envErr = checkRepo(overlay, e.lib, nil, e.opts.date, baseArg{}); envErr != nil {
				return diag.NewEnvReport(name, envErr)
			}
		}
	}
	added := newIn(after.diags, before.diags)
	if no := addsErrors(name, p, added); no != nil {
		return editReport(name, added, diag.EditPart{DryRun: e.opts.dryRun, Refused: no})
	}
	if w := part.Waiver; w != nil {
		w.Drops = drops(w, before.diags, after.diags)
		part.Line = diag.WaiveLine(w)
	}
	part.Changes = changes(p, stale)
	if envErr := writeUnlessDryRun(e.repo.Root, e.opts.dryRun, p, stale); envErr != nil {
		return diag.NewEnvReport(name, envErr)
	}
	return editReport(name, added, part)
}

// stopOnConfiguration reports only the problems of a configuration that has an error, as
// profile check does: nothing is planned and nothing changes.
// bondstone: REQ-EDT-003
func stopOnConfiguration(name string, diags []diag.Diagnostic, dryRun bool) *diag.Report {
	r := diag.NewReport(name, diags, nil, false)
	r.Outcome = diag.Configuration
	r.Edit = &diag.EditPart{DryRun: dryRun}
	return r
}

// editReport builds the report of an editing command that ran. Its outcome is what the command
// did, whatever it lists: ok when it wrote, would write, or had nothing to change, and
// violations when it refused.
// bondstone: REQ-EDT-005
func editReport(name string, diags []diag.Diagnostic, part diag.EditPart) *diag.Report {
	r := diag.NewReport(name, diags, nil, false)
	r.Outcome = diag.OK
	if part.Refused != nil {
		r.Outcome = diag.Violations
	}
	r.Edit = &part
	return r
}

// madeStale gives the views that were current before the edit and are stale after it. Every
// other view is left as it is, also one that was missing, stale or blocked.
// bondstone: REQ-EDT-004
func madeStale(r *repo.Repo, before checkResult, edited *repo.Repo, after checkResult) ([]views.Made, *diag.EnvError) {
	was, envErr := views.Judge(r, views.Make(before.model, before.graph, before.tagged))
	if envErr != nil {
		return nil, envErr
	}
	current := map[string]bool{}
	for _, j := range was {
		if j.State == views.Current {
			current[j.Made.Name] = true
		}
	}
	is, envErr := views.Judge(edited, views.Make(after.model, after.graph, after.tagged))
	if envErr != nil {
		return nil, envErr
	}
	var out []views.Made
	for _, j := range is {
		if j.State == views.Stale && current[j.Made.Name] {
			out = append(out, j.Made)
		}
	}
	return out, nil
}

// newIn gives the diagnostics that after holds and before did not, each judged by its severity,
// rule, node, file and detail, and counted: two alike where there was one add one.
// bondstone: REQ-EDT-003
func newIn(after, before []diag.Diagnostic) []diag.Diagnostic {
	type key struct {
		severity                 diag.Severity
		rule, node, file, detail string
	}
	of := func(d diag.Diagnostic) key {
		k := key{severity: d.Severity, rule: d.Rule, file: d.Place.File}
		if d.Node != nil {
			k.node = *d.Node
		}
		if d.Detail != nil {
			k.detail = *d.Detail
		}
		return k
	}
	had := map[key]int{}
	for _, d := range before {
		had[of(d)]++
	}
	sorted := slices.Clone(after)
	diag.Sort(sorted)
	var out []diag.Diagnostic
	for _, d := range sorted {
		if k := of(d); had[k] > 0 {
			had[k]--
			continue
		}
		out = append(out, d)
	}
	return out
}

// addsErrors says why an edit is refused when it adds an error, other than a placeholder in a
// document that it creates, which is there to be filled in; nil when it adds none.
// bondstone: REQ-EDT-003
func addsErrors(name string, p *editing.Plan, added []diag.Diagnostic) *diag.EnvError {
	created := map[string]bool{}
	for _, f := range p.Created {
		created[f.Path] = true
	}
	n := 0
	for _, d := range added {
		if d.Severity == diag.Error && !(d.Rule == diag.DocumentPlaceholder && created[d.Place.File]) {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	errors := "1 error"
	if n > 1 {
		errors = fmt.Sprintf("%d errors", n)
	}
	message := map[string]string{
		newName:       "the new document would add %s; nothing was written",
		statusName:    "the step would add %s; nothing was changed",
		supersedeName: "the replacement would add %s; nothing was changed",
		waiveName:     "the waiver would add %s; nothing was changed",
	}[name]
	hint := p.Hint
	if hint == "" {
		hint = "Fix what is listed first, then run the command again."
	}
	return &diag.EnvError{Message: fmt.Sprintf(message, errors), Hint: hint}
}

// drops counts the violations that a waiver drops: those of its rule on its target that the
// repository had and has no more with it.
// bondstone: REQ-EDT-018
func drops(w *diag.WaiverPart, before, after []diag.Diagnostic) int {
	n := 0
	for _, d := range newIn(before, after) {
		covered := w.All || w.Node != "" && d.Node != nil && *d.Node == w.Node || w.File != "" && d.Place.File == w.File
		if d.Rule == w.Rule && covered {
			n++
		}
	}
	return n
}

// changes lists what an edit does to each file: those it creates, then those it edits, then the
// views it writes, each in the order of their paths.
// bondstone: REQ-EDT-005
func changes(p *editing.Plan, stale []views.Made) []diag.EditChange {
	byPath := func(a, b diag.EditChange) int { return strings.Compare(a.File, b.File) }
	var created, edited, written []diag.EditChange
	for _, f := range p.Created {
		created = append(created, diag.EditChange{Action: "created", File: f.Path, Nodes: f.Nodes})
	}
	for _, f := range p.Edited {
		edited = append(edited, diag.EditChange{Action: "edited", File: f.Path, Nodes: f.Nodes})
	}
	for _, v := range stale {
		written = append(written, diag.EditChange{Action: "written", File: v.File, View: v.Name})
	}
	slices.SortFunc(created, byPath)
	slices.SortFunc(edited, byPath)
	slices.SortFunc(written, byPath)
	return slices.Concat(created, edited, written)
}

// writeUnlessDryRun writes the files of an edit, then its views; with --dry-run it writes
// nothing, and the command reports what it would have written.
// bondstone: REQ-EDT-009
func writeUnlessDryRun(root string, dryRun bool, p *editing.Plan, stale []views.Made) *diag.EnvError {
	if dryRun {
		return nil
	}
	files := slices.Concat(p.Created, p.Edited)
	for _, v := range stale {
		files = append(files, editing.File{Path: v.File, Bytes: []byte(v.Text)})
	}
	return writeFiles(root, files)
}

// writeFiles writes each file whose bytes differ from those on disk, making the folders it
// needs, so that every other file keeps its bytes and its time of modification. What was
// written before a file that cannot be written stays.
// bondstone: REQ-EDT-001
func writeFiles(root string, files []editing.File) *diag.EnvError {
	for _, f := range files {
		path := filepath.Join(root, filepath.FromSlash(f.Path))
		if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, f.Bytes) {
			continue
		}
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		if err == nil {
			err = os.WriteFile(path, f.Bytes, 0o644)
		}
		if err != nil {
			return &diag.EnvError{
				Message: fmt.Sprintf("the file %s cannot be written: %v", f.Path, err),
				Hint:    fmt.Sprintf("Make sure that %s and its folder can be written, see with git status what changed, and run the command again.", f.Path),
			}
		}
	}
	return nil
}
