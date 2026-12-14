---
id: CMD-profile-check
type: command
title: profile check
status: experimental
summary: Checks the configuration alone, the profile and the presets, packs, bridges and adapters it takes, without reading documents or code.
implements: [CAP-configuration, CAP-adapters, CAP-components, CAP-output]
---

## Synopsis

```text
bondstone profile check [--format text|json] [--strict] [--date YYYY-MM-DD] [-C <dir>]
```

Reads `.bondstone/profile.yaml` at the root of the git working tree, the presets it extends, and the packs, bridges and adapters they name, with their types, links, rules, views and templates, into one model, with the severities, locks and waivers of the presets and the profile, and the list of known violations in `.bondstone/known.yaml`, when it exists, whose keys and values it checks. Takes each component from `.bondstone/<kind>s/<name>/` or, when the repository has no copy that fits, from the git sources that the profile and its presets list under `sources`, at the commits that pin them, and then from the library installed beside the engine, and first verifies each one from outside the repository against its pin in `.bondstone/pins.yaml`. It reads a git source only as `bondstone update` fetched it into the repository's git folder. Reports every problem it finds in the configuration, each with its place, what was found and what was expected, among them a rule whose parts do not fit together, such as a hint or a fix with a placeholder that one of its requirements does not give, or a fix that names no command of bondstone, and a view whose parts do not fit together, such as a column, or a link that a tree or a matrix follows, that none of the types it selects could ever have, or a `file` in `.bondstone/` or in a folder `.git`, and two views whose files are the same, also in another case, or one of which lies below the other; a fix may name a command that this engine does not have yet. It warns when packs form groups that no bridge connects, at the severity the presets and the profile give that warning, and without what a waiver drops. When nothing is wrong, says what it loaded.

The profile's `adopted`, when it has one, is the full id of a commit, 40 or 64 lowercase hexadecimal digits. It reads no documents and no code, so it reports no check on waivers and no entry of the list that matches nothing: `check` does, which also says when the repository does not have the commit that `adopted` names. It compares nothing with a base, needs no network and changes no file. Files with CRLF line endings or a byte-order mark give the same result as their copies without, in the repository, in a git source and in the installed library.

## Options

- `--format text|json`: how the result is written. `text`, the default, writes one line per diagnostic and a summary for people; `json` writes one JSON object for programs, as *Machine output* describes. Every command that reports takes this option with this meaning. `sarif` is an option of `check` alone: given here, the command line cannot be parsed, and the message names `--format text|json`.
- `--strict`: a warning fails the run as an error does, and the exit status is 1. Without it, warnings fail nothing. An info never fails. The same option as for `check`.
- `--date YYYY-MM-DD`: the date of the run, which decides whether a waiver has expired; a waiver holds up to and including its `until`. Without it, today's date in UTC counts, whatever the time zone of the machine. The same option as for `check`.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`. Without it, the current folder counts.

## Exit codes

- `0`: the configuration is valid. Warnings, such as `config.unconnected`, do not change that without `--strict`, and infos never do.
- `1`: with `--strict` only: a warning was listed.
- `2`: the configuration is wrong: at least one `config.invalid` error, such as a git source, or a component from a git source or the installed library, that is not pinned, or a `config.unconnected` that the presets or the profile raise to `error`.
- `3`: the command could not run: the command line cannot be parsed, `--date` is not a valid date, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, or a pinned component is not installed or fetched as it is pinned.

When several hold, the highest number wins.

## Examples

Check the configuration after editing a pack:

```text
$ bondstone profile check
.bondstone/packs/adr/pack.yaml:14:5: error config.invalid: unknown key "descripton" in the type adr; expected one of description, id, path, fields, sections, traits Hint: Correct the key to one of those expected, or remove it.
1 error, 0 warnings
```

A rule whose hint uses a value that its requirement does not give, and a fix that names no command:

```text
$ bondstone profile check
.bondstone/profile.yaml:24:11: error config.invalid: the hint of profile/implemented uses {target}, which only a link requirement with all gives; expected no placeholders but {node}, {document}, {file}, {status} and {link} Hint: Remove the placeholder, or change the requirement to one that gives it.
.bondstone/profile.yaml:25:10: error config.invalid: fix of the rule profile/implemented is "bondstone activate {node}", which names no command of bondstone; expected one of check, gen, profile check, init, new, status, supersede, context, rules, explain, graph, packs, pack test, report Hint: Name a bondstone command in the fix, or remove the fix and say in the hint what to do.
2 errors, 0 warnings
```

A view with a column that none of the types it selects could ever have, which would always be empty:

```text
$ bondstone profile check
.bondstone/profile.yaml:11:26: error config.invalid: "code" in "columns" in the view profile/decisions is a column that none of the type adr has as a field, a link from it or an inverse of a link to it; expected a column that one of them has Hint: Name only columns, links and inverses that the types the view selects have, or select the types that have them; otherwise the view is always empty there.
1 error, 0 warnings
```

A valid configuration says what it loaded:

```text
$ bondstone profile check
Configuration is valid: 2 presets, 5 packs, 7 bridges, 1 adapter, 7 types, 9 links, 27 rules, 12 views.
0 errors, 0 warnings
```

A component of the installed library that changed since it was pinned stops the command before anything else is reported:

```text
$ bondstone profile check
bondstone: pack adr 1.0.0 in the installed library differs from its pin
Hint: Install the library that holds the pinned versions, or, if the user agrees to move the pins, run bondstone update.
```

So does a git source that was never fetched into this clone, as in a new clone or in CI:

```text
$ bondstone profile check
bondstone: source https://example.com/team.git@v1 is pinned at 3f9c2a71b0de but not fetched
Hint: Run bondstone update --restore, which fetches what is pinned and moves no pin, or, if the user agrees to move the pins, bondstone update.
```

Packs that no bridge connects are a warning, and the exit status stays 0:

```text
$ bondstone profile check
.bondstone/profile.yaml:3:1: warn config.unconnected: the packs form groups that no bridge connects: [adr], [cli] Hint: Add a bridge that connects these packs, or remove the packs that this repository does not need.
Configuration is valid: 0 presets, 2 packs, 0 bridges, 0 adapters, 2 types, 1 link, 3 rules, 2 views.
0 errors, 1 warning
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"profile check"`. |
| `outcome` | `"ok"`, `"violations"` (with `--strict` only), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | A list, in the order of the text output, sorted by file, line, column, rule and message. Each has `rule` (such as `"config.invalid"`), `severity` (`"error"`, `"warn"` or `"info"`), `file` (relative to the root of the repository, with `/`), `line` and `column` (from 1, or `null` when the place has no line), `message`, `hint` (never empty), `fix`, `node` and `detail` (always `null` for this command, whose problems lie on no node). |
| `summary` | The counts `errors`, `warnings` and `infos`. |
| `loaded` | Only when there is no error: the counts `presets`, `packs`, `bridges`, `adapters`, `types`, `links`, `rules` and `views`, the types and views of adapters, the rules of presets and the profile's own rules and views included. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. `diagnostics` is then empty. |

```json
{
  "version": 1,
  "command": "profile check",
  "outcome": "configuration",
  "diagnostics": [
    {
      "rule": "config.invalid",
      "severity": "error",
      "file": ".bondstone/packs/adr/pack.yaml",
      "line": 14,
      "column": 5,
      "message": "unknown key \"descripton\" in the type adr; expected one of description, id, path, fields, sections, traits",
      "hint": "Correct the key to one of those expected, or remove it.",
      "fix": null,
      "node": null,
      "detail": null
    }
  ],
  "summary": {
    "errors": 1,
    "warnings": 0,
    "infos": 0
  }
}
```

The object is indented by two spaces, with its keys in the order of the table. When the command cannot run, `diagnostics` is empty, `summary` counts nothing, and `error` says why:

```json
{
  "version": 1,
  "command": "profile check",
  "outcome": "environment",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "error": {
    "message": "missing .bondstone/profile.yaml at the root of the repository",
    "hint": "Create .bondstone/profile.yaml at the root of the repository, with at least engine, such as engine: ^1.0, and target, the name of the target branch."
  }
}
```

When the command line cannot be parsed, nothing is written to standard output, since the format that was asked for is not known; the message goes to standard error:

```text
$ bondstone profile check --frmat json
bondstone: unknown option "--frmat" for "profile check"
Hint: profile check takes --format text|json, --strict, --date YYYY-MM-DD and -C <dir>.
```
