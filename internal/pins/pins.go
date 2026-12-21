// Package pins plans and writes .bondstone/pins.yaml, which pins each git source at a commit and
// each component that the repository takes from a git source or the installed library.
package pins

import (
	"sort"

	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/text"
)

// The places a component can be pinned from.
const (
	Library = "library"
	Git     = "git"
)

// Pin is one entry of pins in .bondstone/pins.yaml.
type Pin struct {
	Kind    string // pack, bridge, adapter or preset
	Name    string
	Version semver.Version
	Source  string // library or git
	// URL, Ref and Path name the git source, with source git; URL has no user info.
	URL, Ref, Path string
	Fingerprint    string
	Place          text.Place
}

// From names where a component is pinned from: library, or its git source.
func (p Pin) From() string {
	if p.Source != Git {
		return Library
	}
	return SourceName(p.URL, p.Ref, p.Path)
}

// SourcePin is one entry of sources in .bondstone/pins.yaml.
type SourcePin struct {
	URL, Ref, Path string // URL without user info
	Commit         string
	Place          text.Place
}

// Name names the source that is pinned.
func (p SourcePin) Name() string { return SourceName(p.URL, p.Ref, p.Path) }

// ID tells one source from another.
func (p SourcePin) ID() string { return p.URL + "\x00" + p.Ref + "\x00" + p.Path }

// SourceName is how output names a git source: its URL without user info, @ and its ref,
// followed by : and its path when it has one.
// bondstone: REQ-CMP-008
func SourceName(url, ref, path string) string {
	name := url + "@" + ref
	if path != "" {
		name += ":" + path
	}
	return name
}

// Change is one line of what an update did to the pin of a component.
type Change struct {
	Action      string // pinned, moved or unpinned
	Kind        string
	Name        string
	Version     semver.Version
	Previous    *semver.Version
	Fingerprint *string
	ContentOnly bool // a move at the same version that changed the content
	// Source, URL, Ref and Path say where the component is pinned from now, or was.
	Source, URL, Ref, Path string
	MovedFrom              *string // for a move whose place changed: library or the source's name
}

// SourceChange is one line of what an update did to the pin of a git source.
type SourceChange struct {
	Action         string // pinned, moved or unpinned
	URL, Ref, Path string
	Commit         string // the commit pinned now, or "" when unpinned
	Previous       string // for a move, the commit pinned before
	Was            string // for an unpinned source, the commit that was pinned
}

// Name names the source that the change is about.
func (c SourceChange) Name() string { return SourceName(c.URL, c.Ref, c.Path) }

var kindOrder = map[string]int{"pack": 0, "bridge": 1, "adapter": 2, "preset": 3}

// Less orders pins by kind, packs before bridges before adapters before presets, and then by
// name.
func Less(kindA, nameA, kindB, nameB string) bool {
	if kindOrder[kindA] != kindOrder[kindB] {
		return kindOrder[kindA] < kindOrder[kindB]
	}
	return nameA < nameB
}

// Sort orders pins by kind and then by name.
// bondstone: REQ-CMP-008
func Sort(pins []Pin) {
	sort.SliceStable(pins, func(i, j int) bool { return Less(pins[i].Kind, pins[i].Name, pins[j].Kind, pins[j].Name) })
}

// SortSources orders the pins of sources by URL, then ref, then path, byte by byte.
// bondstone: REQ-CMP-008
func SortSources(pins []SourcePin) {
	sort.SliceStable(pins, func(i, j int) bool {
		a, b := pins[i], pins[j]
		switch {
		case a.URL != b.URL:
			return a.URL < b.URL
		case a.Ref != b.Ref:
			return a.Ref < b.Ref
		}
		return a.Path < b.Path
	})
}
