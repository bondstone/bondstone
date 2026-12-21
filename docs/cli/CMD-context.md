---
id: CMD-context
type: command
title: context
status: experimental
summary: Says what to read before editing given files, or the files of a change since a base, and what each diff rule will ask of the change.
implements: [CAP-agents, CAP-rules, CAP-history, CAP-output]
---

## Synopsis

```text
bondstone context [<file>...] [--base[=<rev>]] [--format text|json] [--date YYYY-MM-DD] [-C <dir>]
```

Says what to read before editing the files given: the documents among them, the nodes that their code tags name, the documents of those items, and every node one link away in either direction, each listed once with every reason it is listed. It marks a document that may no longer be edited, because its type is immutable in its status, and says how it is replaced; gives, in every listed document that holds items, the id of the next item, with the heading to write; and says for each diff rule that a change of these files sets off what it will ask, and which documents must change, each with the rule's hint. It judges the diff rules as if each file changed throughout: every tag of a code file traces the nodes it names, a file that does not exist yet counts as added, and a document among the files counts as changed, with its items (ADR-062). A rule that then names no node and asks nothing of the change as a whole is left out, as is what a waiver in force drops. With `--base`, and no files, it does the same for the files that the change added, modified or deleted since the base, and says what changed already.

First checks the configuration as `bondstone profile check` does, and stops there when it is wrong. Reads documents, files of other tools and code as `bondstone check` does, whatever their line endings, byte-order mark or, for code, encoding. Only reads: it changes no file, writes no view, needs no network, reads no commit trailer and judges no violation, so whatever the documents hold, it fails nothing.

Run it before editing code or documents, and read the next id of an item from its output instead of working it out.

In text it writes, in this order: with `--base`, `Compared with <base> at <commit>.`; a line for each file at hand, `<file>: <added|modified|deleted>`, followed by `, code`, `, document <id>`, `, view <name>` and `, tags <id> at line <n>, …` as they apply; a line for each node, `<id> <title> (<type>, <status>) in <file>[:<line>]: <reasons>`, with the reasons `among the files`, `tagged in <file>:<line>`, `holds <ids>` and `<source> <link> <target>` joined by `; `, followed by indented lines `immutable while <status>: …`, `next <item type>: <id> as "<heading>" in the section <section>` (or `an id of the pattern <pattern>` when the id needs the item's title or fields) and `changed since the base`; a line for each diff rule, `<rule> (<severity>): set off by <files>`, followed by an indented line for each node it names, `<id> must change[, changed already]. Hint: <hint>`, and for what it asks of the change as a whole, `Hint: <hint>`; the problems of the configuration; and the summary, `<n> nodes for <m> files; <k> diff rules ask about <j> nodes.` A document without an id is not listed. With `--base` and no files, when the change touches none, it writes `The change touches no file since the base.` after the first line, and only the problems of the configuration besides.

## Options

- `<file>...`: the files at hand, relative to the current folder, with `/` or, on Windows, `\` between folders. Each is listed once, in the order of the paths, relative to the root of the repository. A file that does not exist yet counts as added, and is code when it matches the globs of `code`, lies below no other repository and `.gitignore` does not ignore it. A path outside the working tree or inside a folder `.git`, and a folder, are refused. Required unless `--base` is given.
- `--base[=<rev>]`: also compare with a base, found and read as `bondstone check --base` finds and reads it: `--base` alone takes the profile's `target` branch, `--base=<rev>` any revision that git reads, and the base commit is where HEAD left it. Without files, the files at hand are those that the change added, modified or deleted, committed or not; a file moved unchanged, or whose line endings or byte-order mark are all that changed, is no change. A document is immutable when its type is immutable in its status at the base, each listed node says whether it changed since the base, and the ids of the base count when the next id of an item is picked, so that none is used again. The value goes after `=`: an argument after `--base` and a space is a file at hand. The same option as for `check`.
- `--format text|json`: how the result is written. `text`, the default, for people; `json`, one JSON object for programs, as *Machine output* describes. The same option as for every command that reports.
- `--date YYYY-MM-DD`: the date of the run, which decides whether a waiver drops what a diff rule would ask. Without it, today's date in UTC. The same option as for `check`.
- `-C <dir>`: run as if bondstone had started in `<dir>`. The same option as for every command.

## Exit codes

- `0`: the context was given, whatever the documents hold and whatever the diff rules will ask.
- `1`: refused, and nothing listed: a path lies outside the working tree or inside a folder `.git`, or is a folder.
- `2`: the configuration is wrong: at least one `config.invalid` error, which is reported instead.
- `3`: the command could not run: the command line cannot be parsed or names no file without `--base`, `--date` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, or a pinned component is not installed or fetched as it is pinned; or, with `--base`, the repository has no commit, the revision names no commit, the target branch has no copy to compare with, or HEAD and the base have no commit in common.

A path that is refused ends the run with `1` before the configuration is read. Otherwise, when several hold, the highest number wins.

## Examples

What to read before editing the reminder code: its requirements, their capability, what that capability links to, the decisions that may no longer be edited, the id of the next requirement, and the capability that the change must update:

```text
$ bondstone context src/reminders.py
src/reminders.py: modified, code, tags REQ-REM-001 at line 13, REQ-REM-002 at line 25
REQ-REM-001 Remind at the usual time (capability/requirement, active) in docs/capabilities/CAP-reminders.md:18: tagged in src/reminders.py:13
REQ-REM-002 Skip reminders for completed habits (capability/requirement, active) in docs/capabilities/CAP-reminders.md:28: tagged in src/reminders.py:25
CAP-reminders Habit reminders (capability/capability, active) in docs/capabilities/CAP-reminders.md: holds REQ-REM-001, REQ-REM-002
  next capability/requirement: REQ-REM-003 as "### REQ-REM-003: {title}" in the section Requirements
ADR-002 Store habits locally with SQLite (adr/adr, accepted) in docs/adr/ADR-002-store-habits-locally-with-sqlite.md: CAP-reminders constrained-by ADR-002
  immutable while accepted: only status and owner may change; replace it with bondstone supersede ADR-002 <title>
ADR-003 Schedule reminders with local notifications (adr/adr, accepted) in docs/adr/ADR-003-schedule-reminders-with-local-notifications.md: CAP-reminders constrained-by ADR-003
  immutable while accepted: only status and owner may change; replace it with bondstone supersede ADR-003 <title>
CAP-habits Habit tracking (capability/capability, active) in docs/capabilities/CAP-habits.md: CAP-reminders depends-on CAP-habits
  next capability/requirement: REQ-HAB-003 as "### REQ-HAB-003: {title}" in the section Requirements
SOL-1 Smart reminders at the usual habit time (discovery/solution, committed) in docs/discovery/SOL-1-smart-reminders-at-the-usual-habit-time.md: SOL-1 realised-by CAP-reminders
profile/specs-updated (warn): set off by src/reminders.py
  CAP-reminders must change. Hint: Code tagged for CAP-reminders changed. Update CAP-reminders in this change so that it says what the code does now. ...
7 nodes for 1 file; 1 diff rule asks about 1 node.
```

What the work on a branch touches so far, and what it still has to change:

```text
$ bondstone context --base
Compared with main at 3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d.
src/reminders.py: modified, code, tags REQ-REM-001 at line 13, REQ-REM-002 at line 25
src/snooze.py: added, code
...
profile/specs-updated (warn): set off by src/reminders.py, src/snooze.py
  CAP-reminders must change. Hint: ...
7 nodes for 2 files; 1 diff rule asks about 1 node.
```

A path outside the repository:

```text
$ bondstone context ../notes.md
bondstone context: ../notes.md lies outside the working tree
Hint: Name files of this repository, relative to the current folder.
```

A path inside a folder `.git` is refused with `<path> lies inside a folder .git, which bondstone never reads` and a folder with `<path> is a folder`, each with its hint and exit status 1.

A command line that names neither a file nor a base:

```text
$ bondstone context
bondstone: context needs files or --base
Hint: Name the files at hand, or give --base to take those that the change touched since the base.
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"context"`. |
| `outcome` | `"ok"`, `"violations"` (the command refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration, as `profile check` gives them; an empty list when it is valid. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `base` | `null` without `--base`; else `commit`, the full id of the base commit. |
| `files` | The files at hand, in the order of their paths, each with `file` (relative to the root, with `/`), `change` (`"added"`, `"modified"` or `"deleted"`), `code` (a boolean), `document` (its id, or `null`), `view` (the qualified name of the view that generates it, or `null`) and `tags` (a list of `{line, ids}`, in the order of their lines). |
| `nodes` | The listed nodes, in the order of the text, each with `id`, `type` (its full name), `title`, `status` (or `null`), `file`, `line` (of an item's heading, else `null`), `document` (the id of an item's document, else `null`), `reasons`, `immutable`, `changed` and `next`. `reasons` is a list of `{reason, file, line, items, source, link, target}`, `reason` being `"file"`, `"tagged"` (with `file` and `line` of the tag), `"document"` (with `items`) or `"link"` (with `source`, `link` and `target`), and each key that does not apply `null`. `immutable` is `null`, or `status`, `fields` (those that may still change) and `supersede` (whether `bondstone supersede` replaces it). `changed` is whether the node changed since the base, `null` without one. `next` is a list of `{type, id, pattern, section, heading}`, one per item type of a document that holds items, `id` being `null` when it needs the item's own title or fields. |
| `rules` | The diff rules that the change of these files sets off, but those with nothing left to ask, each with `rule` (its full name), `severity`, `files` (those that set it off), `require` (as written), `hint` (what it asks of the change as a whole, or `null`) and `nodes` (a list of `{id, changed, hint}`). |
| `refused` | Only when the command refused: `message` and `hint`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

The context of the reminder code, with the first node and the rule shown:

```json
{
  "version": 1,
  "command": "context",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "base": null,
  "files": [
    {
      "file": "src/reminders.py",
      "change": "modified",
      "code": true,
      "document": null,
      "view": null,
      "tags": [
        {"line": 13, "ids": ["REQ-REM-001"]},
        {"line": 25, "ids": ["REQ-REM-002"]}
      ]
    }
  ],
  "nodes": [
    {
      "id": "REQ-REM-001",
      "type": "capability/requirement",
      "title": "Remind at the usual time",
      "status": "active",
      "file": "docs/capabilities/CAP-reminders.md",
      "line": 18,
      "document": "CAP-reminders",
      "reasons": [
        {"reason": "tagged", "file": "src/reminders.py", "line": 13, "items": null, "source": null, "link": null, "target": null}
      ],
      "immutable": null,
      "changed": null,
      "next": []
    }
  ],
  "rules": [
    {
      "rule": "profile/specs-updated",
      "severity": "warn",
      "files": ["src/reminders.py"],
      "require": {"traced": {"role": "living-spec"}},
      "hint": null,
      "nodes": [
        {"id": "CAP-reminders", "changed": null, "hint": "Code tagged for CAP-reminders changed. Update CAP-reminders in this change so that it says what the code does now. ..."}
      ]
    }
  ]
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error. With exit status `2` or `3`, `base`, `files`, `nodes` and `rules` are left out, and so they are when the command refused.
