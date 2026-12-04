# Implementation Plan: Load

**Branch**: `build/load` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-load/spec.md`

## Summary

This is the first build of the engine: `bondstone profile check`. It reads `.bondstone/profile.yaml` at the root of the git working tree, and the packs and bridges the profile names from the repository's own folders. Rules, views and templates are read in their full format. It reports every problem as a `config.invalid` error, and packs that no bridge connects as a `config.unconnected` warning. Output is one line per problem or versioned JSON, and the exit status tells the four outcomes apart. The behaviour is that of REQ-CFG-001 to REQ-CFG-028 and REQ-OUT-001 to REQ-OUT-005.

The approach, settled with the user (see [research.md](research.md)):

- **Language and binary.** A Go binary with no runtime.
- **Configuration.** Read through a strict YAML layer, `yamlx`, over `go.yaml.in/yaml/v3`. Text is normalised once to UTF-8, LF and no byte-order mark.
- **Files.** git gives the file set: tracked files plus untracked files that only the repository's own `.gitignore` files would ignore. Paths are compared exactly as git records them, and symbolic links are never followed.
- **Editing.** Later builds edit by splicing at exact places, so comments, order and text stay as they are.
- **Packaging.** The engine and the library ship as separate archives installed into one prefix. The engine finds the library at `<prefix>/share/bondstone/library`.

## Technical Context

**Language/Version**: Go, the stable release current when the module is created, pinned by the `go` line of `go.mod` (research R1).

**Primary Dependencies**:
- `go.yaml.in/yaml/v3` (YAML; R2);
- `github.com/rogpeppe/go-internal/testscript` (tests only; R10);
- the standard library for everything else (`flag`, `encoding/json`, `os/exec`, `regexp/syntax`, `unicode/utf8`);
- `github.com/yuin/goldmark` from build `check` on (R3).

**Storage**: Files in the repository, read only. This build writes nothing.

**Testing**:
- `go test ./...`: unit tables for `text`, `yamlx`, `semver` and `pattern`, plus one testscript `.txtar` per scenario of every delivered requirement, run against the real binary in fresh git repositories (R10).
- `scripts/verify.sh`: the tests, then `bondstone profile check` on this repository.

**Target Platform**: Linux, macOS and Windows on amd64 and arm64, with git 2.25 or later (CI includes git 2.25.1 in `ubuntu:20.04`). Only git commands and options that 2.25 has are used (R7).

**Project Type**: A command-line tool (single Go module) plus a separately versioned library of components.

**Performance Goals**: Scenario 20: 1,000 documents and 10,000 code files in under 2 s without a base and under 5 s against a base with 100 changed files, on all three platforms. The architecture meets this with:
- a fixed number of git processes per run;
- parallel bounded file reads;
- one `cat-file --batch` for the base.

Build `history` adds the timing test. This build reads only `.bondstone/`.

**Constraints**:
- **Deterministic output.** Byte-identical on every platform: sorted diagnostics, LF line endings, `/` in paths.
- **Offline.** No network.
- **Ignores.** Neither the user's global excludes nor `.git/info/exclude` is read.
- **Encoding.** CRLF, lone CR and a byte-order mark make no difference.
- **Names.** Columns count characters, and paths are matched as git records them, case included.

**Scale/Scope**: This build covers 33 requirements and 1 command. This repository's configuration has 5 packs, 7 bridges, 24 rules and 11 views.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | The engine's code knows packs, bridges, types, links, traits, roles, rules and views only. Pack names appear only in test fixtures under `testdata/`. |
| 2 | Methods are packs; bridges and adapters connect | Bridges are loaded as connectors only: no `types` (REQ-CFG-010). Adapters are out of scope. |
| 3 | No shared ontology: traits and roles | Traits come from a fixed engine table (REQ-CFG-018). Roles come from bridges and the profile only. |
| 4 | The repository owns its rules | Only components that the profile names, from `.bondstone/`, are read (REQ-CFG-009). The installed library has one fixed place and is pinned later (contracts/installed-layout.md). |
| 5 | The gate is deterministic | No network. Sorted output and LF everywhere. Files from git's view minus the user's own excludes. UTF-8 only, with the byte-order mark and CR normalised (research R4, R7, R9). Places are identical for LF and CRLF copies. |
| 6 | Living docs edited in place | Not touched by this build. Editing preserves text by splicing (R3). |
| 7 | Derived content is generated | Not touched by this build: views are read, not written. |
| 8 | Every diagnostic is actionable | Each diagnostic has a rule, a place and a non-empty hint from the built-in check registry (REQ-OUT-005). `fix` is null where no single command resolves it. |
| 9 | Exemptions explicit | Out of scope (waivers, known violations). |
| 10 | Strict by default | Unknown keys, duplicate keys, anchors, aliases, merge keys, tags and wrong types are all errors (REQ-CFG-005). |
| Gov. | Accepted decisions bind; behaviour only in capabilities | No decision is accepted yet. All 18 decisions under `decided-by` are followed as written, and none needs superseding. This plan names requirements and repeats none. The contract files add only implementation details that the reference leaves open. |

The plan's own choices are recorded as proposed decisions and listed under `decided-by`:

- ADR-027: write the engine in Go;
- ADR-028: edit files by replacing only the bytes that change;
- ADR-029: install the engine and the library into one prefix;
- ADR-030: take the files of the repository from git, as git 2.25 allows.

**Result**: PASS. No violation, so Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds packages, not principles. One point to raise with a decision later, outside this build: ADR-023's consequence "every implementation gives the same result" does not hold for `\d`, `\w`, `\s` and `\b`, which are ASCII in RE2 and Go and Unicode in Rust (research R5).

## Project Structure

### Documentation (this feature)

```text
specs/001-load/
├── plan.md               # this file
├── research.md           # Phase 0: decisions R1–R12
├── data-model.md         # Phase 1: entities by package
├── quickstart.md         # Phase 1: how to validate
├── contracts/
│   ├── cli-profile-check.md   # output details beyond CMD-profile-check
│   └── installed-layout.md    # packages, installation, library lookup
└── tasks.md              # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
go.mod, go.sum
cmd/bondstone/main.go          # calls cli.Main(os.Args, stdout, stderr) and exits with its status
internal/
├── version/                   # version.Engine, the running engine's version (R6)
├── text/                      # Source: UTF-8, BOM, LF, line/column, offset map (R4)
├── repo/                      # git root, file set, symlinks, reads (R7)
├── yamlx/                     # strict YAML document, Node with places, typed Reader (R2)
├── semver/                    # Version, Range, Ref name@range (R6)
├── pattern/                   # shared RE2/Go/Rust syntax check (R5)
├── config/                    # Load: profile, components, resolution, Model (R12)
│   ├── profile.go  component.go  types.go  traits.go  links.go
│   ├── rules.go  views.go  templates.go  paths.go  names.go
│   └── resolve.go  groups.go
├── diag/                      # built-in checks registry, Diagnostic, sort, text/JSON (R9)
└── cli/                       # command line, profile check, exit status (R8)
testdata/scripts/              # one .txtar per scenario: req-cfg-NNN-<name>.txtar, req-out-NNN-<name>.txtar
scripts/verify.sh              # takes the base branch; go test ./... then bondstone profile check
.github/workflows/ci.yml       # full history; ubuntu, macos, windows; ubuntu:20.04 with git 2.25
AGENTS.md                      # how to run bondstone and the tests; tag text only in fixtures; git 2.25; own .gitignore only
CLAUDE.md                      # one line: @AGENTS.md
```

Existing folders stay as they are: `library/`, `companion/`, `example/`, `.bondstone/`, `docs/`.

- **Code tags.** Each requirement is tagged in the Go code that implements it with a comment `// bondstone: REQ-CFG-0NN`.
- **Statuses.** The last tasks activate the requirements, CAP-configuration and CAP-output, move CMD-profile-check to experimental, and accept the decisions.

**Structure Decision**:
- **Packages.** A single Go module with packages by concern under `internal/`, chosen by the user over one package and over a public `pkg/` API. Every package but `cli` and `config` has no dependency on the others except `text` and `diag`, so each can be unit-tested alone.
- **Scenario tests.** These live in `testdata/`, which the profile already excludes from code.

## Complexity Tracking

No constitution violation; nothing to justify.
