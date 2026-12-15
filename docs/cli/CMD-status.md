---
id: CMD-status
type: command
title: status
status: experimental
summary: Moves a document or an item one step along its lifecycle.
implements: [CAP-editing, CAP-views, CAP-output]
---

## Synopsis

```text
bondstone status <id> <status> [--date YYYY-MM-DD] [--format text|json] [-C <dir>]
```

Gives the document or the item with the id the status given, when its lifecycle allows that step from its current status. It replaces only the value of `status`, in the document's frontmatter or in the item's field block, and inserts the line where there is none, so every other byte of the file stays as it was, comments, line endings and byte-order mark included. One run takes one step.

First checks the configuration as `bondstone profile check` does, and stops there, changing no file, when it is wrong. Then checks the repository as it would be after the step, as `bondstone check` does without a base, and refuses, changing nothing, when that adds an error, such as an active capability without requirements, an active requirement in a draft capability, or an accepted decision with a placeholder left; errors that were there before do not stop it. Otherwise it writes the file and each view that was current and that the step made stale, as `bondstone gen` does. It changes no other file. Whether the step suits the change as a whole, such as a status that a new node may not start in, is left to `bondstone check --base`.

Run it to activate what is built, to accept or retire a decision, to move a command on or to close a bug, and when `check` offers it as a fix.

## Options

- `<id>`: the id of a document or an item. A node of a type without a lifecycle, a status derived from files and a file of another tool, such as a Spec Kit feature, are refused.
- `<status>`: one of the statuses of the node's lifecycle, which the steps of the lifecycle allow from its current status. A node that has no status yet takes one that a new node may start with. A document, or the document of an item, that is immutable in its status and whose type does not let its status change there is refused.
- `--date YYYY-MM-DD`: the date of the run, which decides whether a waiver has expired. Without it, today's date in UTC. The same option as for `check`.
- `--format text|json`: how the result is written, `text` by default; `json` as *Machine output* describes.
- `-C <dir>`: run as if bondstone had started in `<dir>`.

## Exit codes

- `0`: the status changed, or the node was in that status already and nothing changed.
- `1`: refused, and no file changed: the id names no node, or a node whose status cannot be written; the status is unknown or not a step from the current one; the node is immutable in its status; or the step would add an error to the check, which is listed.
- `2`: the configuration is wrong, as `profile check` reports it. No file changed.
- `3`: the command could not run: the command line cannot be parsed or lacks `<id>` or `<status>`, `--date` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, a pinned component is not installed or fetched as it is pinned, or a file cannot be written; files written before stay so.

## Examples

Accept a decision; the decision log shows its status:

```text
$ bondstone status ADR-003 accepted
edited docs/adr/ADR-003-use-sqlite-for-storage.md (ADR-003)
wrote docs/adr/README.md (view adr/decision-log)
ADR-003: proposed -> accepted
docs/adr/ADR-003-use-sqlite-for-storage.md: warn adr/alternatives: ADR-003 has no section Alternatives Hint: Add a section "## Alternatives" to ADR-003 ...
0 errors, 1 warning
```

Activate a requirement that is built, as `check` offers for `change-capability/built-activated`:

```text
$ bondstone status REQ-REM-003 active
edited docs/capabilities/CAP-reminders.md (REQ-REM-003)
wrote docs/capabilities/backlog.md (view capability/backlog)
wrote docs/capabilities/requirements.md (view capability/requirements)
REQ-REM-003: planned -> active
0 errors, 0 warnings
```

A step that the lifecycle does not allow:

```text
$ bondstone status CMD-snooze stable
0 errors, 0 warnings
bondstone status: CMD-snooze is planned, and its lifecycle allows only experimental from there
Hint: Move it with bondstone status CMD-snooze experimental first; stable comes after experimental.
```

A step that would add an error:

```text
$ bondstone status REQ-EXP-001 active
docs/capabilities/CAP-export.md:21:1: error capability/active-in-active: REQ-EXP-001 is active and lies in CAP-export, which does not match {status: active} Hint: ... If the code of CAP-export is built, activate it with bondstone status CAP-export active. ...
1 error, 0 warnings
bondstone status: the step would add 1 error; nothing was changed
Hint: Fix what is listed first, then run the command again.
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"status"`. |
| `outcome` | `"ok"`, `"violations"` (refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration while it is wrong; else the diagnostics that the step adds, or would add when it refused, as `check` gives them. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `changes` | One entry per file edited or written, in the order of the text output, each with `action` (`"edited"` or `"written"`), `file`, `nodes` (`[<id>]` for the node's file, `[]` for a view) and `view` (the qualified name of a view, else `null`). Empty when nothing changed. |
| `dry-run` | Always `false`. |
| `status` | `node`, `file` (that of the node's document), `from` (the status before, or `null` when none was written and none is the default) and `to`. `null` when it refused or the configuration is wrong. |
| `refused` | When it refused: `message` and `hint`. Else `null`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "status",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "changes": [
    {
      "action": "edited",
      "file": "docs/capabilities/CAP-reminders.md",
      "nodes": ["REQ-REM-003"],
      "view": null
    },
    {
      "action": "written",
      "file": "docs/capabilities/backlog.md",
      "nodes": [],
      "view": "capability/backlog"
    }
  ],
  "dry-run": false,
  "status": {
    "node": "REQ-REM-003",
    "file": "docs/capabilities/CAP-reminders.md",
    "from": "planned",
    "to": "active"
  },
  "refused": null
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
