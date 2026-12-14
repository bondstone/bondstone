package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/sources"
)

const updateName = "update"

// updateLoad is the configuration as an update read it.
type updateLoad struct {
	model   *config.Model
	diags   []diag.Diagnostic
	fetched []diag.SourceLine // the pinned commits that --restore fetched
	// concerned are the sources that the names concern, with names; nil without.
	concerned map[string]bool
}

// runUpdate runs bondstone update: it fetches every git source and pins it, pins every
// component that the configuration takes from a git source or the installed library, moves the
// pins that no longer fit and removes those that nothing uses, or, with --restore, fetches what
// is pinned and only verifies.
// bondstone: CMD-update
func runUpdate(e *env) *diag.Report {
	store := sources.OpenStore(e.repo.Root)
	var load updateLoad
	var envErr *diag.EnvError
	switch {
	case e.opts.restore:
		load, envErr = loadRestoring(e, store)
	case len(e.opts.names) > 0:
		load, envErr = loadNamed(e, store)
	default:
		// Every source is fetched at its ref and read at the commit fetched.
		load.model, load.diags, envErr = config.LoadWith(e.repo, e.lib, nil, store,
			func(src sources.Source, _ *pins.SourcePin) (string, config.SourceState, *diag.EnvError) {
				commit, env := store.Fetch(src)
				return commit, config.SourceRead, env
			})
	}
	if envErr != nil {
		report := diag.NewEnvReport(updateName, envErr)
		report.Update = &diag.UpdatePart{}
		return report
	}
	m, diags := load.model, load.diags
	// What is wrong with the configuration, apart from what update resolves itself, stops it.
	// bondstone: REQ-CMP-011
	diags = gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: e.repo.Present})
	if slices.ContainsFunc(diags, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		report := diag.NewReport(updateName, diags, nil, false)
		report.Update = &diag.UpdatePart{}
		return report
	}
	report := diag.NewReport(updateName, nil, nil, false)
	showSources := len(m.Sources) > 0 || len(m.SourcePins) > 0
	if e.opts.restore {
		n := len(m.FromOutside())
		report.Update = &diag.UpdatePart{Pins: diag.PinCounts{Unchanged: n}, Restored: &n,
			Sources: diag.PinCounts{Unchanged: len(m.Sources)}, Fetched: load.fetched, ShowSources: showSources}
		return report
	}
	wanted, wantedSources := wantedPins(m)
	if unknown := pins.Unknown(m.Pins, wanted, e.opts.names); len(unknown) > 0 {
		return refusedNames(unknown)
	}
	touched, moving := whatMayChange(m, e.opts.names, load.concerned)
	changes, unchanged, next := pins.Plan(m.Pins, wanted, touched)
	sourceChanges, sourcesUnchanged, nextSources := pins.PlanSources(m.SourcePins, wantedSources, next, moving)
	part := &diag.UpdatePart{Changes: changes, Pins: diag.PinCounts{Unchanged: unchanged},
		SourceChanges: sourceChanges, Sources: diag.PinCounts{Unchanged: sourcesUnchanged}, ShowSources: showSources}
	for _, c := range changes {
		countChange(&part.Pins, c.Action)
	}
	for _, c := range sourceChanges {
		countChange(&part.Sources, c.Action)
	}
	report.Update = part
	if len(changes)+len(sourceChanges) > 0 {
		if envErr := writePins(e, next, nextSources); envErr != nil {
			failed := diag.NewEnvReport(updateName, envErr)
			failed.Update = &diag.UpdatePart{}
			return failed
		}
	}
	return report
}

// countChange counts one changed pin.
func countChange(c *diag.PinCounts, action string) {
	switch action {
	case "pinned":
		c.Pinned++
	case "moved":
		c.Moved++
	default:
		c.Unpinned++
	}
}

// wantedPins gives the pins that the configuration asks for: one for each component taken from
// outside the repository, and one for each source, at the commit that was read.
func wantedPins(m *config.Model) (components []pins.Pin, listed []pins.SourcePin) {
	for _, c := range m.FromOutside() {
		p := pins.Pin{Kind: string(c.Kind), Name: c.Name, Version: c.Version, Source: c.Source, Fingerprint: c.Fingerprint}
		if c.Git != nil {
			p.URL, p.Ref, p.Path = c.Git.Source.URL, c.Git.Source.Ref, c.Git.Source.Path
		}
		components = append(components, p)
	}
	for _, g := range m.Sources {
		listed = append(listed, pins.SourcePin{URL: g.Source.URL, Ref: g.Source.Ref, Path: g.Source.Path, Commit: g.Commit})
	}
	return components, listed
}

// loadRestoring loads the configuration with each source read at its pin, fetching each pinned
// commit that is missing, and then verifies the pins as every command does.
// bondstone: REQ-CMP-010
func loadRestoring(e *env, store *sources.Store) (load updateLoad, envErr *diag.EnvError) {
	offline := config.Offline(store)
	load.model, load.diags, envErr = config.LoadWith(e.repo, e.lib, nil, store,
		func(src sources.Source, pin *pins.SourcePin) (string, config.SourceState, *diag.EnvError) {
			if pin != nil && !store.Has(src.URL, pin.Commit) {
				if env := store.FetchPinned(src, pin.Commit); env != nil {
					return "", config.SourceNotFetched, env
				}
				load.fetched = append(load.fetched, diag.SourceLine{Git: src.URL, Ref: src.Ref, Path: src.Path, Commit: pin.Commit, Fetched: true})
			}
			return offline(src, pin)
		})
	if envErr != nil {
		return load, envErr
	}
	pinDiags, envErr := load.model.VerifyPins()
	load.diags = append(load.diags, pinDiags...)
	return load, envErr
}

// loadNamed loads the configuration for an update of named components: first with each source at
// its pin, so that it says which sources the names concern, and then, when one of those has moved
// on, with them at the commits their refs name now.
// bondstone: REQ-CMP-009
func loadNamed(e *env, store *sources.Store) (load updateLoad, envErr *diag.EnvError) {
	load.concerned = map[string]bool{}
	pinned := map[string]string{} // the commit that pins each source that was read
	at := func(src sources.Source, pin *pins.SourcePin) (string, config.SourceState, *diag.EnvError) {
		if pin == nil || load.concerned[src.ID()] {
			commit, env := store.Fetch(src)
			return commit, config.SourceRead, env
		}
		pinned[src.ID()] = pin.Commit
		if !store.Has(src.URL, pin.Commit) {
			if env := store.FetchPinned(src, pin.Commit); env != nil {
				return "", config.SourceNotFetched, env
			}
		}
		return pin.Commit, config.SourceRead, nil
	}
	load.model, load.diags, envErr = config.LoadWith(e.repo, e.lib, nil, store, at)
	if envErr != nil {
		return load, envErr
	}
	concern(load.concerned, load.model, e.opts.names)
	moved := false
	for _, g := range load.model.Sources {
		if commit, ok := pinned[g.Source.ID()]; ok && load.concerned[g.Source.ID()] {
			now, env := store.Fetch(g.Source)
			if env != nil {
				return load, env
			}
			moved = moved || now != commit
		}
	}
	if moved {
		load.model, load.diags, envErr = config.LoadWith(e.repo, e.lib, nil, store, at)
		if envErr != nil {
			return load, envErr
		}
		concern(load.concerned, load.model, e.opts.names)
	}
	return load, nil
}

// concern adds the sources that the names concern: those from which a named component is taken,
// and those from which a pin of a named component was taken.
// bondstone: REQ-CMP-009
func concern(concerned map[string]bool, m *config.Model, names []string) {
	for _, c := range m.FromOutside() {
		if c.Git != nil && slices.Contains(names, c.Name) {
			concerned[c.Git.Source.ID()] = true
		}
	}
	for _, p := range m.Pins {
		if p.Source == pins.Git && slices.Contains(names, p.Name) {
			concerned[sourceID(p)] = true
		}
	}
}

func sourceID(p pins.Pin) string { return pins.SourcePin{URL: p.URL, Ref: p.Ref, Path: p.Path}.ID() }

// whatMayChange says which pins an update may change: every one without names; with names,
// those of the named components, of every component taken from a concerned source, and of those
// sources.
// bondstone: REQ-CMP-009
func whatMayChange(m *config.Model, names []string, concerned map[string]bool) (func(kind, name string) bool, func(id string) bool) {
	if len(names) == 0 {
		return func(string, string) bool { return true }, func(string) bool { return true }
	}
	taken := map[string]bool{}
	for _, c := range m.FromOutside() {
		if c.Git != nil && concerned[c.Git.Source.ID()] {
			taken[string(c.Kind)+" "+c.Name] = true
		}
	}
	for _, p := range m.Pins {
		if p.Source == pins.Git && concerned[sourceID(p)] {
			taken[p.Kind+" "+p.Name] = true
		}
	}
	return func(kind, name string) bool { return slices.Contains(names, name) || taken[kind+" "+name] },
		func(id string) bool { return concerned[id] }
}

// refusedNames refuses an update that names what nothing has.
// bondstone: REQ-CMP-009
func refusedNames(unknown []string) *diag.Report {
	var quoted []string
	for _, n := range unknown {
		quoted = append(quoted, fmt.Sprintf("%q", n))
	}
	report := diag.NewReport(updateName, nil, nil, false)
	report.Outcome = diag.Violations
	report.Update = &diag.UpdatePart{Refused: &diag.EnvError{
		Message: "no component from outside the repository and no pin is named " + strings.Join(quoted, ", "),
		Hint:    "Run bondstone packs to list the components and the pins, and name one of them.",
	}}
	return report
}

// writePins writes .bondstone/pins.yaml, in the line endings of the file it replaces, or
// deletes the file when no pin is left.
// bondstone: REQ-CMP-008
func writePins(e *env, next []pins.Pin, listed []pins.SourcePin) *diag.EnvError {
	path := filepath.Join(e.repo.Root, filepath.FromSlash(config.PinsPath))
	old, _ := os.ReadFile(path)
	data := pins.Encode(next, listed, old)
	var err error
	if data == nil {
		err = os.Remove(path)
	} else {
		err = os.WriteFile(path, data, 0o644)
	}
	if err != nil {
		return &diag.EnvError{
			Message: fmt.Sprintf("%s cannot be written: %v", config.PinsPath, err),
			Hint:    "Make .bondstone/pins.yaml writable, or its folder, and run bondstone update again.",
		}
	}
	return nil
}
