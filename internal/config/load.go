// Package config reads a repository's configuration into one model: the profile, and the
// packs and bridges it names, with their types, links, rules, views and templates.
package config

import (
	"sort"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Model is the configuration of a repository, read and resolved.
type Model struct {
	Profile     *Profile
	Packs       map[string]*Component
	Bridges     map[string]*Component
	Index       map[string]map[string][]string // kind (type, link, rule, view) → short name → components
	RoleHolders map[string][]*Type
	Counts      diag.Counts

	linksFrom, linksTo map[*Type][]*Link
}

type loader struct {
	repo      *repo.Repo
	sink      *diag.Sink
	r         yamlx.Reader
	m         *Model
	roleGiven map[string]bool

	cur       *Component // the component whose rules and views are being read; nil for the profile
	ruleTypes []*NameRef // the types that the select of the rule being read names
	uses      []nameUse  // the names that rules and views refer to, resolved once all is loaded
}

// Load reads the configuration of a repository in two passes: it loads the profile and each
// component the profile names, every file on its own, and then resolves what they name
// across components, so that the result does not depend on the order of the profile's
// lists. It gives the diagnostics it found, or an environment error that ends the run.
func Load(r *repo.Repo) (*Model, []diag.Diagnostic, *diag.EnvError) {
	l := &loader{repo: r, m: &Model{Packs: map[string]*Component{}, Bridges: map[string]*Component{}}}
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

	l.loadAll()
	l.resolve()
	l.indexLinks()
	l.count()
	return l.m, l.sink.Diagnostics(), nil
}

func (l *loader) setSink(s *diag.Sink) {
	l.sink = s
	l.r.Sink = s
}

// loadAll loads the packs and bridges the profile names, each on its own, by kind and name,
// and goes on after one that cannot be read or parsed.
// bondstone: REQ-CFG-004, REQ-CFG-009
func (l *loader) loadAll() {
	for _, kind := range []Kind{PackKind, BridgeKind} {
		refs, into := l.m.Profile.Packs, l.m.Packs
		if kind == BridgeKind {
			refs, into = l.m.Profile.Bridges, l.m.Bridges
		}
		sorted := append(refs[:0:0], refs...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
		for _, ref := range sorted {
			into[ref.Name] = l.loadComponent(kind, ref)
		}
	}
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
	l.viewFiles()
	l.groups()
}

// count counts what was loaded: packs, bridges, types of both kinds, links, and rules and
// views, the profile's own included.
// bondstone: REQ-CFG-028
func (l *loader) count() {
	c := &l.m.Counts
	c.Packs, c.Bridges = len(l.m.Packs), len(l.m.Bridges)
	for _, comp := range l.components() {
		c.Types += len(comp.Types)
		c.Links += len(comp.Links)
		c.Rules += len(comp.Rules)
		c.Views += len(comp.Views)
	}
	c.Rules += len(l.m.Profile.Rules)
	c.Views += len(l.m.Profile.Views)
}
