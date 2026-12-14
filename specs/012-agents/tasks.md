---

description: "Task list for the feature Agents"
---

# Tasks: Agents

**Input**: Design documents from `specs/012-agents/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/context.md, contracts/explain.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`CRLF, a byte-order mark and Latin-1` gives `crlf-a-byte-order-mark-and-latin-1`, `An id that needs the item's title` gives `an-id-that-needs-the-items-title`). A scenario that runs a command "and then without `--base`" or "again with" another date is one script. REQ-AGT-011 to REQ-AGT-013 are about the skill of this repository, which no script repository holds: they are Go tests in `cmd/bondstone/repository_test.go`, whose comments name their scenarios.

A scenario on "the example of this repository" runs `engine $WORK/.home/p`, `library $WORK/.home/p` and `source example repo`, then `git init` and a first commit in `repo`, as `acceptance-6-supersede.txtar` does, and gives `--date 2027-01-01` to every command that takes it, `context`, `check` and the editing commands included, so that none fails once the example's waiver expires. A scenario that says "the library of this repository installed, pins that `bondstone update` wrote" runs `engine`, `library` and `exec bondstone update` before its first commit. A repository whose components declare views runs `exec bondstone gen` before it commits and before `context`, so that its views are current, as a user's are. A scenario with a base builds its history with git 2.25's commands, as AGENTS.md says: `git symbolic-ref HEAD refs/heads/main` before the first commit, `git checkout -q -b work`, and the files of the change from a folder of the archive outside the repository. Since `context` only reads, every script of CAP-agents ends by asserting that nothing changed: `git status --porcelain` writes nothing after the commit, and where the scenario says a file keeps its time, `settime` before and `sametime` after. CRLF, a byte-order mark and Latin-1 are made with the harness's `crlf`, `bom` and `latin1`; `\` between folders runs under `[windows]`. Where a scenario gives JSON keys, the script asserts them with `stdout` on the exact text that the JSON writer gives (`"change": "added"`), or compares with a `want.json` of its archive where it gives a whole object or list.

**Acceptance**: Scenario 4 of section 17 of `docs/design.md`, *An agent adds a feature*, runs on the example, as section 17 gives it: `testdata/scripts/acceptance-4-snooze.txtar`, whose first two lines are `# Acceptance: 4. An agent adds a feature` and `# On the example: snooze`, giving `--date 2027-01-01` to every command that takes it, and comparing the first `check --base=main --format json` with a `want-first.json` and the last with a `want.json` of its archive (T068). Scenarios 1 to 6 run on the example already, each giving the date; the example is completed only where scenario 4 needs more, and they must still pass then (T069).

**The active requirements this build changes** are REQ-RUL-018, REQ-RUL-020, REQ-CFG-022 and REQ-OUT-005. The design commit 0c0493a changed *A fix for a command that does not exist yet* of REQ-RUL-018, *A fix that this engine does not offer* of REQ-RUL-020 and *Fixes for commands that come later* of REQ-CFG-022, which named `context` as a command the engine lacks and now name `graph`, `init` and `report`; and it added CAP-agents to *Every diagnostic has a hint* of REQ-OUT-005. Each changed scenario's script is rewritten after its new text; *Every diagnostic has a hint* is held by `TestScripts`, which gains the scripts of CAP-agents (T027). Every other scenario of these requirements is unchanged: its script or Go test must still pass. REQ-RUL-035 is planned, new in CAP-rules. A script of an earlier build whose output changes only because `context` is now a command, such as the hint that lists the commands, or because `explain <type>` now writes `Written:` and `written`, changes its expected output, never its scenario (T060, T071).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and only there: the listing and order of the nodes and their reasons (REQ-AGT-001); resolving and refusing the paths given, and the kind, code, document and view of each file at hand (REQ-AGT-002); reading the tags of a file at hand from the bytes the check reads (REQ-AGT-003); judging a listed document immutable (REQ-AGT-004); the next id of each item type (REQ-AGT-005); the change made of the files at hand, the `whole` setting of `touched`, what each diff rule asks and what the gate leaves of it (REQ-AGT-006); the files of a change since a base, their kinds, and `changed` (REQ-AGT-007); the text of `context` (REQ-AGT-008); its JSON (REQ-AGT-009); stopping at a wrong configuration and failing nothing else (REQ-AGT-010); the line `Written:` and the object `written` of `explain <type>` (REQ-RUL-035). Each is a function of its own with its own tag, so that a later build that wires in more (`graph`, `report`, `init`, known violations) adds functions and calls without touching an earlier requirement. `runContext` is tagged `// bondstone: CMD-context`, as `runExplain` is for CMD-explain. Code that only wires parts together gets no tag:

- the data types and fields of data-model.md: `athand.Input`, `File`, `Tag`, `Node`, `Reason`, `Immutable`, `Next`, `rules.Ask`, `AskedNode`, `diag.ContextPart` and its entries, `Report.Context`, `ExplainPart.Written`;
- `cli.Commands` and the usage hint that lists it; the dispatch, options and hints of the command line of `context`; the conversion of `athand` and `rules` values into `diag.ContextPart`; the steps of `runContext` where it only calls the reading functions of the check in order; marking `context` built in `config.Commands`;
- the tests and their fixtures, but the three Go tests that hold REQ-AGT-011 to REQ-AGT-013.

The exceptions the plan names: REQ-AGT-011, REQ-AGT-012 and REQ-AGT-013 have no code of their own and are tagged on the Go tests that hold them, `TestSkill` (REQ-AGT-011), `TestSkillNamesNoMethod` (REQ-AGT-012) and `TestSkillOfThisRepository` (REQ-AGT-013) (T065); REQ-AGT-014 holds when `context`, `new`, `status` and `check` run together and is tagged with REQ-AGT-005 on `athand.NextIDs`, `// bondstone: REQ-AGT-005, REQ-AGT-014` (T070); AGENTS.md says so (T074). The tags that already exist stay where they are, also when the tagged function now does more: `REQ-RUL-018` on `fixOf` in `internal/rules/hints.go`, `REQ-RUL-020` in `internal/cli/explain.go`, `REQ-RUL-021` on `explainType`, `REQ-RUL-029` on `touched`, `REQ-CFG-022` on the reading of a rule's `fix`, `REQ-OUT-005` in `internal/diag/checks.go`, `CMD-explain` on `runExplain`.

**This repository's own change**: No task edits a line inside a region tagged for a capability that spec.md does not list under `modifies` (CAP-documents, CAP-code, CAP-history, CAP-views, CAP-editing, CAP-exemptions, CAP-components, CAP-adapters, CAP-fixtures) or for a command it does not list under `delivers-commands` (CMD-check, CMD-gen, CMD-new, CMD-status, CMD-supersede, CMD-waive, CMD-packs, CMD-update, CMD-profile-check, CMD-rules, CMD-pack-test). New code goes into new files (`internal/athand/`, `internal/history/athand.go`, `internal/rules/asks.go`, `internal/cli/context.go`), and the functions of those regions are called, not changed: `documents.Check`, `code.Check`, `code.Files`, `code.Parse`, `code.Marks`, `code.AllCovering`, `views.Make`, `history.Changes`, `repo.FindBase`, `repo.Ignored`, `editing.NextID`, `loadVerified`, `readBase` (REQ-HIS-004) and the parsing of `--base` (REQ-HIS-001). In particular: nothing in `internal/documents/`, `internal/code/`, `internal/views/`, `internal/editing/`, `internal/trailer/`, `internal/fixtures/`, nor in `internal/history/` but the new `athand.go`; in `internal/cli/check.go` nothing; in `internal/cli/command.go` nothing in the regions tagged `REQ-HIS-001` or `REQ-EXM-006`; nothing in `internal/cli/edit.go`, `new.go`, `status.go`, `supersede.go`, `waive.go`, `gen.go`, `packs.go`, `packtest.go`, `rules.go`, `profilecheck.go` or `update.go`; in `internal/diag/report.go` and `json.go` nothing in the regions tagged `REQ-VEW-011`, `REQ-VEW-012`, `REQ-HIS-001`, `CMD-packs`, `REQ-CMP-008`, `REQ-FXT-007`, `REQ-EDT-005`, `REQ-EDT-011`, `REQ-EDT-013`, `REQ-EDT-016` or `REQ-EDT-018`. Should a task need such an edit, it stops and brings it to the user; only with the user's agreement does it update that document in this change and add it to `modifies` or `delivers-commands` of spec.md, never a severity, a waiver or a trailer the user has not agreed to.

**Organization**: One phase per user story of spec.md, then Polish and Documents. `context` runs through one command (Foundational) whose output and steps of reading come in US1; US2 and US3 fill in what it says of each node and of each rule; US4 adds the base. So a script of US2 whose scenario has a base passes once US4 is done, and each checkpoint says what passes then. `context` is marked built, and so offered as a fix, only in US5, once it works.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US7)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, `library/`, whose manifests and templates this build is not expected to change, `example/`, and the new folder `skill/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The data types of data-model.md, unused yet. Nothing gets a tag, and no behaviour changes: `go test ./...` passes as before.

- [ ] T001 Add the data types of data-model.md, unused yet: the new package `internal/athand` with `Input`, `File`, `Tag`, `Node`, `Reason`, `Immutable` and `Next` and the functions `Files`, `Nodes` and `NextIDs` with the signatures of data-model.md, returning nothing (data-model.md `athand`); in the new file `internal/history/athand.go`, `AtHand` with its signature, returning nil (data-model.md `history.AtHand`); in the new file `internal/rules/asks.go`, `Ask`, `AskedNode` and `Asks`, returning nothing (data-model.md `rules.Ask`, `rules.AskedNode`); in `internal/diag/diag.go`, `Report.Context *ContextPart`, `ContextPart` (`Files`, `Nodes`, `Rules`, `NoChange`), `ContextFile`, `ContextNode`, `ContextReason`, `ContextImmutable`, `ContextNext`, `ContextRule`, `ContextRuleNode`, each holding its values as text, and `ExplainPart.Written` (`By`, `Set`, `Keys`, `Tool`) (data-model.md `diag`). `diag` imports neither `athand` nor `rules`. Edit no region named under *This repository's own change*. `go build ./...` and `go test ./...` pass

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: `bondstone context` parses its command line and runs one command whose steps every story fills in.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T002 [P] In `internal/cli/cli.go`, keep the names of every command in one exported list, `Commands`, in the order `check, profile check, gen, context, new, status, supersede, waive, rules, explain, pack test, packs, update`, and let `usage` build its hint `The commands are: …` from it (research R12, data-model.md `cli.Commands`). Wiring, no tag. Update `internal/cli/cli_test.go` where it asserts the hint
- [ ] T003 Read the command line of `context` (contracts/context.md *Order of work* 1, CMD-context *Options*): in `internal/cli/cli.go`, dispatch `context` to `command`; in `internal/cli/command.go`, any number of file arguments before, between or after the options, `--base[=<rev>]` parsed by the same code as for `check`, called and not edited (REQ-HIS-001), `--format`, `--date` as `YYYY-MM-DD`, and `-C`; without a file and without `--base`, the message `context needs files or --base` and the hint `Name the files at hand, or give --base to take those that the change touched since the base.` on standard error, nothing on standard output, exit status 3; an unknown option, `--format xml` or a wrong `--date` as for `check`. Edit no line of the regions tagged `REQ-HIS-001` or `REQ-EXM-006`. Wiring, no tag. Add unit tests to `internal/cli/cli_test.go`: no file and no base, `--base=` without a value, an unknown option, `--date 2027-1-1`: exit status 3, nothing on standard output, the hint on standard error (depends on T002)
- [ ] T004 Write `runContext` in the new file `internal/cli/context.go`, tagged `// bondstone: CMD-context`, calling in the order of contracts/context.md *Order of work*: `loadVerified` (an environment error: exit status 3); the step of the configuration, which US1 writes; `documents.Check`, `code.Check` with its tagged ids kept, and `views.Make`, every diagnostic of these dropped; `athand.Files` and `athand.Nodes`; and filling `Report.Context`, empty for now. The steps of the base come in US4, those of the diff rules in US3. Call `checkRepo`'s functions; edit nothing of `internal/cli/check.go` (research R1, R2) (depends on T001, T003)

**Checkpoint**: Foundation ready. `bondstone context` parses its command line and runs, listing nothing yet.

---

## Phase 3: User Story 1 - List what to read before editing files (Priority: P1) 🎯 MVP

**Goal**: `bondstone context <file>...` lists the files at hand and, each once with every reason, the documents among them, the nodes their tags name, the documents of those items and every node one link away, in text and JSON; it reads as the check reads, changes nothing, stops at a wrong configuration and fails nothing else.

**Independent Test**: The scripts of REQ-AGT-001, REQ-AGT-002, REQ-AGT-003, REQ-AGT-009 and REQ-AGT-010, and the unit tests of `athand.Files` and `athand.Nodes`, pass, with *Every diagnostic has a hint* held for them. *The reminder code as text* of REQ-AGT-008 passes once US2 and US3 are done, since it gives a next id and a rule.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [ ] T005 [P] [US1] Write unit tests in `internal/athand/nodes_test.go` for `Nodes` (research R1, data-model.md `athand.Node`, `athand.Reason.Kind`): the documents among the files by path, then the tagged nodes by file and line of tag, then the documents of items by their first item, then the nodes one link away in the natural order of ids (`views.Less`, so `REQ-A-010` after `REQ-A-009`); a node listed for several reasons once, with every reason in that order; a reason given twice kept once; links one away in both directions, from a node listed for `file`, `tagged` or `document` only, never from one listed for `link`; a link whose target names no node gives nothing; `items` of a `document` reason in the order of the tags
- [ ] T006 [P] [US1] Write unit tests in `internal/athand/files_test.go` for `Files` without a base, on a repository written into a temporary folder with `git init` (research R4, R5, data-model.md `athand.File.Change`, `athand.File.Code`, `athand.Tag`): a file present is `modified`, one that does not exist `added`; a file that exists is code as `code.Files` lists it; one that does not exist is code when it matches `code.include` and no `code.exclude`, lies below no other repository and `.gitignore` does not ignore it; an ignored file that exists is no code and no document; the document of a document file, the view of a generated file, and for a code file its tags with their lines and ids in the order of the tag, the same for LF, for CRLF with a byte-order mark and for a Latin-1 comment above the tag
- [ ] T007 [P] [US1] Write `testdata/scripts/req-agt-001-the-reminder-code-of-the-example.txtar` for *The reminder code of the example* of REQ-AGT-001: on the example, `context src/reminders.py --date 2027-01-01 --format json`; `nodes` in the order `REQ-REM-001` (tagged at line 13), `REQ-REM-002` (line 25), `CAP-reminders` (`document`, holding both), `ADR-002`, `ADR-003`, `CAP-habits`, `SOL-1`, with the `link` reasons of the scenario (`constrained-by`, `depends-on`, and `SOL-1 realised-by CAP-reminders`); no `REQ-HAB-001`, `REQ-HAB-002` or `ADR-001`; exit status 0
- [ ] T008 [P] [US1] Write `testdata/scripts/req-agt-001-a-document-among-the-files.txtar` for *A document among the files* of REQ-AGT-001: on the example, `context docs/capabilities/CAP-habits.md --date 2027-01-01 --format json`; `nodes` is `CAP-habits` with the reason `file`, then `ADR-002` and `CAP-reminders`, the latter for `CAP-reminders depends-on CAP-habits`; no reason `tagged`
- [ ] T009 [P] [US1] Write `testdata/scripts/req-agt-001-one-node-for-several-reasons.txtar` for *One node for several reasons* of REQ-AGT-001: the pack `capability`, `CAP-a` with `REQ-A-001` and `REQ-A-002`, both tagged in `src/a.py`, and `CAP-b` with `depends-on: [CAP-a]`; `context src/a.py docs/capabilities/CAP-a.md --format json` compared with a `want.json` whose `nodes` are `CAP-a` (reasons `file`, then `document` with `items` `["REQ-A-001", "REQ-A-002"]`), `REQ-A-001`, `REQ-A-002` (each `tagged`) and `CAP-b` (one `link` reason, `depends-on`)
- [ ] T010 [P] [US1] Write `testdata/scripts/req-agt-001-a-change-record-that-delivers-a-tagged-requirement.txtar` for *A change record that delivers a tagged requirement* of REQ-AGT-001: `extends: [starter-cli@^1.0]`, the library installed and pinned, an active `CAP-habits` with `REQ-HAB-001` tagged in `src/habits.py`, and a fixed `BUG-001` that delivers it, views generated; `context src/habits.py --format json` lists `BUG-001` with the reason `{"reason": "link", …, "source": "BUG-001", "link": "delivers", "target": "REQ-HAB-001"}`
- [ ] T011 [P] [US1] Write `testdata/scripts/req-agt-002-a-file-that-does-not-exist-yet.txtar` for *A file that does not exist yet* of REQ-AGT-002: on the example, `context src/snooze.py docs/adr/ADR-004-snooze.md --date 2027-01-01 --format json`; `files` is `docs/adr/ADR-004-snooze.md`, then `src/snooze.py`, each `"change": "added"`, the first `"code": false`, the second `"code": true`, both `"document": null` and `"tags": []`; `nodes` is `[]`; neither file exists afterwards
- [ ] T012 [P] [US1] Write `testdata/scripts/req-agt-002-from-a-subfolder.txtar` for *From a subfolder* of REQ-AGT-002: on the example, `context reminders.py ./reminders.py -C src --date 2027-01-01 --format json`; `files` holds exactly one entry, `"file": "src/reminders.py"`; and under `[windows]`, `context 'src\reminders.py' --date 2027-01-01 --format json` from the root gives the same `files`
- [ ] T013 [P] [US1] Write `testdata/scripts/req-agt-002-a-generated-file-and-a-tag-that-names-nothing.txtar` for *A generated file and a tag that names nothing* of REQ-AGT-002: the pack `adr`, `code: {include: ["src/**"]}`, `ADR-001`, the decision log current after `gen`, and `src/x.py` with `# bondstone: ADR-001` on line 1 and `# bondstone: REQ-X-009` on line 5; `context docs/adr/README.md src/x.py --format json` gives the first file `"view": "adr/decision-log"` and `"document": null`, the second the tags `{"line": 1, "ids": ["ADR-001"]}` and `{"line": 5, "ids": ["REQ-X-009"]}`; `nodes` holds `ADR-001`, tagged, and no `REQ-X-009`; exit status 0
- [ ] T014 [P] [US1] Write `testdata/scripts/req-agt-002-paths-that-are-refused.txtar` for *Paths that are refused* of REQ-AGT-002: a repository in the folder `repo` with a folder `src` holding a file; in `repo`, `context ../outside.py`, `context .git/config` and `context src` each exit with status 1, writing `bondstone context: <message>` of contracts/context.md *Refusals* naming the path as given and a `Hint:` line on standard error; `context ../outside.py --format json` has `"outcome": "violations"` and `refused`; `context` alone writes `context needs files or --base` on standard error, nothing on standard output, exit status 3; `git status --porcelain` writes nothing
- [ ] T015 [P] [US1] Write `testdata/scripts/req-agt-003-crlf-a-byte-order-mark-and-latin-1.txtar` for *CRLF, a byte-order mark and Latin-1* of REQ-AGT-003: two copies of the example, `lf` and `crlf`, each with the comment `# Café` in Latin-1 (`latin1`) on a line of its own above the first tag of `src/reminders.py`; in `crlf`, `crlf` and `bom` on every document and on `src/reminders.py`; each committed in a repository of its own; after `settime` on every file, `context src/reminders.py --date 2027-01-01 --format json` in each, its output saved; the two outputs equal with `cmp`, the tag lines one more than in the example in both; `sametime` holds for every file, and `git status --porcelain` writes nothing in each
- [ ] T016 [P] [US1] Write `testdata/scripts/req-agt-008-the-reminder-code-as-text.txtar` for *The reminder code as text* of REQ-AGT-008: on the example, `context src/reminders.py --date 2027-01-01`; the first line is `src/reminders.py: modified, code, tags REQ-REM-001 at line 13, REQ-REM-002 at line 25`; it holds the line `CAP-reminders Habit reminders (capability/capability, active) in docs/capabilities/CAP-reminders.md: holds REQ-REM-001, REQ-REM-002` followed by `  next capability/requirement: REQ-REM-003 as "### REQ-REM-003: {title}" in the section Requirements`; the line of `SOL-1` ends in `SOL-1 realised-by CAP-reminders`; the last line is `7 nodes for 1 file; 1 diff rule asks about 1 node.`; exit status 0 (passes once US2 and US3 are done)
- [ ] T017 [P] [US1] Write `testdata/scripts/req-agt-009-the-reminder-code-as-data.txtar` for *The reminder code as data* of REQ-AGT-009: on the example, `context src/reminders.py --date 2027-01-01 --format json`; `"command": "context"`, `"outcome": "ok"`, `"diagnostics": []`, `"base": null`, 7 entries in `nodes`, the first exactly the object of the scenario as the JSON writer indents it (compared through a fragment of a `want.json` with `grep` on each of its lines, or the whole output with `cmp` once US2 and US3 are done), and the keys in the order of contracts/context.md *JSON*; exit status 0
- [ ] T018 [P] [US1] Write `testdata/scripts/req-agt-010-a-wrong-configuration.txtar` for *A wrong configuration* of REQ-AGT-010: `source library/packs/adr .bondstone/packs/adr` with an unknown key added to its manifest, and `src/a.py`; `context src/a.py` reports the `config.invalid` error as `profile check` writes it, lists no file line and no node, exit status 2; with `--format json`, `diagnostics` holds it and the keys `base`, `files`, `nodes` and `rules` are left out (`! stdout '"files"'`)
- [ ] T019 [P] [US1] Write `testdata/scripts/req-agt-010-broken-documents-fail-nothing.txtar` for *Broken documents fail nothing* of REQ-AGT-010: the pack `adr`, `code: {include: ["src/**"]}`, `ADR-001` with a broken link and no section Consequences, tagged in `src/a.py`; `context src/a.py --format json` lists `ADR-001`, `"diagnostics": []`, exit status 0; `check` exits with 1, as a guard that the documents are broken

### Implementation for User Story 1

- [ ] T020 [US1] Write `athand.Files` in `internal/athand/files.go`, tagged `// bondstone: REQ-AGT-002` (research R4, R5, data-model.md `athand.File.Change`, `athand.File.Code`, `athand.File.Document`, `athand.File.View`): for each path of `Input.Paths`, its kind without a base (`modified` when present, else `added`); code as `code.Files` lists it, or, for a path that does not exist, by the globs of `code` in the profile, `repo.InOther` and one call of `repo.Ignored` for all such paths, its git error returned; its document from the graph; its view from `Input.Made`. Read the tags of a code file in a function of its own tagged `// bondstone: REQ-AGT-003`, with `code.Parse(b, code.Marks(m, path))` on the bytes `repo.Read` gives, as the check reads them (data-model.md `athand.Tag`). Call these functions; edit none of them (depends on T006)
- [ ] T021 [US1] Write `athand.Nodes` in `internal/athand/nodes.go`, tagged `// bondstone: REQ-AGT-001` (research R1, data-model.md `athand.Node`, `athand.Reason.Kind`): the nodes of the reasons `file`, `tagged`, `document` and `link` in the order of REQ-AGT-001, each once with its reasons in order, a repeated reason kept once; links one away from one pass over the graph's links, in both directions, from the nodes of the first three reasons only; a file of another tool counts as a document, and a generated file as none. `Immutable`, `Changed` and `Next` stay empty until US2 and US4 (depends on T005, T020)
- [ ] T022 [US1] In `internal/cli/context.go`, resolve the paths given in a function of its own tagged `// bondstone: REQ-AGT-002` (research R3, contracts/context.md *Refusals*): each joined to the folder of `-C`, cleaned, the longest existing prefix resolved with `filepath.EvalSymlinks`, made relative to `repo.Root` and written with `/` (`filepath.ToSlash`); refused, before anything else is read, when outside the root, inside a folder `.git` or a folder, with the message and hint of the contract naming the path as given; de-duplicated and sorted by path. The refusal is written in text as `bondstone context: <message>` and `Hint: <hint>` on standard error, and in JSON as `outcome` `"violations"` and `refused` `{message, hint}`, exit status 1 (depends on T004)
- [ ] T023 [US1] In `internal/cli/context.go`, stop at a wrong configuration in a function of its own tagged `// bondstone: REQ-AGT-010` (research R2, contracts/context.md *Order of work* 5): the configuration's diagnostics through `gate.Apply`, as `profile check` reports them; while one is an error, report only those, list nothing, exit status 2; otherwise keep its warnings and infos, drop every diagnostic of the documents and the code, and end with exit status 0 whatever they hold (depends on T004)
- [ ] T024 [US1] In `internal/diag/report.go`, write the text of `context` in a new function tagged `// bondstone: REQ-AGT-008` (contracts/context.md *Text*): the line `Compared with …` with a base, the line of each file, of each node with its reasons, its indented lines `immutable while …`, `next …` and `changed since the base`, of each rule with its indented node lines or `Hint:` line, the configuration's diagnostics as `profile check` writes them, and the summary with the singular for a count of 1; with a base and no file, only `Compared with …` and `The change touches no file since the base.`. Every line, those that US2, US3 and US4 fill in included, is written from `ContextPart`. Edit no region named under *This repository's own change* (depends on T001)
- [ ] T025 [US1] In `internal/diag/json.go`, write the keys of `context` after `summary` in a new function tagged `// bondstone: REQ-AGT-009` (contracts/context.md *JSON*, data-model.md `diag.ContextPart`): `base`, `files`, `nodes`, `rules`, each key that does not apply `null`, lists present and empty when there is nothing, all four left out with exit status 2, and `refused` when the paths were refused; leave out the keys of the other commands. Edit no region named under *This repository's own change* (depends on T001)
- [ ] T026 [US1] Wire `runContext` to T020–T025: turn `athand.File` and `athand.Node` into `diag.ContextFile` and `diag.ContextNode` (wiring) (depends on T020–T025)
- [ ] T027 [US1] Hold *Every diagnostic has a hint* of REQ-OUT-005 for CAP-agents: in `cmd/bondstone/script_test.go`, add `req-agt-` to `hintedScripts`, and let `checkHints` run `context` again with `--format json`, since it only reads; update both comments. Test code, no tag (research R14)
- [ ] T028 [US1] Run `go test ./internal/athand/... ./internal/cli/... ./internal/diag/...` and `go test ./cmd/bondstone -run 'TestScripts/req-agt-0(01|02|03|09|10)-'`: all pass; then `go test ./...` passes but T016 (depends on T026, T027)

**Checkpoint**: `bondstone context` lists what the files at hand concern, as the check reads them, and changes nothing.

---

## Phase 4: User Story 2 - Warn about immutable documents and give the next id of an item (Priority: P2)

**Goal**: Each listed document that its type makes immutable in its status says which fields may still change and how it is replaced; each listed document that holds items gives the id and heading of the next item of each item type, counting removed items.

**Independent Test**: The scripts of REQ-AGT-004 and REQ-AGT-005 without a base, and the unit tests of `NextIDs`, pass. *Accepted in the change itself* and *A removed requirement and one deleted in the change* pass once US4 is done.

### Tests for User Story 2

- [ ] T029 [P] [US2] Write unit tests in `internal/athand/next_test.go` for `NextIDs` (research R9, data-model.md `athand.Next.ID`, `athand.Next.HasID`, `athand.Next.Pattern`, `athand.Next.Heading`): `REQ-REM-{n:3}` filled from `code: REM`, with `REQ-REM-001` and `REQ-REM-002` giving `REQ-REM-003`; a removed item counted; an id only in the base graph counted; `REQ-EXP-999` giving `REQ-EXP-1000`; `{document.code}-{slug}` giving `HasID` false and the pattern `B1-{slug}`; the heading with `{id}` filled and `{title}` left; no entry for a document type without item types; several item types in the order the model declares them
- [ ] T030 [P] [US2] Write `testdata/scripts/req-agt-004-accepted-decisions.txtar` for *Accepted decisions* of REQ-AGT-004: on the example, `context src/reminders.py --date 2027-01-01 --format json`; `ADR-002` and `ADR-003` each with `"immutable": {"status": "accepted", "fields": ["status", "owner"], "supersede": true}` and `CAP-reminders` with `"immutable": null`; without `--format json`, the lines `  immutable while accepted: only status and owner may change; replace it with bondstone supersede ADR-002 <title>` and the same for `ADR-003`
- [ ] T031 [P] [US2] Write `testdata/scripts/req-agt-004-accepted-in-the-change-itself.txtar` for *Accepted in the change itself* of REQ-AGT-004: the packs `adr` and `capability` and the bridge `adr-capability`, on `main` the proposed, complete `ADR-001` and a capability it constrains, views generated, committed; on `work`, `ADR-001` accepted from a file of the archive outside the repository, views generated, committed; `context docs/adr/ADR-001-x.md --base=main --format json` gives `ADR-001` `"immutable": null`, and without `--base` the object with `"status": "accepted"` (passes once US4 is done)
- [ ] T032 [P] [US2] Write `testdata/scripts/req-agt-005-the-next-requirement.txtar` for *The next requirement* of REQ-AGT-005: on the example, `context src/reminders.py --date 2027-01-01 --format json`; `CAP-reminders` has exactly the `next` of the scenario, `CAP-habits` the id `REQ-HAB-003`, `ADR-002` `"next": []`
- [ ] T033 [P] [US2] Write `testdata/scripts/req-agt-005-a-removed-requirement-and-one-deleted-in-the-change.txtar` for *A removed requirement and one deleted in the change* of REQ-AGT-005: the pack `capability`, on `main` `CAP-export` with `code: EXP`, `REQ-EXP-001`, the removed `REQ-EXP-007` and `REQ-EXP-008`, committed; on `work`, the heading of `REQ-EXP-008` and its text deleted, from a file of the archive, committed; `context docs/capabilities/CAP-export.md --base=main --format json` gives the next id `REQ-EXP-009`, and without `--base` `REQ-EXP-008` (passes once US4 is done)
- [ ] T034 [P] [US2] Write `testdata/scripts/req-agt-005-more-digits.txtar` for *More digits* of REQ-AGT-005: the pack `capability`, `CAP-export` with `code: EXP` and `REQ-EXP-999`; `context docs/capabilities/CAP-export.md --format json` gives `"id": "REQ-EXP-1000"`
- [ ] T035 [P] [US2] Write `testdata/scripts/req-agt-005-an-id-that-needs-the-items-title.txtar` for *An id that needs the item's title* of REQ-AGT-005: a pack of the script's own with a document type `book` with the field `code` and an item type `chapter` with `id: "{document.code}-{slug}"`, and a book with `code: B1`; `context` on its file with `--format json` gives `"type": "<pack>/chapter"`, `"id": null` and `"pattern": "B1-{slug}"`; without `--format json`, the line `  next <pack>/chapter: an id of the pattern B1-{slug} as "…" in the section …`
- [ ] T036 [P] [US2] Write `testdata/scripts/req-agt-005-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-AGT-005: on the example with `crlf` and `bom` on `docs/capabilities/CAP-reminders.md` before the first commit, `context docs/capabilities/CAP-reminders.md --date 2027-01-01 --format json` gives `"id": "REQ-REM-003"`

### Implementation for User Story 2

- [ ] T037 [US2] Write the immutability of a listed document in `internal/athand/immutable.go`, tagged `// bondstone: REQ-AGT-004` (research R8, data-model.md `athand.Immutable.Status`, `athand.Immutable.Fields`, `athand.Immutable.Supersede`): with a base, the status of the document's version in the base graph, none when the base lacks it; without, its status in the working tree; immutable when its type has the trait `immutable` and the status is one of the trait's; `Fields` the trait's fields with `status` first; `Supersede` whether the type is supersedable; never an item. Call it from `Nodes` (depends on T021)
- [ ] T038 [US2] Write `athand.NextIDs` in `internal/athand/next.go`, tagged `// bondstone: REQ-AGT-005` (research R9, data-model.md `athand.Next`): one entry per item type whose `item-of` is the document's type, in the order the model declares them; the id from `editing.NextID`, called and not edited, with a graph whose `ByID` and `Known` hold the ids of the working tree and, with a base, of the base graph; `HasID` false and the pattern with `{document.<field>}` filled in when the pattern needs `{slug}` or a field of the item; `Section`; `Heading` with `{id}` filled in, or left when there is no id, and `{title}` left. Call it from `Nodes` for every listed document (depends on T021, T029)
- [ ] T039 [US2] Turn `Immutable` and `Next` into `diag.ContextImmutable` and `diag.ContextNext` in `runContext` (wiring), and run `go test ./internal/athand/...` and `go test ./cmd/bondstone -run 'TestScripts/req-agt-00[45]-'`: all pass but T031 and T033, which wait for US4 (depends on T037, T038)

**Checkpoint**: `context` says which listed decisions may no longer be edited and gives every next id, so that none is invented.

---

## Phase 5: User Story 3 - Say what each diff rule will ask of the change (Priority: P3)

**Goal**: For each diff rule in use that a change of the files at hand sets off, `context` gives its severity, the files that set it off, its requirement, and the nodes it will ask to change, each with the rule's hint, judged through the code of the check as if each file changed throughout, without what a waiver drops and without reading a trailer.

**Independent Test**: The scripts of REQ-AGT-006, *The reminder code as text* of REQ-AGT-008, and the unit tests of `history.AtHand` and `rules.Asks`, pass.

### Tests for User Story 3

- [ ] T040 [P] [US3] Write unit tests in `internal/history/athand_test.go` for `AtHand` without a base (research R6, data-model.md `history.AtHand`): `Files` exactly the files given with their kinds; `KindOf` of each document node at hand as its file, `""` for every other node; `BaseGraph` empty and `Base(n)` nil for every node; with a real change, `BaseRepo`, `BaseGraph`, `Base(n)` and `Head(n)` those of the real change
- [ ] T041 [P] [US3] Write unit tests in `internal/rules/asks_test.go` for `Asks` (research R6, R7, data-model.md `rules.Ask`, `rules.AskedNode`): with `whole`, a modified code file traces every tag it holds, not only those of changed lines; `traced` lists the traced documents its selector matches in the order of their paths, changed or not; `linked` lists every node named under its link by a changed node that `select` matches, in the order of first naming; `changed`, `exists` and `any` give only `Whole`; a node named by two requirements of a rule is listed once; a rule that the files do not set off, or whose severity is `ignore`, gives no `Ask`; a code file that does not exist sets off `{code: true}` when it is in the set given
- [ ] T042 [P] [US3] Write `testdata/scripts/req-agt-006-the-reminder-code-asks-for-its-capability.txtar` for *The reminder code asks for its capability* of REQ-AGT-006: on the example, `context src/reminders.py --date 2027-01-01 --format json`; `rules` holds exactly one entry, `profile/specs-updated`, with `"severity": "warn"`, `"files": ["src/reminders.py"]`, `"require": {"traced": {"role": "living-spec"}}`, `"hint": null` and `nodes` `[{"id": "CAP-reminders", "changed": null, "hint": "Code tagged for CAP-reminders changed. …"}]`, the hint as the example's profile fills it in
- [ ] T043 [P] [US3] Write `testdata/scripts/req-agt-006-a-whole-file-traces-every-tag.txtar` for *A whole file traces every tag* of REQ-AGT-006: the pack `capability`, `CAP-a` with `REQ-A-001`, `CAP-b` with `REQ-B-001`, `src/a.py` with one tag for each, and the profile rule `traced` (`kind: diff`, `on: {code: true}`, `require: {traced: {type: capability}}`, a hint); `context src/a.py --format json` gives `profile/traced` the nodes `CAP-a` and `CAP-b`
- [ ] T044 [P] [US3] Write `testdata/scripts/req-agt-006-rules-that-the-files-do-not-set-off.txtar` for *Rules that the files do not set off* of REQ-AGT-006: the packs `adr` and `capability`, `src/a.py` committed, and the three profile rules of the scenario with hints; `context src/a.py --format json` gives `"rules": []`; `context src/new.py --format json` gives one rule, the second, with its change-wide `hint` and `"nodes": []`
- [ ] T045 [P] [US3] Write `testdata/scripts/req-agt-006-a-rule-set-off-by-a-document.txtar` for *A rule set off by a document* of REQ-AGT-006: `extends: [starter-cli@^1.0]`, the library installed and pinned, an active `CAP-habits` with `REQ-HAB-002`, and a fixed `BUG-001` (`docs/bugs/BUG-001-x.md`) that delivers it, views generated; `context docs/bugs/BUG-001-x.md --format json` gives `bug-capability/scenario-added` naming `CAP-habits`, and no `starter-cli/change-recorded` (`! stdout`)
- [ ] T046 [P] [US3] Write `testdata/scripts/req-agt-006-a-waiver.txtar` for *A waiver* of REQ-AGT-006: the repository of T043 with a profile waiver of `profile/traced` on `CAP-b` until 2027-06-30 with a reason; `context src/a.py --date 2027-06-30 --format json` names only `CAP-a`, and with `--date 2027-07-01` `CAP-a` and `CAP-b`; neither run reports `waiver.unused` or `waiver.expired`

### Implementation for User Story 3

- [ ] T047 [US3] Write `history.AtHand` in the new file `internal/history/athand.go`, tagged `// bondstone: REQ-AGT-006` (research R6, data-model.md `history.AtHand`): a `*Change` holding exactly the files given with their kinds and, as changed nodes, the nodes given; with a real change, its `BaseRepo`, `BaseGraph` and matching; without, an empty base graph and a nil `BaseRepo`. Edit no other file of `internal/history/` (depends on T040)
- [ ] T048 [US3] Give the evaluator of `internal/rules/select.go` the setting `whole`, and under it let `touched` in `internal/rules/diff.go` give every tag of a modified file, from `code.AllCovering` of its working-tree version, through a function of its own tagged `// bondstone: REQ-AGT-006` that `touched` calls; the tag `REQ-RUL-029` on `touched` stays, and without `whole` nothing changes (research R6, ADR-062, data-model.md `rules`). `go test ./internal/rules/...` passes as before (depends on T041)
- [ ] T049 [US3] Write `rules.Asks` in `internal/rules/asks.go`, tagged `// bondstone: REQ-AGT-006` (research R7, data-model.md `rules.Ask`, `rules.AskedNode`): every diff rule in use whose severity is not `ignore`, in the order of `m.RuleNames()`, kept when `setOff` gives files; for `traced` and `linked`, every node they name, changed or not, each with the diagnostic a violation would give, from `diagnostic(rule, ofNode(…))`, so that its hint is filled in as REQ-RUL-018 says; for `changed`, `exists` and `any`, `Whole` from `onChange(…)`; a node named twice listed once; `codeNow` preset with the code set given and `codeThen` with `code.Files` of the base, empty without one; `whole` set. Read no trailer (depends on T047, T048)
- [ ] T050 [US3] In `internal/cli/context.go`, judge what the rules ask in a function of its own tagged `// bondstone: REQ-AGT-006` (research R7): build the change of the files at hand with `history.AtHand`, the document node of each document at hand changed as its file, and the code set of `athand.Files`; run `rules.Asks`; pass each node's diagnostic and each `Whole` through `gate.Apply` at the date of the run, without the graph's ids, so that the effective severity applies and a waiver in force drops a node or the change-wide entry, and report no waiver diagnostic; leave out a rule with nothing left. Turn what is left into `diag.ContextRule` and `diag.ContextRuleNode`, `require` as `explain` writes it (wiring) (depends on T049)
- [ ] T051 [US3] Run `go test ./internal/history/... ./internal/rules/...` and `go test ./cmd/bondstone -run 'TestScripts/req-agt-00[68]-'`: all pass; then `go test ./...` passes but T031 and T033 (depends on T050)

**Checkpoint**: Before an edit, `context` says which documents the diff rules will ask to change, with the hints the check would give.

---

## Phase 6: User Story 4 - Give the context of a change since a base (Priority: P4)

**Goal**: With `--base` and no files, the files at hand are those the change touched since the base, found and read as `check --base` does; each node says whether it changed already; immutability and the next id are judged against the base.

**Independent Test**: The scripts of REQ-AGT-007, and T031 and T033 of US2, pass.

### Tests for User Story 4

- [ ] T052 [P] [US4] Write `testdata/scripts/req-agt-007-the-files-of-the-change.txtar` for *The files of the change* of REQ-AGT-007: on the example committed on `main`, on `work` a line added inside the function below the tag of `REQ-REM-002` in `src/reminders.py` and `src/snooze.py` added, from files of the archive outside the repository, not committed; `rev BASE main`; `context --base=main --date 2027-01-01 --format json` gives `"base": {"commit": "$BASE"}` (through `expand` of a fragment, or `stdout` with the variable), `files` `src/reminders.py` `"modified"` and `src/snooze.py` `"added"`, and `profile/specs-updated` naming `CAP-reminders` with `"changed": false`; after `CAP-reminders` is edited too, from a file of the archive, `"changed": true`; the text names `Compared with main at $BASE.`
- [ ] T053 [P] [US4] Write `testdata/scripts/req-agt-007-only-line-endings-changed.txtar` for *Only line endings changed* of REQ-AGT-007: on the example committed on `main`, on `work` `crlf` and `bom` on `docs/capabilities/CAP-habits.md`, committed; `context --base=main --date 2027-01-01 --format json` gives `"files": []`, `"nodes": []`, `"rules": []`; without `--format json`, the lines `Compared with main at <commit>.` and `The change touches no file since the base.` only
- [ ] T054 [P] [US4] Write `testdata/scripts/req-agt-007-no-base-to-compare-with.txtar` for *No base to compare with* of REQ-AGT-007: the pack `adr`, `target: main`, one commit on `main`, no remote; `context --base` writes on standard error what `check --base` writes there, both run in the script and their standard error compared with `cmp`, exit status 3

### Implementation for User Story 4

- [ ] T055 [US4] In `internal/cli/context.go`, read the base in a function of its own tagged `// bondstone: REQ-AGT-007` (research R2, R5, contracts/context.md *Order of work* 4, 6): with `--base`, `repo.FindBase` before the step of the configuration, so that an environment error ends the run with exit status 3 even when the configuration is wrong (REQ-OUT-004); after it, `readBase` and `history.Changes`, called and not edited, every diagnostic dropped, the base closed when the run ends; without files, `Input.Paths` from `Change.Files`, and `NoChange` when it is empty; `Report.Base` set as `check --base` sets it. Pass the base graph to `NextIDs` and to the immutability of T037, and the real change to `history.AtHand` (depends on T050)
- [ ] T056 [US4] In `internal/athand/files.go`, give a file at hand its kind against a base in a function of its own tagged `// bondstone: REQ-AGT-007` (research R5, data-model.md `athand.File.Change`): `added` when the base commit does not have it, `deleted` when the working tree no longer does, `modified` otherwise; a deleted file's document from the base graph, its code by `code.Files` of the base, its tags from its version at the base. In `internal/athand/nodes.go`, give each node `Changed` in a function of its own tagged `// bondstone: REQ-AGT-007`: `Change.KindOf(n) != ""` for a node of the working tree, `true` for a node of the base that the change deleted, listed from the base graph with its file there, and nil without a base; and in `runContext`, the same for each node a rule names (wiring) (depends on T055)
- [ ] T057 [US4] Run `go test ./internal/athand/... ./internal/cli/...` and `go test ./cmd/bondstone -run 'TestScripts/req-agt-'`: all pass, T031 and T033 included; then `go test ./...` passes (depends on T056)

**Checkpoint**: In the middle of a change, `context --base` says what the change touched, what changed already and what is still asked.

---

## Phase 7: User Story 5 - Explain how a node of a type is written (Priority: P5)

**Goal**: `bondstone explain <type>` says whether a node of the type is scaffolded with `bondstone new` and with which keys, added by hand as a heading with the id that `context` gives and which keys its field block holds, or written by another tool; and `context` is a command that fixes may name.

**Independent Test**: The scripts of REQ-RUL-035 and the three rewritten scripts of REQ-RUL-018, REQ-RUL-020 and REQ-CFG-022 pass.

### Tests for User Story 5

- [ ] T058 [P] [US5] Write the five scripts of REQ-RUL-035, each line and object as contracts/explain.md writes them: `testdata/scripts/req-rul-035-a-document-type.txtar` for *A document type* (`extends: [starter-cli@^1.0]`, installed and pinned; `explain capability --format json` with `"written": {"by": "new", "set": ["code"], "keys": null, "tool": null}`, `explain adr --format json` with `"set": []`, and the text line of `explain capability` of the scenario); `req-rul-035-an-item-type.txtar` for *An item type* (the same repository; `explain requirement` holds the line of the scenario, and its JSON `"written": {"by": "hand", "set": null, "keys": ["status"], "tool": null}`); `req-rul-035-the-fields-and-links-of-an-item.txtar` for *The fields and links of an item* (a pack of the script's own with `plan` and its item type `task`, a lifecycle without a default, the field `effort` and the link `blocks` to `task`; `"keys": ["status", "effort", "blocks"]`, and the text says that an item without status is reported); `req-rul-035-a-link-that-a-new-document-needs.txtar` for *A link that a new document needs* (a pack of the script's own with `note` and a link `about` to `adr` with `min: 1`, beside the pack `adr`; `"set": ["about"]`); `req-rul-035-the-type-of-an-adapter.txtar` for *The type of an adapter* (`adapters: [speckit@^1.0]` too; `"written": {"by": "tool", "set": null, "keys": null, "tool": "spec-kit"}` and the text line of the scenario)
- [ ] T059 [P] [US5] Rewrite the three scripts whose scenario changed, after their new text: `testdata/scripts/req-rul-018-a-fix-for-a-command-that-does-not-exist-yet.txtar` (a profile rule with `fix: bondstone graph`, `hint: Export the graph and look for {node} in it.` and `require: {field: date}`, and a decision without a date; `check --format json` gives the violation `"fix": null` and the hint with the node filled in, exit status 1); `req-rul-020-a-fix-that-this-engine-does-not-offer.txtar` (the rule `read-first` with `fix: bondstone graph`; `explain profile/read-first` writes `Fix: bondstone graph (not offered: this engine has no command graph)`, and its JSON `"fix": "bondstone graph"` and `"fix-offered": false`); `req-cfg-022-fixes-for-commands-that-come-later.txtar` (rules with `fix: bondstone graph`, `fix: bondstone init` and `fix: bondstone report`; `profile check` reports nothing about them, exit status 0)

### Implementation for User Story 5

- [ ] T060 [US5] Write `writtenOf(m, t)` in `internal/cli/explain.go`, tagged `// bondstone: REQ-RUL-035` (research R11, contracts/explain.md, data-model.md `diag.ExplainPart.Written`): `new` with `set` the required fields without a `default`, then the links from the type with `min` of 1 or more, in their order of declaration, for a document type of a pack; `hand` with `keys` `status` when the type has a lifecycle, then its fields, then its links, for an item type, with the statuses allowed for new ones and the default or the report of a missing status; `tool` with the adapter's tool for the type of an adapter; and the line `Written: …` of contracts/explain.md. Call it from `explainType` (tagged `REQ-RUL-021`, whose tag stays) to put the line after `Place:` or `Item of:`; write the object `written` after `section` and `heading` and before `fields` in `internal/diag/json.go`, in a function of its own tagged `// bondstone: REQ-RUL-035`. Then find the scripts of earlier builds whose expected output of `explain <type>` changes only by `Written:` or `written`, such as the `want.json` of explain scripts of REQ-RUL-021, and add those to their expected output, never changing a scenario (depends on T058)
- [ ] T061 [US5] In `internal/config/commands.go`, mark `context` built, so that a fix that names it is offered and `explain` no longer says it is not (research R12). Wiring, no tag; `fixOf` and the explanation of a fix, tagged `REQ-RUL-018` and `REQ-RUL-020`, and the reading of `fix`, tagged `REQ-CFG-022`, change in nothing (depends on T057, T059)
- [ ] T062 [US5] Run `go test ./internal/cli/... ./internal/config/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-rul-0(18|20|21|35)|req-cfg-022)-'`: all pass; then `go test ./...` passes (depends on T060, T061)

**Checkpoint**: An agent reads from `explain` how a node of any type is written, and a fix of `context` is offered.

---

## Phase 8: User Story 6 - Ship one general skill (Priority: P6)

**Goal**: One skill, `skill/bondstone/SKILL.md`, tells an agent in which order to use the commands and what never to do without the user, names no method or rule of any repository, and this repository's sessions read the same text.

**Independent Test**: `go test ./cmd/bondstone -run TestSkill` passes.

### Tests for User Story 6

- [ ] T063 [P] [US6] Write `TestSkill` in `cmd/bondstone/repository_test.go` for *The steps* and *Only commands that exist* of REQ-AGT-011 (research R13): the frontmatter of `skill/bondstone/SKILL.md` holds `name: bondstone` and a `description` that is not empty; the body names `bondstone context`, `bondstone new`, `bondstone status`, `bondstone supersede`, `bondstone gen`, `bondstone check --base` and `bondstone explain` in this order of first mention; every `bondstone <command>` in it, `profile check` and `pack test` read as two words, is in `cli.Commands`, and none is `init`, `baseline`, `graph` or `report`
- [ ] T064 [P] [US6] Write `TestSkillNamesNoMethod` in `cmd/bondstone/repository_test.go` for *No name of the library* of REQ-AGT-012 (research R13): the words of every code span and code block of the skill, split at characters other than letters, digits, `-`, `.` and `/`; the names of every pack, bridge, adapter and preset of `library/`, and of the types, links and rules their manifests declare, short and full (`<component>/<name>`), read from the manifests as plain YAML; the ids of `diag`'s list of built-in checks; and the id pattern of each type of the library turned into a regular expression, `{n:K}` and `{n}` as digits, `{slug}` and other placeholders as `[a-z0-9-]+` or the field's text; no word is any of those names or matches any of those patterns
- [ ] T065 [P] [US6] Write `TestSkillOfThisRepository` in `cmd/bondstone/repository_test.go` for *This repository* of REQ-AGT-013: `.claude/skills/bondstone/SKILL.md` and `skill/bondstone/SKILL.md` read with every line ending as LF and without a byte-order mark have the same text. Tag the three tests `// bondstone: REQ-AGT-011`, `// bondstone: REQ-AGT-012` and `// bondstone: REQ-AGT-013`, each on the line above its function, as AGENTS.md allows for requirements without code of their own

### Implementation for User Story 6

- [ ] T066 [US6] Write `skill/bondstone/SKILL.md` (research R13, REQ-AGT-011, REQ-AGT-012): a frontmatter with `name: bondstone` and a `description` that says to use it whenever code or documents of a repository with `.bondstone/profile.yaml` are edited; then the steps of REQ-AGT-011, in its order: run `bondstone context` on the files before editing them; create a document with `bondstone new` and fill in its placeholders, and add an item by hand as a heading with the id that `bondstone context` gives; change a status with `bondstone status`, and replace a document that may no longer be edited with `bondstone supersede`; write links as ids, never as paths; tag the code that implements a node, and update that node's document when the code changes; after editing documents by hand, run `bondstone gen`, and never edit a generated file; before finishing, run `bondstone check --base` and fix every error, running the fix when one is offered and `bondstone explain` for a rule or a type that is unclear; and what never to do without the user: weaken the configuration by a severity or a waiver, create or extend the known violations (removing fixed ones is allowed), move a pin, add an exemption to a commit. Name no command that comes later, and in code spans and blocks no component, type, link, rule, built-in check or id (depends on T063, T064)
- [ ] T067 [US6] Install the general skill in this repository, so that the sessions of the next builds use it: copy `skill/bondstone/SKILL.md` byte for byte to `.claude/skills/bondstone/SKILL.md`, and run `go test ./cmd/bondstone -run TestSkill`: all three pass (depends on T065, T066)

**Checkpoint**: Every session of this repository, and any agent given the skill, knows in which order to use the commands.

---

## Phase 9: User Story 7 - An agent adds a feature to the example (Priority: P7)

**Goal**: Scenario 4 of section 17: an agent that reads only machine output, runs only the fixes offered and invents no id adds "snooze a reminder" to the example in a change that passes the check against its base.

**Independent Test**: `go test ./cmd/bondstone -run 'TestScripts/acceptance-'` passes, acceptance 4 and scenarios 1 to 6 on the example included.

### Acceptance for User Story 7

- [ ] T068 [US7] Write `testdata/scripts/acceptance-4-snooze.txtar` for *An agent adds a feature* of REQ-AGT-014 and scenario 4 of section 17, `# Acceptance: 4. An agent adds a feature` and `# On the example: snooze`, on the example committed on `main`, with `git checkout -q -b work`, giving `--date 2027-01-01` to every command that takes it, as the scenario of REQ-AGT-014 lists its steps: `context src/reminders.py --format json`, asserting `REQ-REM-001`, `REQ-REM-002`, `CAP-reminders`, `ADR-003` with `immutable`, `"id": "REQ-REM-003"` in the `next` of `CAP-reminders` and `profile/specs-updated` naming `CAP-reminders`; `new adr "Snooze reminders with a delayed notification" --owner sam --format json`, asserting `"id": "ADR-004"` and its `file`, then that file replaced by one of the archive whose placeholders are filled in; `CAP-reminders` replaced by one of the archive that adds the heading `### REQ-REM-003: Snooze a reminder` as `next` gave it, `status: planned`, a SHALL sentence, a scenario, and `ADR-004` under `constrained-by`; `src/reminders.py` replaced by one of the archive with a function tagged `# bondstone: REQ-REM-003`; `status REQ-REM-003 active`, exit status 0; `check --base=main --format json` compared with `want-first.json` (after `rev BASE main` and `expand`), each `fix` of it asserted and run with `exec`, word for word; and the last `check --base=main --format json` compared with `want.json`, no diagnostic, exit status 0. The agent writes no place, status or view by hand but the heading and `status: planned`. Where a rule of the library reports more than the scenario allows, find whether the engine misreads a requirement and fix the engine; where only a change of the example would make it pass, see T069; where only a component of `library/` would, stop and bring it to the user (depends on T057, T062)
- [ ] T069 [US7] Complete the example where scenario 4 needs more, and only there: a document of `example/docs/` that the scenario's steps need, such as a link or a section that a rule asks of `CAP-reminders` once it holds a planned requirement, written as the example's other documents are and followed by `bondstone gen` on a copy of the example, copied back; never a severity, a waiver, a `not-documents` entry or a pin. Then check that every script on the example (`grep -l 'source example' testdata/scripts/*`) gives `--date 2027-01-01` to every command that takes it, adding it where one does not, and run `go test ./cmd/bondstone -run 'TestScripts/(acceptance-[1-6]-|req-vew-013-the-example-is-clean|req-agt-)'` and `go test ./cmd/bondstone -run 'TestPinsOfThisRepository'`: all pass (depends on T068)
- [ ] T070 [US7] Tag `athand.NextIDs` with REQ-AGT-014 beside REQ-AGT-005, `// bondstone: REQ-AGT-005, REQ-AGT-014`, as the plan says; it has no code of its own (depends on T038, T069)

**Checkpoint**: Scenario 4 holds: the engine's machine output is enough for an agent to add a feature without an invented id or a hand-written view.

---

## Phase 10: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: say before an edit what files concern with `bondstone context`, give the id of the next item, say what each diff rule will ask, and say with `bondstone explain <type>` how a node is written.

- [ ] T071 Run `go test ./...`: every test passes, the scripts of earlier builds included. Where one fails because the hint of an unknown command lists `context` (T002), a fix of `context` is now offered (T061) or `explain <type>` writes `Written:` (T060), change its expected output, never its scenario; for anything else, find whether the engine misreads a requirement and fix it, or bring it to the user (depends on T070)
- [ ] T072 [P] Move what the engine can do from now on from the full profile to the active one: the full profile of section 16.3 of `docs/design.md` has been the active one since build adapter, and `context` reads no key of its own, so no key moves. Add to the comment at the top of `.bondstone/profile.yaml` that `bondstone context` says, before an edit, what the files at hand concern and what the diff rules of this profile will ask, reading this configuration as `bondstone check` does and changing nothing. Change no severity, waiver or `not-documents` entry
- [ ] T073 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*`, as it does; run it and `go test ./cmd/bondstone -run TestFixturesOfTheLibrary`, and see none failing and none that cannot run. Where a fixture fails because this build's checks changed what it reports, such as a fix of `context` now offered, fix its files, never a manifest or a template, so that no pin moves; where only a change of a manifest, a template or a view would make it pass, stop and bring the failure to the user, and only with the user's agreement does the component change and get installed and pinned again here and in `example/` as AGENTS.md says. In the header comment of `scripts/verify.sh`, keep the list of fixtures that it cannot run, or that there is none, true (depends on T071)
- [ ] T074 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Build and run* adds `"$p/bin/bondstone" context <file>...` and `context --base=bondstone-v01`, saying in a few words that it lists what to read before editing and what the diff rules will ask, and only reads; *Tests* names the unit tests of `internal/athand`, `history.AtHand` and `rules.Asks`, says that `TestScripts` runs `context` again as JSON for *Every diagnostic has a hint*, and names `TestSkill`, `TestSkillNamesNoMethod` and `TestSkillOfThisRepository` among the Go tests of scenarios that no repository of its own can hold; *Tag text* says that REQ-AGT-011 to REQ-AGT-013 are tagged on those three tests and REQ-AGT-014 with REQ-AGT-005 on `athand.NextIDs`; *git* adds `repo.Ignored` for a file at hand that does not exist yet, beside its use for views; and a line saying that `.claude/skills/bondstone/SKILL.md` is a copy of `skill/bondstone/SKILL.md`, copied again after every change of the skill, which `TestSkillOfThisRepository` holds.
  - `docs/format.md`, wherever it speaks of `context`, of the next id of an item, or of `explain` for a type: as the engine does it now.
  - `example/README.md`, if it says that `context` comes later, or names what scenario 4 changed in T069.
  - `specs/012-agents/quickstart.md`, where a count, a message or an output differs from what the engine writes.
- [ ] T075 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, `context` among them, and `explain <type>`'s line `Written:`:
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening: `bondstone context` exists among the commands; it lists, before an edit, the documents among the files, the nodes their tags name, the documents of those items and every node one link away, marks a document that may no longer be edited and says how it is replaced, gives the id and heading of the next item of every listed document, and says what each diff rule will ask of a change of those files; with `--base`, the same for the files of the change; it only reads and fails nothing. `bondstone explain <type>` says how a node of the type is written.
    - *Steps*: *What to read before editing* says `bondstone context <files>`, which exists, with `--base` in the middle of a change, and nothing by hand; *Add an item* stays by hand, its heading with the id and the heading that `next` of `bondstone context --format json` gives, never worked out; *What a type or a rule asks* adds that `explain <type>` says how its nodes are written.
    - *Check*: run `bondstone context` before editing, so that what the diff rules ask is known before the check reports it; the comparison by hand without a base names `bondstone context` for what to read.
  - In `companion/spec-kit/extension/commands/`: `speckit.bondstone.design.md` finds out what is there with `bondstone context` on the files that the behaviour concerns, and adds requirements with the ids its `next` gives; `speckit.bondstone.decide.md` reads with `bondstone context` the documents a decision concerns before recording it, and replaces an immutable one with `bondstone supersede` as `context` says; `speckit.bondstone.bug.md` runs `bondstone context` on the code of the bug before fixing it, so that the requirements to sharpen are listed; `speckit.bondstone.cli.md` runs `bondstone context` on the reference and the code of the command; `speckit.bondstone.finish.md` runs `bondstone context --base` to see what each diff rule still asks before the check. Change nothing else.
  - In `companion/spec-kit/preset/commands/speckit.tasks.md` and `companion/spec-kit/preset/templates/tasks-documents.md`, where a requirement is added or its code tagged: the id from `bondstone context`; change nothing else.
- [ ] T076 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T075 wrote, so that finish uses them when this build ends, and that `.claude/skills/bondstone/SKILL.md` is still the copy of T067 (depends on T075)
- [ ] T077 Run `bondstone gen` at the root and on a copy of the example after T072–T076, since documents changed, and copy back and commit what it writes (depends on T074, T076)
- [ ] T078 [P] Check that `.github/workflows/ci.yml` runs `go test ./...` on Linux, macOS and Windows and on Linux with git 2.25, so that the scripts of CRLF, byte-order marks and Latin-1 run on each and the line of T012 under `[windows]` runs on Windows, as the Done When of spec.md asks; change nothing if it does, and say what is missing otherwise
- [ ] T079 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01` and `bondstone check` at the root, and the check of the example as `scripts/verify.sh` runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, by an offered fix, or by running `bondstone gen`, until both report no error and no warning, every feature of `specs/` included, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, CAP-agents a draft, CMD-context planned, and this feature, implemented and in no release. A `starter/living-specs-updated` or `starter-cli/references-updated` on a capability or a command that this build does not modify means a region tagged for it was edited: undo that edit, or bring it to the user. Never add a severity, `ignore`, a waiver, a trailer the user has not agreed to or a `not-documents` entry, and never run `bondstone update`, to make the check pass: ask the user instead (depends on T072, T073, T077)
- [ ] T080 Run the tests, the commands and the expectations of `specs/012-agents/quickstart.md`, then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T079 leaves to the Documents phase and finish; the working tree holds no file that the runs wrote (depends on T072–T079)

---

## Phase 11: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release. Every decision under `decided-by` is accepted already, ADR-061, ADR-062 and ADR-063 included, so finish has none to accept.

The implementing tasks above tagged the code of every requirement; T065 tagged REQ-AGT-011 to REQ-AGT-013 on their Go tests, and T070 REQ-AGT-014 with REQ-AGT-005. Statuses move with `bondstone status <id> <status>`, from a binary built and installed into a scratch prefix as AGENTS.md says, with `-C` at the root of this repository: `draft` to `active` for CAP-agents first, since an active requirement belongs to an active capability, then `planned` to `active` for each requirement, and `planned` to `experimental` for CMD-context. It writes the views each step makes stale; run `bondstone gen` only where the check offers it. Where `bondstone status` refuses, it lists the errors the step would add: fix those, or reopen the task that implements the node, never edit the status by hand to get past it. After each activation, `bondstone check --base=bondstone-v01` reports no `code.uncovered` and no `history.step` for the node; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened. The capabilities say what they promise in their own words, citing no section, principle or decision number of `docs/design.md` or `docs/format.md`.

- [ ] T081 Update CAP-agents in `docs/capabilities/CAP-agents.md` so that it says what was built: correct in place every requirement and scenario of REQ-AGT-001 to REQ-AGT-014 whose wording the implementation showed to be wrong or unclear, such as a line, a count, an order, a JSON key or a step of the agent of REQ-AGT-014
- [ ] T082 Update CAP-rules in `docs/capabilities/CAP-rules.md` so that it says what was built: REQ-RUL-035 and its scenarios as their scripts run, with the sentences of `Written:`; REQ-RUL-018 and REQ-RUL-020 and their changed scenarios as their scripts now run
- [ ] T083 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: *Every diagnostic has a hint* of REQ-OUT-005 with CAP-agents, and `context` among the commands that run again as JSON
- [ ] T084 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-022 and *Fixes for commands that come later* as its script now runs
- [ ] T085 Update the reference `docs/cli/CMD-context.md` to match the code: its synopsis, options, exit statuses, the refusals and the hint of a command line that cannot be parsed, the text and JSON output with their lines and keys in order, and its examples as `context` writes them on the example; move CMD-context from `planned` to `experimental` with `bondstone status CMD-context experimental`
- [ ] T086 Update the reference `docs/cli/CMD-explain.md` to match the code: the line `Written:` and the object `written` of a type, its examples as `explain` writes them, and the example of a fix that is not offered with `graph` in place of `context`. CMD-explain is `experimental` already and stays so
- [ ] T087 Activate CAP-agents in `docs/capabilities/CAP-agents.md`, from `draft` to `active`, with `bondstone status CAP-agents active`, before its requirements, since an active requirement belongs to an active capability (depends on T081)
- [ ] T088 Activate REQ-AGT-001 with `bondstone status REQ-AGT-001 active`; T021 tagged its code (depends on T087)
- [ ] T089 Activate REQ-AGT-002; T020 and T022 tagged its code
- [ ] T090 Activate REQ-AGT-003; T020 tagged its code
- [ ] T091 Activate REQ-AGT-004; T037 tagged its code
- [ ] T092 Activate REQ-AGT-005; T038 tagged its code
- [ ] T093 Activate REQ-AGT-006; T047, T048, T049 and T050 tagged its code
- [ ] T094 Activate REQ-AGT-007; T055 and T056 tagged its code
- [ ] T095 Activate REQ-AGT-008; T024 tagged its code
- [ ] T096 Activate REQ-AGT-009; T025 tagged its code
- [ ] T097 Activate REQ-AGT-010; T023 tagged its code
- [ ] T098 Activate REQ-AGT-011; T065 tagged it on `TestSkill`
- [ ] T099 Activate REQ-AGT-012; T065 tagged it on `TestSkillNamesNoMethod`
- [ ] T100 Activate REQ-AGT-013; T065 tagged it on `TestSkillOfThisRepository`
- [ ] T101 Activate REQ-AGT-014; T070 tagged it with REQ-AGT-005 on `athand.NextIDs`
- [ ] T102 Activate REQ-RUL-035 in `docs/capabilities/CAP-rules.md` with `bondstone status REQ-RUL-035 active`; T060 tagged its code
- [ ] T103 REQ-RUL-018 in `docs/capabilities/CAP-rules.md` is active already. Check that `fixOf` in `internal/rules/hints.go` carries `bondstone: REQ-RUL-018`, unchanged, and leave its status
- [ ] T104 REQ-RUL-020 in `docs/capabilities/CAP-rules.md` is active already. Check that the explanation of a rule's fix in `internal/cli/explain.go` carries `bondstone: REQ-RUL-020`, unchanged, and leave its status
- [ ] T105 REQ-CFG-022 in `docs/capabilities/CAP-configuration.md` is active already. Check that the reading of a rule's `fix` in `internal/config/` carries `bondstone: REQ-CFG-022`, unchanged, and leave its status
- [ ] T106 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that `internal/diag/checks.go` carries `bondstone: REQ-OUT-005`, unchanged, and that `TestScripts` holds *Every diagnostic has a hint* for `req-agt-` (T027), and leave its status

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story. T002 beside T001; T003 after T002; T004 after T001 and T003.
- **User Stories (Phases 3–9)**: In priority order. US1 first, since every other story fills in its output. US2 needs US1's nodes. US3 needs US1's files and the code set. US4 needs US2 (immutability and next ids at the base) and US3 (the real change for the rules). US5's `explain` (T060) needs only Foundational, but `context` is marked built (T061) only once US1–US4 work. US6 needs `cli.Commands` (T002) only. US7 needs US1–US5 and the editing commands.
- **Polish (Phase 10)**: Depends on every user story. T072, T074 and T078 in parallel; T073 after T071; T075 → T076 → T077; T079 after T072, T073 and T077; T080 last.
- **Documents (Phase 11)**: Depends on Polish. The updates of capabilities and references come first; CAP-agents is activated before its requirements, which then run in order.

### User Story Dependencies

- **US1 (P1)**: After Foundational. T016 passes after US2 and US3.
- **US2 (P2)**: After US1 (T021). T031 and T033 pass after US4.
- **US3 (P3)**: After US1 (T020, T026).
- **US4 (P4)**: After US2 (T037, T038) and US3 (T050).
- **US5 (P5)**: T058–T060 after Foundational; T061 after US4 (T057).
- **US6 (P6)**: After Foundational (T002).
- **US7 (P7)**: After US4 and US5 (T057, T062).

### Within Each User Story

- Tests are written first and fail before the implementation.
- In `internal/athand/`: files before nodes; nodes before immutability and next ids; the base last.
- In `internal/rules/`: the `whole` setting before `Asks`; `history.AtHand` before `Asks`.
- In `internal/diag/`: the writers of every line and key (T024, T025) before the stories that fill them in.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Every test task marked [P] within a story: each is a file of its own.
- In Foundational, `cli.Commands` (T002) beside the data types (T001).
- In US1, the text writer (T024) and the JSON writer (T025) beside each other and beside `athand` (T020, T021).
- In US3, `history.AtHand` (T047) beside the `whole` setting (T048).
- US5's `explain` (T058–T060) and US6 (T063–T067) beside US2–US4, in other files.
- Polish: T072, T074 and T078 beside each other.

---

## Parallel Example: User Story 1

```bash
# Write the unit tests and scripts of User Story 1 together:
Task: "Write unit tests in internal/athand/nodes_test.go"
Task: "Write unit tests in internal/athand/files_test.go"
Task: "Write testdata/scripts/req-agt-001-the-reminder-code-of-the-example.txtar"
Task: "Write testdata/scripts/req-agt-002-paths-that-are-refused.txtar"
Task: "Write testdata/scripts/req-agt-003-crlf-a-byte-order-mark-and-latin-1.txtar"

# Then the implementation, in different files:
Task: "athand.Files in internal/athand/files.go"
Task: "The text of context in internal/diag/report.go"
Task: "The JSON of context in internal/diag/json.go"
```

## Parallel Example: User Story 3

```bash
# Independent parts in different packages:
Task: "history.AtHand in internal/history/athand.go"
Task: "The whole setting of touched in internal/rules/select.go and diff.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: `bondstone context src/reminders.py --date 2027-01-01` on the example lists the seven nodes with their reasons, in text and JSON, and `git status --porcelain` stays empty.

### Incremental Delivery

1. Setup and Foundational: `context` parses and runs.
2. US1: files, nodes and reasons, text and JSON, the configuration step (MVP).
3. US2: immutable documents, next ids.
4. US3: what each diff rule asks.
5. US4: `--base`.
6. US5: `explain <type>` says how a node is written; `context` built.
7. US6: the skill, installed in this repository.
8. US7: acceptance 4 on the example.
9. Polish: the profile's comment, verify.sh, the documents, the companion.
10. Documents: everything active with `bondstone status`, then `/speckit-bondstone-finish`.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to its user story for traceability.
- `context` only reads: no task makes it write a file, a view, the index or an object, read a trailer, or judge a violation.
- Never weaken the configuration to make a check pass, by a severity, a waiver or a trailer the user has not agreed to; never run `bondstone update` without the user; never run `bondstone waive` on this repository or its example without the user. A component of `library/` changes, and is pinned again here and in `example/`, only with the user's agreement.
- Never write or edit a view by hand: the editing commands and `bondstone gen` write them.
- Every test on the example gives `--date 2027-01-01` to every command that takes it, so that none fails once its waiver expires.
- Tag text stays in fixture files under `testdata/` or `fixtures/`, but on the three Go tests of the skill that AGENTS.md will name.
- No git command that git 2.25 lacks; the only new use of an existing one is `repo.Ignored` for a file at hand that does not exist yet.
- Commit after each task or logical group.
