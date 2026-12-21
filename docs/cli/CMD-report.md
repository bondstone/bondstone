---
id: CMD-report
type: command
title: report
status: experimental
summary: Counts nodes by type and status, code coverage, waivers by state, known violations and used exemptions, and never fails because of what it counts.
implements: [CAP-report, CAP-output]
---
## Synopsis

```text
bondstone report [--base[=<rev>] [--trailer <trailer>]... [--no-exemptions]] [--days <n>] [--date YYYY-MM-DD] [--format text|json] [-C <dir>]
```

Says how the repository stands, rather than whether it passes. First checks the configuration as `bondstone profile check` does, and stops there when it is wrong. Otherwise reads the documents, the files of other tools and the code tags as `bondstone check` does, runs the same checks, and counts, in this order: the nodes of each type in use, by status in the order of its lifecycle; for each type whose nodes code may be tagged for, the nodes whose status needs code and how many a tag that covers code names, in percent, rounded down; the waivers of the profile that hold on the date of the run, among them those that drop nothing and those that expire within 30 days, or `--days`, each listed, then those that expired and those that are invalid; the entries of the list of known violations, those that a violation matches, by rule, and those that match nothing; and, with `--base`, the violations that commit trailers exempt, by the key of the trailer and by commit.

It lists no violation and never fails because of what it counts: a run with errors, expired waivers and entries that match nothing ends with exit status 0. It changes no file and needs no network. Files with CRLF line endings or a byte-order mark give the same counts as their copies without.

## Options

- `--base[=<rev>]`: also count the exemptions of the change since a base, found and read as `bondstone check --base` finds and reads it. The value goes after `=`. The same option as for `check`.
- `--trailer <trailer>`: with `--base` only, a trailer that the next commit will carry, as for `check`.
- `--no-exemptions`: with `--base` only, read no commit trailer, so no exemption is counted. Not together with `--trailer`. The same option as for `check`.
- `--days <n>`: list the waivers that expire within `n` days after the date of the run, a whole number from 0; 30 by default. Any other value writes `bondstone: --days takes a number of days, and was given "<value>"` and `Hint: report takes --base[=<rev>], --trailer <key>: <value> and --no-exemptions with --base, --days <n>, --date YYYY-MM-DD, --format text|json and -C <dir>.` to standard error, with exit status 3.
- `--date YYYY-MM-DD`: the date of the run, which decides whether a waiver has expired and which expire within `--days`. Without it, today's date in UTC. The same option as for `check`.
- `--format text|json`: how the result is written, `text` by default; `json` as *Machine output* describes. The same option as for `check`.
- `-C <dir>`: run as if bondstone had started in `<dir>`. The same option as for every command.

## Exit codes

- `0`: the counts were written, whatever they are.
- `2`: the configuration is wrong: at least one `config.invalid` error, which is reported instead of the counts.
- `3`: the command could not run: the command line cannot be parsed, as when `--days` is no whole number from 0 or `--trailer` is given without `--base`; `--date` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, or a pinned component is not installed or fetched as it is pinned; or, with `--base`, the repository has no commit, the revision names no commit, the target branch has no copy to compare with, or HEAD and the base have no commit in common.

A section with nothing to count keeps its heading, as `Nodes: none`, `Code coverage: none`, `Waivers: none` or `Known violations: none`, and with `--base` and no exempted violation it says `Exemptions: 0 violations exempted`. A type without a lifecycle is counted without statuses, and a type where no node needs code without a percent. With `--base`, the line `Compared with <ref> at <commit>.` comes first, as for `check`.

## Examples

See how a repository stands before a release:

```text
$ bondstone report --date 2027-01-01
Nodes:
  adr/adr: 4 (proposed 1, accepted 2, rejected 0, deprecated 0, superseded 1)
  capability/capability: 1 (draft 0, active 1, deprecated 0)
  capability/requirement: 3 (planned 1, active 2, removed 0)
Code coverage:
  capability/requirement: 1 of 2 that need code tagged, 50%
Waivers: 2 holding, 1 of them dropping nothing, 1 expiring within 30 days; 1 expired; 1 invalid
  section.missing on node ADR-002 until 2027-01-10
Known violations: 3 entries, 2 matched, 1 matching nothing
  adr/alternatives: 1
  link.broken: 1
Exemptions: none counted without --base
```

Count the exemptions of a change, and the waivers that expire within a quarter:

```text
$ bondstone report --base --days 90
...
Waivers: 2 holding, 0 of them dropping nothing, 2 expiring within 90 days; 0 expired; 0 invalid
  section.missing on node ADR-002 until 2027-01-10
  link.broken on everything until 2027-03-01
...
Exemptions: 1 violation exempted
  Spec-Impact: 1, by commits 5d41402abc4b, 7e2f1c9a0b3d
```

The `...` stands for the lines left out here.

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"report"`. |
| `outcome` | `"ok"`, `"configuration"` or `"environment"`, matching the exit statuses 0, 2 and 3. |
| `diagnostics` | The problems of the configuration, as `profile check` gives them; an empty list when it is valid. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `base` | With `--base`, `ref` and `commit`, as for `check`; else `null`. |
| `report` | Only when the configuration is valid. `nodes`: a list of `{"type", "count", "statuses"}`, where `statuses` is a list of `{"status", "count"}` in the order of the lifecycle, or `null` for a type without one. `coverage`: a list of `{"type", "needs-code", "tagged", "percent"}`, `percent` being `null` when no node needs code. `waivers`: `holding`, `unused`, `expiring` (a list of `{"rule", "node", "file", "all", "until"}`), `days`, `expired` and `invalid`. `known`: `entries`, `matched`, `unmatched` and `rules`, a list of `{"rule", "count"}` of the matched ones. `exemptions`: with `--base`, a list of `{"key", "count", "commits"}`, `commits` holding full ids and `null` for the next commit; without `--base`, `null`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "report",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "base": null,
  "report": {
    "nodes": [
      {
        "type": "capability/requirement",
        "count": 3,
        "statuses": [
          {
            "status": "planned",
            "count": 1
          },
          {
            "status": "active",
            "count": 2
          },
          {
            "status": "removed",
            "count": 0
          }
        ]
      }
    ],
    "coverage": [
      {
        "type": "capability/requirement",
        "needs-code": 2,
        "tagged": 1,
        "percent": 50
      }
    ],
    "waivers": {
      "holding": 2,
      "unused": 1,
      "expiring": [
        {
          "rule": "section.missing",
          "node": "ADR-002",
          "file": null,
          "all": null,
          "until": "2027-01-10"
        }
      ],
      "days": 30,
      "expired": 1,
      "invalid": 1
    },
    "known": {
      "entries": 3,
      "matched": 2,
      "unmatched": 1,
      "rules": [
        {
          "rule": "adr/alternatives",
          "count": 1
        },
        {
          "rule": "link.broken",
          "count": 1
        }
      ]
    },
    "exemptions": null
  }
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
