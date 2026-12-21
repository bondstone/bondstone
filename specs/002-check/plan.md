# Implementation Plan: Check

**Branch**: `build/check` | **Date**: 2026-12-08 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/002-check/spec.md`

## Summary

This build adds `bondstone check`. It checks the configuration as `profile check` does and stops there on an error. Otherwise it reads every document into a graph of nodes and links and reports what the built-in checks of documents, ids, fields and sections, links and supersession find, each problem on its node and with its place. It ends with the number of documents and items it checked. The behaviour is that of REQ-DOC-001 to REQ-DOC-014 and of the changed REQ-OUT-002, REQ-OUT-004 and REQ-OUT-005.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **Files.** The git file set of build `load` grows from `.bondstone/` to the whole tree, with submodules and nested repositories kept apart. Globs, places and id patterns compile into Go regular expressions.
- **Text.** Frontmatter goes through the existing `yamlx`. Bodies are parsed by goldmark as plain CommonMark, behind a small `internal/markdown`.
- **Checks.** One new package, `internal/documents`, reads, fills and checks the graph in five steps. It takes names from a few new lookups on `config.Model`.
- **Output.** Diagnostics gain `node` and `detail`. Reports gain `checked`. `check` and `profile check` share one command function.

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (build `load`, ADR-027).

**Primary Dependencies**:
- `go.yaml.in/yaml/v3` behind `internal/yamlx`, unchanged;
- `github.com/yuin/goldmark`, new, default parser with no extension, behind `internal/markdown` (R1);
- `github.com/rogpeppe/go-internal/testscript`, tests only;
- the standard library otherwise.

**Storage**: Files in the repository, read only. `check` writes nothing.

**Testing**:
- `go test ./...`: one testscript per scenario of the delivered requirements (`req-doc-*`, and the scenarios of `req-out-*` that run `check`), against the real binary in fresh git repositories;
- Go tests for *This repository*, for every check being explained and every diagnostic having a hint;
- unit tables for globs, id and path patterns, and `internal/markdown` (R11).
- `scripts/verify.sh` runs the tests and then `bondstone check` on this repository.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later, with CI on git 2.25.1 (ADR-030).

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: 1,000 documents in well under 2 s, read one after another; the timing test of build `history` measures it (R12).

**Constraints**:
- **Deterministic output.** Byte-identical on every platform. LF and CRLF copies, with or without a byte-order mark, give the same output.
- **Offline.** No network.
- **git.** Only the repository's own `.gitignore` files count. Paths are compared as git records them. Only git 2.25 commands and options are used.
- **Repository.** This repository's own documents pass `check` with no error and no warning.

**Scale/Scope**: This build covers 17 requirements and 2 commands, with 83 scenarios in CAP-documents and the scenarios of CAP-output that run `check`. This repository has 31 decisions, 3 capabilities and 2 commands.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | `internal/documents` sees types, fields, sections, items, links, traits and roles from the model. Pack and type names appear only in fixtures under `testdata/`. |
| 2 | Methods are packs; bridges and adapters connect | Links are found from the model's packs and bridges, roles included (R5). Adapters are out of scope. |
| 3 | No shared ontology: traits and roles | Supersession, statuses and derived statuses come from traits. Link targets by role come from the model's role holders. |
| 4 | The repository owns its rules | Only the configuration in `.bondstone/` that the profile names is read, as in build `load`. |
| 5 | The gate is deterministic | No network. Files come from git, minus the user's own excludes. Text is normalised to UTF-8 and LF, with places unchanged (R1, R3). Paths and globs are compared as bytes (R2). Output is sorted. |
| 6 | Living docs edited in place | Not touched: `check` reads only. |
| 7 | Derived content is generated | Generated files are skipped (REQ-DOC-002). Views are not checked yet. |
| 8 | Every diagnostic is actionable | Every new check is in `diag.Checks` with an explanation, and every diagnostic carries a hint of its own (R10). `fix` is `null`: no command that fixes these exists yet. |
| 9 | Exemptions explicit | Out of scope. |
| 10 | Strict by default | Unknown fields, untyped documents in managed folders and broken links are errors at their default severities. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | All 13 decisions under `decided-by` are followed as written, and none needs superseding. ADR-004, ADR-007 and ADR-031 are still proposed; the build accepts them. This plan names requirements and repeats none. The contract adds only what the reference and REQ-DOC-014 leave open. |

**Result**: PASS. Complexity Tracking is empty.

**Decisions of this plan**: ADR-032 (accepted) records the glob syntax of `not-documents` and `code` (R2), and is listed under `decided-by`. goldmark (R1) needs no decision of its own: ADR-031 records the choice of CommonMark and rejects a parser of our own.

**Settled with the user**: research R8. The scenarios of REQ-DOC-013 put `tasks.md` in the place of `memo`, where it would be read as a document without frontmatter. Their fixtures name `docs/memos/*/tasks.md` under `not-documents`, and CAP-documents does not change.

**Re-check after Phase 1**: PASS. The design adds two packages and some lookups, and no principle is touched.

## Project Structure

### Documentation (this feature)

```text
specs/002-check/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R12
├── data-model.md        # Phase 1: entities by package
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   └── cli-check.md     # command line, output and places beyond CMD-check
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
go.mod, go.sum                 # + github.com/yuin/goldmark
internal/
├── repo/repo.go               # whole tree; gitlinks; Others, InOther (R2)
├── markdown/                  # new: goldmark → top-level blocks, code ranges, tasks (R1)
├── config/
│   ├── paths.go               # + PathGlob.Match (R2)
│   ├── pathpattern.go         # + InPlace, Fits, IDFrom (R6)
│   ├── idpattern.go           # + Match (R6)
│   ├── lifecycle.go           # + FirstStatus, IsFinal
│   └── lookup.go              # new: DocumentType, LinksFrom, LinksTo, ItemTypesOf, Allows (R5)
├── documents/                 # new
│   ├── check.go               # Check: the five steps
│   ├── find.go                # REQ-DOC-002
│   ├── read.go                # REQ-DOC-003, REQ-DOC-004, REQ-DOC-005
│   ├── fields.go              # REQ-DOC-007
│   ├── sections.go            # REQ-DOC-008, REQ-DOC-010
│   ├── items.go               # REQ-DOC-009
│   ├── ids.go                 # REQ-DOC-006
│   ├── links.go               # REQ-DOC-011
│   ├── supersession.go        # REQ-DOC-012
│   ├── derived.go             # REQ-DOC-013
│   └── report.go              # diagnostics with node and detail, REQ-DOC-014
├── diag/                      # + Node, Detail, Checked; the new checks (R10)
└── cli/                       # + check; one shared command function
cmd/bondstone/                 # TestThisRepository runs check; hints test covers req-doc-*
testdata/scripts/              # + req-doc-NNN-<scenario>.txtar, req-out-00[24]-… for check
scripts/verify.sh              # runs bondstone check
```

- **Code tags.** Each requirement is tagged with `// bondstone: REQ-DOC-0NN` on the code that implements it. `CMD-check` is tagged on the command function.
- **Documents.** CMD-check and CAP-output are kept in step with the code. The last tasks activate the requirements and CAP-documents, move CMD-check to experimental, and accept ADR-004, ADR-007 and ADR-031.

**Structure Decision**: One new package for the checks of documents, since they all work on one graph. `internal/markdown` is separate only to keep goldmark behind one door. The other packages grow by a few functions each.

## Complexity Tracking

No constitution violation; nothing to justify.
