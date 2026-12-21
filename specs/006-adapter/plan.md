# Implementation Plan: Adapter

**Branch**: `build/adapter` | **Date**: 2026-12-09 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/006-adapter/spec.md`

## Summary

This build lets an adapter read one other tool's files as documents of a type that takes a role, by their place alone and without touching them, and ships the library's first adapter, `speckit`, which reads Spec Kit features as changes. The behaviour is that of the 38 requirements under `delivers` and of the references CMD-check, CMD-profile-check, CMD-explain, CMD-pack-test, CMD-packs and CMD-update, which the design already updated.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **A fourth kind of component.** `adapter` joins pack, bridge and preset in every place that walks the kinds: lookup, copies, pins, fingerprints, `packs`, `pack test`. Nothing about finding, pinning or listing a component is new (R1).
- **Its types are ordinary types with a reading.** An adapter's type is a `config.Type` with one new field, `Reading`, that says where its title, status and links are; it has no fields, sections or items. Its own reader takes only the keys of REQ-ADP-002 and reuses the readers of paths, ids, patterns and traits. Adapters join packs as declarers of types for names, roles and views (R2–R4).
- **One branch in the document reader.** A file whose whole path fits an adapter type's place goes to a tool reader instead of `load`: it reads the id from the place, the title from a key or a heading, the status from a key or from files, the links from the frontmatter or one key, and nothing else, so that none of the checks of a pack's documents reaches it (R5–R7).
- **Counts, explain, pack test.** `adapters` in the counts; `explain` says where a tool's files are read; fixtures of adapters run, and a bridge's fixture can use one (R8–R10).
- **This repository** moves its profile onto `speckit@^1.0` and deletes `profile.full.yaml`; its features become nodes (R11).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, as now; nothing new. Tests: `github.com/rogpeppe/go-internal`.

**Storage**: Files only. No command of this build writes a file in the place of an adapter's type; `update` writes only `.bondstone/pins.yaml`.

**Testing**:

- `go test ./...`: about 54 new scripts, 35 `req-adp-*` and one for each new scenario of REQ-CFG-006, 009, 020, 021, 028, 029, 030, 031, REQ-CMP-002, 004, 006, 008, 013, REQ-FXT-001, 003 and REQ-RUL-002, 021; the changed scenarios of REQ-CFG-008, 010 and 031; and `0 adapters` in the 13 scripts that hold the counts;
- `TestThisRepository` and `TestDocumentsOfThisRepository` with the moved profile (REQ-ADP-009 and REQ-CFG-028 *This repository*), `TestPinsOfThisRepository` with the pin of `speckit`, `TestFixturesOfTheLibrary` over `library/adapters/` (REQ-FXT-008);
- unit tests of `PathPattern.Match`, the title from a heading, and the adapter's manifest;
- `TestEveryDiagnosticHasAHint` over the new scripts; `scripts/verify.sh` unchanged.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later, with CI on git 2.25.1 (ADR-030). No new git command.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: A check of 1,000 documents and 10,000 code files under 2 seconds (ADR-027). An adapter type's place is compiled once at load; a tool's body is parsed only when its title is read from a heading, and its derived status reads the files next to it as for every type.

**Constraints**:

- **Deterministic output.** The manifest, a tool's file and the files its status follows from are read through `text.Source`, so CRLF and a byte-order mark change nothing (REQ-ADP-001, 005, 006, 007, 009), and fingerprints already ignore both (REQ-CMP-004).
- **A tool's file is never written** and never reported on but for what REQ-ADP-003 to 008 list ([contract](contracts/documents.md)).
- **Pins move only by the user's decision**: this repository's pin of `speckit` is written by `bondstone update` once the user agrees (AGENTS.md).
- **Tag text in tests** only in fixture files under `testdata/` or `fixtures/` (AGENTS.md).

**Scale/Scope**: 38 requirements (9 planned in CAP-adapters, 29 active ones changed), 6 command references, about 58 new scenarios, 37 of them in CAP-adapters. The library already holds the adapter `speckit` with one fixture; no component of `library/` changes, so `example/` keeps its pins.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | The engine reads an adapter's keys and its type's reading; no tool, file name or status is named in code. Spec Kit lives only in `library/adapters/speckit/`. |
| 2 | Methods are packs; bridges and adapters connect | An adapter has no links and no rules (REQ-ADP-001); the links and rules on its files are those that bridges declare on the role it gives. |
| 3 | No shared ontology | A tool's file takes part in rules only through its type's role and traits; roles of adapters add up with those of bridges and the profile. |
| 4 | The repository owns its rules | An adapter is named by the profile or a preset, taken from `.bondstone/adapters/` or the installed library, and pinned like every component. |
| 5 | The gate is deterministic | Text through `text.Source`; fingerprints unchanged; no network, no model. A tool's status follows from the files of the commit. |
| 6 | Living docs edited in place | Not touched; a tool's change records stay optional, read only when an adapter is named. |
| 7 | Derived content is generated | An adapter's view is read and checked like every view; nothing writes views yet. |
| 8 | Every diagnostic is actionable | Every new `config.invalid` has a hint ([contract](contracts/configuration.md)); diagnostics on a tool's file reuse existing checks, with hints that point at the tool, not at bondstone ([contract](contracts/documents.md)). |
| 9 | Exemptions are explicit and visible | Unchanged; a waiver of a rule on a feature works as on any node. The move of this repository fixes violations in its documents, never by a severity or a waiver. |
| 10 | Strict by default, loosened by the profile | Every key an adapter or its type may not have is an error; a name an adapter may not use is an error before any document is read. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-003, 007, 011, 012, 013, 014, 018, 019, 023, 024, 031 and 033 are followed as written. ADR-008 and ADR-040 are proposed; the build follows them, and only the user accepts them. The plan names requirements and repeats none; the contracts fix only messages and texts the requirements and references leave open. No behaviour was found that no requirement covers. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds no package and no dependency, one field to `Type`, one map to `Model`, one method to `PathPattern` and one branch to the document reader.

## Project Structure

### Documentation (this feature)

```text
specs/006-adapter/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R12
├── data-model.md        # Phase 1: what each package gains
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── configuration.md # config.invalid of adapters and their types
│   ├── documents.md     # what check reports about a tool's file
│   └── commands.md      # profile check, packs, update, explain, pack test
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── config/
│   ├── component.go       # AdapterKind; adapter keys; Tool (REQ-ADP-001, REQ-CFG-010)
│   ├── adapters.go        # new: readAdapterType, Reading (REQ-ADP-002, REQ-CFG-024)
│   ├── pathpattern.go     # Match (REQ-ADP-003, 004)
│   ├── profile.go         # adapters (REQ-CFG-006, 008)
│   ├── copies.go, load.go # adapters found, loaded, counted (REQ-CFG-009, 028, REQ-CMP-002)
│   ├── resolve.go         # scope and roles with adapters (REQ-CFG-020, 021)
│   ├── refnames.go        # an adapter names no link (REQ-CFG-029)
│   ├── lookup.go          # Types, DocumentType over packs and adapters
│   ├── pins.go            # kind adapter (REQ-CMP-005, 006)
│   └── catalogue.go       # packs lists adapters (REQ-CMP-013)
├── documents/
│   ├── find.go            # the places of adapters' types (REQ-DOC-002, REQ-ADP-003)
│   ├── read.go            # a tool's file away from load (REQ-DOC-004, 005)
│   └── tool.go            # new: readTool; id, title, status, links (REQ-ADP-004 to 008, REQ-DOC-007, 010, 011)
├── library/library.go     # Kinds (REQ-CMP-004)
├── pins/pins.go           # kind order (REQ-CMP-008)
├── fixtures/find.go       # adapters folder (REQ-FXT-001, 003)
├── diag/                  # Counts.Adapters; new problems and hints; explain's parts
└── cli/explain.go         # an adapter's type (REQ-RUL-021)
cmd/bondstone/
├── script_test.go         # library copies adapter.yaml
└── repository_test.go     # fixtures of library/adapters
testdata/scripts/          # + req-adp-NNN-*, and the new and changed scenarios of CFG, CMP, FXT, RUL
.bondstone/profile.yaml    # adapters: [speckit@^1.0]; profile.full.yaml deleted; pins.yaml by the user's update
```

- **Code tags.** Each requirement is tagged with `// bondstone: REQ-…` on the code that implements it; REQ-ADP-009 has no code of its own and is held by the library's adapter and `TestThisRepository`, where it is tagged, as REQ-FXT-008 is on `TestFixturesOfTheLibrary`. REQ-RUL-002 needs no code beyond the roles of R2 and is tagged there.
- **Documents.** The last tasks make every requirement under `delivers` active, CAP-adapters active, check that each command reference matches the code, and leave ADR-008 and ADR-040 for the user to accept. `AGENTS.md` names `library/adapters/*` in the `pack test` line and the harness's `library` command copies adapters too. The finish step lists the features in the planned release (R11).

**Structure Decision**: No new package. An adapter is a component and its type a type, so `internal/config` holds them, with the reader of an adapter's type in a file of its own; a tool's file is a document, so `internal/documents` holds its reader, in a file of its own beside `read.go`. Every other change is a kind added to a list or a line added to an output.

## Complexity Tracking

No constitution violation; nothing to justify.
