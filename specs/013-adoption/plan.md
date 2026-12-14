# Implementation Plan: Adoption

**Branch**: `build/adoption` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/013-adoption/spec.md`

## Summary

This build lets a repository adopt bondstone, or a stricter rule, in one change. `bondstone baseline` records the errors and warnings of a check in `.bondstone/known.yaml`, identified by rule, node or file and detail; every check lists a violation that an entry matches as info, marked as known, reports an entry that matches nothing, which `baseline --prune` removes, and, against a base, reports an entry the base did not hold unless the change adopts bondstone, newly adopts its rule, or a commit resets the list with `Known-Violations-Reset`. The change that adopts bondstone is not held to the checks of history, and `baseline --adopted=<rev>` records the commit that older branches are compared with. `bondstone report` counts nodes, coverage, waivers, known violations and exemptions without failing, and `check --format sarif` writes a SARIF 2.1.0 log for code hosts. The behaviour is that of the 35 requirements under `delivers` and of the eight references under `delivers-commands`.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **The list is configuration**: `config.Load` reads it with the reader of every other configuration file, so `profile check` and every command report its problems (R1).
- **One package, `known`**, holds the identity of a violation, matching, the unmatched and added entries, what a change newly adopts, and the bytes of a recorded or pruned list; it writes nothing (R2).
- **One more step in the order of the gate**: severities, waivers, the list, then trailers. `gate.Judge` gives what `Apply` gives plus what waivers dropped and each waiver's state, which matching, `baseline` and `report` need (R3).
- **`NeverKnown`** in the model answers for `baseline`, matching, `rules` and `explain` alike (R4).
- **Adoption is one branch in `checkRepo`**: without a profile at the base, `history.Check` and `known.Added` do not run; with an adoption commit that the base is older than, `history.Check` pairs the nodes the base lacks with their version there (R7).
- **The base's own configuration is read with `config.Load`** on the base commit, and only when an added entry is left (R9).
- **The reset trailer is one more key** of `Exemptions`, whose causes are the commits that changed the list (R8).
- **SARIF, the report and `baseline` are writers and counts** over what `checkRepo` already gives (R5, R10, R11).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: As now: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, `golang.org/x/text`; tests: `github.com/rogpeppe/go-internal`. The standard library gives SHA-256 and JSON. None new.

**Storage**: Files only. `baseline` writes `.bondstone/known.yaml` and `.bondstone/profile.yaml`; `check`, `report`, `rules` and `explain` write nothing.

**Testing**:

- `go test ./...`: one script per scenario of REQ-ADO-001 to REQ-ADO-015 (58), REQ-REP-001 to REQ-REP-005 (11), REQ-OUT-007 (8), REQ-FXT-009 (3), and the new scenarios of REQ-OUT-001, REQ-OUT-002, REQ-CFG-006, REQ-CFG-035, REQ-EDT-017, REQ-RUL-019 and REQ-RUL-020; the scripts of REQ-CFG-022 and REQ-AGT-011 that name `report` or `baseline` as commands that come later name `graph` and `init` instead; `acceptance-8-adoption.txtar` for scenario 8 of section 17, comparing `check --base=main --format json` with `want.json`.
- CRLF, a byte-order mark and UTF-16 with the harness's `crlf`, `bom` and `utf16le`; a reset trailer in a message with both through `git commit --cleanup=verbatim -F`; `\` under `[windows]`; histories, merges and the adoption commit built with commands of git 2.25.
- `TestScripts` adds `req-ado-` and `req-rep-` to `hintedScripts` and reruns `report` as JSON (REQ-OUT-005); `TestEveryCheckIsExplained` holds the three new checks; `TestSkill` the skill's new commands.
- Unit tests where a script cannot see the detail: identity, matching and the order of reasons in `known`; `Record` sorting, line endings and byte-order mark; `Prune` in block and flow lists; the URI encoder and the fingerprint in `diag`; the pairing with the adoption commit in `history`; `CodeTraceable.Needs` against `code.uncovered`.
- `scripts/verify.sh bondstone-v01`.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later. No new git command: `rev-parse --verify` resolves `--adopted` and `adopted` as it resolves `--base`, `merge-base --is-ancestor` tells whether the base is older than the adoption commit and whether the target branch reaches it, and `ls-tree` and `cat-file --batch` read the adoption commit and the base's configuration. CI already runs all three systems and git 2.25.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: REQ-HIS-013 holds: matching is one map lookup per diagnostic; the base's list is one more file of a commit already read; the adoption commit is read only when the base is older than it; the base's configuration is loaded only when an added entry is left.

**Constraints**:

- **The gate is deterministic** (principle 5): identity, sorting and the fingerprint depend on text only, read as if every line ended in LF and without a byte-order mark; a file that `baseline` edits keeps its line endings and byte-order mark.
- **Known violations stay visible** (principle 9): matched ones are listed as info with their entry's place, in text, JSON and SARIF; nothing is dropped.
- **No edit inside a region tagged for a capability this build does not modify** (CAP-documents, CAP-code, CAP-views, CAP-components, CAP-adapters). `code.checkCoverage` is not edited: `report` asks `config.CodeTraceable.Needs` (R11). `documents.Check`, `views.Check` and `code.Check` are called, never edited.
- **Only `baseline` writes the list**; no fix records known violations, and `baseline --prune` is the only fix that changes it.
- **Pins move only by the user's decision.** No component of `library/` is expected to change; the example gets no list.
- **Tag text in tests** only under `testdata/` or `fixtures/`, but on the Go tests of requirements without code of their own (AGENTS.md).

**Scale/Scope**: 35 requirements (22 planned: REQ-ADO-001 to 015, REQ-REP-001 to 005, REQ-OUT-007, REQ-FXT-009; 13 active ones changed), 8 command references (CMD-baseline and CMD-report new), about 90 scripts and 1 acceptance script, two new packages (`known`, `tally`), and changes in `config`, `gate`, `history`, `rules`, `diag`, `repo`, `editing`, `fixtures` and `cli`; the skill, its copy and the companion.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | Entries name rules, nodes, files and details; `report` counts types and statuses from the configuration; the texts of [contracts](contracts/check.md) name no method. |
| 2 | Methods are packs; bridges and adapters connect | No component changes. A rule refuses known violations by its own `known: false` or a preset's lock; newly adopted is judged per component and version. |
| 3 | No shared ontology | Coverage asks the `code-traceable` trait; never-known asks kinds, declarations and locks. |
| 4 | The repository owns its rules | The list is a reviewed file of the configuration; against a base it may grow only for what the configuration itself newly adopts, or with a reset in a commit. |
| 5 | The gate is deterministic | Identity without lines; sorting in byte order; the base's configuration read from git objects; pins decide components from outside; line endings and byte-order marks count for nothing; SARIF bytes the same on every system. |
| 6 | Living docs edited in place; git is the history | The adoption commit compares older branches with history from there; no per-change record is added. |
| 7 | Derived content is generated, never written | `known.yaml` is written by a command and never by hand; no view changes. |
| 8 | Every diagnostic is actionable | The three new checks have hints, `known.unmatched` a fix; `req-ado-` and `req-rep-` join *Every diagnostic has a hint*. |
| 9 | Exemptions are explicit and visible | Known violations are listed in every run with their entry; SARIF marks them and exempted ones as suppressed with the reason; no waiver covers the checks on the list; a reset needs a trailer of its own. |
| 10 | Strict by default | Wrong keys in the list are configuration errors; an unknown rule or a repeat is a warning; an adoption commit the repository lacks is an error. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-017 (brackets in trailers), ADR-025 (four outcomes), ADR-028 (byte edits), ADR-041 and ADR-044 (the base read with the current configuration from git objects, which R9 departs from only as ADR-064 says, for added entries), and ADR-049 (trailers) are followed as written. ADR-064 and ADR-065 are proposed and are accepted only with the user's agreement; the plan follows them. ADR-066 (R9) and ADR-067 (R7) record this plan's choices, proposed as well. The plan names requirements and repeats none; the contracts fix only texts the requirements and references leave open. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds two packages of plain functions (`known`, `tally`), one result type in `gate`, one argument and a pairing in `history`, one key and one cause in `rules.Exemptions`, two commands and a writer in `cli` and `diag`, and edits no code tagged for a capability that the feature does not modify.

## Project Structure

### Documentation (this feature)

```text
specs/013-adoption/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R15
├── data-model.md        # Phase 1: what each package gains
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── check.md         # known in text and JSON, the new checks, rules and explain, SARIF choices
│   ├── baseline.md      # the file, text lines, refusals, command line
│   └── report.md        # text sections, command line
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── known/                 # new: the list of known violations, never writing
│   ├── key.go             # identity of an entry and a violation (REQ-ADO-006)
│   ├── apply.go           # Apply: known as info, known.unmatched and why (REQ-ADO-008, 009, 010)
│   ├── added.go           # Added: known.added against the base and the adoption commit (REQ-ADO-012, 015)
│   ├── adopts.go          # what a change newly adopts, from the base's configuration (REQ-ADO-013)
│   └── write.go           # Record and Prune (REQ-ADO-005, 011)
├── tally/                 # new: the counts of report (REQ-REP-001 to 004)
├── config/
│   ├── known.go           # new: Model.Known, ReadKnown (REQ-ADO-007); NeverKnown (REQ-ADO-009)
│   ├── profile.go         # adopted (REQ-CFG-006)
│   ├── severities.go      # who locks known: false; ExemptKeys adds the reset key (REQ-EXM-001)
│   ├── traits.go          # CodeTraceable.Needs
│   └── commands.go        # report is built (REQ-CFG-022)
├── gate/gate.go           # Judge; waivers of known.* invalid (REQ-CFG-035)
├── history/
│   ├── adoption.go        # new: Adoption, history.adoption-commit (REQ-ADO-002, 004)
│   └── history.go         # Check pairs with the adoption commit (REQ-ADO-003, REQ-HIS-001)
├── rules/exempt.go        # the key of known.added and its causes (REQ-ADO-014)
├── repo/base.go           # CommitOf, IsAncestor, OnTarget
├── editing/
│   ├── adopted.go         # new: Adopt (REQ-ADO-001)
│   └── waive.go           # known.* refused (REQ-EDT-017)
├── fixtures/compare.go    # suppressed: known (REQ-FXT-009)
├── diag/
│   ├── checks.go          # history.adoption-commit, known.added, known.unmatched (REQ-OUT-005)
│   ├── diag.go            # Diagnostic.Known; BaselinePart, TallyPart, SARIFPart
│   ├── report.go, json.go # Known: in text, known in JSON (REQ-OUT-001, 002); baseline and report
│   └── sarif.go           # new: WriteSARIF, Fingerprint (REQ-OUT-007)
└── cli/
    ├── check.go           # checkRepo: adoption, Judge, known, added; violations kept
    ├── baseline.go        # new: runBaseline (CMD-baseline)
    ├── report.go          # new: runReport (CMD-report)
    ├── rules.go, explain.go   # never known (REQ-RUL-019, 020, 022)
    ├── command.go         # --format sarif, --prune, --adopted=, --days; hints
    └── cli.go             # Commands; baseline and report dispatched
skill/bondstone/SKILL.md, .claude/skills/bondstone/SKILL.md   # baseline --prune is the only change of the list (REQ-AGT-011)
companion/spec-kit/extension/by-hand.md, companion/spec-kit/extension/commands/, .specify/extensions/bondstone/   # baseline and report exist
cmd/bondstone/script_test.go   # req-ado-, req-rep- in hintedScripts; report rerun as JSON
testdata/scripts/          # + req-ado-*, req-rep-*, req-out-007-*, req-fxt-009-*, new scenarios, acceptance-8-adoption
docs/capabilities/, docs/cli/, docs/adr/, docs/releases/, CHANGELOG.md, specs/README.md   # statuses; views by gen
AGENTS.md                  # baseline and report; the tag of REQ-ADO-015; git commands for adoption
```

- **Code tags.** As [R15](research.md#r15-tags) lists. REQ-ADO-015 has no code of its own and is tagged with REQ-ADO-012 on `known.Added`; AGENTS.md says so. `CMD-baseline` is tagged on `runBaseline`, `CMD-report` on `runReport`.
- **Library.** No component is expected to change, so no pin moves. Fixtures of the library hold no list.
- **Documents.** The last tasks make every planned requirement under `delivers` active, CAP-adoption and CAP-report active, CMD-baseline and CMD-report experimental, check the eight references against the code, and update the skill, its copy and the companion. ADR-064 to ADR-067 are accepted only when the user agrees. The finish step lists the feature in the planned release.

**Structure Decision**: Two new packages. `known` holds every rule about the list, because matching, the gate against a base and recording share one identity and one answer to "may this be known", and must not drift; `tally` turns what the check computes into counts, as `athand` did for `context`. Everything else is a seam in a package that already does the job: `gate` returns what it already knows, `history` learns a second source for nodes the base lacks, `Exemptions` learns a second key, and `diag` a third format.

## Complexity Tracking

No constitution violation; nothing to justify.
