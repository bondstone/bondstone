package fixtures

import (
	"testing"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

func str(s string) *string { return &s }

func found(rule string, sev diag.Severity, node, file, detail *string) diag.Diagnostic {
	d := diag.Diagnostic{Rule: rule, Severity: sev, Node: node, Detail: detail, Place: text.FileOnly("")}
	if file != nil {
		d.Place = text.FileOnly(*file)
	}
	return d
}

func exempted(d diag.Diagnostic) diag.Diagnostic {
	d.Suppressed = "exempted"
	return d
}

func knownViolation(d diag.Diagnostic) diag.Diagnostic {
	d.Suppressed, d.Known = "known", 3
	return d
}

// Compare: the entries of expect and the diagnostics of a check pair one to one, in any order.
func TestCompare(t *testing.T) {
	for _, c := range []struct {
		name                string
		expect              []Entry
		diags               []diag.Diagnostic
		wantMissing, wantUn int
	}{
		{"one to one", []Entry{{Rule: "r", Node: str("A"), Severity: "error"}},
			[]diag.Diagnostic{found("r", diag.Error, str("A"), nil, nil)}, 0, 0},
		{"in any order", []Entry{{Rule: "r", Node: str("B"), Severity: "warn"}, {Rule: "r", Node: str("A"), Severity: "warn"}},
			[]diag.Diagnostic{found("r", diag.Warn, str("A"), nil, nil), found("r", diag.Warn, str("B"), nil, nil)}, 0, 0},
		{"an entry that nothing paired with", []Entry{{Rule: "r", Node: str("A"), Severity: "error"}, {Rule: "r", Node: str("A"), Severity: "error"}},
			[]diag.Diagnostic{found("r", diag.Error, str("A"), nil, nil)}, 1, 0},
		{"a diagnostic that no entry paired with", nil,
			[]diag.Diagnostic{found("r", diag.Error, str("A"), nil, nil)}, 0, 1},
		{"a severity that differs", []Entry{{Rule: "r", Node: str("A"), Severity: "error"}},
			[]diag.Diagnostic{found("r", diag.Warn, str("A"), nil, nil)}, 1, 1},
		{"a detail that differs", []Entry{{Rule: "r", Node: str("A"), Severity: "error", Detail: str("date")}},
			[]diag.Diagnostic{found("r", diag.Error, str("A"), nil, str("owner"))}, 1, 1},
		{"no detail in the entry pairs with any", []Entry{{Rule: "r", Node: str("A"), Severity: "error"}},
			[]diag.Diagnostic{found("r", diag.Error, str("A"), nil, str("owner"))}, 0, 0},
		{"an entry with a detail pairs first", []Entry{{Rule: "r", Node: str("A"), Severity: "error"}, {Rule: "r", Node: str("A"), Severity: "error", Detail: str("owner")}},
			[]diag.Diagnostic{found("r", diag.Error, str("A"), nil, str("owner")), found("r", diag.Error, str("A"), nil, str("date"))}, 0, 0},
		{"a file", []Entry{{Rule: "r", File: str("a.go"), Severity: "warn"}},
			[]diag.Diagnostic{found("r", diag.Warn, nil, str("a.go"), nil)}, 0, 0},
		{"an entry without node and file pairs with a diagnostic on neither", []Entry{{Rule: "r", Severity: "error"}},
			[]diag.Diagnostic{found("r", diag.Error, nil, nil, nil), found("r", diag.Error, str("A"), nil, nil)}, 0, 1},
		{"an entry without node and file does not pair with a diagnostic on a node", []Entry{{Rule: "r", Severity: "error"}},
			[]diag.Diagnostic{found("r", diag.Error, str("A"), nil, nil)}, 1, 1},
		{"repeated entries", []Entry{{Rule: "r", Node: str("A"), Severity: "error"}, {Rule: "r", Node: str("A"), Severity: "error"}},
			[]diag.Diagnostic{found("r", diag.Error, str("A"), nil, nil), found("r", diag.Error, str("A"), nil, nil)}, 0, 0},
		{"an exempted violation pairs with an entry that expects it exempted", []Entry{{Rule: "r", Node: str("A"), Severity: "info", Suppressed: "exempted"}},
			[]diag.Diagnostic{exempted(found("r", diag.Info, str("A"), nil, nil))}, 0, 0},
		{"an entry that expects an exemption does not pair without one", []Entry{{Rule: "r", Node: str("A"), Severity: "info", Suppressed: "exempted"}},
			[]diag.Diagnostic{found("r", diag.Info, str("A"), nil, nil)}, 1, 1},
		{"an exempted violation does not pair with an entry that expects none", []Entry{{Rule: "r", Node: str("A"), Severity: "info"}},
			[]diag.Diagnostic{exempted(found("r", diag.Info, str("A"), nil, nil))}, 1, 1},
		{"a known violation pairs with an entry that expects it known", []Entry{{Rule: "r", Node: str("A"), Severity: "info", Suppressed: "known"}},
			[]diag.Diagnostic{knownViolation(found("r", diag.Info, str("A"), nil, nil))}, 0, 0},
		{"known pairs with no other", []Entry{{Rule: "r", Node: str("A"), Severity: "info", Suppressed: "known"}, {Rule: "r", Node: str("B"), Severity: "info", Suppressed: "known"}},
			[]diag.Diagnostic{found("r", diag.Info, str("A"), nil, nil), exempted(found("r", diag.Info, str("B"), nil, nil))}, 2, 2},
		{"a known violation pairs with no other entry", []Entry{{Rule: "r", Node: str("A"), Severity: "info"}, {Rule: "r", Node: str("B"), Severity: "info", Suppressed: "exempted"}},
			[]diag.Diagnostic{knownViolation(found("r", diag.Info, str("A"), nil, nil)), knownViolation(found("r", diag.Info, str("B"), nil, nil))}, 2, 2},
	} {
		missing, unexpected := Compare(c.expect, c.diags)
		if len(missing) != c.wantMissing || len(unexpected) != c.wantUn {
			t.Errorf("%s: %d missing and %d unexpected, want %d and %d", c.name, len(missing), len(unexpected), c.wantMissing, c.wantUn)
		}
	}
}
