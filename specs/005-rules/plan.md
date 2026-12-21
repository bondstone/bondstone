# Implementation Plan: Rules

**Branch**: `build/rules` | **Date**: 2026-12-09 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/005-rules/spec.md`

## Summary

This build makes `bondstone check` run the node rules and existence rules of the packs, bridges and presets in use and of the profile, with a filled-in hint for every violation and a fix where this engine has its command; adds `bondstone rules`, which lists every rule and built-in check with the severity in force, `bondstone explain`, which says what a rule, a type or a check asks, and `bondstone pack test`, which runs a component's fixtures without a base. The behaviour is that of the 40 requirements under `delivers` and of the references CMD-check, CMD-profile-check, CMD-rules, CMD-explain and CMD-pack-test.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **The configuration keeps rules typed.** The loader already reads and resolves every rule; it now keeps each requirement's parts as typed fields, records what a link name resolved to, and adds the checks of REQ-CFG-022 (the commands a fix may name), REQ-CFG-039 (placeholders each requirement gives) and REQ-CFG-040 (parts that fit).
- **One new package runs the rules.** `internal/rules` matches selectors against the graph's nodes, evaluates each requirement, reads structured files by their text (JSON and YAML with what is already here, TOML with one new library), runs existence rules on the git file set, and fills in hints and fixes. The graph gives it each node's text and sections; the code gives it the ids that tags covering code name. Its diagnostics go through `gate` with every other, so severities and waivers need nothing new.
- **Three commands.** `rules` and `explain` read the model only. `pack test`, in a second new package `internal/fixtures`, copies each fixture's head into a git repository of its own with git settings of its own, runs the same `checkRepo` as `check` with the component's source as a second library that needs no pin, and pairs what it expects with what is reported.
- **Output.** `fix` becomes a list of arguments in JSON and ` Fix: …` after the hint in text (ADR-036, ADR-037).
- **Tests.** One testscript per scenario, one harness command more (`source`), and a Go test that runs every fixture of `library/`.

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: `go.yaml.in/yaml/v3` and `github.com/yuin/goldmark`, as now. New: `github.com/pelletier/go-toml/v2`, for TOML files that a `file` requirement reads, whose parser keeps the text of a value as written (R7, ADR-038). ADR-039, proposed, adds it to the libraries that ADR-027 names. Tests: `github.com/rogpeppe/go-internal`, as now.

**Storage**: Files only. `check`, `rules` and `explain` write nothing. `pack test` writes only below the system's temporary folder, and removes what it wrote.

**Testing**:
- `go test ./...`: about 110 new scripts, `req-rul-*` (78), `req-fxt-*` (20), and those of REQ-CFG-022, 037, 039, 040 and REQ-OUT-001, 002 that the design of this build added or changed;
- `TestFixturesOfTheLibrary` (REQ-FXT-008), and `TestThisRepository`, `TestDocumentsOfThisRepository` and the example's copy in `TestPinsOfThisRepository` with the rules running;
- `TestEveryDiagnosticHasAHint` over `req-rul-*` and `req-fxt-*` too, rerunning `rules`, `explain` and `pack test`; `TestEveryCheckIsExplained` with `Varies`;
- unit tests of `Match`, `Concerns`, the quoting of a fix and the pairing of fixtures;
- `scripts/verify.sh` unchanged.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later, with CI on git 2.25.1 (ADR-030). `pack test` uses only `init --template`, `add -A`, `commit --no-verify`, `-c` and `GIT_CONFIG_NOSYSTEM`, all in git 2.25; it makes git's read-only objects writable before removing them, for Windows.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: A check of 1,000 documents and 10,000 code files under 2 seconds (ADR-027). Each rule walks the nodes once; patterns are compiled once at load; the inverse of every link is indexed once per check; structured files are read only for the nodes a `file` rule selects. `pack test` runs fixtures one after another, each a `git init` and a commit; the library's 37 fixtures without a base take a few seconds.

**Constraints**:
- **Deterministic output.** CRLF and a byte-order mark in the profile, manifests, documents, structured files and `fixture.yaml` give the same output (REQ-RUL-001, 011, 015, REQ-FXT-002): all of them are read through `text.Source`. No result depends on the order of maps.
- **git.** No new git command in `check`; the file set of `repo.Open` serves existence rules and structured files (ADR-030). `pack test` keeps the user's and the system's git configuration out of the fixture's repository (REQ-FXT-006).
- **Tag text in tests** only in fixture files under `testdata/` or `fixtures/` (AGENTS.md).

**Scale/Scope**: 40 requirements, 5 commands (2 changed, 3 new), 99 scenarios in CAP-rules and CAP-fixtures. The library holds 22 node rules, 5 diff rules and 62 fixtures, 25 of them with a base. This repository and its example already run under `starter-cli` and their own profiles.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | Rules are evaluated from selectors, requirements, traits and roles; no type, pack, status or id scheme is named in code. `explain` reads types from the model. |
| 2 | Methods are packs; bridges and adapters connect | Rules stay in their components; the engine only runs them. `pack test` takes the component's source without the component knowing of it. |
| 3 | No shared ontology | Selectors read roles through `RoleHolders` and traits through the type; nothing else is assumed. |
| 4 | The repository owns its rules | Every rule run comes from a component in use, pinned, or from the profile. Fixtures live beside the component they test. |
| 5 | The gate is deterministic | Every file is read through `text.Source` (UTF-8, no byte-order mark, LF). A structured value compares by its text, not by a parser's type (ADR-038). No network, no model; the date only judges waivers, and a fixture has its own. `pack test` fixes author, committer and dates of the fixture's commit and keeps the user's git configuration out. |
| 6 | Living docs edited in place | Not touched. |
| 7 | Derived content is generated | Not touched; `gen` of a fixture changes nothing until views are written. |
| 8 | Every diagnostic is actionable | Every violation has a place, the rule's full name, a hint filled in or the default hint that names `bondstone explain <rule>`, and a fix where one command of this engine resolves it ([contract](contracts/violations.md)). Every new `config.invalid` has a hint ([contract](contracts/configuration.md)). |
| 9 | Exemptions are explicit and visible | A waiver of a node or existence rule now drops its violations and is reported when it drops none; exemptions and known violations are not part of this build. |
| 10 | Strict by default, loosened by the profile | A rule's default severity is `error`; a hint, a fix or a requirement that no node could satisfy is a configuration error before any document is read. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-005, 018, 020, 021, 023, 024, 030, 031, 032, 033 and 035 are followed as written; ADR-025's four exit statuses hold for the three new commands. ADR-036, 037 and 038 are proposed; the build follows them, and only the user accepts them. The TOML library extends ADR-027's list without contradicting it and is recorded as ADR-039, proposed. One behaviour that no requirement covers, a fixture whose check cannot run, is named in R13; the user agreed that it goes into REQ-FXT-002 and CMD-pack-test. This plan names requirements and repeats none; the contracts add only texts the references leave open. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds two packages and one library, and changes no principle.

## Project Structure

### Documentation (this feature)

```text
specs/005-rules/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R15
├── data-model.md        # Phase 1: entities by package
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── violations.md    # messages, places, details, the default hint, the fix after the hint
│   ├── configuration.md # config.invalid of REQ-CFG-022, 039, 040
│   └── commands.md      # what the references of rules, explain and pack test leave open
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── config/
│   ├── requirements.go        # typed requirements; REQ-CFG-040
│   ├── rules.go               # commands of a fix (REQ-CFG-022); placeholders per requirement (REQ-CFG-039)
│   ├── selectors.go           # Written
│   ├── refnames.go            # LinkRef filled by resolveLink
│   ├── commands.go            # new: Commands, Command(fix)
│   ├── severities.go          # SetBy, LockedBy
│   ├── traits.go              # Traits.Has
│   └── copies.go, load.go     # the source under test as a second library
├── documents/                 # Node.Title, Owner, Text, Section; Graph.Path
├── code/check.go              # gives the tagged ids too
├── rules/                     # new
│   ├── check.go               # Check: node and existence rules (REQ-RUL-001, 017)
│   ├── select.go              # Match (REQ-RUL-002 to 006)
│   ├── require.go             # each requirement (REQ-RUL-007 to 014, 016)
│   ├── files.go               # structured files (REQ-RUL-015)
│   ├── hints.go               # hints and fixes (REQ-RUL-018)
│   └── concerns.go            # rules that concern a type (REQ-RUL-021)
├── fixtures/                  # new
│   ├── find.go                # component folders (REQ-FXT-001)
│   ├── read.go                # fixture.yaml (REQ-FXT-002)
│   ├── repo.go                # the fixture's repository (REQ-FXT-003, 006)
│   └── compare.go             # pairing (REQ-FXT-004), skip (REQ-FXT-005)
├── diag/                      # Fix []string; Varies; the parts of rules, explain, pack test (REQ-OUT-001, 002, REQ-FXT-007)
└── cli/
    ├── check.go               # checkRepo; rules after the code (REQ-DOC-001)
    ├── rules.go               # new (REQ-RUL-019)
    ├── explain.go             # new (REQ-RUL-020 to 023)
    └── packtest.go            # new (REQ-FXT-001)
cmd/bondstone/
├── script_test.go             # harness command source
├── hints_test.go              # + req-rul-*, req-fxt-*; rules, explain, pack test
└── repository_test.go         # + TestFixturesOfTheLibrary
testdata/scripts/              # + req-rul-NNN-*, req-fxt-NNN-*, and the changed scenarios of CFG and OUT
```

- **Code tags.** Each requirement is tagged with `// bondstone: REQ-…` on the code that implements it, and each new command with its `CMD-…` on its `run` function.
- **Documents.** The last tasks make every requirement under `delivers` active, CAP-rules and CAP-fixtures active, CMD-rules, CMD-explain and CMD-pack-test experimental, keep CMD-check, CMD-profile-check and the three new references in step with the code (the `Fix:` example and the texts of [contracts/commands.md](contracts/commands.md) where the references lack them), and add to REQ-FXT-002 and CMD-pack-test what R13 found uncovered, as the user agreed. `AGENTS.md` names the harness command `source` and `TestFixturesOfTheLibrary`. ADR-036, 037, 038 and 039 are accepted only by the user.

**Structure Decision**: Rules and fixtures each get a package, as code did in build `code`: `internal/rules` knows the graph, the model and the file set, and no Markdown; `internal/fixtures` knows fixtures and git, and runs the check through a function it is given, so the commands stay in `internal/cli`. Everything else is a field or a function added where its data already lives.

## Complexity Tracking

No constitution violation; nothing to justify.
