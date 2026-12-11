# Contract: what the commands say about exemptions

The references `docs/cli/CMD-check.md`, `CMD-pack-test.md` and `CMD-rules.md` already say this build's output; this file lists where the code must follow them and fixes what they leave open. Where a text here differs from an example of a reference, the build updates the example, so that the reference matches the code.

## `check` (CMD-check, REQ-EXM-006)

```text
bondstone check [--base[=<rev>] [--trailer <trailer>]... [--no-exemptions]] [--format text|json] [--strict] [--date YYYY-MM-DD] [-C <dir>]
```

- `--trailer <trailer>`: repeatable; `<trailer>` is `<key>:` followed by a space and a value, or by nothing, where `<key>` is letters, digits and `-` and starts with a letter. Its value is checked as a commit's trailer is (REQ-EXM-002): a malformed one is reported, not refused.
- `--no-exemptions`: reads no trailer, exempts nothing, reports no `exemption.malformed`.

### Command lines that cannot be parsed

Each writes to standard error, as every such command line does, `bondstone: <message>` and `Hint: <hint>`, writes nothing to standard output, and ends with exit status 3.

| Command line | Message |
| --- | --- |
| `--trailer` without `--base` | `the option --trailer of "check" needs --base` |
| `--no-exemptions` without `--base` | `the option --no-exemptions of "check" needs --base` |
| both together | `the options --trailer and --no-exemptions of "check" exclude each other` |
| `--trailer none` | `"none" is no trailer for --trailer; write it as <key>: <value>` |

When several hold, the first of the table is reported. The hint is that of `check`, which now names the two options:

```text
check takes --base[=<rev>], --trailer <key>: <value> and --no-exemptions with --base, --format text|json, --strict, --date YYYY-MM-DD and -C <dir>.
```

### Text

An exempted violation keeps its place and becomes `info`; ` Exempted: ` and its trailers stand between its message and ` Hint: ` (REQ-OUT-001):

```text
docs/capabilities/CAP-habits.md: info starter/living-specs-updated: CAP-habits is traced from code that changed in src/habits.py, and did not change Exempted: Spec-Impact: none (rename) (commit 1a2b3c4d5e6f); Spec-Impact: none (reformat) (next commit) Hint: …
```

A malformed trailer is written on the change, before every line that has a file:

```text
change: error exemption.malformed: the trailer "Spec-Impact: [] rename" of commit 1a2b3c4d5e6f names no node in its brackets Hint: …
```

The summary counts errors and warnings, as before; an exempted violation is in neither.

### JSON

Every diagnostic gains `suppressed` and `exemptions`, after `files`; `version` stays 1, since fields are only added:

```json
{
  "rule": "starter/living-specs-updated",
  "severity": "info",
  "file": "docs/capabilities/CAP-habits.md",
  "line": null,
  "column": null,
  "message": "CAP-habits is traced from code that changed in src/habits.py, and did not change",
  "hint": "…",
  "fix": null,
  "node": "CAP-habits",
  "detail": null,
  "files": ["src/habits.py"],
  "suppressed": "exempted",
  "exemptions": [
    {"commit": "<full id>", "trailer": "Spec-Impact: none (rename)", "nodes": [], "reason": "none (rename)"},
    {"commit": null, "trailer": "Spec-Impact: none (reformat)", "nodes": [], "reason": "none (reformat)"}
  ]
}
```

- `suppressed` and `exemptions` are `null` for every diagnostic that no trailer exempts, `exemption.malformed` included.
- `exemptions` lists each trailer once: a commit before those that descend from it, otherwise by id, the given ones last in the order given.
- `nodes` is the ids in brackets as written, in their order; `[]` without brackets. `reason` is the text after the brackets, or the whole value without them, trimmed.

## `pack test` (CMD-pack-test, REQ-FXT-005, REQ-FXT-007)

No option changes. No fixture is skipped for its trailers: a fixture with a base is checked with its `message` as that of its one commit.

- An entry of `expect` with `suppressed: exempted` pairs only with an exempted diagnostic of the same rule, node or file, severity (always `info`) and detail; an exempted diagnostic pairs with no entry without it. `suppressed: known` pairs with nothing.
- `unexpected` diagnostics carry `suppressed` and `exemptions` as `check` writes them.
- `result` is `"pass"` or `"fail"`; `reason` is always `null`, and `tested.skipped` 0. Both stay in the shape.

```text
$ bondstone pack test library/presets/starter
pass  preset starter  exempted
pass  preset starter  passes
pass  preset starter  spec-forgotten
3 fixtures: 3 passed, 0 failed, 0 skipped
```

## `rules` (CMD-rules)

`exemption.malformed` is listed among the built-in checks, `error`, `default`, in the order of ids; the count becomes `47 rules: 4 of components and the profile, 43 built-in checks` on this repository. `explain exemption.malformed` gives its explanation ([diagnostics.md](diagnostics.md)). Neither command changes; both read `diag.Checks`.
