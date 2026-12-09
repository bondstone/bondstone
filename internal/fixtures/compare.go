package fixtures

import (
	"github.com/bondstone/bondstone/internal/diag"
)

// Compare pairs the entries that a fixture expects with the diagnostics that its check reports,
// one to one and in any order, and gives the entries that no diagnostic paired with and the
// diagnostics that no entry paired with. An entry with a detail pairs first, so that one without
// cannot take the diagnostic it needs. No diagnostic is suppressed in this build, so an entry
// with suppressed never pairs.
// bondstone: REQ-FXT-004
func Compare(expect []Entry, diags []diag.Diagnostic) (missing []Entry, unexpected []diag.Diagnostic) {
	diag.Sort(diags)
	used := make([]bool, len(diags))
	paired := make([]bool, len(expect))
	for _, withDetail := range []bool{true, false} {
		for i, e := range expect {
			if (e.Detail != nil) != withDetail || e.Suppressed {
				continue
			}
			for j, d := range diags {
				if !used[j] && pairs(e, d) {
					used[j], paired[i] = true, true
					break
				}
			}
		}
	}
	for i, e := range expect {
		if !paired[i] {
			missing = append(missing, e)
		}
	}
	for j, d := range diags {
		if !used[j] {
			unexpected = append(unexpected, d)
		}
	}
	return missing, unexpected
}

// pairs tells whether a diagnostic is what an entry expects: its rule, its node or file, its
// severity, and its detail when the entry gives one. An entry without node and file pairs with
// a diagnostic on neither.
func pairs(e Entry, d diag.Diagnostic) bool {
	if e.Rule != d.Rule || e.Severity != string(d.Severity) {
		return false
	}
	switch {
	case e.Node != nil:
		if d.Node == nil || *d.Node != *e.Node {
			return false
		}
	case e.File != nil:
		if d.Place.File != *e.File {
			return false
		}
	case d.Node != nil || d.Place.File != "":
		return false
	}
	return e.Detail == nil || (d.Detail != nil && *d.Detail == *e.Detail)
}
