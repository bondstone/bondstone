# Implementation Plan: Exemptions

**Branch**: `build/exemptions` | **Date**: 2026-12-10 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/009-exemptions/spec.md`

## Summary

This build reads the commit trailers of a change in `bondstone check --base` and exempts the violations of diff rules that opt in to their key: a trailer that names nodes exempts the violations on them for the whole change, and one that names none exempts a violation when every commit that caused it carries one, each commit compared with its parent. An exempted violation is listed as info with its trailers and commits; a malformed trailer is `exemption.malformed`, an error no waiver covers. `check` takes `--trailer` and `--no-exemptions`, the configuration keeps `Known-Violations-Reset` from any diff rule, and `pack test` runs the library's `exempted` fixtures instead of skipping them. The behaviour is that of the 15 requirements under `delivers` and of the references CMD-check, CMD-pack-test and CMD-rules, which the design already updated.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **Commits from git objects.** `rev-list HEAD ^<base>` for which commits, `cat-file --batch` for their parents and messages, both with `--no-replace-objects` (R1).
- **A small pure grammar** in a new package `internal/trailer`: trailers of the last paragraph, what makes one malformed, the form of `--trailer` (R2, R3).
- **Exemptions after the gate**, in a new file of `internal/rules`: severities, then waivers, then exemptions; named trailers first, then the commits that caused a violation (R4).
- **No edit of the diff rules.** What caused a violation is read from the diagnostic and its rule (R5); each commit is a step compared with its parent with the comparison and tracing that the change already has, built only when a trailer without nodes needs it (R6); merges count only for what differs from every parent, down to lines (R7).
- **Output, configuration, command line and fixtures** change only where the requirements name them (R8–R11).
- **This repository.** Two edits land in regions tagged for capabilities this build does not change; as the user decided, the commit that makes them carries `Spec-Impact: [CAP-documents, CAP-history] <reason>` (R10).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, as now; nothing new. `unicode/utf8` of the standard library for values that are not UTF-8. Tests: `github.com/rogpeppe/go-internal`.

**Storage**: Files only. `check --base` writes nothing.

**Testing**:

- `go test ./...`: one script per scenario: 40 of CAP-exemptions (`req-exm-001` to `007`); the new scenarios of REQ-CFG-022, REQ-OUT-001, REQ-OUT-002 and REQ-FXT-005; the changed ones of REQ-CFG-035, REQ-FXT-005 and REQ-FXT-007, renamed with their scenarios. Acceptance 14 as six scripts `acceptance-14-<part>` on a repository of their own, each with `want.json`. The scripts that compare whole JSON diagnostics take in `"suppressed": null, "exemptions": null`.
- The harness's `rev` also sets `<NAME>_SHORT`, the first 12 digits of a commit's id, for text output.
- Go tests: `TestFixturesOfTheLibrary` wants every fixture to pass and none skipped (REQ-FXT-008); `TestEveryCheckIsExplained` covers `exemption.malformed` (REQ-OUT-005); `TestCheckWithinSeconds` commits its change with a trailer and one violation for it to exempt (REQ-HIS-013).
- Unit tests: `internal/trailer`, `repo.ChangeCommits` (order, replace ref, CRLF and byte-order mark), `code.MergeTouched` (clean merge, resolved conflict).
- `scripts/verify.sh bondstone-v01`.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later. One git command more for a check against a base: `rev-list`, with `--no-replace-objects`; commits are read through the `cat-file --batch` process that `repo` already runs (R1). Scripts use only `git merge --no-ff`, `git commit --cleanup=verbatim -F`, `git commit --amend` and `git replace` beyond what they use now.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: REQ-HIS-013: under 5 seconds against a base with 100 changed files, now with trailers read and one violation exempted by a trailer that names no node. Messages cost one `rev-list` and one read per commit; a commit is compared with its parent only when a trailer without nodes could exempt a violation, its nodes only for a violation of a `linked` requirement (ADR-049).

**Constraints**:

- **Deterministic** (principle 5, ADR-049): commits and messages from git objects, no setting read; messages read as LF without a byte-order mark; commits ordered by ancestry, then id.
- **Visible** (principle 9): an exempted violation stays listed, as info, with every trailer that exempts it.
- **Order**: severity, then waivers, then exemptions; no waiver covers `exemption.malformed`.
- **No edit inside a region tagged for a capability or a command this build does not modify**, but the two the user agreed to exempt with a trailer (R10). The code of the diff rules, of history and of tracing is called, never edited (R5, R6).
- **Pins move only by the user's decision.** A library fixture that fails because its component is wrong goes to the user before the component changes and is pinned again.
- **Tag text in tests** only under `testdata/` or `fixtures/` (AGENTS.md).

**Scale/Scope**: 15 requirements (7 planned in CAP-exemptions, 8 active ones changed), 3 command references, about 50 new or changed scenario scripts, 6 acceptance scripts, 3 Go tests changed. 3 library fixtures that were skipped now run.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | Keys come from `exempt` of the rules in use; the engine names only `Known-Violations-Reset`, a key of its own for its own check. Messages quote trailers and ids as written ([contract](contracts/diagnostics.md)). |
| 2 | Methods are packs; bridges and adapters connect | No component changes. A rule opts in by its own `exempt`; rules that share a key share a trailer. |
| 3 | No shared ontology | Attribution follows the rule's requirement (`traced`, `linked`, or the change as a whole), not a type or a role. |
| 4 | The repository owns its rules | Only a rule that names a key can be exempted; severities and waivers apply first, as to every rule. |
| 5 | The gate is deterministic | Commits and messages from git objects with `--no-replace-objects`; no setting read; line endings and a byte-order mark never count, in messages or in files; output sorted. |
| 6 | Living docs edited in place; git is the history | The exemption sits in the commit history, next to the change it excuses. |
| 7 | Derived content is generated | Not touched. |
| 8 | Every diagnostic is actionable | `exemption.malformed` names its commit, what is wrong and how to reword it; an exempted violation keeps its rule's hint. |
| 9 | Exemptions are explicit and visible | Each exemption is a trailer with a reason in a commit, listed with that commit in every run; a typo is an error; `--no-exemptions` shows what fails without any. |
| 10 | Strict by default | A malformed trailer is an error that no waiver covers; a rule that did not opt in cannot be exempted; the reset key is a configuration error. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-017 is followed as written; ADR-049 and ADR-050, proposed, are followed; ADR-051 (R1, R2), ADR-052 (R7) and ADR-053 (R5) record this plan's choices and were accepted by the user on 2026-12-10; ADR-049 and ADR-050 are left for the user to accept. The plan names requirements and repeats none; the contracts fix only texts the requirements and references leave open. The trailer for two behaviour-neutral edits in regions of unchanged capabilities is the user's decision (R10). |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one small package (`trailer`, a pure grammar), one git command (`rev-list`), new files in `repo`, `history`, `code` and `rules`, two fields on `Diagnostic`, and edits no code tagged for CAP-rules, CAP-history, CAP-code or CAP-documents but the call the user agreed to.

## Project Structure

### Documentation (this feature)

```text
specs/009-exemptions/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R12
├── data-model.md        # Phase 1: what each package gains
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── commands.md      # check, pack test, rules
│   └── diagnostics.md   # exemption.malformed, an exempted violation, configuration and waivers
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── trailer/
│   └── trailer.go         # new: Read, Problems, Given (REQ-EXM-001, 002, 006)
├── repo/
│   └── commits.go         # new: ChangeCommits, rev-list and commit objects (REQ-EXM-001)
├── history/
│   └── step.go            # new: Step, a commit compared with its parent (REQ-EXM-004)
├── code/
│   └── merge.go           # new: MergeTouched, the lines of a merge (REQ-EXM-004)
├── rules/
│   └── exempt.go          # new: ReadExemptions, Apply, steps and causes (REQ-EXM-002 to 005)
├── diag/
│   ├── diag.go            # Suppressed, Exemptions, Exemption
│   ├── checks.go          # exemption.malformed (REQ-OUT-005)
│   ├── report.go          # " Exempted: " in Line (REQ-OUT-001)
│   └── json.go            # suppressed, exemptions (REQ-OUT-002)
├── config/rules.go        # Known-Violations-Reset (REQ-CFG-022)
├── gate/gate.go           # no waiver of exemption.malformed (REQ-CFG-035)
├── fixtures/
│   ├── find.go            # no skip; CheckFunc without exempt keys (REQ-FXT-005)
│   ├── compare.go         # pairs suppressed: exempted (REQ-FXT-005)
│   └── read.go            # Entry.Suppressed keeps its value
└── cli/
    ├── command.go         # --trailer, --no-exemptions (REQ-EXM-006)
    ├── check.go           # exemptions after the gate; runCheck passes the options
    └── packtest.go        # no exempt keys
cmd/bondstone/
├── repository_test.go     # TestFixturesOfTheLibrary; TestCheckWithinSeconds with a trailer
├── generated_test.go      # one code file tagged for a capability the change leaves alone
└── script_test.go         # rev sets <NAME>_SHORT
testdata/scripts/          # + req-exm-001…007, new and renamed scenarios of CFG-022/035, OUT-001/002, FXT-005/007; acceptance-14-*
docs/cli/                  # examples of CMD-check, CMD-pack-test, CMD-rules match the code
.bondstone/profile.yaml    # its comment no longer says that trailers come later
companion/spec-kit/extension/by-hand.md, .specify/extensions/bondstone/by-hand.md   # check --base reads trailers
AGENTS.md                  # rev-list among the git commands; rev's <NAME>_SHORT; scripts with several commits
```

- **Code tags.** Each requirement is tagged on the code that implements it: REQ-EXM-001 on `ChangeCommits` and `trailer.Read`, REQ-EXM-002 on `trailer.Problems` and the malformed diagnostics, REQ-EXM-003 and 004 on the matching and the steps in `rules/exempt.go`, `history.Step` and `code.MergeTouched`, REQ-EXM-005 on `Apply`, REQ-EXM-006 on the options, REQ-EXM-007 on `Apply` with REQ-EXM-005, since it holds when the rules of `starter-cli` and exemptions run together and has no code of its own; AGENTS.md says so.
- **Library.** No component is expected to change. A fixture `exempted` that fails only because its component is wrong goes to the user first.
- **Documents.** The last tasks make every planned requirement under `delivers` active and CAP-exemptions active, check each command reference against the code, and leave ADR-049 and ADR-050 for the user to accept. The finish step lists the feature in the planned release. The commit that edits the call of `runCheck` and `TestCheckWithinSeconds` carries `Spec-Impact: [CAP-documents, CAP-history] <reason>`, which the user agreed to on 2026-12-10.

**Structure Decision**: One new package, `trailer`, since its grammar is pure and stands alone. The commits are git objects, so `repo`; a commit compared with its parent is a `Change`, so `history`; the lines of a merge are `code`'s; and the exemption itself goes to `rules`, beside the evaluator whose tracing and links it calls. Each lands in a new file, so that no region tagged for a capability this build does not modify is edited, but the two that the user agreed to exempt.

## Complexity Tracking

No constitution violation; nothing to justify.
