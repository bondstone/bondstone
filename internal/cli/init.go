package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/editing"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/sources"
	"github.com/bondstone/bondstone/internal/version"
	"github.com/bondstone/bondstone/internal/views"
	"github.com/bondstone/bondstone/internal/yamlx"
)

const initName = "init"

// initOptions is what the command line of init gives: the presets and adapters as given, each
// <name> or <name>@<range>, and the other options of the command.
type initOptions struct {
	Presets, Adapters []string
	Target            string
	Managed, Code     []string
	DryRun            bool
}

// runInit runs bondstone init. Every step works on a copy of the repository as it would be, so
// that nothing is written before all of them have succeeded: the profile is loaded, the pins
// planned, the views judged and the repository checked, and only then are the files written.
// bondstone: CMD-init
func runInit(e *env) *diag.Report {
	o := e.opts.init
	if no := profileExists(e.repo.Root); no != nil {
		return initRefused(o, nil, no)
	}
	target, no := initTarget(e.repo.Root, o.Target)
	if no != nil {
		return initRefused(o, nil, no)
	}
	setup, diags, envErr := loadSetup(e, target.Branch)
	if envErr != nil {
		return initFailed(o, envErr)
	}
	if setup == nil {
		return initRefused(o, diags, &diag.EnvError{
			Message: "the profile it would write is wrong",
			Hint:    "Fix the options as the errors say; bondstone packs lists the presets and adapters that are installed.",
		})
	}
	part := &diag.InitPart{DryRun: o.DryRun, Target: &target, Components: setup.components,
		Profile: &diag.InitProfile{File: config.ProfilePath, Text: setup.text}}
	pinned, update := planPins(setup.repo, setup.model)
	part.Update = update
	after, gen, envErr := planViews(e, pinned)
	if envErr != nil {
		return initFailed(o, envErr)
	}
	part.Gen = gen
	if part.Check, envErr = countCheck(e, after); envErr != nil {
		return initFailed(o, envErr)
	}
	if envErr := writeSetup(e.repo, after, part); envErr != nil {
		return initFailed(o, envErr)
	}
	report := diag.NewReport(initName, nil, nil, false)
	report.Init = part
	return report
}

// initRefused is the report of an init that refused and changed nothing, with the problems of
// the configuration it would have written, if that is why.
func initRefused(o initOptions, diags []diag.Diagnostic, why *diag.EnvError) *diag.Report {
	report := diag.NewReport(initName, diags, nil, false)
	report.Outcome = diag.Violations
	report.Init = &diag.InitPart{DryRun: o.DryRun, Refused: why}
	return report
}

// initFailed is the report of an init that could not run.
func initFailed(o initOptions, e *diag.EnvError) *diag.Report {
	report := diag.NewEnvReport(initName, e)
	report.Init = &diag.InitPart{DryRun: o.DryRun}
	return report
}

// profileExists says why init refuses when something lies where the profile belongs, tracked or
// not and whatever it holds; nil when nothing does.
// bondstone: REQ-SET-009
func profileExists(root string) *diag.EnvError {
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(config.ProfilePath))); err != nil {
		return nil
	}
	return &diag.EnvError{
		Message: ".bondstone/profile.yaml exists already",
		Hint:    "Edit it, and run bondstone profile check; bondstone init never writes over a profile.",
	}
}

// initTarget gives the target branch to write, the one given or else the one that the
// repository tells, or says that init refuses because neither is there.
// bondstone: REQ-SET-011
func initTarget(root, given string) (diag.InitTarget, *diag.EnvError) {
	if given != "" {
		return diag.InitTarget{Branch: given, From: "option"}, nil
	}
	if branch, from := repo.TargetBranch(root); branch != "" {
		return diag.InitTarget{Branch: branch, From: from}, nil
	}
	return diag.InitTarget{}, &diag.EnvError{
		Message: "cannot tell the target branch: origin/HEAD names none and HEAD is detached",
		Hint:    "Give the branch that changes are merged into with --target <branch>.",
	}
}

// initProfile gives the text of the profile that init writes, for an engine version, a target
// branch, the presets and adapters as name@range, the managed folders and the globs of code.
// bondstone: REQ-SET-008
func initProfile(engine, target string, presets, adapters, managed, code []string) string {
	v := semver.MustParseVersion(engine)
	lines := []string{
		"# The profile of this repository, written by bondstone init. bondstone check reads it.",
		"engine: " + caret(v),
		"target: " + plainOrQuoted(target, false),
	}
	list := func(key string, values []string, write func(string) string) string {
		out := make([]string, len(values))
		for i, value := range values {
			out[i] = write(value)
		}
		return key + ": [" + strings.Join(out, ", ") + "]"
	}
	reference := func(entry string) string {
		if strings.ContainsAny(entry, " ,") {
			return doubleQuoted(entry)
		}
		return plainOrQuoted(entry, true)
	}
	if len(presets) > 0 {
		lines = append(lines, list("extends", presets, reference))
	}
	if len(adapters) > 0 {
		lines = append(lines, list("adapters", adapters, reference))
	}
	if len(managed) > 0 {
		lines = append(lines, list("managed", managed, doubleQuoted))
	}
	if len(code) > 0 {
		lines = append(lines, "code:", list("  include", code, doubleQuoted))
	}
	return strings.Join(lines, "\n") + "\n"
}

// caret gives the range that accepts the major and minor version of v.
func caret(v semver.Version) string { return fmt.Sprintf("^%d.%d", v.Major, v.Minor) }

func isControl(r rune) bool { return r < 0x20 || r == 0x7f }

// plainOrQuoted writes a value without quotes where YAML reads it back as the same text, and in
// double quotes otherwise.
func plainOrQuoted(s string, inList bool) string {
	if strings.ContainsFunc(s, isControl) {
		return doubleQuoted(s)
	}
	return yamlx.Write(s, inList)
}

// doubleQuoted writes a value in double quotes, with " and \ escaped by \ and every control
// character as an escape, so that no value given ends its line.
func doubleQuoted(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case isControl(r):
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// setupLoad is the configuration that init would write, loaded: the text of the profile, the
// repository as it would be with it, and what the profile takes.
type setupLoad struct {
	text       string
	repo       *repo.Repo
	model      *config.Model
	components []diag.InitComponent
}

// loadSetup checks the configuration that init would write, before anything is written. It loads
// the profile twice: first with * as the range of every preset and adapter named without one,
// which says which copy each takes, then as it will be written, with the ranges of those copies.
// It gives nil and the problems, at their places in that profile, when either is wrong.
// bondstone: REQ-SET-011
func loadSetup(e *env, target string) (*setupLoad, []diag.Diagnostic, *diag.EnvError) {
	o := e.opts.init
	load := func(presets, adapters []string) (*setupLoad, []diag.Diagnostic, *diag.EnvError) {
		s := &setupLoad{text: initProfile(version.Engine, target, presets, adapters, o.Managed, o.Code)}
		s.repo = e.repo.With(map[string][]byte{config.ProfilePath: []byte(s.text)})
		store := sources.OpenStore(e.repo.Root)
		m, diags, envErr := config.LoadWith(s.repo, e.lib, nil, store, config.Offline(store))
		if envErr != nil {
			return nil, nil, envErr
		}
		diags = gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: s.repo.Present})
		if slices.ContainsFunc(diags, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
			return nil, diags, nil
		}
		s.model = m
		return s, nil, nil
	}
	anyVersion := func(entries []string) []string {
		out := make([]string, len(entries))
		for i, entry := range entries {
			out[i] = entry
			if !strings.Contains(entry, "@") {
				out[i] = entry + "@*"
			}
		}
		return out
	}
	first, diags, envErr := load(anyVersion(o.Presets), anyVersion(o.Adapters))
	if first == nil || envErr != nil {
		return nil, diags, envErr
	}
	presets, presetParts := takenCopies(first.model, config.PresetKind, o.Presets)
	adapters, adapterParts := takenCopies(first.model, config.AdapterKind, o.Adapters)
	second, diags, envErr := load(presets, adapters)
	if second == nil || envErr != nil {
		return nil, diags, envErr
	}
	second.components = append(presetParts, adapterParts...)
	return second, nil, nil
}

// takenCopies gives, for the presets or the adapters of the options, the entries as the profile
// names them, and what init says of each: a name given without a range gets the caret range of
// the major and minor version of the copy that the configuration takes, the repository's own
// first and then the installed library's highest that fits.
// bondstone: REQ-SET-008
func takenCopies(m *config.Model, kind config.Kind, given []string) (entries []string, taken []diag.InitComponent) {
	for _, entry := range given {
		name, written, ranged := strings.Cut(entry, "@")
		var c *config.Component
		if kind == config.AdapterKind {
			c = m.Adapters[name]
		} else {
			for _, p := range m.Presets {
				if p.Name == name {
					c = p
				}
			}
		}
		if !ranged {
			written = caret(c.Version)
		}
		entries = append(entries, name+"@"+written)
		taken = append(taken, diag.InitComponent{Kind: string(kind), Name: name, Range: written,
			Version: c.Version.String(), Source: c.Source})
	}
	return entries, taken
}

// planPins plans the pins of what the configuration takes from outside the repository, as update
// plans them, and gives the repository as it would be with them: .bondstone/pins.yaml is there
// only when there is a pin.
// bondstone: REQ-SET-010
func planPins(r *repo.Repo, m *config.Model) (*repo.Repo, *diag.UpdatePart) {
	wanted, wantedSources := wantedPins(m)
	touched, moving := whatMayChange(m, nil, nil)
	changes, unchanged, next := pins.Plan(m.Pins, wanted, touched)
	sourceChanges, sourcesUnchanged, nextSources := pins.PlanSources(m.SourcePins, wantedSources, next, moving)
	part := &diag.UpdatePart{Changes: changes, Pins: diag.PinCounts{Unchanged: unchanged},
		SourceChanges: sourceChanges, Sources: diag.PinCounts{Unchanged: sourcesUnchanged},
		ShowSources: len(m.Sources) > 0 || len(m.SourcePins) > 0}
	for _, c := range changes {
		countChange(&part.Pins, c.Action)
	}
	for _, c := range sourceChanges {
		countChange(&part.Sources, c.Action)
	}
	if len(changes)+len(sourceChanges) == 0 {
		return r, part
	}
	var old []byte
	if r.Present(config.PinsPath) {
		old, _ = r.Read(config.PinsPath)
	}
	if data := pins.Encode(next, nextSources, old); data != nil {
		return r.With(map[string][]byte{config.PinsPath: data}), part
	}
	without := r.With(nil)
	delete(without.Files, config.PinsPath)
	return without, part
}

// planViews plans the views of the repository as it would be with the profile and the pins, as
// gen decides them, and gives the repository as it would be with them too: the views that are
// missing or stale hold their text, and the generated files that no view makes are gone. A view
// that gen would not write is counted as such.
// bondstone: REQ-SET-010
func planViews(e *env, r *repo.Repo) (*repo.Repo, *diag.GenPart, *diag.EnvError) {
	m, _, envErr := loadRepo(r, e.lib, nil)
	if envErr != nil {
		return nil, nil, envErr
	}
	_, _, g := documents.Check(r, m)
	_, tagged := code.Check(r, m, g)
	made := views.Make(m, g, tagged)
	judged, envErr := views.Judge(r, made)
	if envErr != nil {
		return nil, nil, envErr
	}
	part := &diag.GenPart{Views: &diag.ViewCounts{}}
	files := map[string][]byte{}
	for _, j := range judged {
		switch j.State {
		case views.Current:
			part.Views.Unchanged++
		case views.Missing, views.Stale:
			files[j.Made.File] = []byte(j.Made.Text)
			part.Changes = append(part.Changes, diag.GenChange{Action: "written", File: j.Made.File, View: j.Made.Name})
			part.Views.Written++
		default:
			part.Views.Unwritten++
		}
	}
	orphans := views.Orphans(r, made)
	after := r.With(files)
	for _, o := range orphans {
		if _, written := files[o.File]; !written {
			delete(after.Files, o.File)
		}
		part.Changes = append(part.Changes, diag.GenChange{Action: "deleted", File: o.File, View: o.View})
		part.Views.Deleted++
	}
	inGenOrder(part.Changes)
	return after, part, nil
}

// inGenOrder orders the changes of views as gen lists them: by path without case, a deletion
// before a writing, then by bytes.
func inGenOrder(changes []diag.GenChange) {
	sort.Slice(changes, func(i, j int) bool {
		a, b := changes[i], changes[j]
		if x, y := strings.ToLower(a.File), strings.ToLower(b.File); x != y {
			return x < y
		}
		if a.Action != b.Action {
			return a.Action == "deleted"
		}
		return a.File < b.File
	})
}

// countCheck checks the repository as it will be after setup, as check does without a base, and
// counts the errors and warnings. It lists nothing and records no known violation.
// bondstone: REQ-SET-012
func countCheck(e *env, r *repo.Repo) (*diag.CheckCounts, *diag.EnvError) {
	result, envErr := checkRepo(r, e.lib, nil, e.opts.date, baseArg{})
	if envErr != nil {
		return nil, envErr
	}
	counted := diag.NewReport(checkName, result.diags, nil, false).Summary
	return &diag.CheckCounts{Errors: counted.Errors, Warnings: counted.Warnings}, nil
}

// writeSetup writes what init planned, the profile, the pins and the views, and lists the files;
// with --dry-run it writes nothing and only lists them.
// bondstone: REQ-SET-010, REQ-SET-013
func writeSetup(before, after *repo.Repo, part *diag.InitPart) *diag.EnvError {
	change := func(path string) diag.EditChange {
		action := "created"
		if _, there := before.Lookup(path); there {
			action = "written"
		}
		return diag.EditChange{Action: action, File: path}
	}
	var files []editing.File
	var deleted []string
	add := func(path string) {
		b, _ := after.Read(path)
		files = append(files, editing.File{Path: path, Bytes: b})
	}
	add(config.ProfilePath)
	part.Changes = []diag.EditChange{change(config.ProfilePath)}
	if len(part.Update.Changes)+len(part.Update.SourceChanges) > 0 {
		if _, kept := after.Lookup(config.PinsPath); kept {
			add(config.PinsPath)
			part.Changes = append(part.Changes, change(config.PinsPath))
		} else {
			deleted = append(deleted, config.PinsPath)
			part.Changes = append(part.Changes, diag.EditChange{Action: "deleted", File: config.PinsPath})
		}
	}
	for _, c := range part.Gen.Changes {
		if c.Action == "deleted" {
			deleted = append(deleted, c.File)
		} else {
			add(c.File)
		}
		part.Changes = append(part.Changes, diag.EditChange{Action: c.Action, File: c.File, View: c.View})
	}
	if part.DryRun {
		return nil
	}
	// Deletions come first, as in gen, so that a view whose file changed only in case is written
	// where the old file stood.
	for _, path := range deleted {
		if err := os.Remove(filepath.Join(before.Root, filepath.FromSlash(path))); err != nil {
			return &diag.EnvError{
				Message: fmt.Sprintf("the file %s cannot be deleted: %v", path, err),
				Hint:    fmt.Sprintf("Make sure that the folder of %s can be written, see with git status what changed, and run bondstone init again.", path),
			}
		}
	}
	return writeFiles(before.Root, files)
}
