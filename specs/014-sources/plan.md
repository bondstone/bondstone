# Implementation Plan: Sources

**Branch**: `build/sources` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/014-sources/spec.md`

## Summary

This build lets the profile and a preset list git repositories as `sources`, at a tag, a branch or a commit, and optionally a folder. `bondstone update` alone reaches the network: it fetches each source into a bare repository in the clone's common git folder, and pins each source by its commit and each component taken from it by version and fingerprint in `.bondstone/pins.yaml`. Every other command reads a source offline from the objects of its pinned commit, after the repository's own folders and before the installed library, in the order of the profile and then its presets, and verifies it as it verifies the library. `update --restore` fetches exactly the pinned commits a new clone lacks. No credential is asked for, and no user info of a URL is shown or stored. The behaviour is that of the 18 requirements under `delivers` and of the references under `delivers-commands`, which already describe sources.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **One package, `sources`**, holds what a source is, how it is named, what makes it valid, the folder of fetched sources, fetching and redacting user info (R1, R4–R6).
- **A source is read as a library**: `library.Library` gets a reader of its own, and a source at a commit becomes a library whose prefix is the name in output, so reading, symbolic links, case and the fingerprint need no code of their own (R2).
- **The loader collects sources as it finds presets and asks a policy for their commits**: offline from the pins for every command and for the base of a check, fetching for `update`, never fetched for fixtures (R3, R11).
- **The pins file holds two lists**, read, planned and written by the code that does it for the library today (R7); `VerifyPins` learns sources and places (R8).
- **`update` is one load without names, two at most with names**, and `--restore` fetches only missing pinned commits before verifying (R9). `packs` lists the sources and their copies (R10).
- **Two edits reach capabilities outside `modifies`**, which the user decided on (*Decided by the user*): REQ-ADO-013 needs two lines of code tagged for CAP-adoption (R12), and the JSON and hints of sources lie in regions tagged for CAP-output.

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: As now: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, `golang.org/x/text`; tests: `github.com/rogpeppe/go-internal`. The standard library gives SHA-256 and, for the tests' HTTP server, `net/http/cgi`. None new; the git program does every fetch (ADR-068).

**Storage**: `update` writes `.bondstone/pins.yaml` and the bare repositories in `<git common dir>/bondstone/sources/`; no other command writes either.

**Testing**:

- `go test ./...`: one script per new scenario of REQ-CMP-002, REQ-CMP-005 to 010 and REQ-CMP-012 to 017 and of REQ-FXT-002 (46), the existing `req-cmp-` scripts unchanged, and `acceptance-9-offline-*.txtar` for scenario 9 of section 17, comparing `check --format json` with `want.json`.
- Every source is a repository that the script writes and names by `file://`, or that the harness's new `gitserve` serves on `127.0.0.1`; never the network. A tag, a branch, a commit, a tag and a branch of one name, a source in a preset, a clone, and two worktrees that pin different commits.
- CRLF and a byte-order mark in the profile, presets, `pins.yaml` and a source's content; `core.autocrlf` and a `.gitattributes` in a source; `\` in paths and `file:///C:/…` under `[windows]`; git 2.25 on CI.
- Unit tests where a script cannot see the detail: URL, ref and path checks, the ref rules and `Redact` in `sources`; `Encode`, `Plan` and `PlanSources` in `pins`; the longest prefix in `config`.
- `scripts/verify.sh bondstone-v01`.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later. New git commands, all in git 2.25: `rev-parse --git-common-dir`, `init --bare`, `ls-remote`, `fetch`, `update-ref`, and `rev-parse --verify` on a bare repository; `ls-tree` and `cat-file --batch` as for a base ([contracts/git.md](contracts/git.md)).

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: REQ-HIS-013 holds: a repository with no source runs no new git command; with sources, one `rev-parse --git-common-dir`, and one `rev-parse --verify`, one `ls-tree` and one `cat-file --batch` per source read.

**Constraints**:

- **The gate is deterministic, and offline** (principle 5): every command but `update` reads a source only at its pinned commit, from git objects, never a checkout; line endings and a byte-order mark count for nothing in the profile, presets, pins and a source's files.
- **The repository owns its rules** (principle 4): what a source holds is decided by a pinned commit, reviewed in `pins.yaml`; a source not pinned is read by nothing.
- **No credential handling of bondstone's own**: git runs without a terminal or askpass program; user info is removed from every text and file (REQ-CMP-017).
- **No edit inside a region tagged for a capability this build does not modify**, but R12 if the user agrees. `known`, `history`, `rules`, `views`, `documents` and `code` are called, never edited; the base of a check reads its sources through `config.Load` with no change of theirs.
- **Pins move only by the user's decision.** No component of `library/` changes; neither this repository nor the example lists a source.
- **Tag text in tests** only under `testdata/` or `fixtures/` (AGENTS.md).

**Scale/Scope**: 18 requirements (4 planned: REQ-CMP-014 to 017; 14 active ones changed), 15 command references, about 46 scripts and the acceptance script, one new package (`sources`), and changes in `library`, `repo`, `pins`, `config`, `diag`, `fixtures` and `cli`; AGENTS.md.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | A source is a URL, a ref and a folder of components; no text names a method ([contracts/messages.md](contracts/messages.md)). |
| 2 | Methods are packs; bridges and adapters connect | Components from a source are read like any other; nothing in a pack, bridge or adapter changes. |
| 3 | No shared ontology | Unchanged: sources only change where a component is found. |
| 4 | The repository owns its rules | A source is listed in the profile or a reviewed preset and read only at the commit `pins.yaml` pins; the profile's sources come before a preset's (ADR-070). |
| 5 | The gate is deterministic | Only `update` uses the network; a check reads pinned objects, never a checkout, the same on every machine and worktree; a pinned commit that is missing stops the run; fingerprints as for the library. |
| 6 | Living docs edited in place; git is the history | Nothing per change is added. |
| 7 | Derived content is generated, never written | `pins.yaml` is written by `update` only; no view changes. |
| 8 | Every diagnostic is actionable | Every new problem has a hint; a source not pinned names `bondstone update`, one not fetched `bondstone update --restore`; `req-cmp-` and `req-fxt-` scripts hold *Every diagnostic has a hint*. |
| 9 | Exemptions are explicit and visible | No exemption is added; a source cannot be waived into being read. |
| 10 | Strict by default | Unknown keys, a bad URL, ref or path, a repeated source, user info in pins and a source not pinned are errors. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-010 (YAML read as each key expects), ADR-012 (the fingerprint) and ADR-033 (pin and verify offline) are followed as written. ADR-068 to ADR-070 are proposed and accepted only with the user's agreement; the plan follows them, and ADR-071 records its choice of how a ref is resolved and a commit found (R5), proposed as well. The plan names requirements and repeats none; the contracts fix only texts and git command lines the requirements and references leave open. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one package of plain types and git calls (`sources`), a reader and a constructor in `library`, a twin of `AtCommit` in `repo`, a second list in `pins`, a policy and a list of sources in the loader, and lines in `diag` and `cli`. R12 and the JSON and hints in `internal/diag/` are the only edits that reach regions tagged for a capability outside `modifies`, as the user decided.

## Project Structure

### Documentation (this feature)

```text
specs/014-sources/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R14
├── data-model.md        # Phase 1: what each package gains; the states of a source
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── git.md           # the store, the git commands and their environment, resolving a ref
│   └── messages.md      # the texts of diagnostics and environment errors
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── sources/                 # new
│   ├── source.go            # Source, ID, Name, Prefix; CheckURL, CheckRef, CheckPath (REQ-CMP-014)
│   ├── store.go             # Store, OpenStore, Has; the folder per URL; keep refs (REQ-CMP-015)
│   ├── fetch.go             # Fetch, FetchPinned; ls-remote and the ref rules (REQ-CMP-015, REQ-CMP-010)
│   ├── git.go               # the environment of git, no terminal; Redact (REQ-CMP-017)
│   └── open.go              # Open: a source at a commit as a library (REQ-CMP-016)
├── library/library.go       # a reader of its own; FromFiles; ErrSubmodule
├── repo/commit.go           # AtTree: a bare repository's commit below a folder
├── pins/
│   ├── pins.go              # Pin with its place; SourcePin; Change.MovedFrom; SourceChange
│   ├── encode.go            # both lists (REQ-CMP-008, REQ-CMP-012)
│   └── plan.go              # place compared; PlanSources (REQ-CMP-008, REQ-CMP-009)
├── config/
│   ├── sources.go           # new: reading sources, GitSource, Policy, Offline, NeverFetched, opening (REQ-CFG-006, REQ-CFG-031, REQ-CMP-014, 016)
│   ├── load.go              # LoadWith; Model.Sources, SourcePins
│   ├── profile.go           # sources joins profileKeys (REQ-CFG-006)
│   ├── component.go         # sources joins presetKeys (REQ-CFG-031); FromGit; fingerprint of a source's copy (REQ-CFG-009)
│   ├── copies.go            # peek sources; settle collects them; copiesOf searches them; no missing component while one is unreadable (REQ-CMP-002, REQ-CMP-006)
│   ├── files.go             # libraryOf: the git sources, longest prefix
│   ├── pins.go              # readPins with sources; VerifyPins; FromOutside; PinState (REQ-CMP-005 to 007, 013)
│   └── catalogue.go         # copies of sources; source lines (REQ-CMP-013)
├── diag/
│   ├── diag.go              # UpdatePart, PacksPart, ComponentLine; problems and hints
│   ├── report.go            # text of update and packs (REQ-CMP-008, 010, 013)
│   └── json.go              # JSON of update and packs
└── cli/
    ├── update.go            # modes, names, restore, plans, fetched (CMD-update; REQ-CMP-008 to 011, 015)
    ├── packs.go             # sources (CMD-packs)
    ├── packtest.go          # NeverFetched; fixtures/repo.go reports it as a check that cannot run (REQ-FXT-002)
    └── check.go             # loadRepo and checkRepo take a policy; nil is Offline
cmd/bondstone/script_test.go # gitserve
testdata/scripts/            # + new req-cmp-*, req-fxt-002-a-git-source-in-a-fixture, acceptance-9-offline-*
docs/capabilities/, docs/cli/, docs/adr/, docs/releases/, CHANGELOG.md, specs/README.md   # statuses; views by gen
AGENTS.md                    # the git commands of sources; the store; gitserve
```

- **Code tags.** As [R14](research.md#r14-tags) lists. `CMD-update` and `CMD-packs` stay tagged on `runUpdate` and `runPacks`.
- **Library and pins.** No component of `library/` changes, so no pin moves; this repository and `example/` list no source.
- **Documents.** The last tasks make REQ-CMP-014 to REQ-CMP-017 active, check the 15 references against the code, the examples of `update`, `packs` and `profile check` included, list the git commands in AGENTS.md, and accept ADR-068 to ADR-071 only when the user agrees. The finish step lists the feature in the planned release.

**Structure Decision**: One new package. `sources` holds everything that touches git for a source and every rule about its identity and user info, so that the one place that reaches the network, and the one place that removes credentials, are each in one file. Everything else is a seam in a package that already does the job: the library learns another reader, the loader another list of places and a policy, the pins file another list, and the reports a few lines.

## Decided by the user

Both on 2026-12-14, when the tasks were generated:

- **R12**: holding REQ-ADO-013 for components of git sources changes two lines of `known/adopts.go`, tagged for CAP-adoption. A scenario of REQ-ADO-013 with a component of a git source is designed first, CAP-adoption joins `modifies` and REQ-ADO-013 joins `delivers`.
- **CAP-output**: the JSON keys of `packs` and `update` are written inside `WriteJSON` in `internal/diag/json.go`, and the hints of the new problems go in the map `hints` of `internal/diag/checks.go`, both regions tagged for CAP-output (REQ-OUT-002, REQ-OUT-005), which `modifies` does not list. The keys are those of CMD-packs and CMD-update and the hints those of [contracts/messages.md](contracts/messages.md), so CAP-output says nothing new: the user agreed to the trailer `Spec-Impact: [CAP-output] the JSON of packs and update gains the keys that CMD-packs and CMD-update give, and the new problems of git sources get their hints`.

## Complexity Tracking

No constitution violation; nothing to justify.
