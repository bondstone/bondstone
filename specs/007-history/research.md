# Research: History

The requirements under `delivers` fix the behaviour; this file records only how the build meets them with the least new code. Each entry says what was chosen, why, and what else was weighed. The code named is the code as it stands on `build/history`.

## R1. The base is a file set read from a commit, and the document reader reads it unchanged

**Decision**: `repo.Repo` gets a second constructor, `repo.AtCommit(root, commit)`, whose file set is `git ls-tree -r -z --full-tree <commit>`: each entry's path, mode (`120000` a symbolic link, `160000` a submodule) and blob id. `findOthers` runs on that list as it does on the working tree's, so a submodule and a folder that holds `.bondstone/profile.yaml` at the base are another repository there. `Read` gives a blob's bytes through one `git cat-file --batch` process that the base repository starts on its first read and `Close` ends; `Present` is "in the file set". Every other method is unchanged. `documents.Check(baseRepo, m)`, with the model of the working tree, then gives the base graph: documents found by managed folders, places and `not-documents` (REQ-DOC-002), without generated files and other repositories, symbolic links not followed, every text read through `text.Source` (UTF-8, no byte-order mark, LF, a last line with LF), and derived statuses computed from the companions as they were at the base, since `derive` reads through the repository it is given. Its diagnostics are kept only to say why a base version cannot be read (R9); they are never reported.

**Rationale**: Recorded as ADR-044, proposed. REQ-HIS-004 and REQ-HIS-005 ask that the base be read exactly as the working tree is, with the current configuration, as git stores it. Running the same reader on a different file set gives that by construction, including every rule of REQ-DOC-002 and REQ-DOC-003, and REQ-HIS-011's status at the base. A blob from `cat-file` is the stored bytes, never filtered by `core.autocrlf` or attributes. One batch process reads a thousand documents in a fraction of a second, where one `git show` per file would cost a process each (REQ-HIS-013).

**Alternatives**: Checking the base out into a temporary worktree: slow, writes files, and applies git's line-ending conversion. A second, smaller reader for the base: it would drift from the working tree's reader, and REQ-HIS-005 requires them to agree.

## R2. The base commit is found by a few plumbing commands

**Decision**: `repo.FindBase(root, rev, target)` gives `Base{Ref, Commit}` or an environment error:

1. `git rev-parse --verify -q HEAD^{commit}`; none: the repository has no commit (REQ-HIS-003).
2. With `--base=<rev>`: `git rev-parse --verify -q <rev>^{commit}`, else `<rev>` names no commit; `Ref` is `<rev>` as given.
3. With `--base` alone, of the target branch (REQ-HIS-002): the local copy `refs/heads/<target>`; the remote copy, the upstream that `git for-each-ref --format=%(upstream) refs/heads/<target>` gives when it lies under `refs/remotes/` and exists, else `refs/remotes/origin/<target>` when it exists. HEAD on the target branch (`git symbolic-ref -q HEAD` is `refs/heads/<target>`) takes the remote copy, or stops when there is none; a detached HEAD fails `symbolic-ref` and so is on no branch. With both copies, the merge base of HEAD with each is computed; the local copy counts only when the two differ and the remote's is an ancestor of the local's (`git merge-base --is-ancestor`), else the remote one. `Ref` is `main` for a local copy and `<remote>/<branch>` for a remote one.
4. `Commit` is `git merge-base HEAD <commit>`. None: `git rev-parse --is-shallow-repository` tells a shallow clone, whose message and hint say to fetch the full history, from unrelated histories.

The base is found after the configuration is loaded, since `--base` alone needs the profile's `target`; its environment error then ends the run and wins over every diagnostic (REQ-OUT-004). When the profile has no valid `target`, the configuration error is reported and no base is looked for.

**Rationale**: REQ-HIS-001 to 003 and ADR-030. Every command exists in git 2.25. `cat-file`, `ls-tree`, `rev-parse` and `merge-base` read objects and refs only, so no setting such as `diff.renames` or `core.autocrlf` changes the result.

**Alternatives**: `<target>@{upstream}`: fails when the local branch does not exist, and its error must be told apart from a missing upstream; `for-each-ref` prints nothing instead. Fetching the target branch: out of scope, and the gate uses no network.

## R3. `--base` is taken out of the arguments before the flag parser

**Decision**: Go's `flag` package cannot tell a bare `--base` from `--base=true`. `command` therefore scans the arguments of `check` up to `--` first: `--base` or `-base` alone sets "the target branch", `--base=<rev>` sets the revision, and both are removed before `fs.Parse`. An argument that is left over and directly follows a bare `--base` is refused with the message and hint of the [contract](contracts/commands.md); any other is refused as now. The hint of `check` names `--base[=<rev>]`.

**Rationale**: REQ-HIS-001 *A value after a space*. A few lines, and no flag of another command changes.

**Alternatives**: A `flag.Value` with `IsBoolFlag`: a branch named `true` could not be named.

## R4. History is one new package that compares two graphs

**Decision**: `internal/history` holds `Check(m, head, base *documents.Graph, baseDiags []diag.Diagnostic, headRepo, baseRepo *repo.Repo) []diag.Diagnostic`. `checkRepo` calls it after the documents, code and rules when a base was found, and its diagnostics go through the gate with all others, so severities, waivers and `--strict` apply as for every check. It reads only what the graphs already hold: `Node.ID`, `Type`, `Status`, `StatusKnown`, `StatusPlace`, `Heading`, `Links`, `Item`, `Document`, and a document's `Front`, `Source` and `BodyStart`. `documents` gains no export.

**Rationale**: The checks of REQ-HIS-006 to 012 are pure functions of two graphs and the model. Keeping them out of `documents` leaves the reader of the working tree untouched, so no existing scenario changes.

**Alternatives**: Checks inside `documents.Check` with an optional base graph: every function there would carry a base it does not use.

## R5. Matching: ids, then paths, never git renames

**Decision**: In order (REQ-HIS-006, ADR-042):

1. **By id.** Base and head nodes with the same id are paired, documents with documents and items with items. When an id names several nodes on one side, which `id.duplicate` already reports, they are paired in the order of their paths and the rest stay unmatched.
2. **Documents by path.** A head document left unmatched, whether its id cannot be read, is empty or names no base node, is paired with the base document at the same path that is also unmatched.
3. **A base file that was not loaded.** A head document still unmatched whose path at the base was a document file, found by the base's `find` but not loaded, has an unreadable base version (R9).

Whatever is left is new on the head side and deleted on the base side. A document's items follow their own ids, not their document. Paths are compared exactly, as git records them.

**Rationale**: The order of the requirement. Pairing duplicates by path order keeps the result deterministic without a rule of its own; the duplicate is an error already.

**Alternatives**: Using `git diff -M`: guesses, depends on settings, and loses a document rewritten while it moves (ADR-042).

## R6. The lifecycle checks read the type's lifecycle as it is

**Decision**:

- **New status** (REQ-HIS-007): for a new node, or a matched one whose base type is another type, of a type that is not `Adapted()` and has a lifecycle: the allowed statuses are `Lifecycle.New`, or else the first status. The place is the node's `StatusPlace` when it has a line, else, for an item with its default status, its `Heading`. A node whose status is not known is left to `field.missing` or `field.invalid`.
- **Step** (REQ-HIS-008): for a matched pair of the same type, not `Adapted()`, whose lifecycle has `Steps`, both statuses known and different: a breadth-first walk of `Steps` from the base status finds the head status in one or more steps, else `history.step` at the head's status place, or its heading for an item with its default status. An item without a status line has its type's `Default` on both sides, which the reader already gives it.
- **Deleted** (REQ-HIS-009): for each unmatched base node, document or item, whose type has `Steps` and whose base status has at least one next step: `history.deleted`, a warning, at `text.FileOnly(<base path of its document>)`.

**Rationale**: The reader already sets `Status`, `StatusKnown` and the item default; the checks are a few lines each. Adapter types have no steps and no `new` (REQ-ADP-002), and REQ-HIS-007 and 008 name a pack's type, so `Adapted()` is the one guard.

**Alternatives**: None weighed.

## R7. Immutability compares values, then text, and stops at the first difference

**Decision**: For a matched pair, or an unmatched base document, whose base type has `immutable` and whose base status is one of its statuses, `history.immutable` is reported once (REQ-HIS-010). The allowed fields are the trait's `fields`, or `status` alone when it names none. The first difference wins, in this order:

1. **Deleted**: at the base file, without a line.
2. **Frontmatter**, in the head's key order: a key that is not allowed and that was added or whose value differs, at that key. A value is compared by what it reads as: a key that names a link by its target ids in order, a scalar by its `Text` (the content of a quoted scalar, so `"2026-11-02"` equals `2026-11-02`), a list of one scalar as that scalar where the field is `many`, a list item by item, a map key by key whatever the order. Comments and key order never count. A key of the base that the head lacks, not allowed, comes next, at the file. `id` is a key like the others, so another id is reported at `id`, with the base id in the message.
3. **Body**: the text from `BodyStart` of each `text.Source`, line by line; the first line that differs, at that line of the head file, or at the file when the head has fewer lines.
4. **Companions** (REQ-HIS-011): see R8.

A document's place is not compared, so moving it changes nothing.

**Rationale**: `text.Source` already removes the byte-order mark and every line ending, and gives a last line its LF, so REQ-HIS-005's equal-but-for-endings documents are equal here without code of their own. Values are compared as the reader holds them, so the order of keys, quotes and comments do not count.

**Alternatives**: A line diff of the whole file: reports reformatting of frontmatter, which REQ-HIS-010 *Frontmatter written differently* allows. Comparing parsed field values by type, such as dates as dates: fields are compared by their text everywhere else (ADR-038), and the scenarios need no more.

## R8. Companions are the files the derived status names

**Decision**: The companions of a document are the files that the `exists` and `tasks-done` entries of its type's `derived-status` name, relative to its folder, without the document's own file. Each is compared between the base, relative to the base path, and the head, relative to the head path: present on one side only is a change at the companion's file; present on both, its text through `text.Source`, line by line, the first line that differs being the place. A companion that cannot be read on either side counts as changed at its file. It is checked after the document's own text, so the diagnostic stays once per document. Its status at the base is the one `derive` computed on the base graph (R1).

**Rationale**: REQ-HIS-011. The status at the base needs nothing new; only the comparison does.

**Alternatives**: None weighed.

## R9. An unreadable base version is told from the base read's own diagnostics

**Decision**: A head node has an unreadable base version when (R5, step 3) its document's path held a document file at the base that the base read did not load, or when its matched base node's status is not known while its type has a lifecycle. Then, when the head type has `Steps` or `immutable`, `history.unreadable-base`, an info, is reported on the node at its head file, and no other check of history runs on it or on the items of its document, which are neither new nor deleted. The reason is the message of the first diagnostic of `document.*` that the base read reported at that path, such as `the file is not UTF-8`, or, for a status, `the status <raw value> at the base is no status of <type>`, the raw value read from the base frontmatter or field line.

**Rationale**: REQ-HIS-012. The base read already says, in words, why each file was not loaded; reusing that message keeps the reasons and the reader in one place.

**Alternatives**: A table of reasons that `documents` exports: a second copy of the same words.

## R10. Checks, waivers and output

**Decision**:

- **Checks** (REQ-OUT-005): `history.new-status`, `history.step`, `history.immutable` (error), `history.deleted` (warn) and `history.unreadable-base` (info) join `diag`'s list, each explanation saying that it runs only in a check against a base. `rules` and `explain` show them with no code of their own.
- **Waivers** (REQ-CFG-037): `waiver.unused` is not reported for a rule that starts with `history.`, beside the diff-rule exception. A waiver of a `history.*` check still drops its violations.
- **Output** (REQ-HIS-001): `diag.Report` gains `Base *Base`. Text writes `Compared with <ref> at <commit>.` before the `Checked` line; JSON writes `base`, the object or `null`, for `check` whenever it writes `checked`.

**Rationale**: Each is one place in the code that exists.

**Alternatives**: None weighed.

## R11. Fixtures with a base commit both trees and run as `check --base`

**Decision**:

- **Read** (REQ-FXT-002): a fixture with `base/` and no `base/.bondstone/profile.yaml` is `config.invalid` at `base/`.
- **Build** (REQ-FXT-003): `build` copies `base/`, commits it, notes its id, removes every file but `.git`, copies `head/`, runs `git add -A` and `git commit --allow-empty` with `message` or `Change`, all with the settings it already uses. The check runs with the base commit's id as `--base=<id>`, so `Ref` and `Commit` are that id.
- **Skip** (REQ-FXT-005): `CheckFunc` gains the base and returns whether the head configuration has a diff rule whose effective severity is not `ignore` (`Model.HasActiveDiffRule`). When it does and the fixture has a base, the result is a skip with the reason `it needs diff rules, which this engine does not run yet`, and the diagnostics are dropped. A fixture without a base is never skipped.

**Rationale**: The skip depends on the head's configuration as loaded, layers and severities included, so the one place that loads it decides. Building the repository before skipping costs a few milliseconds per skipped fixture.

**Alternatives**: Reading the head profile without the loader: it would miss diff rules of presets and severities that set them to `ignore`.

## R12. This repository, its example, CI, and the speed test

**Decision**:

- `scripts/verify.sh [<base branch>]`: with a base branch, `bondstone check --base=<base>` (or `origin/<base>` when only that exists) instead of `bondstone check`, and the example checked against its own state at the merge base: a scratch repository with `git archive <merge base> example` committed, then the current `example/` committed, checked with `--base=HEAD~1`. Without an argument, both run without a base. The header no longer lists skipped fixtures but those of the components with diff rules.
- `.github/workflows/ci.yml` passes `github.base_ref`, `bondstone-v01` on a push, and nothing on a pull request whose head is `bondstone-v01`, which is checked without a base.
- `TestCheckWithinSeconds` in `cmd/bondstone` (acceptance 20) generates the repository of REQ-HIS-013 in a temporary folder, commits it on `main`, changes 100 files on a branch, and times the engine binary, the test binary as the harness's `engine` places it, over the whole run of `check` and of `check --base=main`. It is tagged for REQ-HIS-013, which has no code of its own, as REQ-FXT-008 is on `TestFixturesOfTheLibrary`; AGENTS.md names it.
- `acceptance-15-start-statuses.txtar` holds acceptance 15 with `want.json`.

**Rationale**: The Done When of the spec. The speed test is the one scenario no script can hold, since its repository is generated.

**Alternatives**: A checked-in repository of 11,000 files: too large to review. Measuring `cli.Main` in-process: leaves out process start, which REQ-HIS-013 counts.

## Open points for the build

- **Speed without a base** is first measured in this build. If `check` takes 2 seconds or more on the generated repository, the build profiles it and fixes what is slow; no requirement changes for that.
- **A document that is unreadable in the working tree** but was loaded at the base is, by REQ-HIS-006, deleted, so an immutable one is also `history.immutable` besides the reader's own error. The build follows the requirement; if the user finds the second report noisy, it is a change to REQ-HIS-006, not to code alone.
