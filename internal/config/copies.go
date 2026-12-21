package config

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// key identifies a component by kind and name.
type key struct {
	kind Kind
	name string
}

// peek is what is read of a manifest without reporting anything: its version and
// description, and, for a preset, what it names.
type peek struct {
	version     semver.Version
	hasVersion  bool
	description string
	extends     []semver.Ref
	packs       []semver.Ref
	bridges     []semver.Ref
	adapters    []semver.Ref
	sources     []SourceEntry
}

// quietly runs f with the diagnostics it reports kept apart from the loader's own.
func (l *loader) quietly(f func()) {
	saved := l.sink
	l.setSink(&diag.Sink{})
	defer l.setSink(saved)
	f()
}

// peekCopy reads the version and description of a manifest, and what a preset names, and
// reports nothing. A manifest that cannot be read gives no version.
func (l *loader) peekCopy(cp *Copy, kind Kind) *peek {
	if p, ok := l.peeked[cp.Manifest]; ok {
		return p
	}
	p := &peek{}
	l.peeked[cp.Manifest] = p
	l.quietly(func() {
		doc, st := l.doc(cp.Manifest)
		if st != fileRead || doc == nil || doc.Root == nil || doc.Root.Kind != yamlx.Mapping {
			return
		}
		for _, pair := range doc.Root.Pairs {
			if pair.Key.Kind != yamlx.Scalar {
				continue
			}
			switch pair.Key.Text {
			case "version":
				p.version, p.hasVersion = l.r.Version(pair.Value, "version")
			case "description":
				p.description, _ = l.r.NonEmptyText(pair.Value, "description")
			case "extends":
				if kind == PresetKind {
					p.extends = l.refs(pair.Value, "extends", "preset")
				}
			case "packs":
				if kind == PresetKind {
					p.packs = l.refs(pair.Value, "packs", "pack")
				}
			case "bridges":
				if kind == PresetKind {
					p.bridges = l.refs(pair.Value, "bridges", "bridge")
				}
			case "adapters":
				if kind == PresetKind {
					p.adapters = l.refs(pair.Value, "adapters", "adapter")
				}
			case "sources":
				if kind == PresetKind {
					p.sources = l.sourceEntries(pair.Value, "the preset")
				}
			}
		}
	})
	return p
}

// copiesOf finds the copies of a component: the repository's own, in
// .bondstone/<kind>s/<name>/, then those of each git source in the order the sources are
// searched, and then the installed library's.
func (l *loader) copiesOf(k key) []*Copy {
	if cs, ok := l.copies[k]; ok {
		return cs
	}
	var out []*Copy
	add := func(source, dir string) *Copy {
		cp := &Copy{Source: source, Dir: dir, Manifest: dir + "/" + string(k.kind) + ".yaml"}
		p := l.peekCopy(cp, k.kind)
		cp.Version, cp.HasVersion, cp.Description = p.version, p.hasVersion, p.description
		out = append(out, cp)
		return cp
	}
	dir := configPath(k.kind.folder(), k.name)
	manifest := dir + "/" + string(k.kind) + ".yaml"
	if _, ok := l.repo.Lookup(manifest); ok || l.symlinkOn(manifest) != "" {
		add(FromRepository, dir)
	}
	// The source of a component under test comes after the repository's own copy and before the
	// installed library's, and needs no pin.
	// bondstone: REQ-FXT-003
	if l.srcLib.Installed() && l.srcLib.Has(string(k.kind), k.name) {
		add(FromSource, library.SourcePrefix+k.kind.folder()+"/"+k.name)
	}
	l.gitCopies(k, add)
	if l.lib.Installed() {
		libDir := library.Prefix + k.kind.folder() + "/" + k.name
		if l.lib.Has(string(k.kind), k.name) {
			add(FromLibrary, libDir)
		}
	}
	l.copies[k] = out
	return out
}

// gitCopies adds the copy that each git source holds, in the order the sources are searched.
// bondstone: REQ-CMP-002
func (l *loader) gitCopies(k key, add func(source, dir string) *Copy) {
	for _, g := range l.gits {
		if g.Lib != nil && g.Lib.Has(string(k.kind), k.name) {
			add(FromGit, g.Source.Prefix()+k.kind.folder()+"/"+k.name).Git = g
		}
	}
}

// fits tells whether a copy's version is accepted by every range that names it. A copy whose
// version cannot be read fits, so that its own problems are reported instead.
func fits(cp *Copy, namings []Naming) bool {
	if !cp.HasVersion {
		return true
	}
	for _, n := range namings {
		if !n.Ref.Range.Accepts(cp.Version) {
			return false
		}
	}
	return true
}

// firstFitting takes the first copy, in the order of copiesOf, that every range accepts, or
// nil.
// bondstone: REQ-CMP-002
func (l *loader) firstFitting(k key, namings []Naming) *Copy {
	for _, cp := range l.copiesOf(k) {
		if fits(cp, namings) {
			return cp
		}
	}
	return nil
}

// settle chooses the copy of each preset. The ranges that name a preset come from the
// profile and from the presets that name it, and those depend on which copies were taken,
// so the choice is repeated, with the presets walked again, until it no longer changes.
// bondstone: REQ-CMP-002
func (l *loader) settle() map[key]*Copy {
	picks := map[key]*Copy{}
	for round := 0; ; round++ {
		namings := map[key][]Naming{}
		visited, onPath := map[string]bool{}, map[string]bool{}
		var visit func(refs []semver.Ref, by string)
		listed := slices.Clone(l.m.Profile.Sources)
		add := func(kind Kind, refs []semver.Ref, by string) {
			for _, r := range refs {
				k := key{kind, r.Name}
				namings[k] = append(namings[k], Naming{By: by, Ref: r})
			}
		}
		visit = func(refs []semver.Ref, by string) {
			for _, ref := range refs {
				k := key{PresetKind, ref.Name}
				namings[k] = append(namings[k], Naming{By: by, Ref: ref})
				if visited[ref.Name] || onPath[ref.Name] {
					continue
				}
				visited[ref.Name] = true
				cp := picks[k]
				if cp == nil {
					if cs := l.copiesOf(k); len(cs) > 0 {
						cp = cs[0]
					}
				}
				if cp == nil {
					continue
				}
				p := l.peekCopy(cp, PresetKind)
				onPath[ref.Name] = true
				add(PackKind, p.packs, ref.Name)
				add(BridgeKind, p.bridges, ref.Name)
				add(AdapterKind, p.adapters, ref.Name)
				visit(p.extends, ref.Name)
				delete(onPath, ref.Name)
				// The sources of each preset come after those of the presets it extends.
				listed = append(listed, p.sources...)
			}
		}
		visit(l.m.Profile.Extends, "profile")
		grew := l.addSources(listed)
		next := map[key]*Copy{}
		for k, ns := range namings {
			if k.kind == PresetKind {
				next[k] = l.firstFitting(k, ns)
			}
		}
		changed := grew
		for k, cp := range next {
			if !sameCopy(picks[k], cp) {
				changed = true
			}
		}
		for k := range picks {
			if _, ok := next[k]; !ok {
				changed = true
			}
		}
		if !changed {
			return picks
		}
		if !grew && round > len(visited)+len(l.gits)+1 {
			// A choice that still changes: no copy fits.
			for k, cp := range next {
				if !sameCopy(picks[k], cp) {
					next[k] = nil
				}
			}
			return next
		}
		picks = next
	}
}

// sameCopy tells whether two copies are the same one.
func sameCopy(a, b *Copy) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Manifest == b.Manifest
}

// loadPresets walks the presets depth-first from the profile's extends, each after the
// presets it extends and only the first time it is reached, and loads the copy chosen for
// each. A preset that is reached again while it is still being walked closes a circle.
// bondstone: REQ-CFG-032
func (l *loader) loadPresets(picks map[key]*Copy) map[key][]Naming {
	namings := map[key][]Naming{}
	visited, onPath := map[string]bool{}, map[string]bool{}
	var path []string
	var visit func(refs []semver.Ref, by string)
	visit = func(refs []semver.Ref, by string) {
		for _, ref := range refs {
			k := key{PresetKind, ref.Name}
			namings[k] = append(namings[k], Naming{By: by, Ref: ref})
			switch {
			case onPath[ref.Name] && by == ref.Name:
				l.sink.Invalid(ref.Place, diag.ProblemPresetCircle, "the preset %s extends itself", ref.Name)
				continue
			case onPath[ref.Name]:
				from := 0
				for i, n := range path {
					if n == ref.Name {
						from = i
					}
				}
				circle := append(append([]string(nil), path[from:]...), ref.Name)
				l.sink.Invalid(ref.Place, diag.ProblemPresetCircle,
					"the preset %s extends itself through %s", ref.Name, strings.Join(circle, " -> "))
				continue
			case visited[ref.Name]:
				continue
			}
			visited[ref.Name] = true
			var c *Component
			if cp := picks[k]; cp != nil {
				c = l.loadComponent(PresetKind, ref.Name, cp)
			} else {
				c = &Component{Kind: PresetKind, Name: ref.Name, Unreadable: true,
					Types: map[string]*Type{}, Links: map[string]*Link{}, Rules: map[string]*Rule{}, Views: map[string]*View{}}
			}
			onPath[ref.Name] = true
			path = append(path, ref.Name)
			visit(c.Extends, ref.Name)
			path = path[:len(path)-1]
			delete(onPath, ref.Name)
			// Each preset comes after the presets it extends.
			l.m.Presets = append(l.m.Presets, c)
		}
	}
	visit(l.m.Profile.Extends, "profile")
	for _, c := range l.m.Presets {
		k := key{PresetKind, c.Name}
		l.finishComponent(c, picks[k], namings[k])
	}
	return namings
}

// finishComponent records what names a component and the copies found for it, and reports a
// component that no copy supplies: at each entry that names it.
// bondstone: REQ-CMP-002
func (l *loader) finishComponent(c *Component, taken *Copy, namings []Naming) {
	k := key{c.Kind, c.Name}
	c.Copies = l.copiesOf(k)
	c.NamedBy = l.inOrder(namings)
	if taken != nil {
		return
	}
	c.Unreadable = true
	if len(c.Copies) == 0 && l.mightHold() {
		return
	}
	for _, n := range c.NamedBy {
		l.sink.Invalid(n.Ref.Place, l.problemFor(c), "%s", l.noCopy(c, n))
	}
}

// problemFor gives the kind of problem of a component that no copy supplies.
func (l *loader) problemFor(c *Component) diag.Problem {
	if len(c.Copies) == 0 {
		return diag.ProblemMissingComponent
	}
	if len(c.Copies) == 1 {
		return diag.ProblemVersionNotAccepted
	}
	return diag.ProblemNoCopyFits
}

// noCopy says why no copy of a component was taken, for the entry n that names it: the
// manifest that neither place holds, or each copy found with its version and place.
// bondstone: REQ-CFG-009
func (l *loader) noCopy(c *Component, n Naming) string {
	switch len(c.Copies) {
	case 0:
		manifest := configPath(c.Kind.folder(), c.Name, string(c.Kind)+".yaml")
		if !l.lib.Installed() {
			none := "no library is installed"
			if len(l.gits) > 0 {
				none = "no git source holds it and " + none
			}
			return fmt.Sprintf("the %s %s has no manifest: %s is missing, and %s", c.Kind, c.Name, manifest, none)
		}
		if len(l.gits) > 0 {
			return fmt.Sprintf("the %s %s has no manifest: %s is missing, and neither the repository, a git source nor the installed library holds the %s %s",
				c.Kind, c.Name, manifest, c.Kind, c.Name)
		}
		return fmt.Sprintf("the %s %s has no manifest: %s is missing, and neither the repository nor the installed library holds the %s %s",
			c.Kind, c.Name, manifest, c.Kind, c.Name)
	case 1:
		cp := c.Copies[0]
		return fmt.Sprintf("the %s %s is at version %s, which %s does not accept", c.Kind, c.Name, cp.Version, n.Ref.Range.Text)
	}
	var list []string
	for _, cp := range c.Copies {
		list = append(list, fmt.Sprintf("%s in %s", versionWord(cp), cp.where()))
	}
	return fmt.Sprintf("no copy of the %s %s fits: %s; expected one that every range accepts, such as %s",
		c.Kind, c.Name, strings.Join(list, ", "), n.Ref.Range.Text)
}

func versionWord(cp *Copy) string {
	if !cp.HasVersion {
		return "an unreadable version"
	}
	return cp.Version.String()
}

// inOrder sorts the entries that name a component by the order the layers are applied: the
// presets in the order they are applied, then the profile.
func (l *loader) inOrder(namings []Naming) []Naming {
	rank := map[string]int{}
	for i, p := range l.m.Presets {
		rank[p.Name] = i
	}
	rank["profile"] = len(l.m.Presets)
	out := append([]Naming(nil), namings...)
	sort.SliceStable(out, func(i, j int) bool { return rank[out[i].By] < rank[out[j].By] })
	return out
}

// loadPacksAndBridges takes the copy of each pack, bridge and adapter that the profile or a
// preset names, and loads it, by kind and name, whatever the order of the lists.
// bondstone: REQ-CFG-009
func (l *loader) loadPacksAndBridges() {
	namings := map[key][]Naming{}
	add := func(kind Kind, refs []semver.Ref, by string) {
		for _, r := range refs {
			k := key{kind, r.Name}
			namings[k] = append(namings[k], Naming{By: by, Ref: r})
		}
	}
	for _, p := range l.m.Presets {
		add(PackKind, p.Packs, p.Name)
		add(BridgeKind, p.Bridges, p.Name)
		add(AdapterKind, p.Adapters, p.Name)
	}
	add(PackKind, l.m.Profile.Packs, "profile")
	add(BridgeKind, l.m.Profile.Bridges, "profile")
	add(AdapterKind, l.m.Profile.Adapters, "profile")
	var keys []key
	for k := range namings {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].kind != keys[j].kind {
			return keys[i].kind < keys[j].kind
		}
		return keys[i].name < keys[j].name
	})
	for _, k := range keys {
		var c *Component
		cp := l.firstFitting(k, namings[k])
		if cp != nil {
			c = l.loadComponent(k.kind, k.name, cp)
		} else {
			c = &Component{Kind: k.kind, Name: k.name, Types: map[string]*Type{}, Links: map[string]*Link{},
				Rules: map[string]*Rule{}, Views: map[string]*View{}}
		}
		l.finishComponent(c, cp, namings[k])
		switch k.kind {
		case PackKind:
			l.m.Packs[k.name] = c
		case AdapterKind:
			l.m.Adapters[k.name] = c
		default:
			l.m.Bridges[k.name] = c
		}
	}
}
