package config

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/sources"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// SourceEntry is one entry of sources, of the profile or of a preset.
type SourceEntry struct {
	sources.Source
	Place                         text.Place // where the entry starts
	GitPlace, RefPlace, PathPlace text.Place
}

// SourceState says whether a git source can be read.
type SourceState int

const (
	SourceRead       SourceState = iota // read at its commit
	SourceNotPinned                     // no pin says which commit to read
	SourceNotFetched                    // its commit is not in the folder of fetched sources
	SourceNoPath                        // its commit has no folder of its path
)

// GitSource is a git source that the configuration lists.
type GitSource struct {
	Source  sources.Source
	Entries []SourceEntry // every entry that names it, in the order the sources are searched
	Pin     *pins.SourcePin
	Commit  string // the commit that it is read at, or ""
	State   SourceState
	Lib     *library.Library // its components at that commit, or nil
}

// Policy gives the commit at which a source is read, from the source and its pin, or nil.
type Policy func(src sources.Source, pin *pins.SourcePin) (commit string, state SourceState, env *diag.EnvError)

// Offline reads each source at the commit that pins it, from the folder of fetched sources.
func Offline(store *sources.Store) Policy {
	return func(src sources.Source, pin *pins.SourcePin) (string, SourceState, *diag.EnvError) {
		switch {
		case pin == nil:
			return "", SourceNotPinned, nil
		case !store.Has(src.URL, pin.Commit):
			return "", SourceNotFetched, nil
		}
		return pin.Commit, SourceRead, nil
	}
}

// NeverFetched reads no source: the policy of a fixture, whose new repository has fetched none
// and which may fetch none. A fixture that lists a source, pinned or not, cannot run.
// bondstone: REQ-FXT-002
func NeverFetched(src sources.Source, _ *pins.SourcePin) (string, SourceState, *diag.EnvError) {
	return "", SourceNotFetched, &diag.EnvError{
		Message: "source " + src.Name() + " is not fetched, and a fixture never fetches",
		Hint:    "Take the components of a fixture from the repository or the installed library.",
	}
}

var sourceKeys = []string{"git", "ref", "path"}

// sourceEntries reads a list of git sources, of the profile or of a preset: each a map with git,
// ref and optionally path. An entry with a problem is reported and left out, as is a second
// entry of one source in the list. owner is the profile or the preset, for messages.
// bondstone: REQ-CMP-014
func (l *loader) sourceEntries(n *yamlx.Node, owner string) []SourceEntry {
	items, ok := l.r.List(n, yamlx.In("sources", owner), "git sources, each with git, ref and path")
	if !ok {
		return nil
	}
	var out []SourceEntry
	seen := map[string]bool{}
	for _, it := range items {
		e, ok := l.sourceEntry(it, "an entry of "+yamlx.In("sources", owner))
		if !ok {
			continue
		}
		if seen[e.ID()] {
			l.sink.Invalid(e.Place, diag.ProblemSourceTwice, "the source %s is listed again in %s; expected each source once", e.Name(), owner)
			continue
		}
		seen[e.ID()] = true
		out = append(out, e)
	}
	return out
}

// bondstone: REQ-CMP-014
func (l *loader) sourceEntry(it *yamlx.Node, where string) (SourceEntry, bool) {
	before := l.sink.Errors()
	m, _ := l.r.Map(it, where, sourceKeys, nil)
	if m == nil {
		return SourceEntry{}, false
	}
	e := SourceEntry{Place: it.Place}
	value := func(key string, check func(string) string) (string, text.Place) {
		n := m.Get(key)
		if n == nil {
			return "", text.Place{}
		}
		s, ok := l.r.NonEmptyText(n, yamlx.In(key, where))
		if !ok {
			return "", n.Place
		}
		if strings.HasPrefix(s, "-") {
			l.sink.Invalid(n.Place, diag.ProblemSourceEntry, "%s", sources.Option(key))
		} else if problem := check(s); problem != "" {
			kind := diag.ProblemSourceEntry
			if key == "git" {
				kind = diag.ProblemSourceURL
			}
			l.sink.Invalid(n.Place, kind, "%s", problem)
		}
		return s, n.Place
	}
	git, gitPlace := value("git", func(s string) string { _, problem := sources.CheckURL(s); return problem })
	ref, refPlace := value("ref", sources.CheckRef)
	path, pathPlace := value("path", sources.CheckPath)
	// An entry with an unknown key may have meant it as git or ref, so only the key is said.
	unknown := false
	for _, pair := range it.Pairs {
		unknown = unknown || !m.Has(pair.Key.Text)
	}
	if !unknown {
		for _, key := range []string{"git", "ref"} {
			if !m.Has(key) {
				l.sink.Invalid(e.Place, diag.ProblemMissingKey,
					"the source has no %s; expected git, the URL of a git repository, and ref, a tag, a branch or a commit", key)
			}
		}
	}
	if l.sink.Errors() != before || git == "" || ref == "" {
		return SourceEntry{}, false
	}
	e.Source = sources.New(git, ref, path)
	e.GitPlace, e.RefPlace, e.PathPlace = gitPlace, refPlace, pathPlace
	return e, true
}

// addSources adds the sources that a round of settling found, those of the profile and then those
// of each preset, to the list that is searched: a source that is listed already keeps its place,
// and a new one is read. It tells whether the list grew.
// bondstone: REQ-CMP-002
func (l *loader) addSources(found []SourceEntry) bool {
	fresh := map[*GitSource]bool{}
	grew := false
	for _, e := range found {
		var g *GitSource
		for _, have := range l.gits {
			if have.Source.ID() == e.ID() {
				g = have
			}
		}
		if g == nil {
			g = &GitSource{Source: e.Source}
			l.gits = append(l.gits, g)
			l.readSource(g)
			grew, fresh[g] = true, true
		}
		// The entries are those that the last round found.
		if !fresh[g] {
			g.Entries, fresh[g] = nil, true
		}
		g.Entries = append(g.Entries, e)
	}
	if grew {
		// A new source may hold a copy of any component.
		l.copies = map[key][]*Copy{}
	}
	return grew
}

// readSource reads a source at the commit that the policy gives.
// bondstone: REQ-CMP-002
func (l *loader) readSource(g *GitSource) {
	for i := range l.m.SourcePins {
		if l.m.SourcePins[i].ID() == g.Source.ID() {
			g.Pin = &l.m.SourcePins[i]
		}
	}
	if l.env != nil {
		g.State = SourceNotFetched
		return
	}
	commit, state, env := l.policy(g.Source, g.Pin)
	if env != nil {
		l.env, g.State = env, SourceNotFetched
		return
	}
	g.Commit, g.State = commit, state
	if state != SourceRead {
		return
	}
	lib, hasPath, env := l.store.Open(g.Source, commit)
	switch {
	case env != nil:
		l.env, g.State = env, SourceNotFetched
	case !hasPath:
		g.State = SourceNoPath
	default:
		g.Lib = lib
	}
}

// mightHold tells whether a listed source cannot be read, so that it might hold a component for
// which no copy was found.
// bondstone: REQ-CMP-006
func (l *loader) mightHold() bool {
	for _, g := range l.gits {
		if g.State == SourceNotPinned || g.State == SourceNotFetched {
			return true
		}
	}
	return false
}

// reportSources reports what a source cannot be read for: a folder of its path that its commit
// does not have, at the path of each entry that names it.
// bondstone: REQ-CMP-016
func (l *loader) reportSources() {
	for _, g := range l.gits {
		if g.State != SourceNoPath {
			continue
		}
		for _, e := range g.Entries {
			l.sink.Invalid(e.PathPlace, diag.ProblemSourcePath, "%s", fmt.Sprintf("%s@%s has no folder %s at %s",
				g.Source.URL, g.Source.Ref, g.Source.Path, g.Commit[:min(12, len(g.Commit))]))
		}
	}
}

// submoduleOn gives the first path of a git source, down to path itself, that is a submodule, or
// "". A submodule of the repository itself holds nothing that bondstone lists.
// bondstone: REQ-CMP-016
func (l *loader) submoduleOn(path string) string {
	if _, ok := l.libraryOf(path); !ok {
		return ""
	}
	parts := strings.Split(path, "/")
	for i := 1; i <= len(parts); i++ {
		p := strings.Join(parts[:i], "/")
		if e, ok := l.lookup(p); ok && e.Gitlink {
			return p
		}
	}
	return ""
}

// reportSubmodule reports a file or folder of a component that is a submodule.
// bondstone: REQ-CMP-016
func (l *loader) reportSubmodule(path string) {
	l.sink.Invalid(text.FileOnly(path), diag.ProblemSubmodule, "%s is a submodule, which bondstone does not follow", path)
}
