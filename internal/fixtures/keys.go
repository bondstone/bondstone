package fixtures

import "slices"

// Keys gives the keys that a fixture.yaml and an entry of its expect may have, for the test that
// compares the format reference with the engine.
func Keys() map[string][]string {
	return map[string][]string{"fixture": slices.Clone(fixtureKeys), "expect": slices.Clone(entryKeys)}
}
