package pins

import "slices"

// Plan works out what an update changes. current are the pins that were read, wanted one for
// each component that the configuration takes from the library, at the version and with the
// fingerprint that is installed. With names, only the pins of the components with those
// names may change, and the rest stay as they are. It gives the changes, the number of pins
// left unchanged, the names that nothing has, and the pins as they are after the update.
// bondstone: REQ-CMP-008
func Plan(current, wanted []Pin, names []string) (changes []Change, unchanged int, unknown []string, next []Pin) {
	limited := len(names) > 0
	touched := func(name string) bool { return !limited || slices.Contains(names, name) }
	// bondstone: REQ-CMP-009
	for _, n := range names {
		if !hasName(current, n) && !hasName(wanted, n) {
			unknown = append(unknown, n)
		}
	}
	find := func(list []Pin, p Pin) *Pin {
		for i := range list {
			if list[i].Kind == p.Kind && list[i].Name == p.Name {
				return &list[i]
			}
		}
		return nil
	}
	for _, w := range wanted {
		old := find(current, w)
		if !touched(w.Name) {
			if old != nil {
				next = append(next, *old)
			}
			continue
		}
		fp := w.Fingerprint
		switch {
		case old == nil:
			changes = append(changes, Change{Action: "pinned", Kind: w.Kind, Name: w.Name, Version: w.Version, Fingerprint: &fp})
			next = append(next, w)
		case old.Version != w.Version || old.Fingerprint != w.Fingerprint:
			prev := old.Version
			changes = append(changes, Change{
				Action: "moved", Kind: w.Kind, Name: w.Name, Version: w.Version, Previous: &prev,
				Fingerprint: &fp, ContentOnly: old.Version == w.Version,
			})
			next = append(next, w)
		default:
			next = append(next, *old)
		}
	}
	for _, c := range current {
		if find(wanted, c) != nil {
			continue
		}
		if !touched(c.Name) {
			next = append(next, c)
			continue
		}
		changes = append(changes, Change{Action: "unpinned", Kind: c.Kind, Name: c.Name, Version: c.Version})
	}
	Sort(next)
	sortChanges(changes)
	unchanged = len(next)
	for _, c := range changes {
		if c.Action != "unpinned" {
			unchanged--
		}
	}
	return changes, unchanged, unknown, next
}

func sortChanges(changes []Change) {
	for i := 1; i < len(changes); i++ {
		for j := i; j > 0 && Less(changes[j].Kind, changes[j].Name, changes[j-1].Kind, changes[j-1].Name); j-- {
			changes[j], changes[j-1] = changes[j-1], changes[j]
		}
	}
}

func hasName(list []Pin, name string) bool {
	for _, p := range list {
		if p.Name == name {
			return true
		}
	}
	return false
}
