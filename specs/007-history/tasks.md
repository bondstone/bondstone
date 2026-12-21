---

description: "Task list for the feature History"
---

# Tasks: History

**Input**: Design documents from `specs/007-history/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/commands.md, contracts/diagnostics.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`Ignored at the base, tracked all the same` gives `ignored-at-the-base-tracked-all-the-same`, `Not UTF-8 at the base` gives `not-utf-8-at-the-base`, as `req-doc-003-not-utf-8.txtar` does); a script that exists keeps its name. Two scenarios of one requirement with the same name do not occur.

A scenario with a base builds its history in the script, with commands that git 2.25 has: `exec git init -q`, then `exec git symbolic-ref HEAD refs/heads/main` before the first commit (git 2.25 has no `git init -b`), `exec git add -A` and `exec git commit -q -m …`, then `exec git checkout -q -b work` and the change. The files of the change lie in the archive outside the repository, such as in `change/` beside a folder `repo/` in which the script runs `cd repo` and `git init`, and are put in place with `cp`, `mv` and `rm`, so that no file of the change is ever part of the base. Clones are made with `exec git clone -q`, a shallow one from a `file://` URL, remotes with `exec git remote add`, `core.autocrlf` with `exec git config`, symbolic links in the index with the harness command `gitlink`. A commit id that the output names is taken with the harness command `rev` (T002) and matched with `stdout` or written into a `want.json` with `expand`. A scenario that compares two runs writes both outputs to files and compares them with `cmp`; CRLF and a byte-order mark come from `crlf` and `bom`, mixed line endings from `mixedeol`, no LF at the end from `noeol`, Latin-1 from `latin1`.

A scenario that names a component of the library (`adr`, `capability`, `cli`, `release`, `starter-cli`) takes it as users do: `engine $WORK/.home/p`, `library $WORK/.home/p`, the profile names it, and `exec bondstone update` pins it before the base commit, so that the pins are part of the base and the change alike. A scenario that names a pack of its own (`notes`, `tasks`, `a`, `b`, `memo` of REQ-HIS-011) or the adapter `tracker` writes it in the archive under `.bondstone/`, where it needs no pin. Each document holds only what its scenario needs, and satisfies every rule of the components in use that the scenario does not name, so that the output is exactly what the scenario says; where a scenario says what is reported *of the checks of history*, the script matches the `history.*` lines and asserts that no other `history.*` line is written.

Acceptance 15 of section 17 of `docs/design.md` runs on a small repository of its own, since it names none: `testdata/scripts/acceptance-15-start-statuses.txtar`, whose first two lines are `# Acceptance: 15. Start statuses` and `# Against its base: a new command and a new decision`, compares `check --base=main --format json` with `want.json` in its archive. Acceptance 20 runs on a generated repository, which no script can hold: it is `TestCheckWithinSeconds` in `cmd/bondstone/repository_test.go`, which holds the scenario *Fast* of REQ-HIS-013 too. Its generated repository uses the full profile, as `.bondstone/profile.yaml` of this repository is built: it extends `starter-cli@^1.0`, names the adapter `speckit@^1.0`, raises `starter-cli/change-recorded` and `starter-cli/references-updated` to errors, has `target: main`, and ignores and waives nothing, so that the time it holds includes what later builds add, the diff rules first.

The scenarios that the requirements give this repository, the library or the engine's list of checks are Go tests: *The library* of REQ-FXT-008 is `TestFixturesOfTheLibrary`, *Every built-in check is explained* of REQ-OUT-005 is `TestEveryCheckIsExplained` in `internal/diag/checks_test.go`, and *Every diagnostic has a hint* of REQ-OUT-005 is `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go`, which now runs the scripts of CAP-history too.

The active requirements this build changes are REQ-CFG-037, REQ-DOC-001, REQ-FXT-001, 002, 003, 004, 005, 007, 008, REQ-OUT-004 and REQ-OUT-005. The design commit 62dae2c added *A check of history* to REQ-CFG-037, *A fixture with a base* and *A base with CRLF and a byte-order mark* to REQ-FXT-003, and *A preset with diff rules* and *A diff rule that is ignored* to REQ-FXT-005, each of which gets a new test here; and it changed *A pack whose fixtures pass* of REQ-FXT-001, *What a fixture lacks* of REQ-FXT-002, *A pack with both* of REQ-FXT-005, *Pass, fail and skip as data* of REQ-FXT-007, *The library* of REQ-FXT-008, and *Every built-in check is explained* and *Every diagnostic has a hint* of REQ-OUT-005, whose tests change here. REQ-DOC-001, REQ-FXT-004 and REQ-OUT-004 changed only their text: what they now say of a base is held by the scenarios of CAP-history, and every scenario they had must still pass, the scripts that compare the JSON of `check` with `base: null` added (T026). Every other scenario of these requirements is unchanged: its script or Go test must still pass.

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and only there. Taking `--base` from the command line, choosing the copy of the target branch, resolving a revision and its merge base, writing the line `Compared with` and the key `base`, the file set of a commit and the read of its blobs, reading the base graph with the current model, matching, each check of history, the comparison of frontmatter values, companions, the unreadable base, the waiver exception, the build of a fixture with a base and the test of an active diff rule are each a function of their own with their own tag, so that a later build that wires in more (diff rules and trailers against the same base, the adoption commit, `context --base`, editing commands that take steps) adds functions and calls without touching an earlier requirement. Code that only wires parts together gets no tag:

- the data types and fields of data-model.md: `repo.Base`, `Entry.Object`, `diag.Base`, `Report.Base`, `options.base`, `options.baseTarget`, the unexported `pair` and `matching` of `internal/history`, and the new parameter of `CheckFunc`;
- `history.Check` itself, which only calls the checks in order; the call of `FindBase`, `AtCommit`, the base read and `history.Check` from `checkRepo`; passing the base of a fixture from `internal/cli/packtest.go`; the helper that gives a node's status place;
- the writers of `diag` that only render a part that a tagged function built, and the harness command `rev`;
- the tests and their fixtures, but `TestCheckWithinSeconds`, which carries `bondstone: REQ-HIS-013` since that requirement has no code of its own, as `TestFixturesOfTheLibrary` carries REQ-FXT-008 (plan.md, *Code tags*).

The tags that already exist stay where they are, also when the tagged function now does more: `REQ-CFG-037` in `internal/gate/gate.go`, `REQ-DOC-001` in `internal/cli/check.go`, `internal/documents/check.go`, `internal/diag/report.go` and `json.go`, `REQ-FXT-001` and `REQ-FXT-005` in `internal/fixtures/find.go`, `REQ-FXT-002` in `internal/fixtures/read.go`, `REQ-FXT-003` in `internal/config/copies.go` and `internal/fixtures/repo.go`, `REQ-FXT-004` in `internal/fixtures/compare.go`, `REQ-FXT-007` in `internal/diag/json.go`, `REQ-FXT-008` on `TestFixturesOfTheLibrary`, `REQ-OUT-004` in `internal/diag/report.go`, and `REQ-OUT-005` in `internal/diag/checks.go`.

**Organization**: One phase per user story of spec.md, then Polish and Documents. The checks of history are observed only through the scenarios: a script of US1 or US2 that expects a check of US3, US4 or US6 passes once that story is done, and each checkpoint says what passes then.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US9)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/` with the new `internal/history/`, `testdata/scripts/`, and `library/`, whose manifests and templates this build does not change.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The data types of data-model.md, the package `internal/history`, and a harness command that names a commit. None of it gets a tag, and no behaviour changes: `go test ./...` passes as before.

- [X] T001 [P] Add the data types of data-model.md, unused yet: `Base{Ref, Commit string}` in `internal/repo/base.go`; `Entry.Object` in `internal/repo/repo.go`; `diag.Base` and `Report.Base *Base` in `internal/diag/report.go`; `options.base string` and `options.baseTarget bool` in `internal/cli/command.go`; and `internal/history/history.go` with `Check(m *config.Model, head, base *documents.Graph, baseDiags []diag.Diagnostic, headRepo, baseRepo *repo.Repo) []diag.Diagnostic` returning nothing yet, and the unexported `pair` and `matching` of data-model.md. `go build ./...` passes
- [X] T002 [P] Add the harness command `rev NAME REVISION` to `cmd/bondstone/script_test.go`: it runs `git rev-parse --verify REVISION^{commit}` in the script's current folder and sets the script variable `NAME` to the full id, so that `stdout` and `expand` can use `$NAME`; it fails when the revision names no commit

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The five checks of history exist with their severities and explanations, so that the gate gives them a severity, `rules` lists them and `explain` explains them once something reports them.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 Add `history.new-status`, `history.step`, `history.immutable` (error), `history.deleted` (warn) and `history.unreadable-base` (info) to the list of built-in checks in `internal/diag/checks.go`, as constants `HistoryNewStatus`, `HistoryStep`, `HistoryImmutable`, `HistoryDeleted` and `HistoryUnreadableBase` (data-model.md), each with `Fires`, `Why` and `Fix`: `Fires` and `Fix` exactly as contracts/diagnostics.md, *Explanations*, gives them, each `Fires` starting with `In a check against a base, …`, and `Why` saying in one sentence why the check exists, without naming a methodology. The existing `REQ-OUT-005` tags on the list cover them. `go test ./...` passes but for scripts whose `rules` output counts the built-in checks exactly, which T071 corrects

**Checkpoint**: Foundation ready. A check of history can be reported and gated.

---

## Phase 3: User Story 1 - Check against a base (Priority: P1) 🎯 MVP

**Goal**: `check` takes `--base[=<rev>]`, finds the base commit from git history alone, names it in text and JSON, and stops with an environment error when there is none.

**Independent Test**: The scripts of REQ-HIS-001, 002 and 003 pass, but *Work that is not committed counts*, *On the target branch* and *Only what is not committed*, which expect `history.immutable` and pass once US2 and US4 are done; every script of REQ-DOC-001 and REQ-OUT-004 still passes.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [X] T004 [P] [US1] Write `testdata/scripts/req-his-001-nothing-changed.txtar` for *Nothing changed* of REQ-HIS-001: installed library, `adr`, the complete accepted `ADR-001` committed on `main`, `work` from it; `check --base=main` writes `Compared with main at $BASE.` (from `rev BASE main`), `Checked 1 document and 0 items.` and `0 errors, 0 warnings`, in that order, exit status 0
- [X] T005 [P] [US1] Write `testdata/scripts/req-his-001-work-that-is-not-committed-counts.txtar` for *Work that is not committed counts* of REQ-HIS-001: the line of the section Decision of `ADR-001` edited on `work` and not committed, then committed; each run of `check --base=main` reports `history.immutable` on `ADR-001`, exit status 1
- [X] T006 [P] [US1] Write `testdata/scripts/req-his-001-what-the-base-branch-got-later-does-not-count.txtar` for *What the base branch got later does not count* of REQ-HIS-001: after `work` leaves `main`, `main` gets a commit that edits the section Decision of `ADR-001`; `check --base=main` on `work` names the first commit, reports nothing, exit status 0
- [X] T007 [P] [US1] Write `testdata/scripts/req-his-001-the-base-as-data.txtar` for *The base as data* of REQ-HIS-001: `check --base=main --format json` holds `"base": {"ref": "main", "commit": "$BASE"}`, and `check --format json` holds `"base": null`
- [X] T008 [P] [US1] Write `testdata/scripts/req-his-001-a-value-after-a-space.txtar` for *A value after a space* of REQ-HIS-001: `! exec bondstone check --base main`, status 3, standard output empty, standard error the two lines of contracts/commands.md, *Command line*
- [X] T009 [P] [US1] Write `testdata/scripts/req-his-001-without-a-base.txtar` for *Without a base* of REQ-HIS-001: the repository of T005 with the edit not committed; `check` writes no `Compared with` line and nothing about `ADR-001`, exit status 0
- [X] T010 [P] [US1] Write `testdata/scripts/req-his-002-only-a-local-copy.txtar` for *Only a local copy* of REQ-HIS-002: `target: main`, no remote, `main` with two commits, `work` left at the first with one commit of its own; `check --base` writes `Compared with main at <first commit>.`
- [X] T011 [P] [US1] Write `testdata/scripts/req-his-002-the-remote-copy-was-left-later.txtar` for *The remote copy was left later* of REQ-HIS-002: an origin repository and a clone whose `origin/main` is one commit ahead of its local `main`, `work` from `origin/main`; `check --base` names `origin/main` and its last commit
- [X] T012 [P] [US1] Write `testdata/scripts/req-his-002-the-local-copy-was-left-later.txtar` for *The local copy was left later* of REQ-HIS-002: a clone whose local `main` has one commit not pushed, `work` from it; `check --base` names `main` and that commit
- [X] T013 [P] [US1] Write `testdata/scripts/req-his-002-neither-was-left-later.txtar` for *Neither was left later* of REQ-HIS-002: `main` and `origin/main` each with a commit the other lacks, `work` from the commit they share; `check --base` names `origin/main` and the shared commit
- [X] T014 [P] [US1] Write `testdata/scripts/req-his-002-the-branch-that-the-target-tracks.txtar` for *The branch that the target tracks* of REQ-HIS-002: remotes `origin` and `upstream`, `main` tracking `upstream/main` (`git branch -u`), which is one commit ahead of `main` and `origin/main`, `work` from `upstream/main`; `check --base` names `upstream/main` and its last commit, and `! stdout origin/main`
- [X] T015 [P] [US1] Write `testdata/scripts/req-his-002-on-the-target-branch.txtar` for *On the target branch* of REQ-HIS-002: a clone on `main` with one commit not pushed that edits the section Decision of the accepted `ADR-001`; `check --base` names `origin/main`, reports `history.immutable` on `ADR-001`, exit status 1
- [X] T016 [P] [US1] Write `testdata/scripts/req-his-002-on-the-target-branch-without-a-remote-copy.txtar` for *On the target branch without a remote copy* of REQ-HIS-002: no remote, on `main`; `check --base` writes the message and hint of contracts/commands.md on standard error, and with `--format json` `outcome` `"environment"` and the same `error.message` and `error.hint`; exit status 3 both times
- [X] T017 [P] [US1] Write `testdata/scripts/req-his-002-no-copy-of-the-target-branch.txtar` for *No copy of the target branch* of REQ-HIS-002: `target: trunk`, no branch `trunk` and no remote copy; `check --base` writes the message and hint of contracts/commands.md, exit status 3
- [X] T018 [P] [US1] Write `testdata/scripts/req-his-002-a-detached-head.txtar` for *A detached HEAD* of REQ-HIS-002: the repository of T010 with `git checkout -q --detach work`; `check --base` writes `Compared with main at <first commit>.`
- [X] T019 [P] [US1] Write `testdata/scripts/req-his-003-a-commit-id.txtar` for *A commit id* of REQ-HIS-003: `main` with three commits; `check --base=$FIRST` writes `Compared with $FIRST at $FIRST.`
- [X] T020 [P] [US1] Write `testdata/scripts/req-his-003-only-what-is-not-committed.txtar` for *Only what is not committed* of REQ-HIS-003: the last commit on `main` edits the section Decision of the accepted `ADR-001`, the working tree is clean; `check --base=HEAD` reports nothing, `check --base=HEAD~1` reports `history.immutable` on `ADR-001`
- [X] T021 [P] [US1] Write `testdata/scripts/req-his-003-a-revision-that-names-no-commit.txtar` for *A revision that names no commit* of REQ-HIS-003: `check --base=nosuch --format json` has `outcome` `"environment"` and the `error.message` and `error.hint` of contracts/commands.md, exit status 3
- [X] T022 [P] [US1] Write `testdata/scripts/req-his-003-no-commit-yet.txtar` for *No commit yet* of REQ-HIS-003: `git init` only; `check --base=main` says that the repository has no commit to compare with, with the hint of contracts/commands.md, exit status 3
- [X] T023 [P] [US1] Write `testdata/scripts/req-his-003-no-commit-in-common.txtar` for *No commit in common* of REQ-HIS-003: an orphan branch `other` (`git checkout -q --orphan other`, its own commit); `check --base=other` on `main` says that `main` and `other` have no commit in common, exit status 3
- [X] T024 [P] [US1] Write `testdata/scripts/req-his-003-a-shallow-clone.txtar` for *A shallow clone* of REQ-HIS-003: an origin with `main` and a `work` branch two commits past their merge base, a clone `--depth 1 --branch work` from its `file://` URL, and `git fetch -q --depth 1 origin main:refs/remotes/origin/main`; `check --base=origin/main` writes the shallow message and hint of contracts/commands.md, with `<head>` the branch `work`, exit status 3
- [X] T025 [P] [US1] Write the unit test of the choice between two copies in `internal/repo/base_test.go`, on repositories built with git in `t.TempDir()`: only a local copy, only a remote one, both with the local one left later, both with the remote one left later, neither left later, the upstream that `main` tracks, HEAD on the target branch, a detached HEAD; each gives the `Ref` and `Commit` of REQ-HIS-002 (data-model.md `Base.Ref`, `Base.Commit`)
- [X] T026 [P] [US1] Add `"base": null` to the expected output of every script that compares the whole JSON of `check` (REQ-DOC-001, contracts/commands.md, *Output*): in the `want.json` of `testdata/scripts/acceptance-18-existence-rules.txtar`, `acceptance-18-node-requirements.txtar` and `acceptance-18-selectors.txtar`, and in `testdata/scripts/req-doc-001-violations-fail.txtar` and `req-out-002-problem-of-a-document-as-data.txtar`, at the place the writer puts it. Search `testdata/` again for `"checked"` so that none is left out

### Implementation for User Story 1

- [X] T027 [US1] In `internal/cli/command.go`, take `--base` out of the arguments of `check` before `fs.Parse`, in a function of its own tagged `// bondstone: REQ-HIS-001` (research R3): up to `--`, `--base` or `-base` alone sets `options.baseTarget`, `--base=<rev>` or `-base=<rev>` sets `options.base`; an argument left over that directly follows a bare `--base` is refused with the message and hint of contracts/commands.md, *Command line*, any other as now. Make the hint of every other bad command line of `check` the one contracts/commands.md gives, naming `--base[=<rev>]`
- [X] T028 [US1] Create `FindBase(root, rev, target string, named bool) (Base, *diag.EnvError)` in `internal/repo/base.go` (data-model.md `FindBase`, research R2), with the git commands of plan.md only, never the network: the commit of HEAD, the revision and the merge base with its two errors (no common commit, and in a shallow clone as `rev-parse --is-shallow-repository` tells) in a function of their own tagged `// bondstone: REQ-HIS-003`; the copy of the target branch that counts (`refs/heads/<target>`, the upstream under `refs/remotes/` that `for-each-ref --format=%(upstream)` gives, else `refs/remotes/origin/<target>`; on the target branch the remote copy; with both, the local one only when its merge base descends from the remote one's by `merge-base --is-ancestor` and differs from it) in a function of its own tagged `// bondstone: REQ-HIS-002`, with `Ref` `main` for a local copy and `<remote>/<branch>` for a remote one. Every message and hint as contracts/commands.md, *Environment errors*, gives them, `<head>` being HEAD's branch or `HEAD` when detached
- [X] T029 [US1] In `internal/diag/report.go` and `internal/diag/json.go`, write the base of a run in functions of their own tagged `// bondstone: REQ-HIS-001`: in text, `Compared with <ref> at <commit>.` on the line before `Checked`, only when `Checked` is written; in JSON, `base`, the object `{"ref": …, "commit": …}` from `Report.Base` or `null`, for `check` whenever `checked` is written (contracts/commands.md, *Output*)
- [X] T030 [US1] In `checkRepo` in `internal/cli/check.go`, once the configuration has loaded without error, call `FindBase` with `options.base`, or with the profile's `target` for `options.baseTarget`; its environment error ends the run with exit status 3 and wins over every diagnostic, as REQ-OUT-004 already decides; a configuration error is reported as now and no base is looked for. Set `Report.Base` with what it found. This is wiring and gets no tag; the existing `REQ-DOC-001` tag stays
- [X] T031 [US1] Run `go test ./internal/repo/... ./cmd/bondstone -run 'Test|TestScripts/(req-his-00[123]|req-doc-001|req-out-00[24]|acceptance-18)'`: all pass but T005, T015 and T020; then `go test ./...`, whose only failures are those three and the `rules` scripts of T003 (depends on T027–T030)

**Checkpoint**: A check against a base runs from end to end, names its base, and reports what a check without one reports.

---

## Phase 4: User Story 2 - Read the base as the change reads it (Priority: P2)

**Goal**: The base commit is read as git stores it, with the configuration of the working tree, by the reader of the working tree, and each node is matched with its base version by id, then by path.

**Independent Test**: *The configuration of the base is not read*, *A trait removed in the change*, the scripts of REQ-HIS-005 that report nothing, *Moved and rewritten* and *Moved* pass now; the others of REQ-HIS-004, 005 and 006 pass once US3, US4 and US6 are done.

### Tests for User Story 2

- [X] T032 [P] [US2] Write `testdata/scripts/req-his-004-a-trait-added-in-the-change.txtar` for *A trait added in the change* of REQ-HIS-004: the pack `notes` in `.bondstone/packs/notes/` with a lifecycle and no `immutable` at the base, a filed note; the change adds `immutable: {statuses: [filed]}` and edits the note's body; `check --base=main` reports `history.immutable` on the note
- [X] T033 [P] [US2] Write `testdata/scripts/req-his-004-a-trait-removed-in-the-change.txtar` for *A trait removed in the change* of REQ-HIS-004: `immutable` at the base, removed in the change with the body of the filed note edited; nothing reported
- [X] T034 [P] [US2] Write `testdata/scripts/req-his-004-the-configuration-of-the-base-is-not-read.txtar` for *The configuration of the base is not read* of REQ-HIS-004: the base profile names `old@^1.0` and `.bondstone/pins.yaml` pins a component not installed; the change corrects both and changes no document; `check --base=main` reports nothing, exit status 0
- [X] T035 [P] [US2] Write `testdata/scripts/req-his-004-a-pack-adopted-in-the-change.txtar` for *A pack adopted in the change* of REQ-HIS-004: a base profile without packs and `docs/adr/ADR-001-x.md` accepted; the change adds `adr` (pinned in the change) and edits the section Decision; `history.immutable` on `ADR-001`, and `! stdout history.new-status`
- [X] T036 [P] [US2] Write `testdata/scripts/req-his-005-crlf-and-a-byte-order-mark-at-the-base.txtar` for *CRLF and a byte-order mark at the base* of REQ-HIS-005: `ADR-001` accepted and `ADR-002` proposed committed through `crlf` and `bom`; the working tree with LF and no mark, `ADR-002` accepted; `check --base=main --format json` reports nothing, exit status 0
- [X] T037 [P] [US2] Write `testdata/scripts/req-his-005-crlf-and-a-byte-order-mark-in-the-working-tree.txtar` for *CRLF and a byte-order mark in the working tree* of REQ-HIS-005: the base with LF, the working tree through `crlf` and `bom` with `ADR-002` rejected; nothing reported, and the output equals (`cmp`) that of a second copy whose working tree has the same text with LF
- [X] T038 [P] [US2] Write `testdata/scripts/req-his-005-git-converts-the-line-endings.txtar` for *Git converts the line endings* of REQ-HIS-005: documents committed with LF, `git config core.autocrlf true`, the working tree checked out again (`rm` the documents, `git checkout -- .`) so that they have CRLF; `check --base=HEAD` reports nothing
- [X] T039 [P] [US2] Write `testdata/scripts/req-his-005-mixed-line-endings-and-no-lf-at-the-end.txtar` for *Mixed line endings and no LF at the end* of REQ-HIS-005: the accepted `ADR-001` committed with LF, then through `mixedeol` and `noeol` in the working tree; nothing reported
- [X] T040 [P] [US2] Write `testdata/scripts/req-his-005-another-repository-at-the-base.txtar` for *Another repository at the base* of REQ-HIS-005: the base holds `docs/example/.bondstone/profile.yaml` and the accepted `docs/example/docs/adr/ADR-001-x.md`, the change deletes `docs/example/`; with `managed: [docs]` and `adr`, nothing about `docs/example/`
- [X] T041 [P] [US2] Write `testdata/scripts/req-his-005-ignored-at-the-base-tracked-all-the-same.txtar` for *Ignored at the base, tracked all the same* of REQ-HIS-005: `.gitignore` lists `docs/adr/ADR-001-x.md`, committed with `git add -f`; the change deletes it; `history.immutable` on `ADR-001`
- [X] T042 [P] [US2] Write `testdata/scripts/req-his-006-moved-and-rewritten.txtar` for *Moved and rewritten* of REQ-HIS-006: the proposed `docs/adr/ADR-001-use-sqlite.md` moved to `docs/adr/ADR-001-store-habits-locally.md`, its title and every section rewritten, accepted; nothing reported
- [X] T043 [P] [US2] Write `testdata/scripts/req-his-006-moved-with-a-step-that-is-not-allowed.txtar` for *Moved, with a step that is not allowed* of REQ-HIS-006: the rejected `docs/adr/ADR-002-sync.md` moved to `docs/adr/ADR-002-sync-habits.md` and accepted; `history.step` on `ADR-002` at the line of its `status` in the new file, and no `history.new-status` or `history.deleted`
- [X] T044 [P] [US2] Write `testdata/scripts/req-his-006-another-id-at-the-same-path.txtar` for *Another id at the same path* of REQ-HIS-006: `id: ADR-007` written in `docs/adr/ADR-001-x.md`; `history.immutable` on `ADR-007` saying that it had the id `ADR-001` at the base (contracts/diagnostics.md), `id.place`, and no `history.deleted`
- [X] T045 [P] [US2] Write `testdata/scripts/req-his-006-items-by-their-ids.txtar` for *Items by their ids* of REQ-HIS-006: the pack `capability`, `REQ-HAB-001` active, `REQ-HAB-002` removed, `REQ-HAB-003` planned at the base; the change reorders them 3, 2, 1, makes `REQ-HAB-003` active with tagged code (`code.include`) and `REQ-HAB-002` active; of the checks of history only `history.step` on `REQ-HAB-002`
- [X] T046 [P] [US2] Write the unit test of `AtCommit` in `internal/repo/commit_test.go`, on a repository built with git in `t.TempDir()`: the file set of a commit, a symbolic link (mode `120000`) never read through, a submodule entry and a folder with `.bondstone/profile.yaml` among `Others`, a blob committed with CRLF and a byte-order mark read as stored whatever `core.autocrlf` says, `Present` for a file deleted from the working tree since, and `Close` ending the batch process (data-model.md, *Repo at a commit*, `Entry.Object`)

### Implementation for User Story 2

- [X] T047 [US2] Create `internal/repo/commit.go` with `AtCommit(root, commit string) (*Repo, *diag.EnvError)` (research R1, data-model.md): its file set from `git ls-tree -r -z --full-tree <commit>`, each entry's path, mode and blob id into `Entry.Object`, with `findOthers` run on that list, in a function tagged `// bondstone: REQ-HIS-005`; and the read of a blob's bytes as stored through one `git cat-file --batch` process started on the first `Read` and ended by `Close`, in a function tagged `// bondstone: REQ-HIS-005`. In `internal/repo/repo.go`, make `Read` and `Present` go to these at a commit (`Present` is "in the file set"), and give `Close` to every `Repo`, which does nothing in the working tree; a symbolic link is never read at a commit, as in the working tree
- [X] T048 [US2] In `internal/cli/check.go`, read the base graph in a function of its own tagged `// bondstone: REQ-HIS-004`: `AtCommit(root, base.Commit)`, then `documents.Check(baseRepo, m)` with the model of the working tree and nothing of the base's `.bondstone/`, keeping its diagnostics apart, never reported; close the base repository when the run ends. Call it from `checkRepo` when a base was found, then `history.Check(m, head, base, baseDiags, headRepo, baseRepo)`, whose diagnostics go through the gate with every other (wiring, no tag) (depends on T047)
- [X] T049 [US2] In `internal/history/history.go`, match the two graphs in a function of its own tagged `// bondstone: REQ-HIS-006` (research R5): by id, documents with documents and items with items, the duplicates of an id paired in the order of their paths; then the documents left on both sides by their exact path; what is left is new on the head side and deleted on the base side; items by their own ids wherever their document lies; never `git diff` or its rename detection. Fill `matching` (data-model.md `pairs`, `added`, `deleted`, `skipped`) (depends on T048)
- [X] T050 [US2] Run `go test ./internal/repo/... ./cmd/bondstone -run 'Test|TestScripts/req-his-00[1-6]'`: T033, T034, T036–T040, T042 pass now, and those of US1 that report nothing still pass; then `go test ./...` (depends on T047–T049)

**Checkpoint**: The base is a graph read as the working tree is read, and every node has its base version or none.

---

## Phase 5: User Story 3 - Keep statuses on their lifecycle (Priority: P3)

**Goal**: A new node starts only where its type lets new ones start, a status moves only along its steps, and a node deleted before its lifecycle ends is pointed out.

**Independent Test**: The scripts of REQ-HIS-007, 008 and 009 and `acceptance-15-start-statuses.txtar` pass, and *Moved, with a step that is not allowed* and *Items by their ids* of REQ-HIS-006; *Decisions deleted* passes once US4 is done.

### Tests for User Story 3

- [X] T051 [P] [US3] Write `testdata/scripts/req-his-007-start-statuses.txtar` for *Start statuses* of REQ-HIS-007: `adr` and `cli` from the installed library, `code.include`, a base with the experimental `CMD-add` and its tagged code; the change adds the stable `CMD-export` with tagged code and its section Machine output, the planned `CMD-log` without code, the complete superseded `ADR-001` and the complete accepted `ADR-002`; `check --base=main --format json`: of the checks of history only `history.new-status` on `CMD-export` and `ADR-001`, each at the line of its `status`, with the message of contracts/diagnostics.md, exit status 1
- [X] T052 [P] [US3] Write `testdata/scripts/acceptance-15-start-statuses.txtar` for acceptance 15 of section 17 of `docs/design.md`, on a small repository of its own with `adr` and `cli` from the installed library and a base that holds one command and one decision: the change adds a stable command and a superseded decision, and `check --base=main --format json`, compared with `want.json` (the commit id written with `expand`), holds the two `history.new-status` errors with their messages and hints, besides only what the other checks say of these documents, and exit status 1. Its first two lines are `# Acceptance: 15. Start statuses` and `# Against its base: a new command and a new decision`
- [X] T053 [P] [US3] Write `testdata/scripts/req-his-007-without-new.txtar` for *Without new* of REQ-HIS-007: the pack `notes`, `lifecycle: {statuses: [draft, filed]}` without `new`; the change adds `NOTE-1` filed and `NOTE-2` draft; `history.new-status` on `NOTE-1` only
- [X] T054 [P] [US3] Write `testdata/scripts/req-his-007-an-item-with-its-default-status.txtar` for *An item with its default status* of REQ-HIS-007: the pack `tasks`, type `list` and item type `task` with `statuses: [open, done]`, `new: [open]`, `default: done`; a list with `T-1` without a status line and `T-2` with `status: open`; `history.new-status` on `T-1` at its heading, nothing on `T-2`
- [X] T055 [P] [US3] Write `testdata/scripts/req-his-007-a-requirement-with-its-default-status.txtar` for *A requirement with its default status* of REQ-HIS-007: `capability` from the installed library, the change adds a requirement without a status line, with tagged code; nothing about it
- [X] T056 [P] [US3] Write `testdata/scripts/req-his-007-a-file-of-another-tool.txtar` for *A file of another tool* of REQ-HIS-007: the adapter `tracker` with `stories/{id}.md`, status under `state`, `lifecycle: {statuses: [open, closed]}`; the change adds a story with `state: closed`; nothing about it
- [X] T057 [P] [US3] Write `testdata/scripts/req-his-007-another-type.txtar` for *Another type* of REQ-HIS-007: the packs `a` (`memo`, `open`, `closed`) and `b` (`record`, `received`, `filed`, `new: [received]`), both at `docs/records/{id}.md` with `R-{n}`; `R-1` a closed memo at the base, a filed record now; `history.new-status` on `R-1`
- [X] T058 [P] [US3] Write `testdata/scripts/req-his-007-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-HIS-007: two copies of the repository of T051, every document of the second's change through `crlf` and `bom`; the outputs of `check --base=main --format json` are identical (`cmp`), the commit ids made equal by committing both with the same `GIT_AUTHOR_DATE`, `GIT_COMMITTER_DATE` and identity, or replaced before `cmp`
- [X] T059 [P] [US3] Write `testdata/scripts/req-his-008-steps-that-are-not-allowed.txtar` for *Steps that are not allowed* of REQ-HIS-008: `adr`, `ADR-001` rejected, `ADR-002` proposed, `ADR-003` accepted at the base; the change makes them accepted, deprecated and proposed; `history.step` on `ADR-001` and `ADR-003` at the line of their `status`, naming the next statuses as contracts/diagnostics.md writes them (`…; rejected is final` for `ADR-001`), nothing about `ADR-002`
- [X] T060 [P] [US3] Write `testdata/scripts/req-his-008-several-steps-in-one-change.txtar` for *Several steps in one change* of REQ-HIS-008: `cli`, the planned `CMD-log` at the base, stable with tagged code and its section Machine output in the change; no `history.step`
- [X] T061 [P] [US3] Write `testdata/scripts/req-his-008-the-status-of-an-item.txtar` for *The status of an item* of REQ-HIS-008: `capability`, `REQ-HAB-002` removed and `REQ-HAB-003` planned at the base; the change makes `REQ-HAB-002` active and `REQ-HAB-003` removed; `history.step` on `REQ-HAB-002` at its line `status: active`, nothing about `REQ-HAB-003`
- [X] T062 [P] [US3] Write `testdata/scripts/req-his-008-a-default-status-at-the-base.txtar` for *A default status at the base* of REQ-HIS-008: a requirement without a status line at the base, `status: planned` added below its heading; `history.step` at that line
- [X] T063 [P] [US3] Write `testdata/scripts/req-his-008-a-lifecycle-without-steps.txtar` for *A lifecycle without steps* of REQ-HIS-008: `notes` without `steps`, a filed note made a draft; nothing reported
- [X] T064 [P] [US3] Write `testdata/scripts/req-his-008-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-HIS-008: two copies of the repository of T059, the second's base committed through `crlf` and `bom`; identical outputs of `check --base=main --format json`, the commit ids made equal or replaced as in T058
- [X] T065 [P] [US3] Write `testdata/scripts/req-his-009-decisions-deleted.txtar` for *Decisions deleted* of REQ-HIS-009: `adr`, `ADR-001` accepted, `ADR-002` proposed, `ADR-003` rejected, `ADR-004` accepted at the base, the first three deleted; `history.deleted` on `ADR-001` and `ADR-002` at their base files without a line, `history.immutable` on `ADR-001` and `ADR-003`, exit status 1
- [X] T066 [P] [US3] Write `testdata/scripts/req-his-009-a-requirement-deleted.txtar` for *A requirement deleted* of REQ-HIS-009: `capability`, `REQ-HAB-002` active and `REQ-HAB-003` removed at the base; the change deletes both headings with what is below them and the code tagged for `REQ-HAB-002`; one `history.deleted` on `REQ-HAB-002` at the capability's file, exit status 0
- [X] T067 [P] [US3] Write `testdata/scripts/req-his-009-a-lifecycle-without-steps.txtar` for *A lifecycle without steps* of REQ-HIS-009: `notes` without `steps`, a draft note deleted; nothing reported
- [X] T068 [P] [US3] Write the unit test of `reachable(lc, from, to)` in `internal/history/lifecycle_test.go`: one step, a chain of several, a cycle, a status with no next step, a lifecycle without `steps`

### Implementation for User Story 3

- [X] T069 [US3] Create `internal/history/lifecycle.go` (research R6), with the message and hint of contracts/diagnostics.md for each: `newStatus` tagged `// bondstone: REQ-HIS-007`, for each added node, or matched node whose base type is another type, of a type that is not `Adapted()` and has a lifecycle, whose status is known: the allowed statuses are `Lifecycle.New`, else the first status; `steps` and `reachable` tagged `// bondstone: REQ-HIS-008`, for each pair of the same type, not `Adapted()`, with `Steps`, both statuses known and different, a breadth-first walk from the base status; `deletions` tagged `// bondstone: REQ-HIS-009`, for each deleted node, document or item, whose type has `Steps` and whose base status has a next step, a warning at `text.FileOnly` of its document's base path. The place of a node's status, `StatusPlace` when it has a line, else its `Heading`, is a helper without a tag. Call the three from `history.Check` (depends on T049)
- [X] T070 [US3] Run `go test ./internal/history/... ./cmd/bondstone -run 'TestScripts/(req-his-00[6-9]|acceptance-15)'`: all pass but *Decisions deleted*, which waits for US4; then `go test ./...` (depends on T069)

**Checkpoint**: A new command cannot appear as stable, a new decision cannot appear as superseded, and no status skips its steps.

---

## Phase 6: User Story 4 - Keep immutable documents unchanged (Priority: P4)

**Goal**: A document immutable in its status at the base changes only in the fields its type allows, is not deleted, and keeps its id.

**Independent Test**: The scripts of REQ-HIS-010 pass, and so does every script of US1 to US3 that expects `history.immutable`, *A trait added in the change* and *Decisions deleted* among them.

### Tests for User Story 4

- [X] T071 [P] [US4] Correct the scripts whose `rules` output counts the built-in checks exactly, now that T003 added five, such as `testdata/scripts/req-rul-019-*.txtar`, so that they hold the new count; search `testdata/` for `built-in checks` so that none is left out. (This task sits here because the scripts of `rules` run with every story; it changes no scenario.)
- [X] T072 [P] [US4] Write `testdata/scripts/req-his-010-the-text-edited.txtar` for *The text edited* of REQ-HIS-010: `adr`, the accepted `ADR-001` whose line 16 is in the section Decision, that line edited; `history.immutable` at line 16, with the supersedable hint of contracts/diagnostics.md, exit status 1
- [X] T073 [P] [US4] Write `testdata/scripts/req-his-010-the-fields-that-may-change.txtar` for *The fields that may change* of REQ-HIS-010: `adr`, whose type allows `status` and `owner`; `ADR-002` gets another owner, `ADR-001` is superseded by a new accepted `ADR-003`; nothing reported
- [X] T074 [P] [US4] Write `testdata/scripts/req-his-010-frontmatter-written-differently.txtar` for *Frontmatter written differently* of REQ-HIS-010: the accepted `ADR-001` with `date: 2026-11-02`; its keys reordered, `date: "2026-11-02"`, a comment line added; nothing reported
- [X] T075 [P] [US4] Write `testdata/scripts/req-his-010-a-field-or-a-link-added.txtar` for *A field or a link added* of REQ-HIS-010: `release` and `adr`; the released `1.0.0` gets `date: 2026-11-03`, the accepted `ADR-002` gets `supersedes: ADR-001`; `history.immutable` on `1.0.0` at `date` and on `ADR-002` at `supersedes`, besides what the other checks say of `ADR-001`
- [X] T076 [P] [US4] Write `testdata/scripts/req-his-010-not-immutable-yet.txtar` for *Not immutable yet* of REQ-HIS-010: the proposed `ADR-001` rewritten and accepted; nothing reported
- [X] T077 [P] [US4] Write `testdata/scripts/req-his-010-moved.txtar` for *Moved* of REQ-HIS-010: the accepted `docs/adr/ADR-001-use-sqlite.md` renamed to `docs/adr/ADR-001-store-habits-locally-with-sqlite.md`, nothing else; nothing reported
- [X] T078 [P] [US4] Write `testdata/scripts/req-his-010-deleted.txtar` for *Deleted* of REQ-HIS-010: the rejected `docs/adr/ADR-003-sync.md` deleted; `check --base=main --format json` holds `history.immutable` with `node` `"ADR-003"`, `file` `"docs/adr/ADR-003-sync.md"` and `line` `null`, and no `history.deleted`
- [X] T079 [P] [US4] Write `testdata/scripts/req-his-010-line-endings-a-byte-order-mark-and-the-lf-at-the-end.txtar` for *Line endings, a byte-order mark and the LF at the end* of REQ-HIS-010: the accepted `ADR-001` with LF at the base, through `crlf`, `bom` and `noeol` in the change; nothing reported; then one word of its section Decision changed as well, `history.immutable` at the same line as in a copy with LF
- [X] T080 [P] [US4] Write the unit test of the comparison of frontmatter values in `internal/history/immutable_test.go` (research R7, data-model.md, *A frontmatter value as compared*): a quoted and a plain scalar equal, a `many` field as one scalar equal to a list of it, lists item by item, maps whatever the key order, a link key by its target ids in order, comments and key order never counting

### Implementation for User Story 4

- [X] T081 [US4] Create `internal/history/immutable.go` (research R7), with the messages and hints of contracts/diagnostics.md: `immutable` tagged `// bondstone: REQ-HIS-010`, for each pair, and each deleted base document, whose base type has `immutable` and whose base status is one of its statuses, reporting once at the first difference, in the order deleted (at the base file, no line, `it is deleted`), frontmatter in the head's key order (a key not allowed that was added or whose value differs, `id` included with the base id in the message), a key of the base that the head lacks, then the body from `BodyStart` of each `text.Source` line by line; the allowed fields are the trait's `fields`, or `status` alone; the place of a document is never compared; the hint is the supersedable one where the type is `supersedable`. Write the comparison of two frontmatter values as a function of its own tagged `// bondstone: REQ-HIS-010`. Call `immutable` from `history.Check` after the lifecycle checks (depends on T069)
- [X] T082 [US4] Run `go test ./internal/history/... ./cmd/bondstone -run 'TestScripts/(req-his-0|req-rul-019)'`: every script of REQ-HIS-001 to 010 passes; then `go test ./...` (depends on T071, T081)

**Checkpoint**: A decision once accepted is replaced, never rewritten.

---

## Phase 7: User Story 5 - Count companions as part of their document (Priority: P5)

**Goal**: A document with a derived status gets its status at the base from its companions as they were there, and changing a companion of an immutable document changes it.

**Independent Test**: The scripts of REQ-HIS-011 pass.

### Tests for User Story 5

- [X] T083 [P] [US5] Write `testdata/scripts/req-his-011-a-task-added-to-a-closed-memo.txtar` for *A task added to a closed memo* of REQ-HIS-011: a pack of the repository with the type `memo` exactly as REQ-HIS-011 gives it; `M-1` with only ticked tasks, `- [x] e` added to its `tasks.md`; `history.immutable` on `M-1` at that line of `docs/memos/M-1/tasks.md`, with the message `docs/memos/M-1/tasks.md changed` of contracts/diagnostics.md
- [X] T084 [P] [US5] Write `testdata/scripts/req-his-011-closing-a-memo.txtar` for *Closing a memo* of REQ-HIS-011: `M-2` with one open task, ticked in the change with the body of `memo.md` edited; nothing reported
- [X] T085 [P] [US5] Write `testdata/scripts/req-his-011-a-companion-deleted.txtar` for *A companion deleted* of REQ-HIS-011: the closed `M-3`, its `tasks.md` deleted; `history.immutable` on `M-3` at `docs/memos/M-3/tasks.md`, without a line
- [X] T086 [P] [US5] Write `testdata/scripts/req-his-011-crlf-and-a-byte-order-mark-in-a-companion.txtar` for *CRLF and a byte-order mark in a companion* of REQ-HIS-011: the closed `M-4`, its `tasks.md` through `crlf` and `bom`; nothing reported

### Implementation for User Story 5

- [X] T087 [US5] In `internal/history/immutable.go`, write `companions` as a function of its own tagged `// bondstone: REQ-HIS-011` (research R8): the files that the `exists` and `tasks-done` entries of the type's `derived-status` name, relative to the document's folder at the base and at the head, without the document's own file; present on one side only is a change at the companion's file (`was added`, `was deleted`); on both, their text through `text.Source` line by line, the first that differs being the place; a companion that cannot be read counts as changed at its file. Call it from `immutable` after the body, so that the diagnostic stays once per document. The status at the base is the one `derive` computed on the base graph, and needs no code here (depends on T081)
- [X] T088 [US5] Run `go test ./cmd/bondstone -run 'TestScripts/req-his-011'`: all pass; then `go test ./...` (depends on T087)

**Checkpoint**: A finished, immutable document cannot be reopened through its task list.

---

## Phase 8: User Story 6 - List the nodes whose base cannot be read (Priority: P6)

**Goal**: A node whose base version the current configuration cannot read is listed as info and left out of the checks of steps and immutability.

**Independent Test**: The scripts of REQ-HIS-012 pass, and every script of REQ-HIS-001 to 011.

### Tests for User Story 6

- [X] T089 [P] [US6] Write `testdata/scripts/req-his-012-a-status-renamed-in-the-change.txtar` for *A status renamed in the change* of REQ-HIS-012: the pack `notes` with `open`, `done` and the step from `open` to `done`, `NOTE-1` and `NOTE-2` done; the change renames `done` to `closed` in the pack and both notes; `check --base=main --strict` reports `history.unreadable-base` as info on both, each saying that the status `done` at the base is no status of `note`, no `history.step`, exit status 0
- [X] T090 [P] [US6] Write `testdata/scripts/req-his-012-not-utf-8-at-the-base.txtar` for *Not UTF-8 at the base* of REQ-HIS-012: the accepted `ADR-001` committed with its title through `latin1`; the change writes it in UTF-8 and edits its section Decision; `history.unreadable-base` on `ADR-001` saying that its file at the base is not UTF-8, and no `history.immutable`
- [X] T091 [P] [US6] Write `testdata/scripts/req-his-012-a-type-renamed-in-the-change.txtar` for *A type renamed in the change* of REQ-HIS-012: `ADR-001` stating `type: decision` at the base, `type: adr` and an edited section Decision now; `history.unreadable-base` saying that `decision` is no document type in use, and no `history.immutable`
- [X] T092 [P] [US6] Write `testdata/scripts/req-his-012-a-symbolic-link-at-the-base.txtar` for *A symbolic link at the base* of REQ-HIS-012: `docs/adr/ADR-002-y.md` committed as a symbolic link with `gitlink`, as `testdata/scripts/req-doc-002-a-symbolic-link.txtar` makes it, so that it runs where that script runs; the change makes it a regular file with the accepted `ADR-002`; `history.unreadable-base` saying that its file at the base is a symbolic link
- [X] T093 [P] [US6] Write `testdata/scripts/req-his-012-nothing-to-check.txtar` for *Nothing to check* of REQ-HIS-012: `notes` without `steps` and `immutable`, `NOTE-1` not UTF-8 at the base and in UTF-8 now; nothing about `NOTE-1`

### Implementation for User Story 6

- [X] T094 [US6] In `internal/history/history.go`, write `unreadable` as a function of its own tagged `// bondstone: REQ-HIS-012` (research R9, R5 step 3): a head document left unmatched whose path held a document file at the base that the base read did not load, and a pair whose base status is not known while its type has a lifecycle, has an unreadable base version; when the head type has `Steps` or `immutable`, report `history.unreadable-base` on the node at its head file with the message and hint of contracts/diagnostics.md, the reason being the message of the first `document.*` diagnostic of the base read at that path, or `the status <raw> at the base is no status of <type>` from the raw value of the base. Put such a document and its items in `matching.skipped`, so that no other check of history runs on them and they are neither new nor deleted. Call it from the matching, before the other checks (depends on T049, T081)
- [X] T095 [US6] Run `go test ./internal/history/... ./cmd/bondstone -run 'TestScripts/req-his-0'`: every script of REQ-HIS-001 to 012 passes; then `go test ./...` (depends on T094)

**Checkpoint**: Every check of history runs; a change that renames a status or a type passes and says what it did not compare.

---

## Phase 9: User Story 7 - Explain and waive the checks of history (Priority: P7)

**Goal**: `explain` and `rules` show the new checks, each saying that only a check against a base runs it, and a waiver of one is never reported as unused.

**Independent Test**: `TestEveryCheckIsExplained`, `TestEveryDiagnosticHasAHint` and the scripts of REQ-CFG-037 and REQ-RUL-019 pass.

### Tests for User Story 7

- [X] T096 [P] [US7] Write `testdata/scripts/req-cfg-037-a-check-of-history.txtar` for *A check of history* of REQ-CFG-037: `adr`, the complete accepted `ADR-001` committed on `main` and untouched on `work`, a waiver of `history.immutable` on `ADR-001` until 2027-06-30; neither `check --date 2027-01-01` nor `check --date 2027-01-01 --base=main` says anything about the waiver
- [X] T097 [P] [US7] In `internal/diag/checks_test.go`, make `TestEveryCheckIsExplained` hold the changed scenario *Every built-in check is explained* of REQ-OUT-005: `history.new-status`, `history.step` and `history.immutable` at error, `history.deleted` at warn and `history.unreadable-base` at info in `want`; the explanation of each `history.*` check says that it runs only in a check against a base, as `In a check against a base` at the start of its `Fires`; no `history.*` check is marked as varying
- [X] T098 [P] [US7] In `cmd/bondstone/hints_test.go`, make `TestEveryDiagnosticHasAHint` hold the changed scenario *Every diagnostic has a hint* of REQ-OUT-005: add `req-his-*.txtar` to the scripts it runs, and check that the second run as JSON keeps `--base` and `--base=<rev>` as the script gave them, so that the diagnostics of history are among those it reads

### Implementation for User Story 7

- [X] T099 [US7] In `internal/gate/gate.go`, in the function already tagged `REQ-CFG-037`, report no `waiver.unused` for a waiver whose rule starts with `history.`, beside the exception for diff rules; a waiver of a `history.*` check still drops its violations (research R10). Make the explanation of `waiver.unused` in `internal/diag/checks.go` say that a waiver of a check of history, which only a check against a base runs, is not reported for dropping nothing either
- [X] T100 [US7] Run `go test ./internal/diag/... ./cmd/bondstone -run 'TestEveryDiagnosticHasAHint|TestScripts/(req-cfg-037|req-rul-019|req-rul-021|req-out-005)'`, and check by hand that `explain history.immutable` and `rules` show the five checks at their severities; all pass; then `go test ./...` (depends on T099)

**Checkpoint**: An agent can ask what each check of history asks, and a waiver of one is never noise.

---

## Phase 10: User Story 8 - Run fixtures with a base (Priority: P8)

**Goal**: A fixture with a base commits its base, then its head, and runs as `check --base`; only one whose head configuration has an active diff rule is skipped.

**Independent Test**: The scripts of REQ-FXT-001 to 007 pass; `TestFixturesOfTheLibrary` passes once T117 fixed what the library's fixtures need.

### Tests for User Story 8

- [X] T101 [P] [US8] Change `testdata/scripts/req-fxt-001-a-pack-whose-fixtures-pass.txtar` to the changed scenario *A pack whose fixtures pass* of REQ-FXT-001: `src/packs/adr` with all its fixtures, with and without a base (`source library/packs/adr src/packs/adr`); one `pass` line per fixture and `10 fixtures: 10 passed, 0 failed, 0 skipped`, exit status 0
- [X] T102 [P] [US8] Change `testdata/scripts/req-fxt-002-what-a-fixture-lacks.txtar` to the changed scenario *What a fixture lacks* of REQ-FXT-002: a fixture whose `base/` holds no profile added; seven `config.invalid` errors, the new one at `<fixture>/base` with the message and hint of contracts/commands.md, *pack test*; no fixture runs, exit status 2
- [X] T103 [P] [US8] Write `testdata/scripts/req-fxt-003-a-fixture-with-a-base.txtar` for *A fixture with a base* of REQ-FXT-003: `adr` of the library in `src/`, a fixture whose base holds the accepted `ADR-001` and whose head edits its section Decision, expecting `history.immutable` on `ADR-001`; it passes; a copy with `expect: []` fails and lists `history.immutable` as reported and not expected
- [X] T104 [P] [US8] Write `testdata/scripts/req-fxt-003-a-base-with-crlf-and-a-byte-order-mark.txtar` for *A base with CRLF and a byte-order mark* of REQ-FXT-003: a fixture of `adr` whose `base/` has the accepted `ADR-001` and the proposed `ADR-002` with LF and whose `head/` has the same text through `crlf` and `bom` with `ADR-002` accepted, expecting nothing; and a copy the other way round; `pack test` on each passes both
- [X] T105 [P] [US8] Change `testdata/scripts/req-fxt-005-a-pack-with-both.txtar` to the changed scenario *A pack with both* of REQ-FXT-005: `pack test library/packs/adr` runs all ten fixtures, lists `accepted-edited`, `decided-deleted`, `start-status`, `status-step` and `supersede-passes` as passed, `10 fixtures: 10 passed, 0 failed, 0 skipped`, exit status 0
- [X] T106 [P] [US8] Write `testdata/scripts/req-fxt-005-a-preset-with-diff-rules.txtar` for *A preset with diff rules* of REQ-FXT-005: `source library/presets/starter …` with the installed library; `pack test` lists `exempted`, `passes` and `spec-forgotten` as `skip … : it needs diff rules, which this engine does not run yet` and writes `3 fixtures: 0 passed, 0 failed, 3 skipped`, exit status 0
- [X] T107 [P] [US8] Write `testdata/scripts/req-fxt-005-a-diff-rule-that-is-ignored.txtar` for *A diff rule that is ignored* of REQ-FXT-005: a pack `notes` with a fixture with a base whose head profile has the diff rule `specs-updated` and `severities: {profile/specs-updated: ignore}`; the fixture runs against its base and passes or fails by its `expect`, never skipped
- [X] T108 [P] [US8] Change `testdata/scripts/req-fxt-007-pass-fail-and-skip-as-data.txtar` to the changed scenario *Pass, fail and skip as data* of REQ-FXT-007: the fixture with a base gets a head profile with a diff rule, and its entry has `result` `"skip"` with the reason of contracts/commands.md
- [X] T109 [P] [US8] In `cmd/bondstone/repository_test.go`, make `TestFixturesOfTheLibrary` hold the changed scenario *The library* of REQ-FXT-008: no fixture fails, and the skipped ones are exactly the fixtures with a base of `bug-capability`, `change-capability`, `starter` and `starter-cli`, each with the reason of contracts/commands.md, and no other; its tag stays

### Implementation for User Story 8

- [X] T110 [US8] In `internal/fixtures/read.go`, in the reader already tagged `REQ-FXT-002`, refuse a fixture with `base/` and no `base/.bondstone/profile.yaml` as `config.invalid` at `<fixture>/base`, with the message and hint of contracts/commands.md (research R11)
- [X] T111 [US8] In `internal/fixtures/repo.go`, make `build` commit `base/` first, note its id, remove every file but `.git`, copy `head/`, then `git add -A` and `git commit --allow-empty` with the fixture's `message` or `Change`, all with the settings it already uses (REQ-FXT-006), in a function of its own tagged `// bondstone: REQ-FXT-003`, and return the base commit's id (data-model.md `internal/fixtures`)
- [X] T112 [US8] Add `Model.HasActiveDiffRule() bool` to `internal/config/severities.go`, tagged `// bondstone: REQ-FXT-005`: a diff rule in use, of the profile, its presets, packs or bridges, whose effective severity is not `ignore` (data-model.md `internal/config`)
- [X] T113 [US8] In `internal/fixtures/find.go`, give `CheckFunc` the base and the result `diffRules` (data-model.md `CheckFunc`), and in the function already tagged `REQ-FXT-005` skip a fixture only when it has a base and its head configuration has an active diff rule, with `SkipReason` `it needs diff rules, which this engine does not run yet`, dropping its diagnostics; a fixture without a base is never skipped. In `internal/cli/packtest.go`, pass the base id to `checkRepo` as `--base=<id>` does, and return `HasActiveDiffRule()` of the loaded model (wiring, no tag) (depends on T030, T111, T112)
- [X] T114 [US8] Run `go test ./internal/fixtures/... ./cmd/bondstone -run 'TestScripts/req-fxt-'`: all pass; then `go test ./...`, where only `TestFixturesOfTheLibrary` may wait for T117 (depends on T110–T113)

**Checkpoint**: A component shows what it asks of a change with a fixture that has a base, and the library's fixtures with a base run.

---

## Phase 11: User Story 9 - Check within seconds (Priority: P9)

**Goal**: A check takes under 2 seconds without a base and under 5 seconds against one, on 1,000 documents and 10,000 code files.

**Independent Test**: `TestCheckWithinSeconds` passes.

### Tests for User Story 9

- [X] T115 [US9] Write `TestCheckWithinSeconds` in `cmd/bondstone/repository_test.go` for *Fast* of REQ-HIS-013 and acceptance 20 of section 17 of `docs/design.md` (research R12), tagged `// bondstone: REQ-HIS-013`, its comment naming both: in `t.TempDir()`, generate a repository with the full profile (header of this file: `extends: [starter-cli@^1.0]`, `adapters: [speckit@^1.0]`, the two diff rules of `starter-cli` raised to errors, `target: main`, `managed: [docs]`, `code.include` over the code), the library installed beside the engine and `bondstone update` run; 1,000 valid documents of the types of `starter-cli` and features of `speckit`, among them capabilities with requirements, decisions, commands, bugs and a release; 10,000 code files, many tagged for active requirements and commands; committed on `main`; a branch that changes 100 of those files, documents and code, each status along its steps, with a change record among them. Time the engine binary, started as a process as the harness's `engine` places it, over the whole run of `check` and of `check --base=main`; fail when the first takes 2 seconds or more or the second 5 seconds or more, and when either ends with exit status 2 or 3. Say in AGENTS.md that it holds REQ-HIS-013 (T121)

### Implementation for User Story 9

- [X] T116 [US9] Run `go test ./cmd/bondstone -run TestCheckWithinSeconds -v` and note both times. When one is over its limit, profile the engine on the generated repository (`go test -cpuprofile`, or a build with `pprof`) and fix what is slow in the code, such as reading the base through one batch process and never reading code at the base; never by loosening the test or the requirement. Run it again on Linux with git 2.25 and on Windows in CI (depends on T115)

**Checkpoint**: Every user story is done; `check --base` is fit for a commit hook and an agent's stop hook.

---

## Phase 12: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, its example, `scripts/verify.sh`, CI and the Spec Kit companion catch up with what the engine can do from now on: compare with a base commit (statuses on their lifecycle, immutable documents and their companions, unreadable base versions), and run fixtures with a base.

- [X] T117 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*` now runs the fixtures with a base too. Run it, and fix every fixture of `library/` that this build's checks change (the 15 of `adr`, `bug`, `capability`, `cli`, `release` and `change-adr` that now run, and any without a base whose `expect` a check of history changes), in the fixture's files, never in a manifest or a template, so that no pin moves (REQ-CMP-004 *Other files do not count*); where a fixture shows the engine wrong, fix the engine. In its header comment, say that `pack test` runs every fixture of every pack, bridge, adapter and preset of `library/`, with a base or without, and list by component the fixtures it skips because their configuration has diff rules, as `pack test` names them: `bug-capability` exempted, passes and scenario-missing; `change-capability` capability-forgotten; `starter` exempted, passes and spec-forgotten; `starter-cli` exempted, passes and unrecorded. Then `TestFixturesOfTheLibrary` passes (depends on T113)
- [X] T118 Make `scripts/verify.sh` check against the base it is given (research R12): `scripts/verify.sh [<base branch>]`; with a base branch, `bondstone check --base=<base>`, or `--base=origin/<base>` when only that exists, instead of `bondstone check`, and the example checked against its own state at the merge base: in a scratch folder, a repository with `git archive <merge base> example` committed, then the current `example/` committed over it, checked with `--base=HEAD~1` after `update --restore`; without an argument, both checked without a base. Keep every step running when one fails, and the usage line and header comment saying all this (depends on T117)
- [X] T119 Make `.github/workflows/ci.yml` check against the branch a pull request goes to: in both jobs, pass `github.base_ref` on a pull request and `bondstone-v01` on a push, and no argument on a pull request whose head is the target branch `bondstone-v01` (`github.head_ref == 'bondstone-v01'`), which is then checked without a base; keep `fetch-depth: 0`, so that the merge base is in the clone (depends on T118)
- [X] T120 Move what the engine can do from now on from the full profile to the active one: the full profile of section 16.3 of `docs/design.md` (`starter-cli`, the adapter `speckit`, the two rules of `starter-cli` raised to errors, `target: bondstone-v01`) has been the active one since build adapter, so no key moves. Rewrite the comment at the top of `.bondstone/profile.yaml`: `bondstone check --base` compares this repository with its target branch `bondstone-v01`, so that statuses move along their steps and accepted decisions stay as they were; the two rules it raises to errors are diff rules, which a later build runs against that base. Change no severity, waiver or `not-documents` entry
- [X] T121 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Build and run* adds `"$p/bin/bondstone" check --base=bondstone-v01`, which checks this repository against its target branch; *Tests* says that `scripts/verify.sh` takes the base branch as an optional argument and checks against it, the example against its own state at the merge base, and without it checks without a base, that CI passes the branch a pull request goes to, names the harness command `rev`, how a script with a base builds its history with git 2.25 (`symbolic-ref HEAD refs/heads/main`, no `init -b`), and names `TestCheckWithinSeconds` among the Go tests that hold a scenario no script can hold; *Tag text* names REQ-HIS-013, tagged on `TestCheckWithinSeconds`, beside REQ-FXT-008 and REQ-ADP-009; *git* names the git commands this build adds, all in 2.25.
  - `docs/format.md`, section 11 *Fixtures*, item 2: a fixture with a base is skipped only when its head configuration has a diff rule at a severity other than `ignore`, since diff rules do not run yet; and wherever it says that bondstone does not yet check against a base.
  - `specs/007-history/quickstart.md`, where a count, a message or an output differs from what the engine writes.
- [X] T122 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01` and `bondstone check` at the root, and the check of the example against its base as T118 runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, until both report no error and no warning, every feature of `specs/` included, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, and this feature, implemented and in no release. Never add a severity, `ignore`, a waiver or a `not-documents` entry, and never run `bondstone update`, to make the check pass: ask the user instead (depends on T117, T118, T120)
- [X] T123 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, which compare with a base:
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening says that `bondstone check --base` also compares the repository with the commit where the work left the target branch, or with `--base=<rev>`: a new node starts in a status that `new` allows, a status moves only along `steps`, a node deleted before its lifecycle ends is a warning, an immutable document and the files its derived status reads change only in the fields its type allows, and a node whose base the current configuration cannot read is listed as info; and that `bondstone pack test` runs fixtures with a base, and skips only those whose configuration has diff rules.
    - *Steps*: the row *Check* says `bondstone check --base`, which exists, and diff rules later; the row *Test a component* says that fixtures with a base run, but those whose configuration has diff rules, which are skipped until diff rules run.
    - *Check*: run `bondstone check --base` and follow its hints; what stays by hand is only the diff rules that the change sets off, with `git merge-base HEAD <target>`, `git diff <base>` and `git show <base>:<file>`; the steps, immutability and companions are checked by the command. When it stops because the target branch has no copy to compare with, or no commit in common, report it, run `bondstone check`, and compare those by hand as before.
  - In every command of `companion/spec-kit/extension/commands/` whose step *Check* runs `bondstone check` (`speckit.bondstone.bug.md`, `cli.md`, `decide.md`, `design.md`, `finish.md`, `release.md`), run `bondstone check --base` instead, so that an edited accepted decision or a status that skips a step is reported before the change is merged; finish's step *Check* is against the target branch already and now names the command.
  - In `companion/spec-kit/preset/templates/tasks-documents.md` and `companion/spec-kit/preset/commands/speckit.tasks.md`, where a task activates a requirement or moves a command, say that `bondstone check --base` reports a status that does not move along the steps of its lifecycle.
- [X] T124 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T123 wrote, so that finish uses them when this build ends (depends on T123)
- [X] T125 Run the tests, the commands and the tables of `specs/007-history/quickstart.md`, then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T122 leaves to the Documents phase and finish, and the working tree holds no file that the runs wrote (depends on T117–T124)

---

## Phase 13: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release, and accepts the decisions under `decided-by` that are still proposed (ADR-009, ADR-041, ADR-042, ADR-043) and ADR-044, once the user agrees.

The implementing tasks above tagged the code of every requirement, and T115 tagged REQ-HIS-013 on `TestCheckWithinSeconds`. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement, `draft` to `active` for a capability. After each activation, `bondstone check --base=bondstone-v01`, with the prefix of T122, reports no `code.uncovered` and no `history.step` for the requirement; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened.

- [X] T126 Update CAP-history in `docs/capabilities/CAP-history.md` so that it says what was built: correct in place every requirement and scenario of REQ-HIS-001 to REQ-HIS-013 whose wording the implementation showed to be wrong or unclear, such as a message, a place, a ref as the output names it, or an order
- [X] T127 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-037 and its scenario *A check of history* as its script now runs
- [X] T128 Update CAP-documents in `docs/capabilities/CAP-documents.md` so that it says what was built: REQ-DOC-001 with the base, the line `Compared with` and `base` in JSON, if its text does not say so as the engine writes it
- [X] T129 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: REQ-FXT-001 to 005, 007 and 008 with fixtures with a base, the refusal of a `base/` without a profile, the build of the two commits, the skip and its reason, and *The library* with the components whose fixtures are skipped, as the engine writes them
- [X] T130 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: REQ-OUT-004 with the environment errors of a base, and REQ-OUT-005 with the five checks and their severities, the explanation of `waiver.unused`, and the scripts of CAP-history among those whose diagnostics have a hint
- [X] T131 Update the reference `docs/cli/CMD-check.md` to match the code: the synopsis `--base[=<rev>]`, the line `Compared with`, `base` in JSON, the environment errors, and the example hints of `history.immutable` and `history.deleted` as contracts/diagnostics.md, *In the references*, gives them. CMD-check is `experimental` already and stays so
- [X] T132 Update the reference `docs/cli/CMD-pack-test.md` to match the code: fixtures with a base run, the skip line and its reason for a fixture whose configuration has diff rules, and the refusal of a `base/` without a profile, as the engine writes them. CMD-pack-test is `experimental` already and stays so
- [X] T133 Update the reference `docs/cli/CMD-rules.md` to match the code: the five checks of history among the built-in checks at their default severities, and the counts of its example as `bondstone rules` writes them for the library's `starter-cli`. CMD-rules is `experimental` already and stays so
- [X] T134 Activate REQ-HIS-001 in `docs/capabilities/CAP-history.md`, and CAP-history with it, from `draft` to `active`; T027 and T029 tagged its code
- [X] T135 Activate REQ-HIS-002 in `docs/capabilities/CAP-history.md`; T028 tagged its code
- [X] T136 Activate REQ-HIS-003 in `docs/capabilities/CAP-history.md`; T028 tagged its code
- [X] T137 Activate REQ-HIS-004 in `docs/capabilities/CAP-history.md`; T048 tagged its code
- [X] T138 Activate REQ-HIS-005 in `docs/capabilities/CAP-history.md`; T047 tagged its code
- [X] T139 Activate REQ-HIS-006 in `docs/capabilities/CAP-history.md`; T049 tagged its code
- [X] T140 Activate REQ-HIS-007 in `docs/capabilities/CAP-history.md`; T069 tagged its code
- [X] T141 Activate REQ-HIS-008 in `docs/capabilities/CAP-history.md`; T069 tagged its code
- [X] T142 Activate REQ-HIS-009 in `docs/capabilities/CAP-history.md`; T069 tagged its code
- [X] T143 Activate REQ-HIS-010 in `docs/capabilities/CAP-history.md`; T081 tagged its code
- [X] T144 Activate REQ-HIS-011 in `docs/capabilities/CAP-history.md`; T087 tagged its code
- [X] T145 Activate REQ-HIS-012 in `docs/capabilities/CAP-history.md`; T094 tagged its code
- [X] T146 Activate REQ-HIS-013 in `docs/capabilities/CAP-history.md`; T115 tagged `TestCheckWithinSeconds` for it
- [X] T147 REQ-CFG-037 in `docs/capabilities/CAP-configuration.md` is active already. Check that the function of `internal/gate/gate.go` that T099 changed carries `bondstone: REQ-CFG-037`, and leave its status
- [X] T148 REQ-DOC-001 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/cli/check.go`, `internal/documents/check.go`, `internal/diag/report.go` and `json.go` carry `bondstone: REQ-DOC-001`, and leave its status
- [X] T149 REQ-FXT-001 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `internal/fixtures/find.go` carries `bondstone: REQ-FXT-001`, and leave its status
- [X] T150 REQ-FXT-002 in `docs/capabilities/CAP-fixtures.md` is active already. Check that the reader of `internal/fixtures/read.go` that T110 changed carries `bondstone: REQ-FXT-002`, and leave its status
- [X] T151 REQ-FXT-003 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `internal/config/copies.go` and `internal/fixtures/repo.go`, the function of T111 included, carry `bondstone: REQ-FXT-003`, and leave its status
- [X] T152 REQ-FXT-004 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `internal/fixtures/compare.go` carries `bondstone: REQ-FXT-004`, and leave its status
- [X] T153 REQ-FXT-005 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `internal/fixtures/find.go` and `Model.HasActiveDiffRule` of T112 carry `bondstone: REQ-FXT-005`, and leave its status
- [X] T154 REQ-FXT-007 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `internal/diag/json.go` carries `bondstone: REQ-FXT-007`, and leave its status
- [X] T155 REQ-FXT-008 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `TestFixturesOfTheLibrary` carries `bondstone: REQ-FXT-008`, and leave its status
- [X] T156 REQ-OUT-004 in `docs/capabilities/CAP-output.md` is active already. Check that `internal/diag/report.go` carries `bondstone: REQ-OUT-004`, and leave its status
- [X] T157 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that the list of built-in checks in `internal/diag/checks.go`, which T003 extended, carries `bondstone: REQ-OUT-005`, and leave its status

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies; T001 and T002 run in parallel.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story.
- **User Stories (Phases 3–11)**: In priority order. US1 comes first, since every other story needs a base. US2 comes next, since every check of history reads the base graph and the matching. US3, US4 and US6 build on the matching; US5 extends US4's `immutable`; US6 needs US4 for its scripts that say no `history.immutable`. US7 needs only Foundational and US1 for its scripts. US8 needs US1 (`checkRepo` with a base) and, for the library's fixtures to pass, US3 and US4. US9 needs every check in place, so that it times all of them.
- **Polish (Phase 12)**: Depends on every user story. T117 → T118 → T119; T120 before T122; T121 in parallel; T123 → T124; T125 last.
- **Documents (Phase 13)**: Depends on Polish. The updates of capabilities and references come before the activations, which run in order.

### User Story Dependencies

- **US1 (P1)**: After Foundational. Three of its scripts expect `history.immutable` and pass after US2 and US4.
- **US2 (P2)**: After US1 (the base must be found before it is read). Most of its scripts pass after US3, US4 or US6.
- **US3 (P3)**: After US2. *Decisions deleted* passes after US4.
- **US4 (P4)**: After US2; runs after US3 in `history.Check`, and T071 corrects the `rules` scripts of T003.
- **US5 (P5)**: After US4 (T087 extends `immutable.go`).
- **US6 (P6)**: After US2 and US4.
- **US7 (P7)**: After Foundational and US1; its hint test reads the scripts of US1 to US6.
- **US8 (P8)**: After US1; the library's fixtures after US3 and US4.
- **US9 (P9)**: After US2 to US6.

### Within Each User Story

- Tests are written first and fail before the implementation.
- In `internal/repo/`: `FindBase` before `AtCommit`.
- In `internal/history/`: matching before the lifecycle checks, before `immutable`, before `companions`; `unreadable` runs inside the matching, before every check.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Setup: T001 and T002.
- Every test task marked [P] within a story: each is a file of its own.
- Across stories, once US2 is done: US7 (`internal/gate/`, `internal/diag/`, the hint test) and US8 (`internal/fixtures/`, `internal/config/severities.go`, `internal/cli/packtest.go`) touch files that US3 to US6 do not.
- Polish: T121 beside T117–T120.

---

## Parallel Example: User Story 1

```bash
# Write the scripts and the unit test of User Story 1 together:
Task: "Write testdata/scripts/req-his-001-nothing-changed.txtar"
Task: "Write testdata/scripts/req-his-002-the-branch-that-the-target-tracks.txtar"
Task: "Write testdata/scripts/req-his-003-a-shallow-clone.txtar"
Task: "Write the unit test of the choice between two copies in internal/repo/base_test.go"
Task: "Add base: null to the scripts that compare the whole JSON of check"

# Then the implementation, in different files:
Task: "Take --base out of the arguments in internal/cli/command.go"
Task: "FindBase in internal/repo/base.go"
Task: "Compared with and base in internal/diag/report.go and json.go"
```

## Parallel Example: User Story 3

```bash
# The scripts and unit test of User Story 3 together:
Task: "Write testdata/scripts/req-his-007-start-statuses.txtar"
Task: "Write testdata/scripts/acceptance-15-start-statuses.txtar"
Task: "Write testdata/scripts/req-his-008-steps-that-are-not-allowed.txtar"
Task: "Write testdata/scripts/req-his-009-decisions-deleted.txtar"
Task: "Write the unit test of reachable in internal/history/lifecycle_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: `check --base` finds and names its base on every kind of repository of REQ-HIS-002 and 003, and stops with the right environment errors.

### Incremental Delivery

1. Setup and Foundational: the five checks exist.
2. US1: a check against a base runs and names its base (MVP).
3. US2: the base is read and matched.
4. US3 and US4: lifecycles and immutability, the core of history.
5. US5 and US6: companions and unreadable bases.
6. US7: explain, rules and waivers.
7. US8: fixtures with a base run.
8. US9: the speed test.
9. Polish: verify.sh and CI check against the base, the library's fixtures pass, the companion uses `check --base`.
10. Documents: everything active, then `/speckit-bondstone-finish`.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to its user story for traceability.
- Never weaken the configuration to make a check pass, by a severity or a waiver; never run `bondstone update` without the user. This build changes no component of `library/` but fixtures, so no pin moves.
- Tag text stays in fixture files under `testdata/` or `fixtures/`, but the Go tests of this repository named in *Code tags*.
- bondstone runs only git commands that git 2.25 has; this build adds `ls-tree -r -z --full-tree`, `cat-file --batch`, `merge-base [--is-ancestor]`, `for-each-ref --format=%(upstream)`, `symbolic-ref -q` and `rev-parse --is-shallow-repository`, and the scripts use none that git 2.25 lacks.
- Commit after each task or logical group.
