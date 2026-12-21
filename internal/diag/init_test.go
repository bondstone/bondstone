package diag

import (
	"bytes"
	"testing"

	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/semver"
)

// The JSON of init: its keys in the order of the reference, null for what a refused init does
// not have, and lists that are never null.
func TestInitJSON(t *testing.T) {
	refused := NewReport("init", []Diagnostic{{Rule: ConfigInvalid, Severity: Error, Message: "wrong", Hint: "Fix it."}}, nil, false)
	refused.Outcome = Violations
	refused.Init = &InitPart{DryRun: true, Refused: &EnvError{Message: "the profile it would write is wrong", Hint: "Fix the options."}}

	failed := NewEnvReport("init", &EnvError{Message: "the file x cannot be written", Hint: "Make it writable."})
	failed.Init = &InitPart{}

	fingerprint := "sha256:00"
	done := NewReport("init", nil, nil, false)
	done.Init = &InitPart{
		Target:  &InitTarget{Branch: "main", From: "current"},
		Profile: &InitProfile{File: ".bondstone/profile.yaml", Text: "engine: ^1.0\n"},
		Changes: []EditChange{{Action: "created", File: ".bondstone/profile.yaml"},
			{Action: "written", File: "docs/adr/README.md", View: "adr/decision-log"}},
		Update: &UpdatePart{Pins: PinCounts{Pinned: 1}, Changes: []pins.Change{{Action: "pinned",
			Kind: "pack", Name: "adr", Version: semver.MustParseVersion("1.0.0"), Source: "library", Fingerprint: &fingerprint}}},
		Gen:   &GenPart{Views: &ViewCounts{Written: 1}},
		Check: &CheckCounts{Errors: 3, Warnings: 1},
	}

	empty := `,
  "components": [],
  "profile": null,
  "changes": [],
  "pin-changes": [],
  "pins": {
    "pinned": 0,
    "moved": 0,
    "unpinned": 0,
    "unchanged": 0
  },
  "views": null,
  "check": null`
	for _, c := range []struct {
		name   string
		report *Report
		want   string
	}{
		{"refused", refused, `{
  "version": 1,
  "command": "init",
  "outcome": "violations",
  "dry-run": true,
  "diagnostics": [
    {
      "rule": "config.invalid",
      "severity": "error",
      "file": null,
      "line": null,
      "column": null,
      "message": "wrong",
      "hint": "Fix it.",
      "fix": null,
      "node": null,
      "detail": null,
      "files": null,
      "suppressed": null,
      "known": null,
      "exemptions": null
    }
  ],
  "summary": {
    "errors": 1,
    "warnings": 0,
    "infos": 0
  },
  "target": null` + empty + `,
  "refused": {
    "message": "the profile it would write is wrong",
    "hint": "Fix the options."
  }
}
`},
		{"could not run", failed, `{
  "version": 1,
  "command": "init",
  "outcome": "environment",
  "dry-run": false,
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "target": null` + empty + `,
  "error": {
    "message": "the file x cannot be written",
    "hint": "Make it writable."
  }
}
`},
		{"set up", done, `{
  "version": 1,
  "command": "init",
  "outcome": "ok",
  "dry-run": false,
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "target": {
    "branch": "main",
    "from": "current"
  },
  "components": [],
  "profile": {
    "file": ".bondstone/profile.yaml",
    "text": "engine: ^1.0\n"
  },
  "changes": [
    {
      "action": "created",
      "file": ".bondstone/profile.yaml",
      "nodes": [],
      "view": null
    },
    {
      "action": "written",
      "file": "docs/adr/README.md",
      "nodes": [],
      "view": "adr/decision-log"
    }
  ],
  "pin-changes": [
    {
      "action": "pinned",
      "kind": "pack",
      "name": "adr",
      "version": "1.0.0",
      "previous": null,
      "fingerprint": "sha256:00",
      "source": "library",
      "git": null,
      "ref": null,
      "path": null,
      "moved-from": null
    }
  ],
  "pins": {
    "pinned": 1,
    "moved": 0,
    "unpinned": 0,
    "unchanged": 0
  },
  "views": {
    "written": 1,
    "deleted": 0,
    "unchanged": 0,
    "unwritten": 0
  },
  "check": {
    "errors": 3,
    "warnings": 1
  }
}
`},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errs bytes.Buffer
			if err := WriteInit(&out, &errs, "json", c.report); err != nil {
				t.Fatal(err)
			}
			if out.String() != c.want || errs.Len() != 0 {
				t.Errorf("got\n%s\nand on standard error %q; want\n%s", out.String(), errs.String(), c.want)
			}
		})
	}
}
