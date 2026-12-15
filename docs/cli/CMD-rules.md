---
id: CMD-rules
type: command
title: rules
status: experimental
summary: Lists every rule and built-in check with its kind, its effective severity, the layer that set it and its lock.
implements: [CAP-rules, CAP-configuration, CAP-components, CAP-output]
---

## Synopsis

```text
bondstone rules [--format text|json] [-C <dir>]
```

First checks the configuration as `bondstone profile check` does, and stops there when it is wrong. Otherwise lists every rule of the packs, bridges and presets in use and of the profile, and every built-in check, one line each, sorted by full name: its kind (`node`, `exists`, `diff` or `built-in`), its effective severity, the layer that set it (`default`, `preset <name>` or `profile`), when it is locked, who locked it and at which severity, and `never known` when its violations may never be recorded as known violations: a diff rule, a check on the configuration, history, exemptions, views, waivers or the list itself, or a rule declared or locked with `known: false`. A built-in check whose default severity depends on the node, such as `document.placeholder`, shows `varies` until a preset or the profile sets it.

It is for finding out how strict a repository is and why, before changing a severity or asking for a waiver. It reads no document and no code, compares nothing with a base, needs no network and changes no file. Files with CRLF line endings or a byte-order mark give the same result as their copies without.

## Options

- `--format text|json`: how the result is written. `text`, the default, writes one line per rule for people; `json` writes one JSON object for programs, as *Machine output* describes. The same option as for every command that reports.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`. Without it, the current folder counts.

## Exit codes

- `0`: the list was written.
- `2`: the configuration is wrong: at least one `config.invalid` error, which is reported instead of the list.
- `3`: the command could not run: the command line cannot be parsed, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, or a pinned component is not installed or fetched as it is pinned.

## Examples

See every rule of a repository that extends a preset `team`:

```text
$ bondstone rules
adr/alternatives              node      error   preset team
code.empty-region             built-in  warn    default
code.uncovered                built-in  varies  default
config.invalid                built-in  error   default      locked by the engine  never known
config.unconnected            built-in  warn    default
document.placeholder          built-in  varies  default
exemption.malformed           built-in  error   default                            never known
history.deleted               built-in  warn    default                            never known
history.immutable             built-in  error   default                            never known
history.new-status            built-in  error   default                            never known
history.step                  built-in  error   default                            never known
history.unreadable-base       built-in  info    default                            never known
known.added                   built-in  error   default                            never known
known.unmatched               built-in  warn    default                            never known
link.broken                   built-in  error   default      locked by team at error
profile/dated                 node      warn    default
section.missing               built-in  error   default
starter/living-specs-updated  diff      error   default                            never known
view.stale                    built-in  error   default                            never known
...
54 rules: 4 of components and the profile, 50 built-in checks
```

The columns are separated by at least two spaces and aligned; the `...` stands for the lines left out here.

A wrong configuration lists nothing:

```text
$ bondstone rules
.bondstone/profile.yaml:9:1: error config.invalid: unknown key "rule" in the profile; expected one of engine, target, extends, packs, bridges, adapters, sources, managed, not-documents, code, roles, rules, views, severities, waivers, adopted Hint: Correct the key to one of those expected, or remove it.
1 error, 0 warnings
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"rules"`. |
| `outcome` | `"ok"`, `"configuration"` or `"environment"`, matching the exit statuses 0, 2 and 3. |
| `diagnostics` | The problems of the configuration, as `profile check` gives them; an empty list when it is valid. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `rules` | Only when the configuration is valid: a list in the order of the text output. Each has `name` (the full name), `kind` (`"node"`, `"exists"`, `"diff"` or `"built-in"`), `component` (the component that declares it, `"profile"`, or `null` for a built-in check), `description` (for a built-in check, when it fires), `severity` (the effective severity, or `null` for `varies`), `default` (the default severity, or `null` when it depends on the node), `set-by` (`{"layer": "default"}`, `{"layer": "preset", "preset": "<name>"}` or `{"layer": "profile"}`) `locked` (`null`, or `{"by": "<preset>", "severity": "<severity>"}`, with `"by"` `"declaration"` for a rule locked where it is declared and `"engine"` for `config.invalid`) and `known` (`true` when its violations may be recorded as known violations, `false` when they may never be). |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "rules",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "rules": [
    {
      "name": "adr/alternatives",
      "kind": "node",
      "component": "adr",
      "description": "An accepted decision records the alternatives it did not take and why, so that a later reader does not reopen them without new reasons.",
      "severity": "error",
      "default": "warn",
      "set-by": {
        "layer": "preset",
        "preset": "team"
      },
      "locked": null,
      "known": true
    }
  ]
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
