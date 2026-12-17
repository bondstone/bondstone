# Implementation Plan: Library

**Branch**: `build/library` | **Date**: 2026-12-17 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/016-library/spec.md`

## Summary

This build makes bondstone installable and sets a repository up in one command. `bondstone init` writes a starting profile, pins it and writes the views, refuses rather than write over a profile or write a wrong one, and counts what the check finds. The engine and the library become two packages, built byte for byte from the git objects of one commit, installed by a script for sh or PowerShell or by Homebrew, and published only from a tag that the user pushes. A README and the general skill say how. Last, tests show that the library is complete: it works with Spec Kit or without it, every rule has a fixture, and `docs/format.md` matches the engine. Once `init` exists, every fix is offered. The behaviour is that of the 23 requirements under `delivers` and of CMD-init, CMD-check, CMD-profile-check and CMD-explain.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **init in memory, written at the end**: every step runs on `repo.With` copies: the profile, the pins as `update` plans them, the views as `gen` judges them, and the check. Then all files are written at once with `writeFiles` of the editing commands, or none with `--dry-run` (R1–R5).
- **The same functions as update and gen**: `init` calls the loader, `wantedPins`, `pins.Plan` and `pins.Encode`, and `views.Make`, `views.Judge` and `views.Orphans`, so it writes what `update` and `gen` would, without touching `runUpdate` or `views.Gen` (R2).
- **Fixes always offered**: `config.Commands` loses `Built`; `explain` drops `fix-offered` (R6).
- **One Go packager**: `internal/dist` and `cmd/dist` read a commit with `repo.AtCommit`, build the engine from that tree for six platforms, write reproducible tar, zip and `SHA256SUMS`, write formulae and judge a tag (R7, R8, R10, R11). The companion stays in `companion/spec-kit/`: the library's package takes it from there, matched to the adapter by its `tool.name`, so `scripts/build-v1.sh reinstall` keeps working and no Go file names Spec Kit.
- **Thin scripts and workflows**: `install/install.sh`, `install/install.ps1` and `install/test.sh`; `packages.yml` builds and installs on three platforms, `release.yml` runs on tags only and publishes after it (R9, R11, R12).
- **Documents and tests about this repository**: README, skill, companion, and Go tests for the README, the format reference, the fixtures and the names of Spec Kit (R13–R15).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027); POSIX sh and PowerShell 5.1 or later for the install scripts; Ruby text for the Homebrew formulae, written from Go.

**Primary Dependencies**: As now: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, `golang.org/x/text`; tests: `github.com/rogpeppe/go-internal`. None new: archives, gzip, zip and SHA-256 come from the standard library. CI adds `uv` for Spec Kit and Homebrew on macOS, both outside the module.

**Storage**: Files. `init` writes `.bondstone/profile.yaml`, `.bondstone/pins.yaml` and the views; `dist` writes archives and `SHA256SUMS` into an empty folder; the install scripts write into a prefix.

**Testing**:

- `go test ./...`: one script per scenario of REQ-SET-008 to REQ-SET-014 (`req-set-*.txtar`, 15 scenarios) with `req-set-` in `hintedScripts`; `init` is an editing command that `checkHints` never runs again. The scripts of REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020 that used a command that comes later are replaced; two scripts for REQ-ADP-010. CRLF and byte-order marks in documents and a repository's preset, a profile that exists in three forms, a detached HEAD, `-C` from a subfolder.
- Go tests about this repository: `internal/dist` (REQ-SET-001 to 004, 006, 007: archives, version, clones with CRLF and a byte-order mark, built twice, checksums, tag, formula, the shape of `release.yml`); `cmd/bondstone` (REQ-SET-002 pins hold, REQ-SET-005 install scripts, REQ-SET-015 README, REQ-ADP-010, REQ-FXT-010, REQ-CFG-042, REQ-AGT-011).
- CI: `packages.yml` runs `install/test.sh` on Linux, macOS and Windows without Go (REQ-SET-016) and `brew install` on macOS (REQ-SET-006); the existing jobs still run on all three platforms and on git 2.25.
- The user's scratch repository and tap for REQ-SET-007 end to end (spec, User Story 6).
- `scripts/verify.sh bondstone-v01`.

**Target Platform**: Linux, macOS and Windows on amd64 and arm64; git 2.25 or later. `init` runs `symbolic-ref -q` only, which bondstone already runs.

**Project Type**: A command-line tool, one Go module, with a packager and install scripts beside it.

**Performance Goals**: `init` loads the configuration twice and checks once: a few times one `check`. Building six engines takes as long as six `go build`s; a second build hits Go's cache.

**Constraints**:

- **The gate is deterministic** (principle 5): `init` fetches nothing and writes LF without a byte-order mark; its views come from the code of `gen`. Packages are built from git objects, so line endings and untracked files of the checkout change nothing, with fixed order, time and owner.
- **The engine knows no methodology** (principle 1), and REQ-ADP-010: no Go file outside tests names Spec Kit; the packager pairs companions with adapters by `tool.name`.
- **Behaviour only in capabilities**: the contracts fix only what CAP-setup and CMD-init leave open.
- **Pins move only by the user's decision.** No component of `library/` must change: every rule already has a fixture. Should one change, it is pinned again only when the user agrees.
- **Nothing is published under `bondstone/`** in this build (Out of Scope); publishing needs a tag that the user pushes.
- **Tag text in tests** only under `testdata/` or `fixtures/`, except on the tests that hold requirements without code (AGENTS.md).

**Scale/Scope**: 23 requirements (19 planned, 4 active ones changed), 4 command references, about 20 new scripts and 3 replaced, two new packages (`internal/dist`, `cmd/dist`), one new command file and one output file, three install files, two new workflows, a README, and edits in the skill, the companion, AGENTS.md and `docs/format.md`.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | `init` writes names that the user gives; the engine and `dist` name no method and no tool. REQ-ADP-010's test holds it. |
| 2 | Methods are packs; bridges and adapters connect | No pack, bridge or adapter changes. The companion ships beside the adapter of its tool, in the library's package, not in the engine's. |
| 3 | No shared ontology | Nothing new is given meaning; `init` writes presets, adapters, folders and globs as references only. |
| 4 | The repository owns its rules | `init` writes the profile into the repository and pins what it takes; it never writes over a profile, and adds no rule, severity or waiver. |
| 5 | The gate is deterministic | `init` uses no network and its check is the check without a base; LF, no byte-order mark. The packages are the same bytes for the same commit and toolchain. |
| 6 | Living docs edited in place; git is the history | Nothing per change is added. |
| 7 | Derived content is generated, never written | `init` writes views only through the code of `gen`. |
| 8 | Every diagnostic is actionable | Refusals have hints; the configuration errors are those of `profile check`; `req-set-` scripts hold *Every diagnostic has a hint*. Every fix is now offered. |
| 9 | Exemptions are explicit and visible | `init` records no known violation; it names `bondstone baseline` for the user to decide. |
| 10 | Strict by default | A configuration that would be wrong is refused before it is written; `dist` refuses a wrong version and a folder that is not empty; the workflow refuses a wrong tag. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-025 (exit statuses: init uses 0, 1, 3), ADR-026 (the profile at the root), ADR-029 (one prefix; the library found beside the executable as started, which Homebrew's links and the scripts follow), ADR-033 (pins verified offline; `init` pins as `update`), ADR-034 (separate, optional library package), ADR-037 (fixes for any command, offered where the engine has it: now all), ADR-061 (one general skill, shipped in the engine's package) are followed as written. ADR-074 and ADR-075 are proposed, and so are ADR-076 (the packages built by a Go program from git objects, R7) and ADR-077 (a companion paired with its adapter by the tool's name, R7), which this plan recorded; the plan follows them and they are accepted only when the user agrees. The plan names requirements and repeats none. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one command that composes code that exists (`repo.With`, the loader, `wantedPins`, `pins.Plan`, `views.Make`, `views.Judge`, the check, `writeFiles`), one output part in `diag`, one exported vocabulary for a test, and a packager outside the engine that reuses `repo.AtCommit`. It leaves `runUpdate`, `views.Gen`, `rules/hints.go` and `documents/supersession.go` as they are, so the only tagged regions it changes are those of REQ-RUL-020 (`explain`), REQ-AGT-011 (`TestSkill`) and REQ-CFG-022's list of commands, all under `delivers`; the diff rules `starter/living-specs-updated` and `starter-cli/references-updated` then ask only for documents that this build changes anyway.

## Project Structure

### Documentation (this feature)

```text
specs/016-library/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R16
├── data-model.md        # Phase 1: types, the states of init, the archives
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── init.md          # order of the text output, a component not found, refusal
│   └── packaging.md     # cmd/dist, the install scripts' options, the workflows' settings
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── cli/
│   ├── init.go              # new: runInit, initProfile (CMD-init, REQ-SET-008 to 014)
│   ├── command.go           # init's options; command returns after parsing without a run (ParseOnly)
│   ├── cli.go               # init in Commands and Main
│   ├── explain.go           # no fix-offered
│   └── cli_test.go          # TestFixCommandsThatAreBuilt: every name is a command
├── diag/init.go             # new: InitPart, text and JSON
├── repo/base.go             # TargetBranch
├── config/commands.go       # Commands without Built; HasCommand = names one
├── config/vocabulary.go     # new: Vocabulary() from the key lists, for TestFormatReference
└── dist/                    # new: Build, EngineVersion, archives, sums, Tag, Formula + tests
cmd/
├── dist/main.go             # new: go run ./cmd/dist
└── bondstone/
    ├── script_test.go       # hintedScripts += req-set-
    ├── skill_test.go        # nothing comes later; Setting a repository up
    ├── readme_test.go       # new: REQ-SET-015
    ├── format_test.go       # new: REQ-CFG-042
    ├── package_test.go      # new: REQ-SET-001/002 on this repository, REQ-SET-005 install scripts
    └── repository_test.go   # TestEveryRuleHasAFixture, TestOnlyTheAdapterNamesSpecKit
install/
├── install.sh, install.ps1  # new: REQ-SET-005
└── test.sh                  # new: REQ-SET-016
.github/workflows/
├── packages.yml             # new: build, install on three platforms, brew
├── release.yml              # new: on tags only
└── ci.yml                   # calls packages.yml
testdata/scripts/            # + req-set-*.txtar, req-adp-010-*.txtar; 3 replaced
README.md                    # new
skill/bondstone/SKILL.md, .claude/skills/bondstone/SKILL.md
companion/spec-kit/…, .specify/extensions/bondstone/… (by scripts/build-v1.sh reinstall)
docs/format.md               # corrected where the test finds it differs
docs/capabilities/, docs/cli/, docs/adr/, docs/releases/, CHANGELOG.md, specs/README.md   # statuses; views by gen
AGENTS.md                    # init and dist in Build and run; install test; git command of init; new tests and tags
```

- **Code tags.** As [R16](research.md#r16-tags) lists.
- **Library and pins.** No component of `library/` changes, so no pin moves here or in `example/`.
- **Documents.** The last tasks make the requirements under `delivers` and CAP-setup active, make CMD-init experimental, check it and CMD-check, CMD-profile-check and CMD-explain against the code, examples included, and accept ADR-074 and ADR-075 only when the user agrees. The finish step lists the feature in the planned release.

**Structure Decision**: One new command and one new tool. `init` holds no logic of its own beyond writing the profile text and choosing the target: it chains steps that `update`, `gen`, `profile check` and `check` already have, on in-memory copies. `internal/dist` is the only new logic, and lies outside the engine's command line: it depends on `repo` and `semver` only, and nothing in the engine depends on it. Scripts and workflows only wire it.

## Complexity Tracking

No constitution violation; nothing to justify.
