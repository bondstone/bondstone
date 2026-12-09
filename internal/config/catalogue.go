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

// Catalogue lists every copy of every component that the repository's own folders and the
// installed library hold, one line each: whether it is the copy in use and how its pin
// stands, and what names the component. It reads the version and description of each copy
// quietly, and then adds a line for each pin that the library does not hold.
// bondstone: REQ-CMP-013
func Catalogue(r *repo.Repo, lib *library.Library, m *Model) []diag.ComponentLine {
	l := &loader{repo: r, lib: lib, peeked: map[string]*peek{}, copies: map[key][]*Copy{}, m: m, sink: &diag.Sink{}}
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
	var out []diag.ComponentLine
	taken := map[key]*Component{}
	for _, c := range m.allComponents() {
		taken[key{c.Kind, c.Name}] = c
	}
	for k := range names {
		c := taken[k]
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
			if c != nil && c.Dir == cp.Dir {
				line.Used = true
				for _, n := range c.NamedBy {
					line.NamedBy = append(line.NamedBy, n.By)
				}
				if cp.Source == FromLibrary {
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
		out = append(out, diag.ComponentLine{Kind: p.Kind, Name: p.Name, Version: &v, Source: FromLibrary, Pin: &s, NamedBy: []string{}})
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

// allComponents lists every component in use: packs, bridges, adapters and presets.
func (m *Model) allComponents() []*Component {
	out := append([]*Component(nil), sortedComps(m.Packs)...)
	out = append(out, sortedComps(m.Bridges)...)
	out = append(out, sortedComps(m.Adapters)...)
	return append(out, m.Presets...)
}
