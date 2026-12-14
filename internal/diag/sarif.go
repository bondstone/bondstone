package diag

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/version"
)

// Fingerprint gives what a code host follows a result by: the SHA-256 of its rule, its node or
// else its file or else the change as a whole, and its detail, so that it holds when lines or
// its document move.
// bondstone: REQ-OUT-007
func Fingerprint(d Diagnostic) string {
	node, detail := "", ""
	if d.Node != nil {
		node = *d.Node
	}
	if d.Detail != nil {
		detail = *d.Detail
	}
	sum := sha256.Sum256([]byte(Identity(d.Rule, node, d.Place.File) + detail))
	return hex.EncodeToString(sum[:])
}

// uriPath writes the path of a file as a URI: each byte that a segment of a path may not hold is
// percent-encoded, / stays between the folders.
// bondstone: REQ-OUT-007
func uriPath(path string) string {
	var b strings.Builder
	for i := 0; i < len(path); i++ {
		c := path[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-._~!$&'()*+,;=:@/", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

// sarifLevels are the levels of SARIF for the severities.
var sarifLevels = map[Severity]string{Error: "error", Warn: "warning", Info: "note"}

// WriteSARIF writes the result of a check as a SARIF 2.1.0 log for code hosts: one run, with the
// rules that have a result, the invocation and a result for each diagnostic, in the order of the
// text output, indented by two spaces, without HTML escaping, ending in LF.
// bondstone: REQ-OUT-007
func WriteSARIF(w io.Writer, r *Report) error {
	rules, index := sarifRules(r)
	results := []Object{}
	for _, d := range r.Diagnostics {
		results = append(results, sarifResult(d, index[d.Rule]))
	}
	run := Object{
		{"tool", Object{{"driver", Object{{"name", "bondstone"}, {"version", version.Engine}, {"rules", rules}}}}},
		{"columnKind", "unicodeCodePoints"},
		{"invocations", []Object{sarifInvocation(r)}},
		{"results", results},
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(Object{
		{"version", "2.1.0"},
		{"$schema", "https://json.schemastore.org/sarif-2.1.0.json"},
		{"runs", []Object{run}},
	})
}

// sarifRules gives an entry for each rule or check that has a result, sorted by name, and the
// place of each name among them.
// bondstone: REQ-OUT-007
func sarifRules(r *Report) ([]Object, map[string]int) {
	var names []string
	if r.SARIF != nil {
		for name := range r.SARIF.Rules {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	rules, index := []Object{}, map[string]int{}
	for i, name := range names {
		rule := r.SARIF.Rules[name]
		index[name] = i
		rules = append(rules, Object{
			{"id", name},
			{"shortDescription", Object{{"text", rule.Description}}},
			{"defaultConfiguration", Object{{"level", sarifLevels[rule.Severity]}}},
		})
	}
	return rules, index
}

// sarifInvocation says how the run ended, and why the command could not run.
// bondstone: REQ-OUT-007
func sarifInvocation(r *Report) Object {
	invocation := Object{
		{"executionSuccessful", r.Outcome != Configuration && r.Outcome != Environment},
		{"exitCode", r.Outcome.ExitStatus()},
	}
	if r.Error != nil {
		invocation = append(invocation, JSONField{"toolExecutionNotifications", []Object{
			{{"level", "error"}, {"message", Object{{"text", r.Error.Message + " Hint: " + r.Error.Hint}}}},
		}})
	}
	return invocation
}

// sarifResult gives the result of a diagnostic. One in no file lies at the first of its files,
// or else at the profile, without a region.
// bondstone: REQ-OUT-007
func sarifResult(d Diagnostic, rule int) Object {
	file := d.Place.File
	switch {
	case file != "":
	case len(d.Files) > 0:
		file = d.Files[0]
	default:
		file = ".bondstone/profile.yaml"
	}
	physical := Object{{"artifactLocation", Object{{"uri", uriPath(file)}, {"uriBaseId", "%SRCROOT%"}}}}
	if d.Place.File != "" && d.Place.HasLine() {
		physical = append(physical, JSONField{"region", Object{{"startLine", d.Place.Line}, {"startColumn", d.Place.Column}}})
	}
	result := Object{
		{"ruleId", d.Rule},
		{"ruleIndex", rule},
		{"level", sarifLevels[d.Severity]},
		{"message", Object{{"text", said(d)}}},
		{"locations", []Object{{{"physicalLocation", physical}}}},
		{"partialFingerprints", Object{{"bondstone/v1", Fingerprint(d)}}},
	}
	if s := suppressions(d); s != nil {
		result = append(result, JSONField{"suppressions", s})
	}
	return result
}

// suppressions says why a known or an exempted violation fails nothing: the entry that records
// it, or each trailer that exempts it.
// bondstone: REQ-OUT-007
func suppressions(d Diagnostic) []Object {
	suppression := func(justification string) Object {
		return Object{{"kind", "external"}, {"status", "accepted"}, {"justification", justification}}
	}
	if d.Known != 0 {
		return []Object{suppression(fmt.Sprintf("Known violation recorded in .bondstone/known.yaml:%d", d.Known))}
	}
	var out []Object
	for _, e := range d.Exemptions {
		from := "next commit"
		if e.Commit != "" {
			from = "commit " + e.Commit
		}
		out = append(out, suppression(fmt.Sprintf("%s (%s)", e.Trailer, from)))
	}
	return out
}
