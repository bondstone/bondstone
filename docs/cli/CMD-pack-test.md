---
id: CMD-pack-test
type: command
title: pack test
status: experimental
summary: Runs the fixtures of packs, bridges, adapters and presets and says which produce exactly the violations they expect.
implements: [CAP-fixtures, CAP-rules, CAP-history, CAP-exemptions, CAP-views, CAP-output]
---

## Synopsis

```text
bondstone pack test [<folder>...] [--format text|json] [-C <dir>]
```

Runs the fixtures of each component folder given, or, without one, of every pack, bridge, adapter and preset in the repository's own `.bondstone/`. A component folder holds `pack.yaml`, `bridge.yaml`, `adapter.yaml` or `preset.yaml` and lies in a folder `packs`, `bridges`, `adapters` or `presets` to match; the folder above that is the component's source, such as `library/` or `.bondstone/`. Each fixture in the component's `fixtures/` is copied into a new git repository outside the working tree, its views written as `bondstone gen` writes them unless its `fixture.yaml` has `gen: false`, committed, and checked as `bondstone check` does without a base, with the fixture's `date`; components of the source under test need no pin there. A fixture with `base/` commits `base/` first, with its views written by its own configuration, then `head/` with its views and the fixture's `message`, and is checked as `bondstone check --base=<the first commit>` does, with the configuration of `head/`. A fixture passes when its diagnostics, every one that is listed whatever its severity, and the entries of its `expect` pair up one to one. A fixture with `base/` runs the diff rules of its head configuration too, and its `message` is the message of its change's one commit: a trailer in its last paragraph exempts the violations of the diff rules that name its key under `exempt`, which are then listed as info and pair only with an entry with `severity: info` and `suppressed: exempted`, and a malformed one is reported as `exemption.malformed`, as `check` does. A fixture whose `head/` holds `.bondstone/known.yaml` is checked with that list of known violations, and with the one of `base/` at its base: a known violation pairs only with an entry with `severity: info` and `suppressed: known`; since `base/` holds a profile, no fixture adopts bondstone.

It writes nothing in the repository and leaves no folder behind, needs no network, and gives the same result whatever the line endings and byte-order marks of the fixture's files, in `base/` as in `head/`, and whatever the user's git configuration, such as a missing identity, signing, hooks or line-ending conversion.

## Options

- `<folder>...`: the component folders to test, relative to the current folder. Without one, the components of `.bondstone/` at the root of the git working tree.
- `--format text|json`: how the result is written. `text`, the default, writes one line per fixture and a summary for people; `json` writes one JSON object for programs, as *Machine output* describes. The same option as for every command that reports.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. Without it, the current folder counts.

## Exit codes

- `0`: every fixture that ran passed. Components without fixtures fail nothing.
- `1`: at least one fixture failed.
- `2`: a fixture is wrong: a `fixture.yaml` that is missing or invalid, a fixture without `head/`, a `head/` or `base/` without a profile in it, `message` without `base/`, or waivers without `date`. None of that component's fixtures runs then. A fixture whose check cannot run, such as a head profile whose `engine` range does not accept this engine, a pin of a component that the installed library does not hold, or a git source, which a fixture never fetches, is reported as a `config.invalid` error at its `head/.bondstone/profile.yaml`, and listed as neither passed nor failed. So is a fixture whose views cannot be written, with the message `the views of the fixture <name> cannot be written: <message>`.
- `3`: the command could not run: the command line cannot be parsed, a folder given is no component folder, or no folder is given and the current folder is in no git working tree.

When several hold, the highest number wins.

## Examples

Test a pack of the library while changing it:

```text
$ bondstone pack test library/packs/adr
pass  pack adr  accepted-edited
pass  pack adr  alternatives-missing
pass  pack adr  decided-deleted
pass  pack adr  fields-broken
pass  pack adr  passes
pass  pack adr  placeholder-left
pass  pack adr  start-status
pass  pack adr  status-step
pass  pack adr  supersede-passes
pass  pack adr  supersession-broken
10 fixtures: 10 passed, 0 failed, 0 skipped
```

Fixtures with a base run their diff rules, and the trailers of their message exempt what they cover; the fixture `exempted` expects the violation that its trailer `Spec-Impact` exempts, as info:

```text
$ bondstone pack test library/presets/starter
pass  preset starter  exempted
pass  preset starter  passes
pass  preset starter  spec-forgotten
3 fixtures: 3 passed, 0 failed, 0 skipped
```

Test the adapter of the library; a fixture's line names the kind of its component:

```text
$ bondstone pack test library/adapters/speckit
pass  adapter speckit  passes
1 fixture: 1 passed, 0 failed, 0 skipped
```

A folder that is no component folder is refused, and says what a component folder holds, with exit status 3:

```text
$ bondstone pack test docs
bondstone: docs is no component folder: it holds none of pack.yaml, bridge.yaml, adapter.yaml and preset.yaml
Hint: Name a folder that holds pack.yaml, bridge.yaml, adapter.yaml or preset.yaml and lies in a folder packs, bridges, adapters or presets to match.
```

A fixture that fails lists what differed:

```text
$ bondstone pack test
pass  pack notes  passes
fail  pack notes  unsigned
  expected, not reported: {rule: notes/signed, node: NOTE-001, severity: error}
  reported, not expected: docs/notes/NOTE-002.md: error notes/signed: NOTE-002 does not set the field "signer" Hint: Add "signer: <name>" to NOTE-002.
2 fixtures: 1 passed, 1 failed, 0 skipped
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"pack test"`. |
| `outcome` | `"ok"`, `"violations"` (a fixture failed), `"configuration"` (a fixture is wrong) or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of fixtures, as `config.invalid` errors at their places. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `fixtures` | A list in the order of the text output. Each has `component` (`kind`, `name`, and `folder`, relative to the current folder with `/`), `fixture` (its folder's name), `result` (`"pass"` or `"fail"`), `reason` (always `null`, since no fixture is skipped), `missing` (the entries of `expect` that no diagnostic paired with, as written) and `unexpected` (the diagnostics that no entry paired with, in the shape of `diagnostics` as `check` writes them, with the `files` of a violation of a diff rule and the `suppressed` and `exemptions` of an exempted one). A component without fixtures has no entry. |
| `tested` | The counts `passed`, `failed` and `skipped`, the last of them 0. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "pack test",
  "outcome": "violations",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "fixtures": [
    {
      "component": {
        "kind": "pack",
        "name": "notes",
        "folder": ".bondstone/packs/notes"
      },
      "fixture": "unsigned",
      "result": "fail",
      "reason": null,
      "missing": [
        {
          "rule": "notes/signed",
          "node": "NOTE-001",
          "severity": "error"
        }
      ],
      "unexpected": []
    }
  ],
  "tested": {
    "passed": 0,
    "failed": 1,
    "skipped": 0
  }
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
