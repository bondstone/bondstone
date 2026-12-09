// Package pins plans and writes .bondstone/pins.yaml, which pins each component that the
// repository takes from the installed library.
package pins

import (
	"sort"

	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/text"
)

// Source is the only place a pin can come from.
const Source = "library"

// Pin is one entry of .bondstone/pins.yaml.
type Pin struct {
	Kind        string // pack, bridge, adapter or preset
	Name        string
	Version     semver.Version
	Source      string
	Fingerprint string
	Place       text.Place
}

// Change is one line of what an update did.
type Change struct {
	Action      string // pinned, moved or unpinned
	Kind        string
	Name        string
	Version     semver.Version
	Previous    *semver.Version
	Fingerprint *string
	ContentOnly bool // a move that changed only the content
}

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
