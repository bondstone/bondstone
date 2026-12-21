# Contract: what the commands say about views

The references `docs/cli/CMD-gen.md`, `CMD-check.md`, `CMD-pack-test.md` and `CMD-rules.md` already say this build's output; this file lists where the code must follow them and fixes what they leave open. Where a text here differs from an example of a reference, the build updates the example, so that the reference matches the code. The texts of the diagnostics are in [diagnostics.md](diagnostics.md).

## `gen` (CMD-gen, REQ-VEW-011, REQ-VEW-012)

```text
bondstone gen [--format text|json] [-C <dir>]
```

No other option: `--strict`, `--date` and `--base` are unknown options of `gen`. Waivers are judged by today's date in UTC.

### Command lines that cannot be parsed

As for every command: `bondstone: <message>` and `Hint: <hint>` on standard error, nothing on standard output, exit status 3. The hint of `gen`:

```text
gen takes --format text|json and -C <dir>.
```

The hint of a command line that names no known command lists `gen`:

```text
The commands are: check, profile check, gen, rules, explain, pack test, packs, update.
```

### Text

1. One line per file written or deleted, ordered as [diagnostics.md](diagnostics.md) says.
2. The diagnostics, as REQ-OUT-001 writes them: the configuration's while it is wrong; else `view.blocked` and the `view.missing` of a file that `.gitignore` ignores, at their effective severities and without what a waiver drops.
3. `Views: <n> written, <n> deleted, <n> unchanged, <n> not written.`, but while the configuration is wrong.
4. `<n> errors, <n> warnings`, as every command that reports writes it.

No `Checked` line: `gen` reports nothing about the documents.

### JSON

The keys of REQ-OUT-002, `command` `"gen"`, then `changes` and `views`, in that order, as the table of CMD-gen's *Machine output* gives them. `changes` is `[]` and `views` `null` while the configuration is wrong. No `loaded`, `checked` or `base`.

### Exit status

From the diagnostics, as for `check`: 2 with a configuration error, else 1 with an error, else 0. 3 when a view's file cannot be written or deleted, with the message `the file <file> of the view <view> cannot be written: <error>` or `the file <file> cannot be deleted: <error>` and the hint `Make sure that the folder of <file> can be written, and run bondstone gen again.`

## `check` (CMD-check, REQ-DOC-001, REQ-VEW-008 to REQ-VEW-010)

- The checks of views run after the rules, on the working tree, with and without `--base`; their diagnostics are sorted with every other.
- `view.missing`, `view.stale` and `view.orphan` offer `["bondstone", "gen"]` as `fix`, in text ` Fix: bondstone gen`; a missing view whose file `.gitignore` ignores and `view.blocked` offer none.
- `Checked <n> documents and <m> items.` counts no generated file.

## `pack test` (CMD-pack-test, REQ-FXT-003)

- `fixture.yaml` takes `gen`, a boolean, as it already reads it; without it, the views of each state are written before that state is committed.
- A view that cannot be written makes the fixture fail as a fixture whose check cannot run does: a `config.invalid` error at its head profile, `the views of the fixture <name> cannot be written: <message>`, with the hint of the environment error.

## `rules` (CMD-rules)

The four checks of views are listed among the built-in checks, each `built-in  error  default`, and the last line counts them: `51 rules: 4 of components and the profile, 47 built-in checks` for this repository.

## `explain` (CMD-explain)

`explain view.missing`, `view.stale`, `view.orphan` and `view.blocked` write the explanations of [diagnostics.md](diagnostics.md). A rule whose fix names `bondstone gen` no longer says that its fix is not offered yet.
