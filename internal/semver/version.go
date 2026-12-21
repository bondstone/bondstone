// Package semver reads versions, ranges of versions and references to components.
package semver

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a semantic version, written exactly MAJOR.MINOR.PATCH.
type Version struct {
	Major, Minor, Patch int
}

// ParseVersion reads a version written exactly MAJOR.MINOR.PATCH: digits without leading
// zeros, no pre-release and no build metadata.
func ParseVersion(s string) (Version, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("%q is not a semantic version", s)
	}
	var n [3]int
	for i, p := range parts {
		v, ok := number(p)
		if !ok {
			return Version{}, fmt.Errorf("%q is not a semantic version", s)
		}
		n[i] = v
	}
	return Version{n[0], n[1], n[2]}, nil
}

// MustParseVersion reads a version that is known to be valid: the engine's own. That one may
// have a pre-release part, as that of a release candidate does, and is read as the version
// without it, which is what the ranges of profiles and components are asked about.
func MustParseVersion(s string) Version {
	core, _, _ := strings.Cut(s, "-")
	v, err := ParseVersion(core)
	if err != nil {
		panic(err)
	}
	return v
}

func (v Version) String() string { return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch) }

// Compare gives -1, 0 or 1 as v is below, equal to or above w.
func (v Version) Compare(w Version) int {
	for _, d := range [3]int{v.Major - w.Major, v.Minor - w.Minor, v.Patch - w.Patch} {
		if d < 0 {
			return -1
		}
		if d > 0 {
			return 1
		}
	}
	return 0
}

// number reads digits without a leading zero.
func number(s string) (int, bool) {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	v, err := strconv.Atoi(s)
	return v, err == nil
}
