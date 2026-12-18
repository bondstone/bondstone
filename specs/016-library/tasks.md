---

description: "Task list for the feature Library"
---

# Tasks: Library

**Input**: Design documents from `specs/016-library/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/init.md, contracts/packaging.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. A scenario that a repository of its own can hold is a testscript script `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: it writes a whole repository, runs `git init` and runs the real binary, and its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`A preset of the repository and a range` gives `a-preset-of-the-repository-and-a-range`). A scenario that runs a command "then" another, "in each" of several copies, or "and again" with another format, is one script. A scenario that names "the repository of" another scenario writes that repository again in its own archive, so that every script runs alone. A scenario about this repository, its packages, its install scripts, its README, its library or its format reference is a Go test instead, whose comment names the scenario, as AGENTS.md says; a scenario that only a clean machine or a code host can hold (REQ-SET-006 *Both formulae*, REQ-SET-016, REQ-SET-007 end to end) runs in CI or in the user's scratch repository, and a Go test holds every rule of it that runs without credentials.

**The repository of *A new repository on a preset*** of REQ-SET-008, which most `req-set-` scripts write, is: the engine and the library of this repository installed with the harness's `engine $WORK/.home` and `library $WORK/.home`, a new folder `repo/` with `git init` and `git symbolic-ref HEAD refs/heads/main`, no remote and no file. A script that commits gives `git add -A` and `git commit` after `init`, as a user does; `init` writes the views itself, so these scripts run no `gen` before they check. CRLF and byte-order marks are made with the harness's `crlf` and `bom`; that a file was not written is checked with `settime` and `sametime`; a byte-for-byte comparison is `cmp` against a file of the archive. Under `[windows]`, *From a subfolder* also runs with `-C` and `\` between folders.

**The active requirements this build changes** are REQ-CFG-022, REQ-RUL-018, REQ-RUL-020 and REQ-AGT-011. Three of their scenarios changed in the design and their scripts are replaced, the old file deleted with `git rm` and the new one named after the new scenario: *Fixes for commands that come later* by *A fix for each command* (REQ-CFG-022), *A fix for a command that does not exist yet* by *A fix that init makes possible* (REQ-RUL-018), *A fix that this engine does not offer* by *A fix of init* (REQ-RUL-020) (T005 to T007). *A rule of the library* and *As data* of REQ-RUL-020 keep their scripts, which no longer assert `fix-offered` (T007). *Only commands that exist* of REQ-AGT-011 is held by `TestSkill`, which counts no command as one that comes later (T004); *Setting a repository up* is a new subtest of `TestSkill` (T063). Every other scenario of these four requirements is unchanged, and its test, script or Go test, must still pass: the scripts of REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020, `TestRulesOfThisRepository` (*The rules of this repository*) and `TestSkill` (*The steps*).

**Acceptance**: Scenarios 11 and 19 of section 17 of `docs/design.md`, each where section 17 runs it. 11, *Any tool*, runs on small repositories of its own: `testdata/scripts/acceptance-11-without-an-adapter.txtar` and `acceptance-11-with-spec-kit.txtar`, whose first two lines are `# Acceptance: 11. Any tool` and `# <what the part says>: <part>`, each comparing `check --base=main --format json` with a `want.json` in its archive; its last sentence, that no other component and no engine code names Spec Kit, is about this repository and is held by `TestOnlyTheAdapterNamesSpecKit` (T069, T070). 19, *Installation*, runs in a clean environment, which no Go test and no script of the harness can be: `install/test.sh`, run by `.github/workflows/packages.yml` on Linux, macOS and Windows without Go and without bondstone, whose header comment names acceptance 19 and the scenarios of REQ-SET-016 (T054, T055).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` (`# bondstone: <id>` in a shell or PowerShell script) on the line above the function or block that does what the requirement says, and only there, as research.md R16 lists: `runInit` (`CMD-init`); `initProfile`, `repo.TargetBranch` and the choice of the copy and its caret range (`REQ-SET-008`); the refusal of an existing profile (`REQ-SET-009`); the planning of pins and of views on the copies (`REQ-SET-010`) and the step that writes or not (`REQ-SET-010, REQ-SET-013`); the two loads of the configuration and the refusal of a target that cannot be told (`REQ-SET-011`); the count of the check and the sentences that say it (`REQ-SET-012`); the text of the profile under `--dry-run` (`REQ-SET-013`); the JSON writer of `InitPart` (`REQ-SET-014`); in `internal/dist`, reading the engine's version and building the engine (`REQ-SET-001`), the files of the library and its companions (`REQ-SET-002`), reading the commit's objects and writing archives with fixed bytes (`REQ-SET-003`), `SHA256SUMS` (`REQ-SET-004`), `Formula` (`REQ-SET-006`) and `Tag` (`REQ-SET-007`); the install scripts (`REQ-SET-005`); `install/test.sh` (`REQ-SET-016`). REQ-SET-015, REQ-ADP-010, REQ-FXT-010 and REQ-CFG-042 have no code of their own and are tagged on the Go tests that hold them (`TestReadme…`, `TestOnlyTheAdapterNamesSpecKit`, `TestEveryRuleHasAFixture`, `TestFormatReference`), as AGENTS.md says for such requirements. Each is a function of its own with its own tag, so that a later build that wires in more (another channel, another option of `init`, another format) adds functions and calls without touching an earlier requirement. The tags that already exist stay where they are: `REQ-CFG-022` in `internal/config/`, `REQ-RUL-018` in `internal/rules/hints.go`, `REQ-RUL-020` and `CMD-explain` in `internal/cli/explain.go`, `REQ-AGT-011` on `TestSkill`. Code that only wires parts together gets no tag:

- the data types of data-model.md: `diag.InitPart`, `InitTarget`, `InitComponent`, `InitProfile`, `CheckCounts`, `Report.Init`, `initOptions`, `dist.Entry`, `dist.Plan`, `dist.Platforms`;
- `initName` in `cli.Commands` and `Main`, the entry of `hints`, the declaration of `init`'s options, `diag.WriteInit` handing a report to its text or JSON writer, `command` calling `diag.WriteInit`, `cli.ParseOnly` and the early return of `command` without a run, `config.Commands` as a list of names, `config.Vocabulary`;
- `dist.Build`, which only calls the functions that build, pack and list, and `cmd/dist/main.go`, which parses flags and prints;
- the workflows under `.github/workflows/`, which are no code for this repository's profile;
- the tests, their fixtures, and the harness's `hintedScripts` and `checkHints`.

**This repository's own change**: No task edits a line inside a region tagged for a capability that spec.md does not list under `modifies` (CAP-documents, CAP-code, CAP-views, CAP-components, CAP-history, CAP-exemptions, CAP-editing, CAP-report, CAP-adoption, CAP-graph) or for a command it does not list under `delivers-commands`. CAP-output is under `modifies` only for the list of capabilities in *Every diagnostic has a hint* of REQ-OUT-005 (T080, T120), so its code stays as it is: `init`'s output goes through `diag.WriteInit`, called from `command`, never through `WriteText` or `WriteJSON` in `internal/diag/report.go` and `json.go`, whose regions are REQ-OUT-001 and REQ-OUT-002; `repo.TargetBranch` is a new function beside the regions of REQ-HIS-002 and REQ-HIS-003 in `internal/repo/base.go`, and calls `headBranch` without changing it; `init` calls `wantedPins` and `runUpdate`'s helpers in `internal/cli/update.go`, `writeFiles` and the code of `madeStale` in `internal/cli/edit.go`, `views.Make`, `views.Judge` and `views.Orphans`, `pins.Plan`, `pins.PlanSources`, `pins.Encode`, `config.LoadWith`, `gate.Apply`, `repo.With` and `repo.AtCommit` without changing them; `rules/hints.go` and `documents/supersession.go` stay as they are. The regions that this build may edit outside new files are those of CAP-configuration (`config.Commands` and the code that reads it, the block of REQ-CFG-038 in `command` only if it cannot be helped), of CAP-rules (`explain` in `internal/cli/explain.go`, region `REQ-RUL-020`) and of CAP-agents (`TestSkill`). Should a task need any other such edit, it stops and brings it to the user; only with the user's agreement does it update that document in this change and add it to `modifies` or `delivers-commands` of spec.md, never a severity, a waiver, a known violation or a trailer the user has not agreed to.

**Organization**: One phase per user story of spec.md, then Polish and Documents. The replaced scripts of US3 and the new form of `TestFixCommandsThatAreBuilt` are written in Foundational, before `init` exists: each checkpoint says which of them passes from then on. US1 and US2 build `init`; US3 makes every fix offered; US4 to US6 build, install and publish the packages; US7 says how; US8 and US9 show that the library is complete and documented.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US9)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `cmd/dist/`, `internal/<package>/`, `testdata/scripts/`, `install/`, `.github/workflows/`, `library/`, whose manifests and templates this build does not change, `example/`, `skill/` and `companion/spec-kit/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: A known starting point and the data types of data-model.md, unused yet. Nothing gets a tag, and no behaviour changes.

- [X] T001 Run `go test ./...` and `scripts/verify.sh bondstone-v01` on the branch before any change, and note what fails, if anything, so that a later failure is told apart from one that was there before; note how long `go test ./...` takes, since US4 adds builds of the engine
- [X] T002 [P] Create `internal/diag/init.go` with the types of data-model.md *`internal/diag`*: `InitPart` (data-model.md `InitPart.DryRun`, `.Target`, `.Components`, `.Profile`, `.Changes`, `.Update`, `.Gen`, `.Check`, `.Refused`), `InitTarget` (`InitTarget.Branch`, `.From`), `InitComponent` (`InitComponent.Kind`, `.Name`, `.Range`, `.Version`, `.Source`), `InitProfile` (`InitProfile.File`, `.Text`) and `CheckCounts` (`CheckCounts.Errors`, `.Warnings`); and add `Init *InitPart` to `Report` in `internal/diag/diag.go`. No tag; `go test ./...` passes as before

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The harness holds *Every diagnostic has a hint* for the scripts of CAP-setup, and the tests that change because `init` becomes a command are written after their new text. Nothing that a user sees changes.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 [P] In `cmd/bondstone/script_test.go`, add `req-set-` to `hintedScripts`; check that `checkHints` never runs `init` again, since `init` edits, and correct the comments of `checkHints`, `hintedScripts` and `TestScripts` so that they name `init` among the editing commands whose script's later check is run again instead
- [X] T004 [P] In `TestSkill` in `cmd/bondstone/skill_test.go`, drop the list of commands that come later, so that every `bondstone <command>` that the skill names must be in `cli.Commands`, `init` among them once it is built (*Only commands that exist* of REQ-AGT-011); correct its comment. It passes now, since the skill names no `init` yet, and after
- [X] T005 [P] Replace `testdata/scripts/req-cfg-022-fixes-for-commands-that-come-later.txtar` by `testdata/scripts/req-cfg-022-a-fix-for-each-command.txtar`, after the scenario *A fix for each command* of REQ-CFG-022: fourteen profile rules, each with a fix that names one of `check`, `gen`, `profile check`, `init`, `new`, `status`, `supersede`, `context`, `rules`, `explain`, `graph`, `packs`, `pack test` and `report`; `bondstone profile check` reports nothing about them, `0 errors, 0 warnings`, exit status 0. It passes before and after
- [X] T006 [P] Replace `testdata/scripts/req-rul-018-a-fix-for-a-command-that-does-not-exist-yet.txtar` by `testdata/scripts/req-rul-018-a-fix-that-init-makes-possible.txtar`, after the scenario: a profile rule with `fix: bondstone init --dry-run`, `hint: See what bondstone init would write, then date {node}.` and `require: {field: date}`, a decision without a date; `bondstone check --format json` gives the violation with `"fix": ["bondstone", "init", "--dry-run"]` and the hint filled in, exit status 1. It fails until `init` is a command (T023)
- [X] T007 [P] Replace `testdata/scripts/req-rul-020-a-fix-that-this-engine-does-not-offer.txtar` by `testdata/scripts/req-rul-020-a-fix-of-init.txtar`, after the scenario: the profile rule `read-first` with `select: {type: adr}`, `require: {field: date}` and `fix: bondstone init --dry-run`; `bondstone explain profile/read-first` gives `bondstone init --dry-run` as the fix and no `not offered`, and with `--format json` `"fix": "bondstone init --dry-run"` and `! stdout '"fix-offered"'`. In `req-rul-020-a-rule-of-the-library.txtar` and `req-rul-020-as-data.txtar`, replace every assertion of `fix-offered` by `! stdout '"fix-offered"'`, and keep the rest. They fail until US3 (T036)
- [X] T008 [P] In `internal/cli/cli_test.go`, rewrite `TestFixCommandsThatAreBuilt` so that every name of `config.Commands` is a command of the command line, without reading `Built` (research.md R6); correct its comment. It fails until `init` is a command (T023)
- [X] T009 Run `go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|rul-018|rul-020)|TestSkill'` and `go test ./internal/cli`: every test passes but `req-rul-018-a-fix-that-init-makes-possible`, `req-rul-020-a-fix-of-init`, `req-rul-020-a-rule-of-the-library`, `req-rul-020-as-data` and `TestFixCommandsThatAreBuilt`, which fail as said (depends on T003 to T008)

**Checkpoint**: The harness will hold every script of CAP-setup to *Every diagnostic has a hint*; the tests of US3 are written and wait for `init`.

---

## Phase 3: User Story 1 - Set a repository up with init (Priority: P1) 🎯 MVP

**Goal**: `bondstone init` writes the whole starting profile, pins what it takes as `update` would and writes the views as `gen` would, all computed on in-memory copies and written at the end; it never writes over a profile, refuses a configuration that would be wrong, and counts what the check finds.

**Independent Test**: The scripts of REQ-SET-008 to REQ-SET-012 and the unit tests of `repo.TargetBranch` and `initProfile` pass; so do `TestFixCommandsThatAreBuilt` and `req-rul-018-a-fix-that-init-makes-possible`.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [X] T010 [P] [US1] Unit tests of `repo.TargetBranch` in `internal/repo/base_test.go`, on repositories made with `internal/testrepo`: `refs/remotes/origin/HEAD` naming `refs/remotes/origin/trunk` gives `trunk` from `origin` (data-model.md `InitTarget.Branch`, `InitTarget.From`); without it, the current branch from `current`; a detached HEAD without a remote gives `""`; git 2.25 has every command it runs
- [X] T011 [P] [US1] Unit tests of `initProfile` in `internal/cli/init_test.go`: exactly the lines of REQ-SET-008, joined with LF, no byte-order mark, the optional ones only when given; `engine: ^<major>.<minor>` of the version given; `extends` and `adapters` in the order given; an entry `name@range` written bare, and in double quotes when the range holds a space or a comma or the entry starts with a character that YAML reads otherwise at the start of a value (`"team@>=1.0, <2"`); folders and globs always in double quotes (research.md R4)
- [X] T012 [P] [US1] Write the scripts of REQ-SET-008:
  - `testdata/scripts/req-set-008-a-new-repository-on-a-preset.txtar`: `bondstone init --preset starter-cli`; `.bondstone/profile.yaml` compared with `cmp` against the four lines of the scenario; exit status 0
  - `req-set-008-every-option.txtar`: a bare `origin` whose HEAD names `trunk`, fetched so that `refs/remotes/origin/HEAD` names `refs/remotes/origin/trunk` (set with `git symbolic-ref`), on a branch `adopt`, a folder `docs/`; `init --preset starter --adapter speckit --managed docs --code "src/**" --code "**/*.go"`; the profile compared with `cmp`: `target: trunk`, `extends: [starter@^1.0]`, `adapters: [speckit@^1.0]`, `managed: ["docs"]`, `code:` and `  include: ["src/**", "**/*.go"]`, in this order after `engine`
  - `req-set-008-the-target-given.txtar`: the repository of *Every option*; `init --target main`; the profile holds `target: main` and no `extends`, `adapters`, `managed` or `code`
  - `req-set-008-a-preset-of-the-repository-and-a-range.txtar`: three copies with `.bondstone/presets/team/preset.yaml` at version 1.2.0 with `packs: [note@^1.0]` and `.bondstone/packs/note/` beside it, the first given `crlf` and `bom`; `init --preset team` in the first two, compared with `cmp` to each other and holding `extends: [team@^1.2]`; `init --preset "team@>=1.0, <2"` in the third, holding `extends: ["team@>=1.0, <2"]`; no `.bondstone/pins.yaml` in any
  - `req-set-008-from-a-subfolder.txtar`: `cd repo/src` and `init`; `exists repo/.bondstone/profile.yaml`, `! exists repo/src/.bondstone`; under `[windows]`, the same with `-C` and a path with `\`
- [X] T013 [P] [US1] Write `testdata/scripts/req-set-009-a-profile-exists.txtar`: three repositories whose `.bondstone/profile.yaml` holds a profile with LF, the same with `crlf` and `bom`, and an empty file; `settime` on every file, `init --preset starter` in each; standard error says that `.bondstone/profile.yaml` exists already and that init never writes over a profile, with its hint; `sametime` on every file and the profile compared with `cmp` to its copy; exit status 1 in each
- [X] T014 [P] [US1] Write the scripts of REQ-SET-010:
  - `testdata/scripts/req-set-010-a-new-repository-is-set-up.txtar`: `init --preset starter-cli`; stdout holds `created .bondstone/profile.yaml`, 14 lines `pinned <kind> <name> <version>`, `Pins: 14 pinned, 0 moved, 0 unpinned, 0 unchanged.`, a line `wrote <file> (view <view>)` per view and `Views: 11 written, 0 deleted, 0 unchanged, 0 not written.`; `.bondstone/pins.yaml` compared with `cmp` against the file that `bondstone update` writes in a copy given the same profile by hand; `.git/hooks/` holds only files ending in `.sample`; after `git add -A` and `git commit`, `check` reports nothing, exit status 0
  - `req-set-010-documents-with-crlf-and-a-byte-order-mark.txtar`: two copies with `ADR-001` and `ADR-002` in `docs/adr/`, the second's decisions given `crlf` and `bom`; `init --preset starter` in each; the two `docs/adr/README.md` compared with `cmp`, `! grep '\r'` on it and no byte-order mark, each decision compared with `cmp` to its copy from before
  - `req-set-010-a-file-where-a-view-belongs.txtar`: a hand-written `docs/adr/README.md`; `init --preset starter`; it is unchanged (`cmp`, `sametime`), counted as not written in `Views: …`, the other views written, exit status 0
- [X] T015 [P] [US1] Write the scripts of REQ-SET-011, each checking afterwards that `.bondstone/` does not exist and that `git status --porcelain` is as before:
  - `testdata/scripts/req-set-011-a-preset-that-is-not-installed.txtar`: `init --preset team`; `config.invalid` at the entry `team@` of `extends` in `.bondstone/profile.yaml`, naming `.bondstone/presets/team/preset.yaml`; standard error says that init refused because the profile it would write is wrong; exit status 1
  - `req-set-011-a-glob-that-cannot-be-read.txtar`: `init --code "src/[a"`; the glob reported as `config.invalid`; exit status 1
  - `req-set-011-no-branch.txtar`: a commit, then `git checkout -q --detach`; `init`; standard error says that it cannot tell the target branch and to give it with `--target`; exit status 1
- [X] T016 [P] [US1] Write `testdata/scripts/req-set-012-an-old-repository.txtar`: `docs/adr/` with a decision without its section `Consequences`; `init --preset starter`; stdout says the target `main`, the preset `starter` 1.0.0, `bondstone check reports 1 error and 0 warnings:` and the sentence of contracts/init.md naming `bondstone check` and `bondstone baseline`; `! exists .bondstone/known.yaml`; exit status 0

### Implementation for User Story 1

- [X] T017 [US1] In `internal/repo/base.go`, add `TargetBranch(root string) (branch, from string)` tagged `// bondstone: REQ-SET-008`, as research.md R3 says: `git symbolic-ref -q refs/remotes/origin/HEAD` without `refs/remotes/origin/` (`origin`), else `headBranch` (`current`), else `""`; a new function outside the regions of REQ-HIS-002 and REQ-HIS-003. `go test ./internal/repo` passes (depends on T010)
- [X] T018 [US1] Create `internal/cli/init.go` with `initProfile(engine, target string, presets, adapters, managed, code []string) string` tagged `// bondstone: REQ-SET-008`, as research.md R4 says, with `internal/semver` for `^<major>.<minor>` and `yamlx`'s writer for quoted values. `go test ./internal/cli -run TestInitProfile` passes (depends on T011)
- [X] T019 [US1] In `internal/cli/init.go`, the refusal of an existing profile in a function of its own tagged `// bondstone: REQ-SET-009`: `os.Lstat` of `.bondstone/profile.yaml` at the root of the working tree, tracked or not, whatever it holds; the message and hint of CMD-init; data-model.md `InitPart.Refused` set, nothing else read
- [X] T020 [US1] In `internal/cli/init.go`, the two loads tagged `// bondstone: REQ-SET-011`, as research.md R1 steps 1 and 2 say: the profile text with `*` for every component named without a range, loaded on a `repo.With` copy with `config.LoadWith` and `config.Offline` and `gate.Apply` as `update` loads it; then the text with the ranges chosen, loaded again; an error in either refuses with the diagnostics at their places in the profile that would be written, outcome `violations`, exit status 1; and in the same function, or one beside it with the same tag, the refusal when `repo.TargetBranch` gives `""` and `--target` is not given, with the message of CMD-init (depends on T017, T018)
- [X] T021 [US1] In `internal/cli/init.go`, the choice of each copy's version from the model of the first load and its caret range `^<major>.<minor>`, the repository's own copy first, then the installed library's highest that fits, in a function tagged `// bondstone: REQ-SET-008`; it fills data-model.md `InitComponent.Kind`, `.Name`, `.Range`, `.Version` and `.Source` in the order of the profile (depends on T020)
- [X] T022 [US1] In `internal/cli/init.go`, `planPins` tagged `// bondstone: REQ-SET-010`, composing `wantedPins`, `pins.Plan`, `pins.PlanSources` and `pins.Encode` as the default path of `runUpdate` does, offline, giving data-model.md `InitPart.Update` and `.bondstone/pins.yaml` only when there is a pin; and the views on the copy that holds the profile and the pins, in a function tagged `// bondstone: REQ-SET-010`, with `views.Make`, `views.Judge` and `views.Orphans` as `views.Gen` and `madeStale` use them, giving `InitPart.Gen` and the views taken into the copy, ignored and blocked ones counted as not written (research.md R2). `runUpdate`, `views.Gen` and `madeStale` are not changed (depends on T020)
- [X] T023 [US1] Wire the command, without tags: `initName = "init"` in `cli.Commands` and in `Main` in `internal/cli/cli.go`; the entry of `hints` in `internal/cli/command.go` as CMD-init's synopsis gives it; `--preset`, `--adapter`, `--managed` and `--code` repeatable, `--target` and `--dry-run` declared for `init` alone into data-model.md `initOptions` (`initOptions.Presets`, `.Adapters`, `.Target`, `.Managed`, `.Code`, `.DryRun`), `init` taking no names; `{"init", true}` in `config.Commands` in `internal/config/commands.go`; the list of commands in the usage test of `internal/cli/cli_test.go`. `TestFixCommandsThatAreBuilt` (T008) and `req-rul-018-a-fix-that-init-makes-possible` (T006) pass (depends on T018)
- [X] T024 [US1] In `internal/cli/init.go`, the count of the check after setup in a function tagged `// bondstone: REQ-SET-012`: on the copy that holds the profile, the pins and the views, the check without a base as `check` runs it, its errors and warnings counted into data-model.md `InitPart.Check` (`CheckCounts.Errors`, `.Warnings`), nothing listed and no known violation recorded (depends on T022)
- [X] T025 [US1] In `internal/cli/init.go`, the step that writes or not tagged `// bondstone: REQ-SET-010, REQ-SET-013`: without `--dry-run`, `writeFiles` of `internal/cli/edit.go` with the profile, the pins and the views, filling data-model.md `InitPart.Changes` in that order (`created`, then the lines of `gen`), an error giving exit status 3 (data-model.md, the states of a run); with it, nothing written and `InitPart.DryRun` set. Then `runInit(e *env) *diag.Report` tagged `// bondstone: CMD-init`, chaining T019 to T024 and this step in the order of research.md R1, setting `Report.Init` on every report it gives, an environment error included, with exit status 0 whatever the check counts (depends on T019 to T024)
- [X] T026 [US1] In `internal/diag/init.go`, the text of `init` as contracts/init.md *The order of the text output* gives it, steps 1 to 7, the lines of pins and views written by the writers of `UpdatePart` and `GenPart`, called and not changed; the sentences of steps 5 and 6 in a function of their own tagged `// bondstone: REQ-SET-012`, the components joined as a sentence; a refusal writing the diagnostics and the summary on standard output and `bondstone init: <message>` and its hint on standard error through `WriteRefusal`. `diag.WriteInit(stdout, stderr io.Writer, format string, r *Report)` hands the report to it, and `command` in `internal/cli/command.go` calls `diag.WriteInit` for a report with `Init` set, before its other branches and outside the block of REQ-CFG-038, without a tag and without touching `WriteText` or `WriteJSON` (depends on T002, T025)
- [X] T027 [US1] Run `go test ./cmd/bondstone -run 'TestScripts/req-set-0(08|09|10|11|12)'`, `go test ./internal/cli ./internal/repo ./internal/diag` and `go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|rul-018)'`: each passes, the second run as JSON of every `check` in the `req-set-` scripts included, whose reports have no diagnostic without a hint (REQ-OUT-005). Where one fails, find whether `init` or the script misreads the requirement, and fix that one

**Checkpoint**: `bondstone init --preset starter-cli` in a new repository gives a profile, 14 pins and 11 views, and a check that passes once committed.

---

## Phase 4: User Story 2 - Try init first, and give programs what it did (Priority: P2)

**Goal**: `--dry-run` says everything that `init` would say and writes nothing; `--format json` gives one object as CMD-init's *Machine output* says.

**Independent Test**: The scripts of REQ-SET-013 and REQ-SET-014 and the unit tests of the JSON writer pass.

### Tests for User Story 2

- [X] T028 [P] [US2] Write `testdata/scripts/req-set-013-tried-first.txtar`: the repository of *A new repository on a preset*; `init --preset starter-cli --dry-run`; stdout holds `would create .bondstone/profile.yaml`, the four lines of the profile each indented by two spaces, the 14 pin lines, the view lines with `would write`, and the counts; `! exists .bondstone`; `git status --porcelain` writes nothing; exit status 0
- [X] T029 [P] [US2] Write `testdata/scripts/req-set-014-set-up-as-data.txtar`: the same repository; `init --preset starter-cli --format json`; `"outcome": "ok"`, `target` with `"branch": "main"` and `"from": "current"`, `components` with the preset `starter-cli` at version `1.0.0`, `changes` with `created` for `.bondstone/profile.yaml` and `.bondstone/pins.yaml` and 11 `written`, `pins` with 14 pinned, `check` with 0 errors and 0 warnings; asserted on the text that the JSON writer gives, or compared with a `want.json` of its archive
- [X] T030 [P] [US2] Unit tests of the JSON writer of `InitPart` in `internal/diag/init_test.go`: the keys of CMD-init's *Machine output* in their order; `target`, `profile` and `check` `null` and `refused` with `message` and `hint` without the prefix when refused (data-model.md `InitPart.Refused`, `InitPart.Target`, `InitPart.Profile`, `InitPart.Check`); `components` and `changes` `[]`, never `null`; `dry-run` from `InitPart.DryRun`

### Implementation for User Story 2

- [X] T031 [US2] In `internal/diag/init.go`, with `--dry-run`, `would create` and `would write` in place of `created` and `wrote`, as `new --dry-run` writes them, and the text of the profile after its line, each line indented by two spaces, in a function tagged `// bondstone: REQ-SET-013` (depends on T026, T028)
- [X] T032 [US2] In `internal/diag/init.go`, `writeInitJSON` tagged `// bondstone: REQ-SET-014`: the object of the JSON reports, `version`, `command`, `outcome`, `diagnostics` and `summary`, with the keys of CMD-init's *Machine output*, the diagnostics written by `toJSON` and the pins and views by the JSON writers of `UpdatePart` and `GenPart`, called and not changed; `diag.WriteInit` hands a report to it with `--format json`, an environment error included (depends on T026, T030)
- [X] T033 [US2] Run `go test ./cmd/bondstone -run 'TestScripts/req-set-01[34]'` and `go test ./internal/diag`: each passes; then every `req-set-` script again

**Checkpoint**: An agent shows the user what `init` would write, and reads what it did as data.

---

## Phase 5: User Story 3 - Offer the fix of init like any other (Priority: P3)

**Goal**: The engine has every command that a fix may name, so every fix is offered; `explain` no longer says whether a fix is offered.

**Independent Test**: Every script of REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020, `TestRulesOfThisRepository` and `TestFixCommandsThatAreBuilt` pass.

### Tests for User Story 3

- [X] T034 [US3] Run `go test ./cmd/bondstone -run 'TestScripts/req-rul-020'`: `req-rul-020-a-fix-of-init`, `req-rul-020-a-rule-of-the-library` and `req-rul-020-as-data` (T007) fail on `fix-offered` only, and nothing else does

### Implementation for User Story 3

- [X] T035 [US3] In `internal/config/commands.go`, make `Commands` the list of names without `Built`, as data-model.md *`internal/config`* says, `HasCommand(fix)` becoming `CommandOf(fix) != ""`, and `CommandNames` and `CommandOf` reading the list; correct the comments, which no longer speak of a command that this engine does not have. Its callers `internal/rules/hints.go` and `internal/documents/supersession.go` stay as they are; the tags that exist stay in place (depends on T023)
- [X] T036 [US3] In `internal/cli/explain.go`, in the region of REQ-RUL-020, drop ` (not offered: …)` from the text and the key `fix-offered` from the JSON; the fix is written as written (depends on T035)
- [X] T037 [US3] Run `go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|rul-018|rul-020)|TestRulesOfThisRepository'` and `go test ./internal/cli ./internal/config ./internal/rules ./internal/documents`: each passes, `req-cfg-022-hints-and-fixes.txtar` with its list of commands unchanged. Grep `testdata/scripts/` and `library/**/fixtures/` for `fix-offered` and `not offered`: none is left (depends on T036)

**Checkpoint**: `bondstone explain` of a rule with `fix: bondstone init --dry-run` gives its fix like any other, and a check offers it.

---

## Phase 6: User Story 4 - Build the two packages from one commit (Priority: P4)

**Goal**: `go run ./cmd/dist` builds the engine's archives for six platforms and the library's two archives, from the git objects of one commit, with the same bytes every time, and lists their checksums.

**Independent Test**: The unit tests of `internal/dist` and `TestEnginePackage`, `TestLibraryPackage`, `TestPackagesFromTheCommit` and `TestChecksums` in `cmd/bondstone/package_test.go` pass.

### Tests for User Story 4

- [X] T038 [P] [US4] Unit tests of `internal/dist` in `internal/dist/dist_test.go`, on repositories made with `internal/testrepo`: `EngineVersion` reads `const Engine` of `internal/version/version.go` at the commit; `Build` refuses another version naming both, and a folder that is not empty, writing nothing (contracts/packaging.md); the entries of a tar (data-model.md `Entry.Path`, `Entry.Mode`, `Entry.Body`) sorted by path, with the commit's time, uid and gid 0, no user or group name, mode 0644 or 0755, no entry for a folder; gzip without a name and a time; zip with `Modified` at the commit's time; the library's entries: every file under `library/` below `share/bondstone/library/`, the companion of a folder of `companion/` paired with the adapter whose `tool.name` it is, below `adapters/<adapter>/companion/extension/` and `preset/`, a folder of `companion/` that no adapter names left out, and the license; `SHA256SUMS` as `<64 lowercase hex>  <name>\n` sorted by name
- [X] T039 [P] [US4] Write `TestEnginePackage` in `cmd/bondstone/package_test.go` for the scenarios of REQ-SET-001, building from this repository's HEAD into a temporary folder with `version.Engine`: *The archives*: the six archives of the scenario, each holding exactly the three files, `bin/bondstone` executable, the skill the bytes of `git cat-file blob HEAD:skill/bondstone/SKILL.md`; the engine of the archive for the platform of the test runs `profile check` with exit status 0 in a repository whose profile has `engine: =<version>`, and 3 with `engine: =<version with its patch plus one>`. *Another version*: the version with its patch plus one is refused, naming both, no archive written, an error. Skipped with `-short`
- [X] T040 [P] [US4] Write `TestLibraryPackage` in `cmd/bondstone/package_test.go` for the scenarios of REQ-SET-002: *The archives*: the `.tar.gz` and the `.zip` hold the same files, each file of `library/` at HEAD below `share/bondstone/library/` at the same path, each file of `companion/spec-kit/extension/` and `preset/` below the companion's folders of `adapters/speckit/`, and nothing else but `share/doc/bondstone-library/LICENSE`. *The pins of this repository hold*: the library's package and the engine's archive for the platform of the test, built from HEAD, unpacked into one prefix; `bondstone update --restore` in a git worktree of this repository at HEAD and in a copy of `example/` committed in a repository of its own says that every pinned component is installed as pinned, exit status 0
- [X] T041 [P] [US4] Write `TestPackagesFromTheCommit` in `cmd/bondstone/package_test.go` for the scenarios of REQ-SET-003: *CRLF and a byte-order mark in the checkout*: two local clones of this repository at HEAD, the second with `core.autocrlf=true`, a byte-order mark added to `skill/bondstone/SKILL.md`, `library/packs/adr/pack.yaml` and `companion/spec-kit/extension/extension.yml` in its working tree, and an untracked `library/packs/adr/notes.md`; both packages built in each; every archive the same bytes in both, every file in them with LF and no byte-order mark, no `notes.md`. *Built twice*: both packages built twice from one clone; the same bytes. Skipped with `-short`
- [X] T042 [P] [US4] Write `TestChecksums` in `cmd/bondstone/package_test.go` for *The checksums* of REQ-SET-004: the engine's package for `version.Engine`; `sha256sum -c SHA256SUMS` next to it, or `shasum -a 256 -c` where only that exists, skipped when neither does, reports every archive as OK in order of its name; the file has LF line endings

### Implementation for User Story 4

- [X] T043 [US4] Create `internal/dist/commit.go`: the files of a commit read with `repo.AtCommit`, from the git objects and never the checkout, in a function tagged `// bondstone: REQ-SET-003`; and `internal/dist/archive.go`: the tar.gz and zip writers of research.md R7 *Same bytes* over data-model.md `Entry`, in a function, or two, tagged `// bondstone: REQ-SET-003` (depends on T038)
- [X] T044 [US4] Create `internal/dist/engine.go`: `EngineVersion(r *repo.Repo) (string, error)` and the refusal of another version, tagged `// bondstone: REQ-SET-001`; and the build of the engine, tagged `// bondstone: REQ-SET-001`: `go.mod`, `go.sum`, `cmd/` and `internal/` of the commit written into a temporary folder, `go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" ./cmd/bondstone` with `CGO_ENABLED=0` for each of data-model.md `Platforms`, and the entries `bin/bondstone[.exe]` (0755), `share/bondstone/skill/bondstone/SKILL.md` and `share/doc/bondstone/LICENSE` (depends on T043)
- [X] T045 [US4] Create `internal/dist/library.go`, tagged `// bondstone: REQ-SET-002`: every file under `library/`, the companions paired by `tool.name` read from each adapter's manifest, and `share/doc/bondstone-library/LICENSE`; no Go file names Spec Kit (research.md R7, REQ-ADP-010) (depends on T043)
- [X] T046 [US4] Create `internal/dist/sums.go`, tagged `// bondstone: REQ-SET-004`, writing `SHA256SUMS` over the archives that one run wrote; then `Build(root, commit, engine, library, out string) ([]string, error)` in `internal/dist/dist.go`, without a tag, refusing a folder that is not empty and calling T043 to T046; and `cmd/dist/main.go` with `-o`, `-engine`, `-library` and `-commit` (HEAD by default), the lines, messages and exit statuses of contracts/packaging.md, without a tag (depends on T044, T045)
- [X] T047 [US4] Run `go test ./internal/dist` and `go test ./cmd/bondstone -run 'TestEnginePackage|TestLibraryPackage|TestPackagesFromTheCommit|TestChecksums'`, then `go run ./cmd/dist -o <scratch folder> -engine 1.0.0 -library 1.0.0` and `sha256sum -c SHA256SUMS` there, as quickstart.md says: each passes. Note how much longer `go test ./...` takes than at T001

**Checkpoint**: Two builds of one commit give the same archives, whatever the checkout holds.

---

## Phase 7: User Story 5 - Install with one command, or with Homebrew (Priority: P5)

**Goal**: `install.sh` and `install.ps1` install either package into one prefix after verifying it; Homebrew formulae do the same; a clean installation on three platforms ends with a passing check.

**Independent Test**: The unit tests of `Formula` and `TestInstallScripts` pass; `install/test.sh` passes on Linux without Go on `PATH`; `.github/workflows/packages.yml` passes on Linux, macOS and Windows, its job `brew` included.

### Tests for User Story 5

- [X] T048 [P] [US5] Unit tests of `Formula` in `internal/dist/formula_test.go`: `bondstone` with `on_macos` and `on_linux`, `on_arm` and `on_intel`, each with `<url-base>/<archive>` and the SHA-256 that `SHA256SUMS` gives it, installing `bin/bondstone`, `share/bondstone/skill` and the license; `bondstone-library` with `depends_on "bondstone"`, installing `share/bondstone/library` into `share/"bondstone"`; the version in each (research.md R10)
- [X] T049 [P] [US5] Write `TestInstallScripts` in `cmd/bondstone/package_test.go`, with the packages of HEAD built once for the test, one subtest per scenario of REQ-SET-005: *Engine and library from a folder* (`sh install/install.sh`, then `library` with the prefix's `bin` first on `PATH`; the files of the scenario exist and `bondstone packs` lists the library from the prefix; status 0 each); *A newer library replaces the older one* (the library's package for 1.1.0 built with `-library 1.1.0` from a clone of this repository with `library/bridges/change-cli` removed and committed; afterwards no `bridges/change-cli/` in the prefix and none in `bondstone packs`); *A checksum that does not match* (one byte of the engine's archive for the platform of the test changed; the message, every file of the prefix with its bytes and time as before, a status other than 0); *PowerShell on Windows* (`install.ps1 -Version … -From … -Prefix …`, then `library`; `bondstone.exe` runs and `bondstone packs` lists the library from the prefix), run only on Windows, the three others where `sh` exists. Skipped with `-short`

### Implementation for User Story 5

- [X] T050 [US5] Create `install/install.sh` (POSIX sh), with `# bondstone: REQ-SET-005` above the part that installs, as research.md R9 and contracts/packaging.md say: one line naming the repository `bondstone/bondstone`; `library`, `--version`, `--from`, `--prefix`; the latest version from `git ls-remote --tags` without a pre-release part; the platform from `uname`; verify with `sha256sum` or `shasum -a 256`, unpack in a temporary folder, and only then replace the files of the prefix, the library's folder as a whole; `installed <package> <version> into <prefix>` and the line about `PATH`; `install: <reason>` on stderr and exit 1, changing nothing (depends on T046)
- [X] T051 [US5] Create `install/install.ps1` (PowerShell 5.1 and 7), with `# bondstone: REQ-SET-005` above the part that installs, doing what T050 does with `-Version`, `-From`, `-Prefix`, `$env:PROCESSOR_ARCHITECTURE`, `Get-FileHash` and `%LOCALAPPDATA%\Programs\bondstone` by default (depends on T046)
- [X] T052 [US5] Run `go test ./cmd/bondstone -run TestInstallScripts`: the subtests that run on this machine pass (depends on T049 to T051)
- [X] T053 [US5] Create `internal/dist/formula.go` with `Formula(pkg, version string, sums map[string]string, urlBase string) string` tagged `// bondstone: REQ-SET-006`, from a template in the file; `go run ./cmd/dist formula engine|library <version> <SHA256SUMS> <url-base>` in `cmd/dist/main.go`, without a tag. `go test ./internal/dist` passes (depends on T048)
- [X] T054 [US5] Create `install/test.sh <engine folder> <library folder>` with `# bondstone: REQ-SET-016` above its steps and a header comment that names acceptance 19, *Installation*, and the scenarios *Installation* and *The fixtures of the installed library* of REQ-SET-016, as research.md R12 says: it fails unless neither `go` nor `bondstone` is on `PATH`; installs the engine, then the library, into a new prefix with `install.sh`, or `pwsh install/install.ps1` on Windows; in a new git repository on `main`, copies the skill into `.claude/skills/bondstone/`, runs `specify init`, `specify extension add --dev` and `specify preset add --dev` from `<prefix>/share/bondstone/library/adapters/speckit/companion/`, `bondstone init --preset starter-cli --adapter speckit`, `git add -A`, `git commit` and `bondstone check`; checks that the skill and the companion's commands are where their tools read them and that the check reports nothing; then `bondstone pack test` on every folder of `<prefix>/share/bondstone/library/packs/`, `bridges/`, `adapters/` and `presets/`; it stops at the first step that fails, saying which (depends on T050, T051)
- [X] T055 [US5] Create `.github/workflows/packages.yml`, `workflow_call` with the inputs `engine-version` and `library-version` (contracts/packaging.md): `build` on Linux with Go, uploading the artifacts `engine` and `library`; `install` on `ubuntu-latest`, `macos-latest` and `windows-latest` without `setup-go`, every folder that holds `go` dropped from `PATH`, Spec Kit at the version that the adapter's `tool.tested` names from `uv`, running `install/test.sh`; `brew` on macOS, writing both formulae with `dist formula` and `file://` URLs into a tap made with `brew tap-new --no-git`, `brew install` of both, and `bondstone packs --format json` giving `<HOMEBREW_PREFIX>/share/bondstone/library` as the library and listing its components (*Both formulae* of REQ-SET-006). In `.github/workflows/ci.yml`, call it on every push and pull request with the engine's version for both. No tag (depends on T053, T054)
- [X] T056 [US5] Run `install/test.sh` on this machine on packages of HEAD, with `PATH` stripped of `go` and of any `bondstone`, and Spec Kit as `scripts/build-v1.sh` installs it: every step passes. Do not push: say to the user that `packages.yml` runs on Linux, macOS and Windows at the next push of the branch, and, once the user has pushed, read its runs with `gh run list` and `gh run view` and fix what fails (depends on T055)

**Checkpoint**: A machine without Go goes from two archives to a repository that passes its check.

---

## Phase 8: User Story 6 - Publish a package when the user pushes its tag (Priority: P6)

**Goal**: The release workflow runs only on `v<version>` and `library-v<version>`, refuses a wrong version, installs on three platforms before it publishes, and writes the tap's formula only without a pre-release part.

**Independent Test**: The unit tests of `Tag` and `TestReleaseWorkflow` pass; the user's scratch runs show the four scenarios of REQ-SET-007 and `brew install` from the scratch tap.

### Tests for User Story 6

- [X] T057 [P] [US6] Unit tests of `Tag` in `internal/dist/tag_test.go`, one per row of contracts/packaging.md for `tag`: `v1.0.0` on a commit at 1.0.0 gives data-model.md `Plan.Package` `engine`, `Plan.Version` `1.0.0`, `Plan.Prerelease` `false`; `library-v1.1.0-rc.1` gives `library`, `1.1.0-rc.1`, `true`; `v1.1.0-rc.1` on a commit at 1.1.0-rc.1 gives a pre-release of the engine; `v1.0.1` on a commit at 1.0.0 names both versions; `v1`, `release-1.0.0` and `library-v1.0` are neither form
- [X] T058 [P] [US6] Write `TestReleaseWorkflow` in `internal/dist/release_test.go`, reading `.github/workflows/release.yml` as YAML, for the rules of REQ-SET-007 that hold without credentials: its only trigger is `push` with `tags: ['v*', 'library-v*']`; `plan` runs `dist tag` and fails when the release exists; `packages` needs `plan` and calls `packages.yml`; `publish` needs `packages`, creates the release in `vars.RELEASE_REPOSITORY || github.repository` with the archives, `SHA256SUMS`, `install.sh` and `install.ps1`, and `--prerelease` for a pre-release; `tap` needs `publish`, runs only when `prerelease` is `false`, and writes into `vars.TAP_REPOSITORY || 'bondstone/homebrew-tap'` with `secrets.TAP_TOKEN` (contracts/packaging.md *`release.yml`*)

### Implementation for User Story 6

- [X] T059 [US6] Create `internal/dist/tag.go` with `Tag(tag, engine string) (Plan, error)` tagged `// bondstone: REQ-SET-007`, and `go run ./cmd/dist tag <tag>` in `cmd/dist/main.go`, without a tag, printing `package=`, `version=` and `prerelease=` one per line for `$GITHUB_OUTPUT`, with the messages and statuses of contracts/packaging.md. `go test ./internal/dist -run TestTag` passes (depends on T057)
- [X] T060 [US6] Create `.github/workflows/release.yml` as research.md R11 and contracts/packaging.md say, with the jobs `plan`, `packages`, `publish` and `tap`, the settings `RELEASE_REPOSITORY`, `TAP_REPOSITORY`, `TAP_TOKEN` and `RELEASE_TOKEN`, and the repository line of `install.sh` and `install.ps1` set to the release's repository before they are attached. `go test ./internal/dist -run TestReleaseWorkflow` passes (depends on T055, T058, T059)
- [X] T061 [US6] With the user, as User Story 6 of spec.md says, run `.github/workflows/release.yml` end to end: write for the user the steps to make a scratch copy of this repository and a scratch tap under their own account, with the variables `RELEASE_REPOSITORY` and `TAP_REPOSITORY` and the secret `TAP_TOKEN`, and to push `v1.0.0`, `library-v1.0.0`, `v1.1.0-rc.1` on a commit whose engine's version is 1.1.0-rc.1, and `v1.0.1` on a commit at 1.0.0, then `brew install <user>/<tap>/bondstone <user>/<tap>/bondstone-library`. Push no tag and create no repository yourself. Once the user has run them, read the runs with `gh` and check each scenario of REQ-SET-007: the releases and their assets, the pre-release marked and without a formula, `v1.0.1` failed in `plan` with both versions named and nothing published; and that `bondstone packs --format json` from the scratch tap's install gives the Homebrew library. Fix what fails; nothing is published under `bondstone/`. Tell the user to delete the scratch repositories afterwards (depends on T060). Run on 2026-12-18 at the user's request, who made the tap's token: the agent made both scratch repositories under the user's own account and pushed the four tags there, and no tag to this repository. All four scenarios hold, and Homebrew installed both formulae from the scratch tap on Linux and macOS

**Checkpoint**: A tag pushed by the user is the only way a package is published, and the scratch runs have shown it.

---

## Phase 9: User Story 7 - Say how to install, set up and integrate (Priority: P7)

**Goal**: A README says how to install, set a repository up, adopt, install the skill and the companion, and integrate with hooks and CI, and tests prove each command and example; the skill sets bondstone up when the user asks.

**Independent Test**: `TestReadmeCommands`, `TestReadmeGitHooks`, `TestReadmeStopHook`, `TestReadmeCI` and `TestSkill`, `TestSkillNamesNoMethod` and `TestSkillOfThisRepository` pass.

### Tests for User Story 7

- [X] T062 [P] [US7] Write `cmd/bondstone/readme_test.go`, the tests that hold REQ-SET-015, which has no code of its own, each carrying `// bondstone: REQ-SET-015` and a comment naming its scenario: `TestReadmeCommands` (*The commands of the README*: every line of a code block that starts with `bondstone `, after `$ ` or a shell's control word such as `if`, `then`, `&&` or `||`, is parsed by `cli.ParseOnly` without a command-line error); `TestReadmeGitHooks` (*The git hooks of the README*: a repository set up with `init --preset starter` on an installed library and committed, with a bare `origin` holding `main`, the blocks whose first line is `# .git/hooks/pre-commit` and `# .git/hooks/pre-push` installed, a decision without `Consequences` committed and refused, then committed and pushed with it; each hook's output names what the check reported); `TestReadmeStopHook` (*The stop hook of the README*: the command of the agent stop hook block on a branch `work` with the decision uncommitted, ending with status 2 and the diagnostic on standard error, then with status 0 once the section is written); `TestReadmeCI` (*The CI of the README*: the CI block read as YAML has `fetch-depth: 0`, `bondstone update --restore` before `bondstone check`, the base from the branch that a pull request goes to, and none from the target branch). Hooks and the stop hook run only where `sh` exists
- [X] T063 [P] [US7] In `TestSkill` in `cmd/bondstone/skill_test.go`, add the subtest *Setting a repository up* of REQ-AGT-011: the `description` names `.bondstone/profile.yaml` and setting bondstone up; the body names `bondstone packs`, `bondstone init --dry-run`, `bondstone init`, `bondstone baseline` and `bondstone baseline --adopted` in this order of first mention, in a part that says it applies only when the repository has no profile and the user asks for it

### Implementation for User Story 7

- [X] T121 [US7] Make `bondstone packs` run in a repository without a profile, listing every copy as available, since the README, the skill and the hint of `init` send there before `init` (REQ-CMP-013, scenario *No profile yet*, script `req-cmp-013-no-profile-yet.txtar`; CMD-packs). Found while implementing; the user agreed on 2026-12-17 that this build changes it and lists CAP-components under `modifies` and CMD-packs under `delivers-commands`
- [X] T064 [US7] Add `ParseOnly(args []string) error` to `internal/cli/cli.go`, which runs `command` with no function to run, and in `command` in `internal/cli/command.go` return after every check of the command line and before `open` when there is none, without a tag and outside the block of REQ-CFG-038 (research.md R13)
- [X] T065 [US7] Write `README.md` at the root, as REQ-SET-015 and research.md R13 say: install the engine and the library with `install.sh`, `install.ps1` and Homebrew; set a repository up with `bondstone packs`, `bondstone init --dry-run` and `bondstone init`; adopt bondstone in a repository with documents with `bondstone baseline` and `bondstone baseline --adopted`; install the skill from `<prefix>/share/bondstone/skill/bondstone/` and the companion with `specify extension add --dev` and `specify preset add --dev` from `<prefix>/share/bondstone/library/adapters/speckit/companion/`; say that bondstone installs no hook; the pre-commit and pre-push hooks, each a code block whose first line names its file; the agent stop hook as a `.claude/settings.json` block whose command is `bondstone check --base >&2 || exit 2`; the CI workflow; and a pointer to `docs/format.md` for those who write their own packs, bridges, adapters and presets. It cites no section, principle or decision number of `docs/design.md` (depends on T064)
- [X] T066 [US7] In `skill/bondstone/SKILL.md`, add the part for a repository without `.bondstone/profile.yaml`, in the order of REQ-AGT-011: only when the user asks; `bondstone packs`, a choice with the user of presets, adapters, managed folders and code globs, `bondstone init --dry-run`, `bondstone init`, a commit; when the check then reports errors or warnings in documents that existed before, ask whether to fix them or to record them with `bondstone baseline`; once merged, `bondstone baseline --adopted` only when the user agrees; and make its `description` say that it is used in a repository that has `.bondstone/profile.yaml`, and when the user asks to set bondstone up in one that has none. Keep the order of first mention that *The steps* asks. Copy it to `.claude/skills/bondstone/SKILL.md`
- [X] T067 [US7] Run `go test ./cmd/bondstone -run 'TestReadme|TestSkill'`: each passes (depends on T062, T063, T065, T066)

**Checkpoint**: A person or an agent finds in the README and the skill how to install, set up, adopt and integrate, and every example in them works.

---

## Phase 10: User Story 8 - Show that the library works with any tool, or none (Priority: P8)

**Goal**: A repository on `starter-cli` passes with bugs and no adapter, and with Spec Kit; only the adapter names Spec Kit; every rule of the library has a fixture.

**Independent Test**: The scripts of REQ-ADP-010 and acceptance 11, `TestOnlyTheAdapterNamesSpecKit` and `TestEveryRuleHasAFixture` pass.

### Tests for User Story 8

- [X] T068 [P] [US8] Write the scripts of REQ-ADP-010, each with its base built as AGENTS.md says and `exec bondstone gen` before each commit:
  - `testdata/scripts/req-adp-010-without-an-adapter.txtar`: `extends: [starter-cli@^1.0]`, `code: {include: ["src/**"]}`, pins that `bondstone update` wrote; on `main` an active capability with an active requirement tagged in `src/`, a command, a planned release and the views; on `work` the tagged code and the requirement changed, a fixed bug that delivers the requirement and says its cause, listed in the planned release; `check --base=main` reports nothing, exit status 0
  - `req-adp-010-with-spec-kit.txtar`: the same with `adapters: [speckit@^1.0]` and its pin, the change being `specs/001-snooze/` with a spec naming the capability under `modifies` and the requirement under `delivers`, a plan and a task list whose every task is ticked, listed in the planned release in place of the bug; `check --base=main` reports nothing, exit status 0
- [X] T069 [P] [US8] Write `testdata/scripts/acceptance-11-without-an-adapter.txtar`, `# Acceptance: 11. Any tool` and `# Without an adapter, with bugs as change records: without-an-adapter`, and `acceptance-11-with-spec-kit.txtar`, `# Acceptance: 11. Any tool` and `# With the Spec Kit adapter and a feature: with-spec-kit`, each on the repository and change of the scenario of REQ-ADP-010 of the same name, written again in its own archive, comparing `check --base=main --format json` with an expanded `want.json` of its archive (`rev`, `expand`): no diagnostic, exit status 0
- [X] T070 [P] [US8] Write `TestOnlyTheAdapterNamesSpecKit` in `cmd/bondstone/repository_test.go`, carrying `// bondstone: REQ-ADP-010` and naming *Only the adapter names Spec Kit* and the last sentence of acceptance 11: the manifests and templates of every component of `library/` but `adapters/speckit`, and every Go file of `internal/` and `cmd/` whose name does not end in `_test.go`, hold no `Spec Kit`, `speckit` or `spec-kit` in any case
- [X] T071 [P] [US8] Write `TestEveryRuleHasAFixture` in `cmd/bondstone/repository_test.go`, carrying `// bondstone: REQ-FXT-010` and naming *The library*: for each pack, bridge, preset and adapter of `library/`, a fixture whose `expect` holds no error or warning; each rule of a pack, a bridge or a preset named by its full name in the `expect` of a fixture of its own component, a diff rule only in one with a `base/`

### Implementation for User Story 8

- [X] T072 [US8] Run `go test ./cmd/bondstone -run 'TestScripts/(req-adp-010|acceptance-11)|TestOnlyTheAdapterNamesSpecKit|TestEveryRuleHasAFixture'`: each passes. Where a script fails because the engine misreads a requirement, fix the engine; where only a change of a component of `library/` would make a test pass, such as a missing fixture or a name of Spec Kit, stop and bring it to the user, and only with the user's agreement does the component change and get installed and pinned again here and in `example/` as AGENTS.md says (depends on T068 to T071)

**Checkpoint**: The library works with Spec Kit or without it, and every rule of it is shown to fire.

---

## Phase 11: User Story 9 - Make the format reference match the engine (Priority: P9)

**Goal**: A test keeps the tables, keys, traits, selectors, requirements, placeholders, commands and built-in checks of `docs/format.md` the same as what the engine reads and writes.

**Independent Test**: `TestFormatReference` passes.

### Tests for User Story 9

- [X] T073 [US9] Write `TestFormatReference` in `cmd/bondstone/format_test.go`, carrying `// bondstone: REQ-CFG-042` and naming *The tables and the engine agree*: the first column of each table of keys of sections 3 to 9 and 13 of `docs/format.md` against the keys that `config.Vocabulary()` gives for that file and part, and the fixture's keys; the traits, selectors, requirements of each kind of rule, placeholders and commands of a fix that the text lists against the engine's; the table of built-in checks against `diag.Checks`, each in its area with its default severity (research.md R15)

### Implementation for User Story 9

- [X] T074 [US9] Create `internal/config/vocabulary.go` with `Vocabulary() map[string][]string`, built from the key lists that `internal/config` already holds, its traits, selector keys, requirements per kind, placeholders and `Commands`, without a tag and without changing those lists; export the keys of `internal/fixtures/read.go` (`fixtureKeys`, `entryKeys`) the same way, without changing their values (data-model.md *`internal/config`* `Vocabulary`) (depends on T035)
- [X] T075 [US9] Run `go test ./cmd/bondstone -run TestFormatReference`, and correct `docs/format.md` wherever it differs from the engine, `fix-offered` and any word that a command comes later included, until it passes; never change the engine to fit the reference without bringing it to the user (depends on T073, T074)

**Checkpoint**: What an author of a pack reads in `docs/format.md` is what the engine does.

---

## Phase 12: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: set a repository up with `bondstone init`, offer every fix, and be built, installed and published as two packages.

- [X] T076 Run `go test ./...`: every test passes, the scripts of earlier builds included. Where one fails, find whether the engine misreads a requirement and fix it, or bring it to the user (depends on T075)
- [X] T077 [P] Move what the engine can do from now on from the full profile to the active one: this repository's profile has been the full one since build adapter, and `init` reads no key of its own, so no key moves. In the comment at the top of `.bondstone/profile.yaml`, say that `bondstone init` writes a starting profile such as the first lines of this one in a repository that has none and never writes over one, and that every fix of a rule is now offered, since the engine has every command a fix may name. Change no severity, waiver or `not-documents` entry
- [X] T078 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*`, as it does; run it and `go test ./cmd/bondstone -run TestFixturesOfTheLibrary`, and see none failing and none that cannot run. Where a fixture fails because this build changed what it reports, such as a fix of `init` now offered, fix its files, never a manifest or a template, so that no pin moves; where only a change of a manifest, a template or a view would make it pass, stop and bring the failure to the user, and only with the user's agreement does the component change and get installed and pinned again here and in `example/` as AGENTS.md says. In the header comment of `scripts/verify.sh`, keep the list of fixtures that it cannot run, or that there is none, true (depends on T076)
- [X] T079 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Build and run* gains `bondstone init` with `--preset`, `--adapter` and `--dry-run`, `go run ./cmd/dist -o <folder> -engine <v> -library <v>`, `go run ./cmd/dist tag <tag>` and `install/test.sh`; *Tests* names `req-set-` among the scripts that `TestScripts` holds to hints, `init` among the editing commands that it never runs again, the Go tests `TestEnginePackage`, `TestLibraryPackage`, `TestPackagesFromTheCommit`, `TestChecksums`, `TestInstallScripts`, `TestReadme…`, `TestFormatReference`, `TestOnlyTheAdapterNamesSpecKit` and `TestEveryRuleHasAFixture` with the scenarios they hold, the unit tests of `internal/dist`, and that `install/test.sh` and the job `brew` run only in CI; *Tag text* says that REQ-SET-015, REQ-ADP-010, REQ-FXT-010 and REQ-CFG-042 are tagged on those tests and REQ-SET-016 on `install/test.sh`; *git* says that `init` runs `symbolic-ref -q refs/remotes/origin/HEAD` and `symbolic-ref -q HEAD` and nothing else, and that `dist` reads a commit with `ls-tree` and `cat-file --batch` as `repo.AtCommit` does
  - `specs/016-library/quickstart.md`, where a count, a line, a test name or an output differs from what the engine writes
- [X] T080 *Every diagnostic has a hint* of REQ-OUT-005 in `docs/capabilities/CAP-output.md` lists the capabilities whose scripts it holds, and CAP-setup was not among them, while `hintedScripts` holds `req-set-` (T003). The user agreed on 2026-12-17 that this build adds CAP-setup to that list: `specs/016-library/spec.md` lists CAP-output under `modifies`, and T120 updates the scenario
- [X] T081 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, `init` among them, and nothing beyond saying that `init` exists (spec.md *Out of Scope*):
  - In `companion/spec-kit/extension/by-hand.md`: the opening lists `bondstone init` among the commands that exist, saying that it sets a repository without a profile up, writing a starting profile, pins and views, never over a profile, and that `--dry-run` shows what it would write; drop the words that a fix's command may not be offered; *Steps* gains a row *Set a repository up*: `bondstone init`, which exists, run only when the user asks, after `bondstone packs` and `bondstone init --dry-run`
  - In `companion/spec-kit/extension/commands/` and `companion/spec-kit/preset/commands/`: where a command stops because `.bondstone/profile.yaml` does not exist, say that `bondstone init` sets one up when the user asks. Change nothing else
- [X] T082 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-specify/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T081 wrote, so that finish uses them when this build ends, and that `.claude/skills/bondstone/SKILL.md` is still the copy of `skill/bondstone/SKILL.md` (depends on T066, T081)
- [X] T083 Run `bondstone gen` at the root and on a copy of `example/` after T077–T082, since documents changed, and copy back and commit what it writes (depends on T079, T082)
- [X] T084 [P] Check that `.github/workflows/ci.yml` runs `go test ./...` on Linux, macOS and Windows and on Linux with git 2.25 (`ubuntu:20.04`), and calls `packages.yml` (T055), so that the scripts of CRLF and byte-order marks, the `[windows]` lines of *From a subfolder*, `TestInstallScripts` with PowerShell and `install/test.sh` run on each, as the Done When of spec.md asks; change nothing if it does, and say what is missing otherwise
- [X] T085 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01` and `bondstone check` at the root, and the check of the example as `scripts/verify.sh` runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, by an offered fix, or by running `bondstone gen`, until both report no error and no warning, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, CAP-setup a draft, CMD-init planned, ADR-074 to ADR-077 proposed, and this feature, implemented and in no release. A `starter/living-specs-updated` or `starter-cli/references-updated` on a capability or a command that this build does not modify means a region tagged for it was edited: undo that edit, or bring it to the user. Never add a severity, `ignore`, a waiver, a known violation, a trailer or a `not-documents` entry, and never run `bondstone update` or `bondstone baseline`, to make the check pass: ask the user instead (depends on T077, T078, T083)
- [X] T086 Run the tests, the commands and the expectations of `specs/016-library/quickstart.md`, the build and install by hand included (14 pins, 11 views, `bondstone check reports 0 errors and 0 warnings.`, an empty check), `git status --porcelain` unchanged by them; then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T085 leaves to the Documents phase and finish; the working tree holds no file that the runs wrote (depends on T076–T085)

---

## Phase 13: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release, and accepts ADR-074, ADR-075, ADR-076 and ADR-077 only when the user agrees. ADR-025, ADR-026, ADR-029, ADR-033, ADR-034, ADR-037 and ADR-061 are accepted already.

The implementing tasks above tagged the code of every requirement. Statuses move with `bondstone status <id> <status>`, from a binary built and installed into a scratch prefix as AGENTS.md says, with `-C` at the root of this repository: `planned` to `active` for REQ-SET-001 to REQ-SET-016, REQ-ADP-010, REQ-CFG-042 and REQ-FXT-010, `draft` to `active` for CAP-setup, and `planned` to `experimental` for CMD-init. `bondstone status` writes the views each step makes stale; run `bondstone gen` only where the check offers it. Where `bondstone status` refuses, it lists the errors the step would add: fix those, or reopen the task that implements the node, never edit the status by hand to get past it. After each activation, `bondstone check --base=bondstone-v01` reports no `code.uncovered` and no `history.step` for the node; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened. The capabilities and references say what they promise in their own words, citing no section, principle or decision number of `docs/design.md` or `docs/format.md`.

- [X] T087 Update CAP-setup in `docs/capabilities/CAP-setup.md` so that it says what was built: drop the duplicated heading `## Purpose`, and correct in place every requirement and scenario of REQ-SET-001 to REQ-SET-016 whose wording the implementation showed to be wrong or unclear, such as a line of `init`'s output, a message of a refusal, what an archive holds, an option of the install scripts, or what the workflow does and in which job
- [X] T088 Update CAP-adapters in `docs/capabilities/CAP-adapters.md` so that it says what was built: REQ-ADP-010 and its three scenarios as their scripts and `TestOnlyTheAdapterNamesSpecKit` run them
- [X] T089 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-022 and *A fix for each command*, every fix offered; REQ-CFG-042 and *The tables and the engine agree*, as `TestFormatReference` compares them
- [X] T090 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: REQ-FXT-010 and *The library*, as `TestEveryRuleHasAFixture` reads it
- [X] T091 Update CAP-rules in `docs/capabilities/CAP-rules.md` so that it says what was built: REQ-RUL-018 and *A fix that init makes possible*, REQ-RUL-020 and *A fix of init*, `explain` without `fix-offered`, as their scripts run
- [X] T092 Update CAP-agents in `docs/capabilities/CAP-agents.md` so that it says what was built: REQ-AGT-011, *Only commands that exist* with no command that comes later, and *Setting a repository up* as the skill now says it
- [X] T093 Update the reference `docs/cli/CMD-init.md` to match the code: the synopsis, the options, the profile, the lines of the text output in the order of contracts/init.md, the message of a component not found as the loader gives it, the refusals and their hints, the JSON with its keys in order, the exit statuses, and every example as `init` writes it on the repository of *A new repository on a preset*; then move it to experimental with `bondstone status CMD-init experimental`
- [X] T094 Update the reference `docs/cli/CMD-check.md` to match the code: a fix is offered for every rule that has one, not only when this engine has its command, in the text and in the description of `fix` under *Machine output*; check every example against what `check` writes. CMD-check is `experimental` and stays so
- [X] T095 Update the reference `docs/cli/CMD-profile-check.md` to match the code: the commands that a fix may name, `init` among them, and every example against what `profile check` writes. CMD-profile-check is `experimental` and stays so
- [X] T096 Update the reference `docs/cli/CMD-explain.md` to match the code: no `fix-offered` in the JSON and no `not offered` in the text, and its examples, one with a fix of `init`, as `explain` writes them. CMD-explain is `experimental` and stays so
- [X] T097 Activate REQ-SET-001 and CAP-setup in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-001 active` and `bondstone status CAP-setup active`, in the order that `bondstone status` accepts; T044 tagged its code
- [X] T098 Activate REQ-SET-002 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-002 active`; T045 tagged its code
- [X] T099 Activate REQ-SET-003 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-003 active`; T043 tagged its code
- [X] T100 Activate REQ-SET-004 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-004 active`; T046 tagged its code
- [X] T101 Activate REQ-SET-005 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-005 active`; T050 and T051 tagged its code
- [X] T102 Activate REQ-SET-006 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-006 active`; T053 tagged its code
- [X] T103 Activate REQ-SET-007 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-007 active`; T059 tagged its code
- [X] T104 Activate REQ-SET-008 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-008 active`; T017, T018 and T021 tagged its code
- [X] T105 Activate REQ-SET-009 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-009 active`; T019 tagged its code
- [X] T106 Activate REQ-SET-010 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-010 active`; T022 and T025 tagged its code
- [X] T107 Activate REQ-SET-011 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-011 active`; T020 tagged its code
- [X] T108 Activate REQ-SET-012 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-012 active`; T024 and T026 tagged its code
- [X] T109 Activate REQ-SET-013 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-013 active`; T025 and T031 tagged its code
- [X] T110 Activate REQ-SET-014 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-014 active`; T032 tagged its code
- [X] T111 Activate REQ-SET-015 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-015 active`; T062 tagged the tests that hold it
- [X] T112 Activate REQ-SET-016 in `docs/capabilities/CAP-setup.md` with `bondstone status REQ-SET-016 active`; T054 tagged `install/test.sh`
- [X] T113 Activate REQ-ADP-010 in `docs/capabilities/CAP-adapters.md` with `bondstone status REQ-ADP-010 active`; T070 tagged the test that holds it
- [X] T114 Activate REQ-CFG-042 in `docs/capabilities/CAP-configuration.md` with `bondstone status REQ-CFG-042 active`; T073 tagged the test that holds it
- [X] T115 Activate REQ-FXT-010 in `docs/capabilities/CAP-fixtures.md` with `bondstone status REQ-FXT-010 active`; T071 tagged the test that holds it
- [X] T116 REQ-CFG-022 in `docs/capabilities/CAP-configuration.md` is active already. Check that its tags in `internal/config/rules.go`, `requirements.go` and `selectors.go` are unchanged in place, and leave its status
- [X] T117 REQ-RUL-018 in `docs/capabilities/CAP-rules.md` is active already. Check that its tags in `internal/rules/hints.go` are unchanged in place, and leave its status
- [X] T118 REQ-RUL-020 is active already. Check that its tags in `internal/cli/explain.go` are unchanged in place, and leave its status
- [X] T119 REQ-AGT-011 in `docs/capabilities/CAP-agents.md` is active already. Check that `TestSkill` still carries `bondstone: REQ-AGT-011`, and leave its status
- [X] T120 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: *Every diagnostic has a hint* of REQ-OUT-005 names CAP-setup among the capabilities whose scripts `TestScripts` holds, as `hintedScripts` does since T003, with `init` an editing command whose later check runs again instead. REQ-OUT-005 is active already: check that its tags in `internal/diag/checks.go` are unchanged in place and that no other region of CAP-output changed, and leave its status. It may run at any time in this phase, before the activations

---

## Phase 14: Audit

**Purpose**: What the audit of the build found missing, closed in this build. CI's first run of `packages.yml` on the branch failed on Linux and Windows, which T056 asks to fix.

- [X] T122 [US5] In `install/test.sh`, run `specify init` with `--ignore-agent-tools`: Spec Kit 1.4.5 refuses `--integration claude` when Claude Code is not on `PATH`, as on a clean machine, and with the option it still writes `.claude/skills/`. Run `install/test.sh` on packages of HEAD with `go`, `bondstone` and `claude` off `PATH`: every step passes
- [X] T123 [US5] In `.github/workflows/packages.yml`, take `go` off `PATH` without taking `bash` and `git` with it: a folder that holds only Go's tools is left out, and any other folder that holds `go` is replaced by a folder of links to everything else in it, since on `ubuntu-latest` go lies beside bash
- [X] T124 [US5] Read `SHA256SUMS` as if every line ended in LF and without a byte-order mark: in `install/install.sh`, where a CR kept the archive's name from matching and a byte-order mark stuck to the first checksum, the mark compared and dropped as bytes with `od` and `tail -c +4` and every CR read as LF with `tr`, since the awk of macOS reads UTF-8 and takes `\357\273\277` in a pattern for three characters, which CI found; in `dist.ParseSums`, through `text.NewSource`, with its unit test for LF, CRLF, CR and a byte-order mark. Say so in REQ-SET-005, with the scenario *Checksums with CRLF and a byte-order mark* and its subtest of `TestInstallScripts`, which fails on the script of HEAD. `install.ps1` reads it with `Get-Content`, which already does
- [X] T125 [US1] Say in REQ-SET-010 and in CMD-init that `init` deletes, as `gen` does, a generated file that no view makes, and lists it as `deleted`, also under `changes` of *Machine output*; write the scenario *A generated file that no view makes* and `testdata/scripts/req-set-010-a-generated-file-that-no-view-makes.txtar`
- [X] T126 In *A rule of the library* of REQ-RUL-020, drop ", offered by this engine", which `explain` no longer says
- [X] T127 [US6] In `.github/workflows/release.yml`, give the job `tap` the concurrency group `homebrew-tap`, without cancelling one in progress, so that `v<version>` and `library-v<version>` pushed together write their formulae one after the other instead of the second push to the tap being rejected; `TestReleaseWorkflow` checks the group
- [X] T128 [US9] With the user's agreement on 2026-12-18, give the keys of a type of an adapter one list, `adapterTypeKeys` in `internal/config/adapters.go`, which `readAdapterType` refuses every other key by, with the same message, and which `config.Vocabulary` gives `TestFormatReference`, in place of a copy kept by hand; the scripts of REQ-ADP-002 pass unchanged

---

## Phase 15: No Homebrew

**Purpose**: The user decided on 2026-12-18, after the scratch runs of T061 had shown both formulae to work, to publish without Homebrew for now. This phase takes out what T048, T053, T055, T060, T102 and T127 built for it, and the part of T124 that only the formulae used; the commit 41c38ab holds all of it, for when Homebrew is wanted.

- [X] T129 [US5] Remove `Formula`, `ParseSums` and their tests from `internal/dist/`, `formula` from `cmd/dist/main.go`, the job `brew` from `.github/workflows/packages.yml`, and REQ-SET-006 from `docs/capabilities/CAP-setup.md` and from `delivers`; its id is not used again
- [X] T130 [US6] Remove the job `tap`, its settings `TAP_REPOSITORY` and `TAP_TOKEN` and the output `version` of `plan`, which only it read, from `.github/workflows/release.yml`; REQ-SET-007 says no more of a formula, and `TestReleaseWorkflow` checks that the workflow has only the jobs `plan`, `packages` and `publish`
- [X] T131 [US6] With the user's agreement, change ADR-074, which no target branch holds yet, so that a release is published to GitHub only, and give Homebrew among its alternatives; ADR-029, which is accepted on the target branch, stays as it is, since the one prefix that it decides holds
- [X] T132 [US7] Take Homebrew out of `README.md` and REQ-SET-015, the highlights of the planned release, `AGENTS.md`, an example of CMD-packs and the other files of this feature, then run `bondstone gen`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T001 first, T002 beside it.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story. T003 to T008 in parallel, then T009.
- **User Stories (Phases 3–11)**: US1 first, since `init` is what US2, US3, US7 and the installation test end with. US2 needs US1's writer (T026). US3 needs US1's wiring (T023). US4 is independent of US1 to US3 and may run beside them after Foundational. US5 needs US4's packager (T046), and its installation test needs `init` (US1, US2). US6 needs US4's `EngineVersion` and US5's `packages.yml` (T055). US7 needs `init` for its README tests and the skill. US8 needs nothing of the others but Foundational. US9 needs US3's `Commands` (T035).
- **Polish (Phase 12)**: Depends on every user story. T076 first; T077, T079 and T084 in parallel; T078 after T076; T080 is done; T081 → T082 → T083; T085 after T077, T078 and T083; T086 last.
- **Documents (Phase 13)**: Depends on Polish. The updates of capabilities and references come first, T120 among them; then CAP-setup and the requirements are activated in order, and the active requirements checked.

### User Story Dependencies

- **US1 (P1)**: After Foundational.
- **US2 (P2)**: After US1 (T025, T026).
- **US3 (P3)**: After US1 (T023) and Foundational (T005 to T008).
- **US4 (P4)**: After Foundational.
- **US5 (P5)**: After US4 (T046); T054 to T056 after US1 and US2.
- **US6 (P6)**: After US4 (T044) and US5 (T055).
- **US7 (P7)**: After US1 and US2; T063 and T066 after Foundational (T004).
- **US8 (P8)**: After Foundational.
- **US9 (P9)**: After US3 (T035).

### Within Each User Story

- Tests are written first and fail before the implementation, but `TestSkill` and the script of *A fix for each command*, which pass before and after.
- In `internal/cli/init.go`: `initProfile` and `TargetBranch` before the loads; the loads before the pins and views; the pins and views before the check; the check before the step that writes; `runInit` last.
- In `internal/diag/init.go`: the types before the text; the text before `--dry-run` and the JSON.
- In `internal/dist/`: the commit's files and the archives before the engine and the library; those before `SHA256SUMS` and `Build`; `Build` before `Formula` and `Tag`.
- The install scripts before `install/test.sh`; `install/test.sh` and `Formula` before `packages.yml`; `packages.yml` and `Tag` before `release.yml`.
- The run of a story's tests closes it.

### Parallel Opportunities

- Setup: T002 beside T001.
- Foundational: T003 to T008, each a file of its own.
- US1: the tests T010 to T016.
- US2: T028 to T030.
- US4: the tests T038 to T042; US4 as a whole beside US1 to US3.
- US5: T048 and T049; T050 and T051.
- US6: T057 and T058.
- US7: T062 and T063.
- US8: T068 to T071; US8 as a whole beside US1 to US7.
- Polish: T077, T079 and T084.

---

## Parallel Example: User Story 1

```bash
# The tests of User Story 1, each in files of its own:
Task: "Unit tests of repo.TargetBranch in internal/repo/base_test.go"
Task: "Unit tests of initProfile in internal/cli/init_test.go"
Task: "Scripts of REQ-SET-008 in testdata/scripts/req-set-008-*.txtar"
Task: "Script of REQ-SET-009 in testdata/scripts/req-set-009-a-profile-exists.txtar"
Task: "Scripts of REQ-SET-010 in testdata/scripts/req-set-010-*.txtar"
Task: "Scripts of REQ-SET-011 in testdata/scripts/req-set-011-*.txtar"
Task: "Script of REQ-SET-012 in testdata/scripts/req-set-012-an-old-repository.txtar"

# Once Foundational is done, beside User Story 1:
Task: "Unit tests of internal/dist in internal/dist/dist_test.go"     # US4, T038
Task: "Scripts of REQ-ADP-010 and acceptance 11"                     # US8, T068, T069
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational (hints for CAP-setup; the tests of US3 written).
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: `bondstone init --preset starter-cli` in a new repository writes the profile, 14 pins and 11 views; after a commit, `bondstone check` reports nothing; a second `init` refuses and changes nothing.

### Incremental Delivery

1. Setup + Foundational: nothing a user sees changes.
2. US1: `init` sets a repository up (MVP).
3. US2: `--dry-run` and JSON, for agents.
4. US3: every fix offered.
5. US4: the two packages, the same bytes from one commit.
6. US5: install scripts, Homebrew formulae and the clean installation in CI.
7. US6: the release workflow, shown in the user's scratch repository.
8. US7: the README and the skill.
9. US8 and US9: the library shown complete, and the format reference kept true.
10. Polish, then Documents; finish runs after the last task.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to a user story of spec.md.
- A tag goes on the function that does what the requirement says, never on wiring; a tag that exists stays where it is.
- Nothing is pushed, tagged or published by a task: the user pushes the branch for CI and the tags of the scratch runs.
- No component of `library/` changes and no pin moves without the user's agreement.
- Commit after each task or logical group; a commit that edits a region of CAP-configuration, CAP-rules or CAP-agents is part of this change, which `modifies` lists, and needs no trailer.
- Stop at any checkpoint to validate the story on its own.
