---

description: "Task list for the feature Graph"
---

# Tasks: Graph

**Input**: Design documents from `specs/015-graph/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/output.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`A group, a tag that names nothing and a tag without code` gives `a-group-a-tag-that-names-nothing-and-a-tag-without-code`). A scenario that runs a command "and then" another, "and again" with another format, or "in each" of two copies, is one script. A scenario that names "the repository of" another scenario writes that repository again in its own archive, so that every script runs alone.

**The repository of *Nodes as data***, which 25 of the 26 new scripts write, is the one that REQ-GRA-001 gives: the library of this repository installed (`engine` and `library`), a profile with `packs: [adr@^1.0, capability@^1.0]`, `bridges: [adr-capability@^1.0]` and `code: {include: ["src/**"]}`, pins that `bondstone update` wrote (`exec bondstone update` before the first commit), `ADR-001` *Use Firebase* (superseded) in `docs/adr/ADR-001-use-firebase.md`, `ADR-002` *Store habits locally* (accepted, owner `sam`, date 2026-02-01, supersedes `ADR-001`) in `docs/adr/ADR-002-store-habits-locally.md`, `CAP-habits` *Habit tracking* (active, owner `sam`, `code: HAB`, constrained by `ADR-002`) in `docs/capabilities/CAP-habits.md`, with `REQ-HAB-001` *Create a habit*, which writes no status, under a heading on line 15, and `REQ-HAB-002` *Log a completion*, planned, under a heading on line 21, and `src/habits.py`, whose line 1 is `# bondstone: REQ-HAB-001` and whose lines 2 and 3 are a function. Each script runs `exec bondstone gen` before it commits, as AGENTS.md asks of a repository whose components have views. Where a scenario gives whole JSON objects, the script asserts them with `stdout` on the exact text that the JSON writer gives, or compares with a `want.json` of its archive; where it says "writes exactly", it compares with `cmp` against a file of its archive. CRLF and a byte-order mark are made with the harness's `crlf` and `bom`, Latin-1 with `latin1`. Under `[windows]`, *Every platform* of REQ-GRA-009 also runs with `-C` and `\` between folders.

**The active requirements this build changes** are REQ-OUT-005, REQ-CFG-022, REQ-RUL-018, REQ-RUL-020 and REQ-AGT-011. The design commit f0d3b88 changed three scenarios, whose scripts are rewritten after their new text, all with `init` in place of `graph`: *Fixes for commands that come later* of REQ-CFG-022, *A fix for a command that does not exist yet* of REQ-RUL-018 and *A fix that this engine does not offer* of REQ-RUL-020 (T003 to T005). *Only commands that exist* of REQ-AGT-011 is held by `TestSkill`, which counts only `init` as a command that comes later (T006). *Every diagnostic has a hint* of REQ-OUT-005 now names CAP-graph: `hintedScripts` gains `req-gra-` and `checkHints` runs `graph` again with `--format json` (T007). Every other scenario of these five requirements is unchanged, and its test, script or Go test, must still pass: the scripts of REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020, `TestRulesOfThisRepository` (*The rules of this repository*), `TestEveryCheckIsExplained` (*Every built-in check is explained*) and `TestSkill` (*The steps*).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and only there, as research.md R11 lists: `runGraph` (`CMD-graph`, `REQ-GRA-008`), `depthOf` and the refusal of ids that name no node (`REQ-GRA-004`), `export.Whole` and the nodes it gives (`REQ-GRA-001`, `REQ-GRA-009`), the links of the export (`REQ-GRA-002`), its regions (`REQ-GRA-003`), `export.Around` (`REQ-GRA-004`), `writeGraph` (`REQ-GRA-005`), `writeGraphJSON` (`REQ-GRA-006`), `WriteMermaid` and the streams of `--format mermaid` (`REQ-GRA-007`). Each is a function of its own with its own tag, so that a later build that wires in more (links between repositories, another format, filtering) adds functions and calls without touching an earlier requirement. The tags that already exist stay where they are: `REQ-OUT-005` in `internal/diag/checks.go`, `REQ-CFG-022` in `internal/config/`, `REQ-RUL-018` in `internal/rules/hints.go`, `REQ-RUL-020` and `CMD-explain` in `internal/cli/explain.go`, `REQ-AGT-011` on `TestSkill`. Code that only wires parts together gets no tag:

- the data types of data-model.md: `diag.GraphPart`, `GraphExport`, `GraphSelect`, `GraphNode`, `GraphLink`, `GraphRegion`, `Report.Graph`, `options.depth`;
- `graphName` in `cli.Commands` and `Main`, the entry of `hints`, declaring `--depth` and taking ids for `graph`, `{"graph", true}` in `config.Commands`, `WriteText` and `WriteJSON` handing a report with `Graph` to the writers, `command` calling the streams of `graph`;
- the tests, their fixtures, and the harness's `hintedScripts` and `checkHints`.

**This repository's own change**: No task edits a line inside a region tagged for a capability that spec.md does not list under `modifies` (CAP-documents, CAP-code, CAP-views, CAP-components, CAP-history, CAP-exemptions, CAP-editing, CAP-adapters, CAP-report, CAP-adoption, CAP-fixtures) or for a command it does not list under `delivers-commands`. The regions that this build may edit outside new files are those of CAP-output (`WriteText` in `internal/diag/report.go`, region `REQ-OUT-001`; `WriteJSON` in `internal/diag/json.go`, region `REQ-OUT-002`; `writesFormat` in `internal/cli/command.go`, region `REQ-OUT-007`), of CAP-configuration (`config.Commands`) and of CAP-agents (`TestSkill`). The functions of other regions are called, not changed: `loadVerified`, `gate.Apply`, `documents.Check`, `code.Files`, `repo.Read`, `code.Marks`, `code.Parse`, `views.Less`, `diag.Object`, `WriteRefusal`, `commandLineError` and `wholeNumber`; nothing in `internal/documents/`, `internal/code/`, `internal/views/`, `internal/text/`, `internal/repo/`, `internal/gate/`, `internal/rules/`, `internal/history/`, `internal/known/`, `internal/athand/`, `internal/editing/`, `internal/tally/` or `internal/sources/`, and nothing in `internal/cli/context.go`, `report.go`, `profilecheck.go` or `check.go`. Should a task need any other such edit, it stops and brings it to the user; only with the user's agreement does it update that document in this change and add it to `modifies` or `delivers-commands` of spec.md, never a severity, a waiver, a known violation or a trailer the user has not agreed to.

**Organization**: One phase per user story of spec.md, then Polish and Documents. The scenarios of REQ-GRA-001 to REQ-GRA-003 read the export as JSON, which US2 writes: their scripts are written in US1, with the unit tests of `export.Whole` that hold the same orders, and pass once US2 is done; each checkpoint says what passes then. The three rewritten scripts and `TestSkill` are foundational, since they pass both before and after `graph` is built, and `TestFixCommandsThatAreBuilt` asks that `config.Commands` marks `graph` built in the same task that the command line learns it (T020).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US6)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, `library/`, whose manifests and templates this build does not change, `example/`, `skill/` and `companion/spec-kit/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The data types of data-model.md, unused yet, and a known starting point. Nothing gets a tag, and no behaviour changes.

- [X] T001 Run `go test ./...` and `scripts/verify.sh bondstone-v01` on the branch before any change, and note what fails, if anything, so that a later failure is told apart from one that was there before
- [X] T002 [P] Create `internal/diag/graph.go` with the types of data-model.md, *`internal/diag`*: `GraphPart` (data-model.md `GraphPart.Export`, `GraphPart.Refused`), `GraphExport` (`GraphExport.Select`, `.Nodes`, `.Links`, `.Regions`), `GraphSelect` (`GraphSelect.IDs`, `.Depth`), `GraphNode` (`GraphNode.ID`, `.Type`, `.Title`, `.Status`, `.File`, `.Document`, `.Line`, `.Roles`, `.Fields`), `GraphLink` (`GraphLink.From`, `.Link`, `.Inverse`, `.To`, `.Short`, `.Broken`) and `GraphRegion` (`GraphRegion.File`, `.Line`, `.Start`, `.End`, `.Nodes`); and add `Graph *GraphPart` to `Report` in `internal/diag/diag.go`. No tag; `go test ./...` passes as before

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The tests that change because `graph` becomes a command are rewritten so that they hold both before and after it is built, and the harness holds *Every diagnostic has a hint* for the scripts of CAP-graph. Nothing that a user sees changes.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T003 [P] Rewrite `testdata/scripts/req-cfg-022-fixes-for-commands-that-come-later.txtar` after the scenario's new text: a rule with `fix: bondstone init`; `bondstone profile check` reports nothing about it, `0 errors, 0 warnings`, exit status 0
- [X] T004 [P] Rewrite `testdata/scripts/req-rul-018-a-fix-for-a-command-that-does-not-exist-yet.txtar` after the scenario's new text: the profile rule `read-first` with `fix: bondstone init`, `hint: Set up the repository with bondstone init, then date {node}.` and `require: {field: date}`, a decision `ADR-001` without a date; `bondstone check --format json` gives the violation of `profile/read-first` with `"hint": "Set up the repository with bondstone init, then date ADR-001."` and `"fix": null`, exit status 1
- [X] T005 [P] Rewrite `testdata/scripts/req-rul-020-a-fix-that-this-engine-does-not-offer.txtar` after the scenario's new text: `fix: bondstone init`; the text gives `Fix: bondstone init (not offered: this engine has no command init)`, the JSON `"fix": "bondstone init"` and `"fix-offered": false`
- [X] T006 [P] In `TestSkill` in `cmd/bondstone/skill_test.go`, keep only `init` among the commands that come later, so that the test holds before `graph` joins `cli.Commands` (T020) and after; correct its comment
- [X] T007 [P] In `cmd/bondstone/script_test.go`, add `req-gra-` to `hintedScripts`, and have `checkHints` run `graph` again with `--format json`, since it writes nothing; correct the comments of `checkHints`, `hintedScripts` and `TestScripts` so that they name `graph` and the export of the graph
- [X] T008 Run `go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|rul-018|rul-020)|TestSkill'` and `go test ./...`: every test passes, as before (depends on T003 to T007)

**Checkpoint**: The three rewritten scripts and `TestSkill` pass, and keep passing once `graph` is built; the harness will hold every script of CAP-graph to *Every diagnostic has a hint*.

---

## Phase 3: User Story 1 - Export the whole graph as an outline (Priority: P1) 🎯 MVP

**Goal**: `bondstone graph` checks the configuration as `profile check` does and stops on an error; otherwise it reads documents, files of other tools and code tags as `check` does, and writes every node, link and code region in a fixed order, as text. It fails on nothing that the graph holds, runs no rule and writes nothing.

**Independent Test**: The scripts of REQ-GRA-005 and REQ-GRA-008 and the unit tests of `export.Whole` and `writeGraph` pass; the scripts of REQ-GRA-001 to REQ-GRA-003, which read JSON, pass after US2 (T026). `TestFixCommandsThatAreBuilt` and the usage test of `internal/cli` pass with `graph` built.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [X] T009 [P] [US1] Unit tests of `export.Whole` in `internal/export/export_test.go`, on repositories made with `internal/testrepo`: nodes in the natural order of ids (`ADR-999` before `ADR-1000`), then by file byte by byte, then by line; a node without an id and a document that cannot be loaded are not exported; for an item, `document` and `line` (data-model.md `GraphNode.Document`, `GraphNode.Line`), `nil` for a document and for an item whose document has no id; `status` `nil` for a type with neither a lifecycle nor a derived status (`GraphNode.Status`); `roles` sorted (`GraphNode.Roles`); `fields` with `owner` first, then the declared fields in the order of the type, a list written as a list (`GraphNode.Fields`); links grouped by the link's full name, a link written short and qualified being one, each target once, in the natural order, `broken` when no node has the id (`GraphLink.Broken`, `GraphLink.Short`); regions in the order of files and lines, the ids of a tag each once in the order written, `start` and `end` `nil` when it covers no code (`GraphRegion.Start`, `GraphRegion.End`, `GraphRegion.Nodes`)
- [X] T010 [P] [US1] Unit tests of `writeGraph` in `internal/diag/graph_test.go`, on hand-made exports: `<id> <title> (<type>, <status>) in <file>`, `(<type>)` without a status, `<file>:<line>` for an item, `  role <role>`, `  <link> <target>` by the short name with ` (no such node)` after a broken target, `  tagged in <file>:<start>-<end>` and `<file>:<start>` for a region of one line, a title with a line break written with a space, a node with an empty title as contracts/output.md says, and the line `Nodes: <n>, links: <m>, code tags: <k>.`
- [X] T011 [P] [US1] Write the scripts of REQ-GRA-001, each on the repository of *Nodes as data* (they pass after T026):
  - `testdata/scripts/req-gra-001-nodes-as-data.txtar`: `graph --format json`; `graph.nodes` holds `ADR-001`, `ADR-002`, `CAP-habits`, `REQ-HAB-001` and `REQ-HAB-002` in this order, `ADR-002`, `CAP-habits` and `REQ-HAB-001` as the scenario gives them; exit status 0
  - `req-gra-001-natural-order.txtar`: with `ADR-999` and `ADR-1000` added; `ADR-999` before `ADR-1000`, both after `ADR-002`
  - `req-gra-001-files-of-other-tools.txtar`: with `adapters: [speckit@^1.0]` and `specs/001-snooze/` holding `spec.md` with `# Feature Specification: Snooze` and a `plan.md`; the node `001-snooze` as the scenario gives it, before `ADR-001`
  - `req-gra-001-a-document-that-cannot-be-loaded.txtar`: with `docs/adr/ADR-003-x.md` without frontmatter; no node has that file, `diagnostics` is empty, exit status 0
  - `req-gra-001-a-wrong-configuration.txtar`: the pack `adr` copied with `source` into `.bondstone/packs/adr/` and given an unknown key; `diagnostics` holds `config.invalid`, `"outcome": "configuration"`, `"graph": null`, exit status 2
  - `req-gra-001-crlf-and-a-byte-order-mark-in-documents.txtar`: the documents with `crlf` and `bom`; `REQ-HAB-001` has `line` 15 and `REQ-HAB-002` `line` 21, the titles and fields as with LF, and `! stdout '\r'` and no byte-order mark in any value
- [X] T012 [P] [US1] Write the scripts of REQ-GRA-002 (they pass after T026): `testdata/scripts/req-gra-002-links-as-data.txtar`, whose `graph.links` is the list that the scenario gives, and `req-gra-002-a-broken-link-stays.txtar`, where `CAP-habits` is constrained by `[ADR-009, ADR-002, ADR-002]`: from `CAP-habits`, `ADR-002` with `"broken": false` and then `ADR-009` with `"broken": true`, each once, `diagnostics` empty, exit status 0
- [X] T013 [P] [US1] Write the scripts of REQ-GRA-003 (they pass after T026): `testdata/scripts/req-gra-003-regions-as-data.txtar`; `req-gra-003-a-group-a-tag-that-names-nothing-and-a-tag-without-code.txtar`, with `src/log.py` as the scenario writes it, and the three regions it gives after that of `src/habits.py`; `req-gra-003-crlf-a-byte-order-mark-and-another-encoding-in-code.txtar`, with `src/habits.py` given `crlf` and `bom`, and `src/names.py` written with `# Größe`, a tag naming `REQ-HAB-002` and code, then given `latin1` and `crlf`; the regions with the lines that the scenario gives
- [X] T014 [P] [US1] Write the scripts of REQ-GRA-005: `testdata/scripts/req-gra-005-the-outline.txtar`, where `bondstone graph` writes exactly the outline of the scenario, compared with `cmp` against `want.txt` of its archive, exit status 0; and `req-gra-005-a-broken-link-and-a-title-over-two-lines.txtar`, the repository of *A broken link stays* with the title of `ADR-002` written `|-` over `Store habits` and `locally`: the lines `  constrained-by ADR-002` and then `  constrained-by ADR-009 (no such node)`, and the line of `ADR-002` starting `ADR-002 Store habits locally (`
- [X] T015 [P] [US1] Write `testdata/scripts/req-gra-008-violations-do-not-fail-it.txtar`: the repository of *Nodes as data* committed with its views, then `ADR-002` without the section Consequences and with a placeholder, `CAP-habits` constrained by `ADR-009` too, a new `src/log.py` whose tag names `REQ-HAB-009`, and every view deleted; `git status --porcelain` saved to a file before and after `bondstone graph`, and compared with `cmp`; `graph` lists every node and link and the region of `src/habits.py`, reports no problem, writes no line with `error`, `warn` or `info`, and ends with exit status 0

### Implementation for User Story 1

- [X] T016 [US1] Create `internal/export/export.go` with `Whole(r *repo.Repo, m *config.Model, g *documents.Graph) *diag.GraphExport`, as data-model.md *`internal/export`* and research.md R7 say: every node of `g` with an id, sorted stably by `views.Less` of its id, then by file byte by byte, then by line; for each, data-model.md `GraphNode.ID`, `.Type` (the type's full name), `.Title`, `.Status`, `.File` (the path from the file set, with `/`), `.Document`, `.Line`, `.Roles` and `.Fields` as its table says. Tag `Whole`, or the function that gives the nodes, `// bondstone: REQ-GRA-001, REQ-GRA-009`: REQ-GRA-009 has no code of its own, since every path and text comes from readers that drop CR and byte-order marks (depends on T002, T009)
- [X] T017 [US1] In `internal/export/export.go`, the links of the export in a function of its own tagged `// bondstone: REQ-GRA-002`: for each node in order, its `LinkUse`s grouped by `Link.QualifiedName()`, each target once and in the natural order, with data-model.md `GraphLink.From`, `.Link`, `.Inverse`, `.To`, `.Short` and `.Broken` (`len(g.ByID[to]) == 0`); `Whole` calls it (depends on T016)
- [X] T018 [US1] In `internal/export/export.go`, the regions of the export in a function of its own tagged `// bondstone: REQ-GRA-003`: the files of `code.Files`, read with `repo.Read` and parsed with `code.Marks` and `code.Parse` as `code.Check` reads them, without its checks; each tag in the order of its line, with data-model.md `GraphRegion.File`, `.Line`, `.Start` and `.End` (both `nil` when the tag covers no code) and `.Nodes` (the text of its ids, each once, in the order written, whether they name a node or not); `Whole` calls it. `go test ./internal/export` passes (depends on T016)
- [X] T019 [US1] In `internal/diag/graph.go`, `writeGraph` tagged `// bondstone: REQ-GRA-005`: the lines of each node, its roles, links and regions that cover code and name it; then the problems of the configuration, warnings included, and no summary line while there is no error; then `Nodes: <n>, links: <m>, code tags: <k>.`. With a wrong configuration, `Graph.Export` is `nil` and the problems and the summary line are written as `profile check` writes them. `WriteText` in `internal/diag/report.go` hands a report with `Graph` set to it at its top, as it does for `Context`, without a tag. `go test ./internal/diag` passes (depends on T002, T010)
- [X] T020 [US1] Wire the command, without tags: `graphName = "graph"` in `cli.Commands` after `explain`, and in `Main`, in `internal/cli/cli.go`; the entry of `hints` in `internal/cli/command.go`, `graph takes ids, --depth <n> with ids, --format text|json|mermaid and -C <dir>.` as CMD-graph gives it; `{"graph", true}` in `config.Commands` in `internal/config/commands.go`; the list of commands in the usage test of `internal/cli/cli_test.go`. `TestFixCommandsThatAreBuilt` passes, and T003 to T005 still do
- [X] T021 [US1] Create `internal/cli/graph.go` with `runGraph(e *env) *diag.Report` tagged `// bondstone: CMD-graph, REQ-GRA-008`, as research.md R1 says: `loadVerified`, then `gate.Apply` on the diagnostics of the configuration with today's date, as `profile check` does without `--date`, stopping with outcome `configuration` and exit status 2 when one is an error; else `documents.Check` with its diagnostics dropped, and `export.Whole`. It sets `Report.Graph` on every report it gives (data-model.md `GraphPart.Export`, `GraphPart.Refused`), an environment error included (exit status 3, data-model.md *States of one run*); it runs no rule, view, history, known violation or gate on documents, writes no file and reads git sources offline at their pins (depends on T016 to T020)
- [X] T022 [US1] Run `go test ./cmd/bondstone -run 'TestScripts/req-gra-00(5|8)'`, `go test ./internal/export ./internal/diag ./internal/cli` and `go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|rul-018|rul-020)|TestSkill'`: each passes, the second run of `graph` as JSON by `checkHints` included, whose report has no diagnostic without a hint (REQ-OUT-005)

**Checkpoint**: `bondstone graph` writes the whole graph as text, stops on a wrong configuration, and fails on nothing else.

---

## Phase 4: User Story 2 - Give programs the graph as versioned data (Priority: P2)

**Goal**: With `--format json`, the same graph as one JSON object of a versioned shape, which agrees with the text.

**Independent Test**: The scripts of REQ-GRA-006 pass, and with them those of REQ-GRA-001 to REQ-GRA-003 written in US1.

### Tests for User Story 2

- [X] T023 [P] [US2] Write the scripts of REQ-GRA-006: `testdata/scripts/req-gra-006-as-data.txtar`, where the object has `version` 1, `"command": "graph"`, `"outcome": "ok"`, `"diagnostics": []`, `summary` with 0 errors, warnings and infos, and `graph` with `select`, `nodes`, `links` and `regions`, the keys in this order, asserted on the text the JSON writer gives; and `req-gra-006-text-and-data-agree.txtar`, which runs `graph` and `graph --format json` and asserts on each the same nodes in the same order, the same roles and links in the same order, and as many regions as `code tags:` counts
- [X] T024 [P] [US2] Unit tests of `writeGraphJSON` in `internal/diag/graph_test.go`: the keys of contracts/output.md *Keys of the JSON* in order; `graph` `null` when data-model.md `GraphPart.Export` is `nil`; `select` `null` without ids (`GraphExport.Select`); `status`, `document`, `line`, `start` and `end` written `null` when absent; `roles`, `nodes` and every list of the export written `[]` when empty, never `null`; `fields` in the order of `GraphNode.Fields`, a list as an array; `GraphLink.Short` not written

### Implementation for User Story 2

- [X] T025 [US2] In `internal/diag/graph.go`, `writeGraphJSON` tagged `// bondstone: REQ-GRA-006`, writing the object of REQ-OUT-002 with `graph` as CMD-graph's *Machine output* gives it; `WriteJSON` in `internal/diag/json.go` hands a report with `Graph` set to it at its top, without a tag. `graph` is a key of every JSON report of `graph`, `refused` only when it refused and `error` only on an environment error (contracts/output.md *Keys of the JSON*; research.md R6) (depends on T019, T024)
- [X] T026 [US2] Run `go test ./cmd/bondstone -run 'TestScripts/req-gra-00[1-6]'`: the scripts of REQ-GRA-001 to REQ-GRA-003, REQ-GRA-005 and REQ-GRA-006 pass. Where one fails, find whether the export or the script misreads the requirement, and fix that one

**Checkpoint**: A program reads the whole graph of a repository as JSON that agrees with the outline.

---

## Phase 5: User Story 3 - Export only the part around given nodes (Priority: P3)

**Goal**: Given ids and a depth, the export keeps the nodes within reach of them, the links among them and their broken links, and the tags that name them; it refuses an id that names no node, and takes `--depth` only with ids and only as a whole number.

**Independent Test**: The scripts of REQ-GRA-004 and the unit tests of `export.Around` and `depthOf` pass.

### Tests for User Story 3

- [X] T027 [P] [US3] Unit tests of `export.Around` in `internal/export/around_test.go`, on hand-made exports: depths 0, 1 and 2; a step along a link that is not broken, either way, and between an item and its document; nodes kept in their order; a link kept when both ends are, a broken link when its `from` is; a region when one of its ids names a kept node; data-model.md `GraphSelect.IDs` each once in the natural order and `GraphSelect.Depth`; the ids that name no node returned in the natural order, with the part `nil`
- [X] T028 [P] [US3] Unit tests of `depthOf` in `internal/cli/graph_test.go`: `0` and `2` are taken; `far`, `-1`, `1.5` and the empty value give `--depth takes a number of steps, and was given "<value>"`
- [X] T029 [P] [US3] Write the scripts of REQ-GRA-004:
  - `testdata/scripts/req-gra-004-around-a-capability.txtar`: `graph CAP-habits --format json`; `"select": {"ids": ["CAP-habits"], "depth": 1}`, the nodes `ADR-002`, `CAP-habits`, `REQ-HAB-001` and `REQ-HAB-002` and not `ADR-001`, only the link `constrained-by`, the region of `src/habits.py`; and `graph --format json` without ids has `"select": null`
  - `req-gra-004-deeper-and-only-the-nodes-named.txtar`: `graph CAP-habits --depth 2 --format json` also holds `ADR-001` and the link `supersedes`; `graph CAP-habits ADR-001 --depth 0 --format json` holds only the nodes `ADR-001` and `CAP-habits`, `"links": []` and `"regions": []`
  - `req-gra-004-an-id-that-names-no-node.txtar`: `graph CAP-nothing` writes to standard error `bondstone graph: CAP-nothing names no node` and its hint, nothing to standard output; with `--format json`, `"outcome": "violations"`, `"graph": null` and `refused` with `message` and `hint` as contracts/output.md gives them; exit status 1 for each
  - `req-gra-004-a-depth-that-is-no-number-or-without-ids.txtar`: `graph CAP-habits --depth far` and `graph --depth 2` write the two messages of CMD-graph with its hint to standard error, exit status 3 for each

### Implementation for User Story 3

- [X] T030 [US3] Create `internal/export/around.go` with `Around(x *diag.GraphExport, ids []string, depth int) (part *diag.GraphExport, missing []string)` tagged `// bondstone: REQ-GRA-004`, as data-model.md and research.md R2 say: a breadth-first walk over the export, `select` set from data-model.md `GraphSelect.IDs` and `GraphSelect.Depth` (depends on T027)
- [X] T031 [US3] In `internal/cli/graph.go`, `depthOf(given string) (int, string)` tagged `// bondstone: REQ-GRA-004`, with `wholeNumber`, as `daysOf` reads `--days`. In `internal/cli/command.go`, without a tag: `graph` takes names as `context` does, and `--depth` is declared for it alone into data-model.md `options.depth` (`nil` when not given); a bad value and `--depth` without ids go through `commandLineError` with the hint of `graph`, exit status 3 (depends on T020, T028)
- [X] T032 [US3] In `internal/cli/graph.go`, `runGraph` cuts the part with `Around` when ids are given, at the depth of `depthOf`, 1 by default; when ids name no node, the refusal in a function of its own tagged `// bondstone: REQ-GRA-004` gives data-model.md `GraphPart.Refused` with the message and hint of contracts/output.md *Messages*, every missing id named in the natural order and joined as a sentence (`ADR-9 and CAP-nothing name no node`), outcome `violations`, exit status 1; in text it goes to standard error through `WriteRefusal`, in JSON to `refused`. Then run `go test ./cmd/bondstone -run 'TestScripts/req-gra-004'` and `go test ./internal/export ./internal/cli`: each passes (depends on T030, T031)

**Checkpoint**: The part around a capability, a decision or a feature is exported, and a wrong id or depth is said plainly.

---

## Phase 6: User Story 4 - Draw the graph as a Mermaid flowchart (Priority: P4)

**Goal**: With `--format mermaid`, a flowchart that a code host renders: nodes, broken targets and code files as shapes, links, items and tags as edges, labels escaped; with a wrong configuration or a refusal, nothing on standard output.

**Independent Test**: The scripts of REQ-GRA-007 and the unit tests of `WriteMermaid` pass.

### Tests for User Story 4

- [X] T033 [P] [US4] Unit tests of `WriteMermaid` in `internal/diag/graph_test.go`, on hand-made exports: `#`, `"`, `<` and `>` replaced in one pass, so that a title holding `#quot;` is written `#35;quot;`, and a line break as a space; `n<k>` by the place of a node, `<type>` alone without a status; `m<k>` for each distinct broken target in the natural order; `f<k>` in the order of the paths, only for files with a region that covers code and names an exported node; one `<file> -.-> <node>` per pair, in the order of the files and then of the nodes; a link to an id that two exported nodes carry drawn to the first; an item whose document has no id or is not exported hangs from nothing; `classDef missing stroke-dasharray: 4 4` last, and only when a target is broken; a node with an empty title as contracts/output.md says
- [X] T034 [P] [US4] Write the scripts of REQ-GRA-007:
  - `testdata/scripts/req-gra-007-the-diagram.txtar`: `graph --format mermaid` writes exactly the flowchart of the scenario, compared with `cmp` against `want.mmd`, exit status 0
  - `req-gra-007-a-broken-link-and-characters-of-mermaid.txtar`: the repository of *A broken link stays* with the title of `CAP-habits` `Habits "#1" <core>`; the line of `n3`, `    m1["ADR-009"]:::missing`, `    n3 -->|constrained-by| m1`, and the last line `    classDef missing stroke-dasharray: 4 4`
  - `req-gra-007-around-one-node.txtar`: `graph REQ-HAB-001 --format mermaid`; `n1` is `CAP-habits`, `n2` `REQ-HAB-001`, `f1` `src/habits.py`, with `    n1 -.- n2` and `    f1 -.-> n2`, and nothing of `REQ-HAB-002` and `ADR-002`
  - `req-gra-007-a-wrong-configuration.txtar`: the repository of *A wrong configuration* of REQ-GRA-001; standard output empty, standard error with the line of `config.invalid` and the summary line, exit status 2

### Implementation for User Story 4

- [X] T035 [US4] In `internal/diag/graph.go`, `WriteMermaid` tagged `// bondstone: REQ-GRA-007`, as research.md R8 says, with one `strings.NewReplacer` for labels (depends on T033)
- [X] T036 [US4] Route the streams of `--format mermaid` as research.md R5 and contracts/output.md *Streams by format* say: `writesFormat` in `internal/cli/command.go` accepts `mermaid` for `graph` alone, and `graph --format sarif` is an unknown format with the hint of `graph`; the streams of `graph` in a function of its own in `internal/cli/graph.go`, tagged `// bondstone: REQ-GRA-007`: the flowchart alone on standard output; each problem of the configuration on standard error as its text line, with the summary line only when the configuration is wrong; a refusal through `WriteRefusal` and an environment error through `WriteEnvText` on standard error. `command` calls it for `graph`, without a tag. Then run `go test ./cmd/bondstone -run 'TestScripts/req-gra-007'` and `go test ./internal/diag ./internal/cli`: each passes (depends on T032, T035)

**Checkpoint**: `bondstone graph CAP-x --format mermaid` pastes into a Markdown block of a pull request.

---

## Phase 7: User Story 5 - Write the same bytes on every platform (Priority: P5)

**Goal**: CRLF and a byte-order mark in documents, configuration and code change nothing in any format; output is UTF-8 with LF and `/` in paths on every platform.

**Independent Test**: The scripts of REQ-GRA-009 pass on Linux, macOS and Windows, and on Linux with git 2.25.

### Tests for User Story 5

- [X] T037 [P] [US5] Write `testdata/scripts/req-gra-009-crlf-and-a-byte-order-mark.txtar`: two copies of the repository of *Nodes as data*, `lf/` and `crlf/`, the latter's profile, documents and code given `crlf` and `bom` before it commits; `graph`, `graph --format json` and `graph --format mermaid` run in each, each output saved with `cp stdout`, the two copies of each format compared with `cmp`, and no output holding `\r` or a byte-order mark
- [X] T038 [P] [US5] Write `testdata/scripts/req-gra-009-every-platform.txtar`: `graph --format json` run twice and the outputs compared with `cmp`, and with a `want.json` of its archive, so that every platform writes the same bytes; no `file` holds `\`; under `[windows]`, the same with `-C` and a path with `\` between folders

### Implementation for User Story 5

- [X] T039 [US5] Run `go test ./cmd/bondstone -run 'TestScripts/req-gra-009'`. Where bytes differ, fix it in `internal/export/` or `internal/diag/graph.go`; where only a reader of CAP-documents or CAP-code would have to change, stop and bring it to the user. No new tag: REQ-GRA-009 is tagged with REQ-GRA-001 on `export.Whole` (T016)

**Checkpoint**: An export compares across machines and commits.

---

## Phase 8: User Story 6 - Offer `graph` where it was a command that comes later (Priority: P6)

**Goal**: A rule's fix `bondstone graph` is offered like any other; the scenarios about a fix for a command this engine does not have take `init`; the skill may name `graph`, since only `init` still comes later.

**Independent Test**: Every script of REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020, `TestRulesOfThisRepository`, `TestFixCommandsThatAreBuilt`, `TestSkill`, `TestSkillNamesNoMethod` and `TestSkillOfThisRepository` pass.

### Tests for User Story 6

- [X] T040 [US6] Run `go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|rul-018|rul-020)|TestRulesOfThisRepository|TestSkill'` and `go test ./internal/cli -run TestFixCommandsThatAreBuilt`: the scripts rewritten in T003 to T005 and the unchanged ones pass, `req-cfg-022-hints-and-fixes.txtar` with its list of commands unchanged, since `config.Commands` keeps its order

### Implementation for User Story 6

- [X] T041 [US6] In the first step of `skill/bondstone/SKILL.md`, after `bondstone context`, add one sentence: `bondstone graph <id>` shows what lies around a node, its links, items and the code tagged for it, and only reads; keep the order of first mention that *The steps* asks. Copy it to `.claude/skills/bondstone/SKILL.md`. `TestSkill`, `TestSkillNamesNoMethod` and `TestSkillOfThisRepository` pass
- [X] T042 [US6] Check that the code of REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020 needs no change beyond `{"graph", true}` (T020): `bondstone explain` of a rule with `fix: bondstone graph` now says the fix is offered, and a violation of such a rule has `fix` `["bondstone", "graph", …]`, checked by hand on a scratch repository; their tags stay where they are

**Checkpoint**: `graph` is a command like the others for fixes, `explain` and the skill.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: export the graph, or the part around given nodes, as an outline, as JSON or as a Mermaid flowchart.

- [X] T043 Run `go test ./...`: every test passes, the scripts of earlier builds included. Where one fails, find whether the engine misreads a requirement and fix it, or bring it to the user. On this repository, time `bondstone graph` beside `bondstone check`: it is no slower (plan.md *Performance Goals*) (depends on T042)
- [X] T044 [P] Move what the engine can do from now on from the full profile to the active one: the full profile of section 16.3 of `docs/design.md` has been the active one since build adapter, and `graph` reads no key of its own, so no key moves. Add to the comment at the top of `.bondstone/profile.yaml` that `bondstone graph` exports the nodes, links and code tags that this configuration makes of the repository, or the part around given ids, as text, JSON or a Mermaid flowchart, reading it as `bondstone check` does and changing nothing. Change no severity, waiver or `not-documents` entry
- [X] T045 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*`, as it does; run it and `go test ./cmd/bondstone -run TestFixturesOfTheLibrary`, and see none failing and none that cannot run. Where a fixture fails because this build changed what it reports, such as a fix `bondstone graph` now offered, fix its files, never a manifest or a template, so that no pin moves; where only a change of a manifest, a template or a view would make it pass, stop and bring the failure to the user, and only with the user's agreement does the component change and get installed and pinned again here and in `example/` as AGENTS.md says. In the header comment of `scripts/verify.sh`, keep the list of fixtures that it cannot run, or that there is none, true (depends on T043)
- [X] T046 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Build and run* gains `bondstone graph` lines, with ids, `--depth` and `--format mermaid`; *Tests* names `graph` among the commands that `TestScripts` runs again with `--format json`, CAP-graph among the capabilities whose scripts it holds, and the unit tests of `internal/export` (`Whole`, `Around`) and of `internal/diag/graph_test.go` (the text, the JSON, escaping and the keys of Mermaid); *Tag text* says that REQ-GRA-009 has no code of its own and is tagged with REQ-GRA-001 on `export.Whole`
  - `docs/format.md`, where it says that `graph` is a command that comes later, if anywhere
  - `specs/015-graph/quickstart.md`, where a count, a line or an output differs from what the engine writes
- [X] T047 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, `graph` among them:
  - In `companion/spec-kit/extension/by-hand.md`: the opening lists `bondstone graph` among the commands that exist, saying that `bondstone graph <id>` shows what lies around nodes, their links, items and tagged code, `--depth` steps away, as text, JSON or a Mermaid flowchart, and only reads; *Steps* gains a row *See what lies around a node*: `bondstone graph <id>`, which exists
  - In `companion/spec-kit/extension/commands/`: `speckit.bondstone.design.md`, `speckit.bondstone.decide.md`, `speckit.bondstone.cli.md` and `speckit.bondstone.bug.md`, in their step that finds out what is there, run `bondstone graph <id>` on the capabilities, decisions or commands concerned beside `bondstone context <files>`, instead of following links by reading documents. Change nothing else
- [X] T048 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T047 wrote, so that finish uses them when this build ends, and that `.claude/skills/bondstone/SKILL.md` is still the copy of `skill/bondstone/SKILL.md` (depends on T041, T047)
- [X] T049 Run `bondstone gen` at the root and on a copy of the example after T044–T048, since documents changed, and copy back and commit what it writes (depends on T046, T048)
- [X] T050 [P] Check that `.github/workflows/ci.yml` runs `go test ./...` on Linux, macOS and Windows and on Linux with git 2.25 (`ubuntu:20.04`), so that the scripts of CRLF, byte-order marks and Latin-1, and the lines under `[windows]` of *Every platform*, run on each, as the Done When of spec.md asks; change nothing if it does, and say what is missing otherwise
- [X] T051 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01` and `bondstone check` at the root, and the check of the example as `scripts/verify.sh` runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, by an offered fix, or by running `bondstone gen`, until both report no error and no warning, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, CAP-graph a draft, CMD-graph planned, ADR-072 and ADR-073 proposed, and this feature, implemented and in no release. A `starter/living-specs-updated` or `starter-cli/references-updated` on a capability or a command that this build does not modify means a region tagged for it was edited: undo that edit, or bring it to the user. Never add a severity, `ignore`, a waiver, a known violation, a trailer or a `not-documents` entry, and never run `bondstone update` or `bondstone baseline`, to make the check pass: ask the user instead (depends on T044, T045, T049)
- [X] T052 Run the tests, the commands and the expectations of `specs/015-graph/quickstart.md`, the steps by hand on this repository included, `git status --porcelain` unchanged by them, and paste the output of `graph CAP-graph --depth 0 --format mermaid` into a Markdown preview to see that it renders; then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T051 leaves to the Documents phase and finish; the working tree holds no file that the runs wrote (depends on T043–T051)

---

## Phase 10: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release, and accepts ADR-072 and ADR-073 only when the user agrees. ADR-025 and ADR-035 are accepted already.

The implementing tasks above tagged the code of every requirement. Statuses move with `bondstone status <id> <status>`, from a binary built and installed into a scratch prefix as AGENTS.md says, with `-C` at the root of this repository: `planned` to `active` for REQ-GRA-001 to REQ-GRA-009, `draft` to `active` for CAP-graph, and `planned` to `experimental` for CMD-graph. `bondstone status` writes the views each step makes stale; run `bondstone gen` only where the check offers it. Where `bondstone status` refuses, it lists the errors the step would add: fix those, or reopen the task that implements the node, never edit the status by hand to get past it. After each activation, `bondstone check --base=bondstone-v01` reports no `code.uncovered` and no `history.step` for the node; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened. The capabilities and references say what they promise in their own words, citing no section, principle or decision number of `docs/design.md` or `docs/format.md`.

- [X] T053 Update CAP-graph in `docs/capabilities/CAP-graph.md` so that it says what was built: correct in place every requirement and scenario of REQ-GRA-001 to REQ-GRA-009 whose wording the implementation showed to be wrong or unclear, such as a line of the outline, a key of the JSON, a line of the flowchart, the message of a refusal or where the warnings of the configuration go
- [X] T054 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: *Every diagnostic has a hint* of REQ-OUT-005 holds for the scripts of CAP-graph, as `TestScripts` runs them
- [X] T055 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-022 and *Fixes for commands that come later* with `init`, as its script runs
- [X] T056 Update CAP-rules in `docs/capabilities/CAP-rules.md` so that it says what was built: REQ-RUL-018 and *A fix for a command that does not exist yet*, REQ-RUL-020 and *A fix that this engine does not offer*, each with `init`, as their scripts run
- [X] T057 Update CAP-agents in `docs/capabilities/CAP-agents.md` so that it says what was built: REQ-AGT-011 and *Only commands that exist* with only `init` as a command that comes later, and the skill naming `bondstone graph`
- [X] T058 Update the reference `docs/cli/CMD-graph.md` to match the code: the synopsis, the lines of the outline, the JSON with its keys in order, the flowchart, the messages and hint of `--depth` and of a refusal, the streams of `--format mermaid`, the exit statuses, and its examples as `graph` writes them on the repository of *Nodes as data*; then move it to experimental with `bondstone status CMD-graph experimental`
- [X] T059 Update the reference `docs/cli/CMD-explain.md` to match the code: its example of a fix that this engine does not offer names `init`, and a fix `bondstone graph` is offered; check every example against what `explain` writes. CMD-explain is `experimental` and stays so
- [X] T060 Activate CAP-graph and REQ-GRA-001 in `docs/capabilities/CAP-graph.md` with `bondstone status REQ-GRA-001 active` and `bondstone status CAP-graph active`, in the order that `bondstone status` accepts; T016 tagged its code
- [X] T061 Activate REQ-GRA-002 with `bondstone status REQ-GRA-002 active`; T017 tagged its code
- [X] T062 Activate REQ-GRA-003 with `bondstone status REQ-GRA-003 active`; T018 tagged its code
- [X] T063 Activate REQ-GRA-004 with `bondstone status REQ-GRA-004 active`; T030, T031 and T032 tagged its code
- [X] T064 Activate REQ-GRA-005 with `bondstone status REQ-GRA-005 active`; T019 tagged its code
- [X] T065 Activate REQ-GRA-006 with `bondstone status REQ-GRA-006 active`; T025 tagged its code
- [X] T066 Activate REQ-GRA-007 with `bondstone status REQ-GRA-007 active`; T035 and T036 tagged its code
- [X] T067 Activate REQ-GRA-008 with `bondstone status REQ-GRA-008 active`; T021 tagged its code
- [X] T068 Activate REQ-GRA-009 with `bondstone status REQ-GRA-009 active`; T016 tagged its code with REQ-GRA-001
- [X] T069 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that its tags in `internal/diag/checks.go` are unchanged in place and that no check was added, and leave its status
- [X] T070 REQ-CFG-022 in `docs/capabilities/CAP-configuration.md` is active already. Check that its tags in `internal/config/rules.go`, `requirements.go` and `selectors.go` are unchanged in place, and leave its status
- [X] T071 REQ-RUL-018 in `docs/capabilities/CAP-rules.md` is active already. Check that its tags in `internal/rules/hints.go` are unchanged in place, and leave its status
- [X] T072 REQ-RUL-020 is active already. Check that its tags in `internal/cli/explain.go` are unchanged in place, and leave its status
- [X] T073 REQ-AGT-011 in `docs/capabilities/CAP-agents.md` is active already. Check that `TestSkill` still carries `bondstone: REQ-AGT-011`, and leave its status

---

## Phase 11: Audit before verification

**Purpose**: The gaps that the audit of the build against section 11 of `docs/design.md` found, closed in this build.

- [X] T074 A code file or a document whose path is not UTF-8 made the text and the flowchart of `graph` write bytes that are not UTF-8, against REQ-GRA-009, while JSON wrote U+FFFD for them. `export.Whole` now exports each byte of a path that is not UTF-8 as U+FFFD, as JSON writes it, so that every format writes UTF-8 and they agree; held by `TestWholePathsNotUTF8` in `internal/export/export_test.go`, skipped where the file system takes no such name. REQ-GRA-009 and CMD-graph say so
- [X] T075 `misusedDepth` in `internal/cli/graph.go`, which takes `--depth` only with ids, is tagged `// bondstone: REQ-GRA-004`
- [X] T076 AGENTS.md no longer says that no command shows a region, and says where REQ-GRA-009 is tagged
- [X] T077 Principle 5 for the date: `graph` judges the waivers of the configuration at the date of the run, so what it reports changed when a waiver expired, and it took no `--date` to repeat a run. With the user's agreement, `graph` takes `--date YYYY-MM-DD`, as `profile check` does: REQ-GRA-009, now *Export the same bytes in every run*, says so, with the scenario *A given date* and its script `testdata/scripts/req-gra-009-a-given-date.txtar`; `runGraph` is tagged REQ-GRA-009 too; the hint of `graph`, its script, CMD-graph and contracts/output.md name `--date`
- [X] T078 ADR-072 and ADR-073 accepted with `bondstone status`, with the user's agreement

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T001 first, T002 beside it.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story. T003 to T007 in parallel, then T008.
- **User Stories (Phases 3–8)**: In priority order. US1 first, since every other story needs the command and `export.Whole`. US2 needs US1's writer seam (T019). US3 needs US1's `runGraph` and the JSON of US2 for its scripts. US4 needs US3's refusal (T032) for its streams. US5 needs US1, US2 and US4, whose three formats it compares. US6 needs US1's T020.
- **Polish (Phase 9)**: Depends on every user story. T043 first; T044, T046 and T050 in parallel; T045 after T043; T047 → T048 → T049; T051 after T044, T045 and T049; T052 last.
- **Documents (Phase 10)**: Depends on Polish. The updates of capabilities and references come first; then CAP-graph and REQ-GRA-001 to REQ-GRA-009 are activated in order, and the active requirements checked.

### User Story Dependencies

- **US1 (P1)**: After Foundational. Its scripts of REQ-GRA-001 to REQ-GRA-003 pass after US2.
- **US2 (P2)**: After US1 (T019, T021).
- **US3 (P3)**: After US1 (T020, T021) and US2 (T025).
- **US4 (P4)**: After US3 (T032).
- **US5 (P5)**: After US1, US2 and US4.
- **US6 (P6)**: After US1 (T020) and Foundational (T003 to T006).

### Within Each User Story

- Tests are written first and fail before the implementation, but those of US6, rewritten in Foundational, which pass before and after.
- In `internal/export/`: the nodes before the links and regions; `Whole` before `Around`.
- In `internal/diag/graph.go`: the types before the writers; `writeGraph` before `writeGraphJSON` and `WriteMermaid`.
- In `internal/cli/`: the wiring (T020) before `runGraph`; `runGraph` before `--depth`, the refusal and the streams of `mermaid`.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Setup: T002 beside T001.
- Foundational: T003 to T007, each a file of its own.
- US1: the tests T009 to T015; then T017 and T018 beside T019 once T016 is done.
- US2: T023 and T024.
- US3: T027, T028 and T029.
- US4: T033 and T034.
- US5: T037 and T038.
- Polish: T044, T046 and T050.

---

## Parallel Example: User Story 1

```bash
# The tests of User Story 1, each in files of its own:
Task: "Unit tests of export.Whole in internal/export/export_test.go"
Task: "Unit tests of writeGraph in internal/diag/graph_test.go"
Task: "Scripts of REQ-GRA-001 in testdata/scripts/req-gra-001-*.txtar"
Task: "Scripts of REQ-GRA-002 in testdata/scripts/req-gra-002-*.txtar"
Task: "Scripts of REQ-GRA-003 in testdata/scripts/req-gra-003-*.txtar"
Task: "Scripts of REQ-GRA-005 in testdata/scripts/req-gra-005-*.txtar"
Task: "Script of REQ-GRA-008 in testdata/scripts/req-gra-008-violations-do-not-fail-it.txtar"

# Once the nodes of export.Whole exist (T016):
Task: "The links of the export in internal/export/export.go"      # T017, then T018 in the same file
Task: "writeGraph in internal/diag/graph.go"                       # T019
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational (the rewritten scripts and `TestSkill` pass before and after).
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: `bondstone graph` on this repository writes every node and link in the natural order, `Nodes: …` last, and `git status` is unchanged.

### Incremental Delivery

1. Setup + Foundational: nothing a user sees changes.
2. US1: the outline of the whole graph (MVP).
3. US2: the same graph as JSON; the scripts of REQ-GRA-001 to REQ-GRA-003 pass.
4. US3: the part around ids.
5. US4: the Mermaid flowchart.
6. US5: the same bytes everywhere, proved on every CI platform.
7. US6: the skill names `graph`; fixes that name it are offered.
8. Polish, then Documents; finish runs after the last task.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to a user story of spec.md.
- A tag goes on the function that does what the requirement says, never on wiring; a tag that exists stays where it is.
- Commit after each task or logical group; a commit that edits a region of CAP-output, CAP-configuration or CAP-agents is part of this change, which `modifies` lists, and needs no trailer.
- Stop at any checkpoint to validate the story on its own.
