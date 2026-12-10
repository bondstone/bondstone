# Research: Diff rules

The requirements under `delivers` fix the behaviour; this file records only how the build meets them with the least new code. Each entry says what was chosen, why, and what else was weighed. The code named is the code as it stands on `build/diff-rules`.

## R1. Diff rules run after history, on one computed change

**Decision**: `checkRepo` in `internal/cli/check.go`, once it has read the base (`readBase`) and run `history.Check`, calls `history.Changes(m, r, before.repo, g, before.graph)` and passes the result to `rules.Diff(r, m, g, tagged, change)`. Its diagnostics go through `gate.Apply` with every other, so severities, waivers and `--strict` apply as for every rule (REQ-RUL-024, REQ-DOC-001). Without a base nothing of this runs. A rule whose effective severity is `ignore` is skipped before it is evaluated (`m.Severity`), which saves the work and changes no output, since the gate would drop it.

**Rationale**: The base graph, the base file set and the model are already at hand there. Computing the change once and handing it to every rule keeps each rule a few lines.

**Alternatives**: Running diff rules inside `history.Check`: history would need the evaluator and selectors of `rules`. Running them from `rules.Check`: `rules` would read the base itself.

## R2. Files of the change: blob ids first, normalised bytes where they differ, moves by content

**Decision**: `history.Changes` takes the paths of both file sets that are no gitlink and lie in no other repository (`Entry.Gitlink`, `InOther`), and in the working tree are `Present`. A path only in the working tree is added, only at the base deleted. For a path in both, the working tree's bytes are hashed as git hashes a blob (`blob <len>\0<bytes>`, SHA-1 or SHA-256 by the length of the base's object id); equal to the base entry's `Object`, the file is unchanged without reading the base. Otherwise both are read and compared after `normalise`: drop a UTF-8 byte-order mark at the start, drop a CR directly before each LF, add an LF to a last line without one. Equal: unchanged; else modified.

Moves: every added and every deleted file is normalised; a deleted file and an added file with equal content are paired, each deleted path in order taking the first added path in order with that content, and both leave the change. A file moved and changed stays deleted and added.

A symbolic link is the bytes git records for it: `repo.Content(path)` gives, in the working tree, `os.Readlink` with `/` between folders, falling back to the file's bytes where the checkout wrote a plain file (`core.symlinks=false`); at a commit, its blob. `Read`, which documents use and which never follows a link, is unchanged.

**Rationale**: REQ-RUL-025 fixes the comparison; hashing is byte identity, so it can only say "same" where the normalised comparison would too, and it spares reading 9,900 blobs of the base in REQ-HIS-013's repository. ADR-047 forbids git's diff and rename detection, and only the file sets that `repo` already lists are asked of git.

**Alternatives**: Reading every base blob through `cat-file`: simple, but reads the whole base tree on every run. `git diff --name-status` or `ls-files -m`: depend on filters, attributes and stat information.

## R3. Nodes of the change: the matching history already does, and the text of documents

**Decision**: `Changes` calls the package's `match(head, base)` (REQ-HIS-006) unchanged and classifies:

- **A head node without a match** is added, unless its document's path is in the base file set without being a loaded document there (its base version cannot be read, REQ-HIS-012): then it is modified when the normalised bytes of the file differ (R2), else unchanged, and it has no base version.
- **A pair** is modified when `head.Document.Source.Text != base.Document.Source.Text`, or when `companions(head.Document, base.Document, …)` finds a companion added, deleted or changed (REQ-HIS-011); an item when its document is. A pair whose base status is not known (`StatusKnown` false with a lifecycle) keeps its kind but has no base version, so that `base` never holds for it (REQ-RUL-027).
- **A base node without a match** is deleted, as the base has it.

`Change.Base(n)` gives a head node's readable base version, and a deleted base node itself, so that a selector judges a deleted node "as the base has it".

**Rationale**: REQ-RUL-025 refers to REQ-HIS-006 and REQ-HIS-005; `match`, `companions` and `text.Source` are those, so the definitions cannot drift. ADR-045: any difference of the text counts. Calling unexported functions from a new file of the same package edits no line of CAP-history's regions (R13).

**Alternatives**: Exporting `match` and computing the change in `rules`: the rename would edit a region tagged REQ-HIS-006.

## R4. A Myers line diff of our own

**Decision** (ADR-048, proposed): `code.diffLines(a, b []Line) (removed, added []int)` gives the 1-based line numbers of a shortest edit script, by Myers' O((N+M)D) algorithm after trimming the common prefix and suffix, comparing `Line.Text`. Ties are broken as the classic forward algorithm does: at equal cost a deletion is taken before an insertion. Lines come from `code.Parse`, which already drops a byte-order mark and the CR before LF and decodes nothing, so CRLF, a BOM and Latin-1 are as REQ-RUL-029 asks.

**Rationale**: ADR-047. Myers gives what git's default shows in nearly every case, in about 60 lines, with memory linear in the size of the edit.

**Alternatives**: An LCS table: quadratic memory on long files. Prefix and suffix trimming alone: one edit at the top and one at the bottom would trace every region between them (scenario *A line outside every region*). Patience or histogram diff: more code, no requirement asks for it.

## R5. Tracing is a walk over both parses

**Decision**: `code.Touched(before, after *File) []string` gives the ids a modification touches: for each removed line, if it is a tag at the base, its ids; else the ids of every base tag whose region `[First, Last]` holds it. For each added line, nothing if it is a tag in the working tree; else the ids of every working-tree tag whose region holds it. `code.AllCovering(f)` gives the ids of every tag of `f` that `Covers()`, for an added or a deleted file. Nested regions hold a line together, so both tags are touched.

`rules` maps each touched id through the working tree's `g.ByID`, drops an id that names no node and a node whose status its type lists under `code-traceable.retired`, and replaces an item by its document. For each traced document it keeps the code files whose changes traced to it. Only the code files among the files that set the rule off are traced: a code file of the working tree (`code.Files(head)`) or, deleted, of the base (`code.Files(base)`), each parsed with `code.Marks(m, path)` of the current profile.

**Rationale**: REQ-RUL-029 and ADR-035, with REQ-TAG-004's regions as `code.Parse` already finds them. A file moved unchanged is in no list of R2, so it traces nothing.

**Alternatives**: None weighed.

## R6. Triggers and the files that set a rule off

**Decision**: For each trigger of `on`, with its `changes` or all three kinds:

- `{code: true}`: each file change of those kinds whose path is a code file, as R5 says;
- `{paths: […]}`: each file change of those kinds whose path a glob matches (`PathGlob.Match`, as REQ-RUL-017);
- `{nodes: <selector>}`: each node change of those kinds whose node matches, a deleted one as the base has it; its file is its document's path, the base path for a deleted node.

The rule is set off when any trigger found something; its set-off files are the union, sorted and without duplicates. Nothing set off: nothing reported (REQ-RUL-026).

**Rationale**: The requirement, one function per trigger.

## R7. Requirements, places and files

**Decision**: Each requirement gives zero or more violations of the shapes REQ-RUL-024 names:

| Requirement | Counts | Violation | `files` |
| --- | --- | --- | --- |
| `changed` | distinct added or modified head nodes that match | one on the change, below `min` or above `max` | set-off files |
| `exists` | head nodes that match | one on the change, below `min` or above `max` | set-off files |
| `traced` | traced documents that match, as the change leaves them | one on each that the change did not add, modify or delete; with `min`, one on the change when fewer than `min` traced and matching documents changed | the code files that traced to it; set-off files |
| `linked` | changed nodes that match `select`, and the nodes they name under `link`, or that name them under an inverse | one on each named node of the working tree not added or modified, once per node | the files of the changed nodes that name it |
| `any` | each sub-requirement evaluated alone | one on the change when every one has a violation; none of theirs is reported | set-off files |

A list under `require` reports the violations of each requirement. `linked` resolves its `LinkRef`: a name that is a link follows `n.Links` of that link, targets resolved by id in the working tree, through the base node's own links for a deleted node; a name that is an inverse takes, from the working tree's inverse index (`buildInverse`), the sources of the link whose inverse it is, and at the base, for a deleted node, the same index built over the base graph. A named id that the working tree does not have names nothing; one that the change deleted counts as changed.

A violation on a node has the place of `code.uncovered`: the document without a line, or the heading of an item; `Node` its id; `Detail` nil. One on the change has the zero place, no node and no detail. Each carries its `files`, sorted.

**Rationale**: The table is the requirements; one evaluator over the change keeps `any` a matter of "did the sub-requirement produce a violation".

## R8. `base` in a selector, and the tags of the base

**Decision**: The evaluator gets the change. `match` gains one test: when `sel.Base` is set, `b := change.Base(n)`; nil fails; else `sel.Base` is matched against `b` by an evaluator over the base, whose `tagged` is the set of ids that a tag covering code names in `code.Files(base)`. That set is computed on its first use and kept, so a run whose rules never ask `base: {tagged: …}` never reads the code of the base. Outside diff rules `sel.Base` is never set (configuration refuses it), so node rules are unchanged.

**Rationale**: REQ-RUL-027: the base version, read with the current configuration and profile (ADR-041). REQ-HIS-013's repository asks no base tags, so it reads none.

**Alternatives**: Reading the base's tags on every run with a base: 10,000 blobs for an answer that no rule of the library asks.

## R9. One field more in output; the rest already holds

**Decision**: `diag.Diagnostic` gains `Files []string`, nil for every diagnostic that is no diff-rule violation. `Line` writes `change` where `Place.File` is empty, and `Sort` already puts an empty file before every other. `toJSON` writes `"files"` after `"detail"`, `null` when nil. The message of a violation on the change names the first three set-off files and how many others (contract). `gate.covers` already drops by node, by `Place.File` or for all, so a violation on the change is dropped only by `all: true`, and `waiver.unused` already stays silent for diff rules: REQ-CFG-036 needs no code, only scenarios.

**Rationale**: ADR-046. A diagnostic of a built-in check never has an empty file, so the empty file is the mark of the change without a second flag.

**Alternatives**: A `Change bool` on `Diagnostic`: one more field that the place already says.

## R10. Configuration keeps what diff requirements ask, and checks it

**Decision**: `Requirement` gains `Select *Selector`, set for `changed`, `traced` and `exists` from their value and for `linked` from its `select`; `linked` sets `Link` through `useLink`, as a node rule's `link` does, so an inverse resolves. `min` and `max` of `changed`, `exists` and `traced` go through `minMax`.

- REQ-CFG-039: `givenPlaceholders` no longer returns early for diff rules; `gives` gives, in a diff rule, `{node}`, `{document}`, `{file}`, `{status}` for `traced` without `min`, those and `{link}` for `linked`, and nothing for `changed`, `exists`, `any` and `traced` with `min`. The message for a placeholder that nothing gives is that of the contract.
- REQ-CFG-040: `fits` adds `changed` and `exists` to the min-above-max check; `fitsNames` judges a diff rule's `traced` whose `Select.TypeRefs` resolve only to item types; `selector` takes the depth of `base` and refuses a `base` inside a `base`.

**Rationale**: The loader already reads every key of diff rules; it only threw the selectors away. Keeping them is what `rules` and `explain` need.

## R11. explain: what sets a rule off, its trailer, and the rules that concern a type

**Decision**: For a diff rule, `explain` writes `Set off by: <on as written>` in place of `On: …`, then `Requires: …`, then `Exempted by the trailer: <key>` or `Exempted by no trailer`, before the severity; JSON adds `"exempt"` to every rule, `null` for a node or existence rule and for a diff rule without one. `Concerns` judges a diff rule by the selectors of its `nodes` triggers, of its requirements (`Select`, nested `any` included) and, for `linked`, also the types its link leads to: those of the endpoints `Link.To` of a link, or `Link.From` of the link whose inverse it names, an endpoint being a type or the holders of a role (REQ-RUL-021).

**Rationale**: The texts the reference CMD-explain shows; `Concerns` already has `judge` for any selector.

## R12. pack test skips only what needs an exemption

**Decision**: `config.Model.ExemptKeys()` replaces `HasActiveDiffRule`: the `exempt` keys of the diff rules in use at a severity other than `ignore`. `CheckFunc` returns them. `runOne` skips a fixture with `base/` when a line of the last paragraph of its `message` (the lines after its last blank line, once trailing blank lines are dropped) reads `<key>:` followed by a space or the end of the line, with `<key>` equal, ignoring case, to one of them. The reason is `it needs exemptions, which this engine does not run yet`. Every other fixture with a base runs, and its diff-rule violations pair with `expect` as every diagnostic does: `Compare` already pairs an entry without node and file with a diagnostic on neither.

**Rationale**: REQ-FXT-005, 007; the trailer is read as the requirement says, no more.

**Alternatives**: `git interpret-trailers`: a process per fixture and git's own rules, which the requirement does not ask.

## R13. This repository's own check, and where REQ-RUL-034 is tagged

**Decision**: This repository extends `starter-cli` with both of its diff rules raised to errors, and the Done When asks its check against `bondstone-v01` to pass. So the build edits no line inside a region tagged for a capability it does not modify (CAP-history, CAP-code, CAP-components, CAP-adapters) or for a command it does not deliver (CMD-rules, CMD-packs, CMD-update, CMD-profile-check): new code goes into new files, and existing functions of those regions are called, not changed. Should a task need such an edit after all, it also updates that document and adds it to `modifies` or `delivers-commands`, never a severity, a waiver or a trailer. `TestCheckWithinSeconds`, tagged REQ-HIS-013, is not edited.

REQ-RUL-034 has no code of its own: it holds when every rule of `starter-cli` runs. It is tagged with REQ-RUL-024 on `rules.Diff`, the function that runs the diff rules beside the node rules, and AGENTS.md names it among the requirements tagged where they are held; the user chose this. The other way, a Go test that holds its scenarios, would contradict AGENTS.md, since a repository of its own can hold them.

**Rationale**: The diff rules that this build runs judge the build itself.

## R14. The library's fixtures may show a wrong component

**Decision**: The 7 fixtures with a base of `bug-capability`, `change-capability`, `starter` and `starter-cli` that were skipped now run. Where one fails because the engine misreads a requirement, the engine is fixed. Where one fails because a component or its fixture is wrong, the task stops and brings the failure to the user; only with the user's agreement does the component change, get installed and pinned again here and in `example/` (AGENTS.md).

**Rationale**: REQ-FXT-008, and the rule that only a user's decision moves a pin.
