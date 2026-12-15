---
id: CMD-new
type: command
title: new
status: experimental
summary: Scaffolds a document with its id, place, status, owner and template.
implements: [CAP-editing, CAP-views, CAP-output]
---

## Synopsis

```text
bondstone new <type> <title> [--status <status>] [--owner <name>] [--set <key>=<value>]... [--dry-run] [--date YYYY-MM-DD] [--format text|json] [-C <dir>]
```

Creates one document of a document type of a pack in use: it picks the id from the type's pattern, the next number after the highest in use or the slug of the title or the value of a field, puts the document at the place the type's `path` gives, and writes its frontmatter, `id`, `type`, `title`, `status`, `owner`, the fields that are given or have a default, and the links given, followed by the type's template, whose placeholders say what to write. Items, such as requirements, are not documents: add them by hand as headings in their document.

First checks the configuration as `bondstone profile check` does, and stops there, changing no file, when it is wrong. Then checks the repository as it would be with the new document, as `bondstone check` does without a base, and refuses, writing nothing, when that adds an error other than a placeholder of the new document; errors that were there before do not stop it. Otherwise it writes the document in UTF-8 with LF line endings and no byte-order mark, creating the folders it needs, and writes each view that was current and that the new document made stale, as `bondstone gen` does. It changes no other file.

Run it whenever a document is needed, instead of writing one by hand, and read the id and the place of the new document from its output. Then fill in the placeholders, which `bondstone check` lists as warnings while the document is in its first status.

## Options

- `<type>`: the document type, by its short name, such as `adr`, or as `<component>/<type>` when the short name is ambiguous. An item type, a type of an adapter and an unknown type are refused.
- `<title>`: the title, written as given. It gives the slug of the id or the place, where the type's patterns hold `{slug}`: the title with every letter's marks dropped, in lowercase, with every run of other characters than ASCII letters and digits replaced by `-`. A title that is empty, that is not UTF-8, that holds a line break, or that gives no slug where one is needed is refused.
- `--status <status>`: the status of the new document, one that its lifecycle allows for new ones; a type without a lifecycle takes none. Without it, the first status of the lifecycle.
- `--owner <name>`: the owner of a document of an owned type. Without it, the value of `git config user.name`; when neither gives one, the command refuses, and so it does for a name that is not UTF-8 or holds a line break.
- `--set <key>=<value>`: a field or a link of the type, split at the first `=` and read as the key expects, such as `--set code=REM`, `--set version=1.1.0` or `--set depends-on=CAP-habits`. Give it once per value: a key given more than once gives a list, in the order given, and is refused for a field that holds one value. A key that is no field and no link of the type, or is `id`, `type`, `title`, `status` or `owner`, is refused, and so are a value that is not UTF-8 or holds a line break, and a link to an id that names no node. The link under which a document names the one it replaces, such as `supersedes`, is refused while that document does not have the status of a replaced one yet: `bondstone supersede` replaces it, and gives it that status. A field that is not given gets its `default`, `today` being the date of the run; a required field without one, and a link that needs a target, must be given.
- `--dry-run`: do and say everything but write: the lines read `would create`, `would edit` and `would write`, and refusals are the same.
- `--date YYYY-MM-DD`: the date of the run, which `today` stands for and which decides whether a waiver has expired. Without it, today's date in UTC. The same option as for `check`.
- `--format text|json`: how the result is written, `text` by default; `json` as *Machine output* describes. The same option as for every command that reports.
- `-C <dir>`: run as if bondstone had started in `<dir>`. The same option as for every command.

## Exit codes

- `0`: the document was created, or would be with `--dry-run`. The placeholders it holds are listed, as errors when the document starts in a status after the first, and fail nothing.
- `1`: refused, and no file changed: the type, the title, the status, the owner, a key or a value cannot be taken, as *Options* says; an id that a node already has, as for a release whose version exists, or that a value with `/` would lead out of the type's place; a place that holds a file, a symbolic link or a folder, lies below a symbolic link or a file, or lies in another repository; or the new document would add an error to the check, such as a capability that starts active without requirements. The diagnostics that it would add are listed.
- `2`: the configuration is wrong, as `profile check` reports it. No file changed.
- `3`: the command could not run: the command line cannot be parsed or lacks `<type>` or `<title>`, `--date` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, a pinned component is not installed or fetched as it is pinned, or a file cannot be written; files written before stay so.

## Examples

Scaffold a decision; the decision log, which shows it, is written too:

```text
$ bondstone new adr "Use SQLite for storage" --owner sam
created docs/adr/ADR-003-use-sqlite-for-storage.md (ADR-003)
wrote docs/adr/README.md (view adr/decision-log)
New ADR-003 (adr/adr) in docs/adr/ADR-003-use-sqlite-for-storage.md, proposed; 4 placeholders to fill in.
docs/adr/ADR-003-use-sqlite-for-storage.md:11:1: warn document.placeholder: a placeholder is left in ADR-003 Hint: Replace the placeholder with the text it asks for; it becomes an error once ADR-003 leaves the status proposed.
...
0 errors, 4 warnings
```

The document it writes:

```markdown
---
id: ADR-003
type: adr
title: Use SQLite for storage
status: proposed
owner: sam
date: 2027-01-01
---
## Context

{{ The forces at play: ... }}
...
```

A capability with its code and a dependency, and a release whose id is its version:

```text
$ bondstone new capability Reminders --set code=REM --set depends-on=CAP-habits
created docs/capabilities/CAP-reminders.md (CAP-reminders)
wrote docs/capabilities/README.md (view capability/capability-index)
New CAP-reminders (capability/capability) in docs/capabilities/CAP-reminders.md, draft; 2 placeholders to fill in.
docs/capabilities/CAP-reminders.md:12:1: warn document.placeholder: a placeholder is left in CAP-reminders Hint: ...
docs/capabilities/CAP-reminders.md:16:1: warn document.placeholder: a placeholder is left in CAP-reminders Hint: ...
0 errors, 2 warnings
$ bondstone new release Snoozing --set version=1.1.0
created docs/releases/1.1.0.md (1.1.0)
wrote docs/releases/README.md (view release/releases)
New 1.1.0 (release/release) in docs/releases/1.1.0.md, planned; 1 placeholder to fill in.
docs/releases/1.1.0.md:10:1: warn document.placeholder: a placeholder is left in 1.1.0 Hint: ...
0 errors, 1 warning
```

A required field that is not given:

```text
$ bondstone new command snooze
0 errors, 0 warnings
bondstone new: the type command needs the field summary, which has no default
Hint: Give it with --set summary=<value>; bondstone explain command says what it means.
```

A capability cannot start active without requirements. The placeholders are listed too, as errors in a status after the first, but they are no reason to refuse:

```text
$ bondstone new capability Export --set code=EXP --status active
docs/capabilities/CAP-export.md: error capability/active-has-requirements: CAP-export is active and has 0 requirement items that match {not: {status: removed}}; expected at least 1 Hint: ...
docs/capabilities/CAP-export.md:11:1: error document.placeholder: a placeholder is left in CAP-export Hint: Replace the placeholder with the text it asks for.
docs/capabilities/CAP-export.md:15:1: error document.placeholder: a placeholder is left in CAP-export Hint: Replace the placeholder with the text it asks for.
3 errors, 0 warnings
bondstone new: the new document would add 1 error; nothing was written
Hint: Start it as draft, or fix what is listed first.
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"new"`. |
| `outcome` | `"ok"`, `"violations"` (refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration while it is wrong; else the diagnostics that the new document adds, or would add when it refused, as `check` gives them, placeholders included. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `changes` | One entry per file created or written, in the order of the text output, each with `action` (`"created"` or `"written"`), `file` (relative to the root of the repository, with `/`), `nodes` (`[<id>]` for the new document, `[]` for a view) and `view` (the qualified name of a view, else `null`). Empty when it refused or the configuration is wrong. |
| `dry-run` | `true` with `--dry-run`, else `false`. |
| `document` | The new document: `id`, `type` (its full name), `title`, `status` (or `null` without a lifecycle), `owner` (or `null` for a type that is not owned), `file` and `placeholders` (how many it holds). `null` when it refused or the configuration is wrong. |
| `refused` | When it refused: `message` and `hint`. Else `null`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

A new decision, with the first of its four `diagnostics` shown:

```json
{
  "version": 1,
  "command": "new",
  "outcome": "ok",
  "diagnostics": [
    {
      "rule": "document.placeholder",
      "severity": "warn",
      "file": "docs/adr/ADR-003-use-sqlite-for-storage.md",
      "line": 11,
      "column": 1,
      "message": "a placeholder is left in ADR-003",
      "hint": "Replace the placeholder with the text it asks for; it becomes an error once ADR-003 leaves the status proposed.",
      "fix": null,
      "node": "ADR-003",
      "detail": null,
      "files": null,
      "suppressed": null,
      "exemptions": null
    }
  ],
  "summary": {
    "errors": 0,
    "warnings": 4,
    "infos": 0
  },
  "changes": [
    {
      "action": "created",
      "file": "docs/adr/ADR-003-use-sqlite-for-storage.md",
      "nodes": ["ADR-003"],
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
    "id": "ADR-003",
    "type": "adr/adr",
    "title": "Use SQLite for storage",
    "status": "proposed",
    "owner": "sam",
    "file": "docs/adr/ADR-003-use-sqlite-for-storage.md",
    "placeholders": 4
  },
  "refused": null
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
