# Implementation Plan: Graph

**Branch**: `build/graph` | **Date**: 2026-12-15 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/015-graph/spec.md`

## Summary

This build adds `bondstone graph`, which exports the graph that `bondstone check` reads, meaning every node, link and code region, broken links included. It writes the graph as an outline, as versioned JSON or as a Mermaid flowchart, for the whole repository or for the part around given ids. It stops only on a wrong configuration, refuses an id that names no node, and otherwise fails on nothing, runs no rule and writes no file. Once it exists, `graph` is a command that fixes may name and the skill may mention, so the scenarios that used it as a command that comes later take `init` instead. The behaviour is that of the 14 requirements under `delivers` and of CMD-graph and CMD-explain.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **Read as `context` reads**: verify and load the configuration, judge it as `profile check` does, then `documents.Check` and the code readers, with every diagnostic of documents and code dropped. No rule, view, history or gate on documents (R1).
- **One small new package, `export`**: `Whole` turns the graph and the code tags into plain data in the orders the requirements give, and `Around` cuts the part around ids from that data (R1, R2, R7).
- **Writers in `diag`**: one new file writes the export as text, as JSON and as Mermaid, as `report` is written today (R3, R8).
- **Command line in `cli`**: one new command with ids, `--depth`, and the format `mermaid` for it alone, routed to the right stream (R4, R5, R6).
- **One flag flips**: `graph` becomes a built command in `config.Commands`. Three scripts, the skill test, the skill and the companion follow (R9).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: As now: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, `golang.org/x/text`; tests: `github.com/rogpeppe/go-internal`. None new: the JSON and Mermaid are written with the standard library.

**Storage**: None. `graph` writes no file.

**Testing**:

- `go test ./...`: one script per scenario of REQ-GRA-001 to REQ-GRA-009 (26 `req-gra-*.txtar`), with `req-gra-` in `hintedScripts` and `graph` among the commands that `checkHints` runs again as JSON (REQ-OUT-005). The scripts of REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020 about a command that comes later take `init`, and `TestSkill` counts only `init` as one.
- CRLF and a byte-order mark in profile, documents and code, a Latin-1 code file, `|-` titles, `-C` with `\` under `[windows]`; git 2.25 on CI.
- Unit tests in `internal/export` (orders, grouping of links, `Around`) and `internal/diag` (escaping, Mermaid keys).
- `scripts/verify.sh bondstone-v01`.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later. No new git command: the file set, `ls-files` and reads that `check` already runs.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: The same reads as `check` without rules and views: no slower than `check` on the 1,000 documents and 10,000 code files of `TestCheckWithinSeconds`. `Around` is a breadth-first walk over the export, linear in its nodes and links.

**Constraints**:

- **The gate is deterministic** (principle 5): every order is fixed (natural order of ids, then paths byte by byte, then lines), no map is iterated unsorted, text comes from readers that drop CR and byte-order marks, and paths come from the file set with `/`. No network: git sources are read offline at their pins, as for every command but `update`.
- **The engine knows no methodology** (principle 1): the export names types, links and roles as the configuration does, and no text of the command names a method.
- **Behaviour only in capabilities**: [contracts/output.md](contracts/output.md) fixes only messages and edge cases that CMD-graph leaves open.
- **Pins move only by the user's decision.** No component of `library/` changes, so no pin moves.
- **Tag text in tests** only under `testdata/` or `fixtures/` (AGENTS.md).

**Scale/Scope**: 14 requirements (9 planned in CAP-graph, 5 active ones changed), 2 command references, 26 new scripts and 3 changed ones, one new package (`export`), one new file in `diag` and one in `cli`, and small edits in `cli`, `config`, `cmd/bondstone`, the skill, the companion and AGENTS.md.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | The export carries types, links and roles by their names in the configuration; `export` and the writers know no type. |
| 2 | Methods are packs; bridges and adapters connect | Nothing in a pack, bridge or adapter changes. A tool's file is exported as the adapter reads it. |
| 3 | No shared ontology | Roles are exported as the bridges, adapters and profile assign them; no role has meaning in `graph`. |
| 4 | The repository owns its rules | `graph` reads the same configuration, pins and sources as `check`, offline, and judges nothing. |
| 5 | The gate is deterministic | Fixed orders, LF output, `/` in paths, CRLF and byte-order marks ignored by the readers; no network; the same bytes on every platform (REQ-GRA-009). `graph` is no gate: it fails on nothing in the graph. |
| 6 | Living docs edited in place; git is the history | Nothing per change is added; the export reads the working tree only. |
| 7 | Derived content is generated, never written | `graph` writes no view and no file; the diagram is not committed (ADR-073). |
| 8 | Every diagnostic is actionable | Its only diagnostics are those of the configuration, which have hints; a refusal and each command-line error have a hint; `req-gra-` scripts hold *Every diagnostic has a hint*. |
| 9 | Exemptions are explicit and visible | No exemption is read or added. |
| 10 | Strict by default | A wrong configuration stops the export; an unknown id is refused; a bad `--depth` is an error. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-025 (four outcomes by exit status) and ADR-035 (tags and regions by lines and indentation) are followed as written: `graph` maps refusal, configuration and environment to 1, 2 and 3, and regions come from `code.Parse`. ADR-072 and ADR-073 are proposed, and the plan follows them; they are accepted only with the user's agreement. The plan names requirements and repeats none. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one package of pure functions over the graph (`export`), plain types and three writers in `diag`, one command in `cli`, and one flag in `config.Commands`. It reuses `views.Less`, `documents.Check`, `code.Files`, `code.Parse`, `gate.Apply`, `diag.Object` and `WriteRefusal`. The only regions it touches that are tagged for capabilities outside CAP-graph are those of CAP-output (`WriteJSON`, `WriteText`), CAP-configuration (`config.Commands`) and CAP-agents (`TestSkill`), all of which `modifies` lists.

## Project Structure

### Documentation (this feature)

```text
specs/015-graph/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R11
├── data-model.md        # Phase 1: the types and where each value comes from; the states of a run
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   └── output.md        # messages, keys and streams that CMD-graph leaves open
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── export/                  # new
│   ├── export.go            # Whole: nodes, links, regions (REQ-GRA-001 to 003, 009)
│   ├── around.go            # Around (REQ-GRA-004)
│   └── export_test.go
├── diag/
│   ├── graph.go             # new: GraphPart, GraphExport…; writeGraph (005), writeGraphJSON (006), WriteMermaid (007)
│   ├── graph_test.go        # new: escaping, keys
│   ├── diag.go              # Report.Graph
│   ├── report.go            # WriteText hands a graph report to writeGraph
│   └── json.go              # WriteJSON hands a graph report to writeGraphJSON
├── cli/
│   ├── graph.go             # new: runGraph (CMD-graph, REQ-GRA-008), depthOf (REQ-GRA-004)
│   ├── cli.go               # graphName in Commands and Main
│   └── command.go           # hint; --depth; ids; mermaid in writesFormat; streams by format
└── config/commands.go       # {"graph", true}
cmd/bondstone/
├── script_test.go           # hintedScripts += req-gra-; checkHints runs graph again
└── skill_test.go            # only init comes later
testdata/scripts/            # + req-gra-*.txtar (26); req-cfg-022-fixes-for-commands-that-come-later,
                             #   req-rul-018-a-fix-for-a-command-that-does-not-exist-yet,
                             #   req-rul-020-a-fix-that-this-engine-does-not-offer take init
skill/bondstone/SKILL.md, .claude/skills/bondstone/SKILL.md          # mention bondstone graph
companion/spec-kit/extension/by-hand.md, .specify/extensions/bondstone/by-hand.md   # graph exists
docs/capabilities/, docs/cli/, docs/adr/, docs/releases/, CHANGELOG.md, specs/README.md   # statuses; views by gen
AGENTS.md                    # graph in Build and run; checkHints; tests of export; the tag of REQ-GRA-009
```

- **Code tags.** As [R11](research.md#r11-tags) lists.
- **Library and pins.** No component of `library/` changes; this repository and `example/` are unchanged but for their views.
- **Documents.** The last tasks make REQ-GRA-001 to REQ-GRA-009 and CAP-graph active, make CMD-graph experimental and check it and CMD-explain against the code, examples included, and accept ADR-072 and ADR-073 only when the user agrees. The finish step lists the feature in the planned release.

**Structure Decision**: One new package. `export` holds the only new logic: turning the graph into ordered data and cutting a part of it. It depends on `documents`, `code`, `config`, `repo` and `views.Less`, and nothing depends on it but `cli`. Everything else is a seam where the engine already does the same job for another command: a part and its writers in `diag`, a command in `cli`, a flag in `config`.

## Complexity Tracking

No constitution violation; nothing to justify.
