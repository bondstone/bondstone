# Implementation Plan: Agents

**Branch**: `build/agents` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/012-agents/spec.md`

## Summary

This build adds `bondstone context`, which says before an edit what the files at hand concern: the documents among them, the nodes their tags name, the documents of those items and everything one link away, each with its reasons; which listed documents are immutable and how they are replaced; the id of the next item of every listed document; and, for each diff rule that a change of these files sets off, which documents it will ask to change, with its hint. With `--base` it does the same for the files of a change. It also has `bondstone explain <type>` say how a node of the type is written, marks `context` as a command that fixes may name, and ships one general skill. The behaviour is that of the 19 requirements under `delivers` and of the references CMD-context and CMD-explain.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **One read-only package, `athand`**, lists the files, the nodes with their reasons, immutability and next ids, from what the check already reads: the graph, the tags, the views that `views.Make` gives, and with a base the change that `history.Changes` gives (R1, R4, R5, R8, R9).
- **The command reads as the check reads**: `runContext` runs the steps of `checkRepo` it needs, in the same order, and drops every diagnostic but those of the configuration, so it stops where the check stops and fails nothing else (R2). Paths are resolved with `filepath`, so `\` works on Windows with no code of its own (R3).
- **The diff rules run through their own code** on a change made of the files at hand (`history.AtHand`), with two settings of the evaluator: every tag of a code file at hand traces (ADR-062), and a code file that does not exist yet is code by the profile's globs (R6). `rules.Asks` lists every node a rule names, changed or not, and the gate applies severities and waivers to the diagnostics a violation would give, so the hint, the severity and the waivers are the check's own (R7).
- **The next id is `new`'s**: `editing.NextID` is called on the ids of the working tree and of the base together (R9).
- **`explain <type>`** gains the line `Written:` and the object `written` (R11); **`context` is built** in `config.Commands`, and three scripts switch the fix the engine lacks to `graph` (R12).
- **The skill** is one Markdown file and its copy in `.claude/skills/`, held by three Go tests (R13).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: As now: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, `golang.org/x/text`; tests: `github.com/rogpeppe/go-internal`. None new.

**Storage**: Files only, read. `context` and `explain` write nothing.

**Testing**:

- `go test ./...`: one script per scenario of REQ-AGT-001 to REQ-AGT-010 (28) and REQ-RUL-035 (5); the three changed scripts of REQ-RUL-018, REQ-RUL-020 and REQ-CFG-022; `acceptance-4-snooze.txtar`, playing the agent of REQ-AGT-014 on the example and comparing its last check with `want.json`.
- CRLF, a byte-order mark and Latin-1 with the harness's `crlf`, `bom` and `latin1` (REQ-AGT-003, REQ-AGT-005, REQ-AGT-007); `\` under `[windows]` (REQ-AGT-002); every file's time of modification kept with `sametime`.
- Go tests in `cmd/bondstone/repository_test.go`: `TestSkill`, `TestSkillNamesNoMethod`, `TestSkillOfThisRepository` (REQ-AGT-011 to 013).
- `TestScripts` holds *Every diagnostic has a hint* for `req-agt-` too, and reruns `context` as JSON (REQ-OUT-005).
- Unit tests where a script cannot see the detail: the order of nodes and reasons in `athand`, `NextIDs` with a base graph and a pattern with `{slug}`, `history.AtHand` without a base.
- `scripts/verify.sh bondstone-v01`.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later. One more use of existing git commands: `repo.Ignored` (`hash-object --stdin`, `update-index` on a temporary index, `ls-files -i`) for a file at hand that does not exist yet (R4). CI already runs the tests on all three systems and on git 2.25.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: `context` reads what `check` reads and runs no node rule, existence rule or view check, so it takes at most what `check` takes (REQ-HIS-013: under 2 seconds without a base and 5 with one on 1,000 documents and 10,000 code files). The diff rules run on the files at hand only.

**Constraints**:

- **Only read** (REQ-AGT-003, REQ-AGT-010): no file, view, index or object is written; no network; no trailer read.
- **The same answer as the check** (principle 5): documents, tags and the base read by the functions the check uses; the diff rules judged by the code that judges them in the check.
- **No edit inside a region tagged for a capability this build does not modify** (CAP-documents, CAP-code, CAP-history, CAP-views, CAP-editing, CAP-exemptions, CAP-components, CAP-adapters, CAP-fixtures). `history.AtHand` is a new file of `history`; `editing.NextID`, `views.Make`, `code.Parse`, `code.Files` and `repo.Ignored` are called, never edited. `rules` (CAP-rules) gains `asks.go` and the `whole` setting of `touched`.
- **The engine knows no methodology**: every text names ids, types, statuses, links, fields and sections from the configuration; the skill names none of the library's ([contracts](contracts/context.md)).
- **Pins move only by the user's decision.** No component of `library/` is expected to change: the pack `capability` already says that the next id comes from `bondstone context`.
- **Tag text in tests** only under `testdata/` or `fixtures/`, but on the Go tests of requirements without code of their own (AGENTS.md).

**Scale/Scope**: 19 requirements (14 of CAP-agents planned; REQ-RUL-035 planned; 4 active ones changed), 2 command references (CMD-context new, CMD-explain changed), about 37 scripts and 1 acceptance script, 3 Go tests, one new package and a few hundred lines in `history`, `rules`, `config`, `diag` and `cli`, and the skill.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | `context` lists nodes, links, traits and rules from the configuration; `explain` says how a node is written from its type's keys; the skill names no component, type, link, rule or check, and a test holds it (REQ-AGT-012). |
| 2 | Methods are packs; bridges and adapters connect | No component changes. A file of another tool is a document as in the check, and its links count; `explain` says its tool writes it. |
| 3 | No shared ontology | Immutability, supersession and code are judged by traits and the profile; nothing is named. |
| 4 | The repository owns its rules | Every diff rule in use, at the severity and with the waivers the repository gives, is what `context` reports. |
| 5 | The gate is deterministic | `context` judges the files alone (ADR-062), with the date for waivers and the base when given, reading as the check reads, line endings, byte-order mark and Latin-1 code included. It is not a gate: it fails nothing. |
| 6 | Living docs edited in place; git is the history | Immutability is judged at the base; ids of the base and removed items count, so none is used again. |
| 7 | Derived content is generated, never written | `context` says which view generates a file; it writes none. The skill says to run `gen` and never edit a generated file. |
| 8 | Every diagnostic is actionable | `context` gives each rule's hint for each node; refusals have hints; `req-agt-` scripts join *Every diagnostic has a hint*; a fix may now name `context` and is offered. |
| 9 | Exemptions are explicit and visible | `context` reads no trailer and leaves out only what a waiver in force drops; the skill says never to add a waiver, known violation or exemption without the user. |
| 10 | Strict by default | A path outside the tree, in `.git` or a folder is refused; a wrong configuration stops the run. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-024, 025, 030, 035, 041, 042, 044 and 047 are followed as written; ADR-061, ADR-062 and ADR-063 (R6, R7), which records this plan's choice, are accepted and followed. The plan names requirements and repeats none; the contracts fix only the texts the requirements and references leave open. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one package (`athand`), a constructor in a new file of `history`, `asks.go` and one setting of the evaluator in `rules`, one built command in `config`, a part and its writers in `diag`, the command and the line `Written:` in `cli`, and the skill. It edits no code tagged for a capability that the feature does not modify.

## Project Structure

### Documentation (this feature)

```text
specs/012-agents/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R15
├── data-model.md        # Phase 1: what each package gains
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── context.md       # order of work, refusals, text lines and JSON of context
│   └── explain.md       # the sentences of Written: and the object written
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── athand/                # new package: what context lists, never writing
│   ├── files.go           # Files: change, code, document, view, tags (REQ-AGT-002, 003, 007)
│   ├── nodes.go           # Nodes: reasons and their order, changed (REQ-AGT-001, 007)
│   ├── immutable.go       # immutable at the base or in the working tree (REQ-AGT-004)
│   └── next.go            # NextIDs (REQ-AGT-005, 014)
├── history/
│   └── athand.go          # new: AtHand, the change made of the files at hand (REQ-AGT-006)
├── rules/
│   ├── asks.go            # new: Asks, what each diff rule set off names (REQ-AGT-006)
│   ├── diff.go            # touched: every tag of a file at hand when whole is set
│   └── select.go          # evaluator: whole
├── config/
│   └── commands.go        # context is built (REQ-RUL-018, REQ-RUL-020, REQ-CFG-022)
├── diag/
│   ├── diag.go            # Report.Context, ContextPart and its entries; Written of ExplainPart
│   ├── report.go          # the text of context (REQ-AGT-008); the line Written:
│   └── json.go            # base, files, nodes, rules (REQ-AGT-009); written
└── cli/
    ├── context.go         # new: runContext, the paths, the order of work (CMD-context; REQ-AGT-002, 010)
    ├── explain.go         # writtenOf (REQ-RUL-035)
    ├── command.go         # options and hints of context
    └── cli.go             # Commands; context dispatched; usage lists it
skill/bondstone/SKILL.md                 # new: the skill (REQ-AGT-011, 012)
.claude/skills/bondstone/SKILL.md        # new: its copy (REQ-AGT-013)
cmd/bondstone/
├── repository_test.go     # TestSkill, TestSkillNamesNoMethod, TestSkillOfThisRepository
└── script_test.go         # req-agt- in hintedScripts; context rerun as JSON
testdata/scripts/          # + req-agt-001…010, req-rul-035, acceptance-4-snooze; 3 scripts changed
docs/capabilities/, docs/cli/, docs/adr/, docs/releases/, CHANGELOG.md, specs/README.md   # statuses; views by gen
companion/spec-kit/extension/by-hand.md, companion/spec-kit/extension/commands/, .specify/extensions/bondstone/   # context exists; the next id is read from it
AGENTS.md                  # context; the tags of REQ-AGT-011 to 014; Ignored for a file at hand
```

- **Code tags.** As [R15](research.md#r15-tags) lists. REQ-AGT-011 to 013 have no code of their own and are tagged on their Go tests; REQ-AGT-014 holds when `context`, `new`, `status` and `check` run together, and is tagged with REQ-AGT-005 on `NextIDs`; AGENTS.md says so. `CMD-context` is tagged on `runContext`.
- **Library.** No component is expected to change, so no pin moves. Fixtures name rules and nodes, not fixes, so `pack test` is unaffected by `context` being built.
- **Documents.** The last tasks make every planned requirement under `delivers` active and CAP-agents active, move CMD-context to experimental, check CMD-context and CMD-explain against the code, update the companion's `by-hand.md` and its commands so that `context` is run instead of the step by hand and the next id is read from it. ADR-061, ADR-062 and ADR-063 are accepted. The finish step lists the feature in the planned release.

**Structure Decision**: One new package, `athand`, since listing what files concern is one job, separate from checking and from editing, and every input it needs is already computed by packages it may call. The diff rules stay in `rules`, which gains a way to ask what a rule names rather than what it finds broken, so that `context` and `check` cannot disagree about triggers, tracing, selectors, hints or waivers.

## Complexity Tracking

No constitution violation; nothing to justify.
