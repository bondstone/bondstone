# Implementation Plan: Editing

**Branch**: `build/editing` | **Date**: 2026-12-11 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/011-editing/spec.md`

## Summary

This build adds the four commands that change what the check judges: `bondstone new` scaffolds a document, `bondstone status` moves a document or an item one step, `bondstone supersede` replaces a document by a successor and moves the links that say what holds today, and `bondstone waive` adds a waiver to the profile. Each edits only the bytes it must, checks the repository as it would be after the edit before writing, refuses when that adds an error, writes the views that the edit made stale, and reports in text and JSON what it did. With `status` in the engine, the fixes of the library that name it, and that of `supersession.status`, are offered. The behaviour is that of the 26 requirements under `delivers` and of the references CMD-new, CMD-status, CMD-supersede, CMD-waive, CMD-check and CMD-explain, which the design already wrote.

The approach, as simple as the requirements allow (see [research.md](research.md)):

- **One new package, `editing`**, decides what each command changes: from the configuration and the graph it gives the bytes of each file to create or edit, or a refusal, and the part of the report that the command adds. It writes nothing (R1).
- **Edits by place.** A small editor in `text` replaces spans and inserts whole lines at places of the text as read, mapped back to the bytes, so line endings, the byte-order mark and a last line without LF are kept (R2). `yamlx` says where a scalar, a key's value, a flow list and a block list end, which the YAML library does not (R3), and writes a value so that it reads back as given (R4).
- **The check before writing runs on the repository as it would be**: `repo.Repo` gains an overlay of files in memory, served by `Read` and `Present`, so the existing `checkRepo` runs unchanged on it, without a base. The errors are compared as a multiset by rule, node, file and detail (R5). The views to write are those that were current before and are stale on the overlay, as `views.Judge` says of each (R6).
- **One pipeline in `cli`** runs every command: check before, plan, overlay, views, check after, compare, then refuse or write, and report (R5, R6, R11).
- **Fixes**: `config.Commands` marks `new`, `status` and `supersede` built, which is all that REQ-RUL-018, REQ-RUL-020 and REQ-CFG-022 need; `supersession.status` gets its fix where `Lifecycle.Allows` the step and the status may change (R13).

## Technical Context

**Language/Version**: Go, as pinned by `go.mod` (ADR-027).

**Primary Dependencies**: `go.yaml.in/yaml/v3`, `github.com/yuin/goldmark`, `github.com/pelletier/go-toml/v2`, as now; new: `golang.org/x/text/unicode/norm`, for the slug of a title, whose letters are decomposed before their marks are dropped (R7). Tests: `github.com/rogpeppe/go-internal`.

**Storage**: Files only. `new` creates a document and its folders; `status` and `supersede` edit documents; `waive` edits `.bondstone/profile.yaml`; all but `waive` write views as `gen` does. Nothing is written while the command decides, and nothing at all when it refuses or with `--dry-run`.

**Testing**:

- `go test ./...`: one script per scenario of REQ-EDT-001 to REQ-EDT-021, 61 new; the changed scenarios of REQ-DOC-012, REQ-RUL-018, REQ-RUL-020 and REQ-CFG-022, 6 new or rewritten; acceptance 6, 10 (its scaffolded document), 13 and 17 as scripts `acceptance-<n>-<part>`, each with `want.json`.
- Each kind of edit (replacing a scalar, inserting a frontmatter line, a field-block line, a new field block, a block-list entry, a flow-list entry and a new key at the end) on LF, on CRLF with a byte-order mark, and on a last line without LF: unit tests of `text.Editor` and of `yamlx`'s spans, and scripts with the harness's `crlf`, `bom` and `noeol` (R14).
- Unit tests: `text.Editor`, `yamlx.Span`, `yamlx.Write`, the slug and the next number in `editing`, `repo.With`.
- Go tests: `TestEveryCheckIsExplained` with the explanations of `supersession.status` and `history.immutable`; `TestEveryDiagnosticHasAHint` unchanged and passing.
- Scripts whose output held `fix` `null` for a fix of `status`, or the explanation that this engine lacks `status`, now show the offered fix (R13).
- `scripts/verify.sh bondstone-v01`.

**Target Platform**: Linux, macOS and Windows; git 2.25 or later. One new git command: `git config user.name`, for the owner of a new document when `--owner` is not given (R7). CI already runs the tests on all three systems and on git 2.25.

**Project Type**: A command-line tool, one Go module.

**Performance Goals**: An editing command checks the repository three times: before, on the overlay to find the stale views, and on the overlay with those views. REQ-HIS-013 bounds `check`, under 2 seconds without a base on 1,000 documents and 10,000 code files, so a command stays within a few seconds there and takes milliseconds on a repository of usual size. `check` itself is not slower: the overlay is empty there.

**Constraints**:

- **Every other byte kept** (ADR-028, principle 5): edits replace spans and insert whole lines; no parser writes; a file that is not edited is not written, so its time of modification stays.
- **Nothing written before the decision** (ADR-057): every edit is made in memory and checked there; writing is the last step.
- **No edit inside a region tagged for a capability this build does not modify** (CAP-views, CAP-history, CAP-code, CAP-components, CAP-exemptions, CAP-adapters, CAP-fixtures). `views.Make`, `views.Judge` and `rules.Match` are called, never edited; `repo.Read` and `repo.Present`, which gain the overlay, carry no tag.
- **The engine knows no methodology**: every refusal and line names types, statuses, links and fields from the configuration ([contracts](contracts/refusals.md)).
- **Pins move only by the user's decision.** No component of `library/` is expected to change: fixtures name rules and nodes, not fixes, and their fingerprints hold only manifests and templates. A fixture that fails goes to the user first.
- **Tag text in tests** only under `testdata/` or `fixtures/`, but on the Go tests of requirements without code of their own (AGENTS.md).

**Scale/Scope**: 26 requirements (21 of CAP-editing planned; 5 active ones changed), 6 command references (4 new, 2 changed), about 67 scripts and 5 acceptance scripts, one new package and a few hundred lines in `text`, `yamlx`, `repo`, `config`, `documents`, `diag` and `cli`.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| # | Principle | How this plan holds it |
| --- | --- | --- |
| 1 | The engine knows no methodology | Commands work on types, lifecycles, traits (`owned`, `immutable`, `supersedable`, `finished`), fields and links from the configuration; every text names them from there ([contracts](contracts/refusals.md)). |
| 2 | Methods are packs; bridges and adapters connect | No component changes. A type of an adapter is never written: `new` and `status` refuse it, and `supersede` keeps its links as history. |
| 3 | No shared ontology | What `supersede` keeps is decided by traits (`finished`, `immutable`) and by whether a type reads another tool's files, nothing named. |
| 4 | The repository owns its rules | Every rule in use guards every command through the check before writing; `waive` writes into the profile, where the waiver is reviewed like code. |
| 5 | The gate is deterministic | The check before writing is `check` without a base, at the date of the run; edited files keep line endings and byte-order mark; created files are LF, UTF-8, without a byte-order mark. The owner from `git config` is an input of `new`, never of a check. |
| 6 | Living docs edited in place; git is the history | `status` and `supersede` edit in place; links in finished nodes, immutable documents and other tools' files stay as history (ADR-058). |
| 7 | Derived content is generated, never written | The views an edit made stale are written as `gen` writes them, never edited. |
| 8 | Every diagnostic is actionable | Every refusal says why and has a hint; the fixes of `status` are offered now, and `supersession.status` has one where the step is allowed. |
| 9 | Exemptions are explicit and visible | `waive` writes a waiver with its reason and expiry into the profile, only when run; no fix names it (REQ-CFG-022). |
| 10 | Strict by default | An unknown key, type, status or id is refused; nothing is guessed or asked. |
| Gov. | Accepted decisions bind; behaviour only in capabilities | ADR-004, 009, 010, 013, 014, 015, 016 and 037 are followed as written; ADR-028, ADR-057, ADR-058 and ADR-059, proposed, are followed, and ADR-060 (R7) records this plan's choice; all five are left for the user to accept. The plan names requirements and repeats none; the contracts fix only the texts that the requirements and references leave open. |

**Result**: PASS. Complexity Tracking is empty.

**Re-check after Phase 1**: PASS. The design adds one package (`editing`), an editor in `text`, spans and writing in `yamlx`, an overlay and `UserName` in `repo`, `Lifecycle.Allows` and three built commands in `config`, the fix of `supersession.status` and a placeholder count in `documents`, an `EditPart` in `diag`, and four commands with one pipeline in `cli`. It edits no code tagged for CAP-views, CAP-history, CAP-code, CAP-components, CAP-exemptions, CAP-adapters or CAP-fixtures.

## Project Structure

### Documentation (this feature)

```text
specs/011-editing/
├── plan.md              # this file
├── research.md          # Phase 0: R1–R15
├── data-model.md        # Phase 1: what each package gains
├── quickstart.md        # Phase 1: how to validate
├── contracts/
│   ├── commands.md      # command lines, the pipeline's order, output lines and JSON
│   └── refusals.md      # every refusal: message and hint; the explanations that change
└── tasks.md             # Phase 2 (/speckit-tasks)
```

### Source Code (repository root)

```text
internal/
├── text/
│   └── edit.go            # new: Editor, Replace, Insert, Bytes (REQ-EDT-001)
├── yamlx/
│   ├── span.go            # new: Span of a scalar, LastLine of a pair, FlowEnd, Entries (REQ-EDT-001)
│   └── write.go           # new: Write, a value as plain or double-quoted text (REQ-EDT-002)
├── repo/
│   ├── repo.go            # With: an overlay of files; Read and Present serve it
│   └── user.go            # new: UserName, git config user.name (REQ-EDT-008)
├── config/
│   ├── lifecycle.go       # Lifecycle.Allows(from, to)
│   ├── templates.go       # Model.Template(t): the bytes of a type's template, from where its component is
│   └── commands.go        # new, status and supersede are built (REQ-RUL-018, REQ-RUL-020, REQ-CFG-022)
├── documents/
│   ├── supersession.go    # the fix of supersession.status (REQ-DOC-012)
│   └── sections.go        # Placeholders(text): how many a body holds
├── editing/               # new package: what each command changes, never writing
│   ├── plan.go            # Plan, Refusal, the files and nodes of an edit
│   ├── new.go             # New (REQ-EDT-006, 008, 010)
│   ├── ids.go             # NextID, Slug (REQ-EDT-007)
│   ├── set.go             # --set read as each key expects (REQ-EDT-002, 008)
│   ├── front.go           # the frontmatter of a new document (REQ-EDT-006)
│   ├── status.go          # Status, the step and where it is written (REQ-EDT-012, 020)
│   ├── supersede.go       # Supersede, links moved and kept (REQ-EDT-014, 015, 019, 021)
│   └── waive.go           # Waive, the entry and where it goes (REQ-EDT-017)
├── diag/
│   ├── checks.go          # explanations of supersession.status and history.immutable (REQ-OUT-005)
│   ├── diag.go            # EditPart, EditChange, NewDocument, StatusStep, LinkKept, WaiverPart
│   ├── report.go          # the lines of an editing command; a refusal on standard error (REQ-EDT-005 and its command's)
│   └── json.go            # changes, dry-run, document, status, superseded, moved, kept, waiver, refused
└── cli/
    ├── edit.go            # new: the pipeline, edit(), shared by the four commands (REQ-EDT-003, 004, 005, 009)
    ├── new.go             # new: runNew (CMD-new)
    ├── status.go          # new: runStatus (CMD-status)
    ├── supersede.go       # new: runSupersede (CMD-supersede)
    ├── waive.go           # new: runWaive, the rule by name as explain finds it (CMD-waive)
    ├── check.go           # checkRepo also gives the model, the graph and the tagged nodes it read
    ├── command.go         # options and hints of the four commands
    └── cli.go             # dispatches them; usage lists them
go.mod, go.sum             # golang.org/x/text
testdata/scripts/          # + req-edt-001…021, the changed scenarios, acceptance-6/10/13/17-*
docs/capabilities/, docs/cli/, docs/adr/, docs/releases/, CHANGELOG.md, specs/README.md   # statuses; views by gen
companion/spec-kit/extension/by-hand.md, companion/spec-kit/extension/commands/, .specify/extensions/bondstone/   # the commands exist; waive only with the user's agreement
AGENTS.md                  # git config user.name; the commands; the tags of REQ-EDT-010, 019, 020, 021
```

- **Code tags.** REQ-EDT-001 on `text.Editor` and `yamlx`'s spans, REQ-EDT-002 on `yamlx.Write` and the refusal of control characters, REQ-EDT-003, 004, 005 and 009 on the pipeline in `cli/edit.go`, REQ-EDT-006 to 008 on `editing.New`, `NextID`, `Slug` and the reading of `--set`, REQ-EDT-011, 013, 016 and 018 on the JSON of `diag`, REQ-EDT-012 on `editing.Status`, REQ-EDT-014 and 015 on `editing.Supersede`, REQ-EDT-017 on `editing.Waive`, REQ-DOC-012 stays on `replaced`, REQ-OUT-005 on the checks, REQ-RUL-018 on `fixOf` and REQ-RUL-020 on the explanation of a fix, as now. REQ-EDT-010, 019, 020 and 021 hold when a command and the rules of the library run together and have no code of their own: REQ-EDT-010 is tagged with REQ-EDT-006 on `editing.New`, REQ-EDT-020 with REQ-EDT-012 on `editing.Status`, and REQ-EDT-019 and REQ-EDT-021 with REQ-EDT-015 on the moving of links; AGENTS.md says so. The four commands are tagged on `runNew`, `runStatus`, `runSupersede` and `runWaive`.
- **Library.** No component is expected to change, so no pin moves. `pack test` passes now that the fixes of `change-capability`, `change-cli` and `cli` are offered, since fixtures do not name fixes.
- **Documents.** The last tasks make every planned requirement under `delivers` active and CAP-editing active, move CMD-new, CMD-status, CMD-supersede and CMD-waive to experimental, check each command reference against the code, and leave ADR-028 and ADR-057 to ADR-060 for the user to accept. The finish step lists the feature in the planned release.

**Structure Decision**: One new package, `editing`, since the four commands share the same decisions about types, lifecycles, places and links, and each is a function from the configuration and the graph to bytes. It writes nothing, so that the pipeline in `cli` can check the result before any file changes. Byte editing goes to `text`, which already maps the text as read back to the bytes, and the ends of YAML values to `yamlx`, which parses them; neither depends on `editing`.

## Complexity Tracking

No constitution violation; nothing to justify.
