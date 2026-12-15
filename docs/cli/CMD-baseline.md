---
id: CMD-baseline
type: command
title: baseline
status: experimental
summary: Records the known violations of the repository, prunes those that match nothing, or records the commit at which the repository adopted bondstone.
implements: [CAP-adoption, CAP-output]
---
## Synopsis

```text
bondstone baseline [--prune | --adopted=<rev>] [--date YYYY-MM-DD] [--format text|json] [-C <dir>]
```

Without an option, records the known violations: checks the repository as `bondstone check` does without a base, and writes `.bondstone/known.yaml` with one entry for each error and warning that may be known and that no waiver drops, so that the list holds exactly the violations of this run, those that are fixed no longer and those that are new as well. An entry names the rule, the node the violation lies on, or its file when it lies on no node, and its detail, such as the missing section or the target of a broken link, and no line, so that an edit elsewhere keeps it. Violations of diff rules, of the checks on the configuration, history, exemptions, views, waivers and the list itself, and of rules that refuse to be known are never recorded: they are listed as `check` writes them, and counted as not recorded. It says how many entries it wrote, how many of them the list did not hold before, and how many errors and warnings it could not record. When nothing is left to record, it deletes the file.

With `--prune`, it removes from the list every entry that matches nothing, as `check` reports it with `known.unmatched`, keeps every other byte of the file, and adds no entry: the fix that `check` offers for `known.unmatched`. With `--adopted=<rev>`, it writes the full id of that commit as `adopted` in `.bondstone/profile.yaml`, the commit at which the repository adopted bondstone, which must be one of the target branch, recorded after the change that adopted bondstone was merged, and keeps every other byte of the profile.

`bondstone check --base` lets the list grow only in the change that adopts bondstone, for a rule or a component that the change newly adopts, on nodes and files that the base has, or in a commit with the trailer `Known-Violations-Reset: <reason>`. Record known violations only when the user decided to, never to make a check pass; no fix runs it but `--prune`. A file that it writes over keeps its line endings and its byte-order mark; a new file has LF line endings. It needs no network.

## Options

- `--prune`: remove the entries that match nothing, and add none. Not together with `--adopted`.
- `--adopted=<rev>`: record the commit that `<rev>` names, any revision that git reads, as the adoption commit. The value goes after `=`. Not together with `--prune`.
- `--date YYYY-MM-DD`: the date of the run, which decides whether a waiver has expired, and so which violations it drops. Without it, today's date in UTC. The same option as for `check`.
- `--format text|json`: how the result is written, `text` by default; `json` as *Machine output* describes. The same option as for `check`.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`.

A command line that cannot be parsed, such as one with `--prune` and `--adopted`, or with `--adopted` without `=<value>`, writes the message and `Hint: baseline takes --prune or --adopted=<rev>, --date YYYY-MM-DD, --format text|json and -C <dir>.` to standard error.

`--adopted` is refused, with the summary on standard output and, on standard error, `bondstone baseline: ` with one of these, and its hint:

| Refused because | Message | Hint |
| --- | --- | --- |
| the revision names no commit | `<rev> names no commit of this repository` | `Name a commit of the target branch <target>, such as --adopted=HEAD on <target>.` |
| neither copy of the target branch reaches it | `<first 12 digits> is no commit of the target branch <target>` | `Record a commit that <target> reaches, after the change that adopted bondstone was merged into it.` |
| the commit holds no profile | `<first 12 digits> holds no .bondstone/profile.yaml` | `Record the commit that added the profile to <target>, or a later one.` |

## Exit codes

- `0`: the list was written, pruned, or left as it was because nothing changed, or the adoption commit was recorded.
- `1`: the list was written, and an error that may not be known is left, as `check` would report it; or `--adopted` was refused and the profile is as it was: the revision names no commit, the commit is no commit of the target branch, or it holds no `.bondstone/profile.yaml`.
- `2`: the configuration is wrong, as `profile check` reports it. No file changed.
- `3`: the command could not run: the command line cannot be parsed, as when `--prune` and `--adopted` are given together or `--adopted` has no value; `--date` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, a pinned component is not installed or fetched as it is pinned, or a file cannot be written. No file changed.

## Examples

Record what an old repository breaks, when the user decided to adopt the rules with known violations:

```text
$ bondstone baseline
docs/adr/README.md: error view.stale: docs/adr/README.md is not what the view adr/decision-log makes of the documents now Hint: Run bondstone gen, which writes the view again from the documents and the configuration; never edit a generated file by hand. Fix: bondstone gen
created .bondstone/known.yaml
Recorded 3 known violations, 3 of them new; 1 error and 0 warnings could not be recorded.
1 error, 0 warnings
```

What it wrote:

```yaml
# Written by bondstone baseline. Do not edit: run bondstone baseline.
known:
  - rule: adr/alternatives
    node: ADR-002
    detail: Alternatives
  - rule: link.broken
    node: CAP-habits
    detail: ADR-009
  - rule: section.missing
    node: ADR-001
    detail: Consequences
```

Remove the entries of the problems that were fixed:

```text
$ bondstone baseline --prune
edited .bondstone/known.yaml
Removed 1 known violation that matches nothing; 2 are left.
0 errors, 0 warnings
```

Record the adoption commit once the change that adopted bondstone is merged:

```text
$ git switch main && git pull
$ bondstone baseline --adopted=HEAD
edited .bondstone/profile.yaml
Recorded the adoption commit 3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d in .bondstone/profile.yaml.
0 errors, 0 warnings
```

A commit of another branch is refused:

```text
$ bondstone baseline --adopted=feature
0 errors, 0 warnings
bondstone baseline: 9a8b7c6d5e4f is no commit of the target branch main
Hint: Record a commit that main reaches, after the change that adopted bondstone was merged into it.
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"baseline"`. |
| `outcome` | `"ok"`, `"violations"` (an error left that may not be known, or refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration while it is wrong; else, when it records, the errors and warnings that could not be recorded, as `check` gives them; else empty. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `changes` | One entry per file it wrote, `{"action": "created" \| "edited" \| "deleted", "file": ".bondstone/known.yaml" \| ".bondstone/profile.yaml", "nodes": [], "view": null}`; empty when it changed nothing. |
| `known` | When it records or prunes: `written` (the entries the list holds now), `new` (those of them it did not hold before), `removed` (those it no longer holds), `unrecorded` (the counts `errors` and `warnings` that could not be recorded; both 0 with `--prune`). `null` with `--adopted`. |
| `adopted` | With `--adopted`, when it was recorded: `commit`, the full id. Else `null`. |
| `refused` | When `--adopted` was refused: `message` and `hint`. Else `null`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "baseline",
  "outcome": "violations",
  "diagnostics": [
    {
      "rule": "view.stale",
      "severity": "error",
      "file": "docs/adr/README.md",
      "line": null,
      "column": null,
      "message": "docs/adr/README.md is not what the view adr/decision-log makes of the documents now",
      "hint": "Run bondstone gen, which writes the view again from the documents and the configuration; never edit a generated file by hand.",
      "fix": [
        "bondstone",
        "gen"
      ],
      "node": null,
      "detail": "adr/decision-log",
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
  "changes": [
    {
      "action": "created",
      "file": ".bondstone/known.yaml",
      "nodes": [],
      "view": null
    }
  ],
  "known": {
    "written": 3,
    "new": 3,
    "removed": 0,
    "unrecorded": {
      "errors": 1,
      "warnings": 0
    }
  },
  "adopted": null,
  "refused": null
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
