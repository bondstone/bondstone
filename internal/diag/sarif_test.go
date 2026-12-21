package diag

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/text"
)

// The fingerprint is the SHA-256 of the rule, what the violation lies on and its detail; the
// literals are those of printf '<rule>\0<target>\0<detail>' | sha256sum.
func TestFingerprint(t *testing.T) {
	node, detail := "ADR-001", "Consequences"
	for want, d := range map[string]Diagnostic{
		"cd65148df8190829f7d6601d9f69974b14b219cc6ef55c1956cc6b19234b1284": {Rule: "section.missing", Node: &node, Detail: &detail, Place: text.FileOnly("docs/a.md")},
		"e63f511857985f51acfd56f8c89a7783fbe68fee74c1fdcb1751e62198f9a43c": {Rule: "starter-cli/change-recorded", Files: []string{"src/a.py"}},
	} {
		if got := Fingerprint(d); got != want {
			t.Errorf("%s: %s, want %s", d.Rule, got, want)
		}
	}
	// In a file only, with and without a detail.
	inFile := Diagnostic{Rule: "code.unknown-node", Place: text.Place{File: "src/a.go", Line: 3, Column: 1}}
	with := inFile
	with.Detail = &detail
	if a, b := Fingerprint(inFile), Fingerprint(with); a == b || a != Fingerprint(Diagnostic{Rule: inFile.Rule, Place: text.FileOnly("src/a.go")}) {
		t.Errorf("in a file: %s and %s", a, b)
	}
}

func TestURIPath(t *testing.T) {
	for path, want := range map[string]string{
		"src/my café.go":      "src/my%20caf%C3%A9.go",
		"a:b/c@d!.go":         "a:b/c@d!.go",
		"100%/a#b?c[d].go":    "100%25/a%23b%3Fc%5Bd%5D.go",
		"docs/adr/ADR-001.md": "docs/adr/ADR-001.md",
	} {
		if got := uriPath(path); got != want {
			t.Errorf("%s: %s, want %s", path, got, want)
		}
	}
}

// The results of a log: levels, places of diagnostics in no file, messages as the text line
// writes them, and the suppressions.
func TestWriteSARIFResults(t *testing.T) {
	diags := []Diagnostic{
		{Rule: "a", Severity: Error, Message: "m", Hint: "H.", Files: []string{"src/b.py"}},
		{Rule: "a", Severity: Warn, Message: "m", Hint: "H."},
		{Rule: "a", Severity: Info, Message: "m", Hint: "H.", Place: text.Place{File: "x.md", Line: 2, Column: 3},
			Suppressed: "exempted", Exemptions: []Exemption{{Commit: "abc", Trailer: "K: one"}, {Trailer: "K: two"}}},
		{Rule: "a", Severity: Info, Message: "m", Hint: "H.", Place: text.FileOnly("y.md"), Suppressed: "known", Known: 7},
	}
	report := &Report{Command: "check", Outcome: Violations, Diagnostics: diags,
		SARIF: &SARIFPart{Rules: map[string]SARIFRule{"a": {Description: "D.", Severity: Error}}}}
	var out strings.Builder
	if err := WriteSARIF(&out, report); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.String(), "}\n") || !strings.HasPrefix(out.String(), "{\n  \"version\": \"2.1.0\",\n  \"$schema\"") {
		t.Errorf("the log starts or ends wrong:\n%s", out.String())
	}
	var log struct {
		Runs []struct {
			Results []struct {
				Level     string
				Message   struct{ Text string }
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct{ URI, URIBaseID string }
						Region           *struct{ StartLine, StartColumn int }
					}
				}
				Suppressions []struct{ Kind, Status, Justification string }
			}
		}
	}
	if err := json.Unmarshal([]byte(out.String()), &log); err != nil {
		t.Fatal(err)
	}
	results := log.Runs[0].Results
	for i, want := range []struct {
		level, uri string
		region     bool
		why        []string
	}{
		{"error", "src/b.py", false, nil},
		{"warning", ".bondstone/profile.yaml", false, nil},
		{"note", "x.md", true, []string{"K: one (commit abc)", "K: two (next commit)"}},
		{"note", "y.md", false, []string{"Known violation recorded in .bondstone/known.yaml:7"}},
	} {
		r := results[i]
		place := r.Locations[0].PhysicalLocation
		if r.Level != want.level || place.ArtifactLocation.URI != want.uri || (place.Region != nil) != want.region || len(r.Suppressions) != len(want.why) {
			t.Errorf("result %d: %+v", i, r)
			continue
		}
		for j, why := range want.why {
			if s := r.Suppressions[j]; s.Justification != why || s.Kind != "external" || s.Status != "accepted" {
				t.Errorf("result %d: %+v", i, s)
			}
		}
		if line := Line(diags[i]); !strings.HasSuffix(line, "a: "+r.Message.Text+"\n") {
			t.Errorf("result %d: the message %q is not that of the line %q", i, r.Message.Text, line)
		}
	}
}
