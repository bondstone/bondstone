package dist

import (
	"fmt"
	"strings"
)

// Plan is what a tag asks to publish.
type Plan struct {
	Package    string // engine or library
	Version    string
	Prerelease bool
}

// Tag says what a pushed tag publishes, on a commit whose engine has the version engine:
// v<version> the engine, whose version must be that one, and library-v<version> the library.
// bondstone: REQ-SET-007
func Tag(tag, engine string) (Plan, error) {
	p := Plan{Package: "library"}
	version, ok := strings.CutPrefix(tag, "library-v")
	if !ok {
		p.Package = "engine"
		version, ok = strings.CutPrefix(tag, "v")
	}
	if !ok || !semantic.MatchString(version) {
		return Plan{}, fmt.Errorf("%s is neither v<version> nor library-v<version>", tag)
	}
	if p.Package == "engine" && version != engine {
		return Plan{}, fmt.Errorf("the tag %s names %s, which is not the engine's version %s", tag, version, engine)
	}
	p.Version, p.Prerelease = version, strings.Contains(version, "-")
	return p, nil
}
