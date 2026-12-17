package dist

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// SumsName is the name of the file that lists the checksums of the archives.
const SumsName = "SHA256SUMS"

// sums gives the text of SHA256SUMS for the archives of one build: a line per archive, its
// SHA-256, two spaces and its name, sorted by name.
// bondstone: REQ-SET-004
func sums(archives map[string][]byte) []byte {
	var b strings.Builder
	for _, name := range namesOf(archives) {
		fmt.Fprintf(&b, "%x  %s\n", sha256.Sum256(archives[name]), name)
	}
	return []byte(b.String())
}

func namesOf(archives map[string][]byte) []string {
	names := make([]string, 0, len(archives))
	for name := range archives {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
