---
id: CMD-waive
type: command
title: waive
status: experimental
summary: Adds a waiver to the profile, with its reason and the date it expires.
implements: [CAP-editing, CAP-configuration, CAP-output]
---

## Synopsis

```text
bondstone waive <rule> (--node <id> | --file <path> | --all) --until YYYY-MM-DD --reason <text> [--date YYYY-MM-DD] [--format text|json] [-C <dir>]
```

Adds one waiver to `waivers` in `.bondstone/profile.yaml`: an entry with the rule's full name, the node, the file or `all: true`, the last day it holds and the reason. It appends the entry to the list as it is written, a block list in its own indentation or a flow list before its `]`, or adds the key `waivers` at the end of the profile, and keeps every other byte of the profile, comments, line endings and byte-order mark included.

First checks the configuration as `bondstone profile check` does, and stops there, changing no file, when it is wrong. It refuses what `check` would report as an invalid waiver, and a waiver that the profile has already, and then checks the repository with the waiver, as `bondstone check` does without a base, and says how many violations it drops on the date of the run. A waiver that drops nothing is added, and the warning `waiver.unused` that it adds is listed.

A waiver weakens the gate for a while. Add one only when the user decided that an exception should stay, never to make a check pass; no fix of a rule runs this command.

## Options

- `<rule>`: the rule or the built-in check to waive, by its full name, such as `adr/alternatives` or `section.missing`, or by a short name that only one rule has. An unknown or ambiguous name, a locked rule, `config.invalid`, the checks on waivers, `exemption.malformed` and the checks on known violations, `known.unmatched` and `known.added`, are refused; of the last two it says that no waiver covers a check on known violations, since a waiver would let the list grow or keep entries that match nothing.
- `--node <id>`: waive the violations on this node, which must exist.
- `--file <path>`: waive the violations in this file, relative to the root of the repository with `/`, which must be a file of the repository.
- `--all`: waive every violation of the rule. Exactly one of `--node`, `--file` and `--all` is given.
- `--until YYYY-MM-DD`: the last day the waiver holds, not before the date of the run.
- `--reason <text>`: why the exception is right, in one line of UTF-8 that is not empty.
- `--date YYYY-MM-DD`: the date of the run, which `--until` may not be before and which decides whether waivers have expired. Without it, today's date in UTC. The same option as for `check`.
- `--format text|json`: how the result is written, `text` by default; `json` as *Machine output* describes.
- `-C <dir>`: run as if bondstone had started in `<dir>`.

## Exit codes

- `0`: the waiver was added.
- `1`: refused, and the profile is as it was: the rule, the target, the date or the reason cannot be taken, as *Options* says, or the profile has a waiver of the same rule on the same node, file or `all` already, expired or not, which is named.
- `2`: the configuration is wrong, as `profile check` reports it. No file changed.
- `3`: the command could not run: the command line cannot be parsed or lacks `<rule>` or `--until`, `--date` or `--until` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, a pinned component is not installed or fetched as it is pinned, or the profile cannot be written.

## Examples

Waive a missing section until the next release:

```text
$ bondstone waive section.missing --node ADR-001 --until 2027-06-30 --reason "Written with the next release"
edited .bondstone/profile.yaml
Waived section.missing on node ADR-001 until 2027-06-30; it drops 1 violation now.
0 errors, 0 warnings
```

What it adds at the end of a profile without waivers:

```yaml
waivers:
  - rule: section.missing
    node: ADR-001
    until: 2027-06-30
    reason: Written with the next release
```

A locked rule:

```text
$ bondstone waive link.broken --all --until 2027-06-30 --reason Migrating
0 errors, 0 warnings
bondstone waive: link.broken is locked by the preset team, so no waiver covers it
Hint: Fix what it reports, or ask whoever owns the preset team.
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"waive"`. |
| `outcome` | `"ok"`, `"violations"` (refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration while it is wrong; else the diagnostics that the waiver adds, such as `waiver.unused`, as `check` gives them. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `changes` | `[{"action": "edited", "file": ".bondstone/profile.yaml", "nodes": [], "view": null}]` when the waiver was added; else empty. |
| `dry-run` | Always `false`. |
| `waiver` | `rule` (its full name), `node`, `file` and `all` (each `null` but the one given; `all` is `true` when given), `until`, `reason` and `drops`, how many violations it drops on the date of the run. `null` when it refused or the configuration is wrong. |
| `refused` | When it refused: `message` and `hint`. Else `null`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "waive",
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
      "file": ".bondstone/profile.yaml",
      "nodes": [],
      "view": null
    }
  ],
  "dry-run": false,
  "waiver": {
    "rule": "section.missing",
    "node": "ADR-001",
    "file": null,
    "all": null,
    "until": "2027-06-30",
    "reason": "Written with the next release",
    "drops": 1
  },
  "refused": null
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
