# Implementation Plan: History

**Branch**: `build/history` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/007-history/spec.md`

## Summary

This build lets `bondstone check --base[=<rev>]` compare the repository with a base commit: it finds the base from git history alone, reads it with the configuration of the working tree, matches each node with its base version by id, and reports new nodes in a status not allowed for new ones, steps that the lifecycle does not allow, nodes deleted before their lifecycle ends, changed immutable documents and their companions, and the nodes whose base cannot be read. Fixtures with a base run through the same check. The behaviour is that of the 24 requirements under `delivers` and of the references CMD-check, CMD-pack-test and CMD-rules, which the design already updated.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **The base is a file set at a commit, read by the document reader that exists.** `repo.AtCommit` lists the commit's tree and reads blobs through one `git cat-file --batch`; `documents.Check` on it, with the current model, gives the base graph, so places, managed folders, other repositories, symbolic links, UTF-8, line endings and derived statuses are those of the working tree by construction (R1).
- **The base commit is a few plumbing commands** of git 2.25: `rev-parse`, `for-each-ref`, `symbolic-ref`, `merge-base` (R2). `--base` is taken out of the arguments before the flag parser (R3).
- **One new package, `internal/history`,** compares the two graphs: match by id, then path (R5); new status, steps and deletions from the type's lifecycle (R6); immutability by field values, body text and companions, first difference only (R7, R8); unreadable base versions with the base read's own reasons (R9).
- **Around it**: five checks in `diag`, `waiver.unused` silent for `history.*`, the `Compared with` line and `base` in JSON (R10); fixtures with a base commit both trees and are skipped only when the head has an active diff rule (R11); `verify.sh` and CI check against the base, and a Go test times a generated repository (R12).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, as now; nothing new. Tests: `github.com/rogpeppe/go-internal`.

**Storage**: Files only. `check --base` writes nothing; `pack test` writes only in its temporary folders, as now.

**Testing**:

- `go test ./...`: one script per scenario of REQ-HIS-001 to 012, `req-his-NNN-*.txtar`, 68 in all, some with clones, remotes, a shallow clone, `core.autocrlf` and symbolic links made by `exec git` in the script; the new scenarios of REQ-CFG-037 (*A check of history*), REQ-FXT-003 (*A fixture with a base*, *A base with CRLF and a byte-order mark*), REQ-FXT-005 (*A preset with diff rules*, *A diff rule that is ignored*), and the changed ones of REQ-FXT-001, 002, 005 and 007; `acceptance-15-start-statuses.txtar` with `want.json`;
- `TestCheckWithinSeconds` (REQ-HIS-013, acceptance 20) on a generated repository; `TestFixturesOfTheLibrary`, where the library's fixtures with a base now run (REQ-FXT-008); `TestEveryCheckIsExplained` and `TestEveryDiagnosticHasAHint` with the five checks and the CAP-history scripts (REQ-OUT-005);
- unit tests of `FindBase`'s choice between two copies, `reachable`, and the comparison of frontmatter values;
- `scripts/verify.sh` checks this repository and its example against the base.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later, with CI on git 2.25.1 (ADR-030). New git commands: `ls-tree -r -z --full-tree`, `cat-file --batch`, `merge-base [--is-ancestor]`, `for-each-ref --format=%(upstream)`, `symbolic-ref -q`, `rev-parse --is-shallow-repository`; all in 2.25.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: REQ-HIS-013: under 2 seconds without a base and under 5 seconds with one, on 1,000 documents and 10,000 code files. At the base only documents are read, through one batch process; code is not read there.

**Constraints**:

- **Deterministic.** Only git objects and refs are read for the base; no network, no setting changes the base commit or a blob's bytes (REQ-HIS-001, 005). Text goes through `text.Source` on both sides, so line endings and byte-order marks never count.
- **The current configuration only.** Nothing of the base's `.bondstone/` is read (REQ-HIS-004, ADR-041).
- **No change to the working tree's reader.** `documents` runs unchanged on the base; no existing scenario's output changes, but for `base: null` in `check --format json`, which the scripts that compare JSON take in.
- **Pins move only by the user's decision**; no component of `library/` changes, so nothing is pinned again.
- **Tag text in tests** only in fixture files under `testdata/` or `fixtures/` (AGENTS.md).

**Scale/Scope**: 24 requirements (13 planned in CAP-history, 11 active ones changed), 3 command references, about 78 new scenario scripts. 15 library fixtures with a base start to run and must pass (`adr`, `bug`, `capability`, `cli`, `release`, `change-adr`); the 10 of `bug-capability`, `change-capability`, `starter` and `starter-cli` stay skipped.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | The checks read lifecycles, `immutable`, `derived-status` and `supersedable` from the configuration; every text names statuses, types and fields from it ([contract](contracts/diagnostics.md)). The reference's example hint that named a decision and a command is rewritten generically. |
| 2 | Methods are packs; bridges and adapters connect | Nothing about a pack, bridge or adapter changes. An adapter's types are left out of the start-status and step checks, as the requirements say. |
| 3 | No shared ontology | History rests on traits only: lifecycle, immutable, derived-status, supersedable. |
| 4 | The repository owns its rules | The base is read with the repository's current configuration and pins; severities and waivers apply to `history.*` as to every check. |
| 5 | The gate is deterministic | The base commit comes from refs and the merge base; blobs are read raw from git objects; text through `text.Source`; no network, no model. |
| 6 | Living docs edited in place; git is the history | This build is that principle at work: git history is the record, compared by id. |
| 7 | Derived content is generated | Not touched. |
| 8 | Every diagnostic is actionable | Each of the five checks has a hint; each environment error says what is missing and what helps ([contracts](contracts/commands.md)). |
| 9 | Exemptions are explicit and visible | A waiver of `history.*` drops its violations and is never reported unused (REQ-CFG-037); an unreadable base is listed as info, never silently skipped. |
| 10 | Strict by default, loosened by the profile | New checks are errors, but for `history.deleted` (warn) and `history.unreadable-base` (info), as the requirements give; the profile may change their severities. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-018, 025 and 030 are followed as written. ADR-009, 041, 042 and 043 are proposed, and ADR-044 records how the base is read (R1); the build follows them, and only the user accepts them. The plan names requirements and repeats none; the contracts fix only texts that the requirements and references leave open. No behaviour was found that no requirement covers; the two points research leaves to the user follow the requirements as written. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one package, one constructor and one function to `repo`, one field to `Report`, one method to `Model`, and no dependency.

## Project Structure

### Documentation (this feature)

```text
specs/007-history/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R12
├── data-model.md        # Phase 1: what each package gains
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── commands.md      # check --base, its errors, pack test, rules
│   └── diagnostics.md   # the texts of the five checks
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── repo/
│   ├── commit.go          # new: AtCommit, the batch reader, Close (REQ-HIS-005)
│   ├── base.go            # new: Base, FindBase (REQ-HIS-001, 002, 003)
│   └── repo.go            # Read and Present at a commit; Entry.Object
├── history/               # new package
│   ├── history.go         # Check; matching (REQ-HIS-004, 006, 012)
│   ├── lifecycle.go       # new status, steps, deletions (REQ-HIS-007, 008, 009)
│   └── immutable.go       # fields, body, companions (REQ-HIS-010, 011)
├── diag/
│   ├── checks.go          # the five checks (REQ-OUT-005)
│   ├── report.go, json.go # Base, Compared with, base (REQ-HIS-001)
├── gate/gate.go           # waiver.unused and history.* (REQ-CFG-037)
├── config/severities.go   # HasActiveDiffRule (REQ-FXT-005)
├── fixtures/
│   ├── read.go            # base/ needs a profile (REQ-FXT-002)
│   ├── repo.go            # commit base, then head (REQ-FXT-003)
│   └── find.go            # skip only with diff rules; CheckFunc with a base (REQ-FXT-004, 005, 007)
└── cli/
    ├── command.go         # --base[=<rev>] (REQ-HIS-001)
    ├── check.go           # base found, read and compared (REQ-DOC-001, REQ-OUT-004)
    └── packtest.go        # the check of a fixture with its base
cmd/bondstone/
├── repository_test.go     # TestCheckWithinSeconds (REQ-HIS-013)
└── script_test.go         # nothing new expected; a harness command only if a script needs one
testdata/scripts/          # + req-his-NNN-*, acceptance-15-start-statuses, and the new and changed scenarios of CFG, FXT
scripts/verify.sh          # check --base, the example against its base
.github/workflows/ci.yml   # the base of a pull request, none from the target branch
AGENTS.md                  # check --base, verify.sh, TestCheckWithinSeconds
docs/cli/CMD-check.md      # example hints as the contract gives them
```

- **Code tags.** Each requirement is tagged with `// bondstone: REQ-…` on the code that implements it. REQ-HIS-013 has no code of its own and is tagged on `TestCheckWithinSeconds`, as REQ-FXT-008 is on `TestFixturesOfTheLibrary`; AGENTS.md names it among those exceptions. REQ-HIS-004 is tagged where the base graph is read with the current model.
- **Documents.** The last tasks make every requirement under `delivers` active, CAP-history active, check that each command reference matches the code, and leave ADR-009, 041, 042, 043 and 044 for the user to accept. The finish step lists the feature in the planned release.

**Structure Decision**: One new package, `internal/history`, for the comparison of two graphs, since it belongs to neither the reader nor the gate. Reading a commit and finding the base are git, so they live in `internal/repo` beside the working tree's file set. Everything else is a line added where the existing code already decides: the gate, the report, the fixture runner, the command line.

## Complexity Tracking

No constitution violation; nothing to justify.
