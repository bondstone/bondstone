---
id: CMD-supersede
type: command
title: supersede
status: experimental
summary: Replaces a document by a successor and moves the links that say what holds today.
implements: [CAP-editing, CAP-views, CAP-output]
---

## Synopsis

```text
bondstone supersede <id> <title> [--status <status>] [--owner <name>] [--set <key>=<value>]... [--date YYYY-MM-DD] [--format text|json] [-C <dir>]
```

Replaces a document whose type is supersedable, such as an accepted decision that may no longer be edited. It creates the successor as `bondstone new` does, of the same type and with the title given, naming the replaced document under the type's supersedable link, such as `supersedes`; gives the replaced document the superseded status as `bondstone status` does; and replaces the old id by the successor's in every link that names it, except in nodes whose work is finished, in documents that are immutable in their status and in the files of other tools, which keep it as history and are listed.

First checks the configuration as `bondstone profile check` does, and stops there, changing no file, when it is wrong. Then checks the repository as it would be after the replacement, as `bondstone check` does without a base, and refuses, changing nothing, when that adds an error other than a placeholder of the successor. Otherwise it writes the successor, the replaced document, each document whose links moved, changing only the ids and the status, and each view that was current and that the replacement made stale. It keeps the line endings, the byte-order mark and every other byte of the files it edits.

Run it when a decided document must change. A successor that is later rejected, or ends in another final status than superseded, is reported by `check`, so revert an unwanted replacement before it merges.

## Options

- `<id>`: the document to replace. An item, a file of another tool, a type that is not supersedable, a document that a successor names already, and one whose lifecycle does not allow the step to the superseded status, such as a proposed decision, are refused.
- `<title>`: the title of the successor, as for `new`.
- `--status <status>`, `--owner <name>`, `--set <key>=<value>`: the successor's status, owner, fields and links, as for `new`. `--set` may not give the supersedable link, which the command writes.
- `--date YYYY-MM-DD`: the date of the run, which `today` stands for and which decides whether a waiver has expired. Without it, today's date in UTC.
- `--format text|json`: how the result is written, `text` by default; `json` as *Machine output* describes.
- `-C <dir>`: run as if bondstone had started in `<dir>`.

## Exit codes

- `0`: the document was replaced. Links that stayed as history are listed and fail nothing, and so are the placeholders of the successor.
- `1`: refused, and no file changed: the document cannot be replaced, as *Options* says; the successor cannot be created, as for `new`; or the replacement would add an error to the check, which is listed.
- `2`: the configuration is wrong, as `profile check` reports it. No file changed.
- `3`: the command could not run: the command line cannot be parsed or lacks `<id>` or `<title>`, `--date` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, a pinned component is not installed or fetched as it is pinned, or a file cannot be written; files written before stay so.

## Examples

Replace an accepted decision; the capability it constrained names the successor now, and a finished feature keeps its link:

```text
$ bondstone supersede ADR-003 "Schedule reminders with a background job" --owner sam
created docs/adr/ADR-004-schedule-reminders-with-a-background-job.md (ADR-004)
edited docs/adr/ADR-003-schedule-reminders-with-local-notifications.md (ADR-003)
edited docs/capabilities/CAP-reminders.md (CAP-reminders)
wrote docs/adr/README.md (view adr/decision-log)
Superseded ADR-003 by ADR-004 in docs/adr/ADR-004-schedule-reminders-with-a-background-job.md; moved 1 link, kept 1.
kept decided-by of 002-remind in specs/002-remind/spec.md: finished
docs/adr/ADR-004-schedule-reminders-with-a-background-job.md:12:1: warn document.placeholder: a placeholder is left in ADR-004 Hint: ...
...
0 errors, 4 warnings
```

A decision that is only proposed cannot be replaced:

```text
$ bondstone supersede ADR-005 "Other" --owner sam
0 errors, 0 warnings
bondstone supersede: ADR-005 is proposed, and its lifecycle allows no step from there to superseded; the steps from there are accepted and rejected
Hint: Move it with bondstone status ADR-005 accepted, or scaffold another with bondstone new adr.
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"supersede"`. |
| `outcome` | `"ok"`, `"violations"` (refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration while it is wrong; else the diagnostics that the replacement adds, or would add when it refused, as `check` gives them. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `changes` | One entry per file created, edited or written, in the order of the text output, each with `action` (`"created"`, `"edited"` or `"written"`), `file`, `nodes` (the ids it created or changed in the file, `[]` for a view) and `view` (the qualified name of a view, else `null`). Empty when it refused. |
| `dry-run` | Always `false`. |
| `document` | The successor, as `new` gives it: `id`, `type`, `title`, `status`, `owner`, `file` and `placeholders`. |
| `superseded` | The replaced document, as `status` gives it: `node`, `file`, `from` and `to`. |
| `moved` | The links it moved, each with `node` (that holds the link), `file` and `link` (its name as written), in the order of the nodes' ids. |
| `kept` | The links that stayed, as in `moved`, each with `reason`: `"finished"`, `"immutable"` or `"other tool"`, the first that holds. |
| `refused` | When it refused: `message` and `hint`. Else `null`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

`document`, `superseded`, `moved` and `kept` are `null` when it refused or the configuration is wrong.

A replacement, with the four placeholder warnings of the successor left out of `diagnostics`:

```json
{
  "version": 1,
  "command": "supersede",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 4,
    "infos": 0
  },
  "changes": [
    {
      "action": "created",
      "file": "docs/adr/ADR-004-schedule-reminders-with-a-background-job.md",
      "nodes": ["ADR-004"],
      "view": null
    },
    {
      "action": "edited",
      "file": "docs/adr/ADR-003-schedule-reminders-with-local-notifications.md",
      "nodes": ["ADR-003"],
      "view": null
    },
    {
      "action": "edited",
      "file": "docs/capabilities/CAP-reminders.md",
      "nodes": ["CAP-reminders"],
      "view": null
    },
    {
      "action": "written",
      "file": "docs/adr/README.md",
      "nodes": [],
      "view": "adr/decision-log"
    }
  ],
  "dry-run": false,
  "document": {
    "id": "ADR-004",
    "type": "adr/adr",
    "title": "Schedule reminders with a background job",
    "status": "proposed",
    "owner": "sam",
    "file": "docs/adr/ADR-004-schedule-reminders-with-a-background-job.md",
    "placeholders": 4
  },
  "superseded": {
    "node": "ADR-003",
    "file": "docs/adr/ADR-003-schedule-reminders-with-local-notifications.md",
    "from": "accepted",
    "to": "superseded"
  },
  "moved": [
    {
      "node": "CAP-reminders",
      "file": "docs/capabilities/CAP-reminders.md",
      "link": "constrained-by"
    }
  ],
  "kept": [
    {
      "node": "002-remind",
      "file": "specs/002-remind/spec.md",
      "link": "decided-by",
      "reason": "finished"
    }
  ],
  "refused": null
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
