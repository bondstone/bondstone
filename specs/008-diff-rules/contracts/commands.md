# Contract: what the commands say about diff rules

The references `docs/cli/CMD-check.md`, `CMD-explain.md` and `CMD-pack-test.md` already say this build's output; this file lists where the code must follow them and fixes what they leave open. Where a text here differs from an example of a reference, the build updates the example, so that the reference matches the code.

## `check --base[=<rev>]` (CMD-check)

No option changes. With a base, after every other check, the diff rules run on the change (REQ-RUL-024); without one, none runs. Exit statuses are as the reference gives them: an error of a diff rule gives 1.

### Text

A violation on the change is written with the place `change`, before every line that has a file:

```text
change: warn starter-cli/change-recorded: src/habits.py set the rule off, and no node that matches {role: change} changed, where at least 1 must Hint: …
docs/capabilities/CAP-habits.md: error starter/living-specs-updated: CAP-habits is traced from code that changed in src/habits.py, and did not change Hint: …
Compared with main at <commit>.
Checked 4 documents and 2 items.
1 error, 1 warning
```

### JSON

Every diagnostic gains `files`, after `detail`:

```json
{
  "rule": "starter-cli/change-recorded",
  "severity": "warn",
  "file": null,
  "line": null,
  "column": null,
  "message": "src/habits.py set the rule off, and no node that matches {role: change} changed, where at least 1 must",
  "hint": "…",
  "fix": null,
  "node": null,
  "detail": null,
  "files": ["src/habits.py"]
}
```

`files` is `null` for every diagnostic that is not a diff rule's. `file` is `null` only on the change. `version` stays 1, since a field is only added.

## `explain <rule>` (CMD-explain, REQ-RUL-020)

For a diff rule, in this order:

```text
<rule>: a diff rule of <the preset|the pack|the bridge> <name>|the profile
<description>
Set off by: <on as written>
Requires: <require as written>
Exempted by the trailer: <key>            # or: Exempted by no trailer
Severity: <severity>, <by default|set by …>  # as for every rule, with its lock
Hint: <hint as written>                   # when it has one
Fix: <fix as written>[ (not offered: …)]  # when it has one
```

JSON: `on` and `require` as written, and `exempt`, the key or `null`, on every rule; a node or existence rule has `"exempt": null`. Node and existence rules keep their text lines as now.

`explain <type>` lists diff rules among its rules as REQ-RUL-021 judges them; the text and the JSON shape are unchanged.

## `pack test` (CMD-pack-test, REQ-FXT-005, 007)

A fixture with `base/` runs with its diff rules. One whose `message` carries, in its last paragraph, a trailer that a diff rule of its head configuration not at `ignore` names under `exempt` is skipped:

```text
skip  preset starter  exempted: it needs exemptions, which this engine does not run yet
```

and in JSON `"result": "skip"` with that `reason`. `unexpected` entries carry `files` as `diagnostics` do. Exit statuses are unchanged.
