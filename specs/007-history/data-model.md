# Data Model: History

What this build adds to the entities that exist, by package. Everything not named here is unchanged. The behaviour of each entity is that of the requirement named; this file says only where it lives.

## `internal/repo`

### Repo at a commit

`AtCommit(root, commit string) (*Repo, *diag.EnvError)`: a `Repo` whose `Files` come from the commit's tree, with `Others` found from that list (REQ-HIS-005). Unexported: `commit string` and `cat *catFile`, a `git cat-file --batch` process started on the first `Read`.

| Method | Working tree | At a commit |
| --- | --- | --- |
| `Read(path)` | `os.ReadFile`; never a symbolic link | the blob's bytes, as stored; never a symbolic link |
| `Present(path)` | in the file set and on disk | in the file set |
| `Close()` | nothing | ends the batch process |

`Entry` gains `Object string`, the blob id, set only at a commit.

### Base

`Base{Ref, Commit string}`: the ref as named in the output and the full id of the base commit (REQ-HIS-001).

`FindBase(root, rev, target string, named bool) (Base, *diag.EnvError)`: `named` with `rev` is `--base=<rev>` (REQ-HIS-003); otherwise `target` is the profile's (REQ-HIS-002). Its errors are those of the [contract](contracts/commands.md).

## `internal/history` (new)

`Check(m *config.Model, head, base *documents.Graph, baseDiags []diag.Diagnostic, headRepo, baseRepo *repo.Repo) []diag.Diagnostic`.

Inside, unexported:

| Entity | Fields | Requirement |
| --- | --- | --- |
| `pair` | `head, base *documents.Node`; `unreadable string`, the reason when the base version cannot be read | REQ-HIS-006, 012 |
| `matching` | `pairs []pair`, `added []*Node` (head only), `deleted []*Node` (base only), `skipped map[*documents.Document]bool`, the head documents whose base cannot be read | REQ-HIS-006, 012 |

Each check is one function over a `matching`: `newStatus` (REQ-HIS-007), `steps` (REQ-HIS-008), `deletions` (REQ-HIS-009), `immutable` with `companions` (REQ-HIS-010, 011), `unreadable` (REQ-HIS-012). `reachable(lc, from, to)` walks `Lifecycle.Steps`.

A node's status place: `StatusPlace` when it has a line, else its `Heading` (an item with its type's default status).

A frontmatter value as compared: a link key gives its target ids in order; a scalar its `Text`; a sequence its items; a mapping its pairs by key. A `many` field written as one scalar equals a list of that scalar.

## `internal/diag`

- Checks: `HistoryNewStatus`, `HistoryStep`, `HistoryImmutable` (error), `HistoryDeleted` (warn), `HistoryUnreadableBase` (info), with `Fires`, `Why` and `Fix`, each saying it runs only against a base (REQ-OUT-005).
- `Report.Base *Base` (`Ref`, `Commit`), set by `check` with a base. Text: the line `Compared with …` before `Checked`. JSON: `base`, written for `check` whenever `checked` is, `null` without a base (REQ-HIS-001).

## `internal/config`

`Model.HasActiveDiffRule() bool`: a diff rule in use whose effective severity is not `ignore` (REQ-FXT-005).

## `internal/gate`

No new type. `waiver.unused` skips a rule with the prefix `history.` (REQ-CFG-037).

## `internal/fixtures`

- `CheckFunc func(r *repo.Repo, lib, source *library.Library, date, base string) (diags []diag.Diagnostic, diffRules bool, env *diag.EnvError)`; `base` is empty without one.
- `SkipReason`: `it needs diff rules, which this engine does not run yet`.
- `build` returns the base commit's id for a fixture with `base/` (REQ-FXT-003).

## `internal/cli`

- `options.base string` and `options.baseTarget bool`, from `--base=<rev>` and `--base` (REQ-HIS-001).
- `checkRepo(r, lib, source, date, base)` finds the base after the configuration loads, reads the base graph, runs `history.Check`, and returns the `Base` for the report.

## Unchanged

`documents.Check`, its `Graph`, `Document` and `Node`: the base graph is the same structure, read from another file set. No configuration key, no trait, no field of a type, no new dependency.
