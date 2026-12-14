package cli

import (
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/gate"
)

const rulesName = "rules"

// runRules runs bondstone rules: it checks the configuration as profile check does, stops
// with its diagnostics when it is wrong, and otherwise lists every rule and built-in check.
// bondstone: CMD-rules
func runRules(e *env) *diag.Report {
	m, diags, envErr := loadVerified(e)
	if envErr != nil {
		return diag.NewEnvReport(rulesName, envErr)
	}
	diags = gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: e.repo.Present})
	report := diag.NewReport(rulesName, diags, nil, false)
	if report.Summary.Errors > 0 {
		return report
	}
	report.Rules = &diag.RulesPart{Lines: ruleLines(m)}
	return report
}

// ruleLines gives a line for every rule in use and every built-in check, sorted by full name.
// bondstone: REQ-RUL-019
func ruleLines(m *config.Model) []diag.RuleLine {
	var lines []diag.RuleLine
	for _, name := range m.RuleNames() {
		rule := m.RuleNamed(name)
		sev, _ := m.Severity(name)
		def := diag.Severity(rule.Severity)
		owner := rule.Owner
		line := diag.RuleLine{Name: name, Kind: rule.Kind, Component: &owner, Description: rule.Description,
			Severity: &sev, Default: &def}
		fillLayer(m, &line)
		fillKnown(m, &line)
		lines = append(lines, line)
	}
	for _, c := range diag.Checks {
		def := c.Default
		line := diag.RuleLine{Name: c.ID, Kind: "built-in", Description: c.Fires}
		if sev, set := m.Severity(c.ID); set {
			line.Severity = &sev
		} else if !c.Varies {
			line.Severity = &def
		}
		if !c.Varies {
			line.Default = &def
		}
		fillLayer(m, &line)
		fillKnown(m, &line)
		lines = append(lines, line)
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].Name < lines[j].Name })
	return lines
}

// fillLayer says which layer set a line's severity, and who locked it.
func fillLayer(m *config.Model, line *diag.RuleLine) {
	line.SetBy = layerOf(m.SetBy(line.Name))
	if by, sev, ok := m.LockedBy(line.Name); ok {
		line.Locked = &diag.Lock{By: by, Severity: sev}
	}
}

// fillKnown says whether the violations of a line's rule or check may be recorded as known.
// bondstone: REQ-RUL-019
func fillKnown(m *config.Model, line *diag.RuleLine) {
	line.Known = m.NeverKnown(line.Name) == ""
}

// layerOf reads the layer that Model.SetBy gives.
func layerOf(setBy string) diag.SetBy {
	switch {
	case setBy == "":
		return diag.SetBy{Layer: "default"}
	case strings.HasPrefix(setBy, "preset "):
		return diag.SetBy{Layer: "preset", Preset: strings.TrimPrefix(setBy, "preset ")}
	}
	return diag.SetBy{Layer: setBy}
}
