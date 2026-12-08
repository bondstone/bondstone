---
id: CMD-check
type: command
title: check
status: experimental
summary: Checks the repository's documents against its configuration, after checking the configuration itself.
implements: [CAP-documents, CAP-configuration, CAP-output]
---

## Synopsis

```text
bondstone check [--format text|json] [-C <dir>]
```

First checks the configuration as `bondstone profile check` does, and stops there when it is wrong. Otherwise reads every document, the Markdown files in the profile's managed folders and in the places of its types, into one graph of nodes and links, and reports every problem the built-in checks find in it: documents that cannot be read or have no valid type or place, ids, fields, sections, links and supersession. Says how many documents and items it checked.

It compares nothing with a base, needs no network and changes no file. Files with CRLF line endings or a byte-order mark give the same result as their copies without.

## Options

- `--format text|json`: how the result is written. `text`, the default, writes one line per diagnostic and a summary for people; `json` writes one JSON object for programs, as *Machine output* describes. The same option as for `profile check`.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`. Without it, the current folder counts.

## Exit codes

- `0`: nothing fails. Warnings, such as a placeholder left in a document in its first status, do not change that.
- `1`: at least one error in the documents.
- `2`: the configuration is wrong: at least one `config.invalid` error. No document is checked then.
- `3`: the command could not run: the command line cannot be parsed, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, or the profile's `engine` range does not accept the running engine.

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
| `diagnostics` | A list, in the order of the text output, sorted by file, line, column, rule and message. Each has `rule` (such as `"link.broken"`), `severity` (`"error"`, `"warn"` or `"info"`), `file` (relative to the root of the repository, with `/`), `line` and `column` (from 1, or `null` when the place has no line), `message`, `hint` (never empty), `fix` (a bondstone command, or `null`), `node` (the id of the node the problem lies on, or `null`) and `detail` (what tells the problem apart from others of its rule on the same node, such as the missing section or the broken target, or `null`). |
| `summary` | The counts `errors`, `warnings` and `infos`. |
| `checked` | Only when the configuration has no error: the counts `documents` and `items` that were loaded. |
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
      "detail": "Consequences"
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
  }
}
```

When the command cannot run, the object is the same as that of `profile check`, with `command` `"check"`. When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
