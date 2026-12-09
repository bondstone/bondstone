package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/gate"
	"github.com/bondstone/bondstone/internal/pins"
)

const updateName = "update"

// runUpdate runs bondstone update: it pins every component that the configuration takes from
// the installed library, moves the pins that no longer fit and removes those that nothing
// uses, or, with --restore, only verifies them.
// bondstone: CMD-update
func runUpdate(e *env) *diag.Report {
	m, diags, envErr := config.Load(e.repo, e.lib, nil)
	if envErr == nil && e.opts.restore {
		// bondstone: REQ-CMP-010
		var pinDiags []diag.Diagnostic
		pinDiags, envErr = m.VerifyPins()
		diags = append(diags, pinDiags...)
	}
	if envErr != nil {
		report := diag.NewEnvReport(updateName, envErr)
		report.Update = &diag.UpdatePart{}
		return report
	}
	// What is wrong with the configuration, apart from what update resolves itself, stops it.
	// bondstone: REQ-CMP-011
	diags = gate.Apply(m, diags, gate.Run{Date: e.opts.date, Files: e.repo.Present})
	if slices.ContainsFunc(diags, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		report := diag.NewReport(updateName, diags, nil, false)
		report.Update = &diag.UpdatePart{}
		return report
	}
	report := diag.NewReport(updateName, nil, nil, false)
	if e.opts.restore {
		n := len(m.FromLibrary())
		report.Update = &diag.UpdatePart{Pins: diag.PinCounts{Unchanged: n}, Restored: &n}
		return report
	}
	var wanted []pins.Pin
	for _, c := range m.FromLibrary() {
		wanted = append(wanted, pins.Pin{Kind: string(c.Kind), Name: c.Name, Version: c.Version, Source: pins.Source, Fingerprint: c.Fingerprint})
	}
	changes, unchanged, unknown, next := pins.Plan(m.Pins, wanted, e.opts.names)
	if len(unknown) > 0 {
		var quoted []string
		for _, n := range unknown {
			quoted = append(quoted, fmt.Sprintf("%q", n))
		}
		report = diag.NewReport(updateName, nil, nil, false)
		report.Outcome = diag.Violations
		report.Update = &diag.UpdatePart{Refused: &diag.EnvError{
			Message: "no component from the installed library and no pin is named " + strings.Join(quoted, ", "),
			Hint:    "Run bondstone packs to list the components of the installed library and the pins, and name one of them.",
		}}
		return report
	}
	part := &diag.UpdatePart{Changes: changes, Pins: diag.PinCounts{Unchanged: unchanged}}
	for _, c := range changes {
		switch c.Action {
		case "pinned":
			part.Pins.Pinned++
		case "moved":
			part.Pins.Moved++
		default:
			part.Pins.Unpinned++
		}
	}
	report.Update = part
	if len(changes) > 0 {
		if envErr := writePins(e, next); envErr != nil {
			failed := diag.NewEnvReport(updateName, envErr)
			failed.Update = &diag.UpdatePart{}
			return failed
		}
	}
	return report
}

// writePins writes .bondstone/pins.yaml, in the line endings of the file it replaces, or
// deletes the file when no pin is left.
// bondstone: REQ-CMP-008
func writePins(e *env, next []pins.Pin) *diag.EnvError {
	path := filepath.Join(e.repo.Root, filepath.FromSlash(config.PinsPath))
	old, _ := os.ReadFile(path)
	data := pins.Encode(next, old)
	var err error
	if data == nil {
		err = os.Remove(path)
	} else {
		err = os.WriteFile(path, data, 0o644)
	}
	if err != nil {
		return &diag.EnvError{
			Message: fmt.Sprintf("%s cannot be written: %v", config.PinsPath, err),
			Hint:    "Make .bondstone/pins.yaml writable, or its folder, and run bondstone update again.",
		}
	}
	return nil
}
