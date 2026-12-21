# Implementation Plan: Configuration

**Branch**: `build/configuration` | **Date**: 2026-12-08 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/003-configuration/spec.md`

## Summary

This build lets a repository take packs, bridges and presets from the library installed beside the engine, pinned in `.bondstone/pins.yaml` and verified offline before every run. Presets are applied in order. Severities come in layers and can be locked. Waivers drop the violations of one rule until a date, which a run can be given. `bondstone update` writes the pins and `bondstone packs` lists the components. The behaviour is that of the 36 requirements under `delivers`, and of the references CMD-check, CMD-profile-check, CMD-packs and CMD-update.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **Library.** A new package, `internal/library`, finds the library from the path the engine was started at and then from that path with its links resolved. It lists only the manifests and templates of the library's components, without following a link. It also fingerprints a component. The loader reads a `<library>/…` path from that listing, and every other path from the git file set, through the same reader as before.
- **Loading.** `config.Load` reads the profile, the pins and the presets in order. It then takes each component from the first copy that every range accepts, and runs the resolution of build `load` on what it took. A separate `config.VerifyPins` turns pins into diagnostics or an environment error. `check` and `profile check` run it; `update` and `packs` do not.
- **What a run reports.** A new package, `internal/gate`, applies effective severities, then waivers, then the checks on waivers, in the order the requirements give. `--strict` is one flag on the report.
- **Commands.** `packs` and `update` are thin, as `check` is. Pins are planned and encoded in a small new package, `internal/pins`.
- **Tests.** Scenario scripts install the engine and the library under `$WORK/.home/` with two harness commands. The Go tests about this repository give the engine a started path beside a copy of the library. In the end, this repository and its example take their components from the library, pinned.

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: Unchanged: `go.yaml.in/yaml/v3` behind `internal/yamlx`, `github.com/yuin/goldmark` behind `internal/markdown`, and `github.com/rogpeppe/go-internal/testscript` for tests only. `crypto/sha256`, `io/fs` and `time` from the standard library.

**Storage**: Files only. Every command reads the repository through git and the library from disk. Only `update` writes, and only `.bondstone/pins.yaml`.

**Testing**:
- `go test ./...`: one testscript per scenario of the delivered requirements (`req-cmp-*`, `req-cfg-03[1-8]-*`, and new or changed `req-cfg-*`, `req-doc-001-*` and `req-out-00[46]-*`), with the real binary installed with or without a library;
- Go tests for the scenarios about this repository and its example, and for every check being explained and every diagnostic having a hint;
- unit tables for `library.Fingerprint` and `pins.Encode`.
- `scripts/verify.sh` installs the library beside the binary it builds, then runs `update --restore` and `check`.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later, with CI on git 2.25.1 (ADR-030). Scenarios with symbolic links skip where the platform has none.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: No new goal. A run reads at most the manifests and templates of the library, a few dozen small files, and hashes those it takes.

**Constraints**:
- **Deterministic output.** Library files are named `<library>/…`, so output does not depend on where the library lies. LF and CRLF copies, with or without a byte-order mark, give the same output and the same fingerprints.
- **Offline.** No network, `update` included, since git sources are out of scope.
- **The date.** It comes from `--date` or from today in UTC, never from the machine's time zone.
- **git.** No new git command.

**Scale/Scope**: This build covers 36 requirements and 4 commands. CAP-components has 49 scenarios and REQ-CFG-031 to REQ-CFG-038 have 36. This repository then takes 2 presets, 5 packs and 7 bridges from the library, and its example 2 packs and 1 bridge.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | Presets, severities, locks and waivers are about components, rules and checks by name. The library is read as any component from outside (ADR-034). Pack names appear only in fixtures and in this repository's own configuration. |
| 2 | Methods are packs; bridges and adapters connect | Unchanged. Presets only combine packs and bridges, and declare no types, links, roles or views (REQ-CFG-031). |
| 3 | No shared ontology | Unchanged. |
| 4 | The repository owns its rules | Every component from outside is pinned in the repository and verified before every run. Only `update` moves a pin, and a rule's `fix` can never run it (REQ-CFG-022). |
| 5 | The gate is deterministic | No network. Pins and fingerprints ignore line endings and byte-order marks (R4). The date is given or taken in UTC (R9). Library paths are written as `<library>/…` (R2). `update` keeps the line endings of the file it rewrites (REQ-CMP-012). |
| 6 | Living docs edited in place | Not touched. |
| 7 | Derived content is generated | `pins.yaml` is written only by `update`, and says so in its first line. |
| 8 | Every diagnostic is actionable | The new checks are explained. Every new kind of `config.invalid` and every pin error has a hint that names the command that helps (`bondstone update`) where one exists. Pin diagnostics have `fix` `null`, since moving a pin is the user's decision (REQ-CMP-006). |
| 9 | Exemptions are explicit and visible | Waivers have a rule, a target, a reason and an expiry date. An expired or unused waiver is reported, and no waiver covers a locked rule or a check on waivers. |
| 10 | Strict by default, loosened by the profile | Severities only loosen through the layers, and locks stop that. A component from outside that is not pinned is a configuration error. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | All 11 decisions under `decided-by` are followed as written, and none needs superseding. ADR-002, ADR-003, ADR-029, ADR-033 and ADR-034 are still proposed; the build accepts them. This plan names requirements and repeats none. The contract adds only what the references leave open. |

**Result**: PASS. Complexity Tracking is empty.

**Where two requirements meet**: REQ-CMP-007 stops every command but `update` on a pin that does not hold. REQ-CMP-013 and CMD-packs ask `packs` to list such a pin and end with 0. The more specific wins, so `packs` lists and does not stop (R5).

**Re-check after Phase 1**: PASS. The design adds three small packages and changes no principle.

## Project Structure

### Documentation (this feature)

```text
specs/003-configuration/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R12
├── data-model.md        # Phase 1: entities by package
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   └── cli.md           # command lines, output and places beyond the four references
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── library/                   # new: Find, Open, Fingerprint (R1, R2, R4)
│   ├── find.go                # REQ-CMP-001
│   ├── library.go             # REQ-CMP-003
│   └── fingerprint.go         # REQ-CMP-004
├── pins/                      # new: Pin, Plan, Encode (R6)
├── gate/                      # new: Apply: severities, waivers, checks on waivers (R9)
├── config/
│   ├── load.go                # Load(r, lib); order: profile, pins, presets, copies (R3)
│   ├── files.go               # <library>/ paths read from the library's listing
│   ├── component.go           # presets, Source, NamedBy, copies (REQ-CFG-009, 010, 031, REQ-CMP-002)
│   ├── presets.go             # new: walk, order, circles (REQ-CFG-032)
│   ├── pins.go                # new: read pins.yaml (REQ-CMP-005); VerifyPins (REQ-CMP-006, 007)
│   ├── severities.go          # new: severities, locks, layers (REQ-CFG-033, 034)
│   ├── waivers.go             # new: read waivers (REQ-CFG-035)
│   ├── profile.go             # + extends, severities, waivers (REQ-CFG-006)
│   ├── refs.go, names.go      # extends; names YAML reads as a boolean or a null (REQ-CFG-008, 011)
│   ├── rules.go               # preset rules; fix never waive, update or baseline (REQ-CFG-022)
│   ├── refnames.go, resolve.go # presets scoped as the profile (REQ-CFG-021, 029)
│   └── groups.go              # packs of every layer; place at extends (REQ-CFG-027)
├── diag/                      # waiver.* checks, hints, Presets count, strict, packs and update parts
├── documents/check.go         # + the ids of the graph
└── cli/
    ├── command.go             # --strict, --date; names in any order for update
    ├── check.go, profilecheck.go  # gate, VerifyPins
    ├── packs.go               # new: CMD-packs
    └── update.go              # new: CMD-update
cmd/bondstone/                 # TestMain keeps args[0]; harness engine, library, expand; Go tests with the library
testdata/scripts/              # + req-cmp-NNN-…, req-cfg-03N-…, changed req-cfg/doc/out scripts
scripts/verify.sh              # installs the library beside the binary; update --restore, then check
.bondstone/                    # profile extends starter-cli; pins.yaml; copies deleted (R12)
example/.bondstone/pins.yaml   # new
```

- **Code tags.** Each requirement is tagged with `// bondstone: REQ-…` on the code that implements it. `CMD-packs` and `CMD-update` are tagged on their command functions.
- **Documents.** The four references and CAP-output are kept in step with the code. The last tasks activate the requirements, CAP-components and CAP-configuration, move CMD-packs and CMD-update to experimental, and accept ADR-002, ADR-003, ADR-029, ADR-033 and ADR-034. `AGENTS.md` describes the new harness commands and how to pin again.

**Structure Decision**: `internal/library` keeps the file system of the library apart from the git file set. `internal/gate` is apart from `config` because it needs what only a run knows: the date, and the graph's nodes. `internal/pins` holds the planning and the file format, which only `update` uses. Everything that reads configuration, the pins file included, stays in `config`.

## Complexity Tracking

No constitution violation; nothing to justify.
