# Implementation Plan: Views

**Branch**: `build/views` | **Date**: 2026-12-11 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/010-views/spec.md`

## Summary

This build adds `bondstone gen`, which writes the views that packs, bridges, adapters and the profile declare: tables, trees and matrices of the nodes, as committed Markdown in one fixed layout, the same bytes on every machine. `check` makes every view as `gen` would, compares it with its file without counting line endings, a byte-order mark or the last LF, and reports `view.missing`, `view.stale`, `view.orphan` and `view.blocked`, offering `bondstone gen` where it helps. `profile check` rejects views that could never show anything, and `pack test` writes the views of each state of a fixture before committing it. The behaviour is that of the 19 requirements under `delivers` and of the references CMD-gen, CMD-check, CMD-pack-test and CMD-rules, which the design already wrote.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **One new package, `views`**, makes the text of each view, judges each view's file, finds orphans, and writes and deletes. The first line of a generated file is parsed in `text`, which `documents` uses too (R1).
- **The loader records what a view's names stand for**, as it does for a requirement's link, so a view follows the resolved links (R2).
- **The text is made from the graph alone**: selection through the exported `rules.Match`, a small link walk of its own that keeps ids that name no node, natural order, three layout functions, and GitHub anchors from a new `markdown.Headings` (R3, R4).
- **A file's state comes from the file set** that `repo` already lists; only for a view whose file is not there does git say, on a temporary index, whether `.gitignore` ignores it (R5, R6).
- **`check` calls `views.Check` after the rules**, and the gate does the rest (R8). **`gen` shares its loading with `check`**, deletes orphans before it writes, and writes with `os.WriteFile`, so no git setting can change a byte (R9, R10).
- **Configuration, fixtures, built-in checks, this repository and its example** change only where the requirements name them (R11 to R14). The two Go tests that must change in regions of unchanged capabilities are committed with the trailer the user agreed to (R14).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark` (now also for the shown text of headings), `github.com/pelletier/go-toml/v2`, as now; nothing new. Tests: `github.com/rogpeppe/go-internal`.

**Storage**: Files only. `gen` writes and deletes view files, only generated ones; `check` writes nothing.

**Testing**:

- `go test ./...`: one script per scenario of REQ-VEW-001 to REQ-VEW-014, REQ-CFG-041 and the new scenarios of REQ-FXT-003, about 65; acceptance 1, 2, 3, 10 (its views) and 16 as scripts `acceptance-<n>-<part>`, each with `want.json`.
- Go tests: `TestViewsOfThisRepository` (new, *This repository* of REQ-VEW-013); `TestDocumentsOfThisRepository` skips generated files; `TestCheckWithinSeconds` runs `gen` before each commit; `TestEveryCheckIsExplained` and `TestEveryDiagnosticHasAHint` cover the four checks; `TestFixturesOfTheLibrary` runs every fixture with its views.
- Unit tests: `text.GeneratedView`, `markdown.Headings`, `repo.Ignored`, and in `views` the natural order, cells, paths, percent-encoding and anchors.
- Scripts of other capabilities whose repositories now lack their views run `exec bondstone gen` before they commit and check (R14).
- `scripts/verify.sh bondstone-v01`.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later. New git use, only when a view's file is not in the file set: `hash-object --stdin`, `update-index --add --index-info` on a temporary index named by `GIT_INDEX_FILE`, and `ls-files -z -c -i --exclude-per-directory=.gitignore` (R6). CI already runs the tests on all three systems and on git 2.25.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: REQ-HIS-013, unchanged: under 2 seconds without a base and 5 against one, on 1,000 documents and 10,000 code files, now with every view made and compared. Making a view is a pass over the selected nodes; orphans cost one first line per Markdown file.

**Constraints**:

- **Deterministic** (principle 5, ADR-054, ADR-055): the text of a view depends only on the graph and the configuration; written LF only and without a byte-order mark; compared as text is read everywhere else.
- **Never over a file that is not generated** (REQ-VEW-010): only a file whose first line is the exact line of REQ-VEW-001 is written over or deleted.
- **No edit inside a region tagged for a capability or a command this build does not modify** (CAP-rules, CAP-history, CAP-code, CAP-components, CAP-exemptions, CAP-adapters), but the two Go tests the user agreed to exempt with a trailer (R14). `rules.Match` is called, never edited.
- **Pins move only by the user's decision.** No component of `library/` is expected to change; one whose fixtures or views would need a change goes to the user first.
- **Tag text in tests** only under `testdata/` or `fixtures/`, but on the Go tests of requirements without code of their own (AGENTS.md).

**Scale/Scope**: 19 requirements (14 of CAP-views, 1 of CAP-configuration planned; 4 active ones changed), 4 command references, about 65 new scripts and 8 acceptance scripts, 1 new Go test and 4 changed. Every script of another capability that fails only for a missing view runs `gen`.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | Layout, links and anchors are generic; every name in a view and in its texts comes from the configuration ([contract](contracts/diagnostics.md)). |
| 2 | Methods are packs; bridges and adapters connect | No component changes. A view across packs stays in its bridge; a view of an adapter's type links to the tool's file. |
| 3 | No shared ontology | Views select by types, roles and the other keys of a selector; REQ-CFG-041 reasons on link ends and role holders, nothing named. |
| 4 | The repository owns its rules | Views come from components in use and the profile, pinned as before; severities and waivers apply to the checks of views as to any. |
| 5 | The gate is deterministic | Text from the graph and configuration only, natural order, LF only, no byte-order mark; compared ignoring line endings, a byte-order mark and the last LF; `.gitignore` judged by git from the repository's own files only. |
| 6 | Living docs edited in place; git is the history | Views are committed, and a merge conflict in one is resolved by `gen`. |
| 7 | Derived content is generated, never written | This build: `gen` writes views, `check` fails on a missing, stale or left-over one. |
| 8 | Every diagnostic is actionable | Each check of views names its file and view, has a hint, and offers `bondstone gen` where it resolves it; `view.blocked` says what to move. |
| 9 | Exemptions are explicit and visible | Not touched; a waiver of a view check is judged as any other. |
| 10 | Strict by default | A view that could never show anything is a configuration error; a file at a view's place is never overwritten. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-030, ADR-031 and ADR-037 are followed as written; ADR-006, ADR-054 and ADR-055, proposed, are followed; ADR-056 (R6) records this plan's choice; all four are left for the user to accept. The plan names requirements and repeats none; the contracts fix only texts the requirements and references leave open. The trailer for two behaviour-neutral test edits in regions of unchanged capabilities is the user's decision (R14). |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one package (`views`), three small functions in `text`, `markdown` and `repo`, records of resolved names in `config`, one file for REQ-CFG-041, a `gen` command and its output part, a `GenFunc` for fixtures, and four built-in checks. It edits no code tagged for CAP-rules, CAP-history, CAP-code, CAP-components, CAP-exemptions or CAP-adapters, but the two tests the user agreed to.

## Project Structure

### Documentation (this feature)

```text
specs/010-views/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R15
├── data-model.md        # Phase 1: what each package gains
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── commands.md      # gen, check, pack test, rules, explain
│   └── diagnostics.md   # the four checks of views, the lines of gen, the configuration of views
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── text/
│   └── generated.go       # new: GeneratedLine, GeneratedView (REQ-VEW-001)
├── markdown/
│   └── headings.go        # new: Headings, the shown text of every heading (REQ-VEW-006)
├── repo/
│   └── ignored.go         # new: Ignored, on a temporary index (REQ-VEW-008)
├── views/                 # new package
│   ├── make.go            # Make: selection, values, the three layouts (REQ-VEW-002 to 005)
│   ├── links.go           # links, paths, percent-encoding, anchors (REQ-VEW-006)
│   ├── order.go           # Less, the natural order; reverse (REQ-VEW-007)
│   ├── state.go           # Judge, Orphans (REQ-VEW-008 to 010)
│   ├── check.go           # Check: the diagnostics of views (REQ-VEW-008 to 010)
│   └── gen.go             # Gen: delete, then write (REQ-VEW-011)
├── config/
│   ├── views.go           # records the LinkRefs of columns, follow and path
│   ├── viewfit.go         # new: fitViews (REQ-CFG-041)
│   └── commands.go        # gen is built
├── documents/find.go      # generated() through text.GeneratedView (REQ-DOC-002)
├── diag/
│   ├── checks.go          # view.missing, view.stale, view.orphan, view.blocked (REQ-OUT-005); ProblemViewFit and its hint
│   ├── diag.go            # GenPart, GenChange, ViewCounts
│   ├── report.go          # the text of gen (REQ-VEW-011)
│   └── json.go            # changes and views of gen (REQ-VEW-012)
├── fixtures/
│   ├── find.go, read.go   # Gen true unless gen: false; GenFunc through Run
│   └── repo.go            # build writes the views of each state before committing it (REQ-FXT-003)
└── cli/
    ├── gen.go             # new: runGen, genRepo (CMD-gen)
    ├── check.go           # checkRepo calls views.Check
    ├── packtest.go        # passes the GenFunc
    ├── cli.go             # dispatches gen; usage lists it
    └── command.go         # the hint of gen
cmd/bondstone/
├── repository_test.go     # TestViewsOfThisRepository (new); TestDocumentsOfThisRepository; TestCheckWithinSeconds
└── generated_test.go      # unchanged
testdata/scripts/          # + req-vew-001…014, req-cfg-041, req-fxt-003 (views), acceptance-1/2/3/10/16-*; gen in scripts that need their views
docs/adr/, docs/capabilities/, docs/cli/, docs/releases/, docs/bugs/, CHANGELOG.md, specs/README.md   # the views of this repository, written by gen
example/docs/              # the views of the example, written by gen
docs/cli/                  # examples of CMD-gen, CMD-check, CMD-pack-test, CMD-rules match the code
companion/spec-kit/extension/by-hand.md, .specify/extensions/bondstone/by-hand.md   # gen exists
AGENTS.md                  # bondstone gen; the git commands of views; tags of REQ-VEW-013 and REQ-VEW-014
```

- **Code tags.** Each requirement is tagged on the code that implements it: REQ-VEW-001 on `text.GeneratedView` and `GeneratedLine`, REQ-VEW-002 to 007 in `views/make.go`, `links.go` and `order.go`, REQ-VEW-008 to 010 on `Judge`, `Orphans`, `Check` and `repo.Ignored`, REQ-VEW-011 on `views.Gen` and `runGen`, REQ-VEW-012 on the JSON of gen, REQ-CFG-041 on `fitViews`, REQ-DOC-002 stays on `generated`, REQ-FXT-003 on `build`, REQ-OUT-005 on the checks. REQ-VEW-013 is tagged on `TestViewsOfThisRepository`, and REQ-VEW-014 with REQ-VEW-004 on the tree layout, since neither has code of its own; AGENTS.md says so. REQ-DOC-001 is held by the call in `checkRepo`, which is wiring.
- **Library.** No component is expected to change, so no pin moves. A fixture that fails because its component is wrong goes to the user first.
- **Documents.** The last tasks make every planned requirement under `delivers` active and CAP-views active, move CMD-gen to experimental, check each command reference against the code, and leave ADR-006, ADR-054 and ADR-055 for the user to accept. The finish step lists the feature in the planned release. The commit that edits `TestDocumentsOfThisRepository` and `TestCheckWithinSeconds` carries `Spec-Impact: [CAP-adapters, CAP-history] <reason>`, which the user agreed to on 2026-12-11.

**Structure Decision**: One new package, `views`, since a view reads the graph and the configuration and is used by three commands; it sits beside `rules`, whose exported `Match` it calls. The first line of a generated file goes to `text`, the headings to `markdown` and the question to git to `repo`, each where the code it extends lives, so that no package depends on `views` but `cli`.

## Complexity Tracking

No constitution violation; nothing to justify.
