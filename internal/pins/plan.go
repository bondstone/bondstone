package pins

import (
	"cmp"
	"slices"
	"strings"
)

// Unknown gives the names that neither a component to be pinned nor a pin has.
// bondstone: REQ-CMP-009
func Unknown(current, wanted []Pin, names []string) []string {
	var out []string
	for _, n := range names {
		if !hasName(current, n) && !hasName(wanted, n) {
			out = append(out, n)
		}
	}
	return out
}

// Plan works out what an update changes. current are the pins that were read, wanted one for
// each component that the configuration takes from outside the repository, at the version, from
// the place and with the fingerprint found there. Only the pins that touched says may change do,
// and the rest stay as they are. It gives the changes, the number of pins left unchanged, and
// the pins as they are after the update.
// bondstone: REQ-CMP-008
func Plan(current, wanted []Pin, touched func(kind, name string) bool) (changes []Change, unchanged int, next []Pin) {
	find := func(list []Pin, p Pin) *Pin {
		for i := range list {
			if list[i].Kind == p.Kind && list[i].Name == p.Name {
				return &list[i]
			}
		}
		return nil
	}
	change := func(action string, p Pin) Change {
		return Change{Action: action, Kind: p.Kind, Name: p.Name, Version: p.Version, Source: p.Source, URL: p.URL, Ref: p.Ref, Path: p.Path}
	}
	for _, w := range wanted {
		old := find(current, w)
		if !touched(w.Kind, w.Name) {
			if old != nil {
				next = append(next, *old)
			}
			continue
		}
		fp := w.Fingerprint
		switch {
		case old == nil:
			c := change("pinned", w)
			c.Fingerprint = &fp
			changes, next = append(changes, c), append(next, w)
		case old.Version != w.Version || old.Fingerprint != w.Fingerprint || old.From() != w.From():
			c := change("moved", w)
			prev := old.Version
			c.Previous, c.Fingerprint = &prev, &fp
			c.ContentOnly = old.Version == w.Version && old.Fingerprint != w.Fingerprint
			if from := old.From(); from != w.From() {
				c.MovedFrom = &from
			}
			changes, next = append(changes, c), append(next, w)
		default:
			next = append(next, *old)
		}
	}
	for _, c := range current {
		if find(wanted, c) != nil {
			continue
		}
		if !touched(c.Kind, c.Name) {
			next = append(next, c)
			continue
		}
		changes = append(changes, change("unpinned", c))
	}
	Sort(next)
	sortChanges(changes)
	unchanged = len(next)
	for _, c := range changes {
		if c.Action != "unpinned" {
			unchanged--
		}
	}
	return changes, unchanged, next
}

// PlanSources works out what an update changes in the pins of sources. current are those that
// were read, wanted one for each source that is listed, at the commit that was read. Only the
// sources that moving says may move do. The pin of a source that nothing lists is removed,
// unless a pin of a component in next is still taken from it.
// bondstone: REQ-CMP-008
func PlanSources(current, wanted []SourcePin, next []Pin, moving func(id string) bool) (changes []SourceChange, unchanged int, sources []SourcePin) {
	find := func(list []SourcePin, id string) *SourcePin {
		for i := range list {
			if list[i].ID() == id {
				return &list[i]
			}
		}
		return nil
	}
	change := func(action string, p SourcePin) SourceChange {
		return SourceChange{Action: action, URL: p.URL, Ref: p.Ref, Path: p.Path}
	}
	for _, w := range wanted {
		old := find(current, w.ID())
		if !moving(w.ID()) {
			if old != nil {
				sources = append(sources, *old)
			}
			continue
		}
		switch {
		case old == nil:
			c := change("pinned", w)
			c.Commit = w.Commit
			changes, sources = append(changes, c), append(sources, w)
		case old.Commit != w.Commit:
			c := change("moved", w)
			c.Commit, c.Previous = w.Commit, old.Commit
			changes, sources = append(changes, c), append(sources, w)
		default:
			sources = append(sources, *old)
		}
	}
	for _, c := range current {
		if find(wanted, c.ID()) != nil {
			continue
		}
		taken := slices.ContainsFunc(next, func(p Pin) bool { return p.Source == Git && p.From() == c.Name() })
		if !moving(c.ID()) || taken {
			sources = append(sources, c)
			continue
		}
		u := change("unpinned", c)
		u.Was = c.Commit
		changes = append(changes, u)
	}
	SortSources(sources)
	slices.SortStableFunc(changes, func(a, b SourceChange) int {
		return cmp.Or(strings.Compare(a.URL, b.URL), strings.Compare(a.Ref, b.Ref), strings.Compare(a.Path, b.Path))
	})
	unchanged = len(sources)
	for _, c := range changes {
		if c.Action != "unpinned" {
			unchanged--
		}
	}
	return changes, unchanged, sources
}

func sortChanges(changes []Change) {
	slices.SortStableFunc(changes, func(a, b Change) int {
		switch {
		case Less(a.Kind, a.Name, b.Kind, b.Name):
			return -1
		case Less(b.Kind, b.Name, a.Kind, a.Name):
			return 1
		}
		return 0
	})
}

func hasName(list []Pin, name string) bool {
	return slices.ContainsFunc(list, func(p Pin) bool { return p.Name == name })
}
