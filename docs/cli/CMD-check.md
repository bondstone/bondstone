---
id: CMD-check
type: command
title: check
status: experimental
summary: Checks the repository's documents, code tags and rules against its configuration, after checking the configuration itself, and, given a base, how the documents changed since it and what the change asks of them.
implements: [CAP-documents, CAP-adapters, CAP-code, CAP-rules, CAP-history, CAP-exemptions, CAP-configuration, CAP-components, CAP-output]
---

## Synopsis

```text
bondstone check [--base[=<rev>] [--trailer <trailer>]... [--no-exemptions]] [--format text|json] [--strict] [--date YYYY-MM-DD] [-C <dir>]
```

First checks the configuration as `bondstone profile check` does, and stops there when it is wrong. Otherwise reads every document, the Markdown files in the profile's managed folders and in the places of its types, and the files of other tools in the places of its adapters' types, of which it reads only the id, title, status and links, into one graph of nodes and links, and reports every problem the built-in checks find in it: documents that cannot be read or have no valid type or place, ids, fields, sections, links and supersession, and waivers that are invalid, expired or unused. It then reads the code tags in the files that the profile names under `code.include` and not under `code.exclude`, and reports a tag that names no node, a node that code may not be tagged for or that is retired, a tag that covers no code, and a node whose status needs code that no tag names. Then it runs the node rules and existence rules of the packs, bridges and presets in use and of the profile: each node rule on the nodes that its selector matches, each existence rule on the files of the repository that its globs match, and reports each violation under the rule's full name, with the rule's hint filled in and, when the rule has a fix whose command this engine has, that fix. Diff rules run only with `--base`. Without `code.include` no file is code, and a code file that cannot be read is skipped without a word. Each problem is reported at the severity that the presets and the profile give its check, and nothing that a waiver drops is reported. Says how many documents and items it checked.

With `--base`, it also compares the working tree, committed or not, with the base commit: the commit where the work left the profile's target branch, or the revision given. It reads that commit from git history alone, with the configuration of the working tree, never with the one the commit holds, and matches each node with its version there by its id, so a document can be moved and rewritten in one change. It reports a new node in a status its lifecycle does not allow for new ones, a status that moved other than along the steps of its lifecycle, a document that was immutable at the base and changed, was deleted or got another id, a node deleted before its lifecycle ended, as a warning, and, as an info, a node whose version at the base this configuration cannot read, which it then does not check. The files that a derived status reads count as part of their document. It names the base it compared with before the `Checked` line.

With `--base`, it also runs the diff rules of the packs, bridges and presets in use and of the profile on the change. A rule is set off by files that the change added, modified or deleted, code or paths that its globs match, or by nodes that changed and match its selector; a file moved unchanged is no change, and a document that only moved did not change, while an item changes with its document. A set-off rule asks that nodes changed, that nodes exist, that every node a changed node names under a link changed too, or that every document traced from the changed code changed: a line that the change adds or removes inside the region of a tag traces the nodes the tag names, an added or deleted file traces all its tags, a tag added to code that stays traces nothing, a removed one traces what it named, a retired node is never traced, and an item stands for its document. Lines are compared by bondstone itself, never by git's diff. A violation lies on the node that should have changed, or on the change as a whole, which has the place `change` and is listed first, with the first files that set the rule off in its message. A violation of a diff rule on the change as a whole offers no fix, and is dropped only by a waiver with `all: true`.

With `--base`, a commit trailer exempts a change from a diff rule that names the trailer's key under `exempt`, such as `Spec-Impact`; rules that name the same key share one trailer. It reads the messages of the commits that HEAD has and the base does not, from git objects alone, and takes as trailers the lines of a message's last paragraph, when that is not its subject, whose key, in any case, a diff rule in use names; a line that starts with a space or a tab continues the one above. A trailer `Key: [<ids>] <reason>` exempts the violations on the nodes it names, and on the items of a document it names, for the whole change; a trailer `Key: <reason>` exempts a violation when every commit that changed what caused it carries one: the code traced to the document, the changed nodes that name the node, or, for a violation on the change as a whole, the files that set the rule off. Each commit is compared with its parent for this, and a merge commit counts only for what differs from each of its parents, so a clean merge counts for nothing. Work that is not committed counts as the next commit, which carries only the trailers given with `--trailer`. An exempted violation is listed as info, after severities and waivers, with every trailer that exempts it and its commit, and fails nothing. A trailer that is malformed, with a `[` and no `]`, no id or an empty one in its brackets, an id that names no node, no reason, or a value that is not UTF-8, exempts nothing and is reported as `exemption.malformed` on the change, until the commit message is corrected; no waiver covers it.

It needs no network and changes no file. Only in a partial clone does git fetch the files of the base that the clone lacks from the clone's remote, and keep them, as it does for any command that reads them. Files with CRLF line endings or a byte-order mark give the same result as their copies without, documents, files of other tools, code and the structured files that rules read alike, at the base as in the working tree, and a document whose line endings or byte-order mark are all that changed since the base did not change; code may be in any encoding that writes ASCII as ASCII, such as UTF-8 or Latin-1.

## Options

- `--base[=<rev>]`: also compare with a base. `--base` alone takes the profile's `target` branch: of its local copy and its remote copy, the branch it tracks or else `origin/<target>`, the one that the work left later, or the remote one when neither was; on the target branch itself, the remote copy. `--base=<rev>` names any revision that git reads, such as `origin/main`, a tag, a commit id or `HEAD`, which compares only what is not committed. Either way, the base commit is the commit where HEAD left that branch or revision, so what the branch got later does not count. The value goes after `=`: `--base main` is refused.
- `--trailer <trailer>`: with `--base` only, a trailer `<key>: <value>` that the next commit will carry, as a commit hook knows it before the commit exists. It counts for the work that is not committed yet, and one that names nodes for the whole change, as a trailer of a commit does. Give it once per trailer. The same form as git's own `git commit --trailer`: a key of letters, digits and `-` that starts with a letter, `:`, and a space and a value. As in a commit message, a trailer whose key no diff rule in use names is not read, and a malformed one is reported.
- `--no-exemptions`: with `--base` only, read no commit trailer: nothing is exempted and no malformed trailer is reported, so the run shows what fails without any exemption. Not together with `--trailer`.
- `--format text|json`: how the result is written. `text`, the default, writes one line per diagnostic and a summary for people; `json` writes one JSON object for programs, as *Machine output* describes. The same option as for `profile check`.
- `--strict`: a warning fails the run as an error does, and the exit status is 1. Without it, warnings fail nothing. An info never fails. The same option as for `profile check`.
- `--date YYYY-MM-DD`: the date of the run, which decides whether a waiver has expired; a waiver holds up to and including its `until`. Without it, today's date in UTC counts, whatever the time zone of the machine. Give it to repeat a run exactly, as tests do. The same option as for `profile check`.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`. Without it, the current folder counts.

## Exit codes

- `0`: nothing fails. Warnings, such as a placeholder left in a document in its first status, do not change that without `--strict`, and infos never do.
- `1`: at least one error in the documents, the code tags, the rules, the waivers or, with `--base`, the history of the documents, the diff rules or the commit trailers, or, with `--strict`, a warning, such as a node that needs code and has no tag. An info, such as a node whose version at the base cannot be read or a violation that a trailer exempts, never fails.
- `2`: the configuration is wrong: at least one `config.invalid` error, or a `config.unconnected` that the presets or the profile raise to `error`. No document is checked then.
- `3`: the command could not run: the command line cannot be parsed, as when `--trailer` or `--no-exemptions` is given without `--base`, the two are given together, or a `--trailer` is not `<key>: <value>`; `--date` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, or a pinned component is not installed as it is pinned; or, with `--base`, the repository has no commit, the revision names no commit, the target branch has no copy to compare with, as on the target branch without a remote copy, or HEAD and the base have no commit in common, as in a shallow clone. No document is checked then.

When several hold, the highest number wins.

## Examples

Check the repository before finishing a change:

```text
$ bondstone check
docs/adr/ADR-004-snooze-reminders.md: error section.missing: ADR-004 has no section "Consequences" Hint: Add a level-2 heading "## Consequences" to ADR-004, followed by its text.
docs/capabilities/CAP-reminders.md:9:27: error link.broken: constrained-by of CAP-reminders names ADR-009, which is no node Hint: Write the id of an existing adr under constrained-by, or remove ADR-009.
Checked 12 documents and 31 items.
2 errors, 0 warnings
```

A placeholder in a document in its first status is a warning, and the exit status stays 0:

```text
$ bondstone check
docs/adr/ADR-005-store-reminders.md:12:1: warn document.placeholder: a placeholder is left in ADR-005 Hint: Replace the placeholder with the text it asks for; it becomes an error once ADR-005 leaves the status proposed.
Checked 13 documents and 31 items.
0 errors, 1 warning
```

A tag that names no node is an error, and a requirement that needs code and has no tag a warning, at the severity its type gives:

```text
$ bondstone check
docs/capabilities/CAP-reminders.md:31:1: warn code.uncovered: REQ-REM-003 is active, which needs code, and no tag that covers code names it Hint: Tag the code that implements REQ-REM-003 with a comment line "bondstone: REQ-REM-003" directly above it; a file is read for tags only when code.include in the profile names it. If REQ-REM-003 is not built yet, give it a status that needs no code.
src/reminders/snooze.go:12:15: error code.unknown-node: the tag names REQ-REM-009, which is no node Hint: Write the id of an existing node in the tag, or remove REQ-REM-009 from it.
Checked 12 documents and 31 items.
1 error, 1 warning
```

Rules of packs and bridges report under their full names, with their hints, and with a fix once this engine has its command:

```text
$ bondstone check
docs/adr/ADR-003-cache-reminders.md: warn adr/alternatives: ADR-003 is accepted and has no section "Alternatives" Hint: Add a section "## Alternatives" to ADR-003 that names each option that was not taken and why, in the change that accepts it. If ADR-003 was accepted before this change, it can no longer be edited: leave the warning, or replace the decision with bondstone supersede.
docs/capabilities/CAP-reminders.md:9:36: error adr-capability/open-decisions: constrained-by of CAP-reminders names ADR-001, which does not match {status: [proposed, accepted]} Hint: Remove ADR-001 from constrained-by in CAP-reminders. If another decision replaced ADR-001, name that one instead.
Checked 12 documents and 31 items.
1 error, 1 warning
```

A rule whose fix this engine has offers it after the hint:

```text
$ bondstone check
docs/cli/CMD-add.md: error profile/machine-output: CMD-add is stable and has no section "Machine output" Hint: Add a section "## Machine output" to CMD-add. Fix: bondstone explain "Machine output"
Checked 4 documents and 0 items.
1 error, 0 warnings
```

A waiver that expired drops nothing any more, and is reported itself:

```text
$ bondstone check --date 2027-01-01
.bondstone/profile.yaml:31:5: error waiver.expired: the waiver of section.missing on ADR-002 expired on 2026-12-31 Hint: Fix what the waiver covered and remove the waiver, or ask the user whether to extend its until.
docs/adr/ADR-002-store-reminders.md: error section.missing: ADR-002 has no section "Consequences" Hint: Add a level-2 heading "## Consequences" to ADR-002, followed by its text.
Checked 12 documents and 31 items.
2 errors, 0 warnings
```

Compare with the target branch before a pull request; an accepted decision that was edited and a proposed one that was deleted are reported:

```text
$ bondstone check --base
docs/adr/ADR-003-schedule-reminders.md:16:1: error history.immutable: ADR-003 was accepted at the base and its body changed; only status and owner may change in that status Hint: Restore ADR-003 as it was at the base, and record the new choice as a new adr that supersedes it.
docs/adr/ADR-005-cache-reminders.md: warn history.deleted: ADR-005 was proposed at the base and is deleted, which skips the step that would retire it Hint: Restore ADR-005 and move it to accepted or rejected instead of deleting it, or leave the warning if it should go without a trace.
Compared with origin/main at 3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d.
Checked 12 documents and 31 items.
1 error, 1 warning
```

Compare a change of code with the target branch; a capability whose tagged code changed must change too, and code changed without a change record:

```text
$ bondstone check --base
change: warn starter-cli/change-recorded: src/reminders/schedule.py, src/reminders/snooze.py, src/reminders/time.py and 1 more file set the rule off, and no node that matches {role: change} changed, where at least 1 must Hint: Code changed, and no change record did. Do the work in a change record of the tool that plans changes, or, when the change fixes a bug, record it with bondstone new bug. If the change does not change behaviour, as in a refactoring or a new version number, ask the user whether the commit may carry the trailer "Spec-Impact: <reason>".
docs/capabilities/CAP-reminders.md: error starter/living-specs-updated: CAP-reminders is traced from code that changed in src/reminders/snooze.py, and did not change Hint: Code tagged for CAP-reminders changed. Update CAP-reminders in this change so that it says what the code does now. If the behaviour did not change, as in a rename, a move or a reformat, ask the user whether the commit may carry the trailer "Spec-Impact: <reason>".
Compared with origin/main at 3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d.
Checked 12 documents and 31 items.
1 error, 1 warning
```

A change to tagged code that changes no behaviour, committed with the trailer `Spec-Impact: none (rename of a local variable)`, is exempted, and listed as info:

```text
$ bondstone check --base
docs/capabilities/CAP-reminders.md: info starter/living-specs-updated: CAP-reminders is traced from code that changed in src/reminders/snooze.py, and did not change Exempted: Spec-Impact: none (rename of a local variable) (commit 5d41402abc4b) Hint: Code tagged for CAP-reminders changed. Update CAP-reminders in this change so that it says what the code does now. If the behaviour did not change, as in a rename, a move or a reformat, ask the user whether the commit may carry the trailer "Spec-Impact: <reason>".
Compared with origin/main at 3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d.
Checked 12 documents and 31 items.
0 errors, 0 warnings
```

A trailer with empty brackets exempts nothing, and is reported until the commit message is corrected:

```text
$ bondstone check --base
change: error exemption.malformed: the trailer "Spec-Impact: [] rename" of commit 5d41402abc4b names no node in its brackets Hint: Write the trailer as "Spec-Impact: <reason>", or as "Spec-Impact: [<ids>] <reason>" with the ids of existing nodes, and reword the commit's message, such as with git commit --amend for the last commit.
docs/capabilities/CAP-reminders.md: error starter/living-specs-updated: CAP-reminders is traced from code that changed in src/reminders/snooze.py, and did not change Hint: Code tagged for CAP-reminders changed. Update CAP-reminders in this change so that it says what the code does now. If the behaviour did not change, as in a rename, a move or a reformat, ask the user whether the commit may carry the trailer "Spec-Impact: <reason>".
Compared with origin/main at 3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d.
Checked 12 documents and 31 items.
2 errors, 0 warnings
```

In a commit hook, give the trailer of the message being written; it exempts the work that is not committed yet:

```text
$ bondstone check --base=HEAD --trailer "Spec-Impact: none (reformat)"
docs/capabilities/CAP-reminders.md: info starter/living-specs-updated: CAP-reminders is traced from code that changed in src/reminders/snooze.py, and did not change Exempted: Spec-Impact: none (reformat) (next commit) Hint: Code tagged for CAP-reminders changed. Update CAP-reminders in this change so that it says what the code does now. If the behaviour did not change, as in a rename, a move or a reformat, ask the user whether the commit may carry the trailer "Spec-Impact: <reason>".
Compared with HEAD at 9a8b7c6d5e4f3a2b1c0d9e8f7a6b5c4d3e2f1a0b.
Checked 12 documents and 31 items.
0 errors, 0 warnings
```

A command line that cannot be parsed writes why, and the options of `check`, to standard error, with exit status 3:

```text
$ bondstone check --trailer "Spec-Impact: none (reformat)"
bondstone: the option --trailer of "check" needs --base
Hint: check takes --base[=<rev>], --trailer <key>: <value> and --no-exemptions with --base, --format text|json, --strict, --date YYYY-MM-DD and -C <dir>.
```

The others say `the option --no-exemptions of "check" needs --base`, `the options --trailer and --no-exemptions of "check" exclude each other`, and, as for `--trailer none`, `"none" is no trailer for --trailer; write it as <key>: <value>`.

Check only what is not committed yet, as a commit hook does; a new command that appears as stable is reported:

```text
$ bondstone check --base=HEAD
docs/cli/CMD-export.md:5:9: error history.new-status: CMD-export is new and stable, and a new command may only be planned or experimental Hint: Give CMD-export one of the statuses planned or experimental; it reaches stable through the steps of its lifecycle in a later change.
Compared with HEAD at 9a8b7c6d5e4f3a2b1c0d9e8f7a6b5c4d3e2f1a0b.
Checked 13 documents and 31 items.
1 error, 0 warnings
```

On the target branch without a remote copy there is no base, and the exit status is 3:

```text
$ bondstone check --base
bondstone: the target branch main has no remote copy to compare with, and this is main
Hint: Name a base with --base=<rev>, or run bondstone check without --base.
```

A wrong configuration stops the check before any document is read:

```text
$ bondstone check
.bondstone/packs/adr/pack.yaml:14:5: error config.invalid: unknown key "descripton" in the type adr; expected one of description, id, path, fields, sections, traits Hint: Correct the key to one of those expected, or remove it.
1 error, 0 warnings
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"check"`. |
| `outcome` | `"ok"`, `"violations"`, `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | A list, in the order of the text output, sorted by file, line, column, rule and message, without what a waiver drops. Each has `rule` (such as `"link.broken"`), `severity` (`"error"`, `"warn"` or `"info"`, the effective severity of the rule), `file` (relative to the root of the repository, with `/`), `line` and `column` (from 1, or `null` when the place has no line), `message`, `hint` (never empty), `fix` (the bondstone command that resolves the problem, as a list of its arguments whose first is `"bondstone"`, offered only when this engine has that command, or `null`), `node` (the id of the node the problem lies on, or `null`, as for a problem of a code tag or a violation of an existence rule, which lie on their file), `detail` (what tells the problem apart from others of its rule on the same node or file, such as the missing section, the broken target, the id that a tag names, or the path an existence rule expected, or `null`), `files` (for a violation of a diff rule, every file that caused it, in the order of their paths: the files that set the rule off, the code files that trace to the document, or the files of the changed nodes that name the node; `null` for every other diagnostic), `suppressed` (`"exempted"` for a violation that a commit trailer exempts, whose `severity` is then `"info"`; else `null`) and `exemptions` (for an exempted violation, every trailer that exempts it, a commit before those that descend from it and otherwise in the order of their ids, the next commit last, each with `commit` (the full id of the commit, or `null` for a trailer given with `--trailer`), `trailer` (as written), `nodes` (the ids in its brackets, or `[]`) and `reason`; `null` for every other diagnostic). A violation of a diff rule on the change as a whole has `file`, `line`, `column`, `node` and `detail` `null`, and comes before every diagnostic that has a file, as does `exemption.malformed`, whose `detail` is the trailer as written. |
| `summary` | The counts `errors`, `warnings` and `infos`. |
| `checked` | Only when the configuration has no error: the counts `documents` and `items` that were loaded. |
| `base` | Only when the configuration has no error: with `--base`, the base compared with, `ref` (the branch taken, such as `"origin/main"`, or the revision as given) and `commit` (the full id of the base commit); without `--base`, `null`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. `diagnostics` is then empty. |

```json
{
  "version": 1,
  "command": "check",
  "outcome": "violations",
  "diagnostics": [
    {
      "rule": "section.missing",
      "severity": "error",
      "file": "docs/adr/ADR-004-snooze-reminders.md",
      "line": null,
      "column": null,
      "message": "ADR-004 has no section \"Consequences\"",
      "hint": "Add a level-2 heading \"## Consequences\" to ADR-004, followed by its text.",
      "fix": null,
      "node": "ADR-004",
      "detail": "Consequences",
      "files": null,
      "suppressed": null,
      "exemptions": null
    }
  ],
  "summary": {
    "errors": 1,
    "warnings": 0,
    "infos": 0
  },
  "checked": {
    "documents": 12,
    "items": 31
  },
  "base": null
}
```

An exempted violation, in the `diagnostics` of a run with `--base`, here by one commit and by a trailer given for the next:

```json
{
  "rule": "starter/living-specs-updated",
  "severity": "info",
  "file": "docs/capabilities/CAP-reminders.md",
  "line": null,
  "column": null,
  "message": "CAP-reminders is traced from code that changed in src/reminders/snooze.py, and did not change",
  "hint": "Code tagged for CAP-reminders changed. Update CAP-reminders in this change so that it says what the code does now. If the behaviour did not change, as in a rename, a move or a reformat, ask the user whether the commit may carry the trailer \"Spec-Impact: <reason>\".",
  "fix": null,
  "node": "CAP-reminders",
  "detail": null,
  "files": [
    "src/reminders/snooze.py"
  ],
  "suppressed": "exempted",
  "exemptions": [
    {
      "commit": "5d41402abc4b2a76b9719d911017c592a1b2c3d4",
      "trailer": "Spec-Impact: none (rename of a local variable)",
      "nodes": [],
      "reason": "none (rename of a local variable)"
    },
    {
      "commit": null,
      "trailer": "Spec-Impact: [CAP-reminders] reformat",
      "nodes": [
        "CAP-reminders"
      ],
      "reason": "reformat"
    }
  ]
}
```

When the command cannot run, the object is the same as that of `profile check`, with `command` `"check"`. When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
