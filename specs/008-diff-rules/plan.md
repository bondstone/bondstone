# Implementation Plan: Diff rules

**Branch**: `build/diff-rules` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/008-diff-rules/spec.md`

## Summary

This build runs diff rules in `bondstone check --base[=<rev>]`: it tells which files and nodes the change from the base to the working tree added, modified and deleted, sets each diff rule off by code, paths or nodes, traces changed lines of code to the documents their tags name with a line diff of its own, and reports what `changed`, `traced`, `exists`, `linked` and `any` find, on a node or on the change as a whole. The configuration keeps the selectors of diff requirements and checks their placeholders and their fit; `explain` says what sets a rule off and its trailer; `pack test` runs the library's fixtures with a base, skipping only those whose message carries an exempting trailer. The behaviour is that of the 23 requirements under `delivers` and of the references CMD-check, CMD-explain and CMD-pack-test, which the design already updated.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **The change is computed once, in `internal/history`,** beside the matching it already does: files by blob id first and normalised bytes only where the ids differ, moves paired by content (R2); nodes by `match`, modified by their document's normalised text and its companions, both of which the package has (R3).
- **Lines are compared by a Myers diff of our own** in `internal/code`, and tracing is a few lines over `code.Parse` of each version (R4, R5).
- **Diff rules run in `internal/rules`**, beside node and existence rules, with the evaluator they share: one function per trigger and per requirement, and a `base` key that looks the node up in the change (R6–R8).
- **Output gains one field.** `Diagnostic.Files`; a place with no file is written `change` and sorts first by itself; waivers already do what REQ-CFG-036 asks (R9).
- **Configuration, explain, fixtures** change only where the requirements name them (R10–R12).
- **No edit inside a region tagged for a capability or a command this build does not change**, so that this repository's own check against its base passes without touching CAP-history, CAP-code or other references (R13).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, as now; nothing new. `crypto/sha1` and `crypto/sha256` of the standard library for blob ids. Tests: `github.com/rogpeppe/go-internal`.

**Storage**: Files only. `check --base` writes nothing.

**Testing**:

- `go test ./...`: one script per new scenario, about 59: `req-rul-024` to `034`, the new scenarios of REQ-RUL-018, 020, 021, REQ-CFG-039, 040, REQ-OUT-001, 002, and the changed ones of REQ-FXT-005 and 007; acceptance scripts `acceptance-5-spec-forgotten` and `acceptance-5-spec-updated` on the example, `acceptance-12-two-changes`, `acceptance-12-one-change`, and `acceptance-18-diff-triggers`, `acceptance-18-diff-requirements` and `acceptance-18-diff-selectors`, each with `want.json`; the 29 scripts that compare JSON diagnostics take in `"files": null`.
- Go tests: *This repository* of REQ-RUL-028, which is also acceptance 7, in `cmd/bondstone/repository_test.go`; `TestFixturesOfTheLibrary` with the new skip list (REQ-FXT-008); `TestCheckWithinSeconds` unchanged, since its generated repository already extends `starter-cli`, so the diff rules now run in it (REQ-HIS-013).
- Unit tests: the line diff (a minimal script, ties broken the same way every time), tracing over regions, file changes and moves, trailers of a message.
- `scripts/verify.sh bondstone-v01`: this repository with both diff rules of its profile raised to errors, and its example.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later. No new git command: the file sets of both versions are what `repo.Open` and `repo.AtCommit` already list (ADR-030, ADR-047).

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: REQ-HIS-013: under 5 seconds against a base with 100 changed files, on 1,000 documents and 10,000 code files, now with `starter-cli`'s diff rules. Unchanged files are told by their blob id without reading the base; only changed code files are parsed twice and diffed; the tags of the base are read only when a selector asks `base: {tagged: …}`.

**Constraints**:

- **Deterministic** (principle 5, ADR-047): no `git diff`, no rename detection, no setting read; bytes normalised as REQ-RUL-025 says; ties of the diff broken by a fixed rule; every list sorted by path or id.
- **The current configuration only** at the base (ADR-041), and nodes matched by id (ADR-042).
- **Verify, never merge** (ADR-045): a document counts as changed when its text or a companion differs, whatever the difference.
- **One violation on the change as a whole** (ADR-046), at no file, with every file under `files`.
- **No exemption by trailer** in `check` (out of scope); fixtures that need one are skipped.
- **Pins move only by the user's decision.** A library fixture that fails because a component is wrong is brought to the user before the component changes and is pinned again.
- **Tag text in tests** only under `testdata/` or `fixtures/` (AGENTS.md).

**Scale/Scope**: 23 requirements (11 planned in CAP-rules, 12 active ones changed), 3 command references, about 59 new scenario scripts, 7 acceptance scripts and 1 Go test. 10 library fixtures with a base that were skipped: 7 now run and must pass, and the 3 `exempted` stay skipped.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | Diff rules read selectors, links, roles and traits from the configuration; messages name the rule's selector as written and ids from the documents ([contract](contracts/diagnostics.md)). Trailer keys come from `exempt`, never from the engine. |
| 2 | Methods are packs; bridges and adapters connect | Nothing about a component's shape changes. A bridge's `linked` names its link; the engine follows it generically, inverses included. |
| 3 | No shared ontology | `traced` stands an item for its document by the trait-free notion of item; `living-spec` and `change` are roles the library assigns. |
| 4 | The repository owns its rules | Diff rules come from the components in use and the profile; severities and waivers apply as to every rule. |
| 5 | The gate is deterministic | The diff and the moves are bondstone's own, over git objects and the working tree; line endings and byte-order marks never make a change; output sorted. |
| 6 | Living docs edited in place; git is the history | This build is the check that a change folded itself into its living docs (ADR-045); records stay optional, asked for only by a rule of a preset. |
| 7 | Derived content is generated | Not touched. |
| 8 | Every diagnostic is actionable | Each violation carries the rule's hint, filled in, or the default hint naming `bondstone explain`; `files` says exactly what caused it. |
| 9 | Exemptions are explicit and visible | A diff-rule violation on the change is dropped only by a waiver with `all: true`; trailers wait for the build that shows them in every run. |
| 10 | Strict by default | Diff rules are errors unless their component says otherwise; a requirement no change can satisfy, and a placeholder no violation can fill, are configuration errors. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-035, 041 and 042 are followed as written; ADR-045, 046 and 047, proposed, are followed, and ADR-048 records the line diff (R4); all four are left for the user to accept. The plan names requirements and repeats none; the contracts fix only texts the requirements and references leave open. The user chose where REQ-RUL-034 is tagged (R13); a library fixture that only a change of its component would make pass goes to the user (R14). |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds no package and no dependency: one new file each in `history`, `code`, `rules` and `repo`, one field on `Diagnostic`, two on `Requirement`, and a model method replacing another.

## Project Structure

### Documentation (this feature)

```text
specs/008-diff-rules/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R14
├── data-model.md        # Phase 1: what each package gains
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── commands.md      # check, explain, pack test
│   └── diagnostics.md   # the texts of diff-rule violations and configuration errors
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── repo/
│   └── content.go         # new: Content, the bytes git records, a symbolic link's target included (REQ-RUL-025)
├── history/
│   └── change.go          # new: Changes: files added, modified, deleted, moves; nodes and their base versions (REQ-RUL-025)
├── code/
│   ├── diff.go            # new: the Myers line diff (REQ-RUL-029)
│   └── trace.go           # new: Touched, the ids that a change of a file touches (REQ-RUL-029)
├── rules/
│   ├── diff.go            # new: Diff, triggers, changed, traced, exists, linked, any, violations on the change (REQ-RUL-024, 026, 028, 030–034)
│   ├── select.go          # base in match (REQ-RUL-027)
│   ├── hints.go           # {link} of linked, the default hint of the change (REQ-RUL-018)
│   └── concerns.go        # requirements and links of diff rules (REQ-RUL-021)
├── config/
│   ├── requirements.go    # diff requirements keep Select and Link; min above max; traced of items (REQ-CFG-040)
│   ├── selectors.go       # base inside base (REQ-CFG-040)
│   ├── rules.go           # placeholders of diff rules (REQ-CFG-039)
│   └── severities.go      # ExemptKeys in place of HasActiveDiffRule (REQ-FXT-005)
├── diag/
│   ├── diag.go            # Diagnostic.Files
│   ├── report.go          # the place change (REQ-OUT-001)
│   └── json.go            # files (REQ-OUT-002)
├── fixtures/find.go       # skip on an exempting trailer (REQ-FXT-005)
└── cli/
    ├── check.go           # diff rules after history (REQ-DOC-001)
    ├── explain.go         # Set off by, exempt (REQ-RUL-020)
    └── packtest.go        # pass the exempt keys
cmd/bondstone/
└── repository_test.go     # This repository of REQ-RUL-028; TestFixturesOfTheLibrary's skip list
testdata/scripts/          # + req-rul-024…034, new scenarios of RUL-018/020/021, CFG-039/040, OUT-001/002, FXT-005/007; acceptance-5, 12, 18-diff-*
docs/cli/                  # examples of CMD-check, CMD-explain, CMD-pack-test match the code
AGENTS.md                  # the Go test of this repository's change; where REQ-RUL-034 is tagged
```

- **Code tags.** Each requirement is tagged on the code that implements it. REQ-RUL-034 has no code of its own; as the user chose, it is tagged on `rules.Diff`, which runs every diff rule beside the node rules, and AGENTS.md names it (R13).
- **Documents.** The last tasks make every planned requirement under `delivers` active, check each command reference against the code, and leave ADR-045, 046, 047 and 048 for the user to accept. The finish step lists the feature in the planned release.

**Structure Decision**: No new package. What changed between two versions belongs with the matching that `history` already does, and reuses its `match`, `companions` and normalised sources; lines and tags belong to `code`; triggers and requirements to `rules`, which owns the evaluator and selectors. Each lands in a new file, so that no region tagged for a capability this build does not modify is edited (R13).

## Complexity Tracking

No constitution violation; nothing to justify.
