---

description: "Task list for the feature Code"
---

# Tasks: Code

**Input**: Design documents from `specs/004-code/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/diagnostics.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped.

The scenarios of CAP-code use the pack `capability` as the library has it, so their scripts run `engine $WORK/.home/p`, `library $WORK/.home/p` and `exec bondstone update` before `exec bondstone check`. Their profile is `engine: ^1.0`, `target: main`, `packs: [capability@^1.0]`, `managed: [docs]` and `code: {include: ["src/**"]}`, and they hold `docs/capabilities/CAP-habits.md` with `code: HAB`, unless the scenario says otherwise. `CAP-habits` holds only the requirements that the scenario names, each with the status it gives, so that no other node needs code and the output stays exactly what the scenario says. A scenario that gives two repositories, or two copies of one, writes both in one script, runs `git init` and `check` in each (`cd`), and compares their outputs with `cmp` where it says that they are identical. The harness has what every scenario needs: `crlf`, `cr`, `mixedeol`, `bom`, `utf16le`, `latin1`, `gitlink`, and `symlink` behind `[!symlink] skip`.

The scenarios of REQ-TAG-004 say "bondstone reads its tags", and no command shows a region yet. They are the Go test `TestRegions` in `internal/code`, over fixtures in `internal/code/testdata/regions/`, one per scenario (research R8). Scenarios about this repository and the engine's list of checks are Go tests too: `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` in `cmd/bondstone/repository_test.go`, `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go` and `TestEveryCheckIsExplained` in `internal/diag/checks_test.go`. A Go test file carries no tag text, neither in comments nor in strings: its comment names the scenario only, and code that holds tags sits in fixtures under `testdata/`.

The active requirements this build changes are REQ-DOC-001 and REQ-OUT-005. The wording of the scenarios of REQ-DOC-001 did not change: their five scripts and `TestDocumentsOfThisRepository` must still pass, now with code read. The two scenarios of REQ-OUT-005 did change, and their Go tests are extended in US6.

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says: the reader of lines, the reader of tags and marks, the finding of regions, the finding of code files, and each of the checks. Code that only wires parts together gets no tag:

- the data types of `internal/code` and the five check ids;
- `code.Parse`, which only calls the reader of lines, the reader of tags and the finding of regions in turn;
- the loop of `code.Check` over the code files, which only calls `Files`, `Marks`, `Parse` and the checks;
- `documents.Check` returning its graph, and `Graph.IDs`;
- `runCheck` calling `code.Check` and passing its diagnostics to `gate.Apply`;
- the tests and their fixtures.

A later build that traces a diff to nodes, or that adds `context` or `graph`, then calls the reader, the regions and the checks without touching an earlier requirement. The tags that already exist stay where they are: `REQ-DOC-001` on the stop after a wrong configuration in `internal/cli/check.go`, `CMD-check` on `runCheck`, and `REQ-OUT-005` on the registry in `internal/diag/checks.go`.

**Organization**: One phase per user story of spec.md. A script of an early story that needs regions, empty regions or coverage passes only once the story that brings them is done; each checkpoint says which scripts pass then. By the end of US5 every script passes.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US6)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, and the new `internal/code/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The new package, with no behaviour yet, and the new checks in the registry. None of it gets a new tag.

- [ ] T001 [P] Create the package `internal/code` with the files that plan.md lists and the types of data-model.md, with no behaviour yet:
  - `internal/code/parse.go`: `File` (data-model.md `File.Lines`, `File.Tags`), `Line` (data-model.md `Line.Text`, `Line.Indent`, `Line.Blank`), `Tag` (data-model.md `Tag.Line`, `Tag.Column`, `Tag.IDs`, `Tag.First`, `Tag.Last`) with `Tag.Covers()` (data-model.md `Tag.Covers()`: the region holds a line, that is `Last >= First`), and `ID` (data-model.md `ID.Text`, `ID.Column`); `Parse(b, marks)` returns an empty `File`.
  - `internal/code/tags.go`: `BuiltinMarks` (data-model.md `BuiltinMarks`, in that order), and a stub `Marks(m, path)` that returns them.
  - `internal/code/lines.go` and `internal/code/regions.go`: empty but for the package clause.
  - `internal/code/files.go`: a stub `Files(r, m)` that returns no path.
  - `internal/code/check.go`: a stub `Check(r, m, g)` that returns no diagnostic.

  `go build ./...` passes.
- [ ] T002 [P] In `internal/diag/checks.go`, add the five check ids of data-model.md `internal/diag` (`CodeUnknownNode`, `CodeNotTraceable`, `CodeRetired`, `CodeEmptyRegion`, `CodeUncovered`) and an entry for each in the registry with its id, its default severity (error, error, warn, warn, warn) and its explanation, when it fires, why it exists and how to fix it, as contracts/diagnostics.md says, so that the gate knows them as built-in checks for severities and waivers. The existing `TestEveryCheckIsExplained` asks every entry of the registry for all three texts. The registry keeps its tag `REQ-OUT-005`, and every existing test still passes.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The graph reaches the check of code, and the diagnostics of code reach the gate. This is wiring and is not tagged.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T003 In `internal/documents/check.go`, make `Check(r, m)` return `diags, checked, *Graph` instead of the set of ids, and add `Graph.IDs()`, which gives that set (data-model.md `internal/documents`). Update the callers in `internal/cli/check.go` so that `run.Nodes` is `g.IDs()`. The existing tags stay where they are, and every existing test still passes
- [ ] T004 In `runCheck` in `internal/cli/check.go`, after `documents.Check`, append `code.Check(e.repo, m, g)` to the documents' diagnostics and pass both together to `gate.Apply` (research R1). `code.Check` is reached only when the configuration has no error, since `runCheck` stops before. No new tag: the tags `REQ-DOC-001` and `CMD-check` stay (depends on T001, T003)

**Checkpoint**: `go build ./...` and `go test ./...` pass, and `bondstone check` reports what it reported before.

---

## Phase 3: User Story 1 - Check the nodes that code tags name (Priority: P1) 🎯 MVP

**Goal**: `bondstone check` finds the files that the profile calls code, reads the tags in them, and reports each id that names no node, a node that is not code-traceable, or a retired node.

**Independent Test**: The scenarios of REQ-TAG-001, REQ-TAG-002, REQ-TAG-005 and REQ-DOC-001.

### Tests for User Story 1 ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T005 [P] [US1] Write the scripts of REQ-TAG-001 in `testdata/scripts/`:
  - `req-tag-001-include-and-exclude.txtar`: `code: {include: ["src/**"], exclude: ["src/vendor/**"]}`; `code.unknown-node` at `src/a.go` only.
  - `req-tag-001-no-code-named.txtar`: a profile without `code`; nothing about `src/a.go`, exit 0.
  - `req-tag-001-ignored-and-not-tracked.txtar`: `src/gen.go` listed in `.gitignore` and not added; nothing about it; then `exec git add -f src/gen.go` and `code.unknown-node` at it.
  - `req-tag-001-other-excludes-do-not-count.txtar`: writes `src/gen.go` into `.git/info/exclude` after `git init`, and into a file that `git config core.excludesFile` names; `code.unknown-node` at `src/gen.go`.
  - `req-tag-001-another-repository.txtar`: `code: {include: ["**"]}`, `src/example/.bondstone/profile.yaml` with `src/example/x.go`, and a submodule at `src/vendor/` made with `gitlink`, holding `src/vendor/y.go`; nothing about either.
  - `req-tag-001-a-symbolic-link.txtar`: `[!symlink] skip`, `symlink src/b.go -> a.go`; `code.unknown-node` at `src/a.go` only.
  - `req-tag-001-deleted-and-not-staged.txtar`: `src/old.go` committed, then `rm src/old.go`; nothing about it, exit 0.
- [ ] T006 [P] [US1] Write the scripts of REQ-TAG-002 in `testdata/scripts/`:
  - `req-tag-002-comment-marks.txtar`: the ten lines of the scenario in `src/all.txt`, with real tabs in the tenth, then `code()`; `check --format json` gives ten `code.unknown-node` with the details `X-1` to `X-10` and nothing else. The tags form one group, so it passes only after US3, when the group covers `code()`.
  - `req-tag-002-several-ids.txtar`: `code.unknown-node` at `src/a.go:3:15`, `src/a.go:3:28` and `src/a.go:3:40`.
  - `req-tag-002-lines-that-are-no-tags.txtar`: the six lines of the scenario in `src/a.py`, each followed by a line of code; nothing about `src/a.py`, exit 0.
  - `req-tag-002-a-string-over-several-lines.txtar`: `code.unknown-node` at `src/a.py:2:14`.
  - `req-tag-002-closing-marks.txtar`: one `code.unknown-node` with the detail `REQ-HAB-001*/` and no `code.uncovered`. It checks the absence of `code.uncovered` only once US5 is done.
  - `req-tag-002-marks-of-the-profile.txtar`: `comments: [{files: "**/*.bas", marks: ["'"]}]`; `code.unknown-node` at `src/a.bas` only.
- [ ] T007 [P] [US1] Write the scripts of REQ-TAG-005 in `testdata/scripts/`:
  - `req-tag-005-tags-that-hold.txtar`: an active `REQ-HAB-001` and a planned `REQ-HAB-002`, both tagged in `src/habits.go`; nothing reported, exit 0. It holds for coverage once US5 is done.
  - `req-tag-005-no-node.txtar`: `// bondstone: REQ-HAB-099, REQ-hab-001`; `check --format json` gives two `code.unknown-node` at line 1, columns 15 and 28, with `file` `"src/a.go"`, `node` `null` and the id as `detail`, `code.uncovered` for `REQ-HAB-001`, and exit 1. It passes after US5.
  - `req-tag-005-not-traceable.txtar`: the packs `adr` and `capability` and the bridge `adr-capability`, all from the library, and a decision `ADR-001`; `code.not-traceable` at `src/a.go:1:15`, its message naming the type `adr`, exit 1.
  - `req-tag-005-retired.txtar`: a removed `REQ-HAB-003` tagged in `src/habits.go`; a `code.retired` warning at the tag, exit 0.
  - `req-tag-005-a-document-that-is-not-loaded.txtar`: `CAP-old` with `type: capabilty` and `### REQ-OLD-001: Archive`; `document.unknown-type` at `CAP-old`, and `code.unknown-node` for `REQ-OLD-002` only.

### Implementation for User Story 1

- [ ] T008 [US1] In `internal/code/lines.go`, split a file's bytes into lines at each LF, without the LF, the last line counting when it has no LF and a file that ends in LF having no empty line after it; give each line its indentation, the number of spaces and tabs before its first other byte, each counting one, and whether it is blank (data-model.md `Line.Text`, `Line.Indent`, `Line.Blank`; research R3). No tag yet: T014 completes this reader for REQ-TAG-003 and tags it
- [ ] T009 [US1] In `internal/code/tags.go`, implement REQ-TAG-002 as research R4 says:
  - `Marks(m, path)`: `BuiltinMarks`, then the `marks` of every entry of `m.Profile.Code.Comments` whose `files` glob matches the path through `config.PathGlob.Match`. Tag it `// bondstone: REQ-TAG-002`.
  - The reader of a tag line: the first `bondstone:` counts; the text between the indentation and it, split at spaces and tabs, is one or more runs that are each marks alone; the ids are the runs after it, split at spaces, tabs and commas, once the runs at the end that are marks alone are dropped; at least one id. It records `Tag.Line`, `Tag.Column` (of `bondstone:`) and each `ID.Column` (data-model.md `Tag.Line`, `Tag.Column`, `Tag.IDs`, `ID.Text`, `ID.Column`). Tag it `// bondstone: REQ-TAG-002`.
- [ ] T010 [US1] In `internal/code/parse.go`, make `Parse(b, marks)` give the lines of T008 and the tags of T009, every region left empty for now. No tag: it only wires the readers, and T018 adds regions to it
- [ ] T011 [US1] In `internal/code/files.go`, implement `Files(r, m)` as research R2 says: the sorted paths of the file set that are no gitlink and no symbolic link, lie below no other repository (`r.InOther`), are still in the working tree (`r.Present`), match a glob of `code.include` and none of `code.exclude`; none without `code.include`. Tag it `// bondstone: REQ-TAG-001`
- [ ] T012 [US1] In `internal/code/check.go`, implement REQ-TAG-005 as research R6 and contracts/diagnostics.md say:
  - For each id of each tag, whether or not it covers code: nothing when `g.ByID` has no node and `g.Known` holds the id; `code.unknown-node` when it has none; otherwise, against the first node in path order, `code.not-traceable` when its type has no `code-traceable`, else `code.retired` when its status is under `retired`.
  - Each at the tag's line and the id's column on the code file, with `Node` nil, `Detail` the id, `Fix` nil, and the message and hint of the contract.

  Tag the function that checks the ids `// bondstone: REQ-TAG-005`. `Check` itself loops over `Files`, reads each file with `r.Read`, skips one that cannot be read, and calls `Marks`, `Parse` and the checks; it gets no tag (depends on T009–T011)

**Checkpoint**: Every script of REQ-TAG-001, the scripts of REQ-TAG-002 but *Comment marks*, and *Not traceable*, *Retired* and *A document that is not loaded* of REQ-TAG-005 pass. *Tags that hold* and *Closing marks* pass, though they hold for coverage only after US5. *No node* passes after US5. The five scripts of REQ-DOC-001 still pass.

---

## Phase 4: User Story 2 - Read code in any encoding and with any line ending (Priority: P2)

**Goal**: CRLF, mixed line endings, a byte-order mark and Latin-1 give the same tags and places as LF and UTF-8; UTF-16 gives no tag.

**Independent Test**: The scenarios of REQ-TAG-003.

### Tests for User Story 2 ⚠️

- [ ] T013 [P] [US2] Write the scripts of REQ-TAG-003 in `testdata/scripts/`:
  - `req-tag-003-crlf-and-a-byte-order-mark-read-alike.txtar`: two repositories in one script with the same configuration, documents and code: a tag that covers the whole file, a tag inside a block, a tag that covers no code, a tag that names no node, and a tag for an active requirement. The second gets `crlf` and `bom` on every code file. `check --format json` in each, then `cmp` of the two outputs. It passes after US4.
  - `req-tag-003-mixed-line-endings.txtar`: the same code with `mixedeol` and its copy with LF only; the outputs are identical. It passes after US4.
  - `req-tag-003-a-byte-order-mark-before-the-first-tag.txtar`: `bom` and `crlf` on `src/a.go`; `code.unknown-node` at `src/a.go:1:15` and no `code.empty-region`. It passes after US4.
  - `req-tag-003-no-cr-in-ids.txtar`: an active `REQ-HAB-001`, `crlf` on `src/a.go`; no `code.unknown-node` and no `code.uncovered`. It holds for coverage once US5 is done.
  - `req-tag-003-latin-1.txtar`: `latin1` on `src/a.py`, whose line 1 is `# café`; `code.unknown-node` at `src/a.py:3:14`, and nothing else about it.
  - `req-tag-003-utf-16.txtar`: `utf16le` on `src/a.py`; nothing about it, exit 0.

### Implementation for User Story 2

- [ ] T014 [US2] Complete the reader of lines in `internal/code/lines.go` as research R3 says: drop a UTF-8 byte-order mark at the start, and drop a CR directly before an LF with it; a CR anywhere else stays in the line. No byte is decoded. Columns count bytes from 1 after the byte-order mark. Tag the reader `// bondstone: REQ-TAG-003`
- [ ] T015 [US2] In the reader of tag lines in `internal/code/tags.go`, split ids at CR as well, so that a CR is never part of an id (research R4), and add `REQ-TAG-003` to the tag of that function, `// bondstone: REQ-TAG-002, REQ-TAG-003`

**Checkpoint**: *Latin-1* and *UTF-16* pass. *No CR in ids* passes, and holds for coverage once US5 is done. The other three pass after US4.

---

## Phase 5: User Story 3 - Find the region of each tag (Priority: P3)

**Goal**: Each tag gets its region from lines and indentation alone (ADR-035).

**Independent Test**: The scenarios of REQ-TAG-004, through `TestRegions`.

### Tests for User Story 3 ⚠️

- [ ] T016 [P] [US3] Write one fixture per scenario of REQ-TAG-004 in `internal/code/testdata/regions/`, each a txtar archive with the file `code`, the lines of the scenario exactly, and the file `regions`, one line per tag in line order, `<line of the tag> <first>-<last>` or `<line of the tag> none`:
  - `a-block.txtar`: 2–5 and 8–9.
  - `tags-directly-under-each-other.txtar`: 3–4 for both tags.
  - `a-tag-inside-a-block.txtar`: line 1 2–8, line 4 5–5.
  - `a-neighbour.txtar`: 2–3.
  - `a-line-at-the-margin-inside-a-block.txtar`: 2–3.
  - `the-whole-file.txtar`: line 3 1–9, line 7 8–9.
  - `no-code.txtar`: both none.
  - `a-tab-counts-as-one.txtar`: 2–4, with a real tab on lines 1 and 2.
  - `line-endings-do-not-move-a-region.txtar`: the code of *The whole file* and its regions.
- [ ] T017 [US3] Write `TestRegions` in `internal/code/regions_test.go`, with one subtest per fixture of T016, each preceded by a comment that names its scenario as `// Scenario: <name>` and no tag text. It parses the `code` file with `BuiltinMarks` and compares each tag's line and region with `regions`. For *Line endings do not move a region*, it also parses a copy with CRLF line endings and a byte-order mark, and a copy whose line 5 is `import json`, a CR alone and `import os`, and expects the same regions in each (depends on T016)

### Implementation for User Story 3

- [ ] T018 [US3] In `internal/code/regions.go`, find the region of each tag as research R5 says: groups of tags on consecutive lines take the region of their last tag; a blank line below the group gives the whole file, lines 1 to the last line that is not blank, when every line above the group's first tag is blank or starts with a mark after its indentation, and otherwise an empty region; no line below gives an empty region; otherwise the region starts below the group and ends before the first later tag indented no deeper than the group's last tag, or the first line that follows a blank line and is indented no deeper than the region's first line, or at the end of the file, without the blank lines at its end (data-model.md `Tag.First`, `Tag.Last`). Tag it `// bondstone: REQ-TAG-004`. Make `Parse` in `internal/code/parse.go` call it after reading the tags

**Checkpoint**: `TestRegions` passes. *Comment marks* of REQ-TAG-002 passes.

---

## Phase 6: User Story 4 - Report tags that cover no code (Priority: P4)

**Goal**: A tag with a blank line below it that does not cover the whole file, or on the last line, is reported and counts for no node.

**Independent Test**: The scenarios of REQ-TAG-006.

### Tests for User Story 4 ⚠️

- [ ] T019 [P] [US4] Write the scripts of REQ-TAG-006 in `testdata/scripts/`:
  - `req-tag-006-a-blank-line-below.txtar`: `check --format json` gives a `code.empty-region` warning at line 2, column 3, with the detail `REQ-HAB-001`, and `code.uncovered` for `REQ-HAB-001`; exit 0. It passes after US5.
  - `req-tag-006-at-the-end-of-the-file.txtar`: two repositories, the last line of `src/habits.go` once ending in LF and once without a line ending; each reports `code.empty-region` at that line with the detail `REQ-HAB-001, REQ-HAB-002`. The requirements are planned, or not written at all, so that nothing else is reported.
  - `req-tag-006-the-whole-file.txtar`: an active `REQ-HAB-001`, and a copy with `crlf` and `bom` on `src/habits.go`; neither reports anything. It holds for coverage once US5 is done.
  - `req-tag-006-not-at-the-top.txtar`: `code.empty-region` at line 2 and `code.uncovered` for `REQ-HAB-001`. It passes after US5.

### Implementation for User Story 4

- [ ] T020 [US4] In `internal/code/check.go`, report `code.empty-region` at each tag that does not cover code (`Tag.Covers()`), at its line and the column of `bondstone:`, on the code file, with `Node` nil, `Detail` its ids joined by `, `, `Fix` nil, and the message and hint of contracts/diagnostics.md (research R6). The ids of such a tag are still checked by T012. Tag the function `// bondstone: REQ-TAG-006`

**Checkpoint**: *At the end of the file* and *The whole file* of REQ-TAG-006 pass, and so do the three scripts of REQ-TAG-003 that waited for this story.

---

## Phase 7: User Story 5 - Report nodes that need code and have no tag (Priority: P5)

**Goal**: Every node whose status needs code and that no tag covering code names is reported as `code.uncovered`, at the severity its type gives unless a preset or the profile sets one.

**Independent Test**: The scenarios of REQ-TAG-007.

### Tests for User Story 5 ⚠️

- [ ] T021 [P] [US5] Write the scripts of REQ-TAG-007 in `testdata/scripts/`:
  - `req-tag-007-status-decides.txtar`: `REQ-HAB-001` active, `REQ-HAB-002` planned, `REQ-HAB-003` removed and `REQ-HAB-004` without a status line, none tagged; `code.uncovered` warnings at the headings of `REQ-HAB-001` and `REQ-HAB-004` only, exit 0.
  - `req-tag-007-tagged.txtar`: the same with `REQ-HAB-001` and `REQ-HAB-004` tagged in `src/habits.go`; nothing reported.
  - `req-tag-007-no-code-named.txtar`: a profile without `code`, an active `REQ-HAB-001` tagged in `src/habits.go`; `check --format json` gives `code.uncovered` with `node` `"REQ-HAB-001"`, `detail` `null` and a hint that names `code.include`.
  - `req-tag-007-the-severity-of-the-type.txtar`: two repositories, each with a pack `capability` of its own in `.bondstone/packs/`, copied from the library's, whose requirement type has `code-traceable: {needs-code: [active], severity: error}` in one and `severity: ignore` in the other; the first reports a `code.uncovered` error and exits 1, the second reports nothing.
  - `req-tag-007-the-severity-of-the-profile.txtar`: a pack of its own with two code-traceable types, one with `severity: error` and one without, a node of each that needs code, and `severities: {code.uncovered: info}`; both are listed as `code.uncovered` infos, exit 0.
  - `req-tag-007-without-needs-code.txtar`: a pack of its own with the type `module`, without a lifecycle, with `code-traceable: {}` and the path `docs/modules/{id}.md`, and `MOD-001`; `code.uncovered` at `docs/modules/MOD-001.md` without a line; then `# bondstone: MOD-001` above a line of code in `src/mod.py`, and nothing.
  - `req-tag-007-a-document-is-not-its-items.txtar`: a pack of its own whose capability type has `code-traceable: {needs-code: [active]}`, an active `CAP-habits` whose active `REQ-HAB-001` is tagged; `code.uncovered` for `CAP-habits` only.
- [ ] T022 [P] [US5] In `cmd/bondstone/repository_test.go`, make the example's copy in `TestPinsOfThisRepository` also run `check`, and fail on any error or warning (Done When of spec.md). The comment of `TestDocumentsOfThisRepository` says that it checks this repository's code tags too. Both pass after T029

### Implementation for User Story 5

- [ ] T023 [US5] In `internal/code/check.go`, report coverage as research R7 and contracts/diagnostics.md say:
  - The covered ids are the ids of every tag that covers code, so a tag of T020 counts for no node.
  - A node of `g.Nodes` with an id and a type with `code-traceable` needs code when its status is under `needs-code`, or, when `needs-code` is empty, when its status, empty included, is not under `retired`.
  - Report each node that needs code and is not covered as `code.uncovered`: at `FileOnly(<document path>)` for a document and at its heading for an item, with `Node` its id, `Detail` nil, `Fix` nil, the message for a status or for none, and the hint of the contract, with its last sentence only when the type lists `needs-code`.
  - Its severity is the trait's `severity`, else `warn`. `gate.Apply` replaces it only when a preset or the profile sets `code.uncovered`, and drops it at `ignore`.

  Tag the function `// bondstone: REQ-TAG-007`
- [ ] T024 [US5] Fix the existing scripts that `code.uncovered` now changes. Run `go test ./cmd/bondstone -run TestScripts`, and for each script outside `req-tag-*` that fails because of a `code.uncovered` diagnostic:
  - When the scenario names no status for the requirements or commands that its script holds, and nothing in it is about statuses, give them a status that needs no code in the script, such as `status: planned`, so that the script still shows only its scenario.
  - When the scenario relies on the default status, or names a status that needs code, expect the `code.uncovered` warnings in the script, such as `0 errors, 3 warnings`.
  - When the scenario says that nothing is reported, or gives the whole output, and neither change keeps the script true to it, change the script so that it is, and note the scenario for T035 to T037, which correct its wording.

  `req-doc-001-items-are-counted.txtar` is one of these. No `code` section is added to a script whose scenario has none, and no severity or waiver hides a warning.

**Checkpoint**: Every script passes, `req-tag-*` included. `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` may still fail until T029.

---

## Phase 8: User Story 6 - Explain every check of code (Priority: P6)

**Goal**: The tool explains the five checks of code, and every diagnostic in the scenarios of CAP-code has a hint.

**Independent Test**: The scenarios of REQ-OUT-005.

### Tests for User Story 6 ⚠️

- [ ] T025 [P] [US6] Extend *Every built-in check is explained*, `TestEveryCheckIsExplained` in `internal/diag/checks_test.go`: the list gains `code.unknown-node` and `code.not-traceable` (error), and `code.retired`, `code.empty-region` and `code.uncovered` (warn); the explanation of `code.uncovered` must say that its default severity is the one that the node's type gives under `code-traceable`, and `warn` when the type gives none
- [ ] T026 [P] [US6] Extend *Every diagnostic has a hint*: `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go` also runs `req-tag-*.txtar`

### Implementation for User Story 6

- [ ] T027 [US6] Correct the explanations of the five checks of T002 in `internal/diag/checks.go`, and the hints in `internal/code/check.go`, until T025 and T026 pass: that of `code.uncovered` says its default severity, and every diagnostic of the scripts of CAP-code has the hint of contracts/diagnostics.md. The registry keeps its tag `REQ-OUT-005`

**Checkpoint**: `go test ./...` passes, except `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` where T029 is still open.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, its example, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: read code tags and report coverage.

- [ ] T028 Move what the engine can do from now on from `.bondstone/profile.full.yaml` to `.bondstone/profile.yaml`. The active profile already holds the `code` section, which the engine now reads, and the full profile differs from it only by `adapters` (build `adapter`), so no key moves. Update the comment at the top of `.bondstone/profile.yaml`: `bondstone check` reads this one and checks this repository's configuration, documents and code tags with it; and that of `.bondstone/profile.full.yaml` to match
- [ ] T029 Install the engine and the library into a scratch prefix as `specs/004-code/quickstart.md` says, and run `bondstone update --restore` and `bondstone check` at the root and in a copy of `example/` (`git init` and `git add -A` there). Fix what it reports until both report no error and no warning, and `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` pass:
  - a missing or misplaced tag: tag the code that implements the node, in the code, as AGENTS.md says;
  - a tag that names a wrong id, or covers no code: correct the tag or move it above its code;
  - tag text in a test file that is code: move it into a fixture under `testdata/`;
  - a wrong document: correct it in `docs/` or `example/docs/`.

  Never widen `code.exclude` to hide a real tag, and never add a severity, a waiver or a `not-documents` entry to make the check pass: ask the user instead. A problem in a library component is fixed in `library/`, and then both repositories are pinned again with `bondstone update` as AGENTS.md says, only once the user agrees (depends on T024, T027, T028)
- [ ] T030 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: name `TestRegions` in `internal/code/regions_test.go` among the Go tests that stand for scenarios, with its fixtures in `internal/code/testdata/regions/`; *Tag text* says that `bondstone check` now reports tag text in a file that the profile reads as code, and an active requirement or experimental command without a tag.
  - `docs/format.md`, section 11 *Code tags* and the row *Code* of the built-in checks, where the engine reads tags, marks, regions or line endings differently from what it says.
  - `specs/004-code/quickstart.md`, where the counts, places or messages differ from the output.
- [ ] T031 [P] `pack test` comes with build `rules` and does not exist yet, so `scripts/verify.sh` runs no fixture in this build, and no fixture is changed or listed. Update only the header comment of `scripts/verify.sh`: `bondstone check` now checks the code tags too
- [ ] T032 Let the commands in `companion/spec-kit` use the bondstone commands that exist now: `bondstone check` reads code tags and reports coverage.
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening says that `bondstone check` checks the code tags too.
    - *Check*: `bondstone check` checks the code tags of the files that `code` in the profile names: ids that name no node, nodes that are not code-traceable or retired, tags that cover no code, and nodes whose status needs code and that no tag names. Drop *every code tag names a node that exists and is code-traceable* from what stays by hand. The rules of the profile, presets, packs and bridges, and the comparison with the target branch, stay by hand.
    - *Links, tags and trailers*: a code tag stands directly above the code it covers, with no blank line between, or, to cover the whole file, above everything but comments and followed by a blank line; it is read only in files that `code.include` names.
    - The row *What to read before editing* stays by hand (`bondstone context` comes later).
  - In `companion/spec-kit/extension/commands/speckit.bondstone.bug.md`, step *Fix*: `bondstone check` reports a requirement that is active and not tagged, so tag the fixed code until it reports nothing about it.
  - In `companion/spec-kit/preset/commands/speckit.tasks.md` and `companion/spec-kit/preset/templates/tasks-documents.md`: a requirement is activated once its code is tagged, and `bondstone check` then reports no `code.uncovered` for it.
- [ ] T033 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/` and the tasks command in `.claude/skills/speckit-tasks/` now say that `bondstone check` checks code tags and coverage, so that finish uses them when this build ends (depends on T032)
- [ ] T034 Run the install, the scenarios and the by-hand table of `specs/004-code/quickstart.md`, then `scripts/verify.sh bondstone-v01`. Both pass, and the working tree holds no file that the runs wrote

---

## Phase 10: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it accepts ADR-005 and ADR-035 once the user agrees.

The implementing tasks above tagged the code of every requirement. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement, `draft` to `active` for a capability. After each activation, `bondstone check` with the prefix of T029 reports no `code.uncovered` for the requirement; if it does, its code is not tagged, and the task that implements it is reopened.

- [ ] T035 Update CAP-code in `docs/capabilities/CAP-code.md` so that it says what was built: correct in place every requirement and scenario of REQ-TAG-001 to REQ-TAG-007 whose wording the implementation showed to be wrong or unclear, such as a message, a place, a column or a region, and those that T024 noted
- [ ] T036 Update CAP-documents in `docs/capabilities/CAP-documents.md` so that it says what was built: REQ-DOC-001 reports the checks of code tags and coverage, and its scenarios read as their scripts now run, *Items are counted* included
- [ ] T037 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: REQ-OUT-005 with the list of checks as the registry holds it, and the scripts of CAP-code
- [ ] T038 Update the reference `docs/cli/CMD-check.md` to match the code: the description of code tags and `code.include`, the exit codes, the example of `code.uncovered` and `code.unknown-node` with their messages and hints exactly as the engine writes them, and `node` and `detail` of a code diagnostic in the JSON table. CMD-check is `experimental` already, is tagged on `runCheck`, and stays so
- [ ] T039 Activate REQ-TAG-001 in `docs/capabilities/CAP-code.md`, and CAP-code with it, from `draft` to `active`
- [ ] T040 Activate REQ-TAG-002 in `docs/capabilities/CAP-code.md`
- [ ] T041 Activate REQ-TAG-003 in `docs/capabilities/CAP-code.md`
- [ ] T042 Activate REQ-TAG-004 in `docs/capabilities/CAP-code.md`
- [ ] T043 Activate REQ-TAG-005 in `docs/capabilities/CAP-code.md`
- [ ] T044 Activate REQ-TAG-006 in `docs/capabilities/CAP-code.md`
- [ ] T045 Activate REQ-TAG-007 in `docs/capabilities/CAP-code.md`
- [ ] T046 REQ-DOC-001 in `docs/capabilities/CAP-documents.md` is active already. Check that `check` in `internal/cli/check.go` carries `bondstone: REQ-DOC-001`, and leave its status
- [ ] T047 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that the registry in `internal/diag/checks.go` carries `bondstone: REQ-OUT-005`, and leave its status

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T001 and T002 in parallel.
- **Foundational (Phase 2)**: Depends on Setup. T003 before T004. Blocks all user stories.
- **User Stories (Phases 3–8)**: In priority order, P1 to P6. Each builds on what the stories before it read:
  - US2 completes the reader of lines that US1 writes.
  - US3 finds regions for the tags that US1 reads, on the lines of US1 and US2.
  - US4 reports the empty regions of US3.
  - US5 counts the tags that cover code, so it needs US3 and US4.
  - US6 covers every check and diagnostic of US1–US5.
- **Polish (Phase 9)**: Depends on all user stories. T028 first, then T029. T030 and T031 alongside T029. T032 before T033. T034 last.
- **Documents (Phase 10)**: Depends on Polish. T035–T038 first. Then T039–T047 in any order, except that T039 also activates the capability.

### Scenario scripts across stories

Each story first writes the scripts of the requirements it delivers, and they fail. A script that needs regions, empty regions or coverage passes only once the story that brings them is done; each checkpoint names what passes then. By the end of US5 every script passes.

### Within Each User Story

- Scripts and fixtures come first, and they fail before the implementation.
- The reader (`lines.go`, `tags.go`, `regions.go`, `parse.go`) comes before `files.go` and `check.go`, which use it.
- Each implementing task tags the function that does what its requirement says, and nothing that only wires.

### Parallel Opportunities

- T001 and T002.
- Within US1, the three script tasks T005, T006 and T007.
- T016 with the scripts of other stories; T019 and T021 as soon as their stories start.
- T022 alongside T021; T025 and T026 together.
- In Polish, T030 and T031 alongside T029.

---

## Parallel Example: User Story 1

```bash
# The scripts of the three requirements of User Story 1, together:
Task: "Write the scripts of REQ-TAG-001 in testdata/scripts/"
Task: "Write the scripts of REQ-TAG-002 in testdata/scripts/"
Task: "Write the scripts of REQ-TAG-005 in testdata/scripts/"

# Then, one after another, since each uses the one before:
Task: "Split lines in internal/code/lines.go"
Task: "Read marks and tags in internal/code/tags.go"
Task: "Parse in internal/code/parse.go"
Task: "Find the code files in internal/code/files.go"
Task: "Check the ids in internal/code/check.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **STOP and VALIDATE**: a tag that names no node, an untraceable node or a retired one is reported at its place. A typo in a tag is caught.

### Incremental Delivery

1. Setup and Foundational: `check` runs the code check, which reports nothing yet.
2. US1: tags and their ids are checked (MVP).
3. US2: every line ending and encoding that writes ASCII as ASCII reads alike.
4. US3: every tag has its region.
5. US4: tags that cover no code are reported.
6. US5: nodes that need code and have no tag are reported, and the existing scripts are brought in line.
7. US6: every check is explained and every diagnostic has a hint.
8. Polish, then Documents; then the finish command.

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks.
- Commit after each task or logical group.
- Never weaken the configuration, move a pin or accept a decision without the user.
- Tag text stays out of Go files: code that holds tags is a fixture under `testdata/`.
