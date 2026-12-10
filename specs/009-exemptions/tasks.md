---

description: "Task list for the feature Exemptions"
---

# Tasks: Exemptions

**Input**: Design documents from `specs/009-exemptions/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/commands.md, contracts/diagnostics.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`Any case, and a value on two lines` gives `any-case-and-a-value-on-two-lines`); a script whose scenario was renamed is renamed with `git mv`. A scenario that runs "on each" of several repositories or changes is one script that builds each in a folder of its own.

A scenario with a base builds its history in the script, with commands that git 2.25 has: `exec git init -q`, `exec git symbolic-ref HEAD refs/heads/main` before the first commit, `exec git add -A`, `exec git commit -q -m …`, then `exec git checkout -q -b work` and the change. The files of the change lie in the archive outside the repository, such as in `change/` beside `repo/`, and are put in place with `cp`, `mv` and `rm`, so that none is ever part of the base. A message with several paragraphs is a file of the archive, committed with `git commit -q --cleanup=verbatim -F <file>`; a message with CRLF or a byte-order mark is made from such a file with the harness's `crlf` and `bom`. Several commits, `git merge --no-ff`, `git commit --amend` and `git replace` are all git 2.25. A commit's id is taken with `rev NAME REVISION`, which also sets `NAME_SHORT`, its first 12 digits (T004), and put into a `want.json` or a message with `expand`. Two runs that must agree but for a commit's id write their outputs to files, have the id replaced, and compare them with `cmp`.

Most scenarios of CAP-exemptions name a repository of an earlier scenario. Each script writes it whole:

- **The repository of REQ-EXM-001**: the repository of *A spec forgotten* of REQ-RUL-024 as `specs/008-diff-rules/tasks.md` describes it (`engine $WORK/.home/p`, `library $WORK/.home/p`, a profile with `extends: [starter@^1.0]`, `target: main`, `managed: [docs]`, `code: {include: ["src/**"]}`, `exec bondstone update` before the base commit; on `main` the accepted `ADR-001`, the active `CAP-habits` with the active `REQ-HAB-001` and `REQ-HAB-002`, and `src/habits.py` with `create_habit` tagged `# bondstone: REQ-HAB-001`, `log_completion` tagged `# bondstone: REQ-HAB-002` and, after a blank line, the untagged `_normalise`). The change is committed on `work` unless the scenario says otherwise.
- **The repository of REQ-EXM-003**: `starter-cli` as in *A fix without its scenario* of REQ-RUL-032: the open `BUG-001` delivering `REQ-HAB-002` at the base, made fixed with `cause: right` by the change, `CAP-habits` left as it was, and documents that satisfy every other rule of `starter-cli`.
- **The repository of *A waiver on the change as a whole*** of REQ-RUL-024, without the waiver: `starter-cli`, whose `change-recorded` is a warning.
- **The repository of REQ-EXM-007**: as its preamble gives it, with `severities: {starter-cli/change-recorded: error, starter-cli/references-updated: error}`, the active `CAP-habits` whose active `REQ-HAB-002` has the scenario `Done today` and is tagged above `log_completion`, the planned release `1.1.0`, the fix on the branch `fix`, a fixed bug that it adds listed under `includes` of `1.1.0` in the same commit.

Each document holds only what its scenario needs and satisfies every rule of the components in use that the scenario does not name, so that the output is exactly what the scenario says. Where a scenario says what is listed *as info, exempted*, the script asserts the severity `info`, `suppressed` `"exempted"` and each trailer under `exemptions` (with `--format json`), or ` Exempted: ` and each trailer with its commit (in text); where it says *it reports no error and no warning*, the summary is `0 errors, 0 warnings`.

**Acceptance**: Scenario 14 of section 17 of `docs/design.md`, *Bug*, on a repository of its own, the one that the preamble of REQ-EXM-007 gives, as the build's scope in `scripts/build-v1.sh` names it. One script per part, `testdata/scripts/acceptance-14-<part>.txtar`, whose first two lines are `# Acceptance: 14. Bug` and `# <what the part leaves out or says>: <part>`, each comparing `check --base=main --format json` with a `want.json` in its archive, expanded with the commit's id: `no-record`, `no-cause`, `no-changed-spec`, `all-three`, `the-spec-was-right`, `the-trailer-on-another-commit` (T090–T095).

**The active requirements this build changes** are REQ-CFG-022, REQ-CFG-035, REQ-OUT-001, REQ-OUT-002, REQ-OUT-005, REQ-FXT-005, REQ-FXT-007 and REQ-FXT-008. The design commit d5246e6 added *The key kept for known violations* to REQ-CFG-022, *An exempted violation* to REQ-OUT-001, *An exempted violation as data* to REQ-OUT-002, and *Expected without its exemption*, *A malformed trailer* and *CRLF and a byte-order mark* to REQ-FXT-005, each of which gets a new test; it changed *Rules that no waiver covers* of REQ-CFG-035, *Every built-in check is explained* and *Every diagnostic has a hint* of REQ-OUT-005, *A trailer that no rule opts in to* of REQ-FXT-005 and *The library* of REQ-FXT-008, whose tests change; and it renamed *A preset with diff rules* to *A preset with an exempted fixture* (REQ-FXT-005) and *Pass, fail and skip as data* to *Pass and fail as data* (REQ-FXT-007), whose scripts are renamed and changed. Every other scenario of these requirements is unchanged: its script or Go test must still pass, the scripts that compare the JSON of diagnostics with `"suppressed": null, "exemptions": null` added (T003).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and only there: reading the commits of the change, reading trailers, what makes a trailer malformed and its diagnostic, the form of `--trailer` and the refusal of misused options, a commit compared with its parent, the lines of a merge, what caused a violation, the exemption by named nodes, the exemption by commits, applying exemptions as info, the text ` Exempted: `, the key kept for known violations, the waiver refused for `exemption.malformed`, and the pairing of `suppressed: exempted` in a fixture are each a function of their own with their own tag, so that a later build that wires in more (known violations and their reset, `context`) adds functions and calls without touching an earlier requirement. Code that only wires parts together gets no tag:

- the data types and fields of data-model.md: `repo.Commit`, `trailer.Trailer`, `diag.Exemption`, `Diagnostic.Suppressed` and `Exemptions`, the type `rules.Exemptions`, `options.trailers` and `noExemptions`, the new fields of `baseArg`;
- `rules.ReadExemptions` where it only calls `repo.ChangeCommits`, `trailer.Read` and the malformed diagnostics; the calls of `ReadExemptions` and `Apply` from `checkRepo`; the `if` that skips both with `--no-exemptions`; passing the options from `runCheck`; `pack test` passing none;
- the writers of `diag` that only render a field that a tagged function filled;
- the tests and their fixtures.

The one exception the plan names: REQ-EXM-007 has no code of its own, since it holds when the rules of `starter-cli` and exemptions run together; it is tagged with REQ-EXM-005 on `(*Exemptions).Apply` (T096), and AGENTS.md says so (T101). The tags that already exist stay where they are, also when the tagged function now does more: `REQ-CFG-022` in `internal/config/rules.go`, `REQ-CFG-035` in `internal/gate/gate.go`, `REQ-OUT-001` in `internal/diag/report.go`, `REQ-OUT-002` and `REQ-FXT-007` in `internal/diag/json.go`, `REQ-OUT-005` in `internal/diag/checks.go`, `REQ-FXT-005` in `internal/fixtures/find.go` and `internal/config/severities.go`, `REQ-FXT-008` on `TestFixturesOfTheLibrary`.

**This repository's own change** (research R10): the profile raises `starter-cli/change-recorded` and `starter-cli/references-updated` to errors, and this build's change is checked against `bondstone-v01`, so its own diff rules judge it. No task edits a line inside a region tagged for a capability that spec.md does not list under `modifies` (CAP-rules, CAP-history, CAP-code, CAP-documents, CAP-components, CAP-adapters) or for a command it does not list under `delivers-commands` (CMD-explain, CMD-packs, CMD-update, CMD-profile-check): new code goes into new files (`internal/trailer/trailer.go`, `internal/repo/commits.go`, `internal/history/step.go`, `internal/code/merge.go`, `internal/rules/exempt.go`), and the functions of those regions are called, not changed. In particular: nothing in `internal/rules/diff.go`, `select.go`, `hints.go`, `internal/history/` but the new `step.go`, `internal/code/` but the new `merge.go`, `internal/repo/` but the new `commits.go`; in `internal/cli/check.go` nothing in `readBase` (REQ-HIS-004) or the block tagged `REQ-OUT-004`; in `internal/cli/command.go` nothing in the regions tagged `REQ-CFG-038`, `REQ-HIS-001`, `REQ-CFG-001` or `REQ-OUT-003`; in `internal/diag/report.go` and `json.go` nothing in the regions tagged `REQ-HIS-001`, `REQ-DOC-001`, `CMD-packs` or `REQ-CMP-008`. The two exceptions the user agreed to on 2026-12-10: the call of `checkRepo` in `runCheck`, inside the region tagged `REQ-DOC-001` (T005), and `TestCheckWithinSeconds`, tagged `REQ-HIS-013` (T098); the commit that holds them carries `Spec-Impact: [CAP-documents, CAP-history] <reason>`, and until it exists the check of this repository is given that trailer with `--trailer` (T104). Should a task need another such edit, it also updates that document in this change and adds it to `modifies` or `delivers-commands` of spec.md, never a severity, a waiver or a trailer the user has not agreed to.

**Organization**: One phase per user story of spec.md, then Polish and Documents. Exemptions are observed only through the scenarios: a script of US1 that gives `--trailer` passes once US5 is done, and each checkpoint says what passes then.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US7)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, `library/`, whose manifests and templates this build is not expected to change, and `example/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The data types of data-model.md, unused yet. Nothing gets a tag, and no behaviour changes: `go test ./...` passes as before.

- [X] T001 Add the data types of data-model.md, unused yet: `Suppressed string` and `Exemptions []Exemption` on `diag.Diagnostic`, and the type `diag.Exemption` with `Commit`, `Trailer`, `Nodes` and `Reason`, in `internal/diag/diag.go` (data-model.md `Diagnostic.Suppressed`, `Diagnostic.Exemptions`, `Exemption`); the type `repo.Commit` with `ID`, `Parents` and `Message` in the new file `internal/repo/commits.go` (data-model.md `Commit`); the new package `internal/trailer` with the type `Trailer` (data-model.md `Trailer`); in the new file `internal/rules/exempt.go`, the type `Exemptions`, `ReadExemptions(r, m, g, tagged, change, base, given)` returning an empty `*Exemptions` and no diagnostic, and `(*Exemptions).Apply` returning the diagnostics unchanged; `trailers []string` and `noExemptions bool` on `options` and on `baseArg` in `internal/cli/`. `go build ./...` and `go test ./...` pass

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The JSON output has `suppressed` and `exemptions`, the harness gives a commit's short id, and `check --base` reads exemptions and applies them after the gate, so that every story only fills in a function.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T002 In `internal/diag/json.go`, write `"suppressed"` and `"exemptions"` after `"files"` in every diagnostic, in the function already tagged `REQ-OUT-002`: `suppressed` `null` or `"exempted"`, `exemptions` `null` or a list of `{"commit", "trailer", "nodes", "reason"}`, `commit` `null` when empty and `nodes` always a list (data-model.md `Exemption.Commit`, `Exemption.Nodes`; contracts/commands.md *JSON*); and the same two fields in each `unexpected` entry of `pack test`, in the function already tagged `REQ-FXT-007`. Edit no line of the regions tagged `REQ-HIS-001` or `REQ-DOC-001`
- [X] T003 Add `"suppressed": null, "exemptions": null` after `"files"` to every diagnostic of the JSON that the scripts compare: the scripts of `testdata/scripts/` whose archive holds `"files"` (`grep -l '"files"' testdata/scripts/*.txtar`), `want.json` of the acceptance scripts included, and every `unexpected` entry of `pack test` that a script compares. `go test ./cmd/bondstone` passes as before (depends on T002)
- [X] T004 [P] In `cmd/bondstone/script_test.go`, let `cmdRev` also set `<NAME>_SHORT` to the first 12 digits of the id it sets, and say so in its comment (research R12)
- [X] T005 In `checkRepo` of `internal/cli/check.go`, with a base and without `base.noExemptions`, after `rules.Diff`, call `rules.ReadExemptions(r, m, g, tagged, change, from.Commit, base.trailers)`, stop with its environment error, append its diagnostics to what goes through `gate.Apply`, and call `Apply` of the result on the gated diagnostics (research R4, data-model.md `cli`); in `runCheck`, pass `e.opts.trailers` and `e.opts.noExemptions` in `baseArg`. Wiring, no tag. The call in `runCheck` lies in the region tagged `REQ-DOC-001`: this is one of the two edits the user agreed to exempt (see *This repository's own change*); edit nothing else there, and nothing of `readBase` or the block tagged `REQ-OUT-004`. `go test ./...` passes as before (depends on T001)

**Checkpoint**: Foundation ready. A diagnostic can be exempted, and is written with `suppressed` and `exemptions`.

---

## Phase 3: User Story 1 - Exempt a change that only commits with a trailer made (Priority: P1) 🎯 MVP

**Goal**: `check --base` reads the commits of the change and their trailers from git objects alone, compares each commit with its parent, exempts a violation when every commit that caused it carries a trailer without nodes, and lists it as info with its trailers and commits, in text and JSON.

**Independent Test**: The scripts of REQ-EXM-001, 004 and 005, *An exempted violation* of REQ-OUT-001 and *An exempted violation as data* of REQ-OUT-002 pass, but *Work not committed* of REQ-EXM-004, which waits for US5; the unit tests of `trailer.Read`, `repo.ChangeCommits` and `code.MergeTouched` pass.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [X] T006 [P] [US1] Write `testdata/scripts/req-exm-001-a-trailer-in-the-last-paragraph.txtar` for *A trailer in the last paragraph* of REQ-EXM-001: on the repository of REQ-EXM-001, a commit on `work` renaming a local variable of `create_habit` with the message `Rename a variable`, a blank line and `Spec-Impact: none (rename of a local variable)`; `check --base=main` lists `starter/living-specs-updated` on `CAP-habits` as info with ` Exempted: Spec-Impact: none (rename of a local variable) (commit $C_SHORT)`, `0 errors, 0 warnings`, exit status 0
- [X] T007 [P] [US1] Write `testdata/scripts/req-exm-001-no-trailer.txtar` for *No trailer* of REQ-EXM-001: three copies of that change with the messages `Spec-Impact: none` alone; `Rename a variable`, blank, `Spec-Impact: none`, blank, `More text.`; and `Rename a variable`, blank, `Reviewed-By: kim`; each reports `starter/living-specs-updated` on `CAP-habits` as an error, exit status 1
- [X] T008 [P] [US1] Write `testdata/scripts/req-exm-001-any-case-and-a-value-on-two-lines.txtar` for *Any case, and a value on two lines* of REQ-EXM-001: last paragraph `spec-impact: none, since only a local` and `  variable was renamed`; with `--format json` the rule is exempted with `reason` `"none, since only a local variable was renamed"` and `trailer` `"spec-impact: none, since only a local variable was renamed"`
- [X] T009 [P] [US1] Write `testdata/scripts/req-exm-001-only-the-commits-of-the-change.txtar` for *Only the commits of the change* of REQ-EXM-001: the base commit on `main` with the message `Start`, blank, `Spec-Impact: none`; a commit on `work` editing `create_habit` with the message `Edit`; a later commit on `main`, after `work` left it, with `Spec-Impact: none` in its last paragraph; `check --base=main` on `work` reports `starter/living-specs-updated` on `CAP-habits` as an error
- [X] T010 [P] [US1] Write `testdata/scripts/req-exm-001-a-key-that-only-an-ignored-rule-names.txtar` for *A key that only an ignored rule names* of REQ-EXM-001: `severities: {starter/living-specs-updated: ignore}` and a commit editing `create_habit` with the last paragraph `Spec-Impact: [] rename`; `check --base=main` reports nothing (no `exemption.malformed` either), exit status 0
- [X] T011 [P] [US1] Write `testdata/scripts/req-exm-001-crlf-and-a-byte-order-mark-in-the-message.txtar` for *CRLF and a byte-order mark in the message* of REQ-EXM-001: the change of T006 in two repositories, one committed with `-m`, one with `git commit --cleanup=verbatim -F msg`, where `msg` went through `crlf` and `bom`; the outputs of `check --base=main --format json`, each commit's id replaced, are identical (`cmp`)
- [X] T012 [P] [US1] Write `testdata/scripts/req-exm-001-a-replace-ref.txtar` for *A replace ref* of REQ-EXM-001: the copy of *No trailer* with `Reviewed-By: kim`, and a replace ref made with `git replace <commit> <other>`, where `<other>` is a commit of the same tree and parent with the message of T006 (made with `git commit-tree`); `git log -1 --format=%B` shows the trailer, and `check --base=main` reports `starter/living-specs-updated` on `CAP-habits` as an error
- [X] T013 [P] [US1] Write `testdata/scripts/req-exm-004-every-commit-with-a-trailer.txtar` for *Every commit with a trailer* of REQ-EXM-004: two commits on `work`, `create_habit` with `Spec-Impact: none (rename)`, then `log_completion` with `Spec-Impact: none (reformat)`; with `--format json`, the rule on `CAP-habits` is info with both exemptions, the first commit's first, each `commit` its full id (`rev`, `expand`); exit status 0
- [X] T014 [P] [US1] Write `testdata/scripts/req-exm-004-one-commit-without.txtar` for *One commit without* of REQ-EXM-004: the same two commits, the second without a trailer; the rule on `CAP-habits` as an error, exit status 1
- [X] T015 [P] [US1] Write `testdata/scripts/req-exm-004-a-commit-that-traces-to-nothing.txtar` for *A commit that traces to nothing* of REQ-EXM-004: a first commit editing only `_normalise`, without a trailer, a second editing `create_habit` with `Spec-Impact: none (rename)`; the rule as info, exempted by the second commit's trailer only, exit status 0
- [X] T016 [P] [US1] Write `testdata/scripts/req-exm-004-line-endings-only.txtar` for *Line endings only* of REQ-EXM-004: a first commit writing `src/habits.py` through `crlf` and `bom` only, without a trailer, a second editing `create_habit` with `Spec-Impact: none (rename)`; the rule as info, exit status 0
- [X] T017 [P] [US1] Write `testdata/scripts/req-exm-004-the-change-as-a-whole.txtar` for *The change as a whole* of REQ-EXM-004: on the repository of *A waiver on the change as a whole* without the waiver, a commit editing `create_habit` and `CAP-habits`, no change record, with `Spec-Impact: none (rename)`, and a copy with a second commit adding `src/streaks.py` without a trailer; with `--format json`, the first lists `starter-cli/change-recorded` as info at `change`; the second as a warning with `files` `["src/habits.py", "src/streaks.py"]`
- [X] T018 [P] [US1] Write `testdata/scripts/req-exm-004-a-changed-node-that-names-another.txtar` for *A changed node that names another* of REQ-EXM-004: on the repository of REQ-EXM-003, a commit making `BUG-001` fixed with `Spec-Impact: none (the scenario Done today covers it)`, and a copy with a second commit correcting a word in the body of `BUG-001` without a trailer; the first lists `bug-capability/scenario-added` on `REQ-HAB-002` as info, the second reports it as an error
- [X] T019 [P] [US1] Write `testdata/scripts/req-exm-004-work-not-committed.txtar` for *Work not committed* of REQ-EXM-004: a commit editing `create_habit` with `Spec-Impact: none (rename)`, and an uncommitted edit of `log_completion`; `check --base=main` reports the rule on `CAP-habits` as an error; with `--trailer "Spec-Impact: none (reformat)"` it lists it as info, exempted by the commit's trailer and by the given one, `(next commit)` last (passes once US5 is done)
- [X] T020 [P] [US1] Write `testdata/scripts/req-exm-004-a-clean-merge.txtar` for *A clean merge* of REQ-EXM-004: a branch `side` from `main` editing `log_completion` with `Spec-Impact: none (reformat)`; on `work` a commit editing `create_habit` with `Spec-Impact: none (rename)`, then `git merge -q --no-ff side -m Merge`; `check --base=main` on `work` lists the rule as info, exempted by both trailers, exit status 0
- [X] T021 [P] [US1] Write `testdata/scripts/req-exm-004-a-resolved-conflict.txtar` for *A resolved conflict* of REQ-EXM-004: `side` and `work` each change the same line of `create_habit` their own way, each with `Spec-Impact: none (rename)`; `git merge side` on `work` stops (`! exec git merge …`), the line is resolved to one neither had, and the merge committed with the message `Merge` (`git commit -q -F`); a copy whose merge message ends with `Spec-Impact: none (rename)`; the first reports the rule as an error, the second lists it as info
- [X] T022 [P] [US1] Write `testdata/scripts/req-exm-005-info-also-when-strict.txtar` for *Info, also when strict* of REQ-EXM-005: the repository of T006; `check --base=main --strict --format json` has the rule with `severity` `"info"`, `summary` `{"errors": 0, "warnings": 0, "infos": 1}`, `outcome` `"ok"`, exit status 0
- [X] T023 [P] [US1] Write `testdata/scripts/req-exm-005-a-warning-exempted.txtar` for *A warning exempted* of REQ-EXM-005: the first repository of T017; `check --base=main` lists `starter-cli/change-recorded` as info, and the summary is `0 errors, 0 warnings`
- [X] T024 [P] [US1] Write `testdata/scripts/req-exm-005-a-waiver-first.txtar` for *A waiver first* of REQ-EXM-005: the repository of T006 with a waiver of `starter/living-specs-updated` on `CAP-habits` until 2027-06-30; `check --base=main --date 2027-01-01` reports nothing, neither the rule nor `waiver.unused`, exit status 0
- [X] T025 [P] [US1] Write `testdata/scripts/req-out-001-an-exempted-violation.txtar` for *An exempted violation* of REQ-OUT-001: the repository of T013; `check --base=main` writes exactly the line of the scenario, `docs/capabilities/CAP-habits.md: info starter/living-specs-updated: CAP-habits is traced from code that changed in src/habits.py, and did not change Exempted: Spec-Impact: none (rename) (commit $FIRST_SHORT); Spec-Impact: none (reformat) (commit $SECOND_SHORT) Hint: ` and the rule's hint, then `0 errors, 0 warnings`
- [X] T026 [P] [US1] Write `testdata/scripts/req-out-002-an-exempted-violation-as-data.txtar` for *An exempted violation as data* of REQ-OUT-002: the repository of T025; `check --base=main --format json` compared with an expanded `want.json`: the rule with `severity` `"info"`, `suppressed` `"exempted"` and the two exemptions of the scenario, `summary` `{"errors": 0, "warnings": 0, "infos": 1}`
- [X] T027 [P] [US1] Write unit tests in `internal/trailer/trailer_test.go` for `Read`: only the last paragraph counts, and not when it is the first; a paragraph ends at a line that is empty or holds only spaces and tabs, blank lines at the end dropped; the key in any case, followed by `:` and a space or the end of the line; a continuation line starting with a space or a tab joined with one space after both are trimmed; a key not among `keys` is not read; `Nodes` and `Reason` of `[A, B] why`, of `none (x)` and of `Key:` (data-model.md `Trailer.Value`, `Trailer.Written`, `Trailer.Nodes`, `Trailer.Reason`, `Trailer.UTF8`)
- [X] T028 [P] [US1] Write unit tests in `internal/repo/commits_test.go` for `ChangeCommits` on repositories the test builds with git: the commits HEAD reaches and the base does not, a commit before those that descend from it and otherwise by id, a merge's parents in the order of the object; a replace ref changes nothing; a message stored with CRLF and a byte-order mark is read as LF without it (data-model.md `Commit.Message`, `Commit.Parents`); the id of HEAD
- [X] T029 [P] [US1] Write unit tests in `internal/code/merge_test.go` for `MergeTouched`, their code files under `internal/code/testdata/merge/` so that no tag text stands in a Go file (AGENTS.md *Tag text*): a clean merge of two edits under different tags touches nothing, also two under one tag; a resolved conflict touches the tag of its line; a removal at the same place against both parents touches its tag; a parent without the file counts as empty; ids sorted, each once

### Implementation for User Story 1

- [X] T030 [US1] Write `trailer.Read(message string, keys []string) []Trailer` in `internal/trailer/trailer.go`, tagged `// bondstone: REQ-EXM-001` (research R2): paragraphs, the last one when it is not the first, keys compared with `strings.EqualFold`, continuation lines; each `Trailer` with `Key` and `Value` as written, `Written` (`<key>: <value>`, or `<key>:` when empty), `Nodes` (the ids in brackets, trimmed, empty without them), `Reason` (the rest after the brackets, or the whole value, trimmed) and `UTF8` (data-model.md `Trailer.*`) (depends on T027)
- [X] T031 [US1] Write `repo.ChangeCommits(root, base string) (head string, commits []Commit, *diag.EnvError)` in `internal/repo/commits.go`, tagged `// bondstone: REQ-EXM-001` (research R1): `git --no-replace-objects rev-list HEAD ^<base>`, each commit object read through the `cat-file --batch` process `repo` already runs, its `parent` headers and its message after the first empty line, a byte-order mark at its start dropped and CRLF read as LF (data-model.md `Commit.Message`); ordered by Kahn's algorithm, the smallest id first among those ready; HEAD's id from `rev-parse --verify` as `FindBase` gets it. Edit no other file of `internal/repo/` (depends on T028)
- [X] T032 [US1] In `internal/rules/exempt.go`, make `ReadExemptions` read the commits (`repo.ChangeCommits`) and each one's trailers with the keys of `m.ExemptKeys()`, and keep the model, the graph, the whole change, the tags and the commits in order (data-model.md `Exemptions`); wiring, no tag. In `internal/config/severities.go`, add `REQ-EXM-001` to the tag of `ExemptKeys`, `// bondstone: REQ-EXM-001, REQ-FXT-005`, since it gives the keys of the rules in use not at `ignore`; edit nothing of the regions tagged `REQ-CFG-033` or `REQ-CFG-034` (depends on T030, T031)
- [X] T033 [P] [US1] Write `history.Step(whole *Change, head, parent *repo.Repo) *Change` in the new file `internal/history/step.go`, tagged `// bondstone: REQ-EXM-004` (research R6, data-model.md `history`): `Files` from the existing comparison of files between `parent` and `head`, `HeadRepo` and `BaseRepo` set to them, the graphs and node kinds of `whole`. Edit no other file of `internal/history/`
- [X] T034 [P] [US1] Write `code.MergeTouched(parents []*File, merge *File) []string` in the new file `internal/code/merge.go`, tagged `// bondstone: REQ-EXM-004` (research R7): against each parent, `diffLines` gives the lines the merge adds and where it removes; an added line counts when added against every parent, through the merge's regions; a removal when at the same place against every parent, through each parent's regions; a missing parent is an empty `File`; sorted, each id once. Edit no other file of `internal/code/` (depends on T029)
- [X] T035 [US1] In `internal/rules/exempt.go`, write the steps and what caused a violation, functions of their own tagged `// bondstone: REQ-EXM-004` (research R5, R6): steps built lazily, only when a diagnostic of a rule with an `exempt` key has a well-formed trailer of that key without nodes; a commit with one parent is a `history.Step` against it, a merge one against each parent and counts only for what differs from every parent (`MergeTouched` for lines), the work not committed a step against HEAD carrying the given trailers; commit trees opened with `repo.AtCommit` once each and closed by `Apply`. Causes: no node, the steps that added, modified or deleted one of its `Files`; a `traced` rule, the steps whose own changes trace to the node's document, through the evaluator's existing `isCode`, `touched`, `tracedNodes` and `tracedDocument`; a `linked` rule, the steps that changed a node the requirement takes and that names the node, through `documents.Check` of the commit and its parent (cached by id), `history.Changes` and the evaluator's `seen`, `match` and `namedBy`; both kinds, the union. Call those functions; edit none (depends on T032, T033, T034)
- [X] T036 [US1] In `internal/rules/exempt.go`, write `(*Exemptions).Apply`, tagged `// bondstone: REQ-EXM-005` (research R4): on the gated diagnostics, for each of a diff rule whose `Exempt` key has a trailer, exempt it by commits when every step that caused it carries a well-formed trailer of that key without nodes, and at least one did, in a function of its own tagged `// bondstone: REQ-EXM-004`; an exempted diagnostic gets `info`, `Suppressed` `"exempted"` and `Exemptions` in the order of the commits, the given ones last, each once, `Nodes` never nil (data-model.md `Diagnostic.Suppressed`, `Exemption.Commit`, `Exemption.Nodes`); every other diagnostic left as it is; close the commits' repositories (depends on T035)
- [X] T037 [US1] In `internal/diag/report.go`, in the function already tagged `REQ-OUT-001` that writes a diagnostic's line, write ` Exempted: ` and each exemption's trailer with ` (commit <12 digits>)` or ` (next commit)`, separated by `; `, between the message and ` Hint: ` (contracts/diagnostics.md *An exempted violation*); check that the summary counts an info in neither errors nor warnings and that `--strict` fails nothing for it; edit no line of the regions tagged `REQ-HIS-001`, `REQ-DOC-001`, `CMD-packs` or `REQ-CMP-008`
- [X] T038 [US1] Run `go test ./internal/trailer/... ./internal/repo/... ./internal/code/... ./internal/history/... ./internal/rules/... ./internal/diag/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-exm-00[145]|req-out-00[12])-'`: all pass but T019, which waits for US5; then `go test ./...` passes but that (depends on T030–T037)
- [X] T129 [US1] Found by the audit of the build: trace a step only through its code files that set the rule off, as REQ-RUL-029 traces the change, so that a commit that changed only code the rule ignores is no cause of its violation. Add the scenario *Only what sets the rule off* to REQ-EXM-004 in `docs/capabilities/CAP-exemptions.md` and write `testdata/scripts/req-exm-004-only-what-sets-the-rule-off.txtar`; see it fail, then, in `internal/rules/exempt.go`, give `tracesTo` the rule and the files of the step that its code and path triggers take, and the documents of the changed nodes that its node triggers take, tagged `// bondstone: REQ-EXM-004`

**Checkpoint**: A rename committed with `Spec-Impact: none (…)` passes, listed as info; a trailer on one commit never covers what another changed.

---

## Phase 4: User Story 2 - Exempt the nodes that a trailer names (Priority: P2)

**Goal**: A trailer with ids in brackets exempts the violations on those nodes, or on items of a document it names, for the whole change.

**Independent Test**: The scripts of REQ-EXM-003 pass.

### Tests for User Story 2

- [X] T039 [P] [US2] Write `testdata/scripts/req-exm-003-a-named-requirement.txtar` for *A named requirement* of REQ-EXM-003: on the repository of REQ-EXM-003, the change committed with `Spec-Impact: [REQ-HAB-002] the scenario Done today covers it`; `bug-capability/scenario-added` on `REQ-HAB-002` as info, no error and no warning, exit status 0
- [X] T040 [P] [US2] Write `testdata/scripts/req-exm-003-a-document-covers-its-items-an-item-not-its-document.txtar` for *A document covers its items, an item not its document* of REQ-EXM-003: that change also editing `log_completion`, once with `Spec-Impact: [CAP-habits] the scenario Done today covers it`, once with `Spec-Impact: [REQ-HAB-002] …`; the first lists `bug-capability/scenario-added` on `REQ-HAB-002` and `starter/living-specs-updated` on `CAP-habits` as info, exit status 0; the second lists the first as info and the second as an error, exit status 1
- [X] T041 [P] [US2] Write `testdata/scripts/req-exm-003-for-the-whole-change.txtar` for *For the whole change* of REQ-EXM-003: on the repository of REQ-EXM-001, a first commit editing `create_habit` with `Spec-Impact: [CAP-habits] renames only`, a second editing `log_completion` without a trailer; the rule on `CAP-habits` as info, exempted by the first commit's trailer, exit status 0
- [X] T042 [P] [US2] Write `testdata/scripts/req-exm-003-not-on-the-change-as-a-whole.txtar` for *Not on the change as a whole* of REQ-EXM-003: on the repository of *A waiver on the change as a whole* without the waiver, a change to `create_habit` and `CAP-habits` without a change record, committed with `Spec-Impact: [CAP-habits] rename`; `starter-cli/change-recorded` as a warning at `change`, not as info
- [X] T043 [P] [US2] Write `testdata/scripts/req-exm-003-only-a-rule-that-opts-in.txtar` for *Only a rule that opts in* of REQ-EXM-003: on the repository of REQ-EXM-001, the profile rule `specs-touched` (`kind: diff`, `on: {code: true}`, `require: {traced: {type: capability}}`, no `exempt`) and a commit editing `create_habit` with `Spec-Impact: [CAP-habits] rename`; `starter/living-specs-updated` on `CAP-habits` as info, `profile/specs-touched` on `CAP-habits` as an error

### Implementation for User Story 2

- [X] T044 [US2] In `internal/rules/exempt.go`, write the exemption by named nodes, a function of its own tagged `// bondstone: REQ-EXM-003` (research R4): every well-formed trailer of the rule's key, of any commit or given, whose `Nodes` hold the diagnostic's node, or the document of its item (`g.ByID`), exempts it; never one on the change as a whole, nor one on a document when only an item of it is named. `Apply` calls it first, and the commits (T036) only when no named trailer exempted the diagnostic; the exemptions of both, when both hold, in the order of their commits (depends on T036)
- [X] T045 [US2] Run `go test ./cmd/bondstone -run 'TestScripts/req-exm-003-'`: all pass; then `go test ./...` passes but T019 (depends on T044)

**Checkpoint**: One trailer naming nodes exempts them for a branch of many commits.

---

## Phase 5: User Story 3 - Make a wrong trailer loud (Priority: P3)

**Goal**: A malformed trailer is the error `exemption.malformed`, on the change, exempting nothing, explained and listed by the tool, and no waiver covers it.

**Independent Test**: The scripts of REQ-EXM-002 and of *Rules that no waiver covers* of REQ-CFG-035, `TestEveryCheckIsExplained` and `TestEveryDiagnosticHasAHint` pass.

### Tests for User Story 3

- [X] T046 [P] [US3] Write `testdata/scripts/req-exm-002-malformed-trailers.txtar` for *Malformed trailers* of REQ-EXM-002: a commit editing `create_habit` whose last paragraph holds the six lines of the scenario; `check --base=main` reports six `exemption.malformed` errors at `change`, each with the messages of contracts/diagnostics.md *Message* naming `$C_SHORT`, and `starter/living-specs-updated` on `CAP-habits` as an error; exit status 1
- [X] T047 [P] [US3] Write `testdata/scripts/req-exm-002-as-data.txtar` for *As data* of REQ-EXM-002: last paragraph `Spec-Impact: [] rename`; with `--format json` the diagnostic of `exemption.malformed` has `file`, `line`, `column`, `node`, `files`, `suppressed` and `exemptions` `null`, `detail` `"Spec-Impact: [] rename"`, a `message` holding `$C_SHORT` and the `hint` of contracts/diagnostics.md
- [X] T048 [P] [US3] Write `testdata/scripts/req-exm-002-whether-or-not-a-rule-needs-it.txtar` for *Whether or not a rule needs it* of REQ-EXM-002: a commit editing only `_normalise` with `Spec-Impact: [] tidy`; only `exemption.malformed`, exit status 1
- [X] T049 [P] [US3] Write `testdata/scripts/req-exm-002-not-utf-8.txtar` for *Not UTF-8* of REQ-EXM-002: a message file whose last paragraph is `Spec-Impact: none (café)`, made Latin-1 with `latin1`, committed with `--cleanup=verbatim -F`; `exemption.malformed` saying `is not UTF-8`, the trailer written with U+FFFD, and the rule on `CAP-habits` as an error
- [X] T050 [P] [US3] Write `testdata/scripts/req-exm-002-corrected.txtar` for *Corrected* of REQ-EXM-002: the repository of T047, then `git commit --amend -q -m 'Rename a variable' -m 'Spec-Impact: none (rename of a local variable)'`; no error and no warning, exit status 0
- [X] T051 [P] [US3] Change `testdata/scripts/req-cfg-035-rules-that-no-waiver-covers.txtar` to the changed scenario *Rules that no waiver covers* of REQ-CFG-035: a fifth waiver, of `exemption.malformed` with `all: true`, an `until` and a `reason`; five `waiver.invalid` errors, the fifth with the message of contracts/diagnostics.md *Configuration and waivers*
- [X] T052 [P] [US3] In `internal/diag/checks_test.go`, make `TestEveryCheckIsExplained` hold the changed scenario *Every built-in check is explained* of REQ-OUT-005: `exemption.malformed` among the checks with `error`, not marked as varying, and its explanation saying that it runs only in a check against a base
- [X] T053 [P] [US3] In `cmd/bondstone/hints_test.go`, make `TestEveryDiagnosticHasAHint` hold the changed scenario *Every diagnostic has a hint* of REQ-OUT-005: add `req-exm-*.txtar` to its patterns, and update its comment
- [X] T054 [P] [US3] Write unit tests in `internal/trailer/trailer_test.go` for `Problems`: each row of contracts/diagnostics.md *Message*, in its order, a `[` without `]` and a value not UTF-8 each judged alone, an unknown id once per id, and none for `none (x)` and `[A] why`

### Implementation for User Story 3

- [X] T055 [US3] Write `trailer.Problems(t Trailer, isNode func(string) bool) []string` in `internal/trailer/trailer.go`, tagged `// bondstone: REQ-EXM-002` (research R3, data-model.md `Trailer`): the problems of contracts/diagnostics.md *Message* in their order (depends on T054)
- [X] T056 [US3] In `internal/diag/checks.go`, add `ExemptionMalformed = "exemption.malformed"` and its entry in `Checks`, default `error`, with *Fires*, *Why* and *Fix* of contracts/diagnostics.md *Explanation*, in the regions already tagged `REQ-OUT-005` (data-model.md `ExemptionMalformed`); `rules` and `explain` read it unchanged
- [X] T057 [US3] In `internal/rules/exempt.go`, write the malformed diagnostics, a function of its own tagged `// bondstone: REQ-EXM-002`, called by `ReadExemptions` for every trailer read and every given one: one `exemption.malformed` per trailer with problems, at the zero place, no node, no files, `Detail` the trailer as written, the message and hint of contracts/diagnostics.md (12 digits of the commit, or `given with --trailer`; problems joined as a sentence; bytes not UTF-8 as U+FFFD in message and detail), ids judged against `g.IDs()`; a malformed trailer exempts nothing in T036 and T044 (depends on T055, T056)
- [X] T058 [US3] In `internal/gate/gate.go`, in `judge`, already tagged `REQ-CFG-035`, refuse a waiver of `exemption.malformed` with the message of contracts/diagnostics.md *Configuration and waivers*; if `internal/config/waivers.go` also lists the checks no waiver covers, add it there in the function already tagged `REQ-CFG-035`
- [X] T059 [US3] Run `go test ./internal/trailer/... ./internal/diag/... ./internal/gate/...`, `go test ./cmd/bondstone -run 'TestScripts/(req-exm-00[12]|req-cfg-035)-|TestEveryDiagnosticHasAHint'`: all pass; then `go test ./...` passes but T019 (depends on T055–T058)

**Checkpoint**: A typo in a trailer is an error that names its commit and says how to reword it.

---

## Phase 6: User Story 4 - Keep the key of known violations apart (Priority: P4)

**Goal**: No diff rule may opt in to `Known-Violations-Reset`.

**Independent Test**: The scripts of REQ-CFG-022 pass, the new and the existing ones.

### Tests for User Story 4

- [X] T060 [P] [US4] Write `testdata/scripts/req-cfg-022-the-key-kept-for-known-violations.txtar` for *The key kept for known violations* of REQ-CFG-022: three profile diff rules with `exempt: Known-Violations-Reset`, `exempt: known-violations-reset` and `exempt: Spec-Impact`; `profile check` reports two `config.invalid` errors at the first two values with the message of contracts/diagnostics.md, nothing about the third, exit status 2

### Implementation for User Story 4

- [X] T061 [US4] In `internal/config/rules.go`, in `rule`, already tagged `REQ-CFG-022`, report an `exempt` equal to `Known-Violations-Reset` under `strings.EqualFold` as `config.invalid` at the value, with the message of contracts/diagnostics.md and the hint of invalid rules (research R9)
- [X] T062 [US4] Run `go test ./internal/config/...`, `go test ./cmd/bondstone -run 'TestScripts/req-cfg-022-'` and `bondstone profile check` on this repository and on a copy of the example: all pass, and no rule of `library/` is refused (depends on T061)

**Checkpoint**: A trailer for a refactoring can never reset known violations.

---

## Phase 7: User Story 5 - Give the trailer of the next commit, or ignore exemptions (Priority: P5)

**Goal**: `check --base` takes `--trailer` for the work not committed and `--no-exemptions` for an audit; their misuse is a command line that cannot be parsed.

**Independent Test**: The scripts of REQ-EXM-006 and *Work not committed* of REQ-EXM-004 pass.

### Tests for User Story 5

- [X] T063 [P] [US5] Write `testdata/scripts/req-exm-006-the-trailer-of-the-next-commit.txtar` for *The trailer of the next commit* of REQ-EXM-006: the repository of REQ-EXM-001 on `main` with `create_habit` edited and not committed; `check --base=HEAD --format json` has the rule as an error; with `--trailer "Spec-Impact: none (rename)"` as info with one exemption, `commit` `null`, `trailer` `"Spec-Impact: none (rename)"`, exit status 0
- [X] T064 [P] [US5] Write `testdata/scripts/req-exm-006-a-malformed-trailer-given.txtar` for *A malformed trailer given* of REQ-EXM-006: `check --base=HEAD --trailer "Spec-Impact: []"` reports `exemption.malformed` at `change` with the message `the trailer "Spec-Impact: []" given with --trailer names no node in its brackets and has no reason`, and the rule as an error
- [X] T065 [P] [US5] Write `testdata/scripts/req-exm-006-ignore-exemptions.txtar` for *Ignore exemptions* of REQ-EXM-006: the repository of T006 whose last paragraph also holds `Spec-Impact: [] rename`; `check --base=main --no-exemptions` reports the rule as an error, no `exemption.malformed`, exit status 1
- [X] T066 [P] [US5] Write `testdata/scripts/req-exm-006-command-lines-that-cannot-be-parsed.txtar` for *Command lines that cannot be parsed* of REQ-EXM-006: the four command lines of the scenario; each writes `bondstone: <message>` of contracts/commands.md and the hint of `check` to standard error, nothing to standard output, exit status 3
- [X] T067 [P] [US5] Write unit tests in `internal/trailer/trailer_test.go` for `Given`: `Spec-Impact: none`, `Spec-Impact:` and `X-1: y` accepted; `none`, `Spec-Impact:none`, `1x: y` and `: y` refused; a value given is judged by `Problems` as a commit's

### Implementation for User Story 5

- [X] T068 [US5] Write `trailer.Given(s string) (Trailer, bool)` in `internal/trailer/trailer.go`, tagged `// bondstone: REQ-EXM-006` (research R2): `<key>:` followed by a space or the end, a key of letters, digits and `-` starting with a letter; the `Trailer` as `Read` builds it (depends on T067)
- [X] T069 [US5] In `internal/cli/command.go`, for `check`, add `--trailer` as a repeatable `flag.Func` and `--no-exemptions` as a bool, and refuse their misuse in a function of its own tagged `// bondstone: REQ-EXM-006`, called after the options are parsed and before the region tagged `REQ-CFG-038`: each without `--base`, both together, and a `--trailer` that `Given` refuses, with the messages of contracts/commands.md in the order of its table, through `commandLineError`; the hint of `check` in `hints` names the two options as contracts/commands.md writes it. Edit no line of the regions tagged `REQ-CFG-038`, `REQ-HIS-001`, `REQ-CFG-001` or `REQ-OUT-003` (depends on T068)
- [X] T070 [US5] In `internal/rules/exempt.go`, let `ReadExemptions` take the given trailers through `Given`, keep those whose key is one of `ExemptKeys()` in the order given, judge them with the malformed diagnostics of T057, and carry them on the step of the work not committed (T035); wiring, no tag (depends on T069)
- [X] T071 [US5] Run `go test ./internal/trailer/... ./internal/cli/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-exm-006|req-exm-004-work-not-committed)'`: all pass; then `go test ./...` (depends on T068–T070)

**Checkpoint**: A commit hook can check the commit it is about to make; an audit sees what fails without any exemption.

---

## Phase 8: User Story 6 - Run the library's exempted fixtures (Priority: P6)

**Goal**: A fixture's message exempts what it covers, an exempted violation pairs only with `suppressed: exempted`, and no fixture is skipped.

**Independent Test**: The scripts of REQ-FXT-005 and 007 and `TestFixturesOfTheLibrary` pass.

### Tests for User Story 6

- [X] T072 [P] [US6] `git mv testdata/scripts/req-fxt-005-a-preset-with-diff-rules.txtar testdata/scripts/req-fxt-005-a-preset-with-an-exempted-fixture.txtar` and change it to *A preset with an exempted fixture* of REQ-FXT-005: `pack test library/presets/starter` lists `exempted`, `passes` and `spec-forgotten` as passed, `3 fixtures: 3 passed, 0 failed, 0 skipped`, exit status 0
- [X] T073 [P] [US6] Write `testdata/scripts/req-fxt-005-expected-without-its-exemption.txtar` for *Expected without its exemption* of REQ-FXT-005: `source library/presets/starter/fixtures/exempted` into a component of the script's own, its `expect` holding `{rule: starter/living-specs-updated, node: CAP-habits, severity: error}` instead; the fixture fails, listing that entry as expected and not reported and the exempted info as reported and not expected
- [X] T074 [P] [US6] Change `testdata/scripts/req-fxt-005-a-trailer-that-no-rule-opts-in-to.txtar` to the changed scenario: the change of both fixtures breaks `specs-updated`; the first runs with `profile/specs-updated` as an error, which it expects, the second without it
- [X] T075 [P] [US6] Write `testdata/scripts/req-fxt-005-a-malformed-trailer.txtar` for *A malformed trailer* of REQ-FXT-005: a fixture of the pack `notes` whose message's last paragraph is `Spec-Impact: [] rename`, expecting `{rule: exemption.malformed, severity: error, detail: "Spec-Impact: [] rename"}` and `profile/specs-updated` as an error; it passes
- [X] T076 [P] [US6] Write `testdata/scripts/req-fxt-005-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-FXT-005: the fixture `exempted` of `library/presets/starter` and a copy whose `fixture.yaml` and every file of `base/` and `head/` went through `crlf` and `bom`; `pack test --format json` passes both, and the outputs, the component's folder replaced, are identical (`cmp`)
- [X] T077 [P] [US6] `git mv testdata/scripts/req-fxt-007-pass-fail-and-skip-as-data.txtar testdata/scripts/req-fxt-007-pass-and-fail-as-data.txtar` and change it to *Pass and fail as data* of REQ-FXT-007: the third fixture's trailer exempts a violation it expects as exempted; results `"pass"`, `"fail"`, `"pass"`, each `reason` `null`, `tested` `{"passed": 2, "failed": 1, "skipped": 0}`, `outcome` `"violations"`, exit status 1; an `unexpected` entry carries `suppressed` and `exemptions`
- [X] T078 [P] [US6] In `cmd/bondstone/repository_test.go`, make `TestFixturesOfTheLibrary` hold the changed scenario *The library* of REQ-FXT-008: every fixture passes, `exempted` of `bug-capability`, `starter` and `starter-cli` among them, none skipped; update its comment; its tag stays
- [X] T079 [P] [US6] In `internal/fixtures/`, drop the unit tests of `hasTrailer` from `find_test.go` (the grammar is tested in `internal/trailer`), and write unit tests in `compare_test.go`: an entry with `suppressed: exempted` pairs only with an exempted diagnostic, an exempted diagnostic only with such an entry, and `suppressed: known` with nothing (data-model.md `Entry.Suppressed`)

### Implementation for User Story 6

- [X] T080 [US6] In `internal/fixtures/find.go`, in `runOne`, in the block already tagged `REQ-FXT-005`, skip no fixture: every fixture with a base is checked with its `message` as that of its one commit, which `build` already makes; remove `SkipReason` and `hasTrailer`; `CheckFunc` gives no exempt keys (data-model.md `fixtures`). In `internal/cli/packtest.go`, return no keys and pass no trailer (wiring, no tag). `result` is `pass` or `fail`, `reason` always `null` and `skipped` 0, both kept in the shape (research R11) (depends on T079)
- [X] T081 [US6] In `internal/fixtures/read.go`, read `suppressed` into `Entry.Suppressed` as a `string` (data-model.md `Entry.Suppressed`); in `internal/fixtures/compare.go`, let `pairs` call a function of its own tagged `// bondstone: REQ-FXT-005` that pairs `suppressed: exempted` only with a diagnostic whose `Suppressed` is `"exempted"`, an exempted diagnostic only with such an entry, and `suppressed: known` with nothing; edit no line of `Compare`, tagged `REQ-FXT-004`, or of `read`, tagged `REQ-FXT-002` (depends on T080)
- [X] T082 [US6] Run `go test ./internal/fixtures/...`, `go test ./cmd/bondstone -run 'TestScripts/req-fxt-|TestFixturesOfTheLibrary'` and `pack test` on the fixtures `exempted` of `bug-capability`, `starter` and `starter-cli`. Where one fails because the engine misreads a requirement, fix the engine. Where it fails because its fixture is wrong, fix the fixture's files, never a manifest or a template, so that no pin moves. Where only a change of a component's manifest or template would make it pass, stop and bring the failure to the user; only with the user's agreement does the component change, and then the library is installed and pinned again here and in `example/` as AGENTS.md says (depends on T081)

**Checkpoint**: Every fixture of the library runs; none is skipped.

---

## Phase 9: User Story 7 - Pass a bug fix with starter-cli (Priority: P7)

**Goal**: With the two rules of `starter-cli` raised to errors, a fix without a record, a cause or a changed spec fails; with all three, or with one trailer when the spec was right, it passes; a trailer on another commit does not exempt the code.

**Independent Test**: The scripts of REQ-EXM-007 and of acceptance 14 pass.

### Tests for User Story 7

The scripts use the repository of REQ-EXM-007 (see the preamble).

- [X] T083 [P] [US7] Write `testdata/scripts/req-exm-007-no-record.txtar` for *No record* of REQ-EXM-007: a commit fixing `log_completion` and adding a scenario to `REQ-HAB-002`; only `starter-cli/change-recorded` at `change`, as an error, exit status 1
- [X] T084 [P] [US7] Write `testdata/scripts/req-exm-007-no-cause.txtar` for *No cause* of REQ-EXM-007: the fix, a scenario added, the fixed `BUG-001` delivering `REQ-HAB-002` without `cause`; only `bug/cause-stated` on `BUG-001`, exit status 1
- [X] T085 [P] [US7] Write `testdata/scripts/req-exm-007-no-changed-spec.txtar` for *No changed spec* of REQ-EXM-007: the fix and `BUG-001` with `cause: silent`, `CAP-habits` unchanged; only `starter/living-specs-updated` on `CAP-habits` and `bug-capability/scenario-added` on `REQ-HAB-002`, both errors, exit status 1
- [X] T086 [P] [US7] Write `testdata/scripts/req-exm-007-all-three.txtar` for *All three* of REQ-EXM-007: that commit adding the scenario that would have caught the bug; no error and no warning, exit status 0
- [X] T087 [P] [US7] Write `testdata/scripts/req-exm-007-the-spec-was-right.txtar` for *The spec was right* of REQ-EXM-007: the fix, `BUG-001` with `cause: right`, `CAP-habits` unchanged, the message `Fix the day of a completion`, blank, `Spec-Impact: none (the scenario Done today already covers it)`; both rules as info, exempted by that one trailer, no error and no warning, exit status 0
- [X] T088 [P] [US7] Write `testdata/scripts/req-exm-007-the-trailer-on-another-commit.txtar` for *The trailer on another commit* of REQ-EXM-007: a first commit fixing `log_completion` without a trailer, a second adding `BUG-001` with `cause: right` and the trailer; `bug-capability/scenario-added` as info, `starter/living-specs-updated` on `CAP-habits` as an error, exit status 1
- [X] T089 [P] [US7] Write `testdata/scripts/req-exm-007-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-EXM-007: the repository of T087, and a copy whose documents and code of the fix went through `crlf` and `bom` and whose commit is made with `--cleanup=verbatim -F` from a message with CRLF; the two outputs of `check --base=main --format json`, each commit's id replaced, are identical (`cmp`)
- [X] T090 [P] [US7] Write `testdata/scripts/acceptance-14-no-record.txtar`, `# Acceptance: 14. Bug` and `# A fix without a record: no-record`: the change of T083, `check --base=main --format json` compared with `want.json`: `starter-cli/change-recorded` at `change` as an error, exit status 1
- [X] T091 [P] [US7] Write `testdata/scripts/acceptance-14-no-cause.txtar`, `# Acceptance: 14. Bug` and `# A fix without a cause: no-cause`: the change of T084, compared with `want.json`: `bug/cause-stated` on `BUG-001`, exit status 1
- [X] T092 [P] [US7] Write `testdata/scripts/acceptance-14-no-changed-spec.txtar`, `# Acceptance: 14. Bug` and `# A fix without a changed spec: no-changed-spec`: the change of T085, compared with `want.json`: the two errors, exit status 1
- [X] T093 [P] [US7] Write `testdata/scripts/acceptance-14-all-three.txtar`, `# Acceptance: 14. Bug` and `# A fix with all three: all-three`: the change of T086, compared with `want.json` with no diagnostic, exit status 0
- [X] T094 [P] [US7] Write `testdata/scripts/acceptance-14-the-spec-was-right.txtar`, `# Acceptance: 14. Bug` and `# One trailer when the spec was right: the-spec-was-right`: the change of T087, compared with an expanded `want.json`: the two rules as info with the commit's exemption, exit status 0
- [X] T095 [P] [US7] Write `testdata/scripts/acceptance-14-the-trailer-on-another-commit.txtar`, `# Acceptance: 14. Bug` and `# A trailer without nodes on another commit: the-trailer-on-another-commit`: the change of T088, compared with an expanded `want.json`: `bug-capability/scenario-added` as info, `starter/living-specs-updated` as an error, exit status 1

### Implementation for User Story 7

- [X] T096 [US7] Add `REQ-EXM-007` to the tag of `(*Exemptions).Apply` in `internal/rules/exempt.go`, `// bondstone: REQ-EXM-005, REQ-EXM-007`, as the plan says; it has no code of its own
- [X] T097 [US7] Run `go test ./cmd/bondstone -run 'TestScripts/(req-exm-007|acceptance-14)-'`. Where a script fails because the engine misreads a requirement, fix the engine in the function tagged for it. Where it fails because a rule of `starter-cli` or a bridge leaves a dead end, stop and bring it to the user before any component changes. Then `go test ./...` passes (depends on T096)

**Checkpoint**: Every user story is done; a bug fix on `starter-cli` has no dead end.

---

## Phase 10: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: read the trailers of a change, exempt diff rules by them, take `--trailer` and `--no-exemptions`, and run every fixture of the library.

- [X] T098 In `cmd/bondstone/repository_test.go` and `generated_test.go`, make `TestCheckWithinSeconds` commit its change with the message's last paragraph `Spec-Impact: none (<reason>)`, and tag one changed code file for a requirement whose capability the change leaves alone, so that the timed check reads the messages, exempts that violation and compares the commit with its parent; it still expects exit status 0 and the times of REQ-HIS-013 (research R12). This is the second edit the user agreed to exempt (see *This repository's own change*); change nothing else of the test. Run it with `-v` and note both times; when one is over its limit, make the engine faster (steps built only when needed, commit trees and documents read once), never loosen the test
- [X] T099 Move what the engine can do from now on from the full profile to the active one: the full profile of section 16.3 of `docs/design.md` has been the active one since build adapter, so no key moves. Rewrite the comment at the top of `.bondstone/profile.yaml`: `bondstone check --base` also reads the trailers of the commits of the change, and a trailer `Spec-Impact` that the user agreed to exempts the diff rules that name it, listed as info; drop *Trailers that exempt a change come later*. Change no severity, waiver or `not-documents` entry
- [X] T100 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*` now runs the fixtures `exempted` too; run it, and see that T082 left none failing. In its header comment, say that `pack test` runs every fixture of every pack, bridge, adapter and preset of `library/`, with a base or without, with their diff rules and the trailers of their messages, and that it skips none; drop the list of skipped fixtures (depends on T082)
- [X] T101 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Tests* says that `rev` also sets `<NAME>_SHORT`, how a script builds a change of several commits, merges, amended commits and replace refs with git 2.25 (`git commit --cleanup=verbatim -F`, `git merge --no-ff`, `git commit --amend`, `git replace`), and names the unit tests of `internal/trailer` and the fixtures of `MergeTouched` in `internal/code/testdata/merge/`; *Tag text* names REQ-EXM-007, tagged with REQ-EXM-005 on `(*Exemptions).Apply`, beside the requirements with no code of their own; *git* adds `rev-list` to the commands of a check against a base, with `--no-replace-objects`, and says that commit messages are read from the objects, never through `git log`.
  - `docs/format.md`, section 12 *Commit trailers*: a trailer without brackets exempts what only commits with it changed, each compared with its parent; the malformed trailers also include an empty id and a value that is not UTF-8, and are the error `exemption.malformed`, which no waiver covers; `check --base` takes `--trailer` for the next commit and `--no-exemptions`. Section 13 *Fixtures*, item 2: no fixture is skipped, and the message exempts the violations of the one commit, paired with `suppressed: exempted`.
  - `specs/009-exemptions/quickstart.md`, where a count, a message or an output differs from what the engine writes.
- [X] T102 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, which read trailers:
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening: `bondstone check --base` reads the trailers of the commits of the change, exempts the diff rules that opt in to their key, lists each exempted violation as info with its trailers and commits, reports a malformed trailer as `exemption.malformed`, takes `--trailer` for the commit not made yet and `--no-exemptions`; `bondstone pack test` runs every fixture, the message of one with a base exempting as a commit's does, and skips none. Drop *commit trailers do not exempt anything yet*.
    - *Steps*: the row *Check* says `bondstone check --base`, which exists, runs the diff rules and reads trailers, with nothing by hand but agreeing to a trailer; the row *Test a component* drops the skipped fixtures.
    - *Links, tags and trailers*: a trailer without brackets exempts what only commits that carry it changed; with ids, those nodes and the items of a document named, for the whole change; a malformed one is an error and exempts nothing.
    - *Check*: nothing stays by hand for an exemption: once the user agrees to a trailer, run `bondstone check --base --trailer "<trailer>"` before the commit exists, see the violation listed as info, and report the trailer the commit must carry; never add a trailer the user has not agreed to. Keep the fallback when the target branch has no copy or no commit in common, where a trailer the user agreed to is honoured by hand.
  - In `companion/spec-kit/extension/commands/speckit.bondstone.finish.md`, step *Check*: a diff rule's violation is fixed in the change, and only a trailer the user agreed to exempts it: give it with `--trailer` until the commit exists, and report it in step *Report*. In `speckit.bondstone.bug.md`, where it asks about `Spec-Impact`, drop *still reports it until exemptions run* and check with `--trailer`. In `speckit.bondstone.release.md`, step *Check*, give the agreed trailer with `--trailer`.
  - In `companion/spec-kit/preset/templates/tasks-documents.md` and `companion/spec-kit/preset/commands/speckit.tasks.md`, wherever they speak of trailers or exemptions, the same; change nothing else.
- [X] T103 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T102 wrote, so that finish uses them when this build ends (depends on T102)
- [X] T104 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01 --trailer "Spec-Impact: [CAP-documents, CAP-history] <reason>"`, with the reason that the user agreed to for the edits of T005 and T098, and `bondstone check` at the root, and the check of the example as `scripts/verify.sh` runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, until both report no error and no warning, every feature of `specs/` included, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, CAP-exemptions a draft, and this feature, implemented and in no release. A `starter/living-specs-updated` or `starter-cli/references-updated` on a capability or a command that this build does not modify, other than CAP-documents and CAP-history, means a region tagged for it was edited: undo that edit, or update that document and add it to `modifies` or `delivers-commands` of spec.md. Never add a severity, `ignore`, a waiver, a trailer the user has not agreed to or a `not-documents` entry, and never run `bondstone update`, to make the check pass: ask the user instead. Record the trailer for the report of finish, so that the commit carries it (depends on T099, T100)
- [X] T105 Run the tests, the commands and the expectations of `specs/009-exemptions/quickstart.md`, then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T104 leaves to the Documents phase, finish and the agreed trailer, which `verify.sh` sees once the commit carries it; the working tree holds no file that the runs wrote (depends on T098–T104)

---

## Phase 11: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release, and accepts the decisions under `decided-by` that are still proposed (ADR-049, ADR-050), once the user agrees.

The implementing tasks above tagged the code of every requirement, and T096 tagged REQ-EXM-007 on `Apply`. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement, `draft` to `active` for a capability. After each activation, `bondstone check --base=bondstone-v01 --trailer "<the agreed trailer>"`, with the prefix of T104, reports no `code.uncovered` and no `history.step` for the node; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened. The capabilities say what they promise in their own words, citing no section, principle or decision number of `docs/design.md` or `docs/format.md`.

- [X] T106 Update CAP-exemptions in `docs/capabilities/CAP-exemptions.md` so that it says what was built: correct in place every requirement and scenario of REQ-EXM-001 to REQ-EXM-007 whose wording the implementation showed to be wrong or unclear, such as a message, an order, a place or what a merge counts
- [X] T107 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-022 with the key kept for known violations and REQ-CFG-035 with the waiver of `exemption.malformed`, their scenarios as their scripts now run
- [X] T108 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: REQ-OUT-001 with ` Exempted: ` and the place of a malformed trailer, REQ-OUT-002 with `suppressed` and `exemptions` and their order, and REQ-OUT-005 with `exemption.malformed`, as the engine writes them
- [X] T109 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: REQ-FXT-005 with the message of a fixture's one commit and the pairing of `suppressed: exempted`, REQ-FXT-007 with `reason` always `null`, and REQ-FXT-008 with none skipped
- [X] T110 Update the reference `docs/cli/CMD-check.md` to match the code: `--trailer` and `--no-exemptions`, the command lines that cannot be parsed and their messages, the hint of `check`, and the examples of an exempted line, of `exemption.malformed` and of the JSON, as contracts/commands.md gives them. CMD-check is `experimental` already and stays so
- [X] T111 Update the reference `docs/cli/CMD-pack-test.md` to match the code: no fixture skipped, the pairing of `suppressed: exempted`, `suppressed` and `exemptions` in `unexpected`, and the example of `library/presets/starter`. CMD-pack-test is `experimental` already and stays so
- [X] T112 Update the reference `docs/cli/CMD-rules.md` to match the code: `exemption.malformed` among the built-in checks, and the count of rules and checks on this repository, as `bondstone rules` writes them. CMD-rules is `experimental` already and stays so
- [X] T113 Activate REQ-EXM-001 in `docs/capabilities/CAP-exemptions.md`; T030, T031 and T032 tagged its code
- [X] T114 Activate REQ-EXM-002 in `docs/capabilities/CAP-exemptions.md`; T055 and T057 tagged its code
- [X] T115 Activate REQ-EXM-003 in `docs/capabilities/CAP-exemptions.md`; T044 tagged its code
- [X] T116 Activate REQ-EXM-004 in `docs/capabilities/CAP-exemptions.md`; T033, T034, T035 and T036 tagged its code
- [X] T117 Activate REQ-EXM-005 in `docs/capabilities/CAP-exemptions.md`; T036 tagged its code
- [X] T118 Activate REQ-EXM-006 in `docs/capabilities/CAP-exemptions.md`; T068 and T069 tagged its code
- [X] T119 Activate REQ-EXM-007 in `docs/capabilities/CAP-exemptions.md`; T096 tagged `Apply` for it
- [X] T120 Activate CAP-exemptions in `docs/capabilities/CAP-exemptions.md`, from `draft` to `active`, once its requirements are active (depends on T113–T119)
- [X] T121 REQ-CFG-022 in `docs/capabilities/CAP-configuration.md` is active already. Check that `rule` of `internal/config/rules.go`, which T061 changed, carries `bondstone: REQ-CFG-022`, and leave its status
- [X] T122 REQ-CFG-035 in `docs/capabilities/CAP-configuration.md` is active already. Check that `judge` of `internal/gate/gate.go`, which T058 changed, carries `bondstone: REQ-CFG-035`, and leave its status
- [X] T123 REQ-OUT-001 in `docs/capabilities/CAP-output.md` is active already. Check that the function of `internal/diag/report.go` that T037 changed carries `bondstone: REQ-OUT-001`, and leave its status
- [X] T124 REQ-OUT-002 in `docs/capabilities/CAP-output.md` is active already. Check that the function of `internal/diag/json.go` that T002 changed carries `bondstone: REQ-OUT-002`, and leave its status
- [X] T125 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that the regions of `internal/diag/checks.go` that T056 changed carry `bondstone: REQ-OUT-005`, and leave its status
- [X] T126 REQ-FXT-005 in `docs/capabilities/CAP-fixtures.md` is active already. Check that the block of `runOne` of T080, the pairing function of T081 and `ExemptKeys` carry `bondstone: REQ-FXT-005`, and leave its status
- [X] T127 REQ-FXT-007 in `docs/capabilities/CAP-fixtures.md` is active already. Check that the function of `internal/diag/json.go` that T002 changed for `unexpected` carries `bondstone: REQ-FXT-007`, and leave its status
- [X] T128 REQ-FXT-008 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `TestFixturesOfTheLibrary` carries `bondstone: REQ-FXT-008`, and leave its status

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story. T002 and T004 touch different files; T003 after T002; T005 after T001.
- **User Stories (Phases 3–9)**: In priority order. US1 comes first, since every exemption needs the commits, their trailers and `Apply`. US2 needs US1's `Apply`. US3 needs US1's `ReadExemptions` and `Read`. US4 needs only Foundational, and can run beside US1–US3. US5 needs US1 (the step of the work not committed) and US3 (malformed given trailers). US6 needs US1 and US2 for the library's fixtures to pass, and US3 for *A malformed trailer*. US7 needs US1, US2 and US3.
- **Polish (Phase 10)**: Depends on every user story. T098, T099 and T101 in parallel; T100 after T082; T102 → T103; T104 after T099 and T100; T105 last.
- **Documents (Phase 11)**: Depends on Polish. The updates of capabilities and references come before the activations, which run in order; CAP-exemptions last.

### User Story Dependencies

- **US1 (P1)**: After Foundational. T019 passes after US5.
- **US2 (P2)**: After US1 (T036).
- **US3 (P3)**: After US1 (T030, T032).
- **US4 (P4)**: After Foundational.
- **US5 (P5)**: After US1 (T035) and US3 (T057).
- **US6 (P6)**: After US1, US2 and US3.
- **US7 (P7)**: After US1, US2 and US3.

### Within Each User Story

- Tests are written first and fail before the implementation.
- In `internal/trailer/trailer.go`: `Read` before `Problems` before `Given`.
- In `internal/rules/exempt.go`: reading before steps and causes; steps before the exemption by commits; `Apply` before the exemption by named nodes is wired into it; the malformed diagnostics before the given trailers.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Every test task marked [P] within a story: each is a file of its own.
- In US1, `history.Step` (T033) and `code.MergeTouched` (T034) beside each other, and beside `trailer.Read` and `repo.ChangeCommits`.
- Across stories, once Foundational is done: US4 (`internal/config/rules.go`) touches no file that US1–US3 touch.
- Polish: T098, T099 and T101 beside each other.

---

## Parallel Example: User Story 1

```bash
# Write the scripts and unit tests of User Story 1 together:
Task: "Write testdata/scripts/req-exm-001-a-trailer-in-the-last-paragraph.txtar"
Task: "Write testdata/scripts/req-exm-004-a-clean-merge.txtar"
Task: "Write testdata/scripts/req-out-001-an-exempted-violation.txtar"
Task: "Write unit tests in internal/trailer/trailer_test.go"
Task: "Write unit tests in internal/repo/commits_test.go"
Task: "Write unit tests in internal/code/merge_test.go"

# Then the implementation, in different files:
Task: "trailer.Read in internal/trailer/trailer.go"
Task: "repo.ChangeCommits in internal/repo/commits.go"
Task: "history.Step in internal/history/step.go"
Task: "code.MergeTouched in internal/code/merge.go"
```

## Parallel Example: User Story 7

```bash
# The scripts of REQ-EXM-007 and of acceptance 14 together:
Task: "Write testdata/scripts/req-exm-007-the-spec-was-right.txtar"
Task: "Write testdata/scripts/req-exm-007-the-trailer-on-another-commit.txtar"
Task: "Write testdata/scripts/acceptance-14-the-spec-was-right.txtar"
Task: "Write testdata/scripts/acceptance-14-the-trailer-on-another-commit.txtar"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: a rename committed with `Spec-Impact: none (…)` passes `check --base` as info; a second commit without the trailer fails it.

### Incremental Delivery

1. Setup and Foundational: exemptions are read and applied after the gate, and written in JSON.
2. US1: trailers without nodes, by commit, merges included (MVP).
3. US2: trailers that name nodes.
4. US3: malformed trailers, their check and their waiver refused.
5. US4: the key kept for known violations.
6. US5: `--trailer` and `--no-exemptions`.
7. US6: every fixture of the library runs.
8. US7: a bug fix passes `starter-cli`; acceptance 14.
9. Polish: the speed test, the profile's comment, verify.sh, the documents, the companion.
10. Documents: everything active, then `/speckit-bondstone-finish`.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to its user story for traceability.
- Never weaken the configuration to make a check pass, by a severity, a waiver or a trailer the user has not agreed to; never run `bondstone update` without the user. A component of `library/` changes, and is pinned again here and in `example/`, only with the user's agreement.
- Tag text stays in fixture files under `testdata/` or `fixtures/`, but the Go tests of this repository that AGENTS.md names.
- No `git log`, no `git interpret-trailers`, no `git diff`, no git command that git 2.25 lacks: commits come from `rev-list` and `cat-file --batch`, both with `--no-replace-objects`. The scripts use only `init`, `symbolic-ref`, `add`, `commit` (with `--cleanup=verbatim -F` and `--amend`), `commit-tree`, `checkout`, `merge --no-ff`, `replace`, `mv` and `rm`, all in 2.25.
- Commit after each task or logical group; the commit that holds the edits of T005 and T098 carries the trailer the user agreed to.
