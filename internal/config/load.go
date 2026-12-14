// Package config reads a repository's configuration into one model: the profile, the presets
// it extends, and the packs, bridges and adapters they name, with their types, links, rules,
// views and templates.
package config

import (
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/sources"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Model is the configuration of a repository, read and resolved.
type Model struct {
	Profile     *Profile
	Presets     []*Component // in the order they are applied
	Packs       map[string]*Component
	Bridges     map[string]*Component
	Adapters    map[string]*Component
	Library     *library.Library
	Sources     []*GitSource // the git sources that are listed, in the order they are searched
	Pins        []pins.Pin
	SourcePins  []pins.SourcePin               // the pins of sources, in the order of the file
	Known       []KnownEntry                   // the list of known violations, in the order of its file
	PinsRead    bool                           // .bondstone/pins.yaml was read and holds no problem
	Index       map[string]map[string][]string // kind (type, link, rule, view) → short name → components
	RoleHolders map[string][]*Type
	Counts      diag.Counts

	linksFrom, linksTo map[*Type][]*Link
	sev                *severityLayers
	// read gives the bytes of a file of the repository or of the installed library, as Load read
	// the configuration.
	read  func(path string) ([]byte, error)
	store *sources.Store
}

type loader struct {
	repo      *repo.Repo
	lib       *library.Library
	srcLib    *library.Library
	gits      []*GitSource
	store     *sources.Store
	policy    Policy
	env       *diag.EnvError // why a source cannot be read at all
	peeked    map[string]*peek
	copies    map[key][]*Copy
	sink      *diag.Sink
	r         yamlx.Reader
	m         *Model
	roleGiven map[string]bool

	cur       *Component // the component whose rules and views are being read; nil for the profile
	ruleTypes []*NameRef // the types that the select of the rule being read names
	underBase int        // how many base selectors hold the selector being read
	uses      []nameUse  // the names that rules and views refer to, resolved once all is loaded
}

// Load reads the configuration of a repository in two passes: it loads the profile, the
// presets it extends and each component they name, every file on its own, and then resolves
// what they name across components, so that the result does not depend on the order of the
// lists. A component is taken from the repository, from a git source or from the installed
// library, whichever copy fits first. It gives the diagnostics it found, or an environment error
// that ends the run. lib is the installed library, or nil. source is the folder of a component
// under test, as a second library whose copies need no pin, or nil. A git source is read at the
// commit that pins it, and nothing is fetched.
func Load(r *repo.Repo, lib, source *library.Library) (*Model, []diag.Diagnostic, *diag.EnvError) {
	return LoadWith(r, lib, source, nil, nil)
}

// LoadWith reads the configuration as Load does, with the git sources read at the commits that
// policy gives, from store; nil stands for the folder of the repository and for Offline.
func LoadWith(r *repo.Repo, lib, source *library.Library, store *sources.Store, policy Policy) (*Model, []diag.Diagnostic, *diag.EnvError) {
	if store == nil {
		store = sources.OpenStore(r.Root)
	}
	if policy == nil {
		policy = Offline(store)
	}
	l := &loader{
		store: store, policy: policy,
		repo: r, lib: lib, srcLib: source, peeked: map[string]*peek{}, copies: map[key][]*Copy{},
		m: &Model{Packs: map[string]*Component{}, Bridges: map[string]*Component{}, Adapters: map[string]*Component{}, Library: lib},
	}
	l.m.read, l.m.store = l.read, store
	// The profile is read into a sink of its own: when its engine range does not accept this
	// engine, nothing else is reported.
	l.setSink(&diag.Sink{})
	if link := l.symlinkOn(ProfilePath); link == "" {
		if _, ok := r.Lookup(ProfilePath); !ok {
			return nil, nil, &diag.EnvError{
				Message: "missing .bondstone/profile.yaml at the root of the repository",
				Hint: "Create .bondstone/profile.yaml at the root of the repository, with at least " +
					"engine, such as engine: ^1.0, and target, the name of the target branch.",
			}
		}
	}
	doc, _ := l.doc(ProfilePath)
	if doc != nil {
		if env := l.readProfile(doc); env != nil {
			return nil, nil, env
		}
	} else {
		l.m.Profile = &Profile{}
	}
	profileSink := l.sink
	l.setSink(&diag.Sink{})
	l.sink.Merge(profileSink)

	l.readPins()
	l.m.Known = l.readKnown()
	l.loadAll()
	if l.env != nil {
		return nil, nil, l.env
	}
	l.m.Sources = l.gits
	l.reportSources()
	l.resolve()
	l.indexLinks()
	l.count()
	return l.m, l.sink.Diagnostics(), nil
}

func (l *loader) setSink(s *diag.Sink) {
	l.sink = s
	l.r.Sink = s
}

// loadAll loads the presets that the profile extends, in order, and the packs, bridges and
// adapters that the profile and the presets name, each on its own, and goes on after one that
// cannot be read or parsed.
// bondstone: REQ-CFG-004, REQ-CFG-009
func (l *loader) loadAll() {
	picks := l.settle()
	l.loadPresets(picks)
	l.loadPacksAndBridges()
}

// resolve checks, once every component is loaded, what they name across each other.
func (l *loader) resolve() {
	l.buildIndex()
	for _, name := range sortedKeys(l.m.Packs) {
		if c := l.m.Packs[name]; !c.Unreadable {
			l.templates(c)
		}
	}
	l.resolveRoles()
	l.resolveLinks()
	for _, name := range sortedKeys(l.m.Packs) {
		if c := l.m.Packs[name]; !c.Unreadable {
			l.supersedableLinks(c)
		}
	}
	for _, name := range sortedKeys(l.m.Bridges) {
		if c := l.m.Bridges[name]; !c.Unreadable {
			l.checkRequires(c)
		}
	}
	l.clashes()
	l.resolveUses()
	l.fitRules()
	l.fitViews()
	l.viewFiles()
	l.groups()
	l.applySeverities()
}

// count counts what was loaded: packs, bridges, adapters, types of both kinds, links, and rules and
// views, the profile's own included.
// bondstone: REQ-CFG-028
func (l *loader) count() {
	c := &l.m.Counts
	c.Presets, c.Packs, c.Bridges, c.Adapters = len(l.m.Presets), len(l.m.Packs), len(l.m.Bridges), len(l.m.Adapters)
	for _, p := range l.m.Presets {
		c.Rules += len(p.Rules)
	}
	for _, comp := range l.components() {
		c.Types += len(comp.Types)
		c.Links += len(comp.Links)
		c.Rules += len(comp.Rules)
		c.Views += len(comp.Views)
	}
	c.Rules += len(l.m.Profile.Rules)
	c.Views += len(l.m.Profile.Views)
}

// fitRules judges the requirements of every rule against the types the rule selects.
func (l *loader) fitRules() {
	for _, c := range append(append([]*Component(nil), l.m.Presets...), l.components()...) {
		for _, r := range sortedRules(c.Rules) {
			l.fitsNames(r)
		}
	}
	for _, r := range sortedRules(l.m.Profile.Rules) {
		l.fitsNames(r)
	}
}
