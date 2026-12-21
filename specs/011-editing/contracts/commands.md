# Contract: the editing commands

The synopsis, options, exit codes, examples and JSON of each command are in its reference: [CMD-new](../../../docs/cli/CMD-new.md), [CMD-status](../../../docs/cli/CMD-status.md), [CMD-supersede](../../../docs/cli/CMD-supersede.md) and [CMD-waive](../../../docs/cli/CMD-waive.md). This file fixes only what they and the requirements leave open. The texts of refusals are in [refusals.md](refusals.md).

## Command line

| Command | Arguments | Options of its own | Shared |
| --- | --- | --- | --- |
| `new` | `<type> <title>` | `--status`, `--owner`, `--set` (repeated), `--dry-run` | `--date`, `--format`, `-C` |
| `status` | `<id> <status>` | none | `--date`, `--format`, `-C` |
| `supersede` | `<id> <title>` | `--status`, `--owner`, `--set` (repeated) | `--date`, `--format`, `-C` |
| `waive` | `<rule>` | `--node`, `--file`, `--all`, `--until`, `--reason` | `--date`, `--format`, `-C` |

Options may come before, between or after the arguments, as for `update`. Another number of arguments, an unknown option, a `--date` or `--until` that is not `YYYY-MM-DD`, and `--format` other than `text` or `json` cannot be parsed: exit 3, nothing on standard output, and on standard error `bondstone <command>: <what>` with the hint of the command:

| Command | Hint of a command line that cannot be parsed |
| --- | --- |
| `new` | `new takes <type> <title>, --status <status>, --owner <name>, --set <key>=<value>..., --dry-run, --date YYYY-MM-DD, --format text\|json and -C <dir>.` |
| `status` | `status takes <id> <status>, --date YYYY-MM-DD, --format text\|json and -C <dir>.` |
| `supersede` | `supersede takes <id> <title>, --status <status>, --owner <name>, --set <key>=<value>..., --date YYYY-MM-DD, --format text\|json and -C <dir>.` |
| `waive` | `waive takes <rule>, --node <id>, --file <path> or --all, --until YYYY-MM-DD, --reason <text>, --date YYYY-MM-DD, --format text\|json and -C <dir>.` |

The hint of a command that is unknown, or of no command, lists `check, profile check, gen, new, status, supersede, waive, rules, explain, pack test, packs, update`.

A `--set` without `=`, a key given to `--set` that is empty, and a value that holds a line break or another control character are no parse errors: they are refused (exit 1), as [refusals.md](refusals.md) says, as are an empty title and an empty reason.

## The order of the work

1. Load the configuration and verify the pins, as every command does; an environment error ends the run (exit 3).
2. Check the repository as `check` does without a base. A configuration error: report the problems only, as `profile check` does, with `changes` `[]` and the command's fields `null` (exit 2).
3. Plan the edit; a refusal ends the run (exit 1).
4. Check the repository with the plan in memory, find the views it made stale, check again with those views, and compare the errors (research R5, R6).
5. Errors added: refuse (exit 1). Otherwise, without `--dry-run`, write created files, edited files, then views; a file that cannot be written is an environment error (exit 3), and what was written stays.
6. Report.

## Text

On standard output, in this order:

1. `created <file> (<id>)`, then `edited <file> (<id>, <id>)` or `edited <file>` for the profile, then `wrote <file> (view <view>)`; each group in the order of the paths, compared by bytes. With `--dry-run`: `would create`, `would edit`, `would write`.
2. The command's line:
   - `new`: `New <id> (<component>/<type>) in <file>, <status>; <n> placeholders to fill in.`, with `placeholder` for 1. A type without a lifecycle writes `New <id> (<component>/<type>) in <file>; <n> placeholders to fill in.`
   - `status`: `<id>: <from> -> <to>`, with `none` for a status that was not written and has no default; `<id> is <status> already.` when nothing changed.
   - `supersede`: `Superseded <old> by <new> in <file>; moved <n> links, kept <m>.` (`link` for 1), then one line per link kept, `kept <link> of <node> in <file>: <reason>`, in the order of the nodes' ids.
   - `waive`: `Waived <rule> on node <id> until <date>; it drops <n> violations now.`, with `file <path>` or `everything` in place of `node <id>`, and `violation` for 1.
3. The diagnostics that the edit adds, as `check` writes them (REQ-OUT-001).
4. The summary line, `<n> errors, <n> warnings`, as `check` writes it.

A refusal writes only 3 and 4 on standard output, and on standard error `bondstone <command>: <message>` and `Hint: <hint>`.

## JSON

One object, keys in this order; those of other commands are left out:

| Key | `new` | `status` | `supersede` | `waive` |
| --- | --- | --- | --- | --- |
| `version`, `command`, `outcome`, `diagnostics`, `summary` | yes | yes | yes | yes |
| `changes` | yes | yes | yes | yes |
| `dry-run` | yes | always `false` | always `false` | always `false` |
| `document` | yes | | yes | |
| `status` | | yes | | |
| `superseded`, `moved`, `kept` | | | yes | |
| `waiver` | | | | yes |
| `refused` | yes | yes | yes | yes |
| `error` | only with the outcome `environment` | | | |

Entries of `changes`: `{"action", "file", "nodes", "view"}`; `action` is `"created"`, `"edited"` or `"written"` (with `--dry-run` too: `dry-run` says that nothing was written). Entries of `moved`: `{"node", "file", "link"}`; of `kept`: `{"node", "file", "link", "reason"}`. `status.from` is `null` for a status that was not written and has no default. `document.status` is `null` for a type without a lifecycle and `document.owner` for one that is not owned. In `waiver`, `node`, `file` and `all` are `null` but the one given; `all` is `true` when given.

When nothing changed because the node was in that status already, `changes` is `[]`, `status` is `{"node", "file", "from": <status>, "to": <status>}`, `outcome` `"ok"`.

## What changes in check and explain

- `check`: the fixes `bondstone status …` of rules and of `supersession.status` are offered as `fix` and written as `Fix: …`, as for any fix.
- `explain <rule>`: a fix that names `new`, `status` or `supersede` is shown without `(not offered: …)`, and `fix-offered` is `true`.
- `explain supersession.status` and `explain history.immutable` give the explanations of [refusals.md](refusals.md#explanations).
