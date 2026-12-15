package config

import (
	"regexp"
	"sort"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/repo"
)

var repoManifestRe = regexp.MustCompile(`^\.bondstone/(packs|bridges|adapters|presets)/([^/]+)/(pack|bridge|adapter|preset)\.yaml$`)

// Catalogue lists every copy of every component that the repository's own folders, the git
// sources that can be read and the installed library hold, one line each: whether it is the copy in use and how its pin
// stands, and what names the component. It reads the version and description of each copy
// quietly, and then adds a line for each pin of a component that is held nowhere.
// bondstone: REQ-CMP-013
func Catalogue(r *repo.Repo, lib *library.Library, m *Model) []diag.ComponentLine {
	l := &loader{repo: r, lib: lib, peeked: map[string]*peek{}, copies: map[key][]*Copy{}, m: m, gits: m.Sources, sink: &diag.Sink{}}
	l.r.Sink = l.sink
	names := map[key]bool{}
	for path := range r.Files {
		if g := repoManifestRe.FindStringSubmatch(path); g != nil && g[3]+"s" == g[1] {
			names[key{Kind(g[3]), g[2]}] = true
		}
	}
	if lib.Installed() {
		for kind, list := range lib.Components {
			for _, name := range list {
				names[key{Kind(kind), name}] = true
			}
		}
	}
	for _, g := range m.Sources {
		if g.Lib == nil {
			continue
		}
		for kind, list := range g.Lib.Components {
			for _, name := range list {
				names[key{Kind(kind), name}] = true
			}
		}
	}
	var out []diag.ComponentLine
	taken := map[key]*Component{}
	for _, c := range m.allComponents() {
		taken[key{c.Kind, c.Name}] = c
	}
	for k := range names {
		c := taken[k]
		if c != nil && m.fromUnread(c) {
			c = nil
		}
		for _, cp := range l.copiesOf(k) {
			line := diag.ComponentLine{Kind: string(k.kind), Name: k.name, Source: cp.Source, NamedBy: []string{}}
			if cp.HasVersion {
				v := cp.Version.String()
				line.Version = &v
			}
			if cp.Description != "" {
				d := cp.Description
				line.Description = &d
			}
			if g := cp.Git; g != nil {
				line.Git, line.Ref, line.Path = g.Source.URL, g.Source.Ref, g.Source.Path
			}
			if c != nil && c.Dir == cp.Dir {
				line.Used = true
				for _, n := range c.NamedBy {
					line.NamedBy = append(line.NamedBy, n.By)
				}
				if cp.Source == FromLibrary || cp.Source == FromGit {
					s := m.PinState(c)
					line.Pin = &s
				}
			}
			out = append(out, line)
		}
	}
	for _, p := range m.Pins {
		k := key{Kind(p.Kind), p.Name}
		if lib.Has(p.Kind, p.Name) || (taken[k] != nil && taken[k].Source == FromRepository) {
			continue
		}
		v, s := p.Version.String(), "not installed"
		line := diag.ComponentLine{Kind: p.Kind, Name: p.Name, Version: &v, Source: p.Source, Pin: &s, NamedBy: []string{}}
		if p.Source == pins.Git {
			// A source that is not read says nothing about what it holds.
			if g := m.listed(&p); g != nil && (g.Lib == nil || g.Lib.Has(p.Kind, p.Name)) {
				continue
			}
			line.Git, line.Ref, line.Path = p.URL, p.Ref, p.Path
		}
		out = append(out, line)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Kind != b.Kind || a.Name != b.Name {
			return pins.Less(a.Kind, a.Name, b.Kind, b.Name)
		}
		return a.Source == FromRepository && b.Source != FromRepository
	})
	return out
}

// fromUnread tells whether a component is pinned from a listed source that cannot be read, so
// that it is taken from there, and no copy from another place outside the repository is the one
// taken.
// bondstone: REQ-CMP-013
func (m *Model) fromUnread(c *Component) bool {
	if c.Source == FromRepository {
		return false
	}
	p := m.PinOf(c.Kind, c.Name)
	if p == nil {
		return false
	}
	g := m.listed(p)
	return g != nil && g.Lib == nil
}

// SourceLines lists the git sources: those that the configuration lists, in the order they are
// searched, and then those that only the pins name, each with the commit that pins it and whether
// that commit is fetched.
// bondstone: REQ-CMP-013
func (m *Model) SourceLines() []diag.SourceLine {
	var out []diag.SourceLine
	listed := map[string]bool{}
	line := func(url, ref, path string, pin *pins.SourcePin) {
		l := diag.SourceLine{Git: url, Ref: ref, Path: path}
		if pin != nil {
			l.Commit, l.Fetched = pin.Commit, m.store.Has(url, pin.Commit)
		}
		out = append(out, l)
	}
	for _, g := range m.Sources {
		listed[g.Source.ID()] = true
		line(g.Source.URL, g.Source.Ref, g.Source.Path, g.Pin)
	}
	for i, p := range m.SourcePins {
		if !listed[p.ID()] {
			line(p.URL, p.Ref, p.Path, &m.SourcePins[i])
		}
	}
	return out
}

// allComponents lists every component in use: packs, bridges, adapters and presets.
func (m *Model) allComponents() []*Component {
	out := append([]*Component(nil), sortedComps(m.Packs)...)
	out = append(out, sortedComps(m.Bridges)...)
	out = append(out, sortedComps(m.Adapters)...)
	return append(out, m.Presets...)
}
