---

description: "Task list for the feature Views"
---

# Tasks: Views

**Input**: Design documents from `specs/010-views/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/commands.md, contracts/diagnostics.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`Line endings, a byte-order mark and the last LF do not count` gives `line-endings-a-byte-order-mark-and-the-last-lf-do-not-count`, `A file that .gitignore ignores` gives `a-file-that-gitignore-ignores`). A scenario that runs "in each" of several repositories or copies is one script that builds each in a folder of its own.

A scenario that says "the library of this repository installed, pins that `bondstone update` wrote" runs `engine $WORK/.home/p`, `library $WORK/.home/p` and `exec bondstone update` before its first commit. A scenario with a base builds its history with git 2.25's commands, as AGENTS.md says: `exec git init -q`, `exec git symbolic-ref HEAD refs/heads/main` before the first commit, then `git checkout -q -b work` and the change, whose files lie in the archive outside the repository. Where a scenario gives the exact text of a view, the script compares the file with `cmp` against a file of its archive that holds those bytes, so that a CR, a byte-order mark or a missing LF at the end fails it; where it says a file keeps its bytes and its time of modification, the script uses `settime` before and `sametime` after, and `cmp` with a copy. Symbolic links use testscript's `symlink`, a submodule the harness's `gitlink`, CRLF and a byte-order mark `crlf` and `bom`, a missing last LF `noeol`.

Most scenarios of CAP-views name a repository of an earlier scenario. Each script writes it whole:

- **The repository of *A table of decisions*** (REQ-VEW-002): `engine`, `library`, a profile with `engine: ^1.0`, `target: main`, `packs: [adr@^1.0]` and `managed: [docs]`, `exec bondstone update`, and the two complete decisions of the scenario, `ADR-001` (`Use Firebase for storage`, `superseded`, `2026-01-05`, `sam`) and `ADR-002` (`Store habits locally with SQLite`, `accepted`, `2026-02-01`, `sam`, `supersedes: ADR-001`), each with every section that the pack `adr` asks for, so that `check` reports nothing about them.
- **The repository of *Linked nodes in either direction*** (REQ-VEW-003): `packs: [adr@^1.0, capability@^1.0]`, `bridges: [adr-capability@^1.0]`, `managed: [docs]`, the accepted `ADR-001` and `ADR-002`, the active `CAP-habits` (`constrained-by: [ADR-002, ADR-001]`) and `CAP-reminders` (`constrained-by: ADR-002`), complete.
- **The repository of *Levels of links*** (REQ-VEW-004): the pack `adr` and the decisions `ADR-001`, `ADR-002` and `ADR-003` of the scenario.
- **The pack `notes`** (REQ-VEW-006, REQ-VEW-007, REQ-VEW-009): a pack of the script's own in `.bondstone/packs/notes/`, with a type `note` (`id: NOTE-{n}`, a `path` as the scenario gives it, a template) and the views the scenario names.
- **The repository of *A view that is gone*** (REQ-VEW-009): the pack `notes` with a view `index` (`file: docs/notes/README.md`, `layout: table`, `select: {type: note}`, `columns: [id]`) and one note; `bondstone gen` run and committed; then the view removed from `pack.yaml`.
- **The repository of *A README written by hand*** (REQ-VEW-010): the repository of *A table of decisions* whose `docs/adr/README.md` is a short README written by hand, without the first line of a generated file.
- **The repository of REQ-VEW-014**: `extends: [starter-cli@^1.0]`, `adapters: [speckit@^1.0]`, `target: main`, `managed: [docs]`, `code: {include: ["src/**"]}`; the released `1.0.0` (`First release`, dated) including the implemented `001-create-habit` (`Create a habit`), and the released `1.1.0` (`Snoozing`, dated) including the implemented `003-snooze-reminder` (`Snooze a reminder`) and the fixed `BUG-001` (`Reminder fires twice`, with its `cause`); the features as Spec Kit folders under `specs/` with a spec, a plan and every task ticked; the capability and requirements they deliver, active and tagged in `src/`; and all else that the rules of `starter-cli` ask, so that `bondstone gen` then `bondstone check` report nothing.

Each document holds only what its scenario needs and satisfies every rule of the components in use that the scenario does not name, so that the output is exactly what the scenario says. Where a scenario lists what a command reports, the script asserts each line it names, and asserts that nothing else is reported about the files the scenario names; a diagnostic the scenario does not name about another file, such as `view.missing` at `docs/adr/README.md` in *The first line* of REQ-VEW-001, is neither required nor forbidden.

**Acceptance**: Scenarios 1, 2, 3 and 16 of section 17 of `docs/design.md`, and the views of scenario 10, which the Done When of spec.md names too. Scenarios 1 to 3 run on the example (`source example repo`), each giving `--date 2027-01-01` to every `check`, so that none fails once the example's waiver expires; 10 and 16 run on the repository of REQ-VEW-014. One script per part, `testdata/scripts/acceptance-<n>-<part>.txtar`, whose first two lines are `# Acceptance: <n>. <name>` and `# <what the part leaves out or says>: <part>`, each comparing `check --format json` with a `want.json` in its archive (T120–T127).

**The active requirements this build changes** are REQ-DOC-001, REQ-DOC-002, REQ-FXT-003 and REQ-OUT-005. The design commit c18ea5e added *Views generated first*, *Views of a base* and *Views not generated* to REQ-FXT-003, each of which gets a new script; it changed *Every built-in check is explained* and *Every diagnostic has a hint* of REQ-OUT-005, whose Go tests change; and it changed the text of REQ-DOC-001 and REQ-DOC-002, whose scenarios stay, but *Generated files* of REQ-DOC-002, whose repository now names a view that its configuration does not declare, so that its script must declare it (T034). Every other scenario of these requirements is unchanged: its script or Go test must still pass, *This repository* of REQ-DOC-001 once this repository holds its views (T112).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and only there: telling a generated file (REQ-VEW-001); the frame of a view's text and the value of a cell (REQ-VEW-002); the table, its headers and cells, and the walk of a link or inverse that keeps ids naming no node (REQ-VEW-003); the tree (REQ-VEW-004); the matrix and its path (REQ-VEW-005); the link of an id, its relative path, its percent-encoding, the anchors of a document and `markdown.Headings` (REQ-VEW-006); the natural order and `reverse` (REQ-VEW-007); the comparison of a view with its file, `repo.Ignored`, and the diagnostics `view.missing` and `view.stale` (REQ-VEW-008); `Orphans` and `view.orphan` (REQ-VEW-009); the judgement of what stands at a view's place and `view.blocked` (REQ-VEW-010); `views.Gen`, the order of its lines, `genRepo`'s stop on a wrong configuration and the text of `gen` (REQ-VEW-011); the JSON of `gen` (REQ-VEW-012); `fitViews` (REQ-CFG-041). Each is a function of its own with its own tag, so that a later build that wires in more (`context`, `new`, `status`, known violations) adds functions and calls without touching an earlier requirement. `runGen` is tagged `// bondstone: CMD-gen`, as `runCheck` is tagged for CMD-check. Code that only wires parts together gets no tag:

- the data types and fields of data-model.md: `views.Made`, `State`, `Judged`, `Orphan`, `GenResult`, `diag.GenChange`, `ViewCounts`, `GenPart`, `Report.Gen`, `fixtures.GenFunc`, and the records `View.ColumnKinds`, `ColumnLinks`, `FollowLinks` and `PathLinks` of `config`;
- `views.Make` where it only selects nodes through `rules.Match` and calls a layout; `views.Check` where it only calls `Judge`, `Orphans` and the functions that make diagnostics; the call of `views.Check` from `checkRepo`; `cli.Main`'s dispatch, the usage and the hints; passing the `GenFunc` from `packtest.go` and through `fixtures.Run`; `gen` marked built in `config.Commands`;
- the tests and their fixtures.

The exceptions the plan names: REQ-VEW-013 has no code of its own and is tagged on the Go test `TestViewsOfThisRepository` (T110); REQ-VEW-014 holds when the rules of `starter-cli` and the changelog run together and is tagged with REQ-VEW-004 on the tree layout, `// bondstone: REQ-VEW-004, REQ-VEW-014` (T128); AGENTS.md says both (T133). REQ-DOC-001 is held by the call in `checkRepo`, which is wiring: its tag stays where it is. The tags that already exist stay where they are, also when the tagged function now does more: `REQ-DOC-002` on `generated` in `internal/documents/find.go`, `REQ-FXT-003` on `build` in `internal/fixtures/repo.go`, `REQ-FXT-002` on `read` in `internal/fixtures/read.go`, `REQ-OUT-005` in `internal/diag/checks.go`.

**This repository's own change**: No task edits a line inside a region tagged for a capability that spec.md does not list under `modifies` (CAP-rules, CAP-history, CAP-code, CAP-components, CAP-exemptions, CAP-adapters) or for a command it does not list under `delivers-commands` (CMD-explain, CMD-packs, CMD-update, CMD-profile-check). New code goes into new files (`internal/text/generated.go`, `internal/markdown/headings.go`, `internal/repo/ignored.go`, `internal/views/`, `internal/config/viewfit.go`, `internal/cli/gen.go`), and the functions of those regions are called, not changed: `rules.Match`, `code.Check`, `repo.InOther`, the file set of `repo`. In particular: nothing in `internal/rules/`, `internal/history/`, `internal/code/`, `internal/gate/`; in `internal/cli/check.go` nothing of `readBase` (REQ-HIS-004); in `internal/cli/command.go` nothing in the regions tagged `REQ-HIS-001` or `REQ-EXM-006`; in `internal/diag/report.go` and `json.go` nothing in the regions tagged `REQ-HIS-001`, `CMD-packs` or `REQ-CMP-008`. The two exceptions the user agreed to on 2026-12-11: `TestDocumentsOfThisRepository`, tagged `REQ-ADP-009` (T111), and `TestCheckWithinSeconds`, tagged `REQ-HIS-013` (T077); the commit that holds them carries `Spec-Impact: [CAP-adapters, CAP-history] <reason>`, and until it exists the check of this repository is given that trailer with `--trailer` (T138). Should a task need another such edit, it also updates that document in this change and adds it to `modifies` or `delivers-commands` of spec.md, never a severity, a waiver or a trailer the user has not agreed to.

**Organization**: One phase per user story of spec.md, then Polish and Documents. `check` reports views only from US3 on, so a script of US1 that expects a check to report a view passes once US3 is done, and each checkpoint says what passes then. From US3 on, `go test ./...` also needs the views of the test repositories of earlier builds (T076, T077), and the tests of this repository need its own views (US8).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US8)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, `library/`, whose manifests and templates this build is not expected to change, and `example/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The data types of data-model.md, unused yet. Nothing gets a tag, and no behaviour changes: `go test ./...` passes as before.

- [X] T001 Add the data types of data-model.md, unused yet: in `internal/diag/diag.go`, `GenChange` (`Action`, `File`, `View`), `ViewCounts` (`Written`, `Deleted`, `Unchanged`, `Unwritten`), `GenPart` (`Changes`, `Views *ViewCounts`) and `Report.Gen *GenPart` (data-model.md `GenChange.Action`, `ViewCounts`, `GenPart.Views`); the new package `internal/views` with `Made` (`View`, `Name`, `File`, `Text`), `State` (`Current`, `Stale`, `Missing`, `Ignored`, `Blocked`), the reasons `NotGenerated`, `Symlink`, `Folder`, `OtherRepo`, `Judged` (`Made`, `State`, `Why`), `Orphan` (`File`, `View`), `GenResult` (`Changes`, `Counts`, `Diags`), and `Make`, `Judge`, `Orphans`, `Check` and `Gen` with the signatures of data-model.md, returning nothing (data-model.md `Made.Text`, `State`, `Judged.Why`, `Orphan.View`, `GenResult`); `ColumnKinds`, `ColumnLinks`, `FollowLinks` and `PathLinks` on `config.View`, not filled yet (data-model.md `View.ColumnKinds`, `View.ColumnLinks`, `View.FollowLinks`, `View.PathLinks`); `GenFunc` in `internal/fixtures/find.go` (data-model.md `GenFunc`). `go build ./...` and `go test ./...` pass

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The configuration says what each name of a view stands for, `bondstone gen` exists and runs `views.Gen`, and `check` calls `views.Check`, so that every story only fills in a function.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T002 In `internal/config/views.go`, record what each name of a view stands for, as the loader already does for a requirement's link (research R2): `follow` and `path` through `useLink`, one `*LinkRef` each in `FollowLinks` and `PathLinks`; each column through `useColumn` with its kind in `ColumnKinds` (`ColumnBuiltin` for `id`, `type`, `title`, `status`, `owner` and `document`, `ColumnField`, `ColumnLink`), and, for a link or an inverse, its `*LinkRef` in `ColumnLinks`, filled by `record`; a column that is both a field and a link is a field, as `resolveColumn` decides; a name that did not resolve leaves an empty `LinkRef` (data-model.md `View.ColumnKinds`, `View.ColumnLinks`, `View.FollowLinks`, `View.PathLinks`). Edit within the regions already tagged `REQ-CFG-006` and `REQ-CFG-023`, add no tag. Write unit tests in `internal/config/views_test.go`: the columns of `adr/decision-log` and `capability/requirements` and the `follow` of `release-change/changelog` resolve as the library declares them
- [X] T003 Write `bondstone gen` as wiring (research R9, contracts/commands.md *gen*): in the new file `internal/cli/gen.go`, `runGen(e *env) *diag.Report`, tagged `// bondstone: CMD-gen`, and `genRepo(r, lib, source, date)`, which loads the configuration with `loadRepo` and the gate, returns its diagnostics only while it has an error (`Report.Gen` with `Changes` empty and `Views` nil), and otherwise reads the documents with `documents.Check` and the tags with `code.Check`, drops their diagnostics and calls `views.Gen`; in `internal/cli/cli.go`, dispatch `gen`; `gen` takes `--format` and `-C` only, so that `--strict`, `--date` and `--base` are unknown options; its hint `gen takes --format text|json and -C <dir>.`, and the hint of an unknown command lists `gen` as contracts/commands.md writes it, in the region tagged `REQ-OUT-003` or `REQ-CFG-001` that holds it; in `internal/config/commands.go`, mark `gen` built, so that a rule's fix that names it is offered (ADR-037). Edit no line of the regions tagged `REQ-HIS-001` or `REQ-EXM-006`. Add unit tests to `internal/cli/cli_test.go`: `gen --strict`, `gen --date 2027-01-01` and `gen --base` each write `bondstone: <message>` and the hint of `gen` to standard error, nothing to standard output, exit status 3
- [X] T004 In `checkRepo` of `internal/cli/check.go`, call `views.Check(r, m, g, tagged)` after the rules, on the working tree, with and without a base, and append its diagnostics to what goes through the gate (research R8); stop with its environment error. Wiring, no tag. Edit nothing of `readBase` (REQ-HIS-004); the tag `REQ-DOC-001` stays where it is. `go test ./...` passes as before (depends on T001)

**Checkpoint**: Foundation ready. `bondstone gen` runs and writes nothing yet; `check` calls the checks of views, which report nothing yet.

---

## Phase 3: User Story 1 - Write a table of the documents (Priority: P1) 🎯 MVP

**Goal**: `bondstone gen` writes the tables of the library, each id a link to its document or item, in natural order, with LF line endings, and running it twice changes nothing; a generated file is told by its first line and is no document.

**Independent Test**: The scripts of REQ-VEW-002, 003, 006, 007, the scripts of REQ-VEW-011 but *Delete what no view makes* and *A file that changed in case*, which wait for US3, and *A view it does not write*, which waits for US4, and *Generated files* of REQ-DOC-002 pass; the scripts of REQ-VEW-001 pass once US3 is done; the unit tests of `text`, `markdown` and `views` pass.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [X] T005 [P] [US1] Write `testdata/scripts/req-vew-001-the-first-line.txtar` for *The first line* of REQ-VEW-001: the files `docs/a.md`, `docs/b.md` and `docs/c.md` of the scenario, none with frontmatter; `check` reports `view.orphan` at `docs/a.md` and `docs/b.md` with the details `adr/decision-log` and `notes/old` (with `--format json`), and `document.no-frontmatter` at `docs/c.md` and at neither other file (passes once US3 is done)
- [X] T006 [P] [US1] Write `testdata/scripts/req-vew-001-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-VEW-001: that repository with `docs/a.md` through `crlf` and `bom`; `view.orphan` at `docs/a.md` and no `document.no-frontmatter` there (passes once US3 is done)
- [X] T007 [P] [US1] Write `testdata/scripts/req-vew-001-not-on-the-first-line.txtar` for *Not on the first line* of REQ-VEW-001: `docs/a.md` starting with a blank line, then the line of the generated file; `document.no-frontmatter` at `docs/a.md` and no `view.orphan` there
- [X] T008 [P] [US1] Write `testdata/scripts/req-vew-002-a-table-of-decisions.txtar` for *A table of decisions* of REQ-VEW-002: on its repository, `gen`; `docs/adr/README.md` compared with `cmp` against the eight lines of the scenario in the archive, each ending in LF
- [X] T009 [P] [US1] Write `testdata/scripts/req-vew-002-without-a-title.txtar` for *Without a title* of REQ-VEW-002: the profile view `log` of the scenario; `docs/log.md` compared with `cmp` against the six lines of the scenario
- [X] T010 [P] [US1] Write `testdata/scripts/req-vew-002-values-that-would-break-a-cell.txtar` for *Values that would break a cell* of REQ-VEW-002: `ADR-002` titled `Store habits | locally`, its owner `>-` over the lines `  sam` and `  kim`; the row of `ADR-002` holds the cells `Store habits \| locally` and `sam kim`, and every row has as many unescaped `|` as the header (the whole file compared with `cmp`)
- [X] T011 [P] [US1] Write `testdata/scripts/req-vew-002-documents-with-crlf-and-a-byte-order-mark.txtar` for *Documents with CRLF and a byte-order mark* of REQ-VEW-002: two copies of the repository of *A table of decisions*, the second's decisions through `crlf` and `bom`; `gen` in each; the two files `docs/adr/README.md` are equal (`cmp`) and equal to the LF text of T008
- [X] T012 [P] [US1] Write `testdata/scripts/req-vew-002-the-same-text-in-every-run.txtar` for *The same text in every run* of REQ-VEW-002: the decisions committed in the other order (`ADR-002` first, then `ADR-001`, in two commits), and `gen` run with another `GIT_AUTHOR_NAME`, `USER` and `HOME` and with `TZ` set elsewhere; `docs/adr/README.md` equal to the text of T008 (`cmp`)
- [X] T013 [P] [US1] Write `testdata/scripts/req-vew-003-linked-nodes-in-either-direction.txtar` for *Linked nodes in either direction* of REQ-VEW-003: on its repository, the profile view `decisions`; `docs/decisions.md` holds the header `| Id | Constrains |` and the two rows of the scenario, `CAP-habits` before `CAP-reminders` whatever the order written
- [X] T014 [P] [US1] Write `testdata/scripts/req-vew-003-items-and-their-document.txtar` for *Items and their document* of REQ-VEW-003: `CAP-habits` holding the active `REQ-HAB-001: Create a habit` and `REQ-HAB-002: Log a completion`; `docs/capabilities/requirements.md` holds the header and the two rows of the scenario, with anchors
- [X] T015 [P] [US1] Write `testdata/scripts/req-vew-003-a-link-to-a-node-that-does-not-exist.txtar` for *A link to a node that does not exist* of REQ-VEW-003: `CAP-reminders` also constrained by `ADR-009`, and the profile view `capabilities`; the row of `CAP-reminders` is the one of the scenario, `ADR-009` as plain text; then `check` reports `link.broken` for `ADR-009` and nothing about the view
- [X] T016 [P] [US1] Write `testdata/scripts/req-vew-003-nothing-selected.txtar` for *Nothing selected* of REQ-VEW-003: the pack `adr` and no decision; `docs/adr/README.md` ends with the header and the line below it (compared with `cmp`)
- [X] T017 [P] [US1] Write `testdata/scripts/req-vew-006-paths-between-folders.txtar` for *Paths between folders* of REQ-VEW-006: the repository of REQ-VEW-014 with the command `CMD-add` in `docs/cli/` implementing `CAP-habits`, the pack `cli` and the bridge `cli-capability` from `starter-cli`; after `gen`, `CHANGELOG.md` holds `[1.0.0](docs/releases/1.0.0.md)`, `docs/cli/capabilities.md` holds `[CAP-habits](../capabilities/CAP-habits.md)` and `specs/README.md` holds `[001-create-habit](001-create-habit/spec.md)` (passes once US2 is done, which writes the tree and the matrix)
- [X] T018 [P] [US1] Write `testdata/scripts/req-vew-006-a-path-that-needs-escaping.txtar` for *A path that needs escaping* of REQ-VEW-006: the pack `notes` with `path: "docs/notes (old)/{id}.md"`, the note `NOTE-1` and a profile view with `file: docs/notes.md`, `layout: table`, `select: {type: note}`, `columns: [id]`; the link is `[NOTE-1](notes%20%28old%29/NOTE-1.md)`
- [X] T019 [P] [US1] Write `testdata/scripts/req-vew-006-anchors-of-items.txtar` for *Anchors of items* of REQ-VEW-006: `CAP-habits` with the heading `#### REQ-HAB-001: Create a habit` in its section Purpose and the four requirements of the scenario; `docs/capabilities/requirements.md` holds the four links of the scenario
- [X] T020 [P] [US1] Write `testdata/scripts/req-vew-006-anchors-with-crlf-and-a-byte-order-mark.txtar` for *Anchors with CRLF and a byte-order mark* of REQ-VEW-006: two copies of the repository of T019, the second's `CAP-habits.md` through `crlf` and `bom`; the two files `docs/capabilities/requirements.md` are equal (`cmp`)
- [X] T021 [P] [US1] Write `testdata/scripts/req-vew-007-numbers-by-their-value.txtar` for *Numbers by their value* of REQ-VEW-007: the pack `notes` with `id: NOTE-{n}`, the notes `NOTE-10`, `NOTE-2` and `NOTE-1`, and a profile view with `layout: table`, `select: {type: note}`, `columns: [id]`; its rows show `NOTE-1`, `NOTE-2`, `NOTE-10`; with `reverse: true` added and `gen` run again, `NOTE-10`, `NOTE-2`, `NOTE-1`
- [X] T022 [P] [US1] Write `testdata/scripts/req-vew-007-leading-zeros.txtar` for *Leading zeros* of REQ-VEW-007: the notes `NOTE-002`, `NOTE-1` and `NOTE-01`; the rows show `NOTE-01`, `NOTE-1`, `NOTE-002`
- [X] T023 [P] [US1] Write `testdata/scripts/req-vew-011-write-then-nothing.txtar` for *Write, then nothing* of REQ-VEW-011: on the repository of *A table of decisions*, `gen` writes exactly `wrote docs/adr/README.md (view adr/decision-log)`, `Views: 1 written, 0 deleted, 0 unchanged, 0 not written.` and `0 errors, 0 warnings`, exit status 0; after `settime` on every file, the second `gen` writes `Views: 0 written, 0 deleted, 1 unchanged, 0 not written.` and `0 errors, 0 warnings`, exit status 0, and `sametime` holds for every file; then `check` reports nothing, exit status 0
- [X] T024 [P] [US1] Write `testdata/scripts/req-vew-011-only-what-is-stale.txtar` for *Only what is stale* of REQ-VEW-011: the packs `adr` and `capability` and the bridge `adr-capability`, `gen` run and committed, then the title of a decision changed; after `settime` on the three views, `gen` writes `wrote docs/adr/README.md (view adr/decision-log)` only and `Views: 1 written, 0 deleted, 2 unchanged, 0 not written.`; `sametime` holds for `docs/capabilities/README.md` and `docs/capabilities/requirements.md`. Where the library declares more views for these components, the counts follow the library, and T140 corrects the scenario
- [X] T025 [P] [US1] Write `testdata/scripts/req-vew-011-delete-what-no-view-makes.txtar` for *Delete what no view makes* of REQ-VEW-011: on the repository of *A view that is gone*, `gen` writes `deleted docs/notes/README.md (view notes/index)`, the file no longer exists, and `check` then reports nothing about it (passes once US3 is done)
- [X] T026 [P] [US1] Write `testdata/scripts/req-vew-011-a-file-that-changed-in-case.txtar` for *A file that changed in case* of REQ-VEW-011: the pack `adr` and a generated `docs/adr/readme.md` whose first line names `adr/decision-log`, committed; `gen` writes `deleted docs/adr/readme.md (view adr/decision-log)`, then `wrote docs/adr/README.md (view adr/decision-log)`; the listing of `docs/adr/` (`exec ls docs/adr`) holds `README.md` and no `readme.md` (passes once US3 is done)
- [X] T027 [P] [US1] Write `testdata/scripts/req-vew-011-always-lf.txtar` for *Always LF* of REQ-VEW-011: the repository of *A table of decisions* with `git config core.autocrlf true` and `git config core.eol crlf`, and a copy whose `docs/adr/README.md` is generated, stale, and went through `crlf` and `bom`; `gen` in each writes `docs/adr/README.md` equal to the LF text of T008 (`cmp`)
- [X] T028 [P] [US1] Write `testdata/scripts/req-vew-011-a-current-view-with-crlf-stays-as-it-is.txtar` for *A current view with CRLF stays as it is* of REQ-VEW-011: the repository of *Checked out with CRLF* (`gen`, `.gitattributes` with `*.md text eol=crlf`, committed, `docs/adr/README.md` removed and checked out again with `git checkout -- docs/adr/README.md`); after `settime`, `gen` writes `Views: 0 written, 0 deleted, 1 unchanged, 0 not written.`, `sametime` holds and the file still equals its CRLF copy (`cmp`)
- [X] T029 [P] [US1] Write `testdata/scripts/req-vew-011-errors-in-documents-do-not-stop-it.txtar` for *Errors in documents do not stop it* of REQ-VEW-011: `ADR-002` without its section Consequences and a third file `docs/adr/ADR-003-x.md` without frontmatter; `gen` writes `docs/adr/README.md` with the rows of `ADR-001` and `ADR-002`, reports neither problem (`! stdout section.missing`, `! stdout document.no-frontmatter`), exit status 0
- [X] T030 [P] [US1] Write `testdata/scripts/req-vew-011-a-wrong-configuration.txtar` for *A wrong configuration* of REQ-VEW-011: the pack `adr` copied into `.bondstone/packs/adr/` with an unknown key; `gen` reports that key as `config.invalid` with the message `profile check` writes, writes no `Views:` line, writes and deletes nothing (`! exists docs/adr/README.md`, a generated orphan left in place), exit status 2
- [X] T031 [P] [US1] Write `testdata/scripts/req-vew-011-a-view-it-does-not-write.txtar` for *A view it does not write* of REQ-VEW-011: on the repository of *A README written by hand*, a profile view `log` (`file: docs/log.md`, `layout: table`, `select: {type: adr}`, `columns: [id]`); `gen` writes `wrote docs/log.md (view profile/log)`, then the line of `view.blocked` at `docs/adr/README.md`, then `Views: 1 written, 0 deleted, 0 unchanged, 1 not written.` and `1 error, 0 warnings`, in that order, exit status 1 (passes once US4 is done)
- [X] T032 [P] [US1] Write unit tests in `internal/text/generated_test.go` for `GeneratedLine` and `GeneratedView`: the exact line for `adr/decision-log`; accepted after a byte-order mark and with LF or CRLF; refused for `<!-- Generated by bondstone -->`, a name without `/`, a name with upper case or a `_`, a blank line first, a line with a space before it, and a CR without LF; the name returned (data-model.md `GeneratedView`)
- [X] T033 [P] [US1] Write unit tests in `internal/markdown/headings_test.go` for `Headings`: line numbers from 1 at any depth; the shown text without `#` marks, code spans as their content, emphasis and links as their text, nothing of raw HTML; a heading under a list item; setext headings (data-model.md `Heading.Line`, `Heading.Text`)
- [X] T034 [P] [US1] Change `testdata/scripts/req-doc-002-generated-files.txtar` so that *Generated files* of REQ-DOC-002 still holds now that a generated file names a view: give the script's pack `adr`, in both copies, the view `decision-log` (`file: docs/adr/README.md`, `title: Decision log`, `layout: table`, `select: {type: adr}`, `columns: [id]`), and let `docs/adr/README.md` hold exactly what `gen` writes for it, so that `check` in each copy, the CRLF one included, still reports nothing about the file, exit status 0; change nothing else
- [X] T035 [P] [US1] Write unit tests in `internal/views/order_test.go`, `links_test.go` and `make_test.go`: `Less` for `ADR-2` and `ADR-10`, `003-snooze` and `BUG-001`, `NOTE-01`, `NOTE-1` and `NOTE-002`, long runs of digits compared without converting them, and equal numbers by bytes; relative paths with `../` and no `./`, between sibling folders, from the root and into a subfolder; percent-encoding in upper case of every byte but ASCII letters, digits, `-`, `.`, `_`, `~` and `/`; anchors of the four headings of *Anchors of items*, `-1` and `-2` for repeated anchors; cells with a line break, a `|`, a list of scalars and a missing field; column headers of `id`, `superseded-by` and a qualified link `adr/supersedes` (data-model.md `Made.Text`)

### Implementation for User Story 1

- [X] T036 [P] [US1] Write `text.GeneratedLine(view string) string` and `text.GeneratedView(b []byte) (string, bool)` in the new file `internal/text/generated.go`, tagged `// bondstone: REQ-VEW-001` (research R1, data-model.md `GeneratedLine`, `GeneratedView`) (depends on T032)
- [X] T037 [US1] In `internal/documents/find.go`, let `generated`, already tagged `REQ-DOC-002`, call `text.GeneratedView` instead of matching `generatedMark`, and remove `generatedMark`; edit nothing else there (depends on T036)
- [X] T038 [P] [US1] Write `markdown.Headings(s string) []Heading` and the type `Heading` in the new file `internal/markdown/headings.go`, tagged `// bondstone: REQ-VEW-006`, by walking goldmark's tree as research R4 says (data-model.md `Heading.Line`, `Heading.Text`); edit no line of `internal/markdown/markdown.go` (depends on T033)
- [X] T039 [P] [US1] Write `views.Less(a, b string) bool` in `internal/views/order.go`, tagged `// bondstone: REQ-VEW-007`, comparing runs of ASCII digits by their numbers without converting them (leading zeros dropped, then by length, then by bytes), other runs by bytes, then whole ids by bytes; and, in a function of its own with the same tag, the order of rows with `reverse` (research R3)
- [X] T040 [US1] Write the links of `internal/views/links.go`, each a function of its own tagged `// bondstone: REQ-VEW-006` (research R4): the path from the view's folder to a node's file, the file of a node of an adapter's type being the tool's file it reads, computed on `/` paths; percent-encoding; the anchors of a document, computed once per document and run through `markdown.Headings` on the document as `text.NewSource` reads it, the item's heading found by its line; `[<id>](<path>)` with `#<anchor>` for an item, and the id as plain text when it names no node (depends on T038)
- [X] T041 [US1] Write the text of a table in `internal/views/make.go` (research R3): `Make` selects the nodes of each view in use through `rules.Match`, leaves out nodes without an id, and gives each `Made` sorted by file (wiring, no tag); the frame of the text, the first line of `text.GeneratedLine`, a blank line, `# <title>` and a blank line when there is a title, then the layout's lines, each ending in LF, and the value of a cell, each in a function of its own tagged `// bondstone: REQ-VEW-002` (data-model.md `Made.Text`); the table, its column headers and its cells by column kind, and the walk of a link or an inverse that gives the targets a node names, ids that name no node included, and the nodes that name it, from an index of sources built once per run, each once and in the order of `Less`, each in a function of its own tagged `// bondstone: REQ-VEW-003`. Call `rules.Match`; edit nothing in `internal/rules/` (depends on T002, T039, T040)
- [X] T042 [US1] Write `views.Judge` in `internal/views/state.go` (research R5, data-model.md `State`, `Judged.Why`): a function of its own tagged `// bondstone: REQ-VEW-010` that gives `Blocked` for a view's file that lies in another repository's folder (`repo.InOther`), is a symbolic link, is a folder, or is present and not generated, with the reason, so that no file but a generated one is ever written over; and a function of its own tagged `// bondstone: REQ-VEW-008` that compares a generated file, read through `text.NewSource`, its last line given an LF when it lacks one, with the view's text: `Current` or `Stale`, a file that is not UTF-8 `Stale`; a file not in the file set is `Missing`. A path listed once per stage in a conflict counts once (depends on T036, T041)
- [X] T043 [US1] Write `views.Gen` in `internal/views/gen.go`, tagged `// bondstone: REQ-VEW-011` (research R9, data-model.md `GenResult`, `GenChange.Action`, `ViewCounts`): `Make`, `Judge` and `Orphans`; delete every orphan; write every `Missing` and `Stale` view with `os.MkdirAll` and `os.WriteFile`, the view's text as it is, LF only, no byte-order mark; touch nothing else; count written, deleted, unchanged and not written; order the changes by path compared without case, a deletion before a writing of the same path, then by bytes, in a function of its own with the same tag; a file that cannot be deleted or written is an environment error with the message and hint of contracts/commands.md *Exit status* (depends on T042)
- [X] T044 [US1] In `internal/cli/gen.go`, tag `genRepo` `// bondstone: REQ-VEW-011`, since it stops on a wrong configuration and reads the documents whatever their problems; check that it runs the gate on `GenResult.Diags` with today's date in UTC and without the graph, so that waivers drop what they cover and no check of waivers runs (research R9) (depends on T043)
- [X] T045 [US1] In `internal/diag/report.go`, write the text of `gen` in a function of its own tagged `// bondstone: REQ-VEW-011` (research R10, contracts/commands.md *Text*): the lines `wrote <file> (view <view>)` and `deleted <file> (view <view>)`, then the diagnostics as the function tagged `REQ-OUT-001` writes them, then `Views: <n> written, <n> deleted, <n> unchanged, <n> not written.` but while `Views` is nil, then the summary, and no `Checked` line; call it where the report is written for `gen`. Edit no line of the regions tagged `REQ-HIS-001`, `CMD-packs` or `REQ-CMP-008` (depends on T001)
- [X] T046 [US1] Run `go test ./internal/text/... ./internal/markdown/... ./internal/documents/... ./internal/views/... ./internal/cli/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-vew-00[1-3]|req-vew-00[67]|req-vew-011|req-doc-002)-'`: all pass but T005, T006, T025 and T026, which wait for US3, T017, which waits for US2, and T031, which waits for US4; then `go test ./...` passes but those (depends on T036–T045)

**Checkpoint**: `bondstone gen` writes the decision log and every other table, the same bytes on every machine; a second run changes nothing.

---

## Phase 4: User Story 2 - Write trees and matrices (Priority: P2)

**Goal**: The changelog is a tree of releases and what they include, and the commands and their capabilities a matrix.

**Independent Test**: The scripts of REQ-VEW-004 and 005 and *Paths between folders* of REQ-VEW-006 pass.

### Tests for User Story 2

- [X] T047 [P] [US2] Write `testdata/scripts/req-vew-004-levels-of-links.txtar` for *Levels of links* of REQ-VEW-004: on its repository, the profile view `chain`; `docs/chain.md` ends with the five lines of the scenario (compared with `cmp` against the whole text)
- [X] T048 [P] [US2] Write `testdata/scripts/req-vew-004-no-link-back.txtar` for *No link back* of REQ-VEW-004: the profile view `back`; `docs/back.md` is exactly `ADR-001` with `ADR-002` below it and nothing below that, and `ADR-002` with `ADR-003` below it and nothing below that (compared with `cmp`)
- [X] T049 [P] [US2] Write `testdata/scripts/req-vew-004-a-target-that-does-not-exist.txtar` for *A target that does not exist* of REQ-VEW-004: `ADR-003` superseding `ADR-009` instead; `docs/chain.md` lists `  - ADR-009` below `ADR-003`, as plain text, and nothing below it
- [X] T050 [P] [US2] Write `testdata/scripts/req-vew-005-one-link.txtar` for *One link* of REQ-VEW-005: its repository and the profile view `constraints`; the lines of its layout are the four of the scenario
- [X] T051 [P] [US2] Write `testdata/scripts/req-vew-005-a-path-of-two-links.txtar` for *A path of two links* of REQ-VEW-005: the pack `cli` and the bridge `cli-capability` added, `CMD-add` implementing `CAP-habits`, and the profile view `command-decisions`; the row of `CMD-add` is `| [CMD-add](CMD-add.md) |  | x |`
- [X] T052 [P] [US2] Add unit tests to `internal/views/make_test.go` for the tree and the matrix: a node on the way from the root left out at any depth, deeper levels ascending with `reverse: true`, a tree that selects nothing has no line of its layout; a matrix's columns ascending with `reverse: true`, a path through a target that does not exist leads nowhere

### Implementation for User Story 2

- [X] T053 [US2] Write the tree in `internal/views/make.go`, a function of its own tagged `// bondstone: REQ-VEW-004` (research R3): the first level in the order of `Less` and `reverse`, each level below by the walk of T041 along the next name of `follow`, ascending, two more spaces of indent per level, a node on the path from the root left out, a target that names no node as its id alone with nothing below; `- <link>: <title>` and ` (<status>)` when the node has a status; called by `Make` for `layout: tree` (depends on T041)
- [X] T054 [US2] Write the matrix in `internal/views/make.go`, a function of its own tagged `// bondstone: REQ-VEW-005`: the columns that `columns` matches, ascending, as links; the rows that `rows` matches, in the order of `Less` and `reverse`; `x` where following each name of `path` in turn, through nodes that exist, reaches the column; called by `Make` for `layout: matrix` (depends on T041)
- [X] T055 [US2] Run `go test ./internal/views/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-vew-00[45]|req-vew-006-paths-between-folders)'`: all pass; then `go test ./...` passes but the scripts that wait for US3 and US4 (depends on T053, T054)

**Checkpoint**: Every view of the library can be written.

---

## Phase 5: User Story 3 - Tell a missing, stale or left-over view in a check (Priority: P3)

**Goal**: `check` makes every view as `gen` would, compares the whole text but line endings, a byte-order mark and the last LF, reports `view.missing`, `view.stale` and `view.orphan`, offers `bondstone gen`, and explains and lists the new checks.

**Independent Test**: The scripts of REQ-VEW-001, 008 and 009, *Delete what no view makes* and *A file that changed in case* of REQ-VEW-011, `TestEveryCheckIsExplained` and `TestEveryDiagnosticHasAHint` pass; once T076 and T077 are done, `go test ./...` passes but the tests of this repository, which wait for US8.

### Tests for User Story 3

- [X] T056 [P] [US3] Write `testdata/scripts/req-vew-008-missing.txtar` for *Missing* of REQ-VEW-008: the repository of *A table of decisions* before `gen`; `check --format json` reports `view.missing` with `file` `"docs/adr/README.md"`, `line`, `column` and `node` `null`, `detail` `"adr/decision-log"`, `fix` `["bondstone", "gen"]`, the message and hint of contracts/diagnostics.md, exit status 1
- [X] T057 [P] [US3] Write `testdata/scripts/req-vew-008-stale-after-a-document-changed.txtar` for *Stale after a document changed* of REQ-VEW-008: after `gen`, the title of `ADR-002` changed; `check` writes one line starting `docs/adr/README.md: error view.stale: ` and ending with ` Fix: bondstone gen`, exit status 1
- [X] T058 [P] [US3] Write `testdata/scripts/req-vew-008-stale-after-an-edit-by-hand.txtar` for *Stale after an edit by hand* of REQ-VEW-008: after `gen`, a sentence added at the end of `docs/adr/README.md`; `view.stale` at `docs/adr/README.md`
- [X] T059 [P] [US3] Write `testdata/scripts/req-vew-008-line-endings-a-byte-order-mark-and-the-last-lf-do-not-count.txtar` for *Line endings, a byte-order mark and the last LF do not count* of REQ-VEW-008: three copies after `gen`, `docs/adr/README.md` through `crlf`, through `bom`, and through `noeol`; `check` in each reports nothing about the view, exit status 0
- [X] T060 [P] [US3] Write `testdata/scripts/req-vew-008-checked-out-with-crlf.txtar` for *Checked out with CRLF* of REQ-VEW-008: after `gen`, `.gitattributes` with `*.md text eol=crlf`, committed, `docs/adr/README.md` removed and checked out again, so that it holds a CR (`grep`); `check` reports nothing about the view, exit status 0
- [X] T061 [P] [US3] Write `testdata/scripts/req-vew-008-a-file-that-gitignore-ignores.txtar` for *A file that .gitignore ignores* of REQ-VEW-008: the repository of *Missing* whose `.gitignore` holds `docs/adr/README.md`; `check --format json` reports `view.missing` at `docs/adr/README.md` with the message of contracts/diagnostics.md that names `.gitignore` and `fix` `null`; and `gen` writes nothing there, reports the same diagnostic, writes `Views: 0 written, 0 deleted, 0 unchanged, 1 not written.`, exit status 1
- [X] T062 [P] [US3] Write `testdata/scripts/req-vew-008-a-merge-that-left-the-view-in-conflict.txtar` for *A merge that left the view in conflict* of REQ-VEW-008: after `gen`, committed on `main`; branches `a` and `b` from `main`, each adding a decision of its own and running `gen`, committed; on `a`, `! exec git merge -q b`, leaving `docs/adr/README.md` unmerged with conflict markers below its first line (the decisions themselves do not conflict); `check` reports `view.stale` at `docs/adr/README.md` once (`--format json`, counted); `gen` writes the view with both decisions and no `<<<<<<<`; `check` again reports nothing about it
- [X] T063 [P] [US3] Write `testdata/scripts/req-vew-008-severities-and-waivers.txtar` for *Severities and waivers* of REQ-VEW-008: the repository of T057 once with `severities: {view.stale: warn}` and once with a waiver of `view.stale` on the file `docs/adr/README.md` until 2027-06-30 with a reason; `check --date 2027-01-01` in the first reports `view.stale` as a warning, exit status 0; in the second nothing about the view and no `waiver.unused`, exit status 0
- [X] T064 [P] [US3] Write `testdata/scripts/req-vew-009-a-view-that-is-gone.txtar` for *A view that is gone* of REQ-VEW-009: on its repository, `check --format json` reports `view.orphan` with `file` `"docs/notes/README.md"`, `detail` `"notes/index"`, `fix` `["bondstone", "gen"]` and the message and hint of contracts/diagnostics.md
- [X] T065 [P] [US3] Write `testdata/scripts/req-vew-009-a-view-that-writes-another-file-now.txtar` for *A view that writes another file now* of REQ-VEW-009: the pack `adr` copied into `.bondstone/packs/adr/`, `gen` run and committed, then the view's `file` changed to `docs/adr/index.md`; `check` reports `view.orphan` at `docs/adr/README.md` and `view.missing` at `docs/adr/index.md`
- [X] T066 [P] [US3] Write `testdata/scripts/req-vew-009-only-in-this-repository.txtar` for *Only in this repository* of REQ-VEW-009: `example/` with a `.bondstone/profile.yaml` of its own and a generated `example/docs/README.md`; a submodule at `vendor/` made with `gitlink`, holding a generated `vendor/README.md`; a generated `docs/draft.md` that `.gitignore` ignores, not tracked; a generated `notes.txt`; `check` reports no `view.orphan`
- [X] T067 [P] [US3] In `internal/diag/checks_test.go`, make `TestEveryCheckIsExplained` hold the changed scenario *Every built-in check is explained* of REQ-OUT-005: `view.missing`, `view.stale`, `view.orphan` and `view.blocked` among the checks with `error`, not marked as varying; the explanations of the first three say that `bondstone gen` resolves them, and that of `view.stale` that line endings, a byte-order mark and the LF at the end of a view do not count
- [X] T068 [P] [US3] In `cmd/bondstone/hints_test.go`, make `TestEveryDiagnosticHasAHint` hold the changed scenario *Every diagnostic has a hint* of REQ-OUT-005: add `req-vew-*.txtar` to its patterns, and update its comment
- [X] T069 [P] [US3] Write unit tests in `internal/repo/ignored_test.go` for `Ignored`, on repositories the test builds with git: a path that a `.gitignore` lists, a path below an ignored folder, a negated pattern, a `.gitignore` in a subfolder, a path that only `.git/info/exclude` or `core.excludesFile` lists (not ignored); the repository's index and objects unchanged afterwards; git not run for no path (data-model.md `repo.Ignored`)

### Implementation for User Story 3

- [X] T070 [US3] In `internal/diag/checks.go`, add `ViewMissing`, `ViewStale`, `ViewOrphan` and `ViewBlocked` and their entries in `Checks`, default `error`, with *Fires*, *Why* and *Fix* of contracts/diagnostics.md *Explanations*, in the regions already tagged `REQ-OUT-005` (data-model.md `diag` checks, research R13); `rules` and `explain` read them unchanged (depends on T067)
- [X] T071 [P] [US3] Write `(*Repo).Ignored(paths []string)` in the new file `internal/repo/ignored.go`, tagged `// bondstone: REQ-VEW-008` (research R6, ADR-056): the id of the empty blob from `git hash-object --stdin`; a temporary index outside the repository, named by `GIT_INDEX_FILE`, filled with `git update-index --add --index-info`; `git ls-files -z -c -i --exclude-per-directory=.gitignore` on it; each with `--no-replace-objects` and `-c core.ignorecase=false` as every command of `repo`; the temporary index removed; no git process for no path. Edit no other file of `internal/repo/` (depends on T069)
- [X] T072 [US3] In `internal/views/state.go`, in the function tagged `REQ-VEW-008`, judge a missing view whose file `repo.Ignored` says is ignored as `Ignored`, asking once for every missing view of the run; and write `views.Orphans`, tagged `// bondstone: REQ-VEW-009` (research R7, data-model.md `Orphan.View`): each path of the file set that ends in `.md`, is no symbolic link, is present and lies in no other repository's folder, read up to its first LF, whose first line `text.GeneratedView` accepts and whose path is the `file` of no view in use, compared exactly; sorted by path (depends on T071)
- [X] T073 [US3] In `internal/views/check.go`, let `views.Check` make, judge and find orphans (wiring), and write the diagnostics, on no node, without a line, at the view's file, with the qualified name as `Detail`, the messages and hints of contracts/diagnostics.md: `view.missing` with the fix `["bondstone", "gen"]`, or without a fix and with its own message and hint when `.gitignore` ignores the file, and `view.stale` with the fix, in a function of its own tagged `// bondstone: REQ-VEW-008`; `view.orphan` with the fix, naming the view of its first line, in a function of its own tagged `// bondstone: REQ-VEW-009` (depends on T070, T072)
- [X] T074 [US3] In `views.Gen`, already tagged `REQ-VEW-011`, write no `Ignored` view, count it as not written, and give its `view.missing` diagnostic of T073 in `GenResult.Diags` (data-model.md `GenResult`) (depends on T073)
- [X] T075 [US3] Run `go test ./internal/repo/... ./internal/views/... ./internal/diag/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-vew-00[189]|req-vew-011)-|TestEveryDiagnosticHasAHint'`: all pass but T031, which waits for US4 (depends on T070–T074)
- [X] T076 [US3] Generate the views of the test repositories that earlier builds made, wherever their packs, bridges, adapters or profiles declare views, since a check now reports the missing ones. Run `go test ./cmd/bondstone -run TestScripts`; for each script of an earlier build that now fails only on `view.missing`, `view.stale` or `view.orphan` of a view of a component it uses, add `exec bondstone gen` where a user would run it: after the repository is written and before its first `git add -A`; in a script with a base, also after the change is put in place and before it is committed and checked; and where a script edits documents and checks again, before that check. Where a `want.json` or an output then lists a view's file, such as in `files` of a diff rule, update it to what the engine writes. Where the outcome then differs from what the script's scenario says in anything but views, stop and bring it to the user; never lower a severity or waive a check of views to make a script pass. The scripts on the example (`acceptance-5-*`, `req-rul-030-the-example`) wait for the example's views (T107). `TestFixturesOfTheLibrary` waits for US7
- [X] T077 [US3] In `cmd/bondstone/repository_test.go`, make `TestCheckWithinSeconds`, scenario 20, run `bondstone gen` on its generated repository before each of its commits, so that its timed checks still end with exit status 0, now with every view made and compared on its 1,000 documents; leave `generated_test.go` as it is unless its repository declares no view, and change nothing else of the test. This is one of the two edits the user agreed to exempt (see *This repository's own change*). Run it with `-v` and note both times; when one is over its limit of REQ-HIS-013, make the engine faster (anchors and sources indexed once per run, `Orphans` reading one line per file), never loosen the test (depends on T074)

**Checkpoint**: A view that lags behind the documents fails the check, and `bondstone gen` is offered as its fix.

---

## Phase 6: User Story 4 - Never write over a file written by hand (Priority: P4)

**Goal**: A file that is not generated, a symbolic link, a folder or another repository's folder at a view's place is reported as `view.blocked`, and left as it is.

**Independent Test**: The scripts of REQ-VEW-010 and *A view it does not write* of REQ-VEW-011 pass.

### Tests for User Story 4

- [X] T078 [P] [US4] Write `testdata/scripts/req-vew-010-a-readme-written-by-hand.txtar` for *A README written by hand* of REQ-VEW-010: on its repository, after `settime docs/adr/README.md`, `gen` and then `check` each report `view.blocked` at `docs/adr/README.md` with the detail `adr/decision-log`, no fix, the message and hint of contracts/diagnostics.md, exit status 1; `sametime` holds and the file equals its copy (`cmp`)
- [X] T079 [P] [US4] Write `testdata/scripts/req-vew-010-a-symbolic-link-and-a-folder.txtar` for *A symbolic link and a folder* of REQ-VEW-010: one copy where `docs/adr/README.md` is a symbolic link (`symlink`) to a generated `docs/log.md`, committed, one where it is a folder holding a file; `gen` in each reports `view.blocked` at `docs/adr/README.md` with the message of a symbolic link or of a folder; the link, the folder and its file stay, and `docs/log.md` is unchanged (`cmp`)
- [X] T080 [P] [US4] Write `testdata/scripts/req-vew-010-another-repository.txtar` for *Another repository* of REQ-VEW-010: a profile view `inner` with `file: example/docs/README.md`, and `example/` holding a `.bondstone/profile.yaml` of its own; `gen` reports `view.blocked` at `example/docs/README.md` with the message of another repository, and writes nothing in `example/` (`! exists example/docs/README.md`)

### Implementation for User Story 4

- [X] T081 [US4] In `internal/views/check.go`, write `view.blocked`, a function of its own tagged `// bondstone: REQ-VEW-010`: one diagnostic per `Blocked` view, without a fix, its message and hint by the reason of `Judged.Why` as contracts/diagnostics.md gives them (data-model.md `Judged.Why`); `views.Check` reports them, and `views.Gen` counts each as not written and gives its diagnostic in `GenResult.Diags`, writing nothing there (depends on T073)
- [X] T082 [US4] Run `go test ./cmd/bondstone -run 'TestScripts/(req-vew-010|req-vew-011)-'`: all pass; then `go test ./...` passes but the tests of this repository and of the library's fixtures (depends on T081)

**Checkpoint**: No README written by hand is ever lost to a view.

---

## Phase 7: User Story 5 - Give programs the result of gen (Priority: P5)

**Goal**: `gen --format json` gives the files written and deleted and the counts, as `check` gives its diagnostics.

**Independent Test**: The scripts of REQ-VEW-012 pass.

### Tests for User Story 5

- [X] T083 [P] [US5] Write `testdata/scripts/req-vew-012-written-and-deleted-as-data.txtar` for *Written and deleted as data* of REQ-VEW-012: the repository of *A view that is gone* with the pack `adr` added and the decision log missing; `gen --format json` compared with a `want.json`: `command` `"gen"`, `outcome` `"ok"`, `changes` with the written `docs/adr/README.md` before the deleted `docs/notes/README.md`, `views` `{"written": 1, "deleted": 1, "unchanged": 0, "unwritten": 0}`, exit status 0
- [X] T084 [P] [US5] Write `testdata/scripts/req-vew-012-a-view-not-written-as-data.txtar` for *A view not written as data* of REQ-VEW-012: on the repository of *A README written by hand*, `gen --format json` compared with a `want.json`: `outcome` `"violations"`, `view.blocked` with `detail` `"adr/decision-log"` and `fix` `null`, `changes` `[]`, `views` `{"written": 0, "deleted": 0, "unchanged": 0, "unwritten": 1}`, exit status 1; and on a copy whose configuration is wrong, `changes` `[]` and `views` `null`, exit status 2

### Implementation for User Story 5

- [X] T085 [US5] In `internal/diag/json.go`, write `changes` and `views` of `gen` after `summary`, in a function of its own tagged `// bondstone: REQ-VEW-012` (research R10, contracts/commands.md *JSON*, data-model.md `GenPart.Views`): `changes` a list of `{"action", "file", "view"}` in the order of the text, `[]` when empty, `views` the four counts or `null`; no `loaded`, `checked` or `base`. `update` writes `changes` too: let one field write `changes` for both, in the region tagged `REQ-OUT-002`; if `update`'s field lies in a region tagged `REQ-CMP-008` or for CMD-update, stop and bring it to the user. Edit no line of the region tagged `REQ-HIS-001` (depends on T045)
- [X] T086 [US5] Run `go test ./internal/diag/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-vew-012|req-cmp-)'`: all pass, the scripts of `update` unchanged (depends on T085)

**Checkpoint**: An agent or a hook can read which files `gen` changed.

---

## Phase 8: User Story 6 - Reject views that could never show anything (Priority: P6)

**Goal**: `profile check` reports a column that no selected type has, a tree whose links do not join, a matrix whose path cannot reach its columns, and a view written into `.bondstone/`; the views of the library pass.

**Independent Test**: The scripts of REQ-CFG-041 pass, and `profile check` on this repository and on a copy of the example reports nothing.

### Tests for User Story 6

- [X] T087 [P] [US6] Write `testdata/scripts/req-cfg-041-the-views-of-the-library.txtar` for *The views of the library* of REQ-CFG-041: a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, `exec bondstone update`; `profile check` reports nothing about any view (`! stdout view`), exit status 0
- [X] T088 [P] [US6] Write `testdata/scripts/req-cfg-041-a-view-in-the-configuration-folder.txtar` for *A view in the configuration folder* of REQ-CFG-041: a profile view with `file: .bondstone/README.md`; `profile check` reports `config.invalid` at that value with the message of contracts/diagnostics.md, exit status 2
- [X] T089 [P] [US6] Write `testdata/scripts/req-cfg-041-columns-that-no-selected-type-has.txtar` for *Columns that no selected type has* of REQ-CFG-041: the profile table of the scenario; four `config.invalid` errors at `code`, `depends-on`, `constrained-by` and `document`, each naming the type `adr`, and nothing about `owner`, `status` or `constrains`
- [X] T090 [P] [US6] Write `testdata/scripts/req-cfg-041-columns-of-a-role.txtar` for *Columns of a role* of REQ-CFG-041: the components of the scenario and the two profile tables; `config.invalid` at the second table's `supersedes` only, naming the types with the role `change`
- [X] T091 [P] [US6] Write `testdata/scripts/req-cfg-041-a-tree-whose-links-do-not-join.txtar` for *A tree whose links do not join* of REQ-CFG-041: the three profile trees; `config.invalid` at the second tree's `supersedes`, saying that the types reached by `constrains` have no such link, and at the third's `constrained-by`; nothing about the first
- [X] T092 [P] [US6] Write `testdata/scripts/req-cfg-041-a-matrix-whose-path-does-not-reach-its-columns.txtar` for *A matrix whose path does not reach its columns* of REQ-CFG-041: the two profile matrices; `config.invalid` at the first's `implements`, saying that it reaches `capability` and the columns are `adr`; nothing about the second
- [X] T093 [P] [US6] Write `testdata/scripts/req-cfg-041-selectors-without-types.txtar` for *Selectors without types* of REQ-CFG-041: the profile table with `select: {status: accepted}` and `columns: [id, code]`; `code` reported once, as REQ-CFG-029 reports a name the configuration does not declare, and nothing more about the table

### Implementation for User Story 6

- [X] T094 [US6] In `internal/diag/`, add the problem kind `ProblemViewFit` and its hint of contracts/diagnostics.md *The configuration of views*, beside the other problem kinds and in the regions their hints already lie in (data-model.md `diag.ProblemViewFit`)
- [X] T095 [US6] Write `(*loader).fitViews()` in the new file `internal/config/viewfit.go`, tagged `// bondstone: REQ-CFG-041` (research R11): a `file` that starts with `.bondstone/`; for tables, trees and matrices, the types of a selector from its own `type` and the holders of its own `role`, a selector with neither not checked; a link reaching the types its `to` names and an inverse those its `from` names, each a type or the holders of a role (`Model.Allows`); every case of the table of contracts/diagnostics.md, with its place and message, as `config.invalid` with `ProblemViewFit`; a name that did not resolve, or a component whose links are uncertain, skipped. Call it after `resolveUses` in the loader, wiring (depends on T002, T094)
- [X] T096 [US6] Run `go test ./internal/config/...`, `go test ./cmd/bondstone -run 'TestScripts/req-cfg-'` and `bondstone profile check` on this repository and on a copy of the example: all pass, and no view of `library/` or of the example is refused. Where a view of `library/` is refused, stop and bring it to the user before any component changes (depends on T095)

**Checkpoint**: A view that would always be empty is a configuration error where it is declared.

---

## Phase 9: User Story 7 - Generate the views of a fixture before it is checked (Priority: P7)

**Goal**: `pack test` writes the views of each state of a fixture before committing it, unless the fixture says `gen: false`.

**Independent Test**: The scripts of REQ-FXT-003, the six that exist and the three new ones, and `TestFixturesOfTheLibrary` pass.

### Tests for User Story 7

- [X] T097 [P] [US7] Write `testdata/scripts/req-fxt-003-views-generated-first.txtar` for *Views generated first* of REQ-FXT-003: `source library/packs/adr src/packs/adr`, a fixture without `gen` whose head holds two complete decisions and no `docs/adr/README.md`, expecting nothing; `pack test src/packs/adr` passes it
- [X] T098 [P] [US7] Write `testdata/scripts/req-fxt-003-views-of-a-base.txtar` for *Views of a base* of REQ-FXT-003: a fixture of that pack whose `base/` holds the accepted `ADR-001` and whose `head/` adds the proposed `ADR-002`, neither with a view, each with the profile diff rule `log-unchanged` of the scenario, expecting that rule on the change once; `pack test src/packs/adr` passes it
- [X] T099 [P] [US7] Write `testdata/scripts/req-fxt-003-views-not-generated.txtar` for *Views not generated* of REQ-FXT-003: a fixture with `gen: false` whose head holds two complete decisions and no view, expecting `{rule: view.missing, file: docs/adr/README.md, severity: error, detail: adr/decision-log}`; it passes; a copy without `gen: false` fails, listing that entry as expected and not reported

### Implementation for User Story 7

- [X] T100 [US7] In `internal/fixtures/read.go`, let `Fixture.Gen` be true unless `fixture.yaml` says `gen: false`, in the function already tagged `REQ-FXT-002` (data-model.md `Fixture.Gen`)
- [X] T101 [US7] In `internal/fixtures/`, let `Run` take a `GenFunc` beside its `CheckFunc` and pass it down to `build` (wiring); in `build`, already tagged `REQ-FXT-003`, call it after copying each state and before `git add -A`, when `Fixture.Gen`: for a fixture with a base, on the base with the base's configuration, then on the head with the head's; a `GenFunc` that cannot write makes the fixture fail as a check that cannot run does, a `config.invalid` error at its head profile with the message of contracts/commands.md *pack test* (research R12, data-model.md `GenFunc`). Edit no line of `Compare` (REQ-FXT-004) or of the regions tagged `REQ-FXT-005` or `REQ-FXT-006` (depends on T100)
- [X] T102 [US7] In `internal/cli/packtest.go`, give `fixtures.Run` a `GenFunc` that runs `genRepo` on the fixture's repository with its library, source and date, writing nothing while its configuration is wrong or a pin is missing (wiring, no tag) (depends on T101, T044)
- [X] T103 [US7] Run `go test ./internal/fixtures/...`, `go test ./cmd/bondstone -run 'TestScripts/req-fxt-|TestFixturesOfTheLibrary'` and `pack test library/packs/* library/bridges/* library/adapters/* library/presets/*`. Where a fixture fails because the engine misreads a requirement, fix the engine. Where it fails because its fixture is wrong now that views are written, fix the fixture's files, never a manifest or a template, so that no pin moves. Where only a change of a component's manifest, template or view would make it pass, stop and bring the failure to the user; only with the user's agreement does the component change, and then the library is installed and pinned again here and in `example/` as AGENTS.md says (depends on T102)

**Checkpoint**: Every fixture of the library holds its views, and a fixture can show the checks of views.

---

## Phase 10: User Story 8 - Keep this repository, its example and a release current (Priority: P8)

**Goal**: This repository and its example hold their views and pass; the broken and changed example report their stale opportunity solution tree; a repository on `starter-cli` with the Spec Kit adapter passes a release, and its changelog lists each version.

**Independent Test**: The scripts of REQ-VEW-013 and 014, the acceptance scripts 1, 2, 3, 10 and 16, `TestViewsOfThisRepository` and `TestDocumentsOfThisRepository` pass; `go test ./...` passes.

### Implementation for User Story 8

- [X] T104 [US8] Complete the example where scenarios 1 to 3 of section 17 need more: compare `example/` with the table of section 17 (every node, status and link), and check that it has what scenarios 2 and 3 change: `SOL-2` addressing `OPP-2`, the tag `REQ-REM-001` above `send_due_reminders` in `src/reminders.py`, the accepted `ADR-003` with its section Decision, and the profile's diff rule `specs-updated` as a warning. Add only what is missing, nothing that section 17 does not name
- [X] T105 [US8] Write the views of the example with `bondstone gen`, with the engine and the library installed into a scratch prefix as AGENTS.md says: copy `example/` to a scratch folder, run `git init` and `git add -A` there, `bondstone update --restore` and `bondstone gen`, and copy the files it wrote back into `example/` (`docs/adr/README.md`, `docs/capabilities/README.md`, `docs/capabilities/requirements.md`, `docs/capabilities/backlog.md`, `docs/discovery/README.md`, or whatever views its configuration declares); a second `gen` there writes `Views: 0 written, 0 deleted, <n> unchanged, 0 not written.`. In `example/README.md`, replace *Its views are not committed yet; `bondstone gen` writes them once it exists* with a sentence saying that its views are written by `bondstone gen` and committed (depends on T104, T103)
- [X] T106 [US8] Write the views of this repository with `bondstone gen` at its root, with that prefix and `bondstone update --restore` first: `docs/adr/README.md`, `docs/adr/changes.md`, `docs/capabilities/README.md`, `requirements.md`, `backlog.md` and `changes.md`, `docs/cli/README.md` and `capabilities.md`, `docs/releases/README.md`, `docs/bugs/README.md`, `CHANGELOG.md` and `specs/README.md`, or whatever views its configuration declares; a second `gen` changes nothing; `bondstone check` reports no diagnostic of a view (depends on T103)
- [X] T107 [US8] Commit the views of the example and of this repository, so that `TestChangeOfThisRepository` and `TestViewsOfThisRepository`, which run on a worktree of HEAD, see them; then run `go test ./cmd/bondstone -run 'TestScripts/(acceptance-5|req-rul-030)-|TestPinsOfThisRepository'`: the scripts on the example still pass, each giving `--date 2027-01-01`, and no pin moved (depends on T105, T106)

### Tests for User Story 8

- [X] T108 [P] [US8] Write `testdata/scripts/req-vew-013-the-example-is-clean.txtar` for *The example is clean* of REQ-VEW-013: `source example repo`, `git init`, `add`, `commit`; `check --date 2027-01-01` reports nothing, exit status 0; `gen` writes `Views: 0 written, 0 deleted, <n> unchanged, 0 not written.` with the number of the example's views; `git status --porcelain` writes nothing (depends on T107)
- [X] T109 [P] [US8] Write `testdata/scripts/req-vew-013-the-example-broken.txtar` for *The example broken* of REQ-VEW-013: on that copy, `SOL-2` addressing `OPP-9` and a tag for `REQ-REM-009` added in `src/reminders.py`; `check --date 2027-01-01 --format json` reports `link.broken` on `SOL-2` with the detail `OPP-9`, `code.unknown-node` with the detail `REQ-REM-009`, and `view.stale` at `docs/discovery/README.md` and at no other view (depends on T107)
- [X] T110 [P] [US8] Write `TestViewsOfThisRepository` in `cmd/bondstone/repository_test.go`, tagged `// bondstone: REQ-VEW-013` as AGENTS.md allows for a requirement without code of its own, for *This repository* of REQ-VEW-013: on a git worktree of this repository at HEAD, with the library installed beside the engine as the other tests of this repository do, `check` reports no diagnostic whose rule starts with `view.`, and `gen` writes and deletes nothing: `changes` is `[]` and `git status --porcelain` in the worktree writes nothing (depends on T107)
- [X] T111 [P] [US8] In `cmd/bondstone/repository_test.go`, make `TestDocumentsOfThisRepository` count no generated file under `docs/`, telling one by `text.GeneratedView` on its bytes; change nothing else of the test, and keep its tag. This is the other edit the user agreed to exempt (see *This repository's own change*) (depends on T107)
- [X] T112 [P] [US8] Run `go test ./cmd/bondstone -run 'TestThisRepository|TestDocumentsOfThisRepository|TestRulesOfThisRepository|TestChangeOfThisRepository'`: *This repository* of REQ-DOC-001 holds again with this repository's views, and no other test of this repository fails on a view (depends on T111)
- [X] T113 [P] [US8] Write `testdata/scripts/req-vew-013-the-example-changed.txtar` for *The example changed* of REQ-VEW-013: the example committed on `main` before the break; on `work`, the break of T109, an edit of the section Decision of `ADR-003` and of the body of `send_due_reminders`, from files of the archive outside the repository; `check --base=main --date 2027-01-01 --format json` reports what T109 reports, `history.immutable` on `ADR-003`, and `profile/specs-updated` on `CAP-reminders` as a warning (depends on T107)
- [X] T114 [P] [US8] Write `testdata/scripts/req-vew-014-the-changelog.txtar` for *The changelog* of REQ-VEW-014: on its repository, `gen` then `check`; `CHANGELOG.md` ends with the seven lines of the scenario (compared with `cmp` against the whole text, the file of `BUG-001` filled in); the check reports nothing, exit status 0
- [X] T115 [P] [US8] Write `testdata/scripts/req-vew-014-an-unfinished-change.txtar` for *An unfinished change* of REQ-VEW-014: `1.1.0` also including `004-export`, a Spec Kit folder with a spec, a plan and unticked tasks, `gen` run after the change; `check` reports `release-change/released-finished` on `1.1.0` with the detail `004-export`, exit status 1
- [X] T116 [P] [US8] Write `testdata/scripts/req-vew-014-no-date.txtar` for *No date* of REQ-VEW-014: `1.1.0` without its date, `gen` run; `check` reports `release/released-dated` on `1.1.0`, exit status 1
- [X] T117 [P] [US8] Write `testdata/scripts/req-vew-014-a-later-edit.txtar` for *A later edit* of REQ-VEW-014: the repository committed on `main` after `gen`; on `work`, the highlights of the released `1.0.0` edited from a file of the archive; `check --base=main` reports `history.immutable` on `1.0.0`, exit status 1
- [X] T118 [US8] See `TestViewsOfThisRepository` fail when it should: in a scratch git worktree of HEAD, add a sentence to `docs/adr/README.md` and run the test's steps on it, `check` then `gen`; `check` reports `view.stale` there and `gen` writes the file, so that the test would fail. Remove the scratch worktree afterwards (depends on T110)
- [X] T119 [US8] Run `go test ./cmd/bondstone -run 'TestScripts/(req-vew-01[34])-|TestViewsOfThisRepository'`. Where a script fails because the engine misreads a requirement, fix the engine in the function tagged for it. Where it fails because a rule of `starter-cli` or of the adapter leaves a dead end, stop and bring it to the user before any component changes (depends on T108–T117)

### Acceptance for User Story 8

- [X] T120 [P] [US8] Write `testdata/scripts/acceptance-1-clean.txtar`, `# Acceptance: 1. Clean` and `# On the example: clean`: the example committed in a repository of its own; `check --date 2027-01-01 --format json` compared with `want.json`, no diagnostic, exit status 0; then `gen` changes nothing (`Views: 0 written, 0 deleted, <n> unchanged, 0 not written.`) and `git status --porcelain` writes nothing (depends on T107)
- [X] T121 [P] [US8] Write `testdata/scripts/acceptance-2-broken.txtar`, `# Acceptance: 2. Broken` and `# On the example: broken`: the break of T109; `check --date 2027-01-01 --format json` compared with `want.json`: `link.broken` on `SOL-2`, `code.unknown-node` for `REQ-REM-009` and `view.stale` at `docs/discovery/README.md`, exit status 1 (depends on T107)
- [X] T122 [P] [US8] Write `testdata/scripts/acceptance-3-changed.txtar`, `# Acceptance: 3. Changed` and `# On the example: changed`: the history of T113; `check --base=main --date 2027-01-01 --format json` compared with an expanded `want.json` (`rev`, `expand` for the base): the diagnostics of T121, `history.immutable` on `ADR-003` and `profile/specs-updated` on `CAP-reminders` as a warning, exit status 1 (depends on T107)
- [X] T123 [P] [US8] Write `testdata/scripts/acceptance-10-views-twice.txtar`, `# Acceptance: 10. Repeatable` and `# Generating views twice; the scaffolded document comes with build editing: views-twice`, on the repository of REQ-VEW-014: after `gen`, `settime` on every file; a second `gen --format json` gives `changes` `[]` and every view unchanged, `sametime` holds; `check --format json` compared with `want.json`, no diagnostic, exit status 0
- [X] T124 [P] [US8] Write `testdata/scripts/acceptance-16-changelog.txtar`, `# Acceptance: 16. Release` and `# The changelog lists the features and bugs of each version: changelog`: the repository of REQ-VEW-014 after `gen`; `check --format json` compared with `want.json`, no diagnostic, and `CHANGELOG.md` compared with `cmp` against the text of T114
- [X] T125 [P] [US8] Write `testdata/scripts/acceptance-16-an-unfinished-change.txtar`, `# Acceptance: 16. Release` and `# A released version with an unfinished change: an-unfinished-change`: the change of T115; compared with `want.json`: `release-change/released-finished` on `1.1.0`, exit status 1
- [X] T126 [P] [US8] Write `testdata/scripts/acceptance-16-no-date.txtar`, `# Acceptance: 16. Release` and `# A released version without a date: no-date`: the change of T116; compared with `want.json`: `release/released-dated` on `1.1.0`, exit status 1
- [X] T127 [P] [US8] Write `testdata/scripts/acceptance-16-a-later-edit.txtar`, `# Acceptance: 16. Release` and `# A later edit of a released version: a-later-edit`: the change of T117; `check --base=main --format json` compared with an expanded `want.json`: `history.immutable` on `1.0.0`, exit status 1
- [X] T128 [US8] Add `REQ-VEW-014` to the tag of the tree layout in `internal/views/make.go`, `// bondstone: REQ-VEW-004, REQ-VEW-014`, as the plan says; it has no code of its own (depends on T053)
- [X] T129 [US8] Run `go test ./cmd/bondstone -run 'TestScripts/acceptance-(1|2|3|10|16)-'`, then `go test ./...`: all pass (depends on T119–T128)

**Checkpoint**: Every user story is done; this repository, its example and a release on `starter-cli` hold their views and pass.

---

## Phase 11: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: write views with `bondstone gen`, report a view that is missing, stale, left over or blocked, reject views that could never show anything, and write the views of every fixture.

- [X] T130 Move what the engine can do from now on from the full profile to the active one: the full profile of section 16.3 of `docs/design.md` has been the active one since build adapter, and the views it declares come from the components it takes, so no key moves. Rewrite the comment at the top of `.bondstone/profile.yaml`: `bondstone check` also makes every view of the components in use and reports one that is missing, stale, left over or blocked, and `bondstone gen` writes them; this repository commits its views. Change no severity, waiver or `not-documents` entry
- [X] T131 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*` now writes the views of each state before it commits it; run it, and see that T103 left none failing and none that cannot run. In its header comment, say that `pack test` runs every fixture of every pack, bridge, adapter and preset of `library/`, its views written first unless it says `gen: false`, and list there each fixture that it cannot run and why, or say that there is none. Where a fixture of `library/` fails because this build's checks changed what it reports, fix its files as T103 says, and bring a needed change of a manifest, a template or a view to the user (depends on T103)
- [X] T132 [P] Make `scripts/verify.sh` also run `bondstone gen` after `bondstone check` on this repository and on the copy of the example, and fail when it writes or deletes a file (`git status --porcelain` not empty), so that a view committed by hand or forgotten fails CI; say so in its header comment
- [X] T133 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Build and run* adds `"$p/bin/bondstone" gen` (writes the views); *Tests* names `TestViewsOfThisRepository` (*This repository* of REQ-VEW-013) and the unit tests of `internal/views`, `text.GeneratedView`, `markdown.Headings` and `repo.Ignored`, and says that a script whose repository uses a component with a view runs `exec bondstone gen` before it commits and checks, and that a fixture with `gen: false` holds no views; *Tag text* names REQ-VEW-013, tagged on `TestViewsOfThisRepository`, and REQ-VEW-014, tagged with REQ-VEW-004 on the tree layout, beside the requirements with no code of their own; *git* adds, for views only and only when a view's file is not in the file set, `hash-object --stdin`, `update-index --add --index-info` on a temporary index named by `GIT_INDEX_FILE`, and `ls-files -z -c -i --exclude-per-directory=.gitignore`, which reads the repository's own `.gitignore` files only; and that this repository and `example/` commit their views, written by `bondstone gen`, never by hand.
  - `docs/format.md`, wherever it speaks of views or of generated files: the exact first line of a generated file, the fixed layout of tables, trees and matrices, LF line endings and no byte-order mark, and `gen: false` in `fixture.yaml`.
  - `example/README.md`, if T105 left anything that says views come later.
  - `specs/010-views/quickstart.md`, where a count, a message or an output differs from what the engine writes.
- [X] T134 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, `bondstone gen` among them:
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening: `bondstone gen` exists among the commands, and writes the views that are missing or stale and deletes the generated files that no view makes, never over a file it did not generate; `bondstone check` also reports views that are missing, stale, left over or blocked, and offers `bondstone gen` as the fix of the first three; `bondstone profile check` reports views that could never show anything; `bondstone pack test` writes the views of each fixture before it commits it.
    - *Steps*: the row *Write views* says `bondstone gen`, which exists: run it after changing documents or the configuration, and commit what it writes; never write or edit a view by hand, and never write over a file that `view.blocked` names.
    - *Check*: a `view.*` violation is fixed by running `bondstone gen`, as the check offers, but `view.blocked` and a view whose file `.gitignore` ignores, which are reported to the user.
  - In `companion/spec-kit/extension/commands/`, wherever a step checks: run `bondstone gen` before `bondstone check --base`, or when the check offers it; in `speckit.bondstone.release.md`, run `bondstone gen` after the release is written, so that the changelog and the list of releases show it; in `speckit.bondstone.finish.md`, the same before its *Check*. Change nothing else.
  - In `companion/spec-kit/preset/templates/tasks-documents.md` and `companion/spec-kit/preset/commands/speckit.tasks.md`, wherever they speak of views or of statuses that move, say that a status moved makes views stale and that `bondstone gen` writes them; change nothing else.
- [X] T135 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T134 wrote, so that finish uses them when this build ends (depends on T134)
- [X] T136 Run `bondstone gen` at the root and on a copy of the example after T130–T135, since documents changed, and commit what it writes (depends on T133, T135)
- [X] T137 [P] Check that `.github/workflows/` runs `go test ./...` on Linux, macOS and Windows and on Linux with git 2.25, so that *Always LF* and the scripts of `repo.Ignored` run on each; change nothing if it does, and say what is missing otherwise
- [X] T138 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01 --trailer "Spec-Impact: [CAP-adapters, CAP-history] <reason>"`, with the reason that the user agreed to for the edits of T077 and T111, and `bondstone check` at the root, and the check of the example as `scripts/verify.sh` runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, or by running `bondstone gen`, until both report no error and no warning, every feature of `specs/` included, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, CAP-views a draft, CMD-gen planned, and this feature, implemented and in no release. A `starter/living-specs-updated` or `starter-cli/references-updated` on a capability or a command that this build does not modify, other than CAP-adapters and CAP-history, means a region tagged for it was edited: undo that edit, or update that document and add it to `modifies` or `delivers-commands` of spec.md. Never add a severity, `ignore`, a waiver, a trailer the user has not agreed to or a `not-documents` entry, and never run `bondstone update`, to make the check pass: ask the user instead. Record the trailer for the report of finish, so that the commit carries it (depends on T130, T131, T136)
- [X] T139 Run the tests, the commands and the expectations of `specs/010-views/quickstart.md`, then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T138 leaves to the Documents phase, finish and the agreed trailer, which `verify.sh` sees once the commit carries it; the working tree holds no file that the runs wrote (depends on T130–T138)

---

## Phase 12: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release, and accepts the decisions under `decided-by` that are still proposed (ADR-006, ADR-054, ADR-055, ADR-056), once the user agrees.

The implementing tasks above tagged the code of every requirement, T110 tagged REQ-VEW-013 on `TestViewsOfThisRepository` and T128 tagged REQ-VEW-014 on the tree layout. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement, `draft` to `active` for a capability, `planned` to `experimental` for a command. Every status that moves makes views of this repository stale, such as `docs/capabilities/requirements.md`, `backlog.md` and `docs/cli/README.md`: run `bondstone gen` after the edits of this phase, as the check offers, and never edit a view by hand. After each activation, `bondstone check --base=bondstone-v01 --trailer "<the agreed trailer>"`, with the prefix of T138, reports no `code.uncovered` and no `history.step` for the node; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened. The capabilities say what they promise in their own words, citing no section, principle or decision number of `docs/design.md` or `docs/format.md`.

- [X] T140 Update CAP-views in `docs/capabilities/CAP-views.md` so that it says what was built: correct in place every requirement and scenario of REQ-VEW-001 to REQ-VEW-014 whose wording the implementation showed to be wrong or unclear, such as a message, a count, an order or what a view lists, and the counts of *Only what is stale* if the library declares other views than it says (T024)
- [X] T141 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-041 and its scenarios as their scripts now run
- [X] T142 Update CAP-documents in `docs/capabilities/CAP-documents.md` so that it says what was built: REQ-DOC-001 with the checks of views after the rules, and REQ-DOC-002 with generated files told by the first line of REQ-VEW-001, its scenario *Generated files* as its script now runs (T034)
- [X] T143 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: REQ-FXT-003 with the views of each state written before it is committed, `gen: false`, and what happens when they cannot be written, its scenarios as their scripts now run
- [X] T144 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: REQ-OUT-005 with `view.missing`, `view.stale`, `view.orphan` and `view.blocked` and their explanations, as the engine writes them
- [X] T145 Update the reference `docs/cli/CMD-gen.md` to match the code: its synopsis, options, the text and JSON output with their lines and keys in order, the exit statuses and the messages of a file that cannot be written or deleted, the hint of a command line that cannot be parsed, and its examples as `gen` writes them; move CMD-gen from `planned` to `experimental`
- [X] T146 Update the reference `docs/cli/CMD-check.md` to match the code: the checks of views, their fix, the example of `view.stale`, the hint that lists `gen` among the commands, and `detail` of a `view.*` check in the JSON table. CMD-check is `experimental` already and stays so
- [X] T147 Update the reference `docs/cli/CMD-pack-test.md` to match the code: the views of each state written before it is committed, `gen: false`, and a fixture whose views cannot be written. CMD-pack-test is `experimental` already and stays so
- [X] T148 Update the reference `docs/cli/CMD-rules.md` to match the code: the four checks of views among the built-in checks, and the count of rules and checks on this repository, as `bondstone rules` writes them (`51 rules: 4 of components and the profile, 47 built-in checks`, or what it writes now). CMD-rules is `experimental` already and stays so
- [X] T149 Activate REQ-VEW-001 in `docs/capabilities/CAP-views.md`; T036 tagged its code
- [X] T150 Activate REQ-VEW-002 in `docs/capabilities/CAP-views.md`; T041 tagged its code
- [X] T151 Activate REQ-VEW-003 in `docs/capabilities/CAP-views.md`; T041 tagged its code
- [X] T152 Activate REQ-VEW-004 in `docs/capabilities/CAP-views.md`; T053 tagged its code
- [X] T153 Activate REQ-VEW-005 in `docs/capabilities/CAP-views.md`; T054 tagged its code
- [X] T154 Activate REQ-VEW-006 in `docs/capabilities/CAP-views.md`; T038 and T040 tagged its code
- [X] T155 Activate REQ-VEW-007 in `docs/capabilities/CAP-views.md`; T039 tagged its code
- [X] T156 Activate REQ-VEW-008 in `docs/capabilities/CAP-views.md`; T042, T071 and T073 tagged its code
- [X] T157 Activate REQ-VEW-009 in `docs/capabilities/CAP-views.md`; T072 and T073 tagged its code
- [X] T158 Activate REQ-VEW-010 in `docs/capabilities/CAP-views.md`; T042 and T081 tagged its code
- [X] T159 Activate REQ-VEW-011 in `docs/capabilities/CAP-views.md`; T043, T044 and T045 tagged its code
- [X] T160 Activate REQ-VEW-012 in `docs/capabilities/CAP-views.md`; T085 tagged its code
- [X] T161 Activate REQ-VEW-013 in `docs/capabilities/CAP-views.md`; T110 tagged `TestViewsOfThisRepository` for it
- [X] T162 Activate REQ-VEW-014 in `docs/capabilities/CAP-views.md`; T128 tagged the tree layout for it
- [X] T163 Activate CAP-views in `docs/capabilities/CAP-views.md`, from `draft` to `active`, once its requirements are active (depends on T149–T162)
- [X] T164 Activate REQ-CFG-041 in `docs/capabilities/CAP-configuration.md`; T095 tagged its code
- [X] T165 REQ-DOC-001 in `docs/capabilities/CAP-documents.md` is active already. Check that the region of `runCheck` in `internal/cli/check.go` still carries `bondstone: REQ-DOC-001`, the call of `views.Check` in `checkRepo` being wiring (T004), and leave its status
- [X] T166 REQ-DOC-002 in `docs/capabilities/CAP-documents.md` is active already. Check that `generated` of `internal/documents/find.go`, which T037 changed, carries `bondstone: REQ-DOC-002`, and leave its status
- [X] T167 REQ-FXT-003 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `build` of `internal/fixtures/repo.go`, which T101 changed, carries `bondstone: REQ-FXT-003`, and leave its status
- [X] T168 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that the regions of `internal/diag/checks.go` that T070 changed carry `bondstone: REQ-OUT-005`, and leave its status

---

## Phase 13: Audit before verification

**Purpose**: Close the gaps that an audit of the build against `docs/design.md` found, with the user's agreement where a requirement changed.

- [X] T169 Correct the examples of `docs/cli/CMD-gen.md` to the output of a repository with `adr` and `capability`, whose view `capability/backlog` they left out, and the example of a wrong configuration to one that reports one error
- [X] T170 Say in `docs/cli/CMD-profile-check.md` that `profile check` reports views whose parts do not fit together, views in `.bondstone/` or a folder `.git`, and views whose files are the same or lie below one another, with an example; add `CMD-profile-check` to `delivers-commands`
- [X] T171 Run `gen` again as JSON in `checkHints` of `cmd/bondstone/script_test.go`, so that *Every diagnostic has a hint* of REQ-OUT-005 covers the scenarios of CAP-views whose command is `gen`
- [X] T172 Read a CR alone as a line ending in views, as in documents: amend REQ-VEW-001 and REQ-VEW-008 and ADR-054, end the first line at a CR in `text.GeneratedView` and `firstLine` of `internal/views/orphans.go`; add *A CR alone* (`req-vew-001-a-cr-alone.txtar`) and a copy with lone CRs to *Line endings, a byte-order mark and the last LF do not count*
- [X] T173 Report a view whose `file` lies in a folder `.git`, in any case, as REQ-CFG-041 now says, with a hint of its own that the view in `.bondstone/` shares (`ProblemViewPlace`); add *A view in git's folder* (`req-cfg-041-a-view-in-gits-folder.txtar`)
- [X] T174 Report views whose files lie below one another, as REQ-CFG-030 now says, in `nestedViewFiles` of `internal/config/refnames.go`; add *A file below another view's file* (`req-cfg-030-a-file-below-another-views-file.txtar`)
- [X] T175 Report `view.blocked` where a file that `gen` does not delete stands where a folder of a view's file would be, as REQ-VEW-010 now says (`FileAbove` in `internal/views/state.go`), and say so in the explanation of `view.blocked`, `docs/cli/CMD-gen.md`, `docs/cli/CMD-check.md`, `docs/format.md` and `contracts/diagnostics.md`; add *Below a file* (`req-vew-010-below-a-file.txtar`)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story. T002 and T003 touch different files; T004 after T001.
- **User Stories (Phases 3–10)**: In priority order. US1 comes first, since every view needs its text, its links and `Gen`. US2 needs US1's walk and links. US3 needs US1's `Judge` and `Gen`. US4 needs US3's `Check`. US5 needs US1's text of `gen`. US6 needs only Foundational (T002), and can run beside US1–US5. US7 needs US1 (`genRepo`) and US3, so that a fixture without views would fail. US8 needs every other story.
- **Polish (Phase 11)**: Depends on every user story. T130, T132, T133 and T137 in parallel; T131 after T103; T134 → T135 → T136; T138 after T130, T131 and T136; T139 last.
- **Documents (Phase 12)**: Depends on Polish. The updates of capabilities and references come before the activations, which run in order; CAP-views after its requirements; `bondstone gen` after the edits.

### User Story Dependencies

- **US1 (P1)**: After Foundational. T005, T006, T025 and T026 pass after US3, T017 after US2, T031 after US4.
- **US2 (P2)**: After US1 (T041).
- **US3 (P3)**: After US1 (T042, T043). From T076 on, `go test ./...` needs the views of earlier test repositories.
- **US4 (P4)**: After US3 (T073).
- **US5 (P5)**: After US1 (T045).
- **US6 (P6)**: After Foundational (T002).
- **US7 (P7)**: After US1 (T044) and US3.
- **US8 (P8)**: After US1–US7.

### Within Each User Story

- Tests are written first and fail before the implementation, but in US8, where the scripts on the example and the tests of this repository need the views that its first tasks write.
- In `internal/views/`: order and links before the table; the table and its walk before the tree and the matrix; `Judge` before `Gen`; `Orphans` and `repo.Ignored` before `Check`'s diagnostics.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Every test task marked [P] within a story: each is a file of its own.
- In US1, `text.GeneratedView` (T036), `markdown.Headings` (T038) and `Less` (T039) beside each other.
- Across stories, once Foundational is done: US6 (`internal/config/viewfit.go`) touches no file that US1–US5 touch.
- Polish: T130, T132, T133 and T137 beside each other.

---

## Parallel Example: User Story 1

```bash
# Write the scripts and unit tests of User Story 1 together:
Task: "Write testdata/scripts/req-vew-002-a-table-of-decisions.txtar"
Task: "Write testdata/scripts/req-vew-006-anchors-of-items.txtar"
Task: "Write testdata/scripts/req-vew-011-write-then-nothing.txtar"
Task: "Write unit tests in internal/text/generated_test.go"
Task: "Write unit tests in internal/markdown/headings_test.go"

# Then the implementation, in different files:
Task: "text.GeneratedView in internal/text/generated.go"
Task: "markdown.Headings in internal/markdown/headings.go"
Task: "views.Less in internal/views/order.go"
```

## Parallel Example: User Story 8

```bash
# Once the views of the example and of this repository are committed (T107):
Task: "Write testdata/scripts/req-vew-013-the-example-broken.txtar"
Task: "Write testdata/scripts/req-vew-014-the-changelog.txtar"
Task: "Write testdata/scripts/acceptance-1-clean.txtar"
Task: "Write testdata/scripts/acceptance-16-no-date.txtar"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: `bondstone gen` writes the decision log of *A table of decisions* byte for byte, and a second run changes nothing.

### Incremental Delivery

1. Setup and Foundational: `gen` runs, `check` calls the checks of views.
2. US1: tables, links, anchors, order, `gen` (MVP).
3. US2: trees and matrices.
4. US3: `view.missing`, `view.stale`, `view.orphan`; the views of earlier test repositories.
5. US4: `view.blocked`.
6. US5: `gen --format json`.
7. US6: views that could never show anything.
8. US7: the views of fixtures.
9. US8: this repository, its example, a release; acceptance 1, 2, 3, 10 and 16.
10. Polish: the profile's comment, verify.sh, the documents, the companion.
11. Documents: everything active, `bondstone gen`, then `/speckit-bondstone-finish`.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to its user story for traceability.
- Never weaken the configuration to make a check pass, by a severity, a waiver or a trailer the user has not agreed to; never run `bondstone update` without the user. A component of `library/` changes, and is pinned again here and in `example/`, only with the user's agreement.
- Never write or edit a view by hand, in this repository, its example, a script or a fixture: `bondstone gen` writes them. A script's archive may hold the expected text of a view, to compare with `cmp`.
- Every test on the example gives `--date 2027-01-01` to `check`, so that none fails once its waiver expires; `gen` takes no date and reports nothing that the waiver covers.
- Tag text stays in fixture files under `testdata/` or `fixtures/`, but the Go tests of this repository that AGENTS.md names.
- No git command that git 2.25 lacks, no `git diff`, no `check-ignore`, no `--exclude-standard`: `.gitignore` is judged by `ls-files -c -i --exclude-per-directory=.gitignore` on a temporary index, and views are written with `os.WriteFile`, so no git setting changes a byte.
- Commit after each task or logical group; the commit that holds the edits of T077 and T111 carries the trailer the user agreed to.
