---

description: "Task list for the feature Diff rules"
---

# Tasks: Diff rules

**Input**: Design documents from `specs/008-diff-rules/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/commands.md, contracts/diagnostics.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`CRLF, a byte-order mark and Latin-1` gives `crlf-a-byte-order-mark-and-latin-1`); a script that exists keeps its name. A scenario that runs "on each" of several repositories or changes is one script that builds each in a folder of its own.

A scenario with a base builds its history in the script, with commands that git 2.25 has: `exec git init -q`, `exec git symbolic-ref HEAD refs/heads/main` before the first commit, `exec git add -A`, `exec git commit -q -m …`, then `exec git checkout -q -b work` and the change. The files of the change lie in the archive outside the repository, such as in `change/` beside `repo/`, and are put in place with `cp`, `mv` and `rm`, so that none is ever part of the base. A change that is not committed stays in the working tree; one that is committed is committed on `work`. CRLF, a byte-order mark and Latin-1 come from the harness commands `crlf`, `bom` and `latin1`; two runs that must agree write their outputs to files and compare them with `cmp`.

Most scenarios of CAP-rules name a repository of an earlier scenario. Each script writes it whole:

- **The repository of *A spec forgotten*** (REQ-RUL-024): `engine $WORK/.home/p`, `library $WORK/.home/p`, a profile with `extends: [starter@^1.0]`, `target: main`, `managed: [docs]` and `code: {include: ["src/**"]}`, and `exec bondstone update` before the base commit, so that the pins belong to the base and the change alike; on `main`, the complete accepted decision `ADR-001` with its Alternatives, the active capability `CAP-habits` with the active requirements `REQ-HAB-001` and `REQ-HAB-002`, each with a SHALL and a scenario, and `src/habits.py`, whose function `create_habit` is tagged `# bondstone: REQ-HAB-001`, `log_completion` `# bondstone: REQ-HAB-002`, and, after a blank line, the untagged `_normalise`, below a docstring at the top of the file. The scenarios of REQ-RUL-029 add `CAP-reminders` with the active `REQ-REM-001`, tagged above `send_due_reminders` in `src/reminders.py`.
- **The repository of *A waiver on the change as a whole*** (REQ-RUL-024): the same with `extends: [starter-cli@^1.0]`, so that `starter-cli/change-recorded`, `starter-cli/references-updated` and the bridges `bug-capability` and `change-capability` run too, and documents that satisfy every rule of `starter-cli` the scenario does not name.

Each document holds only what its scenario needs and satisfies every rule of the components in use that the scenario does not name, so that the output is exactly what the scenario says. Where a scenario says what is reported *about a rule*, the script matches that rule's lines and asserts that no other line of the rule is written; where it says *it reports nothing*, `stdout` is the summary alone.

**Acceptance**: The scenarios 5, 7, 12 and 18 of section 17 of `docs/design.md`, each on the repository that section 17 gives it, as the build's scope in `scripts/build-v1.sh` names them:

- **5** runs on the example, as section 17 says of scenarios 1 to 6: `testdata/scripts/acceptance-5-spec-forgotten.txtar` and `acceptance-5-spec-updated.txtar` copy `example/` with `source example repo`, commit it on `main`, and compare `check --base=main --date 2027-01-01 --format json` with a `want.json`. Every test on the example gives `--date`, as scenario 1 does, so that none fails once the waiver of `CAP-habits` (until 2027-12-31) expires: a date before that, `2027-01-01`. Where a scenario needs more than the example has, the example in `example/` is completed, never the copy in the script, and it stays as section 17 describes it.
- **7** is a Go test, `TestChangeOfThisRepository` in `cmd/bondstone/repository_test.go`, which also holds *This repository* of REQ-RUL-028: it checks a copy of this repository at HEAD, a git worktree, and makes its change there without a change record, so that work in progress of the working tree cannot fail it.
- **12** runs on a repository of its own: `acceptance-12-two-changes.txtar` and `acceptance-12-one-change.txtar`, on the repository of REQ-RUL-034.
- **18** runs on repositories of its own, one per part, beside the parts without diff rules that exist: `acceptance-18-diff-triggers.txtar`, `acceptance-18-diff-requirements.txtar` and `acceptance-18-diff-selectors.txtar`, whose second lines are `# Diff rules: triggers`, `# Diff rules: requirements` and `# Diff rules: selectors`. Each has its own packs under `.bondstone/` and profile rules, so that every trigger (`code`, `paths`, `nodes`, `changes`, a list), every requirement (`changed` with `min` and `max`, `exists`, `traced` with and without `min`, `linked` through a link and an inverse, `any`, a list) and the selector `base` has a test, also those the library does not use.

Acceptance scripts start with `# Acceptance: <n>. <name>` as section 17 names the scenario (`5. An agent forgets the spec`, `12. No dead end`, `18. Every kind of rule`), then `# <what the part leaves out or says>: <part>`.

**The active requirements this build changes** are REQ-RUL-018, 020, 021, REQ-CFG-036, 039, 040, REQ-DOC-001, REQ-FXT-005, 007, 008, REQ-OUT-001 and 002. The design commit b9f79e2 added *The hint of a diff rule* to REQ-RUL-018, *A diff rule* to REQ-RUL-020, *Diff rules that concern a type* to REQ-RUL-021, *Diff rules* to REQ-CFG-039, *Diff requirements that nothing satisfies* to REQ-CFG-040, *A trailer that no rule opts in to* to REQ-FXT-005, in place of *A diff rule that is ignored*, *A violation on the change as a whole* to REQ-OUT-001 and *The files of a violation as data* to REQ-OUT-002, each of which gets a new test here; and it changed *A preset with diff rules* of REQ-FXT-005, *Pass, fail and skip as data* of REQ-FXT-007 and *The library* of REQ-FXT-008, whose tests change here. REQ-CFG-036 and REQ-DOC-001 changed only their text: what they now say is held by the scenarios of REQ-RUL-024, and *This repository* of REQ-DOC-001 by `TestDocumentsOfThisRepository`. Every other scenario of these requirements is unchanged: its script or Go test must still pass, the 29 scripts that compare the JSON of diagnostics with `"files": null` added (T004).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and only there: the comparison of files, the moves, the matching of nodes, each trigger, each requirement, the line diff, the touched tags, the mapping of tags to traced documents, `base` in a selector, the message of the set-off files, the placeholders and fit of diff requirements, the lines of `explain` for a diff rule, the exempt keys and the trailer of a fixture are each a function of their own with their own tag, so that a later build that wires in more (trailers that exempt, known violations, `context`) adds functions and calls without touching an earlier requirement. Code that only wires parts together gets no tag:

- the data types and fields of data-model.md: `history.FileChange`, `NodeChange`, `Change`, `Diagnostic.Files`, `Requirement.Select`, `violation.files`, the evaluator's `change` and `baseTagged`, and `CheckFunc`'s new result;
- `history.Changes` itself, which only calls the comparison of files and the matching of nodes; the calls of `history.Changes` and `rules.Diff` from `checkRepo`; passing the exempt keys from `internal/cli/packtest.go`; `Change.Base` and `Change.KindOf`, which only look up a map;
- the writers of `diag` that only render a field that a tagged function filled;
- the tests and their fixtures.

The one exception the user chose (research R13): REQ-RUL-034 has no code of its own, and is tagged with REQ-RUL-024 on `rules.Diff`, which runs every diff rule beside the node rules; AGENTS.md names it. The tags that already exist stay where they are, also when the tagged function now does more: `REQ-RUL-018` in `internal/rules/hints.go`, `REQ-RUL-020` and `REQ-RUL-021` in `internal/cli/explain.go`, `REQ-RUL-021` in `internal/rules/concerns.go`, `REQ-CFG-039` in `internal/config/rules.go`, `REQ-CFG-040` in `internal/config/requirements.go`, `REQ-DOC-001` in `internal/cli/check.go` and `internal/diag/`, `REQ-FXT-005` in `internal/fixtures/find.go`, `REQ-FXT-007` in `internal/diag/json.go`, `REQ-FXT-008` on `TestFixturesOfTheLibrary`, `REQ-OUT-001` in `internal/diag/report.go` and `REQ-OUT-002` in `internal/diag/json.go`.

**This repository's own change** (research R13): the profile raises `starter-cli/change-recorded` and `starter-cli/references-updated` to errors, and this build's change is checked against `bondstone-v01`, so its own diff rules judge it. No task edits a line inside a region tagged for a capability that spec.md does not list under `modifies` (CAP-history, CAP-code, CAP-components, CAP-adapters) or for a command it does not list under `delivers-commands` (CMD-rules, CMD-packs, CMD-update, CMD-profile-check): new code goes into new files (`internal/repo/content.go`, `internal/history/change.go`, `internal/code/diff.go`, `internal/code/trace.go`, `internal/rules/diff.go`), and the functions of those regions are called, not changed. In particular: nothing in `internal/history/history.go`, `immutable.go`, `lifecycle.go`, `internal/code/regions.go`, `tags.go`, `lines.go`, `files.go`, `check.go`, `internal/repo/repo.go`, `commit.go`, `base.go`; in `internal/diag/report.go` and `json.go`, nothing in the regions tagged `REQ-HIS-001`, `CMD-packs` or `REQ-CMP-008`; and `TestCheckWithinSeconds`, tagged REQ-HIS-013, is not edited. Should a task need such an edit after all, it also updates that document in this change and adds it to `modifies` or `delivers-commands` of spec.md, never a severity, a waiver or a trailer.

**Organization**: One phase per user story of spec.md, then Polish and Documents. Rules are observed only through the scenarios: a script of US1 that expects a `traced` violation passes once US2 is done, and each checkpoint says what passes then.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US7)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, `library/`, whose manifests and templates this build does not change, and `example/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The data types of data-model.md, unused yet. Nothing gets a tag, and no behaviour changes: `go test ./...` passes as before.

- [X] T001 Add the data types of data-model.md, unused yet: `Files []string` on `diag.Diagnostic` in `internal/diag/diag.go`; the new file `internal/history/change.go` with `FileChange`, `NodeChange`, `Change`, `Changes(m, head, base, headGraph, baseGraph) *Change` returning an empty change, and `(*Change).Base` and `KindOf` returning nil and `""`; the new file `internal/rules/diff.go` with `Diff(r, m, g, tagged, c) []diag.Diagnostic` returning nil; `Select *Selector` on `config.Requirement` in `internal/config/requirements.go`; `files []string` on `violation` in `internal/rules/`, copied to `Diagnostic.Files` where a violation becomes a diagnostic; `change *history.Change` and `baseTagged func() map[string]bool` on the evaluator. `go build ./...` and `go test ./...` pass

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The configuration keeps what diff requirements ask, the JSON output has `files`, and `check --base` calls the diff rules, so that every story only fills in a function.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T002 In `internal/config/requirements.go`, keep what diff requirements ask (research R10, data-model.md `Requirement`): `Select` from the value of `changed`, `traced` and `exists`, and from `select` of `linked`; `Link` of `linked` through `useLink`, as a node rule's `link` sets it, so that an inverse resolves; `Min`, `Max`, `HasMin` and `HasMax` of `changed`, `exists` and `traced` through `minMax`. No new error yet; the existing tags stay. `go test ./internal/config/...` and every `req-cfg-*` script pass, and `bondstone profile check` on this repository reports nothing
- [X] T003 In `internal/diag/json.go`, write `"files"` after `"detail"` in every diagnostic, the list as it is or `null` when nil, and `"file"` as `null` when `Place.File` is empty (REQ-OUT-002, contracts/commands.md *JSON*), in the function already tagged `REQ-OUT-002`; edit no line of the region tagged `REQ-HIS-001`
- [X] T004 [P] Add `"files": null` after `"detail"` to every diagnostic of the JSON that the scripts compare: the 29 scripts of `testdata/scripts/` whose archive holds `"detail"` (`grep -l '"detail"' testdata/scripts/*.txtar`), `want.json` of the acceptance scripts included. `go test ./cmd/bondstone` passes as before (depends on T003)
- [X] T005 In `checkRepo` of `internal/cli/check.go`, after `history.Check`, compute `history.Changes(m, r, before.repo, g, before.graph)` and append `rules.Diff(r, m, g, tagged, change)` to what goes through `gate.Apply` (research R1); without a base nothing of this runs. Wiring, no tag; edit no line of `readBase`, tagged `REQ-HIS-004`. `go test ./...` passes as before (depends on T001)

**Checkpoint**: Foundation ready. A diff rule's violations can be reported, gated and written with `files`.

---

## Phase 3: User Story 1 - Run a diff rule on a change (Priority: P1) 🎯 MVP

**Goal**: `check --base` tells what the change added, modified, deleted and moved, whatever the line endings, sets a rule off by code, paths or nodes, and reports a `changed` violation on the change as a whole, at no file, with the files that set it off, dropped only by a waiver for all.

**Independent Test**: The scripts of REQ-RUL-025, 026, 028, REQ-OUT-001 and 002, *Nothing sets the rule off* and *A waiver on the change as a whole* of REQ-RUL-024, and `TestChangeOfThisRepository` pass; the other scripts of REQ-RUL-024 expect `starter/living-specs-updated` and pass once US2 is done.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [X] T006 [P] [US1] Write `testdata/scripts/req-rul-024-a-spec-forgotten.txtar` for *A spec forgotten* of REQ-RUL-024: on the repository of *A spec forgotten*, `work` adds a parameter to `create_habit` and leaves `CAP-habits`; `check --base=main --format json` holds one error `starter/living-specs-updated` with `file` the document of `CAP-habits`, `line` `null`, `node` `"CAP-habits"`, `detail` `null`, `files` `["src/habits.py"]` and the rule's hint with `CAP-habits` for `{node}`; exit status 1
- [X] T007 [P] [US1] Write `testdata/scripts/req-rul-024-the-spec-updated.txtar` for *The spec updated* of REQ-RUL-024: `work` also adds a scenario for the new parameter to `REQ-HAB-001`; `check --base=main` reports nothing, exit status 0
- [X] T008 [P] [US1] Write `testdata/scripts/req-rul-024-not-committed-yet.txtar` for *Not committed yet* of REQ-RUL-024: the change to `create_habit` stays uncommitted in the working tree of `work`; `check --base=main` reports `starter/living-specs-updated` on `CAP-habits`, the same line as after it is committed
- [X] T009 [P] [US1] Write `testdata/scripts/req-rul-024-nothing-sets-the-rule-off.txtar` for *Nothing sets the rule off* of REQ-RUL-024: `work` adds the complete proposed decision `ADR-002` and no code; `check --base=main` reports nothing, exit status 0
- [X] T010 [P] [US1] Write `testdata/scripts/req-rul-024-severity-and-a-waiver-on-the-node.txtar` for *Severity and a waiver on the node* of REQ-RUL-024: two repositories, one with `severities: {starter/living-specs-updated: warn}`, one with a waiver of that rule on the node `CAP-habits` until 2027-06-30; `check --base=main --date 2027-01-01` gives a warning and exit status 0 in the first, and in the second nothing, no `waiver.unused` either, exit status 0
- [X] T011 [P] [US1] Write `testdata/scripts/req-rul-024-a-waiver-on-the-change-as-a-whole.txtar` for *A waiver on the change as a whole* of REQ-RUL-024: on the repository of that name, a change that edits `create_habit` and `CAP-habits` and creates no change record, with a waiver of `starter-cli/change-recorded` on the file `src/habits.py` until 2027-06-30, and a copy with `all: true` instead; with `--date 2027-01-01`, the first reports the rule as a warning at the place `change`, the second nothing about it
- [X] T012 [P] [US1] Write `testdata/scripts/req-rul-024-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-RUL-024: the change of *A spec forgotten* in three repositories, LF throughout; a base whose every file has CRLF and a byte-order mark (`crlf`, `bom` before the base commit) and a working tree with LF; and the other way round; the three outputs of `check --base=main --format json` are identical (`cmp`)
- [X] T013 [P] [US1] Write `testdata/scripts/req-rul-025-added-modified-and-deleted.txtar` for *Added, modified and deleted* of REQ-RUL-025, with the three profile rules `added`, `modified` and `deleted` of the requirement's preamble: the base also holds `src/old.py`; the change adds `src/streaks.py`, edits `src/habits.py` and `CAP-habits`, deletes `src/old.py`; `files` of `profile/added` is `["src/streaks.py"]`, of `profile/modified` the document of `CAP-habits` and `src/habits.py`, sorted, of `profile/deleted` `["src/old.py"]`
- [X] T014 [P] [US1] Write `testdata/scripts/req-rul-025-only-line-endings-and-a-byte-order-mark.txtar` for *Only line endings and a byte-order mark* of REQ-RUL-025: the change writes `src/habits.py` through `crlf` and `bom`, and the document of `CAP-habits` through `crlf` and `noeol`; `check --base=main` reports nothing, exit status 0
- [X] T015 [P] [US1] Write `testdata/scripts/req-rul-025-a-file-moved.txtar` for *A file moved* of REQ-RUL-025: `src/old.py` moved to `src/legacy/old.py` unchanged reports nothing; moved and one line edited reports `profile/added` with `["src/legacy/old.py"]` and `profile/deleted` with `["src/old.py"]`
- [X] T016 [P] [US1] Write `testdata/scripts/req-rul-025-a-document-moved.txtar` for *A document moved* of REQ-RUL-025: the proposed `ADR-002` in `docs/adr/ADR-002-snooze.md` and the rule `adr-edited`; moved unchanged reports nothing; moved with a line of Context edited reports `profile/adr-edited` with `["docs/adr/ADR-002-snooze-reminders.md"]`, `profile/added` with that file and `profile/deleted` with the old path
- [X] T017 [P] [US1] Write `testdata/scripts/req-rul-025-an-item-changes-with-its-document.txtar` for *An item changes with its document* of REQ-RUL-025: the rule `requirement-edited` and a change to the section Purpose of `CAP-habits` only; it reports `profile/requirement-edited` once, at `change`, with the document of `CAP-habits` under `files`
- [X] T018 [P] [US1] Write `testdata/scripts/req-rul-025-what-is-no-file-of-the-change.txtar` for *What is no file of the change* of REQ-RUL-025: a base whose `.gitignore` lists `build/`, a change that adds `build/out.py` and a repository of its own in `example/` (`example/.bondstone/profile.yaml`, `example/src/a.py`); nothing about `profile/added`
- [X] T019 [P] [US1] Write `testdata/scripts/req-rul-026-code-and-other-files.txtar` for *Code and other files* of REQ-RUL-026: on the repository of *A waiver on the change as a whole* without the waiver, a change to `README.md` only reports nothing; a change to `create_habit` and `CAP-habits` without a change record reports `starter-cli/change-recorded` as a warning at `change` with `files` `["src/habits.py"]`, exit status 0
- [X] T020 [P] [US1] Write `testdata/scripts/req-rul-026-only-some-kinds-of-change.txtar` for *Only some kinds of change* of REQ-RUL-026: the rule `new-code` with `changes: [added]`; an edit of `src/habits.py` and `CAP-habits` reports nothing about it, an added `src/streaks.py` reports it at `change`
- [X] T021 [P] [US1] Write `testdata/scripts/req-rul-026-paths.txtar` for *Paths* of REQ-RUL-026: the rule `migration-decided`; adding `migrations/002-colour.sql` reports it with `files` `["migrations/002-colour.sql"]`; adding the proposed `ADR-002` as well reports nothing
- [X] T022 [P] [US1] Write `testdata/scripts/req-rul-026-a-deleted-node.txtar` for *A deleted node* of REQ-RUL-026: the proposed `ADR-002` at the base, the rule `decision-dropped`, and a change that deletes `ADR-002`; it reports `profile/decision-dropped` with the base path of `ADR-002` under `files`, and `history.deleted` on `ADR-002`
- [X] T023 [P] [US1] Write `testdata/scripts/req-rul-026-a-list-of-triggers.txtar` for *A list of triggers* of REQ-RUL-026: the rule `recorded` with two triggers; a change to `CAP-habits` only and a change to `src/habits.py` only each report `profile/recorded` once
- [X] T024 [P] [US1] Write `testdata/scripts/req-rul-028-no-change-record.txtar` for *No change record* of REQ-RUL-028: one `starter-cli/change-recorded` warning with `file`, `line` and `node` `null`, `files` `["src/habits.py"]` and a message that names `src/habits.py`, as contracts/diagnostics.md writes it; exit status 0
- [X] T025 [P] [US1] Write `testdata/scripts/req-rul-028-a-change-record-created-edited-or-deleted.txtar` for *A change record created, edited or deleted* of REQ-RUL-028: the open `BUG-001` at the base and three changes to `create_habit` and `CAP-habits`, adding the open `BUG-002`, editing the body of `BUG-001`, deleting `BUG-001`; the first two report nothing about the rule, the third reports it and `history.deleted` on `BUG-001`
- [X] T026 [P] [US1] Write `testdata/scripts/req-rul-028-at-most.txtar` for *At most* of REQ-RUL-028: the rule `one-bug` with `min: 0` and `max: 1` and a change that adds two open bugs; `profile/one-bug` once, at `change`, with the message for too many
- [X] T027 [P] [US1] Write `testdata/scripts/req-out-001-a-violation-on-the-change-as-a-whole.txtar` for *A violation on the change as a whole* of REQ-OUT-001: `starter-cli`, five untagged files `src/a.py` to `src/e.py` edited, the proposed `ADR-001` added without Consequences, no change record; the first line of `check --base=main` starts `change: warn starter-cli/change-recorded: src/a.py, src/b.py, src/c.py and 2 more files set the rule off`, ends with the rule's hint, and the `section.missing` line follows it
- [X] T028 [P] [US1] Write `testdata/scripts/req-out-002-the-files-of-a-violation-as-data.txtar` for *The files of a violation as data* of REQ-OUT-002: the repository of T027; the first diagnostic of `check --base=main --format json` has `rule` `"starter-cli/change-recorded"`, `file`, `line`, `column`, `node` and `detail` `null`, and `files` with the five files; the one of `section.missing` has `files` `null`
- [X] T029 [P] [US1] Write `TestChangeOfThisRepository` in `cmd/bondstone/repository_test.go` for *This repository* of REQ-RUL-028 and acceptance 7 of section 17 of `docs/design.md`, its comment naming both, with no tag (REQ-RUL-028 has code of its own): `git worktree add --detach <t.TempDir()>/wt HEAD` at the root of this repository, removed in `t.Cleanup` with `git worktree remove --force`, git run with `GIT_CONFIG_GLOBAL=/dev/null` and `GIT_CONFIG_NOSYSTEM=1` as `TestPinsOfThisRepository` runs it; the library installed beside the engine from the worktree's own `library/`, so that its pins hold whatever the working tree holds (give `installLibrary` the source folder, the callers that exist passing `../../library`); `check --base=HEAD` in the worktree reports no error and no warning, exit status 0; then a line of a Go file in `internal/` of the worktree is edited, such as a comment of `internal/cli/check.go` outside every tagged region, and no change record created; the run reports `starter-cli/change-recorded` as an error with `file` `null` and that file under `files`, exit status 1. Place it where no tagged region of the file holds it
- [X] T030 [P] [US1] Write unit tests in `internal/history/change_test.go`: `normalise` drops a UTF-8 byte-order mark at the start only, a CR directly before each LF, and adds an LF to a last line without one, and leaves a lone CR; `blobID` gives what `git hash-object` gives for the same bytes, with SHA-1 and with SHA-256 ids; moves pair each deleted path in order with the first added path in order of equal normalised content, and a moved and changed file stays deleted and added
- [X] T031 [P] [US1] Write a unit test in `internal/repo/content_test.go`: in the working tree, `Content` of a symbolic link gives its target with `/` between folders, and of a plain file its bytes; at a commit, the blob; skipped where the platform cannot make a link

### Implementation for User Story 1

- [X] T032 [US1] Add `(r *Repo) Content(path string) ([]byte, error)` in the new file `internal/repo/content.go`, tagged `// bondstone: REQ-RUL-025`: in the working tree, a symbolic link's target as `os.Readlink` gives it with `/` between folders, or the file's bytes where the checkout wrote no link (`core.symlinks=false`); any other file's bytes; at a commit, the blob as `Read` gives it (research R2, data-model.md `internal/repo`). `Read` is unchanged
- [X] T033 [US1] In `internal/history/change.go`, add the comparison of files, a function of its own tagged `// bondstone: REQ-RUL-025` (research R2): the paths of both file sets that are no gitlink, lie in no other repository and, in the working tree, are present; added, deleted, and for a path in both, unchanged when the working tree's bytes hashed as a git blob (`blobID`, SHA-1 or SHA-256 by the length of the base entry's `Object`) equal that object, else both read through `Content` and compared after `normalise`; then moves paired by normalised content, in the order of paths, and left out. `Files` sorted by path (depends on T032)
- [X] T034 [US1] In `internal/history/change.go`, add the matching of nodes, a function of its own tagged `// bondstone: REQ-RUL-025` (research R3, the table of data-model.md): call the package's `match` and `companions` unchanged; added, modified by `Document.Source.Text` or a companion, deleted; an item with its document; an unmatched head node whose path is a base file that was not loaded is modified when the file's normalised bytes differ, with no base version; a matched node whose base status is not known keeps its kind with no base version. Fill the maps behind `Base` and `KindOf`, and let `Changes` call both functions (no tag). Edit no line of `history.go`, `immutable.go` or `lifecycle.go` (depends on T033)
- [X] T035 [US1] In `internal/rules/diff.go`, write `Diff`, tagged `// bondstone: REQ-RUL-024` (research R1, R7): for each diff rule in use, of the components and the profile, skip one whose effective severity is `ignore` (`m.Severity`), find what sets it off, evaluate each requirement of `require`, a list reporting the violations of each, and give each violation its place, on a node as `code.uncovered` places it (the document without a line, or an item's heading) or on the change at the zero place, no node, no detail, with its `files` sorted; every violation becomes a diagnostic under the rule's full name, with its hint and fix, as node rules do (depends on T034)
- [X] T036 [US1] In `internal/rules/diff.go`, write `setOff`, a function of its own tagged `// bondstone: REQ-RUL-026` (research R6): for each trigger of `on`, with its `changes` or all three kinds, `{code: true}` the file changes whose path is a code file (`code.Files` of the working tree, or of the base for a deleted file, with the current profile), `{paths: […]}` those a glob matches as `PathGlob.Match` does, `{nodes: <selector>}` the node changes that match, a deleted node judged as the base has it, its file the base path; the union of files, sorted and without duplicates (depends on T035)
- [X] T037 [US1] In `internal/rules/diff.go`, write `changedReq`, tagged `// bondstone: REQ-RUL-028`: count the distinct added or modified head nodes that match `Select`, a deleted one not counting; below `min` (1 unless given) or above `max`, one violation on the change with the set-off files and the message of contracts/diagnostics.md (none, too few, too many) (depends on T035)
- [X] T038 [US1] In `internal/rules/diff.go`, write the text of the set-off files, a function of its own tagged `// bondstone: REQ-OUT-001`: the first three paths in order and how many more, `1 more file` or `<n> more files`, as the table of contracts/diagnostics.md gives it, with ` set the rule off` for a violation on the change and without for the `<files>` of a `traced` message (depends on T035)
- [X] T039 [US1] In `internal/diag/report.go`, in the function already tagged `REQ-OUT-001`, write the place `change` where `Place.File` is empty, and check that `Sort` puts those diagnostics before every one with a file, sorted among themselves by rule, then message; edit no line of the regions tagged `REQ-HIS-001`, `CMD-packs` or `REQ-CMP-008`
- [X] T040 [US1] In `internal/rules/hints.go`, in the function already tagged `REQ-RUL-018`, give a violation on the change the default hint with the subject `the change` (contracts/diagnostics.md *Hints*); a rule's own hint is filled in as for a node, and a fix is offered only on a node
- [X] T041 [US1] REQ-CFG-036 needs no code (research R9): run T011 and T010 and confirm that `gate.covers` drops a violation on the change only for `all: true`, and that `waiver.unused` stays silent for a diff rule's waiver. If not, fix it in the function of `internal/gate/gate.go` already tagged for the waiver
- [X] T042 [US1] Run `go test ./internal/repo/... ./internal/history/... ./internal/rules/... ./internal/diag/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-rul-02[4-8]|req-out-00[12])-|TestChangeOfThisRepository'`: all pass but the scripts of REQ-RUL-024 that expect `starter/living-specs-updated`, which wait for US2; then `go test ./...` passes but those (depends on T032–T041)

**Checkpoint**: A change is told apart from its base without git's diff, and `starter-cli/change-recorded` asks for a change record. This repository's own change without a record fails.

---

## Phase 4: User Story 2 - Trace changed code to its living specs (Priority: P2)

**Goal**: Each changed line of code touches the tag regions around it in both versions, which trace the documents their tags name, and `traced` asks each of them to change.

**Independent Test**: The scripts of REQ-RUL-024, 029 and 030 and of acceptance 5 pass, and so do the unit tests of the line diff and of tracing.

### Tests for User Story 2

- [X] T043 [P] [US2] Write `testdata/scripts/req-rul-029-a-line-outside-every-region.txtar` for *A line outside every region* of REQ-RUL-029, on the repository of *A spec forgotten* with `CAP-reminders`, as the requirement's preamble gives it: an edit of the docstring at the top of `src/habits.py` and of a line of `_normalise` reports nothing
- [X] T044 [P] [US2] Write `testdata/scripts/req-rul-029-a-line-removed.txtar` for *A line removed* of REQ-RUL-029: the last line of `log_completion` deleted reports `starter/living-specs-updated` on `CAP-habits`
- [X] T045 [P] [US2] Write `testdata/scripts/req-rul-029-two-capabilities-one-updated.txtar` for *Two capabilities, one updated* of REQ-RUL-029: `create_habit` and `send_due_reminders` edited and a scenario added to `REQ-REM-001`; with `--format json`, the rule on `CAP-habits` only, `files` `["src/habits.py"]`
- [X] T046 [P] [US2] Write `testdata/scripts/req-rul-029-a-tag-added-and-a-tag-removed.txtar` for *A tag added and a tag removed* of REQ-RUL-029: `# bondstone: REQ-HAB-002` added directly above `_normalise` with no other change reports nothing about the rule; the tag above `log_completion` removed reports it on `CAP-habits`, and `code.uncovered` on `REQ-HAB-002`
- [X] T047 [P] [US2] Write `testdata/scripts/req-rul-029-new-and-deleted-files.txtar` for *New and deleted files* of REQ-RUL-029: `src/streaks.py` added with a function tagged for `REQ-HAB-002` reports the rule on `CAP-habits`; `src/reminders.py` deleted reports it on `CAP-reminders`, and `code.uncovered` on `REQ-REM-001`
- [X] T048 [P] [US2] Write `testdata/scripts/req-rul-029-a-removed-requirement.txtar` for *A removed requirement* of REQ-RUL-029: the removed `REQ-HAB-003` in `CAP-habits` still tagged above `archive_habit`; deleting that function and its tag reports nothing, exit status 0
- [X] T049 [P] [US2] Write `testdata/scripts/req-rul-029-nested-regions.txtar` for *Nested regions* of REQ-RUL-029: a class tagged for `REQ-HAB-001` with a method indented inside it tagged for `REQ-REM-001`; a line of the method edited reports the rule on `CAP-habits` and on `CAP-reminders`
- [X] T050 [P] [US2] Write `testdata/scripts/req-rul-029-moved-files.txtar` for *Moved files* of REQ-RUL-029: `src/habits.py` moved to `src/habits/core.py` unchanged reports nothing; moved with a line of `create_habit` edited reports the rule on `CAP-habits`
- [X] T051 [P] [US2] Write `testdata/scripts/req-rul-029-crlf-a-byte-order-mark-and-latin-1.txtar` for *CRLF, a byte-order mark and Latin-1* of REQ-RUL-029: `src/habits.py` through `crlf` and `bom` reports nothing; that and a line of `create_habit` edited gives the same output as the edit with LF (`cmp`); a base with `src/legacy.py` through `latin1`, its comment holding 0xE9 and its function tagged for `REQ-HAB-002`, and a line of that function edited, reports the rule on `CAP-habits` with `files` `["src/legacy.py"]`
- [X] T052 [P] [US2] Write `testdata/scripts/req-rul-030-the-example.txtar` for *The example* of REQ-RUL-030: `source example repo`, the library installed from `library/` (`library $WORK/.home/p`, `engine $WORK/.home/p`), committed on `main`; a branch that edits the body of `send_due_reminders` in `src/reminders.py`; `check --base=main --date 2027-01-01 --format json` holds one warning `profile/specs-updated` on `CAP-reminders` with `files` `["src/reminders.py"]` and a hint that names `CAP-reminders`, exit status 0; with a scenario added to `REQ-REM-001` as well, nothing
- [X] T053 [P] [US2] Write `testdata/scripts/req-rul-030-only-the-documents-the-selector-takes.txtar` for *Only the documents the selector takes* of REQ-RUL-030: on the repository of *A waiver on the change as a whole*, the complete stable `CMD-add` implementing `CAP-habits`, `add` in `src/cli.py` tagged for both `CMD-add` and `REQ-HAB-001`; a change to `add`, `CAP-habits` and the open `BUG-001` reports `starter-cli/references-updated` on `CMD-add` and nothing about `starter/living-specs-updated`
- [X] T054 [P] [US2] Write `testdata/scripts/req-rul-030-a-deleted-document-counts-as-changed.txtar` for *A deleted document counts as changed* of REQ-RUL-030: `create_habit` edited and the document of `CAP-habits` deleted; no `starter/living-specs-updated`, and what the built-in checks say about the tags and the deletion
- [X] T055 [P] [US2] Write `testdata/scripts/req-rul-030-at-least-one-traced-document.txtar` for *At least one traced document* of REQ-RUL-030: the rule `traced-somewhere` with `min: 1`; an edit of `_normalise` only reports it once at `change` with `files` `["src/habits.py"]`; an edit of `create_habit` and `CAP-habits` reports nothing
- [X] T056 [P] [US2] Write `testdata/scripts/req-rul-030-set-off-by-nodes-only.txtar` for *Set off by nodes only* of REQ-RUL-030: the rule `decided-traced` set off by `{nodes: {type: adr}}`; adding the proposed `ADR-002` and editing `create_habit` and `CAP-habits` reports nothing about it
- [X] T057 [P] [US2] Write `testdata/scripts/acceptance-5-spec-forgotten.txtar` for acceptance 5 of section 17 of `docs/design.md`, `# Acceptance: 5. An agent forgets the spec` and `# On the example: spec-forgotten`: `source example repo`, the library installed, committed on `main`; on `work`, the agent's edit of the reminder code, a line of `send_due_reminders` and a line of `skip_reminder`, and no document; `check --base=main --date 2027-01-01 --format json` compared with `want.json`: the warning `profile/specs-updated` on `CAP-reminders`, its hint naming `CAP-reminders`, `files` `["src/reminders.py"]`, nothing else, exit status 0. If the check reports more than that rule, complete `example/` so that it does not, keeping it as section 17 describes it
- [X] T058 [P] [US2] Write `testdata/scripts/acceptance-5-spec-updated.txtar`, `# Acceptance: 5. An agent forgets the spec` and `# On the example: spec-updated`: the change of T057, then what the hint asks, a scenario for each edited requirement in `CAP-reminders`; `check --base=main --date 2027-01-01 --format json` compared with `want.json`, which has no diagnostic, exit status 0
- [X] T059 [P] [US2] Write unit tests in `internal/code/diff_test.go` for `diffLines`: equal inputs, one side empty, one insertion and one deletion at the top and the bottom with every line between unchanged (scenario *A line outside every region*), a replaced line given as a deletion and an insertion, a deletion taken before an insertion at equal cost, the same result on every run, and a script of minimal length on inputs of a few hundred lines checked against a simple LCS in the test
- [X] T060 [P] [US2] Write unit tests in `internal/code/trace_test.go` for `Touched` and `AllCovering`, their code files under `internal/code/testdata/trace/` so that no tag text stands in a Go file (AGENTS.md *Tag text*): a removed line through the base region, an added line through the working-tree region, an added tag touching nothing, a removed tag touching only its ids, nested regions touching both, a line outside every region touching nothing, and ids sorted without duplicates

### Implementation for User Story 2

- [X] T061 [US2] Write `diffLines(a, b []Line) (removed, added []int)` in the new file `internal/code/diff.go`, tagged `// bondstone: REQ-RUL-029` (research R4, ADR-048): Myers' O((N+M)D) forward algorithm after trimming the common prefix and suffix, comparing `Line.Text`, a deletion first at equal cost, 1-based line numbers. Edit no other file of `internal/code/`
- [X] T062 [US2] Write `Touched(before, after *File) []string` and `AllCovering(f *File) []string` in the new file `internal/code/trace.go`, tagged `// bondstone: REQ-RUL-029` (research R5): a removed line that is a tag at the base gives its ids, else the ids of every base tag whose region `[First, Last]` holds it; an added line that is a tag gives nothing, else the ids of every working-tree tag whose region holds it; `AllCovering` the ids of every tag that `Covers()`; sorted, without duplicates. Regions come from `code.Parse` unchanged (depends on T061)
- [X] T063 [US2] In `internal/rules/diff.go`, write `traced`, tagged `// bondstone: REQ-RUL-029` (research R5): for the code files among the set-off files, parse each version that exists with `code.Marks(m, path)` of the current profile (`Content` of the working tree, `Read` of the base), modified files through `Touched`, added and deleted ones through `AllCovering`; map each id through the working tree's `g.ByID`, dropping an id that names no node and a node whose status its type lists as retired, an item standing for its document; keep for each document the code files that trace to it (depends on T062)
- [X] T064 [US2] In `internal/rules/diff.go`, write `tracedReq`, tagged `// bondstone: REQ-RUL-030` (research R7): one violation on each traced document that matches `Select`, as the change leaves it, and that the change neither added, modified nor deleted, its `files` the code files that trace to it, its message as contracts/diagnostics.md gives it; with `min`, one on the change when fewer than `min` traced and matching documents changed, with the set-off files (depends on T063)
- [X] T065 [US2] Run `go test ./internal/code/... ./internal/rules/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-rul-02[4-9]|req-rul-030|acceptance-5)-'`: all pass; then `go test ./...` (depends on T061–T064)

**Checkpoint**: `starter/living-specs-updated` keeps living docs current: the example names the spec an agent forgot.

---

## Phase 5: User Story 3 - Ask about the base, what exists and what is named (Priority: P3)

**Goal**: `base` in a selector reads a node's base version, `exists`, `linked` and `any` give the bridges what they ask, and the hint of a `linked` violation names its link. Every selector and requirement of a diff rule has an acceptance test.

**Independent Test**: The scripts of REQ-RUL-027, 031, 032, 033, *The hint of a diff rule* of REQ-RUL-018, and the acceptance scripts `acceptance-18-diff-*` pass.

### Tests for User Story 3

- [X] T066 [P] [US3] Write `testdata/scripts/req-rul-027-the-change-that-fixes-a-bug.txtar` for *The change that fixes a bug* of REQ-RUL-027: on the repository of *A waiver on the change as a whole* without the waiver, the open `BUG-001` and the fixed `BUG-002` at the base, both delivering `REQ-HAB-002`; a change that fixes `BUG-001` and corrects a word in the body of `BUG-002`; of the diff rules, only `bug-capability/scenario-added` on `REQ-HAB-002`, with the file of `BUG-001` under `files`
- [X] T067 [P] [US3] Write `testdata/scripts/req-rul-027-a-bug-fixed-in-the-change-that-records-it.txtar` for *A bug fixed in the change that records it* of REQ-RUL-027: the fixed `BUG-003` added, delivering `REQ-HAB-002`, `CAP-habits` unchanged; `bug-capability/scenario-added` on `REQ-HAB-002`
- [X] T068 [P] [US3] Write `testdata/scripts/req-rul-027-tagged-at-the-base.txtar` for *Tagged at the base* of REQ-RUL-027: the rule `untagged` with `base: {tagged: true}`, `min: 0`, `max: 0`, and the tag above `log_completion` removed; `profile/untagged` at `change`, `starter/living-specs-updated` on `CAP-habits` and `code.uncovered` on `REQ-HAB-002`
- [X] T069 [P] [US3] Write `testdata/scripts/req-rul-031-a-planned-release.txtar` for *A planned release* of REQ-RUL-031: the pack `release` and the rule `release-planned`; without a planned release, `profile/release-planned` at `change`; with the planned `1.1.0` at the base, untouched, nothing
- [X] T070 [P] [US3] Write `testdata/scripts/req-rul-031-at-most.txtar` for *At most* of REQ-RUL-031: `min: 0`, `max: 1`, and the planned `1.2.0` added beside `1.1.0`; `profile/release-planned` once
- [X] T071 [P] [US3] Write `testdata/scripts/req-rul-032-a-fix-without-its-scenario.txtar` for *A fix without its scenario* of REQ-RUL-032: the open `BUG-001` delivering `REQ-HAB-002`, whose heading is on line 24 of `CAP-habits`, made fixed; `bug-capability/scenario-added` as an error at line 24, column 1, `node` `"REQ-HAB-002"`, `files` the file of `BUG-001`, a hint naming `REQ-HAB-002` and holding no `{`; exit status 1
- [X] T072 [P] [US3] Write `testdata/scripts/req-rul-032-its-scenario-added.txtar` for *Its scenario added* of REQ-RUL-032: the change also adds a scenario to `REQ-HAB-002`; nothing about `bug-capability/scenario-added`
- [X] T073 [P] [US3] Write `testdata/scripts/req-rul-032-named-by-two.txtar` for *Named by two* of REQ-RUL-032: `BUG-001` and `BUG-002` both delivering `REQ-HAB-002`, both made fixed; `bug-capability/scenario-added` once on `REQ-HAB-002`, with both files under `files`
- [X] T074 [P] [US3] Write `testdata/scripts/req-rul-032-an-inverse.txtar` for *An inverse* of REQ-RUL-032: `adr`, `capability`, `adr-capability`, the proposed `ADR-002` constraining the active `CAP-reminders`, the rule `constrained-updated` with `link: constrains`; accepting `ADR-002` reports `profile/constrained-updated` on `CAP-reminders`
- [X] T075 [P] [US3] Write `testdata/scripts/req-rul-032-a-link-that-names-nothing.txtar` for *A link that names nothing* of REQ-RUL-032: `BUG-001` delivering `REQ-HAB-009`, which no node has; `link.broken` for it and nothing about `bug-capability/scenario-added`
- [X] T076 [P] [US3] Write `testdata/scripts/req-rul-032-a-deleted-node-with-its-links-at-the-base.txtar` for *A deleted node with its links at the base* of REQ-RUL-032: the rule `withdrawn` and `CAP-reminders`, constrained by the proposed `ADR-002`, deleted; `profile/withdrawn` on `ADR-002`, besides what the other checks say about the deletion
- [X] T077 [P] [US3] Write `testdata/scripts/req-rul-033-one-of-two.txtar` for *One of two* of REQ-RUL-033: the pack `bug` and the rule `accounted` with `any`; an edit of `create_habit` and `CAP-habits` reports nothing about it; an edit of `_normalise` only reports it once at `change`, `detail` `null`
- [X] T078 [P] [US3] Write `testdata/scripts/req-rul-033-a-list-of-requirements.txtar` for *A list of requirements* of REQ-RUL-033: the rule `both` with a list of two `changed`; an edit of `_normalise` only reports `profile/both` twice at `change`
- [X] T079 [P] [US3] Write `testdata/scripts/req-rul-018-the-hint-of-a-diff-rule.txtar` for *The hint of a diff rule* of REQ-RUL-018: on the repository of *A fix without its scenario*, the rule `named-updated` with its hint; the hint of `profile/named-updated` in JSON is `Update CAP-habits, which holds REQ-HAB-002, since a bug names it under delivers.`
- [X] T080 [P] [US3] Write `testdata/scripts/acceptance-18-diff-triggers.txtar`, `# Acceptance: 18. Every kind of rule` and `# Diff rules: triggers`: a repository of its own with packs under `.bondstone/` and profile rules set off by `{code: true}`, `{paths: […]}`, `{nodes: <selector>}`, each with and without `changes`, a deleted node, and a list of triggers, each requiring what no change here satisfies; one change on `work` that sets off some and not others; `check --base=main --format json` compared with `want.json`, with `files` as each trigger finds them
- [X] T081 [P] [US3] Write `testdata/scripts/acceptance-18-diff-requirements.txtar`, `# Acceptance: 18. Every kind of rule` and `# Diff rules: requirements`: a repository of its own with one profile rule per requirement: `changed` below `min` and above `max`, `exists` below `min` and above `max`, `traced` on a document and with `min`, `linked` through a link and through an inverse, `any` with none holding, and a list; `check --base=main --format json` compared with `want.json`, violations on nodes and on the change with their `files` (passes once US2 is done)
- [X] T082 [P] [US3] Write `testdata/scripts/acceptance-18-diff-selectors.txtar`, `# Acceptance: 18. Every kind of rule` and `# Diff rules: selectors`: a repository of its own whose diff rules select by `base` with a status, a field, `finished` and `tagged` at the base, `not: {base: …}` holding for a new node, and a node whose base version cannot be read, which `base` never matches; `check --base=main --format json` compared with `want.json`

### Implementation for User Story 3

- [X] T083 [US3] In `internal/rules/select.go`, add `matchBase`, a function of its own tagged `// bondstone: REQ-RUL-027` (research R8), called from `match` when `sel.Base` is set: `change.Base(n)`, nil failing; else `sel.Base` matched against the base node by an evaluator over the base graph whose `tagged` is `baseTagged()`, the ids that a covering tag names in `code.Files(change.Base)`, computed on first use and kept. Outside diff rules `sel.Base` is never set, so node rules are unchanged
- [X] T084 [US3] In `internal/rules/diff.go`, write `existsReq`, tagged `// bondstone: REQ-RUL-031`: count the head nodes that match `Select`, changed or not; below `min` or above `max`, one violation on the change with the set-off files and the messages of contracts/diagnostics.md
- [X] T085 [US3] In `internal/rules/diff.go`, write `linkedReq`, tagged `// bondstone: REQ-RUL-032` (research R7): each added, modified or deleted node that matches `Select`, a deleted one as the base has it; the nodes it names under `Link`, through the working tree's links or, deleted, the base node's own, or for an inverse the sources of the link whose inverse it is, from the working tree's inverse index or, deleted, one built over the base graph; one violation on each named node of the working tree that the change neither added nor modified, once per node, its `files` those of the changed nodes that name it, sorted; a deleted named node counts as changed, an id that names no node names nothing; the message of contracts/diagnostics.md
- [X] T086 [US3] In `internal/rules/diff.go`, write `anyReq`, tagged `// bondstone: REQ-RUL-033`: each sub-requirement evaluated alone; when every one has a violation, one violation on the change, none of theirs reported, with the message of contracts/diagnostics.md; and check that `Diff` reports each requirement of a list on its own (depends on T084, T085)
- [X] T087 [US3] In `internal/rules/hints.go`, in the function already tagged `REQ-RUL-018`, fill `{link}` of a `linked` violation with the name the requirement wrote, a link or an inverse, and `{node}`, `{document}`, `{file}` and `{status}` from the node the violation lies on (depends on T085)
- [X] T088 [US3] Run `go test ./internal/rules/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-rul-0(18|27|3[1-3])|acceptance-18)-'`: all pass; then `go test ./...` (depends on T083–T087)

**Checkpoint**: Every selector, trigger and requirement of a diff rule runs; the bridges `bug-capability` and `change-capability` ask what they declare.

---

## Phase 6: User Story 4 - Reject diff rules that nothing could satisfy (Priority: P4)

**Goal**: A placeholder that a diff rule's violation cannot give, and a diff requirement that no change could satisfy, are configuration errors where the rule is written.

**Independent Test**: The scripts of REQ-CFG-039 and 040 pass, the new and the existing ones.

### Tests for User Story 4

- [X] T089 [P] [US4] Write `testdata/scripts/req-cfg-039-diff-rules.txtar` for *Diff rules* of REQ-CFG-039: the four rules of the scenario; `profile check` reports three `config.invalid` errors, at the hint of the `changed` rule and of the `traced` with `min` rule, each saying that a violation can lie on the change as a whole and gives no placeholder, and at the fix of the `traced` rule, saying that `traced` gives no `{link}`, with the messages of contracts/diagnostics.md; nothing about the `linked` rule; exit status 2
- [X] T090 [P] [US4] Write `testdata/scripts/req-cfg-040-diff-requirements-that-nothing-satisfies.txtar` for *Diff requirements that nothing satisfies* of REQ-CFG-040: the pack `capability` and the five rules of the scenario; `profile check` reports the first at `max`, the second at `min`, the third at `traced` saying that a traced item stands for its document, and the inner `base`, with the messages of contracts/diagnostics.md; nothing about the fourth; exit status 2

### Implementation for User Story 4

- [X] T091 [US4] In `internal/config/rules.go`, in the function already tagged `REQ-CFG-039`, stop returning early for diff rules, and make `gives` give, in a diff rule, `{node}`, `{document}`, `{file}` and `{status}` for `traced` without `min`, those and `{link}` for `linked`, and nothing for `changed`, `exists`, `any` and `traced` with `min`, with the messages of contracts/diagnostics.md *REQ-CFG-039* (research R10)
- [X] T092 [US4] In `internal/config/requirements.go`, in the functions already tagged `REQ-CFG-040`, add `changed` and `exists` to the min-above-max and max-without-min checks, and refuse a `traced` whose `Select.TypeRefs` resolve only to item types; in `internal/config/selectors.go`, refuse a `base` inside a `base` in a function of its own tagged `// bondstone: REQ-CFG-040`, at the inner `base`; the messages of contracts/diagnostics.md *REQ-CFG-040*
- [X] T093 [US4] Run `go test ./internal/config/...`, `go test ./cmd/bondstone -run 'TestScripts/req-cfg-'` and `bondstone profile check` on this repository and on a copy of the example: all pass, and no rule of `library/` is refused. If one is, stop and bring it to the user before any component changes (research R14) (depends on T091, T092)

**Checkpoint**: A diff rule that is wrong is reported before any change is read.

---

## Phase 7: User Story 5 - Explain diff rules (Priority: P5)

**Goal**: `explain` says what sets a diff rule off and the trailer that would exempt it, and a type's explanation lists the diff rules that concern it.

**Independent Test**: The scripts of REQ-RUL-020 and 021 pass, the new and the existing ones.

### Tests for User Story 5

- [X] T094 [P] [US5] Write `testdata/scripts/req-rul-020-a-diff-rule.txtar` for *A diff rule* of REQ-RUL-020: `starter-cli`, the installed library, pins; `explain starter/living-specs-updated` writes the lines of contracts/commands.md in order, `Set off by: {code: true}`, `Requires: {traced: {role: living-spec}}`, `Exempted by the trailer: Spec-Impact`, the severity `error` by `default`, the hint as written; with `--format json`, `on` and `require` as written and `exempt` `"Spec-Impact"`; `explain adr/alternatives --format json` has `exempt` `null`; exit status 0
- [X] T095 [P] [US5] Write `testdata/scripts/req-rul-021-diff-rules-that-concern-a-type.txtar` for *Diff rules that concern a type* of REQ-RUL-021: `explain capability` lists `starter/living-specs-updated`, `change-capability/capabilities-updated`, `capability/active-has-requirements` and `adr-capability/open-decisions`; `explain bug` lists `starter-cli/change-recorded`, `bug-capability/scenario-added` and `change-capability/capabilities-updated`, and not `starter-cli/references-updated`

### Implementation for User Story 5

- [X] T096 [US5] In `internal/cli/explain.go`, in the function already tagged `REQ-RUL-020`, write for a diff rule `Set off by: <on as written>` in place of `On:`, then `Requires:`, then `Exempted by the trailer: <key>` or `Exempted by no trailer`, before the severity; in JSON, `exempt` on every rule, `null` for a node or existence rule and for a diff rule without one (research R11, contracts/commands.md *explain*). Edit nothing tagged `REQ-RUL-022` or `REQ-RUL-023`
- [X] T097 [US5] In `internal/rules/concerns.go`, in `Concerns`, already tagged `REQ-RUL-021`, judge a diff rule by the selectors of its `nodes` triggers, of its requirements' `Select`, nested `any` included, and, for `linked`, the types its link leads to: the endpoints `Link.To` of a link, or `Link.From` of the link whose inverse it names, an endpoint being a type or the holders of a role (research R11)
- [X] T098 [US5] Run `go test ./cmd/bondstone -run 'TestScripts/req-rul-02[0-3]-'`: all pass (depends on T096, T097)

**Checkpoint**: People and agents can ask what a diff rule wants before they write.

---

## Phase 8: User Story 6 - Run the library's fixtures with their diff rules (Priority: P6)

**Goal**: Fixtures with a base run with their diff rules; only one whose message carries a trailer that a diff rule opts in to is skipped.

**Independent Test**: The scripts of REQ-FXT-005 and 007 pass; `TestFixturesOfTheLibrary` passes once T106 fixed what the library's fixtures need.

### Tests for User Story 6

- [X] T099 [P] [US6] Change `testdata/scripts/req-fxt-005-a-preset-with-diff-rules.txtar` to the changed scenario *A preset with diff rules* of REQ-FXT-005: `pack test library/presets/starter` lists `passes` and `spec-forgotten` as passed and `exempted` as `skip … exempted: it needs exemptions, which this engine does not run yet`, writes `3 fixtures: 2 passed, 0 failed, 1 skipped`, exit status 0 (passes once T106 fixed the preset's fixtures, if they need it)
- [X] T100 [P] [US6] Replace `testdata/scripts/req-fxt-005-a-diff-rule-that-is-ignored.txtar` with `git mv` by `testdata/scripts/req-fxt-005-a-trailer-that-no-rule-opts-in-to.txtar` for *A trailer that no rule opts in to* of REQ-FXT-005: a pack `notes` with two fixtures with a base whose head profile has `specs-updated` with `exempt: Spec-Impact`, one whose message holds `Reviewed-By: kim`, one whose message holds `spec-impact: none` and whose head profile has `severities: {profile/specs-updated: ignore}`; both run against their bases, neither is skipped
- [X] T101 [P] [US6] Change `testdata/scripts/req-fxt-007-pass-fail-and-skip-as-data.txtar` to the changed scenario *Pass, fail and skip as data* of REQ-FXT-007: the fixture with a base gets a message whose last paragraph holds a trailer that a diff rule of its head profile names under `exempt`; its entry has `"result": "skip"` with the reason of contracts/commands.md; an `unexpected` entry carries `files`
- [X] T102 [P] [US6] In `cmd/bondstone/repository_test.go`, make `TestFixturesOfTheLibrary` hold the changed scenario *The library* of REQ-FXT-008: no fixture fails, and the skipped ones are exactly `exempted` of `bug-capability`, `starter` and `starter-cli`, each with the reason `it needs exemptions, which this engine does not run yet`; update its comment; its tag stays
- [X] T103 [P] [US6] Write a unit test in `internal/fixtures/find_test.go` for reading a trailer of a message: only the last paragraph counts, after trailing blank lines are dropped; `<key>:` followed by a space or the end of the line; the key compared without regard to case; a trailer in an earlier paragraph, or a key without its colon, does not count

### Implementation for User Story 6

- [X] T104 [US6] Replace `Model.HasActiveDiffRule` in `internal/config/severities.go` by `Model.ExemptKeys() []string`, tagged `// bondstone: REQ-FXT-005`: the `exempt` keys of the diff rules in use whose effective severity is not `ignore`, sorted, without duplicates (data-model.md `internal/config`); edit nothing of the regions tagged `REQ-CFG-033` or `REQ-CFG-034`
- [X] T105 [US6] In `internal/fixtures/find.go`, let `CheckFunc` return the exempt keys instead of a boolean, and in the function already tagged `REQ-FXT-005` skip a fixture with a base only when a trailer of its message's last paragraph, read by a function of its own tagged `// bondstone: REQ-FXT-005`, has one of those keys; `SkipReason` becomes `it needs exemptions, which this engine does not run yet`; every other fixture with a base runs and pairs its diff-rule violations with `expect` as `Compare` does. In `internal/cli/packtest.go`, return `ExemptKeys()` of the loaded model (wiring, no tag). In `internal/diag/json.go`, in the function already tagged `REQ-FXT-007`, write `files` in each `unexpected` entry as in `diagnostics` (research R12) (depends on T104)
- [X] T106 [US6] Run `go test ./internal/fixtures/... ./cmd/bondstone -run 'TestScripts/req-fxt-'` and `pack test` on the seven fixtures with a base that now run: `bug-capability` passes and scenario-missing, `change-capability` capability-forgotten, `starter` passes and spec-forgotten, `starter-cli` passes and unrecorded. Where one fails because the engine misreads a requirement, fix the engine. Where one fails because its fixture is wrong, fix the fixture's files, never a manifest or a template, so that no pin moves. Where only a change of a component's manifest or template would make it pass, stop and bring the failure to the user; only with the user's agreement does the component change, and then the library is installed and pinned again here and in `example/` as AGENTS.md says (research R14). Then `TestFixturesOfTheLibrary` passes (depends on T105)

**Checkpoint**: The library's fixtures with a base show what their diff rules ask, and pass.

---

## Phase 9: User Story 7 - Pass a design and its build on starter-cli (Priority: P7)

**Goal**: With every rule of `starter-cli` running, a design passes, a build on a proposed decision is told to accept it, and design and build pass as one change or two.

**Independent Test**: The scripts of REQ-RUL-034 and of acceptance 12 pass.

### Tests for User Story 7

The scripts use the repository that the preamble of REQ-RUL-034 gives: `starter-cli`, `speckit`, `code: {include: ["src/**"]}`, the installed library, pins; on `main` the complete accepted `ADR-001` with its Alternatives, the active `CAP-reminders` constrained by it with the active `REQ-REM-001` tagged in `src/reminders.py`, and the planned release `1.1.0`; the design and the build as the preamble says, each in a folder of the archive beside `repo/`.

- [X] T107 [P] [US7] Write `testdata/scripts/req-rul-034-the-design-alone.txtar` for *The design alone* of REQ-RUL-034: a branch `design` with the design; `check --base=main` reports no error and no warning, exit status 0
- [X] T108 [P] [US7] Write `testdata/scripts/req-rul-034-the-build-on-a-decision-still-proposed.txtar` for *The build on a decision still proposed* of REQ-RUL-034: `design` merged into `main` (`git merge -q --no-ff`), a branch `build` with the build; `check --base=main --format json` reports only `change-adr/decided` on `001-snooze-reminder`, `detail` `"ADR-002"`, a hint that says to accept `ADR-002` in this change; exit status 1
- [X] T109 [P] [US7] Write `testdata/scripts/req-rul-034-the-decision-accepted-in-the-build.txtar` for *The decision accepted in the build* of REQ-RUL-034: `build` also gives `ADR-002` its Alternatives and makes it accepted; no error and no warning, exit status 0
- [X] T110 [P] [US7] Write `testdata/scripts/req-rul-034-design-and-build-in-one-change.txtar` for *Design and build in one change* of REQ-RUL-034: one branch from `main` with both; with `ADR-002` proposed, only `change-adr/decided` on `001-snooze-reminder`; with it accepted and its Alternatives, no error and no warning, exit status 0
- [X] T111 [P] [US7] Write `testdata/scripts/req-rul-034-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-RUL-034: the repository of T109, every document and the code of the build through `crlf` and `bom`; no error and no warning, exit status 0
- [X] T112 [P] [US7] Write `testdata/scripts/acceptance-12-two-changes.txtar`, `# Acceptance: 12. No dead end` and `# Design and build as two changes: two-changes`: the design on its branch, compared with `want-design.json` (nothing); merged, the build on a proposed decision compared with `want-proposed.json` (`change-adr/decided` with the hint to accept `ADR-002`); then, as the hint says, `ADR-002` given its Alternatives and accepted in the build, compared with `want.json` (nothing)
- [X] T113 [P] [US7] Write `testdata/scripts/acceptance-12-one-change.txtar`, `# Acceptance: 12. No dead end` and `# Design and build as one change, the decision created in it: one-change`: design and build on one branch, the decision proposed and compared with `want-proposed.json`; then accepted in the same change, as the hint says, compared with `want.json` (nothing)

### Implementation for User Story 7

- [X] T114 [US7] Add `REQ-RUL-034` to the tag of `rules.Diff` in `internal/rules/diff.go`, `// bondstone: REQ-RUL-024, REQ-RUL-034`, as the user chose (research R13); it has no code of its own
- [X] T115 [US7] Run `go test ./cmd/bondstone -run 'TestScripts/(req-rul-034|acceptance-12)-'`. Where a script fails because the engine misreads a requirement, fix the engine in the function tagged for it. Where it fails because a rule of `starter-cli`, a bridge or the adapter `speckit` leaves a dead end, stop and bring it to the user before any component changes (research R14). Then `go test ./...` passes but `TestFixturesOfTheLibrary` if T106 waits on the user (depends on T114)

**Checkpoint**: Every user story is done; diff rules and node rules together leave no dead end on `starter-cli`.

---

## Phase 10: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, its example, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: run diff rules against a base, trace changed code to its living specs, and run the library's fixtures with their diff rules.

- [X] T116 Run `go test ./cmd/bondstone -run TestCheckWithinSeconds -v`, which now runs the diff rules of `starter-cli` against a base with 100 changed files, and note both times. When one is over its limit, profile the engine on the generated repository and fix what is slow in the code, such as hashing before reading the base, parsing only changed code files, reading base tags only for `base: {tagged: …}`; never by loosening or editing the test, which is tagged REQ-HIS-013 (research R2, R8)
- [X] T117 Give the date to every test on the example, as scenario 1 does: in `TestPinsOfThisRepository` of `cmd/bondstone/repository_test.go`, which holds the clean check of acceptance 1, run the check of the copy of the example with `--date 2027-01-01`, before the waiver of `CAP-habits` expires, and say so in its comment; check that T052, T057 and T058 give it too. No other test runs on the example
- [X] T118 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*` now runs the fixtures with a base and diff rules too; run it, and see that T106 left none failing. In its header comment, say that `pack test` runs every fixture of every pack, bridge, adapter and preset of `library/`, with a base or without, with their diff rules, and list by component the fixtures it skips because their message carries a trailer that only exemptions honour, as `pack test` names them: `bug-capability` exempted; `starter` exempted; `starter-cli` exempted (depends on T106)
- [X] T119 Move what the engine can do from now on from the full profile to the active one: the full profile of section 16.3 of `docs/design.md` (`starter-cli`, the adapter `speckit`, the two rules of `starter-cli` raised to errors, `target: bondstone-v01`) has been the active one since build adapter, so no key moves. Rewrite the comment at the top of `.bondstone/profile.yaml`: `bondstone check --base` compares this repository with its target branch `bondstone-v01` and runs the diff rules of the components on the change, the two that it raises to errors among them, so that a change to the code is recorded in a change record and the references whose tagged code changed change too; trailers that exempt a change come later. Change no severity, waiver or `not-documents` entry
- [X] T120 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Build and run* says that `check --base=bondstone-v01` runs the diff rules on this build's change too; *Tests* names `TestChangeOfThisRepository` among the Go tests that hold a scenario no repository of its own can hold (*This repository* of REQ-RUL-028 and acceptance 7, on a git worktree at HEAD), the unit-test fixtures of tracing in `internal/code/testdata/trace/`, and that a test on the example gives `--date`; *Tag text* names REQ-RUL-034, tagged with REQ-RUL-024 on `rules.Diff`, beside REQ-FXT-008, REQ-ADP-009 and REQ-HIS-013 as a requirement with no code of its own; *git* says that diff rules use no git command beyond those listed, and no `git diff`.
  - `docs/format.md`, section 11 *Fixtures*, item 2: a fixture with a base is skipped only when the last paragraph of its `message` holds a trailer whose key is the `exempt` of a diff rule of its head configuration not at `ignore`, since exemptions do not run yet; and wherever it says that diff rules do not run.
  - `example/README.md`, where it says what a check of the example reports against a base.
  - `specs/008-diff-rules/quickstart.md`, where a count, a message or an output differs from what the engine writes.
- [X] T121 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01` and `bondstone check` at the root, and the check of the example against its base as `scripts/verify.sh` runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, until both report no error and no warning, every feature of `specs/` included, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, and this feature, implemented and in no release. A `starter/living-specs-updated` or `starter-cli/references-updated` on a capability or a command that this build does not modify means a region tagged for it was edited: undo that edit, or update that document and add it to `modifies` or `delivers-commands` of spec.md. Never add a severity, `ignore`, a waiver, a trailer or a `not-documents` entry, and never run `bondstone update`, to make the check pass: ask the user instead (depends on T118, T119)
- [X] T122 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, which run diff rules against a base:
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening says that `bondstone check --base` also runs the diff rules of the profile, its presets, packs and bridges on the change: files and nodes that changed set a rule off, and it asks that nodes changed or exist, that a node named by a changed node changed too, or that every document traced from the changed code changed, the violation lying on that node or on the change as a whole (`change`, with the files that set it off under `files`); that commit trailers do not exempt anything yet; and that `bondstone pack test` runs fixtures with a base and their diff rules, skipping only those whose message carries a trailer that a diff rule opts in to.
    - *Steps*: the row *Check* says `bondstone check --base`, which exists and runs the diff rules; trailers that exempt a change come later; the row *Test a component* says that fixtures with a base run with their diff rules, but those whose message carries an exempting trailer, which are skipped until exemptions run.
    - *Check*: run `bondstone check --base` and follow its hints, diff rules included. What stays by hand is only an exemption: when the user agrees that a change needs no edit of a spec and the commit carries the trailer the rule names under `exempt`, the check still reports the violation until trailers are read; report it as exempted by that trailer, and fix every other one. When it stops because the target branch has no copy to compare with, or no commit in common, report it, run `bondstone check`, and compare by hand as before, the diff rules that the change sets off included (`git merge-base HEAD <target>`, `git diff <base>`, `git show <base>:<file>`).
  - In `companion/spec-kit/extension/commands/speckit.bondstone.finish.md`, step *Check*: a diff rule's violation on the change as a whole (`change:`) is fixed in this change, such as a change record or a capability updated, and only a trailer the user agrees to exempts it, which the check still reports until exemptions run; and in `speckit.bondstone.bug.md`, where it asks about `Spec-Impact`, the same.
  - In `companion/spec-kit/preset/templates/tasks-documents.md` and `companion/spec-kit/preset/commands/speckit.tasks.md`, where a task updates a capability or a command reference, say that `bondstone check --base` reports a living spec or a reference whose tagged code changed and that the change did not update, and a capability that a finished change names under `modifies` and that did not change.
- [X] T123 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T122 wrote, so that finish uses them when this build ends (depends on T122)
- [X] T124 Run the tests, the commands and the expectations of `specs/008-diff-rules/quickstart.md`, then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T121 leaves to the Documents phase and finish, and the working tree holds no file that the runs wrote; `git worktree list` shows no worktree left by `TestChangeOfThisRepository` (depends on T116–T123)

---

## Phase 11: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release, and accepts the decisions under `decided-by` that are still proposed (ADR-045, ADR-046, ADR-047, ADR-048), once the user agrees.

The implementing tasks above tagged the code of every requirement, and T114 tagged REQ-RUL-034 on `rules.Diff`. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement. After each activation, `bondstone check --base=bondstone-v01`, with the prefix of T121, reports no `code.uncovered` and no `history.step` for the requirement; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened.

- [X] T125 Update CAP-rules in `docs/capabilities/CAP-rules.md` so that it says what was built: correct in place every requirement and scenario of REQ-RUL-024 to REQ-RUL-034, and the changed parts of REQ-RUL-018, 020 and 021, whose wording the implementation showed to be wrong or unclear, such as a message, a place, a line number, the files of a violation or an order
- [X] T126 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-036 with the waiver of a violation on the change, REQ-CFG-039 with the placeholders of diff rules and REQ-CFG-040 with the fit of diff requirements, their scenarios as their scripts now run
- [X] T127 Update CAP-documents in `docs/capabilities/CAP-documents.md` so that it says what was built: REQ-DOC-001 with the diff rules of a check against a base, if its text does not say so as the engine runs them
- [X] T128 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: REQ-FXT-005 with the trailer of the last paragraph and the skip reason, REQ-FXT-007 with `files` in `unexpected`, and REQ-FXT-008 with the fixtures skipped, as the engine writes them
- [X] T129 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: REQ-OUT-001 with the place `change`, the set-off files and the order, and REQ-OUT-002 with `files`, as the engine writes them
- [X] T130 Update the reference `docs/cli/CMD-check.md` to match the code: the paragraph of diff rules, the exit status of a diff rule's error, and the example of `change:` and `starter/living-specs-updated` lines, their messages as contracts/diagnostics.md gives them. CMD-check is `experimental` already and stays so
- [X] T131 Update the reference `docs/cli/CMD-explain.md` to match the code: the lines `Set off by`, `Requires` and `Exempted by` of a diff rule, `exempt` in JSON, and the diff rules among the rules that concern a type, as the engine writes them. CMD-explain is `experimental` already and stays so
- [X] T132 Update the reference `docs/cli/CMD-pack-test.md` to match the code: fixtures with a base run with their diff rules, the skip line and its reason for a fixture whose message carries an exempting trailer, and `files` in `unexpected`, as the engine writes them. CMD-pack-test is `experimental` already and stays so
- [X] T133 Activate REQ-RUL-024 in `docs/capabilities/CAP-rules.md`; T035 tagged its code
- [X] T134 Activate REQ-RUL-025 in `docs/capabilities/CAP-rules.md`; T032, T033 and T034 tagged its code
- [X] T135 Activate REQ-RUL-026 in `docs/capabilities/CAP-rules.md`; T036 tagged its code
- [X] T136 Activate REQ-RUL-027 in `docs/capabilities/CAP-rules.md`; T083 tagged its code
- [X] T137 Activate REQ-RUL-028 in `docs/capabilities/CAP-rules.md`; T037 tagged its code
- [X] T138 Activate REQ-RUL-029 in `docs/capabilities/CAP-rules.md`; T061, T062 and T063 tagged its code
- [X] T139 Activate REQ-RUL-030 in `docs/capabilities/CAP-rules.md`; T064 tagged its code
- [X] T140 Activate REQ-RUL-031 in `docs/capabilities/CAP-rules.md`; T084 tagged its code
- [X] T141 Activate REQ-RUL-032 in `docs/capabilities/CAP-rules.md`; T085 tagged its code
- [X] T142 Activate REQ-RUL-033 in `docs/capabilities/CAP-rules.md`; T086 tagged its code
- [X] T143 Activate REQ-RUL-034 in `docs/capabilities/CAP-rules.md`; T114 tagged `rules.Diff` for it
- [X] T144 REQ-RUL-018 in `docs/capabilities/CAP-rules.md` is active already. Check that the functions of `internal/rules/hints.go` that T040 and T087 changed carry `bondstone: REQ-RUL-018`, and leave its status
- [X] T145 REQ-RUL-020 in `docs/capabilities/CAP-rules.md` is active already. Check that the function of `internal/cli/explain.go` that T096 changed carries `bondstone: REQ-RUL-020`, and leave its status
- [X] T146 REQ-RUL-021 in `docs/capabilities/CAP-rules.md` is active already. Check that `Concerns` of `internal/rules/concerns.go`, which T097 changed, carries `bondstone: REQ-RUL-021`, and leave its status
- [X] T147 REQ-CFG-036 in `docs/capabilities/CAP-configuration.md` is active already. Check that the waiver function of `internal/gate/gate.go` carries `bondstone: REQ-CFG-036`, and leave its status
- [X] T148 REQ-CFG-039 in `docs/capabilities/CAP-configuration.md` is active already. Check that the function of `internal/config/rules.go` that T091 changed carries `bondstone: REQ-CFG-039`, and leave its status
- [X] T149 REQ-CFG-040 in `docs/capabilities/CAP-configuration.md` is active already. Check that the functions of `internal/config/requirements.go` and `selectors.go` that T092 changed or added carry `bondstone: REQ-CFG-040`, and leave its status
- [X] T150 REQ-DOC-001 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/cli/check.go`, `internal/diag/report.go` and `json.go` carry `bondstone: REQ-DOC-001`, and leave its status
- [X] T151 REQ-FXT-005 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `Model.ExemptKeys` of T104 and the functions of `internal/fixtures/find.go` of T105 carry `bondstone: REQ-FXT-005`, and leave its status
- [X] T152 REQ-FXT-007 in `docs/capabilities/CAP-fixtures.md` is active already. Check that the function of `internal/diag/json.go` that T105 changed carries `bondstone: REQ-FXT-007`, and leave its status
- [X] T153 REQ-FXT-008 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `TestFixturesOfTheLibrary` carries `bondstone: REQ-FXT-008`, and leave its status
- [X] T154 REQ-OUT-001 in `docs/capabilities/CAP-output.md` is active already. Check that the function of `internal/diag/report.go` that T039 changed and the text of the set-off files of T038 carry `bondstone: REQ-OUT-001`, and leave its status
- [X] T155 REQ-OUT-002 in `docs/capabilities/CAP-output.md` is active already. Check that the function of `internal/diag/json.go` that T003 changed carries `bondstone: REQ-OUT-002`, and leave its status

### Added by the audit before verification

- [X] T156 [US2] Trace a deleted node, as section 9 of `docs/design.md` asks (a traced document that the change deletes counts as changed): in REQ-RUL-029, an id that names no node in the working tree traces the nodes with that id that the change deleted, as the base has them, retired ones aside, and a deleted item stands for its document as the change leaves it, or the deleted one; in REQ-RUL-030, a deleted document is seen as the base has it and counts as changed towards `min`. Give *A deleted document counts as changed* the rule `traced-somewhere` with `min: 1` and a second change that deletes `src/habits.py` with `CAP-habits`, and add the scenario *A requirement deleted with its code*, with `testdata/scripts/req-rul-030-a-requirement-deleted-with-its-code.txtar`. Without this, both changes broke `traced` with `min`
- [X] T157 [US2] In `internal/rules/diff.go`, `tracedNodes` and `tracedDocument`, tagged `// bondstone: REQ-RUL-029`, called from `traced`, and `tracedReq` judging a deleted document as the base has it; `history.Change.Head`, the node of the working tree that a node of the base is
- [X] T158 Name in the *Done When* of spec.md and in plan.md the acceptance scenarios of this build, 5, 7, 12 and 18, and the scripts that hold them; 3 and 13 belong to the builds `views` and `editing`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story. T002, T003 and T005 touch different files; T004 after T003.
- **User Stories (Phases 3–9)**: In priority order. US1 comes first, since every rule needs the change and the files of a violation. US2 needs US1's change and `Diff`. US3 needs US1; its acceptance part of requirements needs US2. US4 and US5 need only Foundational (T002), and can run beside US1–US3. US6 needs US1 for diff rules to run in a fixture, and US2 and US3 for the library's fixtures to pass. US7 needs every rule of `starter-cli`: US1, US2 and US3.
- **Polish (Phase 10)**: Depends on every user story. T116, T117 and T120 in parallel; T118 after T106; T119 before T121; T122 → T123; T124 last.
- **Documents (Phase 11)**: Depends on Polish. The updates of capabilities and references come before the activations, which run in order.

### User Story Dependencies

- **US1 (P1)**: After Foundational. Five scripts of REQ-RUL-024 expect `traced` and pass after US2.
- **US2 (P2)**: After US1 (T035 `Diff`, T036 `setOff`).
- **US3 (P3)**: After US1; T081 after US2.
- **US4 (P4)**: After Foundational (T002).
- **US5 (P5)**: After Foundational (T002).
- **US6 (P6)**: After US1; T106 after US2 and US3, since the library's fixtures use `traced` and `linked`.
- **US7 (P7)**: After US1, US2, US3 and US4.

### Within Each User Story

- Tests are written first and fail before the implementation.
- In `internal/history/change.go`: files before nodes, since a node of an unreadable base reads its file's bytes.
- In `internal/rules/diff.go`: `Diff` and `setOff` before any requirement; `traced` before `tracedReq`; `existsReq` and `linkedReq` before `anyReq`.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Every test task marked [P] within a story: each is a file of its own.
- Across stories, once Foundational is done: US4 (`internal/config/`) and US5 (`internal/cli/explain.go`, `internal/rules/concerns.go`) touch files that US1–US3 do not.
- Polish: T116, T117 and T120 beside each other.

---

## Parallel Example: User Story 1

```bash
# Write the scripts and unit tests of User Story 1 together:
Task: "Write testdata/scripts/req-rul-024-a-spec-forgotten.txtar"
Task: "Write testdata/scripts/req-rul-025-added-modified-and-deleted.txtar"
Task: "Write testdata/scripts/req-rul-026-paths.txtar"
Task: "Write testdata/scripts/req-rul-028-no-change-record.txtar"
Task: "Write TestChangeOfThisRepository in cmd/bondstone/repository_test.go"
Task: "Write unit tests in internal/history/change_test.go"

# Then the implementation, in different files:
Task: "Content in internal/repo/content.go"
Task: "The place change in internal/diag/report.go"
Task: "The default hint of the change in internal/rules/hints.go"
```

## Parallel Example: User Story 2

```bash
# The scripts and unit tests of User Story 2 together:
Task: "Write testdata/scripts/req-rul-029-nested-regions.txtar"
Task: "Write testdata/scripts/req-rul-030-the-example.txtar"
Task: "Write testdata/scripts/acceptance-5-spec-forgotten.txtar"
Task: "Write unit tests in internal/code/diff_test.go"
Task: "Write unit tests in internal/code/trace_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: `check --base` reports a change without a change record on a repository of `starter-cli` and on a worktree of this repository, at the place `change` with its `files`.

### Incremental Delivery

1. Setup and Foundational: diff rules are called and their violations written.
2. US1: the change, triggers and `changed` (MVP).
3. US2: tracing and `traced`, the rule that keeps living specs current.
4. US3: `base`, `exists`, `linked` and `any`; every kind of diff rule tested.
5. US4 and US5: configuration errors and explanations.
6. US6: the library's fixtures with a base run.
7. US7: a design and its build pass `starter-cli`.
8. Polish: the speed test, verify.sh, the example's dates, the profile's comment, the companion.
9. Documents: everything active, then `/speckit-bondstone-finish`.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to its user story for traceability.
- Never weaken the configuration to make a check pass, by a severity, a waiver or a trailer; never run `bondstone update` without the user. A component of `library/` changes, and is pinned again here and in `example/`, only with the user's agreement (research R14).
- Tag text stays in fixture files under `testdata/` or `fixtures/`, but the Go tests of this repository named in *Code tags*.
- No `git diff`, no rename detection, no git command that git 2.25 lacks: the file sets of both versions are what `repo.Open` and `repo.AtCommit` already list. The scripts and `TestChangeOfThisRepository` use only `init`, `symbolic-ref`, `add`, `commit`, `checkout`, `merge`, `mv`, `rm` and `worktree add|remove`, all in 2.25.
- Commit after each task or logical group.
