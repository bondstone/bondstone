package semver

import "testing"

// The engine's own version may have a pre-release part, as a commit that a tag such as
// v1.1.0-rc.1 publishes: ranges accept it as the version without that part.
func TestMustParseVersionOfAPreRelease(t *testing.T) {
	for s, want := range map[string]Version{
		"1.0.0":        {1, 0, 0},
		"1.1.0-rc.1":   {1, 1, 0},
		"2.3.4-beta-2": {2, 3, 4},
	} {
		if got := MustParseVersion(s); got != want {
			t.Errorf("%s: got %s, want %s", s, got, want)
		}
	}
	if _, err := ParseVersion("1.1.0-rc.1"); err == nil {
		t.Error("the version of a component takes no pre-release part, and 1.1.0-rc.1 was read")
	}
}
