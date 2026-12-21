# Implementation Plan: Code

**Branch**: `build/code` | **Date**: 2026-12-09 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/004-code/spec.md`

## Summary

This build makes `bondstone check` read the code tags in the files that the profile names as code, give each tag its region, and report tags that name no node, a node that is not code-traceable or a retired one, tags that cover no code, and nodes whose status needs code that no tag covering code names. The behaviour is that of the 9 requirements under `delivers` (REQ-TAG-001 to 007, REQ-DOC-001, REQ-OUT-005) and of the reference CMD-check.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **One new package, `internal/code`.** A pure reader, `Parse(bytes, marks)`, gives a file's lines, tags and regions from lines and indentation alone (ADR-035). It reads bytes, not UTF-8, ends lines at LF only, and drops a byte-order mark, so every encoding that writes ASCII as ASCII and every line ending read alike. `Check(repo, model, graph)` finds the code files in the git file set, parses each, and reports the five checks against the graph of documents.
- **Wiring.** `documents.Check` returns its graph; `runCheck` adds the code diagnostics to those of the documents before `gate.Apply`. Severities, locks and waivers apply with nothing new: `code.uncovered` starts at the type's severity, and the gate replaces it only when a preset or the profile sets one.
- **Explanations.** Five entries in the engine's list of checks.
- **Tests.** One testscript per scenario of CAP-code, but those of REQ-TAG-004, whose regions no command shows yet: they are a Go test over fixtures in `internal/code/testdata/`.

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: Unchanged. `internal/code` uses only the standard library; tests use `github.com/rogpeppe/go-internal` (`testscript`, `txtar`), already a test dependency.

**Storage**: Files only. `check` reads code files through the git file set and writes nothing.

**Testing**:
- `go test ./...`: 35 new scripts `req-tag-*` for REQ-TAG-001, 002, 003, 005, 006 and 007, with the real binary;
- `TestRegions` in `internal/code`, one case per scenario of REQ-TAG-004 (9), fixtures in `internal/code/testdata/regions/`;
- `TestEveryCheckIsExplained` and `TestEveryDiagnosticHasAHint` extended to the new checks and scripts; `TestDocumentsOfThisRepository` now covers this repository's code; the example's copy in `TestPinsOfThisRepository` also runs `check`.
- `scripts/verify.sh` unchanged.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later, with CI on git 2.25.1 (ADR-030). The symbolic-link scenario skips where the platform has none.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: A commit hook on ten thousand files (ADR-035): each code file is read once and scanned line by line; no parser, no regular expression per line.

**Constraints**:
- **Deterministic output.** CRLF, mixed line endings and a byte-order mark give the same tags, regions, places and output (REQ-TAG-003). Columns count bytes, so no decoding is needed.
- **git.** No new git command: code files come from the file set that `repo.Open` already lists (ADR-030).
- **Tag text in tests** only in fixture files under `testdata/`, which the profile excludes from code (AGENTS.md).

**Scale/Scope**: 9 requirements and 1 command. CAP-code has 44 scenarios. This repository holds about 70 active requirements and 4 experimental commands, all of them already tagged; its example 4 requirements, all tagged.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | The engine sees `code-traceable`, its statuses and ids; no type, pack or id scheme is named in code. `bondstone:` is the engine's own mark. |
| 2 | Methods are packs; bridges and adapters connect | Unchanged. Which types need code, in which statuses and how severely is the packs' (ADR-005). |
| 3 | No shared ontology | Coverage comes from the trait only. |
| 4 | The repository owns its rules | What is code, and which extra comment marks count, is in the profile; nothing is code without `code.include`. |
| 5 | The gate is deterministic | Code is read as bytes, lines end at LF and a byte-order mark is dropped, so line endings never count (R3). A CR alone ends no line in code, as in git (ADR-035); code is not a document or configuration, so the rule that those are UTF-8 does not apply to it. No network, no date. |
| 6 | Living docs edited in place | Not touched. |
| 7 | Derived content is generated | Not touched. |
| 8 | Every diagnostic is actionable | Each of the five checks has an explanation, and every diagnostic a place, a hint and, where it helps, the id under `detail`. `fix` is `null`: no command fixes a tag ([contract](contracts/diagnostics.md)). |
| 9 | Exemptions are explicit and visible | A code diagnostic lies on its file, or for `code.uncovered` on its node, so a waiver names exactly what it drops. |
| 10 | Strict by default, loosened by the profile | An unknown or untraceable id is an error. A profile without `code.include` finds every node that needs code uncovered instead of passing. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-020, ADR-030 and ADR-032 are followed as written. ADR-005 and ADR-035 are proposed; the build follows them and accepts them. No other choice is needed, so nothing is superseded. This plan names requirements and repeats none; the contract adds only texts the reference leaves open. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one package and changes no principle.

## Project Structure

### Documentation (this feature)

```text
specs/004-code/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R9
├── data-model.md        # Phase 1: entities by package
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   └── diagnostics.md   # the five checks: places, messages, hints
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── code/                      # new
│   ├── lines.go               # bytes to lines, byte-order mark, LF, indentation (REQ-TAG-003)
│   ├── tags.go                # marks, Marks, tag lines and ids (REQ-TAG-002)
│   ├── regions.go             # groups, whole file, region ends (REQ-TAG-004)
│   ├── parse.go               # Parse: lines, tags, regions
│   ├── files.go               # Files: the code of the file set (REQ-TAG-001)
│   ├── check.go               # Check: ids (REQ-TAG-005), empty regions (REQ-TAG-006), coverage (REQ-TAG-007)
│   ├── regions_test.go        # TestRegions: the scenarios of REQ-TAG-004
│   └── testdata/regions/      # one fixture per scenario
├── documents/check.go         # Check returns *Graph; Graph.IDs
├── diag/checks.go             # five code.* checks (REQ-OUT-005)
└── cli/check.go               # code.Check after documents.Check (REQ-DOC-001)
cmd/bondstone/
├── hints_test.go              # + req-tag-*.txtar
└── repository_test.go         # the example's copy is also checked
internal/diag/checks_test.go   # + the five checks; code.uncovered explains its default
testdata/scripts/              # + req-tag-NNN-<scenario>.txtar
```

- **Code tags.** Each requirement is tagged with `// bondstone: REQ-…` on the code that implements it, as the file list shows.
- **Documents.** The last tasks make REQ-TAG-001 to 007 and CAP-code active, keep CMD-check, CAP-documents and CAP-output in step with the code, and accept ADR-005 and ADR-035. `AGENTS.md` lists `TestRegions` among the Go tests that stand for scenarios.

**Structure Decision**: `internal/code` holds everything about code, with its reader kept free of the repository and the graph, so that the builds that trace a diff to nodes reuse it unchanged. The graph stays in `internal/documents`, which only returns it.

## Complexity Tracking

No constitution violation; nothing to justify.
