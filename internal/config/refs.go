package config

import (
	"errors"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// refs reads a list of references to components, each name@range. It reports an entry
// without a range, a range that cannot be read, a name that is not well-formed or reserved,
// and an entry that names a component that the list named already, at the second one. It
// gives the entries that can be used.
// bondstone: REQ-CFG-008
func (l *loader) refs(n *yamlx.Node, subject, kind string) []semver.Ref {
	items, ok := l.r.List(n, subject, "references name@range")
	if !ok {
		return nil
	}
	var out []semver.Ref
	seen := map[string]bool{}
	for _, it := range items {
		s, ok := l.r.Text(it, subject)
		if !ok {
			continue
		}
		ref, err := semver.ParseRef(s, it.Place)
		switch {
		case errors.Is(err, semver.ErrNoRange):
			l.sink.Invalid(it.Place, diag.ProblemReference,
				"%s holds %q, which has no range; expected %s@<range>", subject, s, s)
			continue
		case err != nil:
			l.sink.Invalid(it.Place, diag.ProblemReference,
				"the range %q of %q cannot be read: %v; expected a range such as ^1.0", ref.Range.Text, s, err)
			continue
		}
		if !l.componentName(ref.Name, it, kind) {
			continue
		}
		if seen[ref.Name] {
			l.sink.Invalid(it.Place, diag.ProblemDuplicate,
				"%q names the %s %s again; expected each %s once in %s", s, kind, ref.Name, kind, subject)
			continue
		}
		seen[ref.Name] = true
		out = append(out, ref)
	}
	return out
}
