# Data model: Exemptions

What each package gains. Everything here is in memory; nothing is written to disk.

## repo

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Commit` | new type | `ID` (full id), `Parents` (full ids, as the object lists them), `Message` (the message as stored, a byte-order mark at its start dropped and CRLF read as LF) |
| `ChangeCommits(root, base string) (head string, commits []Commit, *diag.EnvError)` | new func | The id of HEAD, and the commits that HEAD reaches and `base` does not, ancestors first, otherwise by id (R1) |

## trailer (new package)

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Trailer` | type | `Key`, `Value` (as written, continuation lines joined with one space), `Written` (`<key>: <value>`), `Nodes` (the ids in brackets, empty without them), `Reason`, `UTF8` (whether the value is UTF-8) |
| `Read(message string, keys []string) []Trailer` | func | The trailers of the last paragraph whose key, in any case, is one of `keys` |
| `Problems(Trailer, isNode func(string) bool) []string` | func | What makes it malformed: no `]`, no id, an empty id, `<id>` names no node, no reason, not UTF-8; empty when well formed |
| `Given(s string) (Trailer, bool)` | func | A `--trailer` value; false when it is not `<key>: <value>` |

A trailer is **malformed** when `Problems` gives anything; it exempts nothing then. It **names nodes** when `Nodes` is not empty.

## history

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Step(whole *Change, head, parent *repo.Repo) *Change` | new func | A `Change` whose `Files` are those that differ between `parent` and `head`, compared as the whole change compares files, with `HeadRepo`/`BaseRepo` set to them, and the graphs and node kinds of `whole` |

Unchanged: `Changes`, `changedFiles`, `matchNodes`; a step that needs its nodes (a `linked` cause) is `Changes` over the graphs of the commit and its parent.

## code

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `MergeTouched(parents []*File, merge *File) []string` | new func | The ids that a merge touches: lines added against every parent, removals at the same place against every parent (R7). A missing parent file is an empty `File` |

## diag

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Diagnostic.Suppressed` | new field | `"exempted"`, or `""` |
| `Diagnostic.Exemptions` | new field | `[]Exemption`, nil unless exempted |
| `Exemption` | new type | `Commit` (full id, `""` for a trailer given with `--trailer`), `Trailer` (as written), `Nodes` (never nil), `Reason` |
| `ExemptionMalformed` | new const | `"exemption.malformed"`, with its entry in `Checks`: default `error` |

JSON: `suppressed` is `null` or `"exempted"`; `exemptions` is `null` or a list of `{commit, trailer, nodes, reason}`.

## rules

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Exemptions` | new type | What a check against a base reads once: the steps' commits in order, the trailers of each commit and the given ones, keyed by commit; the model, the graph, the whole change and the tags of the working tree |
| `ReadExemptions(r, m, g, tagged, change, base, given) (*Exemptions, []diag.Diagnostic, *diag.EnvError)` | new func | Reads the commits (`repo.ChangeCommits`) and their trailers, and gives the `exemption.malformed` diagnostics |
| `(*Exemptions).Apply([]diag.Diagnostic) []diag.Diagnostic` | new method | Exempts what the trailers cover (R4, R5); builds steps lazily (R6); closes the commits' repositories it opened |

A **step** (unexported) is a commit with its parents' `Change`s, or the work not committed against HEAD; it **caused** a violation as R5 says, a merge only against every parent.

## config

| Name | Change |
| --- | --- |
| rule `exempt` | `Known-Violations-Reset`, in any case, is `config.invalid` at the value (REQ-CFG-022) |
| `ExemptKeys()` | unchanged; now read by `ReadExemptions` instead of `pack test` |

## gate

| Name | Change |
| --- | --- |
| `judge` | A waiver of `exemption.malformed` is invalid: no waiver covers it (REQ-CFG-035) |

## fixtures

| Name | Change |
| --- | --- |
| `Entry.Suppressed` | `string` (`"exempted"`, `"known"` or `""`) instead of `bool` |
| `Compare` | Pairs `suppressed: exempted` only with an exempted diagnostic, and an exempted one only with such an entry |
| `CheckFunc` | Gives no exempt keys |
| `SkipReason`, `hasTrailer` | Removed: no fixture is skipped for its trailers |

## cli

| Name | Change |
| --- | --- |
| `options.trailers`, `options.noExemptions` | New: `--trailer` (repeatable) and `--no-exemptions` of `check` |
| `baseArg` | Gains `trailers` and `noExemptions`; `pack test` sets neither |
| `checkRepo` | With a base and without `noExemptions`: `rules.ReadExemptions` after the diff rules, its diagnostics through the gate with the rest, then `Apply` on the gated result |

## State of a violation of a diff rule

```text
found ──severity──▶ ignore → dropped
  │
  ▼
waived? ──yes──▶ dropped (whatever trailer there is)
  │ no
  ▼
exempted? ──yes──▶ info, suppressed "exempted", exemptions [...]
  │ no
  ▼
reported at its effective severity
```
