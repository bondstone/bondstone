---

description: "Task list for the feature Configuration"
---

# Tasks: Configuration

**Input**: Design documents from `specs/003-configuration/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test. That includes the active requirements this build changes. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`. Each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them.

A script that needs the library runs `engine $WORK/.home/p` and `library $WORK/.home/p` before `exec bondstone` (research R11). It edits that copy, or writes a library of its own under `$WORK/.home/p/share/bondstone/library/` from its archive. When a scenario says that `bondstone update` wrote the pins, the script runs `exec bondstone update`, so it passes once User Story 5 is done. When a scenario gives the pins, the archive holds them.

Scenarios about this repository are Go tests: `TestThisRepository`, `TestDocumentsOfThisRepository`, `TestRulesOfThisRepository` and the new `TestPinsOfThisRepository`. So are the two scenarios of REQ-OUT-005. Go test files carry no tag text, neither in comments nor in strings.

The scenarios of the active requirements whose wording did not change keep their scripts, which must still pass: REQ-CFG-008, REQ-CFG-010, REQ-CFG-021, REQ-CFG-025, REQ-CFG-027, REQ-CFG-029, REQ-DOC-001 and REQ-OUT-004. The tasks below change the scripts of the scenarios that did change, and add a script for each new scenario.

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, such as the reader, the check, the order, the fingerprint or the renderer. Code that only wires parts together gets no tag. That covers:

- the command dispatch and option parsing;
- `cli.Main` passing `args[0]` to `library.Find`;
- `check` and `profile check` calling `Load`, `VerifyPins` and `gate.Apply`;
- `documents.Check` returning the graph's ids;
- the data types;
- the test harness.

A later build that wires in rules, adapters or git sources then touches no earlier requirement. Where code that already carries a tag now does more of what the same requirement says, the tag stays where it is. `CMD-packs` and `CMD-update` are tagged on their command functions.

**Organization**: There is one phase per user story of spec.md. Many scenarios need the library, its pins, severities or `packs`, so a script written in an early story may pass only once a later story is done. Each story's checkpoint says which scripts pass then.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US12)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The test harness installs the engine and the library as users do. It is wiring, and it is not tagged.

- [X] T001 Extend the harness in `cmd/bondstone/script_test.go` as research R11 says:
  - `TestMain` keeps the original `os.Args[0]` before `testscript.Main` overwrites it, and `bondstoneMain` passes it to `cli.Main` as `args[0]`.
  - `engine PREFIX` places a copy of the test binary at `PREFIX/bin/bondstone` (`.exe` on Windows), as a hard link or a copy, and puts `PREFIX/bin` first on the script's `PATH`.
  - `library PREFIX` copies each component's manifest and `templates/` tree from this repository's `library/` to `PREFIX/share/bondstone/library/`.
  - `expand FILE...` replaces `$NAME` in each file with the script's variable `NAME`. `setup` sets `$TODAY` and `$YESTERDAY` from the date in UTC.
  - `settime FILE` sets the file's time of modification to 2000-01-01T00:00:00Z, and `sametime FILE` fails unless it is still that time, for *Nothing changed* of REQ-CMP-008.

  Every existing script still passes.
- [X] T002 In `cmd/bondstone/repository_test.go`, make `checkThisRepository` install the library first. It copies the manifests and templates of `library/` to `<tmp>/share/bondstone/library/` and calls `cli.Main` with `args[0]` set to `<tmp>/bin/bondstone` (research R11). `TestThisRepository` (REQ-CFG-028 *This repository*), `TestDocumentsOfThisRepository` (REQ-DOC-001 *This repository*) and `TestRulesOfThisRepository` (REQ-CFG-022 *The rules of this repository*) all run through it. Until T074 the repository's own copies win over the library, so the three tests keep passing. `TestRulesOfThisRepository` reads a `<library>/…` file from `library/`, so that file is named by its place in the source tree (depends on T001)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Data types, stubs and wiring that every story builds on. None of this code does what a requirement says, so none of it is tagged.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 [P] Add the data of `internal/config` to the files that plan.md names, with no behaviour yet:
  - `Kind` gains `PresetKind`.
  - `Component` gains `Source`, `NamedBy`, `Extends`, `Packs`, `Bridges`, `Severities`, `Locks`, `Fingerprint` and `Copies`, and `NamedBy` replaces `Ref` (data-model.md `Component.Source`, `Component.NamedBy`, `Component.Copies`, `Component.Fingerprint`).
  - `Copy` (data-model.md `Copy.Source`, `Copy.Dir`, `Copy.Version`, `Copy.HasVersion`, `Copy.Description`).
  - `Profile.Extends`, `Profile.ExtendsPlace`, `Profile.Severities` and `Profile.Waivers`.
  - `SeverityEntry` (data-model.md `SeverityEntry.Name`, `SeverityEntry.Severity`, `SeverityEntry.KeyPlace`, `SeverityEntry.Place`).
  - `LockEntry` (data-model.md `LockEntry.Name`, `LockEntry.Known`, `LockEntry.Place`).
  - `Waiver` (data-model.md `Waiver.Rule`, `Waiver.Node`, `Waiver.File`, `Waiver.All`, `Waiver.Until`, `Waiver.Reason`, `Waiver.Place`, `Waiver.Present`).
  - `Model.Presets`, `Model.Library`, `Model.Pins` and `Model.PinsRead`.

  Every existing script still passes.
- [X] T004 [P] Create `internal/library/library.go` with the type `Library` (data-model.md `Library.Dir`, `Library.LookedIn`, `Library.Files`, `Library.Components`). Add stubs: `Find(started)` and `Open(dir)` give no library, and `Fingerprint` is empty. The stubs are filled in T026, T027 and T035
- [X] T005 [P] Create `internal/pins/pins.go` with the types `Pin` (data-model.md `Pin.Kind`, `Pin.Name`, `Pin.Version`, `Pin.Source`, `Pin.Fingerprint`, `Pin.Place`) and `Change` (data-model.md `Change.Action`, `Change.Kind`, `Change.Name`, `Change.Version`, `Change.Previous`, `Change.Fingerprint`, `Change.ContentOnly`), and their sort order: kind (pack, bridge, preset), then name
- [X] T006 [P] Extend `internal/diag/diag.go` with data only, and no rendering yet:
  - `Counts.Presets`.
  - `Report.Packs` and `Report.Update` (data-model.md `Report.Packs`, `Report.Update`).
  - `PacksPart` (data-model.md `PacksPart.Library`, `PacksPart.LookedIn`, `PacksPart.Components`) and `ComponentLine`.
  - `UpdatePart` (data-model.md `UpdatePart.Changes`, `UpdatePart.Pins`, `UpdatePart.Refused`, `UpdatePart.Restored`).
  - `NewReport` takes `strict`, which is ignored until T053.
- [X] T007 Wire the run as research R9 says (depends on T003–T006):
  - Create `internal/gate/gate.go` with `Run` (data-model.md `Run.Date`, `Run.Nodes`, `Run.Files`) and `Apply(m, diags, run)`, which returns the diagnostics unchanged for now.
  - `documents.Check` in `internal/documents/check.go` also returns the ids of the graph.
  - `config.Load(r, lib)` takes the library.
  - `cli.Main` passes `args[0]` to `library.Find` and the result to `Load`.
  - `profile check` applies the gate with no nodes. `check` applies it to the configuration's diagnostics, and after the documents to all of them with the graph's ids.

  The existing tags stay where they are.
- [X] T008 Extend the command line in `internal/cli/command.go` as contracts/cli.md says:
  - `check` and `profile check` take `--strict` and `--date`. Both are carried into the run, and `--date` is not checked yet.
  - `packs` takes `--format` and `-C`.
  - `update` takes names, `--restore`, `--format` and `-C` in any order, because the flag set is parsed again after each name.
  - Dispatch `packs` to a stub `runPacks` in `internal/cli/packs.go`, and `update` to a stub `runUpdate` in `internal/cli/update.go`.
  - Each command line that cannot be parsed gets the hint of its command from contracts/cli.md. No command, or an unknown one, gets `The commands are: check, profile check, packs, update.`.

  Update the expected hint in `testdata/scripts/req-out-003-command-line-that-cannot-be-parsed.txtar`.
- [X] T009 [P] Extend `internal/cli/cli_test.go` for contracts/cli.md:
  - the hint of each of the four commands for an unknown option;
  - `bondstone` alone and `bondstone nosuch`, which list the four commands;
  - `update adr --format json -C <dir>` and `update --format json adr`, which parse alike.

  Each case expects exit status 3 and nothing on standard output.

**Checkpoint**: `go build ./...` and `go test ./...` pass. `bondstone packs` and `bondstone update` run and do nothing.

---

## Phase 3: User Story 1 - Extend presets of the repository (Priority: P1) 🎯 MVP

**Goal**: A profile extends presets from `.bondstone/presets/`. They are read, applied in order and counted, and what they name is loaded.

**Independent Test**: The scenarios of REQ-CFG-006, REQ-CFG-008, REQ-CFG-009, REQ-CFG-010, REQ-CFG-028, REQ-CFG-031 and REQ-CFG-032.

### Tests for User Story 1 ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [X] T010 [P] [US1] Change the scripts whose scenarios or output this story changes:
  - `testdata/scripts/req-cfg-006-key-this-engine-does-not-read.txtar` now uses `adapters: [speckit@^1.0]`.
  - `req-cfg-009-missing-component.txtar` now expects the message to say that no library is installed.
  - `req-cfg-028-one-pack.txtar` expects `Configuration is valid: 0 presets, 1 pack, …`, and `req-cfg-028-counts-as-data.txtar` expects `"presets": 0` first.
  - Every other script that expects `Configuration is valid:` or `loaded` now expects the presets first. Find them with `grep -l 'Configuration is valid\|"loaded"' testdata/scripts/*`.
- [X] T011 [P] [US1] Write the scripts for REQ-CFG-031:
  - `testdata/scripts/req-cfg-031-a-preset-of-the-repository.txtar`
  - `req-cfg-031-what-a-preset-does-not-have.txtar`
  - `req-cfg-031-the-presets-of-the-library.txtar`, which runs `engine`, `library` and `exec bondstone update`, and passes after US5
  - `req-cfg-031-crlf-and-a-byte-order-mark.txtar`, which makes the second copy with `crlf` and `bom`
- [X] T012 [P] [US1] Write the scripts for REQ-CFG-032:
  - `testdata/scripts/req-cfg-032-each-preset-once-in-order.txtar`, which runs `check` and passes after US6
  - `req-cfg-032-a-circle.txtar`
  - `req-cfg-032-a-preset-that-extends-itself.txtar`

### Implementation for User Story 1

- [X] T013 [US1] In `internal/config/profile.go`, the profile takes the keys `extends`, `severities` and `waivers` (data-model.md `Profile.Extends`, `Profile.ExtendsPlace`). `extends` is read as references. `severities` and `waivers` are only kept for T051 and T059. The tag `REQ-CFG-006` on the profile's keys stays
- [X] T014 [US1] In `internal/config/refs.go`, read the `extends` of the profile and of a preset as `name@range` references. A component named twice in the same list is reported as for `packs`. The tag `REQ-CFG-008` stays
- [X] T015 [US1] In `internal/config/component.go`, read `preset.yaml`:
  - Its keys are `version`, `engine`, `description`, `extends`, `packs`, `bridges`, `rules`, `severities` and `locks`, under the existing tag `REQ-CFG-010`.
  - `types`, `links`, `roles` or `views` each give `config.invalid`, saying that a preset has none.
  - The rules of a preset are named `<preset>/<rule>`.

  Tag the preset reader with `// bondstone: REQ-CFG-031`
- [X] T016 [US1] Create `internal/config/presets.go` with the depth-first walk of research R3 step 2. It fills `Model.Presets` in the order of application, where each preset comes after the presets it extends and only the first time it is reached. A circle is reported once, at the entry that closes it, naming the presets on the path. A preset that names itself is reported as extending itself. Tag the walk with `// bondstone: REQ-CFG-032`
- [X] T017 [US1] In `internal/config/load.go` and `internal/config/component.go`:
  - Load presets from `.bondstone/presets/<name>/`.
  - Gather the `packs` and `bridges` entries of the profile and of every preset, recording each entry in `Component.NamedBy`.
  - Read no component that neither the profile nor a preset names.
  - A missing component's message names its manifest and says that no library is installed. US3 adds the case where the library holds no such component.

  The tag `REQ-CFG-009` stays
- [X] T018 [US1] Count presets as REQ-CFG-028 says:
  - `Counts.Presets` comes from `Model.Presets`, and the rules of presets count among `Rules` (in `internal/config/load.go`).
  - Text writes `<n> preset(s)` first (in `internal/diag/report.go`).
  - JSON writes `presets` first in `loaded` (in `internal/diag/json.go`).

  The tags `REQ-CFG-028` stay

**Checkpoint**: The scripts of T010 pass. All of REQ-CFG-031 and REQ-CFG-032 pass except *The presets of the library* (after US5) and *Each preset once, in order* (after US6).

---

## Phase 4: User Story 2 - Check what presets declare (Priority: P2)

**Goal**: A preset's rules are checked like the profile's, under their own names. A fix never waives, moves a pin or records known violations. Packs from presets count when packs are grouped.

**Independent Test**: The scenarios of REQ-CFG-021, REQ-CFG-022, REQ-CFG-027 and REQ-CFG-029.

### Tests for User Story 2 ⚠️

- [X] T019 [P] [US2] Change `testdata/scripts/req-cfg-022-hints-and-fixes.txtar` for its new scenario. Add three rules with `fix: bondstone waive {node}`, `fix: bondstone update` and `fix: bondstone baseline`, and expect one error at each, saying that a fix never adds a waiver, moves a pin or records known violations. The scripts of REQ-CFG-021, REQ-CFG-027 and REQ-CFG-029, and `TestRulesOfThisRepository` (T002), stay as they are and must pass

### Implementation for User Story 2

- [X] T020 [US2] In `internal/config/rules.go`, read the rules of presets as the profile's are read. A `fix` whose command is `waive`, `update` or `baseline` is `config.invalid` at the `fix`. Put the check of fix commands under the existing tag `REQ-CFG-022`
- [X] T021 [US2] In `internal/config/refnames.go` and `internal/config/resolve.go`, give a preset the scope of the profile: the types of every pack in use, and every link and inverse in use. The existing tags `REQ-CFG-021` and `REQ-CFG-029` cover the scope rules they change
- [X] T022 [US2] In `internal/config/groups.go`, group the packs that the profile and every preset name. Place the warning at the profile's `packs`, or at its `extends` (`Profile.ExtendsPlace`) when it names no packs. The tag `REQ-CFG-027` stays

**Checkpoint**: Every script of REQ-CFG-021, REQ-CFG-022, REQ-CFG-027 and REQ-CFG-029 passes.

---

## Phase 5: User Story 3 - Take components from the installed library (Priority: P3)

**Goal**: The engine finds the library beside itself, reads it as it lies on disk, and takes each component from the first copy that fits.

**Independent Test**: The scenarios of REQ-CMP-001, REQ-CMP-002 and REQ-CMP-003.

### Tests for User Story 3 ⚠️

- [X] T023 [P] [US3] Write the scripts for REQ-CMP-001:
  - `testdata/scripts/req-cmp-001-next-to-the-engine.txtar`
  - `req-cmp-001-started-through-a-symbolic-link.txtar`: starts with `[!symlink] skip`, links `$WORK/.home/other/bin/bondstone` to the installed engine, and puts that folder first on `PATH`
  - `req-cmp-001-the-path-as-started-comes-first.txtar`: runs `packs --format json`, so it passes after US10
  - `req-cmp-001-no-library.txtar`: runs `engine` without `library`

  The first two run `exec bondstone update` and pass after US5.
- [X] T024 [P] [US3] Write the scripts for REQ-CMP-002:
  - `testdata/scripts/req-cmp-002-the-repositorys-copy-comes-first.txtar`
  - `req-cmp-002-a-copy-that-does-not-fit-is-passed-over.txtar`
  - `req-cmp-002-every-range-counts.txtar`
  - `req-cmp-002-no-copy-fits.txtar`

  The library's `adr` at 1.1.0 or 1.2.0 is the installed copy with its `version` changed. The first three run `packs`, so they pass after US10.
- [X] T025 [P] [US3] Write the scripts for REQ-CMP-003:
  - `testdata/scripts/req-cmp-003-a-problem-in-a-component-of-the-library.txtar`: the unknown key `descripton` sits at line 14, column 5 of the installed `pack.yaml`
  - `req-cmp-003-the-same-output-wherever-the-library-is.txtar`: installs under `$WORK/.home/a` and then `$WORK/.home/b`, and compares the two outputs with `cmp`
  - `req-cmp-003-case-counts.txtar`
  - `req-cmp-003-a-symbolic-link-inside-the-library.txtar`: starts with `[!symlink] skip`
  - `req-cmp-003-the-library-reached-through-a-symbolic-link.txtar`: starts with `[!symlink] skip`

  The scripts that run `exec bondstone update` pass after US5.

### Implementation for User Story 3

- [X] T026 [P] [US3] Implement `Find(started)` in `internal/library/find.go` as research R1 says:
  - The path as started is looked up with `exec.LookPath` when it has no separator, then made absolute. Its links are not resolved.
  - Next comes `os.Executable()` through `filepath.EvalSymlinks`.
  - The candidates are `<parent of its folder>/share/bondstone/library` for each path, in that order and without duplicates. The first one that `os.Stat` finds as a folder is the library.
  - No environment variable is read.

  `Library.LookedIn` holds the candidates (data-model.md `Library.LookedIn`), and `Library.Dir` is absolute with `/` (data-model.md `Library.Dir`). Tag `Find` with `// bondstone: REQ-CMP-001`
- [X] T027 [P] [US3] Implement `Open(dir)` in `internal/library/library.go` as research R2 says:
  - It reads `packs/`, `bridges/` and `presets/` with `os.ReadDir`.
  - A component exists only when its folder's name equals the name byte for byte.
  - For each component it lists only the manifest and the `templates/` tree, with `filepath.WalkDir`, which follows no link.
  - A symbolic link is recorded as one, as `repo.Entry` does.
  - Keys are `<library>/<kind>s/<name>/…` (data-model.md `Library.Files`, `Library.Components`).

  Tag `Open` with `// bondstone: REQ-CMP-003`
- [X] T028 [US3] In `internal/config/files.go`, read a path that starts with `<library>/` from the library's listing and every other path from the git file set, through the same reader. A listed symbolic link is reported at its `<library>/…` path and is not read. Tag the lookup of library paths with `// bondstone: REQ-CMP-003` (depends on T027)
- [X] T029 [US3] In `internal/config/component.go`, choose each component's copy as research R3 steps 3–5 say:
  - Take the repository's copy, then the library's: the first one whose version every range in `Component.NamedBy` accepts.
  - A manifest whose version cannot be read counts as fitting.
  - Parse each manifest once into a scratch sink, and keep only the diagnostics of the copy taken.
  - Walk the presets again until no choice changes, capped at the number of presets plus one.
  - Record `Component.Source` and `Component.Copies` (data-model.md `Component.Source`, `Component.Copies`).

  When no copy fits, report `config.invalid` at each entry that names the component, listing each copy with its version and place. When neither place holds it, say so, and say whether a library is installed. Tag the choice with `// bondstone: REQ-CMP-002`. The missing-component message stays under `REQ-CFG-009`.

**Checkpoint**: These scripts pass now: `req-cmp-001-no-library`, `req-cmp-002-no-copy-fits`, `req-cmp-003-case-counts` and `req-cmp-003-a-symbolic-link-inside-the-library`. So do `req-cfg-009-*` and the Go tests of T002. The rest of US3 passes after US5 and US10.

---

## Phase 6: User Story 4 - Pin components from outside and verify them offline (Priority: P4)

**Goal**: Each component taken from the library has a fingerprint and a pin, verified before every run. A component that does not match its pin is an environment error.

**Independent Test**: The scenarios of REQ-CMP-004 to REQ-CMP-007, and those of REQ-OUT-004.

### Tests for User Story 4 ⚠️

- [X] T030 [P] [US4] Write the unit table `internal/library/fingerprint_test.go`:
  - The pack `notes` of REQ-CMP-004 *The same on every platform* gives `sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c` (research R4).
  - The same files with CRLF and a byte-order mark, and with lone CRs, give the same.
  - `README.md`, `fixtures/` and `.DS_Store` do not count.
  - A word changed in the manifest or in the template changes it.
  - Files are taken in the byte order of their paths.
- [X] T031 [P] [US4] Write the scripts for REQ-CMP-004. Each one writes the pack `notes` under `$WORK/.home/p/share/bondstone/library/packs/notes/` from its archive, and they pass after US5:
  - `testdata/scripts/req-cmp-004-the-same-on-every-platform.txtar`
  - `req-cmp-004-crlf-and-a-byte-order-mark-count-for-nothing.txtar`, using `crlf`, `bom` and `cr`
  - `req-cmp-004-other-files-do-not-count.txtar`
  - `req-cmp-004-what-counts-changes-it.txtar`
- [X] T032 [P] [US4] Write the scripts for REQ-CMP-005:
  - `testdata/scripts/req-cmp-005-crlf-and-a-byte-order-mark-read-alike.txtar`, which passes after US5
  - `req-cmp-005-entries-that-do-not-fit.txtar`
  - `req-cmp-005-a-merge-conflict.txtar`, which checks the hint with `--format json`
- [X] T033 [P] [US4] Write the scripts for REQ-CMP-006:
  - `testdata/scripts/req-cmp-006-not-pinned.txtar`, which checks `fix` `null` in JSON
  - `req-cmp-006-pinned-at-a-version-that-is-not-accepted.txtar`
  - `req-cmp-006-pins-that-nothing-uses.txtar`

  The pins are written in each archive.
- [X] T034 [P] [US4] Write the scripts for REQ-CMP-007:
  - `testdata/scripts/req-cmp-007-content-that-differs.txtar`
  - `req-cmp-007-another-version-installed.txtar`
  - `req-cmp-007-not-installed.txtar`, with and without a library
  - `req-cmp-007-the-check-reads-no-document.txtar`
  - `req-cmp-007-the-environment-wins.txtar`

  The messages are those of contracts/cli.md *Environment errors of pins*. The first, fourth and fifth run `exec bondstone update` and pass after US5. The `req-out-004-*` scripts stay as they are and must pass.

### Implementation for User Story 4

- [X] T035 [P] [US4] Implement `Fingerprint(files, read)` in `internal/library/fingerprint.go` as research R4 says. It reuses the normalisation of `text.NewSource` and writes `sha256:` and 64 lowercase hex digits. Tag it with `// bondstone: REQ-CMP-004`. `Load` records `Component.Fingerprint` for each copy taken from the library (data-model.md `Component.Fingerprint`)
- [X] T036 [US4] Read `.bondstone/pins.yaml` in `internal/config/pins.go` as research R5 says:
  - It is read through the git file set with `yamlx`.
  - It holds only `pins`, whose entries have exactly `kind`, `name`, `version`, `source` and `fingerprint` (data-model.md `Pin.Kind`, `Pin.Version`, `Pin.Source`, `Pin.Fingerprint`).
  - A second entry with the same kind and name is reported at that entry.
  - Fill `Model.Pins` and `Model.PinsRead`.
  - A file that does not parse is reported with the new problem kind `ProblemPinsUnreadable`, whose hint says to delete the file and run `bondstone update`. Add that kind in `internal/diag/`.

  Tag the reader with `// bondstone: REQ-CMP-005`
- [X] T037 [US4] Implement `VerifyPins(m)` in `internal/config/pins.go` for each component taken from the library:
  - With no pin, report `config.invalid` at each entry that names it, saying that it is not pinned and that `bondstone update` pins it, with `fix` `null`.
  - With a pin at a version that some range does not accept, report `config.invalid` at those entries.
  - Tag both with `// bondstone: REQ-CMP-006`.
  - When the component is not installed, is installed at another version, or has another fingerprint, return one `*diag.EnvError` with the message and hint of contracts/cli.md. A pinned component found nowhere also becomes this error. Tag that block with `// bondstone: REQ-CMP-007`.

  Pins of components not taken from the library are not looked at.
- [X] T038 [US4] In `internal/cli/check.go` and `internal/cli/profilecheck.go`, run `VerifyPins` after `Load` and before anything is reported. Its environment error ends the run with 3 and drops every diagnostic, and `check` reads no document then. This is wiring. Check that the code in `internal/diag/report.go` tagged `REQ-OUT-004` is what makes the environment error win and drops the diagnostics. If it is not, move that rule there under the tag

**Checkpoint**: `fingerprint_test.go` passes. So do the REQ-CMP-005, REQ-CMP-006 and REQ-CMP-007 scripts that give their pins, and every `req-out-004-*` script. The rest of US4 passes after US5.

---

## Phase 7: User Story 5 - Write the pins, and verify them for CI (Priority: P5)

**Goal**: `bondstone update` pins, moves and removes pins, for every component or only those named, and never over a wrong configuration. `--restore` verifies the pins.

**Independent Test**: The scenarios of REQ-CMP-008 to REQ-CMP-012, and with them every scenario of US1–US4 that needs `bondstone update`.

### Tests for User Story 5 ⚠️

- [X] T039 [P] [US5] Write the unit table `internal/pins/pins_test.go`:
  - `Plan` gives pinned, moved by version (with `Change.Previous`), moved by content (`Change.ContentOnly`), unpinned and unchanged.
  - With names, `Plan` changes only those pins and returns the names that nothing has (data-model.md `Change.Action`, `Change.Previous`, `Change.ContentOnly`).
  - `Encode` writes the fixed form of REQ-CMP-008, sorted by kind then name.
  - `Encode` keeps CRLF and a byte-order mark taken from the old file, and gives nil when no pin is left.
- [X] T040 [P] [US5] Write the scripts for REQ-CMP-008:
  - `testdata/scripts/req-cmp-008-the-first-pins.txtar`
  - `req-cmp-008-the-file.txtar`, which compares the file with `cmp`
  - `req-cmp-008-nothing-changed.txtar`, which uses `cmp`, `settime` and `sametime`
  - `req-cmp-008-moved.txtar`
  - `req-cmp-008-unpinned.txtar`, which also checks that `.bondstone/pins.yaml` no longer exists
- [X] T041 [P] [US5] Write the scripts for REQ-CMP-009: `testdata/scripts/req-cmp-009-only-what-is-named.txtar` and `req-cmp-009-a-name-that-nothing-has.txtar`. The second expects exit status 1, the refusal on standard error, and the file unchanged under `cmp`
- [X] T042 [P] [US5] Write the scripts for REQ-CMP-010: `testdata/scripts/req-cmp-010-installed-as-pinned.txtar`, `req-cmp-010-not-installed-as-pinned.txtar`, `req-cmp-010-not-pinned.txtar` and `req-cmp-010-no-names.txtar`. Write its scenario *This repository and its example* as `TestPinsOfThisRepository` in `cmd/bondstone/repository_test.go`, as research R11 says:
  - It runs `update --restore` at the root.
  - It copies `example/` to a temporary folder, runs `git init` and `git add -A` there, and runs `update --restore` in it.
  - Both runs use the installed library of T002, and each expects exit status 0.

  The test fails until T075.
- [X] T043 [P] [US5] Write the scripts for REQ-CMP-011: `testdata/scripts/req-cmp-011-a-problem-of-the-configuration.txtar` and `req-cmp-011-pins-stay.txtar`. Write the scripts for REQ-CMP-012: `req-cmp-012-crlf-and-a-byte-order-mark-stay.txtar`, which compares with a copy run with LF, and `req-cmp-012-a-new-file.txtar`

### Implementation for User Story 5

- [X] T044 [P] [US5] Implement `Plan(current, wanted, names)` in `internal/pins/plan.go` as research R6 says. Tag the plan of changes with `// bondstone: REQ-CMP-008`, and the limit to names with its unknown names with `// bondstone: REQ-CMP-009`
- [X] T045 [P] [US5] Implement `Encode(pins, old)` in `internal/pins/encode.go`:
  - It writes the first line, `pins:` and the keys in the order of REQ-CMP-008, with `source: library` (data-model.md `Pin.Source`). Tag that with `// bondstone: REQ-CMP-008`.
  - It gives CRLF when the old first line ends in CRLF, and a byte-order mark when the old file had one. Tag that with `// bondstone: REQ-CMP-012`.
- [X] T046 [US5] Implement `runUpdate` in `internal/cli/update.go` and tag it `// bondstone: CMD-update`. It runs what `profile check` runs, without `VerifyPins`, and stops with 2 while an error remains. The block that leaves out the problems `update` resolves itself (not pinned, and a pin at a version not accepted) is tagged `// bondstone: REQ-CMP-011`. Then:
  - Wanted pins come from `Model.FromLibrary()`, with installed versions and fingerprints.
  - It calls `Plan`.
  - When a name is unknown, it refuses with exit status 1, outcome `violations` and `refused`, before anything is written.
  - It writes or deletes `.bondstone/pins.yaml` only when a pin changed. A file that cannot be written is an environment error.
- [X] T047 [US5] Implement `update --restore` in `internal/cli/update.go`:
  - It runs what `profile check` runs, with `VerifyPins`, and writes nothing.
  - When nothing fails, it says `Every pinned component is installed as pinned: <n> component(s).`, where `n` counts the components taken from the library.
  - With a name, it writes `bondstone: --restore takes no names, and was given "<first name>"` and exits with 3.

  Tag it with `// bondstone: REQ-CMP-010`
- [X] T048 [US5] Render `Report.Update` in `internal/diag/report.go` and `internal/diag/json.go`, as contracts/cli.md *Output of `update`* says (data-model.md `UpdatePart.Changes`, `UpdatePart.Pins`, `UpdatePart.Refused`, `UpdatePart.Restored`):
  - Text writes the change lines and `Pins: …`. Tag that renderer with `// bondstone: REQ-CMP-008`.
  - When the configuration stops `update`, it writes the report of `profile check` without `Configuration is valid: …`.
  - JSON writes `changes` (`[]` when empty), `pins` and `refused`, between `summary` and `error`.

**Checkpoint**: Every `req-cmp-*` script passes except those that run `packs` (after US10). So do `req-cfg-031-the-presets-of-the-library` and `pins_test.go`.

---

## Phase 8: User Story 6 - Set how strict each check is (Priority: P6)

**Goal**: Severities come in layers: defaults, then each preset, then the profile. `--strict` lets a warning fail the run.

**Independent Test**: The scenarios of REQ-CFG-033 and REQ-OUT-006.

### Tests for User Story 6 ⚠️

- [X] T049 [P] [US6] Write the scripts for REQ-CFG-033:
  - `testdata/scripts/req-cfg-033-a-built-in-check-lowered.txtar`
  - `req-cfg-033-info-and-ignore.txtar`
  - `req-cfg-033-a-built-in-check-raised.txtar`
  - `req-cfg-033-the-profile-comes-last.txtar`
  - `req-cfg-033-names-and-values.txtar`
  - `req-cfg-033-rules-of-presets.txtar`, which installs the library and runs `exec bondstone update`
- [X] T050 [P] [US6] Write the scripts for REQ-OUT-006: `testdata/scripts/req-out-006-a-warning-fails-when-asked.txtar`, `req-out-006-info-never-fails.txtar` and `req-out-006-a-warning-about-the-configuration.txtar`

### Implementation for User Story 6

- [X] T051 [US6] Create `internal/config/severities.go`. It reads `severities` of each preset and of the profile into `SeverityEntry` (data-model.md `SeverityEntry.Name`, `SeverityEntry.Severity`):
  - A name must be a built-in check other than `config.invalid`, or the full name of a rule in use.
  - A short name that a rule in use has is reported with its full name. Any other name is reported as no rule in use. These go at the key.
  - `off` and other values are reported at the value, with the four allowed.
  - Then it computes the layers of research R8: declared severity, then each preset in `Model.Presets` order, then the profile.
  - Add `Model.Severity(name)` and `Model.RuleInUse(name)`. A built-in check that no layer sets keeps the severity of its diagnostic.

  Tag the reader and the layers with `// bondstone: REQ-CFG-033`
- [X] T052 [US6] In `internal/gate/gate.go`, apply severities. Each diagnostic but `config.invalid` takes `Model.Severity` of its rule, `ignore` drops it, and `info` is listed. Tag that step with `// bondstone: REQ-CFG-033`
- [X] T053 [US6] In `internal/diag/report.go`, `NewReport(strict)` raises the outcome to at least `violations` when a warning is listed. An info never does. Pass `--strict` from `check` and `profile check`. Tag the outcome rule with `// bondstone: REQ-OUT-006`

**Checkpoint**: Every script of REQ-CFG-033 and REQ-OUT-006 passes, and so does `req-cfg-032-each-preset-once-in-order`.

---

## Phase 9: User Story 7 - Lock rules (Priority: P7)

**Goal**: A rule locked where it is declared, or by a preset, cannot be lowered by a later layer.

**Independent Test**: The scenarios of REQ-CFG-034.

### Tests for User Story 7 ⚠️

- [X] T054 [P] [US7] Write the scripts for REQ-CFG-034:
  - `testdata/scripts/req-cfg-034-lowering-a-locked-check.txtar`
  - `req-cfg-034-raising-a-locked-rule.txtar`
  - `req-cfg-034-locked-where-it-is-declared.txtar`
  - `req-cfg-034-locked-at-the-severity-in-force.txtar`
  - `req-cfg-034-before-the-lock.txtar`, with two profiles in two runs
  - `req-cfg-034-lock-values.txtar`

### Implementation for User Story 7

- [X] T055 [US7] In `internal/config/severities.go`, read `locks` of presets into `LockEntry`. The value must be `{}` or `{known: false}` (data-model.md `LockEntry.Known`), and the name is checked as for `severities`. In the layers:
  - A rule with `lock: true` is locked at its declared severity.
  - Each preset locks its names after its own `severities`.
  - A later severity below the lock is `config.invalid` at the value, naming where the rule was locked and at which severity, and is not applied.

  Add `Model.Locked(name)`. Tag the locks with `// bondstone: REQ-CFG-034`

**Checkpoint**: Every script of REQ-CFG-034 passes.

---

## Phase 10: User Story 8 - Waive violations until a date (Priority: P8)

**Goal**: Waivers are read and judged, and a valid waiver drops the violations of its rule up to its date. A run can be given that date.

**Independent Test**: The scenarios of REQ-CFG-025, REQ-CFG-035, REQ-CFG-036, REQ-CFG-038 and REQ-DOC-001.

### Tests for User Story 8 ⚠️

- [X] T056 [P] [US8] Write the scripts for REQ-CFG-035:
  - `testdata/scripts/req-cfg-035-incomplete-waivers.txtar`
  - `req-cfg-035-rules-that-no-waiver-covers.txtar`
  - `req-cfg-035-nothing-to-cover.txtar`
  - `req-cfg-035-the-same-waiver-twice.txtar`
  - `req-cfg-035-keys-and-values.txtar`

  Each runs `check` with `--date`, except where the scenario runs without it.
- [X] T057 [P] [US8] Write the scripts for REQ-CFG-036:
  - `testdata/scripts/req-cfg-036-on-a-node.txtar`
  - `req-cfg-036-the-day-after.txtar`, which passes after US9
  - `req-cfg-036-in-a-file-and-everywhere.txtar`
  - `req-cfg-036-severity-first.txtar`, which passes after US9
  - `req-cfg-036-the-configuration-check.txtar`
  - `req-cfg-036-crlf-and-a-byte-order-mark.txtar`
- [X] T058 [P] [US8] Write the scripts for REQ-CFG-038:
  - `testdata/scripts/req-cfg-038-a-given-date.txtar`
  - `req-cfg-038-today-in-utc.txtar`: `expand` writes `$TODAY` and `$YESTERDAY` into the profile, and `env TZ=Etc/GMT-14` and `env TZ=Etc/GMT+12` set the zones
  - `req-cfg-038-a-date-that-is-not-valid.txtar`: expects empty standard output and status 3

  The first two pass after US9.

### Implementation for User Story 8

- [X] T059 [US8] Create `internal/config/waivers.go`. It reads the profile's `waivers` as a list of maps with only `rule`, `node`, `file`, `all`, `until` and `reason` (data-model.md `Waiver.Rule`, `Waiver.Node`, `Waiver.File`, `Waiver.All`, `Waiver.Until`, `Waiver.Reason`, `Waiver.Present`). Each value must be of its kind, and `until` is a date. Another key or kind is `config.invalid`. Pass `file` through the path check under the tag `REQ-CFG-025`. Tag the reader with `// bondstone: REQ-CFG-035`
- [X] T060 [US8] In `internal/gate/gate.go`, judge each waiver as research R9 step 2 says. An invalid waiver drops nothing. Under `check`, when `Run.Nodes` is set, it is reported as `waiver.invalid` at its entry, with no node and its rule as detail. Tag the judgement with `// bondstone: REQ-CFG-035`. A valid waiver whose `until` is on or after `Run.Date` drops the diagnostics of its rule on its node, in its file, or everywhere, after severities. Tag that with `// bondstone: REQ-CFG-036`. Register `waiver.invalid` (error) in `internal/diag/checks.go`
- [X] T061 [US8] Take the date of a run in `internal/cli/command.go` as research R9 says. Parse `--date` with `time.Parse("2006-01-02", …)`, and when it does not parse, write `bondstone: "<value>" is not a valid date YYYY-MM-DD for --date` and exit with 3. Without `--date`, take today from `time.Now().UTC()`. Fill `Run.Date` (data-model.md `Run.Date`). Tag it with `// bondstone: REQ-CFG-038`. In `internal/cli/check.go`, `check` applies the gate to the configuration's diagnostics and stops while an error remains. Otherwise it applies the gate to all diagnostics with `Run.Nodes` and `Run.Files`. That is what REQ-DOC-001 now says, under its existing tag

**Checkpoint**: The scripts of REQ-CFG-035, the `req-cfg-036-*` scripts not marked for US9, `req-cfg-038-a-date-that-is-not-valid`, and every `req-cfg-025-*` and `req-doc-001-*` script pass.

---

## Phase 11: User Story 9 - Report waivers that expired or hide nothing (Priority: P9)

**Goal**: `check` reports an expired waiver as an error, and a waiver that drops nothing as a warning, unless its rule is a diff rule.

**Independent Test**: The scenarios of REQ-CFG-037.

### Tests for User Story 9 ⚠️

- [X] T062 [P] [US9] Write the scripts for REQ-CFG-037: `testdata/scripts/req-cfg-037-expired.txtar` (its detail is checked with `--format json`), `req-cfg-037-unused.txtar` and `req-cfg-037-a-diff-rule.txtar`

### Implementation for User Story 9

- [X] T063 [US9] In `internal/gate/gate.go`, when `Run.Nodes` is set:
  - Report `waiver.expired` at each valid waiver whose `until` is before `Run.Date`.
  - Report `waiver.unused` at each valid waiver in force that dropped nothing and whose rule is not a diff rule.
  - Each is at the waiver's entry, at its effective severity.

  Add `Model.IsDiffRule(name)` in `internal/config/lookup.go`. Register `waiver.expired` (error) and `waiver.unused` (warn) in `internal/diag/checks.go`. Tag the two checks with `// bondstone: REQ-CFG-037`

**Checkpoint**: Every script of REQ-CFG-035 to REQ-CFG-038 passes.

---

## Phase 12: User Story 10 - List the components (Priority: P10)

**Goal**: `bondstone packs` lists every copy, the library it read, which copy is in use, and whether its pin holds. It changes nothing.

**Independent Test**: The scenarios of REQ-CMP-013, and the scripts of US3 that run `packs`.

### Tests for User Story 10 ⚠️

- [X] T064 [P] [US10] Write the scripts for REQ-CMP-013:
  - `testdata/scripts/req-cmp-013-in-use-and-available.txtar`
  - `req-cmp-013-who-names-a-component.txtar`
  - `req-cmp-013-pins-that-do-not-hold.txtar`, which removes `release` from the installed copy
  - `req-cmp-013-no-library.txtar`
  - `req-cmp-013-a-configuration-with-errors.txtar`

### Implementation for User Story 10

- [X] T065 [US10] Add `PinState(c)` in `internal/config/pins.go`, giving `pinned`, `not pinned`, `differs` or `not installed`, and `Model.FromLibrary()`. Tag `PinState` with `// bondstone: REQ-CMP-013`
- [X] T066 [US10] Implement `runPacks` in `internal/cli/packs.go` and tag it `// bondstone: CMD-packs`. It runs `Load` only, so an environment error of the profile still ends it with 3. It reports no diagnostic and lists what research R7 says:
  - every copy in `.bondstone/<kind>s/` and in the library, with version and description read quietly;
  - the state of each copy, and `named-by` in order of application;
  - a line for each pin that the library does not hold;
  - sorted by kind, then name, with the repository's copy first.

  Tag the listing with `// bondstone: REQ-CMP-013`
- [X] T067 [US10] Render `Report.Packs` in `internal/diag/report.go` and `internal/diag/json.go` as contracts/cli.md *Output of `packs`* says (data-model.md `PacksPart.Library`, `PacksPart.LookedIn`, `PacksPart.Components`). Text writes `Library: …` and padded columns. JSON writes `library` (`null` when none), `looked-in` and `components`, with paths in `/`

**Checkpoint**: Every `req-cmp-*` script passes.

---

## Phase 13: User Story 11 - Accept only names that every YAML reads as text (Priority: P11)

**Goal**: A name that YAML 1.1 or 1.2 can read as a boolean or a null is refused.

**Independent Test**: The scenarios of REQ-CFG-011.

### Tests for User Story 11 ⚠️

- [X] T068 [P] [US11] Write `testdata/scripts/req-cfg-011-names-that-yaml-can-read-as-something-else.txtar`, which expects six errors and status 2. The two existing `req-cfg-011-*` scripts must still pass

### Implementation for User Story 11

- [X] T069 [US11] In `internal/config/names.go`, refuse `y`, `n`, `yes`, `no`, `true`, `false`, `on`, `off` and `null` as names, saying that YAML can read the name as a boolean or a null. Do it in the function already tagged `REQ-CFG-011`, so the tag stays

**Checkpoint**: Every `req-cfg-011-*` script passes.

---

## Phase 14: User Story 12 - Explain every new check (Priority: P12)

**Goal**: The tool explains `waiver.invalid`, `waiver.expired` and `waiver.unused`, and every diagnostic in the scenarios of CAP-configuration, CAP-components and CAP-documents has a hint.

**Independent Test**: The scenarios of REQ-OUT-005.

### Tests for User Story 12 ⚠️

- [X] T070 [P] [US12] Extend *Every built-in check is explained* in `internal/diag/checks_test.go`:
  - The list of REQ-OUT-005 gains `waiver.invalid` and `waiver.expired` (error) and `waiver.unused` (warn).
  - The explanation of `waiver.unused` must say that a waiver of a diff rule is not reported for dropping nothing.
- [X] T071 [P] [US12] Extend *Every diagnostic has a hint*:
  - `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go` also runs `req-cmp-*.txtar`.
  - `checkHints` in `cmd/bondstone/script_test.go` also runs `update` again as `update --format json`, which changes nothing because the second update has nothing to change. It runs `update --restore` and `packs` again with `--format json` too.

### Implementation for User Story 12

- [X] T072 [US12] Complete `internal/diag/checks.go` and `diag.HintFor` until T070 and T071 pass:
  - Explain the three `waiver.*` checks.
  - Give each new problem kind of `config.invalid` a hint written for its case: presets, circles, copies, pins (`bondstone update` where it helps), severities, locks and waivers.

  The registry keeps its tag `REQ-OUT-005`.

**Checkpoint**: `go test ./...` passes, except `TestPinsOfThisRepository` (T075).

---

## Phase 15: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, the repository, its example, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on. `pack test` comes with build `rules` and does not exist yet. So `scripts/verify.sh` runs no fixture in this build, and no fixture is changed or listed.

- [X] T073 Make `scripts/verify.sh` install the library as research R12 says:
  - Build the binary into `$tmp/bin/bondstone$(go env GOEXE)`.
  - Copy `library/` to `$tmp/share/bondstone/library/`.
  - Under the heading `== bondstone update --restore`, run `update --restore`. A failure is named `bondstone update --restore`.
  - Then run `check`.

  Update the header comment: the engine finds the library beside it, as users install it, and `pack test` comes with build `rules`. CI keeps running `verify.sh`, so no workflow changes
- [X] T074 Move what the engine can do from now on from `.bondstone/profile.full.yaml` to `.bondstone/profile.yaml`:
  - The active profile takes `extends: [starter-cli@^1.0]` and the full profile's `severities`, instead of its `packs` and `bridges`.
  - The full profile then differs only by `adapters` (build `adapter`).
  - Update the comments at the top of both files. Drop the `diff -r` advice, and say that the copies are gone.
  - Delete `.bondstone/packs/` and `.bondstone/bridges/`.
  - Install the engine and the library into a scratch prefix as `specs/003-configuration/quickstart.md` says. Run `bondstone update` at the root, which writes `.bondstone/pins.yaml` with 14 pins.
- [X] T075 Pin the example. Copy `example/` to a scratch folder, run `git init` and `git add -A`, and run `bondstone update` there with the installed library. Copy the `.bondstone/pins.yaml` it wrote to `example/.bondstone/pins.yaml`. Update the comment in `example/.bondstone/profile.yaml`: `adr`, `capability` and `adr-capability` come from the installed library, pinned. `TestPinsOfThisRepository` now passes
- [X] T076 Run `bondstone check` at the root with the scratch prefix of T074. Correct this repository's documents in `docs/adr/`, `docs/capabilities/` and `docs/cli/` as its hints say, until it reports no error and no warning, and the four Go tests about this repository pass. A problem in a library component is fixed in `library/`, and then T074 and T075 are run again to pin it. A fix that would weaken the configuration, such as a severity, a waiver or a `not-documents` entry for a real document, is not made: ask the user instead
- [X] T077 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`:
    - *Build and run* installs the engine and the library into one prefix, since `bin/bondstone` without a library stops on `starter-cli`.
    - Describe the harness commands `engine`, `library`, `expand`, `settime` and `sametime`.
    - Name `TestPinsOfThisRepository` among the Go tests about this repository.
    - `scripts/verify.sh` runs `update --restore`, then `check`.
    - After a change to a library component, pin again with `bondstone update` here and in `example/`, as T074 and T075 do.
  - `docs/format.md`, where the engine reads presets, `severities`, `locks`, `waivers` or `.bondstone/pins.yaml` differently from what it says.
  - `specs/003-configuration/quickstart.md`, where the counts or messages differ from the output.
- [X] T078 Let the commands in `companion/spec-kit` use the bondstone commands that exist now: `profile check`, `check`, `packs` and `update`.
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening says that these four exist.
    - *Where things are*: components from the installed library are pinned in `.bondstone/pins.yaml`, which only `bondstone update` writes, and `bondstone packs` lists what is available, in use and pinned.
    - The table gains the rows *List the components* (`bondstone packs`, which exists), *Pin components* (`bondstone update`, which exists, only when the user agrees) and *Verify the pins* (`bondstone update --restore`, which exists).
    - *Check* says that `bondstone check` now applies severities and waivers and reports expired and unused waivers. Still by hand: the rules of the profile, presets, packs and bridges, at their effective severity and without what a waiver drops.
    - *Always* keeps *never move a pin*: never run `bondstone update` without the user. `--restore` moves nothing.
  - In the *Check* step of `speckit.bondstone.design.md`, `speckit.bondstone.decide.md`, `speckit.bondstone.cli.md`, `speckit.bondstone.bug.md`, `speckit.bondstone.release.md` and `speckit.bondstone.finish.md` under `companion/spec-kit/extension/commands/`: when `bondstone check` stops with an environment error about pins, report it and ask the user before running `bondstone update`.
  - In *Collect* of `speckit.bondstone.release.md`: find the waivers that have expired or expire within 30 days with `bondstone check --date <today + 30 days>`, whose `waiver.expired` lists them.
- [X] T079 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md` and the installed commands (`.claude/skills/speckit-bondstone-*/`) now name `bondstone packs` and `bondstone update`, so that finish uses them when this build ends
- [X] T080 Run the install, the scenarios and the by-hand table of `specs/003-configuration/quickstart.md`, then `scripts/verify.sh bondstone-v01`. Both pass, and the working tree holds no file that the runs wrote

---

## Phase 16: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself. It accepts ADR-002, ADR-003, ADR-029, ADR-033 and ADR-034 once the user agrees.

The implementing tasks above tagged the code of every requirement. Before activating a requirement, check that it is tagged in code outside tests with `grep -rn "bondstone: REQ-…" --include=*.go . | grep -v _test.go`. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement, `draft` to `active` for a capability, and `planned` to `experimental` for a command.

- [X] T081 Update CAP-components in `docs/capabilities/CAP-components.md` so that it says what was built. Correct in place every requirement and scenario whose wording the implementation showed to be wrong or unclear, such as a message, a place, a count or a fingerprint
- [X] T082 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-006, 008 to 011, 021, 022, 025, 027 to 029, and 031 to 038, with their scenarios as the scripts run them
- [X] T083 Update CAP-documents in `docs/capabilities/CAP-documents.md` so that it says what was built: REQ-DOC-001 with effective severities, waivers and the checks on waivers
- [X] T084 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built:
  - REQ-OUT-004 with the environment error of pins.
  - REQ-OUT-005 with the list of checks as the registry holds it, and the scripts of CAP-components.
  - REQ-OUT-006.
- [X] T085 Update the reference `docs/cli/CMD-check.md` to match the code: `--strict`, `--date`, the exit codes, the example of `waiver.expired` and its hint, and the hint of a command line that cannot be parsed. CMD-check is `experimental` already and stays so
- [X] T086 Update the reference `docs/cli/CMD-profile-check.md` to match the code: `--strict`, `--date`, the `presets` count, the environment error of a pin and its hint, and the hint for no command. CMD-profile-check is `experimental` already and stays so
- [X] T087 Update the reference `docs/cli/CMD-packs.md` to match the code: the synopsis, options, exit codes, text lines, states, and JSON keys. Check that its code is tagged `bondstone: CMD-packs`, and move CMD-packs from `planned` to `experimental`
- [X] T088 Update the reference `docs/cli/CMD-update.md` to match the code: the synopsis, names, `--restore`, exit codes, change lines, the refusal, the restore line, and JSON keys. Check that its code is tagged `bondstone: CMD-update`, and move CMD-update from `planned` to `experimental`
- [X] T089 Activate REQ-CMP-001 in `docs/capabilities/CAP-components.md`, and CAP-components with it, from `draft` to `active`
- [X] T090 Activate REQ-CMP-002 in `docs/capabilities/CAP-components.md`
- [X] T091 Activate REQ-CMP-003 in `docs/capabilities/CAP-components.md`
- [X] T092 Activate REQ-CMP-004 in `docs/capabilities/CAP-components.md`
- [X] T093 Activate REQ-CMP-005 in `docs/capabilities/CAP-components.md`
- [X] T094 Activate REQ-CMP-006 in `docs/capabilities/CAP-components.md`
- [X] T095 Activate REQ-CMP-007 in `docs/capabilities/CAP-components.md`
- [X] T096 Activate REQ-CMP-008 in `docs/capabilities/CAP-components.md`
- [X] T097 Activate REQ-CMP-009 in `docs/capabilities/CAP-components.md`
- [X] T098 Activate REQ-CMP-010 in `docs/capabilities/CAP-components.md`
- [X] T099 Activate REQ-CMP-011 in `docs/capabilities/CAP-components.md`
- [X] T100 Activate REQ-CMP-012 in `docs/capabilities/CAP-components.md`
- [X] T101 Activate REQ-CMP-013 in `docs/capabilities/CAP-components.md`
- [X] T102 Activate REQ-CFG-031 in `docs/capabilities/CAP-configuration.md`
- [X] T103 Activate REQ-CFG-032 in `docs/capabilities/CAP-configuration.md`
- [X] T104 Activate REQ-CFG-033 in `docs/capabilities/CAP-configuration.md`
- [X] T105 Activate REQ-CFG-034 in `docs/capabilities/CAP-configuration.md`
- [X] T106 Activate REQ-CFG-035 in `docs/capabilities/CAP-configuration.md`
- [X] T107 Activate REQ-CFG-036 in `docs/capabilities/CAP-configuration.md`
- [X] T108 Activate REQ-CFG-037 in `docs/capabilities/CAP-configuration.md`
- [X] T109 Activate REQ-CFG-038 in `docs/capabilities/CAP-configuration.md`
- [X] T110 Activate REQ-OUT-006 in `docs/capabilities/CAP-output.md`
- [X] T111 REQ-CFG-006 in `docs/capabilities/CAP-configuration.md` is active already. Check that the profile's keys in `internal/config/profile.go` carry `bondstone: REQ-CFG-006`, and leave its status
- [X] T112 REQ-CFG-008 in `docs/capabilities/CAP-configuration.md` is active already. Check that the reading of references in `internal/config/refs.go` and `internal/semver/` carries `bondstone: REQ-CFG-008`, and leave its status
- [X] T113 REQ-CFG-009 in `docs/capabilities/CAP-configuration.md` is active already. Check that the loading of components in `internal/config/component.go` carries `bondstone: REQ-CFG-009`, and leave its status
- [X] T114 REQ-CFG-010 in `docs/capabilities/CAP-configuration.md` is active already. Check that the manifest keys in `internal/config/component.go` carry `bondstone: REQ-CFG-010`, and leave its status
- [X] T115 REQ-CFG-011 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/names.go` carries `bondstone: REQ-CFG-011`, and leave its status
- [X] T116 REQ-CFG-021 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/resolve.go` carries `bondstone: REQ-CFG-021`, and leave its status
- [X] T117 REQ-CFG-022 in `docs/capabilities/CAP-configuration.md` is active already. Check that the check of fix commands in `internal/config/rules.go` carries `bondstone: REQ-CFG-022`, and leave its status
- [X] T118 REQ-CFG-025 in `docs/capabilities/CAP-configuration.md` is active already. Check that the path check in `internal/config/paths.go` carries `bondstone: REQ-CFG-025`, and leave its status
- [X] T119 REQ-CFG-027 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/groups.go` carries `bondstone: REQ-CFG-027`, and leave its status
- [X] T120 REQ-CFG-028 in `docs/capabilities/CAP-configuration.md` is active already. Check that the counts in `internal/config/load.go` and `internal/diag/` carry `bondstone: REQ-CFG-028`, and leave its status
- [X] T121 REQ-CFG-029 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/refnames.go` carries `bondstone: REQ-CFG-029`, and leave its status
- [X] T122 REQ-DOC-001 in `docs/capabilities/CAP-documents.md` is active already. Check that `check` in `internal/cli/check.go` carries `bondstone: REQ-DOC-001`, and leave its status
- [X] T123 REQ-OUT-004 in `docs/capabilities/CAP-output.md` is active already. Check that the outcome code in `internal/diag/report.go` carries `bondstone: REQ-OUT-004`, and leave its status
- [X] T124 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that the registry in `internal/diag/checks.go` carries `bondstone: REQ-OUT-005`, and leave its status

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T002 after T001.
- **Foundational (Phase 2)**: Depends on Setup. T007 after T003–T006. T008 before T009. Blocks all user stories.
- **User Stories (Phases 3–14)**: In priority order, P1 to P12. Each builds on what the stories before it load:
  - US2 checks what US1's presets declare.
  - US3 chooses copies among the components that US1 gathers. US4 pins what US3 takes from the library, and US5 writes those pins.
  - US6 layers severities over US1's order of presets. US7 locks those layers.
  - US8 judges waivers against US6's severities and US7's locks. US9 reports on US8's waivers.
  - US10 lists US3's copies with US4's pin states.
  - US11 stands alone.
  - US12 covers every check and diagnostic of US1–US11.
- **Polish (Phase 15)**: Depends on all user stories. T073 first. T074 before T075, and both before T076. T077 alongside T076. T078 before T079. T080 last.
- **Documents (Phase 16)**: Depends on Polish. T081–T088 first. Then T089–T124 in any order, except that T089 also activates the capability.

### Scenario scripts across stories

Each story first writes the scripts of the requirements it delivers, and they fail. A script that needs `bondstone update`, severities, waivers that expire or `packs` passes only once the story that brings it is done. Each checkpoint names what passes then. By the end of US10 every script passes.

### Within Each User Story

- Scripts and unit tables come first, and they fail before the implementation.
- Readers in `internal/config` come before `internal/gate` and the commands that use them.
- Tags go in with the code that does what the requirement says, in the same task. Each new check goes into `diag.Checks` in the task that first reports it.

### Parallel Opportunities

- T003, T004, T005 and T006 in Foundational. T009 alongside T007.
- Every script task of a story ([P]), since they write different files.
- Within US3: T026 and T027. Within US4: T030 and T035. Within US5: T039, T044 and T045. Within US12: T070 and T071.
- T077 alongside T076.

---

## Parallel Example: User Story 3

```bash
# The scripts of User Story 3 together:
Task: "Scripts for REQ-CMP-001 in testdata/scripts/req-cmp-001-*.txtar"
Task: "Scripts for REQ-CMP-002 in testdata/scripts/req-cmp-002-*.txtar"
Task: "Scripts for REQ-CMP-003 in testdata/scripts/req-cmp-003-*.txtar"

# Then the two halves of the library package together:
Task: "Find in internal/library/find.go"
Task: "Open in internal/library/library.go"
```

## Parallel Example: User Story 5

```bash
Task: "Unit table for Plan and Encode in internal/pins/pins_test.go"
Task: "Scripts for REQ-CMP-008 to REQ-CMP-012 in testdata/scripts/req-cmp-01*-*.txtar and req-cmp-00[89]-*.txtar"
Task: "Plan in internal/pins/plan.go"
Task: "Encode in internal/pins/encode.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: the harness and the Go tests with an installed library.
2. Complete Phase 2: data, stubs and wiring.
3. Complete Phase 3: presets from the repository, applied in order and counted.
4. **STOP and VALIDATE**: The scripts of REQ-CFG-006, 008, 009, 010, 028, 031 and 032 pass, except those marked for later stories.

### Incremental Delivery

1. US1 and US2: presets from the repository, checked like the profile.
2. US3, US4 and US5: the installed library, pinned and verified, and `bondstone update`. Every scenario that needs pins passes from here on.
3. US6 and US7: severities in layers, `--strict`, and locks.
4. US8 and US9: waivers, the date of a run, and the checks on waivers.
5. US10: `bondstone packs`.
6. US11 and US12: names that YAML reads as text, and every new check explained.
7. Polish: this repository and its example take the library, and the companion uses the new commands.
8. Documents: activate, update and move to experimental.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- The [Story] label maps a task to its user story for traceability.
- Never weaken the configuration to make a check pass, by a severity or a waiver: ask the user instead.
- A change to `library/` fails `TestPinsOfThisRepository` until this repository and its example are pinned again (T074, T075).
- Commit after each task or logical group.
