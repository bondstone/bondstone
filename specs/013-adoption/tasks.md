---

description: "Task list for the feature Adoption"
---

# Tasks: Adoption

**Input**: Design documents from `specs/013-adoption/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/check.md, contracts/baseline.md, contracts/report.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`CRLF and a byte-order mark stay` gives `crlf-and-a-byte-order-mark-stay`, `Not UTF-8` gives `not-utf-8`). A scenario that runs a command "and then" another, or "in each" of two copies, is one script. A scenario that names "the repository of" another scenario writes that repository again in its own archive, so that every script runs alone. REQ-AGT-011 is about the skill of this repository, which no script repository holds: it is held by `TestSkill` in `cmd/bondstone/skill_test.go`.

Every scenario of this build runs on a small repository of its own, never on the example, which gets no list of known violations. A repository whose components declare views runs `exec bondstone gen` before it commits and before it checks, as a user would, unless the scenario is about a stale view, as *The first list* of REQ-ADO-005 is. A scenario with a base builds its history with git 2.25's commands, as AGENTS.md says: `git init`, `git symbolic-ref HEAD refs/heads/main` before the first commit, `git checkout -q -b work`, the files of the change from a folder of the archive outside the repository, `git merge --no-ff` for a branch that merges `main`, and `git commit --cleanup=verbatim -F <file>` for a message from the archive; the id of a commit comes from the harness's `rev`, and a file that names it is written with `expand`. A scenario that says "the library of this repository installed, pins that `bondstone update` wrote" runs `engine`, `library` and `exec bondstone update` before its first commit. CRLF, a byte-order mark and UTF-16 are made with the harness's `crlf`, `bom` and `utf16le`; `\` between folders runs under `[windows]`. Where a scenario gives JSON keys, the script asserts them with `stdout` on the exact text that the JSON writer gives (`"suppressed": "known"`), or compares with a `want.json` of its archive where it gives a whole object or list. Where a scenario says that a file "keeps its bytes", the script saves a copy before the command and compares with `cmp` after it. Where it gives a fingerprint, the script holds the 64 hexadecimal digits literally, computed once with `printf '<rule>\0node:<id>\0<detail>' | sha256sum` when the script is written, and the unit test of `diag.Fingerprint` holds the same value. Scripts with a waiver, an `until` or an expired waiver give `--date` to every command that takes it.

**Acceptance**: Scenario 8 of section 17 of `docs/design.md`, *Adoption*, runs on a small repository of its own, as section 17 gives every scenario after the sixth: `testdata/scripts/acceptance-8-adoption.txtar`, whose first two lines are `# Acceptance: 8. Adoption` and `# A newly adopted rule recorded once, then a new violation and its entry: adoption`, and which compares `check --base=main --format json` after `bondstone baseline` with a `want.json` of its archive (T067).

**The active requirements this build changes** are REQ-OUT-001, REQ-OUT-002, REQ-OUT-005, REQ-CFG-006, REQ-CFG-022, REQ-CFG-035, REQ-EDT-017, REQ-EXM-001, REQ-HIS-001, REQ-RUL-019, REQ-RUL-020, REQ-RUL-022 and REQ-AGT-011. The design commit 956880a added the scenarios *A known violation* (REQ-OUT-001), *A known violation as data* (REQ-OUT-002), *The adoption commit* (REQ-CFG-006), *The checks on known violations* (REQ-CFG-035), *The checks on known violations are refused* (REQ-EDT-017), *Rules that are never known* (REQ-RUL-019) and *Never known* (REQ-RUL-020); and it changed *As data* of REQ-RUL-019 (`known` in each entry), *Fixes for commands that come later* of REQ-CFG-022 (no longer `report`), *Only commands that exist* of REQ-AGT-011 (`init` or `graph`, no longer `baseline`), and both scenarios of REQ-OUT-005 (three more checks; CAP-adoption and CAP-report among the capabilities whose every diagnostic has a hint). Each new scenario gets a script, each changed one's script or Go test is rewritten after its new text. REQ-RUL-022 now says whether a check's violations may be known, and REQ-EXM-001 and REQ-HIS-001 changed only in their text: their scenarios are unchanged, their scripts must still pass, and the two scripts of REQ-RUL-022 also assert the line `Known violations:` (T030). A script of an earlier build whose output changes only because a diagnostic now has the JSON key `known`, the hint that lists the commands now names `baseline` and `report`, `rules` now has the column `never known`, `explain` now writes `Known violations:`, or a fix of `report` is now offered, changes its expected output, never its scenario (T021, T033, T041, T087, T088).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and only there: reading `.bondstone/known.yaml` (REQ-ADO-007); the identity of an entry and of a violation (REQ-ADO-006); marking a matched violation as known (REQ-ADO-008); whether a rule or check may be known, and the record of a preset's `{known: false}` lock (REQ-ADO-009); the entries that match nothing and why (REQ-ADO-010); the bytes of a recorded list, and the recording of `baseline` (REQ-ADO-005); the bytes of a pruned list, and the pruning of `baseline --prune` (REQ-ADO-011); the entries added since the base (REQ-ADO-012); what a change newly adopts (REQ-ADO-013); the key and the causes of `known.added` in exemptions (REQ-ADO-014); `adopted` in the profile (REQ-CFG-006), writing it and the refusals of `--adopted` (REQ-ADO-001); deciding that a change adopts bondstone and skipping what it is not held to (REQ-ADO-002); pairing a node with its version at the adoption commit, and taking the list there as held at the base (REQ-ADO-003); reporting an adoption commit that is not there (REQ-ADO-004); ` Known:` in a text line (REQ-OUT-001); `known` and `"suppressed": "known"` in JSON (REQ-OUT-002); the three new checks (REQ-OUT-005, in the region of `internal/diag/checks.go` that carries it); the SARIF log, its fingerprint and URIs, and the refusal of `--format sarif` by other commands (REQ-OUT-007); the reset key among the keys read (REQ-EXM-001, in `ExemptKeys`, which carries it); the refusal of a waiver of a check on known violations in the profile (REQ-CFG-035) and by `waive` (REQ-EDT-017); the column and the JSON key `never known` (REQ-RUL-019); the line and the JSON key of `explain` (REQ-RUL-020, REQ-RUL-022); pairing `suppressed: known` in a fixture (REQ-FXT-009); each count of `report` (REQ-REP-001 to REQ-REP-004), `--days` (REQ-REP-003), and its outcome, text sections and JSON object (REQ-REP-005). Each is a function of its own with its own tag, so that a later build that wires in more (`graph`, `init`, another format) adds functions and calls without touching an earlier requirement. `runBaseline` is tagged `// bondstone: CMD-baseline` and `runReport` `// bondstone: CMD-report`, as `runCheck` is for CMD-check. Code that only wires parts together gets no tag:

- the data types and fields of data-model.md: `config.KnownEntry`, `Model.Known`, `Profile.Adopted`, `Profile.AdoptedPlace`, `diag.Diagnostic.Known`, `BaselinePart`, `BaselineCounts`, `TallyPart`, `SARIFPart`, `RuleLine.Known`, the fields of `ExplainPart`, `gate.Result`, `gate.Judged`, `known.Matched`, `known.Version`;
- `gate.Judge` returning what `Apply` already computes, and `Apply` calling it; `checkResult`'s new fields and the calls of `checkRepo` in their order; filling `Report.SARIF` in `runCheck`;
- `cli.Commands`, the dispatch, the options and hints of the command lines of `baseline` and `report` (but `--days`, and the refusal of `--format sarif`); `repo.CommitOf`, `repo.IsAncestor` and `repo.OnTarget`, which only run git; marking `report` built in `config.Commands`; converting `known`, `tally` and `gate` values into parts;
- the tests and their fixtures, but `TestSkill`, which carries REQ-AGT-011 already.

The exceptions the plan names: REQ-ADO-015 has no code of its own, since it holds when `baseline` and `check` run together: it is tagged with REQ-ADO-012 on `known.Added`, `// bondstone: REQ-ADO-012, REQ-ADO-015` (T068); AGENTS.md says so (T091). The tags that already exist stay where they are, also when the tagged function now does more: `REQ-CFG-033`, `REQ-CFG-035` and the others in `internal/gate/gate.go`; `REQ-EXM-001, REQ-FXT-005` on `ExemptKeys`; `REQ-EXM-002` to `REQ-EXM-007` in `internal/rules/exempt.go`; `REQ-HIS-006` and `REQ-HIS-012` in `internal/history/history.go`; `REQ-HIS-002` and `REQ-HIS-003` in `internal/repo/base.go`; `REQ-RUL-019` in `internal/cli/rules.go` and `internal/diag/parts.go`; `REQ-RUL-020` and `REQ-RUL-022` in `internal/cli/explain.go`; `REQ-EDT-017` in `internal/editing/waive.go`; `REQ-FXT-005` on `suppressedAlike`; `REQ-OUT-001`, `REQ-OUT-002` and `REQ-OUT-005` in `internal/diag/`; `CMD-check`, `CMD-rules`, `CMD-explain`, `CMD-waive`, `CMD-profile-check` and `CMD-pack-test` on their functions.

**This repository's own change**: No task edits a line inside a region tagged for a capability that spec.md does not list under `modifies` (CAP-documents, CAP-code, CAP-views, CAP-components, CAP-adapters) or for a command it does not list under `delivers-commands` (CMD-gen, CMD-new, CMD-status, CMD-supersede, CMD-packs, CMD-update, CMD-context). New code goes into new files (`internal/known/`, `internal/tally/`, `internal/config/known.go`, `internal/history/adoption.go`, `internal/editing/adopted.go`, `internal/diag/sarif.go`, `internal/cli/baseline.go`, `internal/cli/report.go`), and the functions of those regions are called, not changed: `documents.Check`, `code.Check`, `views.Check`, `config.Load`'s reading of pins and components, `pins`, `library`. In particular: nothing in `internal/documents/`, `internal/code/`, `internal/views/`, `internal/pins/`, `internal/library/`, `internal/athand/`, nor in `internal/config/pins.go`, `adapters.go`, `catalogue.go`, `copies.go`, `idpattern.go`, `lifecycle.go`, `pathpattern.go` or `paths.go`; nothing in `internal/repo/repo.go` or `ignored.go`, and in `internal/repo/base.go` only new exported functions beside `commitOf` and `isAncestor`, which stay as they are; in `internal/cli/check.go` nothing in the region tagged `REQ-DOC-001`; nothing in `internal/cli/gen.go`, `new.go`, `status.go`, `supersede.go`, `packs.go`, `update.go` or `context.go`; in `internal/diag/report.go` nothing in the regions tagged `REQ-VEW-011`, `REQ-DOC-001`, `CMD-packs` or `REQ-CMP-008`, and in `internal/diag/json.go` nothing in those tagged `REQ-VEW-012` or `REQ-DOC-001`. Should a task need such an edit, it stops and brings it to the user; only with the user's agreement does it update that document in this change and add it to `modifies` or `delivers-commands` of spec.md, never a severity, a waiver, a known violation or a trailer the user has not agreed to.

**Organization**: One phase per user story of spec.md, then Polish and Documents. `NeverKnown` is foundational, since recording (US1), matching (US1, US3), `rules` and `explain` (US2) and fixtures (US7) all ask it. A script of an earlier story whose scenario needs a later one passes once that story is done, and each checkpoint says what passes then: *A file moves* of REQ-ADO-006 waits for `known.unmatched` (US3), *Entries that may not be known* of REQ-ADO-009 too. `report` is marked built, and so offered as a fix, only in US9, once it works.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US9)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, `library/`, whose manifests and templates this build is not expected to change, `example/`, `skill/` and `companion/spec-kit/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The data types of data-model.md, unused yet. Nothing gets a tag, and no behaviour changes: `go test ./...` passes as before.

- [X] T001 [P] Add the data types of data-model.md to the packages that exist, unused yet: in `internal/config/`, `KnownEntry` with `Rule`, `Node`, `File`, `Detail *string` and `Place` (data-model.md `config.KnownEntry.Node`, `config.KnownEntry.File`, `config.KnownEntry.Detail`, `config.KnownEntry.Place`), `Model.Known` (data-model.md `config.Model.Known`), `Profile.Adopted` and `Profile.AdoptedPlace` (data-model.md `config.Profile.Adopted`), and in the new file `internal/config/known.go` `ReadKnown` and `(*Model).NeverKnown` with the signatures of data-model.md, returning nothing and `""`; in `internal/gate/gate.go`, `Result` (`Kept`, `Dropped`, `Waivers`) and `Judged` (`Waiver`, `State`, `Dropped`) (data-model.md `gate.Judge`); in the new file `internal/history/adoption.go`, `Adoption` with its signature, returning nothing (data-model.md `history.Adoption`); in the new file `internal/editing/adopted.go`, `Adopt` with its signature, returning its input (data-model.md `editing.Adopt`). Edit no region named under *This repository's own change*. `go build ./...` passes
- [X] T002 [P] Add the data types of data-model.md `diag`, unused yet, in `internal/diag/diag.go`: `Diagnostic.Known int`, 0 for every diagnostic (data-model.md `diag.Diagnostic.Known`); `Report.Baseline *BaselinePart` with `Changes`, `Known *BaselineCounts` (`Written`, `New`, `Removed`, `Unrecorded{Errors, Warnings}`), `Adopted` and `Refused` (data-model.md `diag.Report.Baseline`); `Report.Tally *TallyPart` with `Nodes`, `Coverage`, `Waivers`, `Known` and `Exemptions`, as CMD-report *Machine output* lists them (data-model.md `diag.Report.Tally`); `Report.SARIF *SARIFPart`, the description and effective severity of each rule or check with a result (data-model.md `diag.Report.SARIF`); `RuleLine.Known bool` and the known fields of `ExplainPart` (data-model.md `diag.RuleLine.Known`). Neither writer prints them yet. `go build ./...` and `go test ./internal/diag/...` pass
- [X] T003 [P] Add the new packages, unused yet: `internal/known` with `Key`, `Matched`, `Version` (its repository, graph and list) and the functions `Apply`, `Added`, `Record` and `Prune` with the signatures of data-model.md `known`, each returning its input or nothing; `internal/tally` with `Count` returning an empty `diag.TallyPart` (data-model.md `tally.Count`). `diag` imports neither. `go build ./...` passes

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The gate gives what waivers dropped and each waiver's state; the model says which violations may never be known; `baseline` and `report` parse their command lines and run one function each that the stories fill in.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T004 Write `gate.Judge` in `internal/gate/gate.go` (research R3, data-model.md `gate.Judge`): what `Apply` does today, giving besides `Kept` the diagnostics that valid waivers dropped as `Dropped`, and for each waiver of the profile its `State` (`invalid`, `expired` or in force) and how many diagnostics it dropped; `Apply` returns `Judge(...).Kept` and its callers stay as they are. The tags of the regions of `gate.go` stay where they are; the split is wiring and adds no tag. Write `internal/gate/gate_test.go`: a waiver in force that drops two diagnostics, one that drops nothing, an expired one and an invalid one give those states and counts, `Kept` is what `Apply` gave before, and `Dropped` holds what the waiver in force dropped in the order found (depends on T001)
- [X] T005 [P] Write `(*Model).NeverKnown(name)` in `internal/config/known.go`, tagged `// bondstone: REQ-ADO-009` (research R4, data-model.md `config.(*Model).NeverKnown`): `""` for a rule or check whose violations may be known; `"declaration"` for a rule declared with `known: false`; `"preset <name>"` for one that a preset in use locks with `{known: false}`; `"kind"` for a diff rule and for a built-in check of the areas `config`, `history`, `exemption`, `view`, `waiver` and `known`; a lock `{}` accepts known violations. Record which preset locks a rule with `{known: false}` while locks are applied, in a function of its own in `internal/config/severities.go` tagged `// bondstone: REQ-ADO-009`, leaving the regions tagged `REQ-CFG-033` and `REQ-CFG-034` as they read locks today. Write `internal/config/known_test.go` with a test of `NeverKnown` for each of the five answers, a lock `{}`, and an unknown name (depends on T001)
- [X] T006 [P] In `internal/cli/cli.go`, add `baseline` and `report` to `Commands`, after `context`, so that the hint `The commands are: …` names them, and dispatch both to `command`; in `internal/cli/command.go`, read the command line of `baseline` (`--prune`, `--adopted=<rev>` with its value only after `=`, `--date`, `--format text|json`, `-C`) and of `report` (`--base[=<rev>]`, `--trailer` and `--no-exemptions` parsed by the code that parses them for `check`, called and not edited, `--days`, `--date`, `--format text|json`, `-C`), with the hints of contracts/baseline.md *Command line* and contracts/report.md *Command line*: `--prune` with `--adopted`, `--adopted` without `=<value>` or with an empty one, `--adopted <rev>` with a space, `--trailer` or `--no-exemptions` without `--base` are command lines that cannot be parsed, exit status 3, nothing on standard output. `--days` itself comes in US9. Edit no line of the regions tagged `REQ-HIS-001` or `REQ-EXM-006`. Wiring, no tag. Add unit tests to `internal/cli/cli_test.go` for each of these command lines, and update the test of the hint that lists the commands
- [X] T007 Write `runBaseline` in the new file `internal/cli/baseline.go`, tagged `// bondstone: CMD-baseline`, and `runReport` in the new file `internal/cli/report.go`, tagged `// bondstone: CMD-report`, each choosing its mode and calling functions that the stories write, writing nothing yet; in `internal/cli/check.go`, let `checkRepo` call `gate.Judge` where it calls `gate.Apply`, and keep in `checkResult` the gated diagnostics as `violations`, the waivers' states as `waivers` and, empty for now, `matched` (research R3, data-model.md `fixtures, tally (new), cli`). Edit nothing in the region tagged `REQ-DOC-001`. Wiring, no tag but the two of the commands. `go test ./...` passes as before (depends on T004, T006)

**Checkpoint**: Foundation ready. `bondstone baseline` and `bondstone report` parse their command lines and run, doing nothing yet; the gate says what waivers dropped; the model says which violations may never be known.

---

## Phase 3: User Story 1 - Record known violations and list them as info (Priority: P1) 🎯 MVP

**Goal**: `bondstone baseline` records the errors and warnings of a check once in `.bondstone/known.yaml`, by rule, node or file and detail; every command reads and checks the list; every check lists a matched violation as info, marked as known with the place of its entry, in text and JSON, failing nothing, also with `--strict`. The engine's list of built-in checks gains the three new checks, and CAP-adoption and CAP-report join *Every diagnostic has a hint*.

**Independent Test**: The scripts of REQ-ADO-005 to REQ-ADO-008 and the new scripts of REQ-OUT-001 and REQ-OUT-002 pass, but *A file moves* of REQ-ADO-006, which waits for US3; `TestEveryCheckIsExplained` and the unit tests of `known` and of reading the list pass.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [X] T008 [P] [US1] Write unit tests in `internal/known/key_test.go` for the identity of REQ-ADO-006 (research R2, data-model.md `known.Key`, `config.KnownEntry.Detail`): an entry and a diagnostic with the same rule, node and detail have the same key; a diagnostic on no node takes its file, with `/` between folders; an empty detail differs from none; line, column and message count for nothing; two diagnostics that differ only by line give one key
- [X] T009 [P] [US1] Write unit tests in `internal/known/apply_test.go` for the marking of `Apply` (research R3, data-model.md `known.Apply`, `diag.Diagnostic.Known`): a kept error and a kept warning that an entry matches become `info` with `Suppressed` `"known"` and `Known` the line of the entry; two diagnostics that one entry matches are both marked; a diagnostic of another detail on the same node keeps its severity; an entry whose rule `NeverKnown` refuses matches nothing; `Matched` and `Unmatched` hold the entries in the order of the file
- [X] T010 [P] [US1] Write unit tests in `internal/known/write_test.go` for `Record` (research R5, contracts/baseline.md *The file*, data-model.md `known.Record`): the first line, `known:`, entries indented by two spaces and keys by four in the order `rule`, `node` or `file`, `detail`; sorted by rule, then node or file, then detail, an entry without detail first, in byte order; repeated entries written once; a value that needs quotes, such as `detail: "a: b"` or a detail that is a number, read back by `yamlx` as given; over old bytes whose first line ends in CRLF every line ends in CRLF, and a byte-order mark stays; no old bytes gives LF and no mark; no entry gives nil
- [X] T011 [P] [US1] Write unit tests in `internal/config/known_test.go` for `ReadKnown` (research R1, data-model.md `config.ReadKnown`, `config.KnownEntry.Node`, `config.KnownEntry.File`, `config.KnownEntry.Place`): a block list and a flow list; a missing file holds no entry; `Place` is the line and column of an entry's first key; both `node` and `file`, neither, no `rule`, an unknown key, a `detail` that is a list, a `rule` that is empty, and a key other than `known` at the top, each one `config.invalid` at its place; CRLF and a byte-order mark read as LF; UTF-16 a `config.invalid` that says it is not UTF-8; an unknown rule and a repeated entry no error
- [X] T012 [P] [US1] Write the seven scripts of REQ-ADO-005 (contracts/baseline.md *Text output*):
  - `testdata/scripts/req-ado-005-the-first-list.txtar` for *The first list*: the pack `adr` with its decision log stale, `ADR-001` without Consequences, the accepted `ADR-002` without Alternatives, the pack `capability` and `CAP-habits` naming `ADR-009` under `constrained-by`, no list; `baseline` writes `.bondstone/known.yaml` compared with `cmp` to a file of the archive holding the first line, `known:` and the three entries in the order of the scenario; standard output lists the `view.stale` error, `created .bondstone/known.yaml` and `Recorded 3 known violations, 3 of them new; 1 error and 0 warnings could not be recorded.`; exit status 1
  - `req-ado-005-then-the-check-passes.txtar` for *Then the check passes*: the same repository, `gen`, `baseline`, then `check` lists the three violations as `info` with ` Known: .bondstone/known.yaml:<line>`, the summary `0 errors, 0 warnings`, exit status 0
  - `req-ado-005-recorded-again.txtar` for *Recorded again*: the repository of *Then the check passes*, then `ADR-001` gets Consequences and `ADR-003` is added without them; `baseline` writes the list with `ADR-003` and without `ADR-001`, and says `Recorded 3 known violations, 1 of them new; …`
  - `req-ado-005-a-waiver-first.txtar` for *A waiver first*: a waiver of `adr/alternatives` on `ADR-002` until 2027-06-30; `baseline --date 2027-01-01` writes no entry of `adr/alternatives`
  - `req-ado-005-nothing-to-record.txtar` for *Nothing to record*: a list whose entries match nothing, no violation; `baseline` deletes it (`! exists`), says `Recorded no known violation; 0 errors and 0 warnings could not be recorded.`, exit status 0
  - `req-ado-005-a-wrong-configuration.txtar` for *A wrong configuration*: `source library/packs/adr .bondstone/packs/adr` with an unknown key in its manifest, and a list; `baseline` reports `config.invalid`, the list keeps its bytes, exit status 2
  - `req-ado-005-crlf-and-a-byte-order-mark-stay.txtar` for *CRLF and a byte-order mark stay*: two copies, the list of one converted with `crlf` and `bom`, both with `ADR-003` added without Consequences; `baseline` in each; the first starts with a byte-order mark and ends every line in CRLF, and converted back to LF without the mark it equals the second with `cmp`
- [X] T013 [P] [US1] Write the five scripts of REQ-ADO-006:
  - `req-ado-006-lines-move.txtar` for *Lines move*: the repository of *Then the check passes*, then ten lines added above the line of `CAP-habits` that names `ADR-009`; `check` lists `link.broken` on `CAP-habits` as known at its new line, exit status 0
  - `req-ado-006-a-document-moves.txtar` for *A document moves*: the same, `docs/adr/ADR-001-x.md` renamed to `docs/adr/ADR-001-y.md`, `gen`; `section.missing` on `ADR-001` listed as known, exit status 0
  - `req-ado-006-one-entry-for-violations-alike.txtar` for *One entry for violations alike*: `ADR-004` proposed with two placeholders and `src/a.go` with two tags naming `REQ-X-9`, `code: {include: ["src/**"]}`; `baseline` writes `{rule: code.unknown-node, file: src/a.go, detail: REQ-X-9}` and `{rule: document.placeholder, node: ADR-004}` once each; `check` lists the four violations as known
  - `req-ado-006-a-file-moves.txtar` for *A file moves*: after `baseline`, `src/a.go` renamed to `src/b.go`; `check` reports both `code.unknown-node` errors in `src/b.go` and `known.unmatched` for the entry of `src/a.go` (passes once US3 is done)
  - `req-ado-006-crlf-and-a-byte-order-mark-count-for-nothing.txtar` for *CRLF and a byte-order mark count for nothing*: two copies of the repository of *The first list*, the documents of one with `crlf` and `bom`; `baseline` in each; the two lists equal with `cmp`
- [X] T014 [P] [US1] Write the four scripts of REQ-ADO-007:
  - `req-ado-007-keys-and-values.txtar` for *Keys and values*: the four wrong entries of the scenario; `profile check`, then `check`, each with four `config.invalid` errors at those entries, the second without `Checked` documents, exit status 2 each
  - `req-ado-007-crlf-and-a-byte-order-mark-read-alike.txtar` for *CRLF and a byte-order mark read alike*: two copies of *Then the check passes*, the list of one with `crlf` and `bom`; `check --format json` in each, the outputs equal with `cmp`
  - `req-ado-007-not-utf-8.txtar` for *Not UTF-8*: the list in UTF-16 (`utf16le`); `check` reports `config.invalid` at `.bondstone/known.yaml` saying that it is not UTF-8, exit status 2
  - `req-ado-007-an-empty-list.txtar` for *An empty list*: `known: []`, no violation; `check` reports nothing, exit status 0
- [X] T015 [P] [US1] Write the two scripts of REQ-ADO-008:
  - `req-ado-008-info-also-when-strict.txtar` for *Info, also when strict*: the repository of *Then the check passes*; `check --strict --format json` with three diagnostics `"severity": "info"` and `"suppressed": "known"`, `"summary": {"errors": 0, "warnings": 0, "infos": 3}` as the JSON writer indents it, `"outcome": "ok"`, exit status 0
  - `req-ado-008-another-violation-on-the-same-node.txtar` for *Another violation on the same node*: `ADR-001` also without Context and `CAP-habits` also naming `ADR-010`; `check` reports `section.missing` with the detail `Context` and `link.broken` with the detail `ADR-010` as errors, the known ones as info, exit status 1
- [X] T016 [P] [US1] Write `testdata/scripts/req-out-001-a-known-violation.txtar` for *A known violation* of REQ-OUT-001: `ADR-001` in `docs/adr/ADR-001-x.md` without Consequences, the list with that entry starting on line 3; `check` writes exactly the line of the scenario followed by the check's hint, and `0 errors, 0 warnings`; and `testdata/scripts/req-out-002-a-known-violation-as-data.txtar` for *A known violation as data* of REQ-OUT-002: the same repository; `check --format json` gives the diagnostic `"severity": "info"`, `"suppressed": "known"`, `"known": 3`, `"exemptions": null`, the summary `{"errors": 0, "warnings": 0, "infos": 1}`, and every other diagnostic `"known": null`

### Implementation for User Story 1

- [X] T017 [US1] Write `ReadKnown` in `internal/config/known.go`, tagged `// bondstone: REQ-ADO-007` (research R1, data-model.md `config.ReadKnown`, `config.KnownEntry.Node`, `config.KnownEntry.File`, `config.KnownEntry.Detail`, `config.KnownEntry.Place`): `.bondstone/known.yaml` of any `repo.Repo`, read with the reader of every other file of the configuration, so that CRLF, a byte-order mark and UTF-16 are handled as there; only `known`, a list of entries with a `rule` that is not empty, exactly one of `node` and `file` that is not empty, and optionally `detail`, each text; every other key, a missing `rule`, both or neither of `node` and `file`, and a value that is no text a `config.invalid` at its place; a missing file no entry. Let `Load` call it and fill `Model.Known`, so that `profile check` and every command that checks the configuration report it (depends on T011)
- [X] T018 [P] [US1] Write `known.Key` in `internal/known/key.go`, tagged `// bondstone: REQ-ADO-006` (research R2, data-model.md `known.Key`): the rule, a NUL, `node:<id>` or `file:<path>`, a NUL, and the detail or a mark for none, made from an entry and from a diagnostic by the same code (depends on T008)
- [X] T019 [US1] Write the marking of `known.Apply` in `internal/known/apply.go`, tagged `// bondstone: REQ-ADO-008` (research R3, data-model.md `known.Apply`, `diag.Diagnostic.Known`): for each kept diagnostic, an entry with its key, whose rule `NeverKnown` accepts, makes it `info`, `Suppressed` `"known"` and `Known` the line of the entry; every other diagnostic keeps its severity; `Matched` and `Unmatched` hold the entries, `Unmatched` without a diagnostic until US3 (depends on T005, T009, T018)
- [X] T020 [US1] In `internal/cli/check.go`, let `checkRepo` call `known.Apply(m, kept, dropped)` after `gate.Judge` and before the trailers, and keep its result in `checkResult.matched` (research R3). Wiring, no tag. Edit nothing in the region tagged `REQ-DOC-001` (depends on T007, T019)
- [X] T021 [P] [US1] In `internal/diag/report.go`, write ` Known: .bondstone/known.yaml:<line>` between the message and ` Hint: ` of a known violation, in a function of its own tagged `// bondstone: REQ-OUT-001` that the writer of a text line calls (contracts/check.md *A known violation*); in `internal/diag/json.go`, write the key `known`, the line or `null`, between `suppressed` and `exemptions` in every diagnostic, and `"suppressed": "known"`, in a function of its own tagged `// bondstone: REQ-OUT-002`. Edit no region named under *This repository's own change*. Then add `"known": null` after `"suppressed"` to every expected output of the scripts of earlier builds that holds a diagnostic as JSON (`grep -l '"suppressed"' testdata/scripts/*.txtar`), changing nothing else of them, and to the tests of `internal/diag` that compare JSON (depends on T002)
- [X] T022 [US1] Write `known.Record` in `internal/known/write.go`, tagged `// bondstone: REQ-ADO-005` (research R5, contracts/baseline.md *The file*, data-model.md `known.Record`): sorted, de-duplicated, each value through `yamlx.Write`, the line endings and byte-order mark of the old bytes, nil without an entry (depends on T010, T018)
- [X] T023 [US1] Write the recording of `bondstone baseline` in `internal/cli/baseline.go`, in a function of its own tagged `// bondstone: REQ-ADO-005` (research R5, contracts/baseline.md *Text output*, data-model.md `diag.Report.Baseline`): `checkRepo` without a base; while the configuration has an error, its diagnostics and exit status 2, nothing written; of `violations`, each error and warning whose rule `NeverKnown` accepts becomes an entry, the others are listed as `check` lists them and counted as not recorded; `known.Record` over the old bytes; the file created, edited, deleted or left as it is; `New` counted against `Model.Known` by key; exit status 1 when an error could not be recorded. Write the line `Recorded …` of contracts/baseline.md in `internal/diag/report.go` and the part `baseline` in JSON as CMD-baseline *Machine output* gives it, in functions of their own tagged `// bondstone: REQ-ADO-005`, beside the writers of the editing commands and editing none of their regions (depends on T007, T019, T022)
- [X] T024 [P] [US1] In `internal/diag/checks.go`, in the region tagged `REQ-OUT-005`, add `history.adoption-commit` (error), `known.added` (error) and `known.unmatched` (warn) with their explanations (contracts/check.md *The new checks*): of `known.added` and `history.adoption-commit`, that they run only in a check against a base; of `known.added`, that a trailer `Known-Violations-Reset` that the user agreed to exempts it; of `known.unmatched`, that `bondstone baseline --prune` resolves it. Update `TestEveryCheckIsExplained` in `internal/diag/checks_test.go` to the list and the sentences of *Every built-in check is explained* of REQ-OUT-005
- [X] T025 [US1] Hold *Every diagnostic has a hint* of REQ-OUT-005 for CAP-adoption and CAP-report: in `cmd/bondstone/script_test.go`, add `req-ado-` and `req-rep-` to `hintedScripts`, and update its comment; `baseline` edits, so the check after it holds its hints (research R14). Test code, no tag
- [X] T026 [US1] Run `go test ./internal/known/... ./internal/config/... ./internal/diag/... ./internal/gate/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-ado-00[5-8]|req-out-00[12])-'`: all pass but *A file moves*; then `go test ./...` passes but that script (depends on T012–T025)

**Checkpoint**: A repository records its violations once with `bondstone baseline`, and every check lists them as known and passes.

---

## Phase 4: User Story 2 - Never know what must always be seen (Priority: P2)

**Goal**: Diff rules, the checks on the configuration, history, exemptions, views, waivers and the list, and rules that refuse known violations where declared or locked, are never recorded and never matched; `bondstone rules` and `bondstone explain` say so, in text and JSON.

**Independent Test**: The scripts of REQ-ADO-009 but *Entries that may not be known*, which waits for US3, and the new and changed scripts of REQ-RUL-019, REQ-RUL-020 and REQ-RUL-022, pass.

### Tests for User Story 2

- [X] T027 [P] [US2] Write the three scripts of REQ-ADO-009:
  - `req-ado-009-not-recorded.txtar` for *Not recorded*: a stale decision log, an expired waiver, `ADR-001` without Consequences, and a profile rule `signed` with `known: false` that `ADR-001` breaks; `baseline --date 2027-01-01` writes only `{rule: section.missing, node: ADR-001, detail: Consequences}`, says that 3 errors could not be recorded and lists `view.stale`, `waiver.expired` and `profile/signed`
  - `req-ado-009-entries-that-may-not-be-known.txtar` for *Entries that may not be known*: the same after `baseline`, the list with entries for `view.stale` on the view's file and `profile/signed` on `ADR-001` added; `check --date 2027-01-01` reports `known.unmatched` for both, each with `may never be known`, and `view.stale` and `profile/signed` as errors (passes once US3 is done)
  - `req-ado-009-locks.txtar` for *Locks*: a preset `team` of the script's own with `locks: {adr/alternatives: {known: false}, section.missing: {}}` that the profile extends, accepted decisions without Alternatives and Consequences, no list; `baseline` writes the entries of `section.missing` and none of `adr/alternatives`, which it lists as not recorded
- [X] T028 [P] [US2] Write `testdata/scripts/req-rul-019-rules-that-are-never-known.txtar` for *Rules that are never known* of REQ-RUL-019: the pack `adr`, the preset `team` with `locks: {adr/alternatives: {known: false}}`, a profile rule `signed` with `known: false`; `rules` marks `adr/alternatives`, `profile/signed`, every diff rule and the built-in checks of the areas `config`, `history`, `exemption`, `view`, `waiver` and `known` with `never known`, and no other line (asserted by the count of lines with `never known` and by a line without it for `section.missing`); and rewrite `testdata/scripts/req-rul-019-as-data.txtar` for the changed *As data*: each entry of `rules` has `known` after `locked`, `true` for `section.missing` and `false` for a check of `config`
- [X] T029 [P] [US2] Write `testdata/scripts/req-rul-020-never-known.txtar` for *Never known* of REQ-RUL-020: the repository of T028; `explain adr/alternatives` writes `Known violations: never, since the preset team locks it so`; `explain profile/signed --format json` has `"known": false`, and `explain section.missing --format json` `"known": true`
- [X] T030 [P] [US2] Extend the two scripts of REQ-RUL-022, whose scenarios are unchanged, with what the requirement now says: `testdata/scripts/req-rul-022-a-check.txtar` also asserts `Known violations: may be recorded by bondstone baseline` for `link.broken`, and `req-rul-022-the-check-that-cannot-change.txtar` `Known violations: never, since a check on the configuration must always be seen` for `config.invalid` (contracts/check.md *rules and explain*)

### Implementation for User Story 2

- [X] T031 [US2] In `internal/cli/rules.go` and `internal/diag/parts.go`, write the column `never known`, after the lock and padded as the others, and `"known"` after `"locked"` in JSON, from `NeverKnown`, in functions of their own tagged `// bondstone: REQ-RUL-019`; the existing tags stay (contracts/check.md *rules and explain*, data-model.md `diag.RuleLine.Known`) (depends on T005, T028)
- [X] T032 [US2] In `internal/cli/explain.go`, write the line `Known violations: …` after the severity line, for a rule and for a built-in check, with each sentence of contracts/check.md *rules and explain* and the area of a check named as there, in a function of its own tagged `// bondstone: REQ-RUL-020, REQ-RUL-022` that the explanations of a rule and of a check call; write `"known"` after `"locked"` in the JSON of `explain` in a function of its own with the same tag (depends on T005, T029, T030)
- [X] T033 [US2] Find the scripts of earlier builds whose expected output of `rules` or `explain` changes only by the column `never known`, the JSON key `known` or the line `Known violations:` (`grep -l 'exec bondstone \(rules\|explain\)' testdata/scripts/*.txtar`), and add those to their expected output, never changing a scenario; run `go test ./cmd/bondstone -run 'TestScripts/(req-ado-009|req-rul-0(19|20|21|22|35))-'`: all pass but *Entries that may not be known* (depends on T031, T032)

**Checkpoint**: Nothing that must always be seen can be recorded, and `rules` and `explain` say which rules and checks are never known, and why.

---

## Phase 5: User Story 3 - Report and prune the entries that match nothing (Priority: P3)

**Goal**: An entry that matches nothing is a warning that says why, with the fix `bondstone baseline --prune`, which removes only those entries and keeps every other byte; the skill tells an agent that pruning is the one change of the list it may make.

**Independent Test**: The scripts of REQ-ADO-010 and REQ-ADO-011, *A file moves* of REQ-ADO-006 and *Entries that may not be known* of REQ-ADO-009, and `TestSkill`, pass.

### Tests for User Story 3

- [X] T034 [P] [US3] Add to `internal/known/apply_test.go` the reasons of the entries that match nothing, in the order of research R3 and contracts/check.md: a rule that is no rule in use and no built-in check; a rule that may never be known; an entry that repeats one on an earlier line; a violation that a waiver dropped; no such violation any more; each `known.unmatched` at the start of its entry, on no node, with the entry as detail, written `<rule> on <node>` or `<rule> in <file>` and `: <detail>`, and the fix `bondstone baseline --prune`; and to `internal/known/write_test.go` the tests of `Prune` (research R5, data-model.md `known.Prune`): a block entry removed from the start of its line to the start of the next entry or the end of the list; an entry of a flow list with the comma that separates it, first, middle and last; comments and every other byte kept; CRLF and a byte-order mark kept; nil when no entry is left
- [X] T035 [P] [US3] Write the two scripts of REQ-ADO-010:
  - `req-ado-010-fixed.txtar` for *Fixed*: the repository of *Then the check passes*, `ADR-001` with Consequences; `check` writes the line `.bondstone/known.yaml:<line>:3: warn known.unmatched: the known violation section.missing on ADR-001: Consequences matches nothing, since no such violation is reported any more Hint: … Fix: bondstone baseline --prune`, exit status 0; with `--strict` 1
  - `req-ado-010-why-each-matches-nothing.txtar` for *Why each matches nothing*: the four entries of the scenario and a waiver of `section.missing` on `ADR-001` until 2027-06-30; `check --date 2027-01-01 --format json` gives three `known.unmatched` warnings with the reasons of the scenario in turn, each `"node": null`, the entry as `detail` and `"fix": ["bondstone", "baseline", "--prune"]`
- [X] T036 [P] [US3] Write the four scripts of REQ-ADO-011 (contracts/baseline.md *Text output*):
  - `req-ado-011-one-fixed.txtar` for *One fixed*: the repository of *Fixed*, `ADR-003` also without Consequences; `baseline --prune` removes the entry of `ADR-001`, the rest of the file equals a file of the archive with `cmp`, no entry for `ADR-003`, `edited .bondstone/known.yaml` and `Removed 1 known violation that matches nothing; 2 are left.`, exit status 0
  - `req-ado-011-nothing-left.txtar` for *Nothing left*: a list whose only entry matches nothing; `baseline --prune` deletes it (`! exists`)
  - `req-ado-011-nothing-to-prune.txtar` for *Nothing to prune*: the repository of *Then the check passes*; after `settime`, `baseline --prune` writes `Removed no known violation; 3 are left.` and `sametime` holds for the list
  - `req-ado-011-crlf-and-a-byte-order-mark-stay.txtar` for *CRLF and a byte-order mark stay*: the repository of *One fixed* with the list converted by `crlf` and `bom`; after `baseline --prune` the file equals with `cmp` a file of the archive holding the mark and the remaining entries with CRLF
- [X] T037 [P] [US3] Update `TestSkill` in `cmd/bondstone/skill_test.go` for the changed *Only commands that exist* of REQ-AGT-011: every `bondstone <command>` of the skill is in `cli.Commands`, `baseline` and `report` among them now, and none is `init` or `graph`; and, for what the requirement now says, the skill names `bondstone baseline --prune` as the removal of fixed known violations. Its tag `REQ-AGT-011` stays

### Implementation for User Story 3

- [X] T038 [US3] In `internal/known/apply.go`, report the entries that match nothing in a function of its own tagged `// bondstone: REQ-ADO-010` (research R3, contracts/check.md *The new checks*): `known.unmatched` at the start of each, on no node, the entry as detail, the first reason that holds, the hint and the fix `bondstone baseline --prune`; a violation that a waiver dropped is found in the `dropped` that `gate.Judge` gives; the warning goes through the effective severity of `known.unmatched` (depends on T019, T034)
- [X] T039 [US3] Write `known.Prune` in `internal/known/write.go`, tagged `// bondstone: REQ-ADO-011`, with `text.Editor` (research R5, data-model.md `known.Prune`); and the pruning of `bondstone baseline --prune` in `internal/cli/baseline.go`, in a function of its own tagged `// bondstone: REQ-ADO-011`: `checkRepo` without a base, exit status 2 and nothing written while the configuration has an error, the unmatched entries of `checkResult.matched` removed, the file edited, deleted or left as it is; and the line `Removed …` of contracts/baseline.md in text and `removed` in JSON, in functions of their own with the same tag (depends on T023, T034, T038)
- [X] T040 [US3] Update `skill/bondstone/SKILL.md` for REQ-AGT-011: among what never to do without the user, never create or extend the list of known violations, and say that removing fixed ones with `bondstone baseline --prune`, the fix that `known.unmatched` offers, is allowed; name no command that comes later. Copy it byte for byte to `.claude/skills/bondstone/SKILL.md`, and run `go test ./cmd/bondstone -run TestSkill`: all three pass (depends on T037)
- [X] T041 [US3] Run `go test ./internal/known/...` and `go test ./cmd/bondstone -run 'TestScripts/req-ado-0(0[5-9]|1[01])-'`: all pass, *A file moves* and *Entries that may not be known* included; then `go test ./...` passes; where a script of an earlier build fails only because the hint that lists the commands now names `baseline` and `report` (T006), change its expected output, never its scenario (depends on T038–T040)

**Checkpoint**: The list shrinks as problems are fixed, and an agent may prune it and nothing else.

---

## Phase 6: User Story 4 - Let the list not grow since the base (Priority: P4)

**Goal**: Against a base, an entry that the list at the base does not hold is `known.added`, an error, unless the change newly adopts its rule on a node or file that the base has, judged by the base's own configuration, or a commit resets the list with `Known-Violations-Reset`; no waiver covers the checks on known violations.

**Independent Test**: The scripts of REQ-ADO-012, REQ-ADO-013 and REQ-ADO-014, the new scripts of REQ-CFG-035 and REQ-EDT-017, every script of REQ-EXM-001, and the unit tests of `known.Added` and of the exemptions of `known.added`, pass.

### Tests for User Story 4

- [X] T042 [P] [US4] Write unit tests in `internal/known/added_test.go` for `Added` (research R6, R9, data-model.md `known.Added`, `known.Version`): an entry the base list holds, in another order, with CRLF and a mark, is no addition; an entry only the working tree holds is `known.added` at its start, on its node or on no node for a file, with the detail of `known.unmatched`; a list at the base that cannot be read holds nothing; without an added entry, the base's configuration is not loaded (a loader that fails the test when called); a rule newly adopted at the base by each of the three conditions of REQ-ADO-013, on a node of the base, gives nothing, and on a node the base lacks gives `known.added`; a built-in check is never newly adopted but by its severity
- [X] T043 [P] [US4] Add to the tests of `internal/rules/` (`exempt_test.go`, new if missing) the exemption of `known.added` (research R8, data-model.md `rules.Exemptions.Apply`): its key is `Known-Violations-Reset` and no other; a trailer with nodes exempts the entries on those nodes for the whole change; one without nodes exempts only when every step that changed `.bondstone/known.yaml` carries one, work not committed counting as the next commit; a `Spec-Impact` trailer exempts nothing of it; the key of a diff rule is still its `exempt`
- [X] T044 [P] [US4] Write the three scripts of REQ-ADO-012:
  - `req-ado-012-an-entry-added.txtar` for *An entry added*: the repository of *Then the check passes* committed on `main`; on `work`, `ADR-005` without Consequences, `gen`, `baseline`; `check --base=main` reports `known.added` on `ADR-005` with the detail `section.missing on ADR-005: Consequences`, lists `section.missing` on `ADR-005` as known, exit status 1
  - `req-ado-012-entries-removed-and-reordered.txtar` for *Entries removed and reordered*: on `work`, `ADR-001` fixed, `baseline --prune`, the list written again from a file of the archive with its entries in another order, then `crlf` and `bom`; `check --base=main` reports nothing, exit status 0
  - `req-ado-012-without-a-base.txtar` for *Without a base*: the branch of *An entry added*; `check` reports no `known.added`, exit status 0
- [X] T045 [P] [US4] Write the seven scripts of REQ-ADO-013:
  - `req-ado-013-a-rule-raised.txtar` for *A rule raised*: on `main`, the pack `adr`, `severities: {adr/alternatives: info}` and accepted decisions without Alternatives; on `work`, the severity removed, `baseline`; `check --base=main` reports no `known.added`, exit status 0
  - `req-ado-013-a-pack-adopted.txtar` for *A pack adopted*: on `main`, a profile with no pack and `docs/adr/ADR-001-x.md` without Consequences; on `work`, `source library/packs/adr .bondstone/packs/adr`, the pack named in the profile, `gen`, `baseline`; no `known.added` for `section.missing` on `ADR-001`, exit status 0
  - `req-ado-013-a-newer-version.txtar` for *A newer version*: `extends: [starter@^1.0]`, the library installed and pinned, committed on `main`; on `work`, the installed copy of `packs/capability/pack.yaml` in `$WORK/.home/p/share/bondstone/library/` given a rule that capabilities of the base break and a higher `version`, then `update`, `gen` and `baseline`; `check --base=main` reports no `known.added`
  - `req-ado-013-nothing-newly-adopted.txtar` for *Nothing newly adopted*: on `main`, the pack `adr` of the repository at version 1.0.0 with `alternatives` at `warn`; on `work`, the section Alternatives removed from an accepted decision of the base, `baseline`; `check --base=main` reports `known.added` for `adr/alternatives` on it and `history.immutable`
  - `req-ado-013-a-node-that-the-base-does-not-have.txtar` for *A node that the base does not have*: the repository of *A pack adopted* where `work` also adds `ADR-002` without Consequences before `baseline`; `known.added` on `ADR-002` and none on `ADR-001`
  - `req-ado-013-a-configuration-at-the-base-that-cannot-be-read.txtar` for *A configuration at the base that cannot be read*: the repository of *Nothing newly adopted* whose profile on `main` is not valid YAML; `check --base=main` reports no `known.added`
  - `req-ado-013-crlf-and-a-byte-order-mark-at-the-base.txtar` for *CRLF and a byte-order mark at the base*: the repository of *A rule raised* whose profile and pack manifest have `crlf` and `bom` before the commit on `main`; no `known.added`
- [X] T046 [P] [US4] Write the five scripts of REQ-ADO-014:
  - `req-ado-014-a-reset.txtar` for *A reset*: the branch of *An entry added* committed with `git commit -m <subject> -m 'Known-Violations-Reset: ADR-005 is rewritten next quarter'`; `check --base=main` lists `known.added` on `ADR-005` as info with ` Exempted: Known-Violations-Reset: ADR-005 is rewritten next quarter (commit <first 12 digits>)`, exit status 0
  - `req-ado-014-a-trailer-for-a-refactoring-resets-nothing.txtar` for *A trailer for a refactoring resets nothing*: `extends: [starter@^1.0]` installed and pinned, whose diff rules name `Spec-Impact`, the commit with `Spec-Impact: none (rename)`; `known.added` on `ADR-005` as an error
  - `req-ado-014-another-commit-changed-the-list.txtar` for *Another commit changed the list*: after *A reset*, one more commit without a trailer adding `{rule: section.missing, node: ADR-001, detail: Context}` from a file of the archive; both `known.added` as errors
  - `req-ado-014-named-nodes-and-the-next-commit.txtar` for *Named nodes, and the next commit*: the list not committed; `check --base=main --trailer "Known-Violations-Reset: [ADR-005] rewritten next quarter"` lists `known.added` as info, ` (next commit)`; with `--trailer "Known-Violations-Reset: []"` `exemption.malformed` and `known.added` as errors
  - `req-ado-014-crlf-and-a-byte-order-mark-in-the-message.txtar` for *CRLF and a byte-order mark in the message*: two repositories, one committed as *A reset*, the other with `git commit --cleanup=verbatim -F msg.txt` whose file has `crlf` and `bom`; `check --base=main --format json` in each, with the id of each commit replaced through `rev` and `expand` of a `want.json`, both equal to it
- [X] T047 [P] [US4] Write `testdata/scripts/req-cfg-035-the-checks-on-known-violations.txtar` for *The checks on known violations* of REQ-CFG-035: waivers of `known.unmatched` and `known.added`, each with `all: true`, an `until` and a `reason`; `check --date 2027-01-01` reports two `waiver.invalid` errors, each with the reason of contracts/check.md *A waiver of a check on known violations*; and `testdata/scripts/req-edt-017-the-checks-on-known-violations-are-refused.txtar` for *The checks on known violations are refused* of REQ-EDT-017: a valid repository; `waive known.unmatched --all --until 2027-06-30 --reason Later --date 2027-01-01`, then with `known.added`, each exit status 1 with that reason on standard error, the profile keeping its bytes (`cmp`)

### Implementation for User Story 4

- [X] T048 [US4] Write `known.Added` in `internal/known/added.go`, tagged `// bondstone: REQ-ADO-012` (research R6, data-model.md `known.Added`, `known.Version`): the list at the base commit read with `config.ReadKnown` on the base `repo.Repo`, nothing when it cannot be read; each entry of `Model.Known` whose key the base list does not hold, and which the change does not newly adopt, becomes `known.added` at the entry's start, on its node or on no node, with the entry as detail and the message and hint of contracts/check.md; take the adoption commit's `Version` as an argument, nil until US5 (depends on T018, T042)
- [X] T049 [US4] Write what a change newly adopts in `internal/known/adopts.go`, tagged `// bondstone: REQ-ADO-013` (research R9, ADR-066): only when an added entry is left, `config.Load` on the base `repo.Repo` with the library and no source, called and not edited; an environment error or a profile that is not a map means nothing is in use there; a component from the library is in use at the base in the version now only when its pin there equals its pin now, one of the repository's own only when its manifest's `version` is the same; the three conditions of REQ-ADO-013, a built-in check newly adopted only by its severity, a default that varies counting as neither; the entry's node in the base graph, or else its file in the base commit. `VerifyPins` is not run on the base (depends on T048)
- [X] T050 [P] [US4] In `internal/config/severities.go`, let `ExemptKeys`, which carries `REQ-EXM-001, REQ-FXT-005`, add `Known-Violations-Reset` while the effective severity of `known.added` is not `ignore` (research R8); and in `internal/rules/exempt.go`, take the key of a diagnostic from a function of its own tagged `// bondstone: REQ-ADO-014`, a diff rule's `exempt` or `Known-Violations-Reset` for `known.added` and none for anything else, and give the causes of `known.added`, the steps whose files against their parent include `.bondstone/known.yaml`, work not committed counting as the next commit, in another function with the same tag; `byName` and `byCommits` take that key instead of the rule, their tags staying (depends on T043)
- [X] T051 [P] [US4] Refuse a waiver of `known.unmatched` or `known.added` with the reason of contracts/check.md *A waiver of a check on known violations*: in `internal/gate/gate.go`, as a `waiver.invalid`, in a function of its own tagged `// bondstone: REQ-CFG-035` that the judging of a waiver calls beside its refusal of `exemption.malformed`; in `internal/editing/waive.go`, in a function of its own tagged `// bondstone: REQ-EDT-017` that `waivable` calls (research R12) (depends on T047)
- [X] T052 [US4] In `internal/cli/check.go`, let `checkRepo` with a base call `known.Added` with the base it read, before the gate, so that `known.added` goes through severities and waivers like every diagnostic and then through `Exemptions.Apply` (research R3, R6). Wiring, no tag (depends on T049, T050, T051)
- [X] T053 [US4] Run `go test ./internal/known/... ./internal/rules/... ./internal/gate/... ./internal/editing/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-ado-01[234]|req-cfg-035|req-edt-017|req-exm-001)-'`: all pass, every unchanged script of REQ-EXM-001 included; then `go test ./...` passes (depends on T044–T052)

**Checkpoint**: Against a base, the list may grow only for what the change newly adopts, or with a reset that the user agreed to.

---

## Phase 7: User Story 5 - Adopt bondstone in one change, and compare older branches with the adoption commit (Priority: P5)

**Goal**: The change whose base has no profile is not held to the checks of history or to `known.added`; `bondstone baseline --adopted=<rev>` records the adoption commit in the profile once the change is merged; a branch older than it compares a node its base lacks with its version at adoption; an adoption commit the repository lacks is reported.

**Independent Test**: The scripts of REQ-ADO-001 to REQ-ADO-004 and *The adoption commit* of REQ-CFG-006, every script of REQ-HIS-001, and the unit tests of `editing.Adopt`, `repo.OnTarget` and the pairing in `history`, pass.

### Tests for User Story 5

- [X] T054 [P] [US5] Write unit tests: in `internal/editing/adopted_test.go` for `Adopt` (research R5, data-model.md `editing.Adopt`): the value of `adopted` replaced in place, a comment after it kept; `adopted: <id>` appended when missing, ending as the first line ends, CRLF and a byte-order mark kept, and after a profile without a final LF; in `internal/repo/base_test.go` for `CommitOf`, `IsAncestor` and `OnTarget` on a repository made in a temporary folder: a commit reached by the local branch, by `origin/<target>` only, by neither; in `internal/history/adoption_test.go` for `Adoption` and the pairing (research R7, data-model.md `history.Adoption`, `history.Check`): no `adopted` and no profile at the base gives adopting; `adopted` that names no commit gives `history.adoption-commit` and then adopting; a base that is a proper ancestor of the adoption commit gives that commit to read; a base equal to it, or after it, gives nothing; `Check` with a version at adoption pairs a node that the base lacks and the adoption graph has, the pair carrying the adoption repository, and leaves a node neither has as new
- [X] T055 [P] [US5] Write the four scripts of REQ-ADO-001 (contracts/baseline.md *Text output*, *Refusals of --adopted*):
  - `req-ado-001-recorded-after-the-merge.txtar` for *Recorded after the merge*: on `main`, a commit without a profile, then `A` adding `.bondstone/profile.yaml` with `target: main`; `rev A HEAD`; `baseline --adopted=HEAD` appends `adopted: $A`, the profile otherwise equal to its copy with `cmp` on all but the last line (a `want` file of the archive through `expand`), writes `Recorded the adoption commit $A in .bondstone/profile.yaml.`, exit status 0
  - `req-ado-001-a-value-that-exists.txtar` for *A value that exists*: the profile with `adopted:` naming the first commit on its third line and a comment line after it; after `baseline --adopted=HEAD` only that value changes (`cmp` with an expanded `want` file)
  - `req-ado-001-refused.txtar` for *Refused*: a branch `side` with a commit `B`; `--adopted=nosuch`, `--adopted=side`, `--adopted=HEAD~1` each exit status 1 with the message of contracts/baseline.md on standard error, the profile keeping its bytes
  - `req-ado-001-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark*: the profile with `crlf` and `bom` and no `adopted` before `A` is committed; after `baseline --adopted=HEAD` it keeps its mark and bytes, and its last line is `adopted: $A` ending in CRLF (`cmp` with an expanded `want` file to which `crlf` and `bom` were applied)
- [X] T056 [P] [US5] Write the three scripts of REQ-ADO-002:
  - `req-ado-002-old-documents-adopted.txtar` for *Old documents adopted*: on `main`, no profile and the accepted `ADR-001` and `ADR-002`; on `work`, a profile with the pack `adr`, the section Decision of `ADR-001` edited, `ADR-002` deleted, `ADR-003` added as superseded, `gen`; `check --base=main` reports no `history.*`, exit status 0
  - `req-ado-002-diff-rules-still-run.txtar` for *Diff rules still run*: on `main`, no profile and `src/habits.py` tagged for `REQ-HAB-001` with `docs/capabilities/CAP-habits.md`; on `work`, a profile with `extends: [starter@^1.0]` and `code: {include: ["src/**"]}`, the library installed and pinned, a tagged line edited, `gen`; `check --base=main` reports `starter/living-specs-updated` on `CAP-habits`
  - `req-ado-002-a-profile-at-the-base.txtar` for *A profile at the base*: the repository of *Old documents adopted* whose `main` also holds a profile with `crlf`, `bom` and the unknown key `colour`; `history.immutable` on `ADR-001`, `history.deleted` on `ADR-002`, `history.new-status` on `ADR-003`
- [X] T057 [P] [US5] Write the four scripts of REQ-ADO-003:
  - `req-ado-003-a-branch-older-than-adoption.txtar` for *A branch older than adoption*: `O` on `main` without a profile; `A` on `main` adding the profile with the pack `adr` and the accepted `ADR-001`, then a commit on `main` recording `adopted: $A` (written with `expand`); `work` from `O` merging `main` with `git merge --no-ff`, then the section Decision of `ADR-001` edited; `check --base=$O` reports `history.immutable` on `ADR-001`; with `adopted` removed from the profile, no `history.*`
  - `req-ado-003-new-since-adoption.txtar` for *New since adoption*: the same, `work` also adding `ADR-002` as superseded; `history.new-status` on `ADR-002`
  - `req-ado-003-a-base-that-is-not-older.txtar` for *A base that is not older*: a branch from `A` editing the section Decision of `ADR-001`, `main` at `A`, `adopted` naming `A`; `check --base=main` reports `history.immutable` on `ADR-001`
  - `req-ado-003-crlf-and-a-byte-order-mark-at-adoption.txtar` for *CRLF and a byte-order mark at adoption*: `ADR-001` committed at `A` with `crlf` and `bom`, and `work` writing it with LF and no mark; `check --base=$O` reports nothing about `ADR-001`
- [X] T058 [P] [US5] Write `testdata/scripts/req-ado-004-not-in-the-repository.txtar` for *Not in the repository* of REQ-ADO-004: on `main`, no profile and the accepted `ADR-001`; on `work`, a profile with the pack `adr` and `adopted: 0123456789abcdef0123456789abcdef01234567`, the section Decision of `ADR-001` edited; `check --base=main` reports `history.adoption-commit` at the value of `adopted` with that detail and no `history.immutable`, exit status 1; `check` reports nothing, exit status 0; and `testdata/scripts/req-cfg-006-the-adoption-commit.txtar` for *The adoption commit* of REQ-CFG-006: `profile check` reports nothing with `adopted: 3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d`, and with `adopted: 3f9c2d4` a `config.invalid` at `3f9c2d4` saying that `adopted` takes the full id of a commit, exit status 2

### Implementation for User Story 5

- [X] T059 [P] [US5] In `internal/config/profile.go`, read `adopted` in a function of its own tagged `// bondstone: REQ-CFG-006` (data-model.md `config.Profile.Adopted`): 40 or 64 lowercase hexadecimal digits, else `config.invalid` at its value saying that `adopted` takes the full id of a commit; `adopted` joins the keys of the profile; `Profile.AdoptedPlace` its place (depends on T058)
- [X] T060 [P] [US5] In `internal/repo/base.go`, add `CommitOf` and `IsAncestor`, which call `commitOf` and `isAncestor` and leave them and their callers as they are, and `OnTarget(root, target, commit)`: whether the local copy of the target branch or its remote copy, as REQ-HIS-002 names them, reaches the commit, with `merge-base --is-ancestor` on each copy that exists (data-model.md `repo`). Only git commands that git 2.25 has. Wiring, no tag (depends on T054)
- [X] T061 [US5] Write `editing.Adopt` in `internal/editing/adopted.go`, tagged `// bondstone: REQ-ADO-001` (research R5, ADR-028, data-model.md `editing.Adopt`); and the recording of the adoption commit in `internal/cli/baseline.go`, in a function of its own tagged `// bondstone: REQ-ADO-001`: the configuration loaded and gated, exit status 2 when wrong; `--adopted` resolved with `repo.CommitOf`; refused, with the message and hint of contracts/baseline.md *Refusals of --adopted* and exit status 1, when it names no commit, when `repo.OnTarget` is false, or when the commit holds no `.bondstone/profile.yaml`; else `Adopt` on the profile's bytes, written only when they change; and the line `Recorded the adoption commit …` and `adopted` in JSON, in functions of their own with the same tag (depends on T054, T055, T059, T060)
- [X] T062 [US5] Write `history.Adoption` in `internal/history/adoption.go` (research R7, ADR-067, data-model.md `history.Adoption`): in a function of its own tagged `// bondstone: REQ-ADO-004`, `history.adoption-commit` at `Profile.AdoptedPlace`, on no node, with the id as detail, when `repo.CommitOf` finds no such commit, and then as if none were recorded; in another tagged `// bondstone: REQ-ADO-002`, whether the change adopts bondstone: no profile at the base commit and no adoption commit that the base is older than; and the adoption commit to read when the base is a proper ancestor of it (`repo.IsAncestor`, not equal) (depends on T054, T059, T060)
- [X] T063 [US5] In `internal/history/history.go`, give `Check` the version at adoption as an argument, and after matching the working tree with the base, pair each node left as added whose id the adoption graph has with its version there, in a function of its own tagged `// bondstone: REQ-ADO-003`, each pair carrying the repository its base version comes from, so that every check of history reads that version's files from it; the regions tagged `REQ-HIS-006` and `REQ-HIS-012` keep their tags. In `internal/known/added.go`, take an entry that the list at the adoption commit holds as held at the base, in a function of its own tagged `// bondstone: REQ-ADO-003` (depends on T054, T048)
- [X] T064 [US5] In `internal/cli/check.go`, decide in a function of its own tagged `// bondstone: REQ-ADO-002` what a check against a base runs, from `history.Adoption`: when the change adopts bondstone, neither `history.Check` nor `known.Added`, and everything else, the diff rules and exemptions included; when there is an adoption commit to read, read it as `readBase` reads the base and pass its `known.Version` to `history.Check` and `known.Added`; `history.adoption-commit` among the diagnostics; a check without a base never asks. Edit nothing in the region tagged `REQ-DOC-001` (depends on T052, T062, T063)
- [X] T065 [US5] Run `go test ./internal/history/... ./internal/repo/... ./internal/editing/... ./internal/config/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-ado-00[1-4]|req-cfg-006|req-his-)'`: all pass, every unchanged script of REQ-HIS-001 included; then `go test ./...` passes (depends on T055–T064)

**Checkpoint**: A repository adopts bondstone in one change, records the adoption commit once it is merged, and older branches are compared fairly.

---

## Phase 8: User Story 6 - Adopt a rule with known violations, without editing a document (Priority: P6)

**Goal**: Scenario 8 of section 17 and REQ-ADO-015: a repository that raises a rule its documents break passes, with and without a base, after one run of `bondstone baseline` and no edit of a document; a new violation fails, and so does adding it to the list.

**Independent Test**: The scripts of REQ-ADO-015 and `acceptance-8-adoption.txtar` pass.

### Tests for User Story 6

- [X] T066 [P] [US6] Write the four scripts of REQ-ADO-015:
  - `req-ado-015-recorded-once.txtar` for *Recorded once*: on `main`, the pack `adr`, `severities: {adr/alternatives: ignore}`, the accepted `ADR-001` to `ADR-003` without Alternatives; on `work`, the severity set to `error`, `baseline`; `check`, then `check --base=main`, each listing the three as known, no error, exit status 0; `git diff --quiet main -- docs` succeeds
  - `req-ado-015-a-new-violation-fails.txtar` for *A new violation fails*: the change merged into `main`; on a new branch, the accepted `ADR-004` without Alternatives, `gen`; `check --base=main` reports `adr/alternatives` on `ADR-004` as an error, exit status 1
  - `req-ado-015-adding-it-to-the-list-fails.txtar` for *Adding it to the list fails*: then `baseline`; `check --base=main` reports `known.added` on `ADR-004`, exit status 1
  - `req-ado-015-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark*: two copies of *Recorded once*, the decisions of one with `crlf` and `bom` before the commit on `main`; `check --base=main --format json` in each, the outputs equal with `cmp`
- [X] T067 [US6] Write `testdata/scripts/acceptance-8-adoption.txtar` for scenario 8 of section 17, `# Acceptance: 8. Adoption` and `# A newly adopted rule recorded once, then a new violation and its entry: adoption`, on a small repository of its own, as section 17 gives it: on `main`, the pack `adr` with its decision log, `severities: {adr/alternatives: ignore}` and the accepted `ADR-001` to `ADR-003` without Alternatives, views generated, committed; on `work`, the severity raised to `error`, then only `baseline`; `check` exit status 0, and `check --base=main --format json` compared with a `want.json` of its archive, after `rev BASE main` and `expand`, holding the three violations as known and no error; `git diff --quiet main -- docs` succeeds, so that no document was edited; the change merged into `main` with `git merge --no-ff`; on a new branch, `ADR-004` accepted without Alternatives and `gen`: `check --base=main` exits with 1 on `adr/alternatives`; then `baseline`: `check --base=main` exits with 1 on `known.added` on `ADR-004`. Where a check reports more than the scenario allows, find whether the engine misreads a requirement and fix the engine; where only a component of `library/` would make it pass, stop and bring it to the user (depends on T065)

### Implementation for User Story 6

- [X] T068 [US6] Tag `known.Added` with REQ-ADO-015 beside REQ-ADO-012, `// bondstone: REQ-ADO-012, REQ-ADO-015`, as the plan says; it has no code of its own. Run `go test ./cmd/bondstone -run 'TestScripts/(req-ado-015|acceptance-8)-'`: all pass (depends on T066, T067)

**Checkpoint**: Scenario 8 holds: a rule is adopted with known violations in one change, and the list then gates new work.

---

## Phase 9: User Story 7 - Test known violations in a fixture (Priority: P7)

**Goal**: A fixture may hold a list at its head and at its base, and expects a known violation as an info suppressed as known, so that a component shows that its rule accepts known violations, or refuses them.

**Independent Test**: The scripts of REQ-FXT-009 and the unit tests of `internal/fixtures` pass.

### Tests for User Story 7

- [X] T069 [P] [US7] Write the three scripts of REQ-FXT-009, each with a pack and its fixtures in the archive (research R13):
  - `req-fxt-009-a-known-violation.txtar` for *A known violation*: `source library/packs/adr` with a fixture whose `head/` holds `ADR-001` without Consequences and `.bondstone/known.yaml` with its entry, expecting `{rule: section.missing, node: ADR-001, severity: info, suppressed: known, detail: Consequences}`; `pack test` passes; with `severity: error` and no `suppressed` in that entry it fails, listing the entry and the diagnostic
  - `req-fxt-009-an-entry-added-since-the-base.txtar` for *An entry added since the base*: a fixture with `base/` and `head/`, `head/` adding `ADR-002` without Consequences and its entry, expecting `known.added` on `ADR-002` as an error and `section.missing` on `ADR-002` as a known info; `pack test` passes
  - `req-fxt-009-a-rule-that-refuses-known-violations.txtar` for *A rule that refuses known violations*: a pack `notes` of the script's own whose rule `signed` has `known: false`, a fixture whose `head/` breaks it on `NOTE-1` and lists `{rule: notes/signed, node: NOTE-1}`, expecting `notes/signed` on `NOTE-1` as an error and `known.unmatched` at `.bondstone/known.yaml` as a warning; `pack test` passes
- [X] T070 [P] [US7] Update `internal/fixtures/compare_test.go`: an entry with `suppressed: known` pairs with a known violation and with nothing else, a known violation with no other entry; `exempted` as before

### Implementation for User Story 7

- [X] T071 [US7] In `internal/fixtures/compare.go`, drop the special case of `suppressedAlike`, which carries `REQ-FXT-005`: let it call a function of its own tagged `// bondstone: REQ-FXT-009` under which `suppressed: known` pairs only with a known violation, as `exempted` with an exempted one, and update its comment (research R13). Run `go test ./internal/fixtures/...` and `go test ./cmd/bondstone -run 'TestScripts/req-fxt-'`: all pass, the fixtures of earlier builds included (depends on T069, T070)

**Checkpoint**: A component's fixtures can show how its rules treat known violations.

---

## Phase 10: User Story 8 - Write the result of a check in SARIF for code hosts (Priority: P8)

**Goal**: `check --format sarif` writes a SARIF 2.1.0 log whose results a code host follows by a fingerprint of rule, node or file and detail, showing known and exempted violations as suppressed with their reason, with the check's exit status and the same bytes whatever the line endings; no other command writes SARIF.

**Independent Test**: The scripts of REQ-OUT-007 and the unit tests of `internal/diag/sarif.go` pass.

### Tests for User Story 8

- [X] T072 [P] [US8] Write unit tests in `internal/diag/sarif_test.go` (research R10, contracts/check.md *SARIF*, data-model.md `diag.Fingerprint`): `Fingerprint` of a diagnostic on a node, in a file only, on the change as a whole, with and without detail, each against a literal SHA-256; the URI of `src/my café.go` is `src/my%20caf%C3%A9.go`, of a path with `:`, `@`, `!` and `%` as RFC 3986 `pchar` allows, uppercase hexadecimal; a diagnostic in no file placed at the first of its `files`, or else at `.bondstone/profile.yaml`, without a region; `message.text` equal to the text line after `<rule>: `; levels `error`, `warning`, `note`; a check whose default varies and that no layer sets at `"warning"`; `suppressions` of a known violation and of an exempted one, in the order of the exemptions; keys in the order REQ-OUT-007 gives them, indented by two spaces, ending in LF
- [X] T073 [P] [US8] Write the eight scripts of REQ-OUT-007, each asserting the JSON as `WriteSARIF` indents it:
  - `req-out-007-a-log-for-code-hosts.txtar` for *A log for code hosts*: `ADR-001` without Consequences and `CAP-habits` naming `ADR-009` on line 9 at column 27; `check --format sarif` holds `"version": "2.1.0"`, the `$schema`, `"name": "bondstone"`, the rules `link.broken` and `section.missing` sorted, the two results in the order of the text output with the `uri`, `uriBaseId`, `region` and literal `bondstone/v1` of the scenario, no `suppressions`, `"executionSuccessful": true`, `"exitCode": 1`; exit status 1
  - `req-out-007-the-fingerprint-stays-when-lines-move.txtar` for *The fingerprint stays when lines move*: a copy with ten lines added above line 9 and `ADR-001-x.md` renamed to `ADR-001-y.md`; the same two fingerprints, and `"startLine": 19` in the copy
  - `req-out-007-known-and-exempted-violations-are-suppressed.txtar` for *Known and exempted violations are suppressed*: the repositories of *A known violation* of REQ-OUT-001 and of *An exempted violation* of REQ-OUT-001; `"level": "note"` and the suppressions with the justifications of the scenario, the commit ids through `rev`; exit status 0 each
  - `req-out-007-no-file.txtar` for *No file*: the repository of *A violation on the change as a whole* of REQ-OUT-001 with a commit holding `Spec-Impact: [] rename`; the result of `starter-cli/change-recorded` at `src/a.py`, that of `exemption.malformed` at `.bondstone/profile.yaml`, neither with `region`, the first's fingerprint of `starter-cli/change-recorded`, NUL, `change`, NUL
  - `req-out-007-paths-as-uris.txtar` for *Paths as URIs*: `src/my café.go` tagged for `REQ-X-9` on line 3, written by `cp` from a file of the archive if the archive cannot name it; `"uri": "src/my%20caf%C3%A9.go"`
  - `req-out-007-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark*: two copies of *A log for code hosts*, the documents, configuration and code of one with `crlf` and `bom`; the two logs equal with `cmp`
  - `req-out-007-a-check-that-cannot-run.txtar` for *A check that cannot run*: a folder without a profile, `check --format sarif` with no result, `"executionSuccessful": false`, `"exitCode": 3` and a notification that the profile is missing, exit status 3; a repository whose pack `adr` has an unknown key, the `config.invalid` result, `"executionSuccessful": false`, exit status 2
  - `req-out-007-only-check-writes-sarif.txtar` for *Only check writes SARIF*: `profile check --format sarif` writes `bondstone profile check: unknown format "sarif" for --format` and the hint that names `--format text|json` on standard error, nothing on standard output, exit status 3

### Implementation for User Story 8

- [X] T074 [US8] Write `diag.Fingerprint` and the encoding of a path as a URI in the new file `internal/diag/sarif.go`, each tagged `// bondstone: REQ-OUT-007` (research R10, ADR-065, data-model.md `diag.Fingerprint`), the fingerprint from the same text as `known.Key` without its mark for none (depends on T072)
- [X] T075 [US8] Write `diag.WriteSARIF` in `internal/diag/sarif.go`, tagged `// bondstone: REQ-OUT-007` (research R10, contracts/check.md *SARIF*, data-model.md `diag.WriteSARIF`): the log of REQ-OUT-007 with `encoding/json` on ordered objects, `message.text` from the function that writes the text line after `<rule>: `, the version `version.Engine`, an environment error as a log with no rule and no result and one notification, a wrong configuration as its results, `executionSuccessful` false for both (depends on T074)
- [X] T076 [US8] In `internal/cli/command.go`, accept `--format sarif` for `check` only, in a function of its own tagged `// bondstone: REQ-OUT-007`: any other command gives the command-line error of contracts/check.md *SARIF* with its own hint, nothing on standard output, exit status 3; in `runCheck`, fill `Report.SARIF` with the description and effective severity of each rule or check that has a result, and write with `WriteSARIF` when the format is SARIF (wiring). Edit no line of the regions tagged `REQ-HIS-001`, `REQ-EXM-006` or `REQ-DOC-001` (depends on T075)
- [X] T077 [US8] Run `go test ./internal/diag/... ./internal/cli/...` and `go test ./cmd/bondstone -run 'TestScripts/req-out-007-'`: all pass; then `go test ./...` passes (depends on T073, T076)

**Checkpoint**: A code host shows every result of a check, known and exempted ones as suppressed with their reason, and follows each when lines move.

---

## Phase 11: User Story 9 - Report how a repository stands (Priority: P9)

**Goal**: `bondstone report` counts nodes by type and status, code coverage, waivers by state with those that expire soon, known violations left, and, against a base, the exemptions a change uses, failing nothing; a rule may offer `report` as a fix.

**Independent Test**: The scripts of REQ-REP-001 to REQ-REP-005, the rewritten script of REQ-CFG-022, and the unit tests of `internal/tally`, pass, with *Every diagnostic has a hint* held for them.

### Tests for User Story 9

- [X] T078 [P] [US9] Write unit tests in `internal/tally/tally_test.go` (research R11, data-model.md `tally.Count`, `config.(*CodeTraceable).Needs`): types in use with nodes by full name, statuses in the order of the lifecycle with zeros, a type without a lifecycle without statuses; coverage with the percent rounded down and none when nothing needs code; `Needs` gives for every status of the library's code-traceable types the answer that `code.uncovered` gives, checked by running `code.Check` on a graph with one untagged node per status; waivers by state, expiring within the days with `until` equal to the date plus the days included, listed by `until`, then place; known entries matched, unmatched and matched by rule in name order; exemptions by key with their commits in the order of the change, the next commit last
- [X] T079 [P] [US9] Write the scripts of REQ-REP-001 and REQ-REP-002 (contracts/report.md *Text output*):
  - `req-rep-001-types-and-statuses.txtar` for *Types and statuses*: the packs `adr` and `capability` with the nodes of the scenario; `report` writes `Nodes:` with `  adr/adr: 4 (proposed 1, accepted 2, rejected 0, deprecated 0, superseded 1)` and the lines of `capability/capability` and `capability/requirement` as the scenario counts; exit status 0
  - `req-rep-001-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark*: two copies, the documents of one with `crlf` and `bom`; `report --format json` in each, equal with `cmp`
  - `req-rep-001-a-wrong-configuration.txtar` for *A wrong configuration*: the pack `adr` with an unknown key; `report` writes the `config.invalid` error, no `Nodes:` line, exit status 2
  - `req-rep-002-coverage.txtar` for *Coverage*: the repository of *Types and statuses* with code tagged for one of the two active requirements; `  capability/requirement: 1 of 2 that need code tagged, 50%`
  - `req-rep-002-nothing-needs-code.txtar` for *Nothing needs code*: every requirement planned; `report --format json` gives `capability/requirement` with `"needs-code": 0`, `"tagged": 0`, `"percent": null`
- [X] T080 [P] [US9] Write the scripts of REQ-REP-003, REQ-REP-004 and REQ-REP-005:
  - `req-rep-003-waivers.txtar` for *Waivers*: the four waivers of the scenario; `report --date 2027-01-01` writes `Waivers: 2 holding, 1 of them dropping nothing, 1 expiring within 30 days; 1 expired; 1 invalid` and the line of the waiver until 2027-01-10; with `--days 90`, the waivers until 2027-01-10 and 2027-03-01 listed in that order
  - `req-rep-003-days-that-are-no-number.txtar` for *Days that are no number*: `report --days soon` writes `--days takes a number of days, and was given "soon"` on standard error, exit status 3
  - `req-rep-004-known-violations.txtar` for *Known violations*: the repository of *Fixed* of REQ-ADO-010; `Known violations: 3 entries, 2 matched, 1 matching nothing`, then `  adr/alternatives: 1` and `  link.broken: 1`
  - `req-rep-004-exemptions-of-a-change.txtar` for *Exemptions of a change*: the repository of *Every commit with a trailer* of REQ-EXM-004, its two commits through `rev`; `report --base=main` writes `Exemptions: 1 violation exempted` and `  Spec-Impact: 1, by commits <first 12 digits of each>`; `report` writes `Exemptions: none counted without --base`
  - `req-rep-005-violations-do-not-fail-it.txtar` for *Violations do not fail it*: one `section.missing` error, an expired waiver and an entry that matches nothing; `report --date 2027-01-01` counts them, lists no diagnostic, exit status 0
  - `req-rep-005-as-data.txtar` for *As data*: the repository of *Coverage*; `report --format json` with `"command": "report"`, `"outcome": "ok"`, `"diagnostics": []`, `report` with `nodes`, `coverage`, `waivers`, `known` and `"exemptions": null`, compared with a `want.json` of the archive; the counts those of the text output
- [X] T081 [P] [US9] Rewrite `testdata/scripts/req-cfg-022-fixes-for-commands-that-come-later.txtar` after the changed *Fixes for commands that come later* of REQ-CFG-022: rules with `fix: bondstone graph` and `fix: bondstone init` only; `profile check` reports nothing about them, exit status 0

### Implementation for User Story 9

- [X] T082 [P] [US9] Write `(*CodeTraceable).Needs(status)` in `internal/config/traits.go`, tagged `// bondstone: REQ-REP-002` (research R11, data-model.md `config.(*CodeTraceable).Needs`): whether a status needs code as `code.uncovered` judges it; the regions tagged `REQ-CFG-018` stay, and `internal/code/` is not edited (depends on T078)
- [X] T083 [US9] Write `tally.Count` in `internal/tally/`, one function of its own per count, each tagged with its requirement (research R11, data-model.md `diag.Report.Tally`): the nodes by type and status (`// bondstone: REQ-REP-001`); the coverage of each code-traceable type from `Needs` and the tagged ids of `code.Check` (`// bondstone: REQ-REP-002`); the waivers by state from `gate.Judge`, those in force expiring within the days listed (`// bondstone: REQ-REP-003`); the known entries from `known.Apply`, and with a base the violations with `Suppressed` `"exempted"` by the key of their trailers with their commits (`// bondstone: REQ-REP-004`) (depends on T078, T082)
- [X] T084 [US9] In `internal/cli/command.go`, read `--days`, a whole number from 0, 30 by default, in a function of its own tagged `// bondstone: REQ-REP-003`, any other value a command line that cannot be parsed with the message of contracts/report.md, exit status 3; and in `runReport`, in a function of its own tagged `// bondstone: REQ-REP-005`: `checkRepo` with the base options as `check` takes them; while the configuration has an error, those diagnostics, no section, exit status 2; otherwise `tally.Count`, no diagnostic, exit status 0; an environment error exit status 3; no file written (depends on T007, T083)
- [X] T085 [US9] Write the text of `report` in `internal/diag/report.go`, one function per section of contracts/report.md *Text output*, tagged with the requirement it counts (REQ-REP-001 to REQ-REP-004), with the plurals and the line `Compared with …` with a base; and the object `report` with `nodes`, `coverage`, `waivers`, `known` and `exemptions` in `internal/diag/json.go`, as CMD-report *Machine output* gives it, in a function of its own tagged `// bondstone: REQ-REP-005`. Edit no region named under *This repository's own change* (depends on T002, T083)
- [X] T086 [US9] In `internal/config/commands.go`, mark `report` built, so that a fix that names it is offered (research R11). Wiring, no tag; the reading of `fix`, tagged `REQ-CFG-022`, changes in nothing. In `cmd/bondstone/script_test.go`, let `checkHints` run `report` again with `--format json`, since it only reads, and update the comment (depends on T084, T085)
- [X] T087 [US9] Run `go test ./internal/tally/... ./internal/config/... ./internal/diag/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-rep-|req-cfg-022-)'`: all pass; then `go test ./...` passes; where a script of an earlier build fails only because a fix of `report` is now offered, change its expected output, never its scenario (depends on T079–T086)

**Checkpoint**: Whoever owns the rules sees what is put off and when it comes due, and nothing fails because of it.

---

## Phase 12: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: record known violations with `bondstone baseline`, prune them with `bondstone baseline --prune`, record the adoption commit with `bondstone baseline --adopted=<rev>`, count with `bondstone report`, and write a check as SARIF.

- [X] T088 Run `go test ./...`: every test passes, the scripts of earlier builds included. Where one fails because a diagnostic now has `known` in JSON (T021), the hint that lists the commands names `baseline` and `report` (T006), `rules` or `explain` say whether violations may be known (T031, T032), or a fix of `report` is now offered (T086), change its expected output, never its scenario; for anything else, find whether the engine misreads a requirement and fix it, or bring it to the user. Run `go test ./cmd/bondstone -run 'TestCheckWithinSeconds'`: REQ-HIS-013 still holds, since the base's configuration is loaded only for an added entry and the adoption commit only for an older base (depends on T087)
- [X] T089 [P] Move what the engine can do from now on from the full profile to the active one: the full profile of section 16.3 of `docs/design.md` has been the active one since build adapter; the keys this build reads, `adopted` and `.bondstone/known.yaml`, are not part of it: this repository has had a profile at every base it compares with, so it records no adoption commit, and it has no known violation, so it has no list, which only the user decides to create. So no key moves. Add to the comment at the top of `.bondstone/profile.yaml` that `bondstone check` would list as info any violation that `.bondstone/known.yaml` records, which this repository has none of, and that only `bondstone baseline --prune` may change that list without the user; that `bondstone report` counts what is put off; and that `bondstone check --format sarif` writes the check for code hosts. Change no severity, waiver or `not-documents` entry, and write no `adopted` and no list
- [X] T090 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*`, as it does; run it and `go test ./cmd/bondstone -run TestFixturesOfTheLibrary`, and see none failing and none that cannot run. Where a fixture fails because this build's checks changed what it reports, such as `known.unmatched`, `known.added` or `history.adoption-commit`, or a fix of `report` now offered, fix its files, never a manifest or a template, so that no pin moves; where only a change of a manifest, a template or a view would make it pass, stop and bring the failure to the user, and only with the user's agreement does the component change and get installed and pinned again here and in `example/` as AGENTS.md says. In the header comment of `scripts/verify.sh`, keep the list of fixtures that it cannot run, or that there is none, true (depends on T088)
- [X] T091 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Build and run* adds `"$p/bin/bondstone" baseline` (records the known violations of a check; only when the user agrees), `baseline --prune` (removes the entries that match nothing), `baseline --adopted=<rev>` (records the adoption commit; only when the user agrees), `report` and `report --base=bondstone-v01` (count, fail nothing, only read), and `check --format sarif`; *Tests* names the unit tests of `internal/known` (identity, matching, `Record`, `Prune`, `Added`), `internal/tally`, `internal/diag/sarif_test.go`, `gate.Judge`, `editing.Adopt`, `repo.OnTarget` and the pairing in `internal/history`, and says that `TestScripts` holds *Every diagnostic has a hint* for `req-ado-` and `req-rep-` and runs `report` again as JSON; *Tag text* says that REQ-ADO-015 is tagged with REQ-ADO-012 on `known.Added`; *git* adds `rev-parse --verify` for `--adopted` and `adopted`, `merge-base --is-ancestor` for whether the base is older than the adoption commit and whether the target branch reaches it, and `ls-tree` and `cat-file --batch` for reading the adoption commit and, only for an added entry, the base's configuration
  - `docs/format.md`, wherever it speaks of `.bondstone/known.yaml`, `adopted`, known violations, `report` or SARIF: as the engine does it now
  - `specs/013-adoption/quickstart.md`, where a count, a message or an output differs from what the engine writes
- [X] T092 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, `baseline` and `report` among them, and `check --format sarif`:
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening: `bondstone baseline` and `bondstone report` exist among the commands; `bondstone baseline` records the errors and warnings of a check in `.bondstone/known.yaml`, which `bondstone check` then lists as info marked as known, and is run only when the user agrees; `bondstone baseline --prune` removes the entries that match nothing, the fix that `known.unmatched` offers; `bondstone baseline --adopted=<rev>` records the adoption commit, only when the user agrees; with a base, `bondstone check` reports an entry the base did not hold as `known.added`, unless the change newly adopts its rule or a trailer `Known-Violations-Reset` that the user agreed to resets the list; `bondstone report` counts nodes, coverage, waivers, known violations and the exemptions a change uses, and fails nothing; `bondstone check --format sarif` writes the check for code hosts.
    - *Where things are*: `.bondstone/known.yaml`, the list of known violations, written only by `bondstone baseline`; `adopted` in the profile.
    - *Steps*: rows for recording known violations (`bondstone baseline`, only with the user), pruning them (`bondstone baseline --prune`, which an agent may run), recording the adoption commit (`bondstone baseline --adopted=<rev>`, only with the user) and counting (`bondstone report`), each saying that it exists.
    - *Check*: a `known.unmatched` is fixed by its offered fix, `bondstone baseline --prune`; a `known.added` is fixed by fixing the violation and pruning, or, only when the user agrees, by the trailer `Known-Violations-Reset: <reason>`, tried first with `--trailer`.
    - *Always*: never run `bondstone baseline` or `baseline --adopted` without the user; `--prune` only shrinks the list.
  - In `companion/spec-kit/extension/commands/`: `speckit.bondstone.finish.md` runs `bondstone report --base` and says in its report which exemptions the change uses and which waivers expire soon, and runs `bondstone baseline --prune` where the check offers it; `speckit.bondstone.release.md` runs `bondstone report` before the release and says which waivers expire and how many known violations are left. Change nothing else.
  - In `companion/spec-kit/preset/commands/speckit.tasks.md` and `companion/spec-kit/preset/templates/tasks-documents.md`, only where they name what a check may be fixed with: never a known violation; change nothing else.
- [X] T093 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T092 wrote, so that finish uses them when this build ends, and that `.claude/skills/bondstone/SKILL.md` is still the copy of T040 (depends on T092)
- [X] T094 Run `bondstone gen` at the root and on a copy of the example after T089–T093, since documents changed, and copy back and commit what it writes (depends on T091, T093)
- [X] T095 [P] Check that `.github/workflows/ci.yml` runs `go test ./...` on Linux, macOS and Windows and on Linux with git 2.25, so that the scripts of CRLF, byte-order marks and UTF-16, the reset trailer in a message with both, the histories with merges and the adoption commit, and the lines under `[windows]` run on each, as the Done When of spec.md asks; change nothing if it does, and say what is missing otherwise
- [X] T096 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01` and `bondstone check` at the root, and the check of the example as `scripts/verify.sh` runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, by an offered fix, or by running `bondstone gen`, until both report no error and no warning, every feature of `specs/` included, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, CAP-adoption and CAP-report drafts, CMD-baseline and CMD-report planned, ADR-064 to ADR-067 proposed, and this feature, implemented and in no release. A `starter/living-specs-updated` or `starter-cli/references-updated` on a capability or a command that this build does not modify means a region tagged for it was edited: undo that edit, or bring it to the user. Never add a severity, `ignore`, a waiver, a known violation, a trailer the user has not agreed to or a `not-documents` entry, and never run `bondstone update` or `bondstone baseline`, to make the check pass: ask the user instead (depends on T089, T090, T094)
- [X] T097 Run the tests, the commands and the expectations of `specs/013-adoption/quickstart.md`, the steps by hand on a scratch copy of the example included, then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T096 leaves to the Documents phase and finish; the working tree holds no file that the runs wrote (depends on T089–T096)

---

## Phase 13: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release, and accepts ADR-064, ADR-065, ADR-066 and ADR-067 only when the user agrees. The other decisions under `decided-by` are accepted already.

The implementing tasks above tagged the code of every requirement; T068 tagged REQ-ADO-015 with REQ-ADO-012. Statuses move with `bondstone status <id> <status>`, from a binary built and installed into a scratch prefix as AGENTS.md says, with `-C` at the root of this repository: `draft` to `active` for CAP-adoption and CAP-report first, since an active requirement belongs to an active capability, then `planned` to `active` for each requirement, and `planned` to `experimental` for CMD-baseline and CMD-report. It writes the views each step makes stale; run `bondstone gen` only where the check offers it. Where `bondstone status` refuses, it lists the errors the step would add: fix those, or reopen the task that implements the node, never edit the status by hand to get past it. After each activation, `bondstone check --base=bondstone-v01` reports no `code.uncovered` and no `history.step` for the node; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened. The capabilities and references say what they promise in their own words, citing no section, principle or decision number of `docs/design.md` or `docs/format.md`.

- [X] T098 Update CAP-adoption in `docs/capabilities/CAP-adoption.md` so that it says what was built: correct in place every requirement and scenario of REQ-ADO-001 to REQ-ADO-015 whose wording the implementation showed to be wrong or unclear, such as a line, a count, a reason of `known.unmatched` or a step of a history
- [X] T099 Update CAP-report in `docs/capabilities/CAP-report.md` so that it says what was built: REQ-REP-001 to REQ-REP-005 and their scenarios as their scripts run, with the lines and keys that `report` writes
- [X] T100 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: REQ-OUT-001 and REQ-OUT-002 with ` Known:` and `known`; REQ-OUT-005 with the three new checks and CAP-adoption and CAP-report in *Every diagnostic has a hint*, `report` among the commands run again as JSON; REQ-OUT-007 and its scenarios as their scripts run
- [X] T101 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-006 with `adopted`, REQ-CFG-022 and *Fixes for commands that come later* as its script now runs, REQ-CFG-035 with the checks on known violations
- [X] T102 Update CAP-rules in `docs/capabilities/CAP-rules.md` so that it says what was built: REQ-RUL-019 with the column `never known` and `known` in JSON, REQ-RUL-020 and REQ-RUL-022 with the line `Known violations:`, and the scenarios of REQ-RUL-022 with the line their scripts now assert
- [X] T103 Update CAP-history in `docs/capabilities/CAP-history.md` so that it says what was built: REQ-HIS-001 as the adoption of bondstone lets the checks of history run, in the words of what `check --base` now does
- [X] T104 Update CAP-exemptions in `docs/capabilities/CAP-exemptions.md` so that it says what was built: REQ-EXM-001 with `Known-Violations-Reset` among the keys read while `known.added` is not at `ignore`
- [X] T105 Update CAP-editing in `docs/capabilities/CAP-editing.md` so that it says what was built: REQ-EDT-017 and *The checks on known violations are refused* as its script runs, with the reason `waive` gives
- [X] T106 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: REQ-FXT-009 and its scenarios as their scripts run
- [X] T107 Update CAP-agents in `docs/capabilities/CAP-agents.md` so that it says what was built: REQ-AGT-011 with `bondstone baseline --prune` as the skill now says it, and *Only commands that exist* as `TestSkill` holds it
- [X] T108 Update the reference `docs/cli/CMD-baseline.md` to match the code: its synopsis, options, exit statuses, the three modes, the refusals of `--adopted`, the hint of a command line that cannot be parsed, the text and JSON output with their lines and keys in order, and its examples as `baseline` writes them; move CMD-baseline from `planned` to `experimental` with `bondstone status CMD-baseline experimental`
- [X] T109 Update the reference `docs/cli/CMD-report.md` to match the code: its synopsis, options with `--days`, exit statuses, the sections of the text, the JSON with its keys in order, and its examples as `report` writes them; move CMD-report from `planned` to `experimental` with `bondstone status CMD-report experimental`
- [X] T110 Update the reference `docs/cli/CMD-check.md` to match the code: known violations in text and JSON, `known.added`, `known.unmatched` and `history.adoption-commit`, `Known-Violations-Reset`, the adoption of bondstone against a base, and `--format sarif` with the log, its fingerprint and an example as `check` writes it. CMD-check is `experimental` already and stays so
- [X] T111 Update the references `docs/cli/CMD-profile-check.md` (the list of known violations read and reported, `adopted`, `--format sarif` refused), `docs/cli/CMD-rules.md` (the column `never known`, `known` in JSON, its examples), `docs/cli/CMD-explain.md` (the line `Known violations:`, `known` in JSON, its examples), `docs/cli/CMD-waive.md` (the refusal of a check on known violations) and `docs/cli/CMD-pack-test.md` (a list at a fixture's head and base, `suppressed: known`) to match the code. Each is `experimental` already and stays so
- [X] T112 Activate CAP-adoption in `docs/capabilities/CAP-adoption.md`, from `draft` to `active`, with `bondstone status CAP-adoption active`, before its requirements (depends on T098)
- [X] T113 Activate CAP-report in `docs/capabilities/CAP-report.md`, from `draft` to `active`, with `bondstone status CAP-report active`, before its requirements (depends on T099)
- [X] T114 Activate REQ-ADO-001 with `bondstone status REQ-ADO-001 active`; T061 tagged its code (depends on T112)
- [X] T115 Activate REQ-ADO-002; T062 and T064 tagged its code
- [X] T116 Activate REQ-ADO-003; T063 tagged its code
- [X] T117 Activate REQ-ADO-004; T062 tagged its code
- [X] T118 Activate REQ-ADO-005; T022 and T023 tagged its code
- [X] T119 Activate REQ-ADO-006; T018 tagged its code
- [X] T120 Activate REQ-ADO-007; T017 tagged its code
- [X] T121 Activate REQ-ADO-008; T019 tagged its code
- [X] T122 Activate REQ-ADO-009; T005 tagged its code
- [X] T123 Activate REQ-ADO-010; T038 tagged its code
- [X] T124 Activate REQ-ADO-011; T039 tagged its code
- [X] T125 Activate REQ-ADO-012; T048 tagged its code
- [X] T126 Activate REQ-ADO-013; T049 tagged its code
- [X] T127 Activate REQ-ADO-014; T050 tagged its code
- [X] T128 Activate REQ-ADO-015; T068 tagged it with REQ-ADO-012 on `known.Added`
- [X] T129 Activate REQ-REP-001 in `docs/capabilities/CAP-report.md` with `bondstone status REQ-REP-001 active`; T083 tagged its code (depends on T113)
- [X] T130 Activate REQ-REP-002; T082 and T083 tagged its code
- [X] T131 Activate REQ-REP-003; T083 and T084 tagged its code
- [X] T132 Activate REQ-REP-004; T083 tagged its code
- [X] T133 Activate REQ-REP-005; T084 and T085 tagged its code
- [X] T134 Activate REQ-OUT-007 in `docs/capabilities/CAP-output.md` with `bondstone status REQ-OUT-007 active`; T074, T075 and T076 tagged its code
- [X] T135 Activate REQ-FXT-009 in `docs/capabilities/CAP-fixtures.md` with `bondstone status REQ-FXT-009 active`; T071 tagged its code
- [X] T136 REQ-OUT-001 in `docs/capabilities/CAP-output.md` is active already. Check that the writer of ` Known:` in `internal/diag/report.go` carries `bondstone: REQ-OUT-001` (T021), and leave its status
- [X] T137 REQ-OUT-002 is active already. Check that the writer of `known` in `internal/diag/json.go` carries `bondstone: REQ-OUT-002` (T021), and leave its status
- [X] T138 REQ-OUT-005 is active already. Check that `internal/diag/checks.go` carries `bondstone: REQ-OUT-005`, unchanged, that `TestEveryCheckIsExplained` holds the three new checks (T024) and that `TestScripts` holds *Every diagnostic has a hint* for `req-ado-` and `req-rep-` (T025), and leave its status
- [X] T139 REQ-CFG-006 in `docs/capabilities/CAP-configuration.md` is active already. Check that the reading of `adopted` carries `bondstone: REQ-CFG-006` (T059), and leave its status
- [X] T140 REQ-CFG-022 is active already. Check that the reading of a rule's `fix` in `internal/config/` carries `bondstone: REQ-CFG-022`, unchanged, and leave its status
- [X] T141 REQ-CFG-035 is active already. Check that the refusal of a waiver of a check on known violations in `internal/gate/gate.go` carries `bondstone: REQ-CFG-035` (T051), and leave its status
- [X] T142 REQ-EDT-017 in `docs/capabilities/CAP-editing.md` is active already. Check that the refusal in `internal/editing/waive.go` carries `bondstone: REQ-EDT-017` (T051), and leave its status
- [X] T143 REQ-EXM-001 in `docs/capabilities/CAP-exemptions.md` is active already. Check that `ExemptKeys` in `internal/config/severities.go` carries `bondstone: REQ-EXM-001`, unchanged (T050), and leave its status
- [X] T144 REQ-HIS-001 in `docs/capabilities/CAP-history.md` is active already. Check that the code of `--base` carries `bondstone: REQ-HIS-001`, unchanged, and leave its status
- [X] T145 REQ-RUL-019 in `docs/capabilities/CAP-rules.md` is active already. Check that the column `never known` carries `bondstone: REQ-RUL-019` (T031), and leave its status
- [X] T146 REQ-RUL-020 is active already. Check that the line `Known violations:` of `explain` carries `bondstone: REQ-RUL-020` (T032), and leave its status
- [X] T147 REQ-RUL-022 is active already. Check that the same function carries `bondstone: REQ-RUL-022` (T032), and leave its status
- [X] T148 REQ-AGT-011 in `docs/capabilities/CAP-agents.md` is active already. Check that `TestSkill` carries `bondstone: REQ-AGT-011`, unchanged (T037), and leave its status

**Audit before verification**

- [X] T149 [US4] A check whose default varies by node is raised on the node of an entry: `raised` in `internal/known/adopts.go` takes the default that `code.uncovered` has on that node, the severity its type gives, and the default of `document.placeholder`, warn or error, so that a change that raises either from `info` or `ignore` newly adopts it. REQ-ADO-013 says so, with the scenario *A check raised on a node* in `testdata/scripts/req-ado-013-a-check-raised-on-a-node.txtar`, and `TestAddedForWhatIsNewlyAdopted` in `internal/known/added_test.go` has the cases of a type that gives `info` and of `document.placeholder`
- [X] T150 [P] [US4] `TestAddedOverAListWithCRLF` in `internal/known/added_test.go`: a list at the base with CRLF line endings and a byte-order mark holds what it holds without
- [X] T151 [P] [US7] `docs/format.md` says, under fixtures, that `head/` and `base/` may hold `.bondstone/known.yaml`, and that a known violation pairs only with an entry with `severity: info` and `suppressed: known`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T001, T002 and T003 in parallel.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story. T004, T005 and T006 in parallel; T007 after T004 and T006.
- **User Stories (Phases 3–11)**: In priority order. US1 first, since every other story reads the list, its marking and its writers. US2 needs only Foundational (`NeverKnown`) and US1's scripts. US3 needs US1's `Apply` and recording. US4 needs US1's identity and the gate's refusal of waivers. US5 needs US4's `known.Added` (the adoption list) and the check's base. US6 needs US1–US5. US7 needs US1, US3 and US4. US8 needs US1 (known violations in SARIF) and the exemptions as they are. US9 needs US1 (the list), US3 (unmatched) and Foundational (`gate.Judge`).
- **Polish (Phase 12)**: Depends on every user story. T089, T091 and T095 in parallel; T090 after T088; T092 → T093 → T094; T096 after T089, T090 and T094; T097 last.
- **Documents (Phase 13)**: Depends on Polish. The updates of capabilities and references come first; CAP-adoption and CAP-report are activated before their requirements, which then run in order.

### User Story Dependencies

- **US1 (P1)**: After Foundational. *A file moves* passes after US3.
- **US2 (P2)**: After Foundational (T005); its scripts reuse US1's repositories. *Entries that may not be known* passes after US3.
- **US3 (P3)**: After US1 (T019, T023).
- **US4 (P4)**: After US1 (T018, T020).
- **US5 (P5)**: After US4 (T048, T052).
- **US6 (P6)**: After US5 (T065).
- **US7 (P7)**: After US4 (T053).
- **US8 (P8)**: After US1 (T021); T073's suppressed exemptions need nothing new.
- **US9 (P9)**: After US3 (T041) and Foundational (T004).

### Within Each User Story

- Tests are written first and fail before the implementation.
- In `internal/known/`: `Key` before `Apply`; `Apply` before `Record`'s callers; `Apply`'s unmatched before `Prune`; `Added` before what it newly adopts and the adoption list.
- In `internal/cli/`: `checkRepo` calls each new function once it exists; `runBaseline`'s modes after their functions.
- In `internal/diag/`: the writers of `Known:` and `known` (T021) before every story that marks a violation known.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Setup: T001, T002 and T003.
- Foundational: `gate.Judge` (T004), `NeverKnown` (T005) and the command lines (T006).
- Every test task marked [P] within a story: each is a file, or a set of files, of its own.
- In US1, `known.Key` (T018) beside `ReadKnown` (T017), and the writers of T021 and the checks of T024 beside both.
- In US4, the exemptions (T050) beside the waivers (T051).
- In US5, `adopted` (T059) beside the git helpers (T060).
- US2, US8 and their tests beside US3–US5, in other files.
- Polish: T089, T091 and T095 beside each other.

---

## Parallel Example: User Story 1

```bash
# Write the unit tests and scripts of User Story 1 together:
Task: "Write unit tests in internal/known/key_test.go"
Task: "Write unit tests in internal/known/apply_test.go"
Task: "Write unit tests in internal/known/write_test.go"
Task: "Write unit tests in internal/config/known_test.go"
Task: "Write the seven scripts of REQ-ADO-005"
Task: "Write the four scripts of REQ-ADO-007"

# Then the implementation, in different files:
Task: "ReadKnown in internal/config/known.go"
Task: "known.Key in internal/known/key.go"
Task: "Known: in internal/diag/report.go and known in internal/diag/json.go"
Task: "The three checks in internal/diag/checks.go"
```

## Parallel Example: User Story 4

```bash
# Independent parts in different packages:
Task: "ExemptKeys and the key and causes of known.added in internal/config/severities.go and internal/rules/exempt.go"
Task: "The refusal of waivers of known.* in internal/gate/gate.go and internal/editing/waive.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: on a scratch repository with broken decisions, `bondstone baseline` writes `.bondstone/known.yaml`, and `bondstone check --strict` lists every recorded violation as `info … Known: .bondstone/known.yaml:<line>` with exit status 0.

### Incremental Delivery

1. Setup and Foundational: `baseline` and `report` parse; the gate and the model say what the list needs.
2. US1: record and match (MVP).
3. US2: never known, in `rules` and `explain`.
4. US3: unmatched entries and `--prune`; the skill.
5. US4: the list may not grow since the base; reset trailers; no waivers of `known.*`.
6. US5: the adoption change and the adoption commit.
7. US6: REQ-ADO-015 and acceptance 8.
8. US7: known violations in fixtures.
9. US8: SARIF.
10. US9: `report`; `report` built.
11. Polish: the profile's comment, verify.sh, the documents, the companion.
12. Documents: everything active with `bondstone status`, then `/speckit-bondstone-finish`.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to its user story for traceability.
- Only `baseline` writes `.bondstone/known.yaml`, and only `baseline --adopted` writes `adopted`; no fix records known violations, and `baseline --prune` is the only fix that changes the list. `check`, `report`, `rules` and `explain` write nothing.
- Never weaken the configuration to make a check pass, by a severity, a waiver, a known violation or a trailer the user has not agreed to; never run `bondstone update` without the user; never run `bondstone waive` or `bondstone baseline` on this repository or its example without the user. A component of `library/` changes, and is pinned again here and in `example/`, only with the user's agreement.
- Never write or edit a view by hand: the editing commands and `bondstone gen` write them.
- Tag text stays in fixture files under `testdata/` or `fixtures/`, but on `TestSkill`, which carries REQ-AGT-011 already.
- No git command that git 2.25 lacks; the new uses of existing ones are `rev-parse --verify` for `--adopted` and `adopted`, `merge-base --is-ancestor` for the adoption commit and the target branch, and `ls-tree` and `cat-file --batch` for the adoption commit and the base's configuration.
- Commit after each task or logical group.
