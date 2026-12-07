package semver

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/text"
)

// Ref is one reference to a component, written name@range.
type Ref struct {
	Name  string
	Range Range
	Place text.Place
}

// ErrNoRange is returned by ParseRef for an entry without @.
var ErrNoRange = fmt.Errorf("no range")

// ParseRef reads name@range. An entry without @ gives ErrNoRange; a range that cannot be read
// gives the range's error.
// bondstone: REQ-CFG-008
func ParseRef(s string, p text.Place) (Ref, error) {
	at := strings.IndexByte(s, '@')
	if at < 0 {
		return Ref{Name: s, Place: p}, ErrNoRange
	}
	ref := Ref{Name: s[:at], Place: p}
	r, err := ParseRange(s[at+1:])
	ref.Range = r
	return ref, err
}
